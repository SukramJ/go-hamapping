# Threat model, phase 0 — go-hamapping

**Held** (`held/` is untracked and in the main checkout's
`.git/info/exclude`, line 7). Rows marked **hold** below stay unpublished
until the pull request that fixes them merges; the rest may be committed as
`notes/review/2026-11-28/threat-model.md` with the phase 0 pull request.
Commit subjects, `changelog.md` and migration notes describe a held fix by
its behaviour, never by the attack (`decisions.md`, "Lessons carried in").

Marks: **M** measured (probe run or `gh api` GET on 2026-11-30), **I**
inferred from reading. Every `file:line` is at HEAD `d717de6` (the lift
commit of decision 86 on `review/p0`; the plan's baseline lines in
`README.md` are `db67a3e`'s and differ where the lift moved code, e.g. the
catalog is now decoded once in `catalogTables`, `value.go:107-131`).

## Pins

| Pin | Value |
| --- | --- |
| Code | HEAD `d717de6` on `review/p0`, worktree clean except `held/` |
| Go | 1.27.4 linux/amd64 |
| go-fabric / go-hamqtt / go-ha-catalog | v0.31.0 / v0.42.0 / v0.5.0 (`go.mod:7-9`), read from `go env GOMODCACHE` |
| Consumer | go-ha2fabric `origin/main`, read with `git show`/`git grep` (decision 88: evidence, not a fix target) |
| Repository settings | `gh api` GET of `repos/SukramJ/go-hamapping`, 2026-11-30; no write call made |
| Probes | a scratch copy of the tree at `/tmp/claude-1000/-home-markus-Dokumente-GitHub/8386bab7-32b7-4ab5-9009-814391741b54/scratchpad/tm/src/` with `zz_probe_internal_test.go`, `zz_probe2_test.go` … `zz_probe4_test.go` (root package) and `internal/rowfile/zz_probe_test.go`; the worktree was not written |

## Assets

| Asset | Why it matters |
| --- | --- |
| A1 Integrity of Home Assistant service calls | `OnChange` hands a `model.Command` the consumer turns into a `call_service` (go-ha2fabric `internal/bridge/command.go:25-33`): a light, a thermostat, a lock, a cover — a physical action |
| A2 Integrity of what controllers read | Typed Matter attributes from Home Assistant's state (`Plan.Apply`, `plan.go:583`); a wrong value is a wrong temperature, mode or lock state on every controller of every fabric |
| A3 Liveness of the controller's request | `deliver`/`deliverDiscard` run inline in go-fabric's command or write handling (`plan.go:643-674`) |
| A4 CPU and memory of the bridge | One process per Home Assistant install, often Raspberry-class; `Apply` runs per state change of every mapped entity |
| A5 The operator's logs | `Verdict.Reason`, `BuildError`, `Patch.Err`, `StatusError.Message` and `Discard` are what a consumer logs |
| A6 Integrity of the generated table | `rows/*.yaml` → `internal/gen` → `rows_gen.go` (5 532 lines) is the module's behaviour |
| A7 Integrity of the released module | Tags are pushed by hand; one consumer pins it (go-ha2fabric) |

## Trust boundaries and actors (decisions 6, 90)

| Actor | Trust | Reach |
| --- | --- | --- |
| R1 The consuming daemon: `Options` (`StableKey`, `Name`, `Ports`), the `model.Device`/`model.Entity` values it builds, `OnChange`/`OnDiscard` callbacks, the port objects | trusted, may misuse | everything in-process |
| R2 Home Assistant's entity data: state, attributes, description fields (`device_class`, unit, options, `Extra`), device registry fields (name, manufacturer, serial) | **untrusted** (decision 6) | every value `Map` and `Apply` read; sizes bounded only by the consumer's transport |
| R3 A commissioned Matter controller | **untrusted values** (decision 90); authenticated and constrained by go-fabric | commands and writes on the served clusters, typed and range-checked by go-fabric before a handler runs |
| R4 Row authors and the generator's inputs (`rows/*.yaml`, `internal/gen`, yaml.v3) | build-time supply chain | `rows_gen.go` and `docs/rows.md` |
| R5 CI, Dependabot, tag pushes, repository settings | partly trusted | `main`, tags |

Boundaries: B1 `Map` (`plan.go:191`) and `verdict` (`:317`); B2 `Apply`
(`:583`) and the generated `apply` closures; B3 the generated
`Handle*`/`OnWrite`/`watch` closures → `binding.emit` (`binding.go:283`) →
`deliver` (`plan.go:649`); B4 the port objects (`ports.go:98-130`,
`rowports.go:40-106`); B5 errors and reasons handed to the consumer; B6
`rowfile.Parse` (`internal/rowfile/rowfile.go:345`) and `gen`; B7 the
repository.

## Entry points

| Entry | Code | Reached by |
| --- | --- | --- |
| E1 `Map`: row choice, verdict, unit check, option and setpoint checks, endpoint options | `plan.go:191-258`, `:317-376`, `:402-462`; `options.go:90-190` | R2 through R1 |
| E2 `Apply`: reachability, the measurement rider, the generated `apply`, events | `plan.go:583-635`; `binding.go:148-245`; `value.go:38-387`; `events.go:30-68`; `options.go:253-259` | R2 |
| E3 Commands and writes | generated `Handle*`/`OnWrite`/`watch` (e.g. `rows_gen.go:897-917`); `binding.go:283-459`; `options.go:219-225` | R3 |
| E4 The lock row port | `rowports.go:86-106` (`LockInvoke`) | R3 through go-fabric's DoorLock server |
| E5 Host ports (camera, WebRTC) | `ports.go:98-130` | R3 through go-fabric's servers, straight to R1's port objects |
| E6 Callbacks | `plan.go:643-685` | R3 (inline) → R1 |
| E7 Row loader and generator | `internal/rowfile/rowfile.go:315-386`; `internal/gen/gen.go`; `internal/gen/cmd/main.go` | R4 |
| E8 Repository and CI | `.github/workflows/*`, `.github/dependabot.yml`, settings | R5 |

## Surface 1 — Home Assistant entity data into `Map` and `Apply` (R2)

What holds:

- **No panic found** on the conversion helpers for the inputs probed:
  `toFloat` refuses nil, bool, NaN/±Inf floats and NaN/Inf strings
  (`value.go:191-227`); `convertIn` refuses a non-finite result
  (`:336-338`), a zero `per` divisor (`:295`), a zero reciprocal (`:312`);
  `conv` clamps to the Go type's range and maps NaN to 0 (`:348-368`;
  M: `conv[int16](NaN)=0`, `conv[uint8](NaN)=0`).
- **Unknown units** are refused at `Map` with a verdict (`unconvertible`,
  `plan.go:380-396`; M: unit `"K\x1b[2J"` → unmappable).
- **Option lists** for ModeSelect are bounded at `Map` (0 or > 255 →
  unmappable, `options.go:180-190`); labels and the description are cut to
  64 bytes between characters and de-duplicated (`:202-249`); a mode
  outside the list answers INVALID_COMMAND (`:220-222`).
- **Bounded strings** (serial 32, vendor 32, labels 64) are cut at a rune
  start (`options.go:68-76`, `plan.go:431`, `:461`); the node label goes
  through go-fabric's `ComposeNodeLabel`.
- **Nesting.** `path` walks a dotted key the row names (`value.go:60-72`);
  no recursion over peer data, so depth is the consumer's decoder's
  problem.
- **unknown/unavailable.** `State.Available=false` sets the device
  unreachable and clears event baselines (`plan.go:595-603`); a value that
  is no number nulls the attribute (`binding.go:219-227`); an unknown
  event value clears the baseline so the next known value only sets it
  (`events.go:39-55`). Flapping costs one `SetReachable` per `Apply`.
- **Thermostat bounds** checked against go-fabric's refusals at `Map`
  (`options.go:125-148`).
- **Per-call cost at normal sizes** (M): a temperature sensor `Apply` 35
  allocations; an extended-colour light 73 allocations, 4.3 KB, 49 µs; a
  climate with 4 modes 51 allocations, 3.2 KB, 29 µs — each including
  go-fabric's `Set`.

Findings: HM-P0-state-20 … -24, HM-P0-bound-20.

## Surface 2 — a commissioned controller into `model.Command` (R3)

What holds:

- **Typed fields only.** Every field a generated closure hands `emit` is a
  go-fabric-typed integer or enum (`grep 'return (req|next|st)\.' rows_gen.go`:
  20 field kinds, e.g. `CurrentLevel`, `OccupiedHeatingSetpoint`,
  `SystemMode`, `LiftPercent100thsValue`, `KeyCode`, `NewMode`); no string,
  list or struct of the controller reaches `render`. go-fabric checks type
  and constraint before the handler runs.
- **No key injection.** JSON keys are row constants (`Field.Key`, quoted
  by the generator, `internal/gen/gen.go:885`); values go through
  `json.Marshal` (`binding.go:347`) or `format` (`:332`, `value.go:377-387`)
  as a single raw value; a non-finite value makes `json.Marshal` fail and
  the command drop (see HM-P0-cmd-20).
- **Colour derivations at the edges** (M): `derive` at x/y = (0,0),
  (65279,0), (0,65279), (65279,65279), (1,1) gives finite RGB/HS and a
  marshalable payload (`binding.go:419-459`; go-fabric's `XYToRGB` guards
  y = 0).
- **Refusal text is not sent.** `refuse`'s message names row, cluster,
  command and entity key (`binding.go:319-322`); go-fabric documents
  `StatusError.Message` as "the error text for the host's logs; it is not
  sent" (`go-fabric@v0.31.0/contract/status.go:28-29`). Same for the
  ModeSelect refusal (`options.go:221`, numbers only).
- **Delivery is inline and non-blocking by contract** (`plan.go:637-642`,
  `:661-662`); `deliver` calls `fn` outside `Plan.mu` (`:649-656`). The one
  consumer queues with a non-blocking send and counts drops
  (go-ha2fabric `internal/bridge/command.go:25-33`).

Findings: HM-P0-cmd-20, -21.

## Surface 3 — the ports the consumer implements (R1, R3)

- **Host ports** (camera, WebRTC): the module only copies the host's
  objects and the optional bounds into the declaration (`ports.go:98-130`);
  every controller value then flows from go-fabric's servers straight to
  the consumer's port, never through this module. The module adds no
  bound of its own: without `WebRTCSessionBounds` the provider is
  unbounded (go-fabric `cluster/spec/webrtctransportprovider/server_gen.go:315-331`,
  "0 is no bound"). The one consumer implements both optional interfaces
  (go-ha2fabric `internal/camera/camera.go:613-620`). HM-P0-bound-21.
- **Lock row port**: go-fabric's DoorLock server runs the commands and calls
  `LockInvoke` with the command id only (`rowports.go:86-106`); no PIN or
  other controller field reaches this module or Home Assistant; the
  emitted payload is the row's constant. HM-P0-cmd-20 (success without a
  delivery), HM-P0-cmd-21 (no PIN).

## Surface 4 — rows and the generator (R4)

What holds (M unless noted):

- yaml.v3 refuses **duplicate keys** at the top level, nested in a block
  mapping and in a flow mapping (`rowfile.go:348-350` with
  `KnownFields(true)`); a self-referencing alias and an alias bomb whose
  keys are unknown are refused.
- The generator writes every row string through `%q`/`strconv.Quote`
  (`gen.go:287-298`, `:373`, `:481`, `:497-555`, `:709-733`, `:875-893`);
  identifiers (features, attributes, commands, fields) are checked by
  `ident` (`rowfile.go:476-477`) or by reflection against go-fabric's
  generated types before they are written unquoted (`gen.go:630`, `:698-702`,
  `:815-821`, `:1033-1050`) (I for the completeness of that list).
- CI's required `build` job regenerates and diffs `rows_gen.go` and
  `docs/rows.md` (`ci.yml:134-137`).
- The rows are build-time only: yaml.v3 and `internal/rowfile` are not
  imported by the runtime (README, "Facts the cut rests on").

Findings: HM-P0-load-20.

## Surface 5 — CI, release and settings (R5)

Measured with `gh api` GET, 2026-11-30:

- Branch protection on `main`: required checks `build`, `lint`,
  `test (ubuntu-latest|macos-latest|windows-latest)`, `codeql (go)`,
  `security (vuln + licenses + secrets)`, all app 15368, strict;
  `enforce_admins` on; conversation resolution on; force-push and deletion
  off; **no required pull request** (`required_pull_request_reviews`
  absent); **`coverage` and `fuzz-smoke` not required**.
- Ruleset 28322321 `release tags`: `refs/tags/v*`, creation, update,
  deletion, non-fast-forward; bypass repository role 5 (admin) `always`.
- Actions: `allowed_actions: selected`, GitHub-owned plus
  `dependabot/fetch-metadata@*`, `softprops/action-gh-release@*`;
  `sha_pinning_required: true`; default workflow permissions `read`, cannot
  approve reviews.
- Immutable releases on; private vulnerability reporting on; secret scanning
  and push protection on, non-provider patterns and validity checks off;
  Dependabot alerts on, security updates on; 0 open code-scanning and 0
  open secret-scanning alerts; collaborators: the owner only; 0 Actions
  secrets, 0 environments; squash-only, auto-merge on, delete branch on
  merge; 25 tags `v0.1.0`…`v0.10.1`, 0 releases.
- Workflows: every `uses:` is SHA-pinned (`ci.yml:38-39`, …;
  `codeql.yml:32-46`; `dependabot-auto-merge.yml:29`;
  `release-on-tag.yml:27`); the Dependabot gate checks author and actor
  (`dependabot-auto-merge.yml:22-24`), checks nothing out, and excludes the
  family modules (`:37-42`).

Findings: HM-P0-sup-20 … -24.

## Surface 6 — logs and error text (R2 into B5)

The module logs nothing itself (`grep slog\.|log\.` over non-test files:
none). Peer text reaches the consumer through `Verdict.Reason`
(`plan.go:321-323`, `:328`, `:348`, `:394`; `options.go:142-144`),
`BuildError.Error` (entity key, `plan.go:52-57`), the lock port's errors
(`rowports.go:55`, `:96`, `:105`), `StatusError.Message`
(`binding.go:321`) and `Discard` (`plan.go:306`). Findings:
HM-P0-data-20, -21.

## Findings

| ID | Severity | Where | Claim | M/I | Hold |
| --- | --- | --- | --- | --- | --- |
| HM-P0-bound-20 | low | `binding.go:59-95`, `:79-93`; `value.go:171-187`; generated `b.match` per attribute (`rows_gen.go:850-890`, 100 calls) | `Apply` re-evaluates every `when` against the Description on each call, copying each `[]any` attribute list; `Map` bounds no list but ModeSelect's. A climate with 100 000 `modes`: 34 ms and 12.8 MB per `Apply` (10 000: 4.2 ms, 1.3 MB; 4: 29 µs, 3.2 KB); about 12× the list's JSON size per state change | M | **hold** |
| HM-P0-state-20 | low | `value.go:348-368`; generated `conv[int16]` etc. | Out-of-range numbers saturate at the Go type's bounds, not the attribute's constraint: 1e300 °C and 1000 °C both read 327.67 °C with no error; −1e300 becomes −32768 (the nullable sentinel) and go-fabric refuses the whole cluster `Set` (`MeasuredValue -32768 outside -32767..32767`), so one bad attribute can hold back the cluster's other attributes in that patch | M (sensor), I (other attributes) | no |
| HM-P0-state-21 | low | `plan.go:204` (`binding.entity` is the consumer's value); `options.go:253-259`, `:204`; `model.Basic.Description` is a public field | Everything `Map` checked is read live again in `Apply`: a Description changed in place after `Map` is used unchecked. Measured: a select mapped with 2 options, its options then set to 300, state `o257` → `CurrentMode` 1 (uint8 wrap, the `//nolint:gosec` claim at `:256` no longer holds); units, setpoint bounds and `when` results likewise | M | no |
| HM-P0-state-22 | low | `plan.go:191-258`, `:475-488` | Two entities with one key in one `Map`: both get endpoints and devices, `p.bindings` keeps the last; `Apply("t")` updates only the second (humidity got the temperature value), the first device is never updated and nothing reports it | M | no |
| HM-P0-cmd-20 | low | `binding.go:283-300`, `:326-349`, `:380-386`; generated handlers return `resp, err` with `err` nil and `OnWrite` returns nil (`rows_gen.go:917`); `rowports.go:99-103` | `emit` has no outcome: a `when` miss, an enum value outside the row's map (e.g. a `SystemMode` the row does not name) or a payload that does not marshal drops the command silently, the controller gets success and no `Discard` is reported. The consumer's restore after a failed command (go-ha2fabric `command.go:34-44`) never runs, so the controller's value stays on the device until the next state; `LockInvoke` returns nil, so the DoorLock server records a lock operation that was never sent | I | no |
| HM-P0-data-20 | low | `plan.go:321-323`, `:328`, `:348`; `options.go:142-144`, `:170`; `plan.go:52-57`; `rowports.go:55-105`; `binding.go:321` | Peer strings enter `Verdict.Reason` and error text unquoted: a `device_class` of `"evil\x1b[2J\nINFO forged"` yields `no row for platform sensor with device_class evil␛[2J⏎INFO forged`; `{device_class}` is substituted into reasons and caveats; `fmt.Sprint(raw)` of `min_temp`/`max_temp` (any length of numeric string) into the setpoint reason; the entity key into errors. A consumer that logs these with a text logger gets forged lines | M | **hold** |
| HM-P0-data-21 | low | `options.go:64-76` ("s is valid UTF-8"), `:210`, `:238-242`; `plan.go:431`, `:461` | Invalid UTF-8 and control characters pass into Matter strings: select name `S\xff`, option `a\xff` and `""`, serial `SN\xff\xfe` and `SN\x00\x01\x1b[2J`, vendor `Ac\xffme` all build without error; `cut` keeps a trailing invalid byte (`cut("ab\xff\xfe…",3)` = `"ab\xff"`). Matter char strings are UTF-8; what go-fabric encodes and a controller does with it is not measured | M (build), I (wire) | no |
| HM-P0-load-20 | low | `internal/rowfile/rowfile.go:348-350` | One `Decode` per file: a second YAML document is ignored silently. `button.yaml` + `---\nplatform: evil\nrows: []` parses as `button`, no error; rows after a `---` are read by a reviewer but never generated. `Load` also globs only `*.yaml` (`:316`), so a `*.yml` row file is skipped | M | no |
| HM-P0-sup-20 | low | branch protection (required checks); `dependabot-auto-merge.yml:30-43` | `coverage` and `fuzz-smoke` are not required checks while Dependabot auto-merges minor and patch bumps of non-family modules — `gopkg.in/yaml.v3`, the generator's parser and `FuzzParse`'s subject, among them | M | no |
| HM-P0-sup-21 | low | `release-on-tag.yml:3-13`, `:23`; ruleset 28322321 | The release workflow runs on any tag (`'**'`) with `contents: write`, while the ruleset covers `v*` only; its job is `if: false`, so today it is inert, but it is the template the first release will enable: no check that the tag is on `main`, `cancel-in-progress` on a tag, and the sibling template uses the Go cache and `softprops` in a write job | M | no |
| HM-P0-sup-22 | low | `actions/permissions/selected-actions` | `softprops/action-gh-release@*` is allowed and used by no workflow here (go-hamqtt decision 78 removed it there) | M | no |
| HM-P0-state-23 | note | `value.go:195-197`, `:330-335` | `toFloat` accepts `json.Number("NaN")`, `"Inf"`, `"-Inf"`, `"infinity"` (strings and floats refuse them); `+Inf` then clamps to a row's `max` in `convertIn` and passes as finite. `encoding/json` never produces such a `json.Number`, so only a consumer-built value reaches it | M | no |
| HM-P0-state-24 | note | `value.go:230-239`; `binding.go:118-142` | `toInt` truncates (2.9 → 2) and converts out of range implementation-defined (`toInt(1e300)` = MinInt64, ok); `supported_features: -1` claims every flag of the platform | M | no |
| HM-P0-bound-21 | note | `ports.go:57-112` | Without `WebRTCSessionBounds` a camera's WebRTC sessions are unbounded (go-fabric: 0 is no bound); the docs of `Options.Ports` and `WebRTCSessionBounds` do not say that the default lets a controller open sessions without limit. The one consumer sets bounds | I | no |
| HM-P0-cmd-21 | note | `rows/lock.yaml`; `rowports.go:86-106` | A bridged lock serves no PIN: `RequirePINforRemoteOperation` is not declared, the controller's PIN never reaches Home Assistant, and the payload carries no `code`, so a Home Assistant lock with `code_format` refuses the call (with success already answered, HM-P0-cmd-20). Any controller with Operate on the bridge unlocks a lock without a code. As matter-hub does; not documented as a property of the mapping | I | no |
| HM-P0-conc-20 | note | `plan.go:676-685` | `Close` removes only the `watch` hooks; command handlers, `OnWrite`, the ModeSelect handler and the lock port stay live on the devices and keep calling `fn` after `Close`; `fn` is not cleared | I | no |
| HM-P0-err-20 | note | `value.go:107-131` | `catalogTables` swallows a load error: a failing embedded table leaves defaults or features empty and silently changes every verdict and `when` that reads them. Embedded data, so practically unreachable; a test or a panic would make it loud | I | no |
| HM-P0-sup-23 | note | `ci.yml:19-21`, `:59-79`, all `setup-go`; `codeql.yml:20-22`, `:32`, `:36` | `cancel-in-progress` on `main` pushes; no `timeout-minutes`; `GO_VERSION` by hand, not `go-version-file`; Go cache on in the `security-events: write` job; `checkout` v7.0.0 in CodeQL beside v7.0.1 elsewhere; credentials persisted (no `persist-credentials: false`); the required check is named "secrets" but no secret scan runs (`:78-79`), and `fetch-depth: 0` is kept for it | M | no |
| HM-P0-sup-24 | note | `dependabot.yml:11-12`, `:32-33`; no `.github/CODEOWNERS`; settings | `reviewers` instead of `CODEOWNERS` (go-modbus MB-P1-sup-55); no required pull request on `main`, unlike go-hamqtt's 0-approval rule; secret scanning's non-provider patterns off; ruleset bypass for admin `always` | M | no |
| HM-P0-doc-20 | note | `README.md`; no `SECURITY.md` | No security statement: which inputs are peer data (Home Assistant entity data, controller values), that `Verdict.Reason` and errors carry peer text, that a Description must not change after `Map`, that callbacks run inline, that a host without bounds is unbounded, how to report (private vulnerability reporting is on) | M | no |

Counts: high 0, medium 0, low 11, note 9 (20). Held: 2.

### Details and proposed fixes

**HM-P0-bound-20 — low, hold.** Precondition: an entity whose attributes
carry a long list (any integration, or an MQTT discovery payload in
go-hamqtt-based sources), up to what the consumer's transport admits.
Probe `zz_probe4_test.go`: climate with `modes` of 4 / 10 000 / 100 000
entries, `Apply` 29 µs / 4.2 ms / 34 ms and 3.2 KB / 1.3 MB / 12.8 MB per
call, 51 allocations each (the lists are copied by `list`, `value.go:175-182`,
once per `b.match`); `Map` 237 ms at 100 000. Fix: the Description is fixed
per binding (or snapshotted, HM-P0-state-21), so evaluate every
description-only `When` once at `Map`/`Build` and keep the results on the
binding; bound list lengths at `Map` (a verdict above a limit, e.g. 1 024
entries, as ModeSelect's 255). Standing guard: an allocation test that
`Apply` does not grow with a list attribute's length.

**HM-P0-state-20.** Fix: clamp to the attribute's constraint from
go-fabric's schema, or null a value outside it (a reading of 1000 °C is
not 327.67 °C); never produce a nullable type's sentinel. Guard: a fuzz
target over `Apply` for every row asserting no `Set` error from a finite
input (phase 0 fuzz plan), plus the edges ±1e300, ±max+1.

**HM-P0-state-21.** Fix: copy the Description at `Map` (the binding owns a
snapshot; a changed description is a new `Map`, as go-ha2fabric already
re-maps on a registry change), or re-check in `Apply` (index > 254 → mode
0). Document either. Guard: the probe as a test.

**HM-P0-state-22.** Fix: `Map` refuses a second entity with a key already
planned (a verdict "duplicate key"), as it refuses other unmappable
inputs. Guard: test.

**HM-P0-cmd-20.** Fix: `emit` returns whether it delivered; the generated
handler answers the row's refusal status (or INVALID_COMMAND /
CONSTRAINT_ERROR) when not, `OnWrite` returns a `StatusError` so the write
is refused, and `LockInvoke` returns an error; or, where success must
stand, report a `Discard`. Phase 2 X2 writes the failing test (a
`SystemMode` outside the row's map through `fabrictest`).

**HM-P0-data-20 — low, hold.** Fix: quote peer text in reasons and errors
(`%q`) or pass it through one sanitiser at the boundary (control
characters escaped, length bounded); document on `Verdict.Reason` and
`BuildError` that they carry peer text. A constant barrier keeps CodeQL
quiet (lesson "CodeQL taint"). Guard: a test over every reason path with a
control-character `device_class`, unit and key.

**HM-P0-data-21.** Fix: `cut` makes its input valid (`strings.ToValidUTF8`)
and drops C0/C1 controls before it cuts; an empty label gets a fallback as
the description does (`options.go:211-213`). Ask go-fabric whether its
encoder refuses invalid UTF-8 (upstream question). Guard: fuzz `cut` (valid
UTF-8 out, ≤ n bytes).

**HM-P0-load-20.** Fix: decode a second time and require `io.EOF`; glob
`*.yml` too or refuse it. Guard: `FuzzParse` seed with a second document.

**HM-P0-sup-20 … -22** — settings calls for the owner (none run):

```sh
# sup-20: coverage and fuzz-smoke required (the full list, lesson "Required checks")
gh api -X PATCH repos/SukramJ/go-hamapping/branches/main/protection/required_status_checks \
  --input - <<'EOF'
{"strict": true, "checks": [
 {"context": "build", "app_id": 15368}, {"context": "lint", "app_id": 15368},
 {"context": "test (ubuntu-latest)", "app_id": 15368},
 {"context": "test (macos-latest)", "app_id": 15368},
 {"context": "test (windows-latest)", "app_id": 15368},
 {"context": "codeql (go)", "app_id": 15368},
 {"context": "security (vuln + licenses + secrets)", "app_id": 15368},
 {"context": "coverage", "app_id": 15368}, {"context": "fuzz-smoke", "app_id": 15368}]}
EOF

# sup-22: softprops off the allow-list (go-hamqtt decision 78)
gh api -X PUT repos/SukramJ/go-hamapping/actions/permissions/selected-actions \
  --input - <<'EOF'
{"github_owned_allowed": true, "verified_allowed": false,
 "patterns_allowed": ["dependabot/fetch-metadata@*"]}
EOF

# sup-24 (optional): require a pull request with 0 approvals, as go-hamqtt
gh api -X PATCH repos/SukramJ/go-hamapping/branches/main/protection/required_pull_request_reviews \
  -F required_approving_review_count=0 -F dismiss_stale_reviews=false -F require_code_owner_reviews=false
```

If `required_pull_request_reviews` is absent, the PATCH endpoint answers
404; the owner's call is then a `PUT …/branches/main/protection` with the
full current body plus the review block (read it back first). sup-21 is a
file change: restrict the trigger to `v*` and, until a release exists,
delete the workflow or keep it with no write permission; when the release
job comes, release only from a commit on `main` (go-mqtt `c30d9f8`), no Go
cache in the write job, `cancel-in-progress: false`, `timeout-minutes`.
sup-23 and -24 are file changes in phase 3 (concurrency per event,
`timeout-minutes`, `go-version-file`, `cache: false` in CodeQL,
`persist-credentials: false`, one `checkout` pin, the security job's name
or a gitleaks step, `CODEOWNERS`).

## Not findings (checked, holds)

- Controller fields are typed and constrained by go-fabric; no string or
  list from a controller reaches a payload; JSON keys are row constants;
  `derive` stays finite at the x/y edges (M).
- `StatusError.Message` is not sent to the controller (go-fabric
  `contract/status.go:28-29`).
- yaml.v3 refuses duplicate keys in block and flow mappings (M); unknown
  fields are refused (`KnownFields(true)`).
- Generated code quotes every row string; identifiers are checked before
  they are written (I for completeness).
- Unknown units, empty or over-long ModeSelect lists and impossible
  thermostat bounds are refused at `Map` with a verdict (M for units).
- NaN and ±Inf as float or string never reach a `Set` (M for the helpers).
- The Dependabot gate checks out nothing, gates on author and actor and
  excludes the family; every action is SHA-pinned; default token `read`.

## Consumer notes (decision 88; issues or lift-wave items there)

- go-ha2fabric logs every `Discard` at Info (`internal/bridge/command.go:51-54`):
  a controller can drive that log at its command rate.
- go-ha2fabric's restore (`command.go:34-44`) depends on `OnChange` being
  called; HM-P0-cmd-20's silent drops bypass it.
- go-ha2fabric calls `OnChange` after `Build` (`internal/bridge/bridge.go:1214-1224`);
  a command in between is dropped with success (`plan.go:649-656`), harmless
  as long as the devices are served only after both (not checked).

## Questions for the owner

1. **HM-P0-bound-20 / -state-21: the Description at `Map`.** (a)
   **Snapshot the Description at `Map` and evaluate description-only
   `when`s once; bound attribute lists at `Map` with a verdict**
   (recommended: removes the per-`Apply` cost and the stale-check class in
   one change; a changed description is a re-`Map`, which the consumer
   already does). (b) Keep reading live, add bounds checks in `Apply` only.
   (c) Document "do not mutate after `Map`" only.
2. **HM-P0-state-20: an out-of-range value.** (a) **Null it** (recommended:
   unknown is honest, and no sentinel can reach go-fabric). (b) Clamp to the
   attribute's constraint. (c) Keep saturating at the Go type.
3. **HM-P0-cmd-20: a command the row cannot deliver.** (a) **Refuse it with
   a status (and `LockInvoke` an error)** (recommended: the controller's
   view stays true and the consumer needs no restore). (b) Answer success
   and report a `Discard`. (c) Keep success silently. Option (a) changes
   what controllers see for edge values: a behaviour change with a
   `changelog.md` line.
4. **HM-P0-sup-20 / -22 / -24: the settings calls above.** (a) **Run all
   three** (recommended: the gates match `CLAUDE.md`'s local guard set and
   the family's allow-list). (b) sup-20 and -22 only. (c) None now, phase 3.
5. **HM-P0-cmd-21: locks without a code.** (a) **Document it in the README
   and `docs/by_design.md` (bridge ACL is the control)** (recommended). (b)
   Map a lock with `code_format` as unmappable. (c) Serve
   `RequirePINforRemoteOperation` and forward the PIN as `code` (a new row
   behaviour, needs the reference read).

## Not done

- The two failed CI runs and the timing sweep (evidence agent's part).
- Whether go-fabric's encoder or a controller refuses invalid UTF-8 in a
  served string (HM-P0-data-21's wire side).
- HM-P0-cmd-20 not reproduced through `fabrictest`; phase 2 X2.
- No completeness proof that every unquoted identifier in `gen.go` is
  checked; phase 1 G.
