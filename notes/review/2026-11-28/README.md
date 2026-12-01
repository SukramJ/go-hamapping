# Whole-codebase review, November 2026

Owner decision 2026-11-28: the five libraries under `sukramj.dev`
(go-ha-catalog, go-modbus, go-mqtt, go-hamqtt, go-hamapping) get a review
modelled on go-fabric's Review II (`go-fabric/notes/review/2026-11-13/`) as
go-fabric-ui and go-ha2fabric adapted it. Goal: every weakness found and
eliminated, over every aspect. This repository is the fifth and last, after
go-ha-catalog, go-modbus, go-mqtt and go-hamqtt (decision 2, bottom-up);
after it come the one consumer lift wave and the go-fabric-server audit
(decisions 3, 5).

go-hamapping maps Home Assistant's vocabulary, as go-hamqtt's `model`
carries it, onto go-fabric's device kit and back (`doc.go:4-14`). `Map`
plans a device's entities: per entity a `Verdict` and, for a mapped one,
an `Endpoint` with the device type and the typed cluster declarations of
its row (`plan.go:191`); `Plan.Build` constructs the kit devices
(`plan.go:468`); `Plan.Apply` carries an entity's state onto them as typed
`Set` calls (`plan.go:583`); `Plan.OnChange` hands a controller's command
or write back as a `model.Command` (`plan.go:643`). The table is data:
`rows/<platform>.yaml`, 67 rows over 21 platforms, generated into
`rows_gen.go` by `internal/gen` (`doc.go:16-20`), each row citing
go-fabric, matter.js, go-ha-catalog and Home Assistant core. Its peer is
Home Assistant's entity data (decision 6): the states, attributes,
descriptions and registry fields a consumer hands to `Map` and `Apply`;
and, on the Matter side, what a commissioned controller writes and invokes
through go-fabric (open question 5). The weight of this review is the
state path from Home Assistant into typed Matter attributes, the command
path from a controller into a Home Assistant service payload, the
generator that turns rows into code, and every row checked against the
references it cites.

This file is the plan. It holds no finding. Every statement about the code
carries a `file:line` read at the baseline; every size is measured or says
it is an estimate. Line references into this repository's files, `CLAUDE.md`
included, stay at that baseline (`git show db67a3e:<file>`) as the review
moves the files; `decisions.md` cites the same way (as go-hamqtt
HQ-P3-doc-59). Written 2026-11-30, after go-hamqtt v0.42.0's release.

## Pins and baseline

| Pin | Value | Source |
| --- | --- | --- |
| Baseline HEAD | `db67a3e701e445e38d7c6704286c1c88e6540eac` (origin/main after #55, 2026-11-29) | `git rev-parse origin/main` |
| Review branch | `review/p0`, worktree `../go-hamapping-review` (local, no upstream; push with `-u origin review/p0`) | — |
| Version | `v0.10.1` plus one commit (`v0.10.1-1-gdb67a3e`: #55 Dependabot gate); `changelog.md:7` "Unreleased" empty, `:9` `[0.10.1] - 2026-11-29`. Tags are pushed by hand: no GitHub release exists, `release-on-tag.yml:23` is `if: false` | `git describe --tags`, `gh release list` |
| Module | `sukramj.dev/go-hamapping` (`go.mod:1`); repository `github.com/SukramJ/go-hamapping`; Apache-2.0 (`doc.go:1`); v0 | `go.mod`, `git remote` |
| Go | `1.27.4` (`go.mod:3`); the workflows set `GO_VERSION: "1.27.4"` by hand (`ci.yml:25`), not `go-version-file` | — |
| Dependencies | `gopkg.in/yaml.v3 v3.0.1`, `sukramj.dev/go-ha-catalog v0.4.0`, `sukramj.dev/go-hamqtt v0.41.0`, `thingfabric.dev/go-fabric v0.30.0` (`go.mod:6-11`); 13 indirect, from go-fabric's graph (`:13-26`) | `go.mod` |
| New tags below | **go-hamqtt v0.42.0** (`2c2ab6b`, 2026-11-30); this module imports only its `model` (7 files). **go-ha-catalog v0.5.0** (`ba61521`, 2026-11-29), breaking: every `Load*` a deep copy per call, `Platforms()` a function, `…Pm4` → `…PM4`, `""` a unit, `Exclusive`/`Inclusive` groups; `SnapshotVersion` 2026.11.3. **go-fabric v0.31.0** (2026-11-29): additive (`fabrictest.FailNodeLoad`, `Identify.MatterQuiesce`) | each `CHANGELOG.md` at its tag |
| Trial lift (measured 2026-11-30, scratch copy, not committed) | the three bumps together: `go build`, `go vet` and `go test ./...` green; `make generate` leaves `rows_gen.go` and `docs/rows.md` byte-identical; `.golangci-deprecated.yaml` (SA1019, generated code and tests included): 0 issues | scratch run |
| Home Assistant core | Rows cite `home-assistant/core` at **2026.10.3** (55 citations with `@2026.10.3`, e.g. `rows/climate.yaml:12`); the family reference is 2026.11.3 (go-hamqtt decision 59). Open question 4 | `grep` |
| go-fabric citations | at nine versions, `v0.11.0` … `v0.30.0` (`@v0.15.4` 38 times, `@v0.18.0` 8, `@v0.27.0` 6, …), against a pin of v0.30.0. Open question 4 | `grep -o '@v…' rows/` |
| matter.js, home-assistant-matter-hub | `@862ad75f` (81) and `@664575a` (33) | `grep` |
| Consumers | **one**: go-ha2fabric at **v0.10.0** (`go.mod:8` on `origin/main`, fetched 2026-11-30), seven production files. No other sibling requires the module; `README.md:13-14` names "the `go-*2mqtt` daemons that embed go-fabric in process" as a second consumer | `git show origin/main:go.mod` in each sibling checkout |

Reviewers read go-ha-catalog, go-hamqtt and go-fabric at their tags (from
the module cache), Home Assistant core from the pinned export (open
question 4), and go-ha2fabric as a `git archive origin/main` export, never
a sibling checkout's working tree.

## Owner decisions

`decisions.md` carries them: rows 1–20 are the family decisions of
2026-11-28 and 2026-11-29, copied verbatim from go-hamqtt's (and through it
go-mqtt's and go-ha-catalog's) `decisions.md`; its section "Reading for
go-hamapping" says which rows bind here and how. Decisions of this review
continue the family numbering at 86 (go-hamqtt ended at 85).

| Decision | Choice |
| --- | --- |
| Cut | **Five phases** (decision 1): 0 basis with threat model and fuzz, 1 package pass, 2 flows and adversarial, 3 architecture, tests, docs and supply chain, 4 convergence |
| Order | Last of the five (decision 2): this review reads against go-hamqtt v0.42.0 and go-ha-catalog v0.5.0, and against go-fabric v0.31.0; when the pins move is open question 1 |
| Releases | **One tag at the end** (decision 3); then the consumer lift wave, of which go-ha2fabric is this module's only consumer |
| API | **Breaks allowed** (decision 4), each with a `changelog.md` line and a migration note; v0, so a break is a minor bump; the version is open question 2 |
| Trust | **The caller trusted, the peer not** (decision 6): the consuming daemon and its `Options` are trusted; Home Assistant's entity data (states, attributes, descriptions, registry fields) is not; whether a commissioned Matter controller's writes and command fields are a peer here is open question 5 |
| Process | As go-ha2fabric (decision 7): Opus for every role (owner rule of 2026-11-24 in place of Fable, also where this repository's `CLAUDE.md` names Fable), at most five agents per phase for review and verification, at most two implementers, no sub-agents in implementer briefs, one fresh session per phase, one fix pull request per phase (squash, auto-merge), open security items held back, owner questions as a wizard. This repository's `CLAUDE.md` adds its own rules (section "Method per phase") |
| Supply-chain settings | Applied here in the family sweep (decisions 9, 10, 19), with gaps measured below; phase 0 reads them back and closes the gaps by exact `gh api` calls after the owner approves them |

## What is in this directory, and what is not

The plan (this file), the owner's decisions (`decisions.md`), the threat
model (`threat-model.md`, phase 0), the dispositions of every finding
(`phase-<N>-register.md`) and the working reports
(`phase-<N>-<unit>.md`). Inventories go to
`notes/reads/read-review-p<N>-<unit>.md` (this repository's place for
reads, `CLAUDE.md`, "Token use").

A report that mentions a security item still open is not committed until the
pull request that fixes it; the register then says how many rows are held
back. Meanwhile held files live in `held/` of the review worktree, untracked
and listed in `.git/info/exclude` of the main checkout (added 2026-11-30,
line 7). Commit subjects, `changelog.md` and migration notes describe a
held fix by its behaviour, never by the attack.

## The tree the phases are sized from

Measured at the baseline with `git ls-files | xargs wc -l`: 117 tracked
files, 29 416 lines, of which `notes/` 27 files and `docs/reports/` 2 files
are 9 188.

| Area | Files | Lines | Read by |
| --- | --- | --- | --- |
| Runtime, the state and command paths: `plan.go` 688, `binding.go` 464, `value.go` 358, `options.go` 270, `row.go` 268, `ports.go` 130, `rowports.go` 106, `measure.go` 76, `events.go` 68, `doc.go` 26 | 10 | 2 454 | phase 1 R |
| Generator and row loader: `internal/gen/gen.go` 1 444, `keys.go` 315, `defs.go` 135, `internal/gen/cmd/main.go` 52, `internal/rowfile/rowfile.go` 794 | 5 | 2 740 | phase 1 G |
| Generated: `rows_gen.go` | 1 | 5 532 | phase 1 G through the generator and the drift check; phase 1 T for what a row becomes |
| The table: `rows/*.yaml`, 21 platforms, 67 rows, 294 row citations | 21 | 2 030 | phase 1 T |
| `script/coverfloor` (`main.go` 135, `floors.txt` 6) | 2 | 141 | phase 1 G |
| Tests (`*_test.go`): root 21 files 3 723, `internal/gen` 374, `internal/rowfile` 243, `internal/arch` 138, `internal/gen/cmd` 48 | 25 | 4 526 | phase 3; phase 1 reads the tests of its unit |
| `README.md` 167, `CONCEPT.md` 124, `changelog.md` 656, `CLAUDE.md` 154, `docs/rows.md` 393, `docs/by_design.md` 264, `AI_POLICY.md`, `CLA.md`, `THIRD-PARTY-NOTICES.md`, `LICENSE` | 10 | 2 152 | phase 3 |
| `.github/` (4 workflows 262, `dependabot.yml` 41, issue template), `Makefile` 76, `.golangci.yaml` 114, `.golangci-deprecated.yaml` 22, `.gitattributes`, `.gitignore`, `.claude/settings.json` | 12 | 561 | phase 3 |
| `go.mod`, `go.sum` | 2 | 92 | phase 0 (the lift) |

Hand-written production code is 5 194 lines (runtime 2 454, generator and
loader 2 740) plus 141 of the coverage tool; 2 030 lines of rows generate
5 532 lines of code; tests are 4 526 lines, under the production code. One
fuzz target exists, `FuzzParse` of the row loader
(`internal/rowfile/rowfile_test.go:226`); none of the 25 test files calls
`t.Parallel()`.

Facts the cut rests on, read at the baseline:

- **Rows are build-time data.** `gopkg.in/yaml.v3` and `internal/rowfile`
  are imported only by `internal/gen` and tests (`grep`); the runtime
  reads the generated `rows` table (`plan.go:688`), so a row file is a
  supply-chain input, not a runtime peer. The loader refuses a row
  without `cites` (`CLAUDE.md`, "Citations" row); `FuzzParse` asserts that
  a parsed file also passes `Check` (`rowfile_test.go:236-241`).
- **The state path.** `Apply` takes the plan's lock only to look up the
  binding (`plan.go:583-587`), then sets reachability (`:595-598`) and
  writes typed values from `model.State` through the generated per-row
  code. A state is read by `lookupState` (`value.go:37`: `state`, a
  dotted path through nested maps `:59`, then `Extra`), converted by
  `toFloat`/`toInt`/`toText` (`:162`, `:201`, `:215`), units by `convert`
  and `convertIn` (`:250`, `:255`), integers by the generic `conv`
  (`:319`), rounding `:342`. Options lists are bounded to ModeSelect's 255
  modes and 64-byte labels (`options.go:83-84`, `:185`); strings are cut
  at a UTF-8 boundary (`options.go:68`).
- **The command path.** A controller's command or write reaches
  `binding.emit` (`binding.go:288`), is gated by the row's `when`
  (`:290`), rendered by `render` (`:331`: one raw value through `format`,
  or a JSON object built by `setPath` and `derive`, `json.Marshal` at
  `:352`) and delivered as `model.Command` (`:298-305`, `send`
  `options.go:60`); a refused command becomes a `contract.StatusError`
  whose message names the row, cluster, command and key (`binding.go:318`).
- **Catalog loads per call** (go-ha-catalog CR-P1-api-155, carried to the
  lift): `catalogDefault` calls `hacatalog.LoadMQTT` (`value.go:85`) and
  `features` calls `hacatalog.LoadFeatures` (`binding.go:135`) on every
  call. `catalogDefault` is reached from `extra` (`value.go:76-80`), which
  `matches` calls for every `when: {extra: …}` (`binding.go:84`), which
  `applies` calls for every attribute with a `when` on each `Apply`
  (`binding.go:171-172`), and `emit`/`refuse` on each command
  (`:290`, `:321`). Under v0.5.0 each `LoadMQTT` is a deep copy (0.33 ms
  and 287 KB, go-ha-catalog's `BenchmarkLoadMQTTClone`). `internal/gen/keys.go:298`
  loads once per generation (build time).
- **Locks.** `Plan.mu` (`plan.go:129`) guards the bindings, the built flag
  and the callbacks (`:469`, `:570`, `:584`, `:644`, `:650`, `:662`,
  `:668`, `:678`); each binding has its own `mu` for event baselines
  (`binding.go:52-53`, `events.go:42-53`, `:65-67`). `deliver` and
  `deliverDiscard` copy the callback under `Plan.mu` and call it outside,
  inline in the controller's request (`plan.go:649-674`, "must not
  block" `:658-660`); `Close` only runs the unsubscribe functions (`plan.go:677-685`).
  `measure` hands go-fabric a value-changed callback with an unsubscribe
  (`measure.go:40`).
- **Ports.** Some clusters run on interfaces the consumer implements
  (`Options.Ports`, `README.md:119`): door lock (`rowports.go:40-86`),
  WebRTC and camera streams (`ports.go:70-130`, `WebRTCSessionBounds`,
  `WebRTCSessionEviction`).
- **Architecture guard.** `internal/arch.TestImports` (`arch_test.go:54`)
  holds that non-test code imports only go-fabric's `device`, `contract`,
  `schema`, `eligibility` and the `<cluster>def` packages (`CLAUDE.md`,
  "Rules").
- **Gates.** `make ci` is build, vet, test, lint (gofumpt, golangci-lint,
  `go mod tidy -diff`, `go mod verify`) and `deprecated-check`
  (`Makefile:74`); `race` separately (`:24`); `cover-check` runs
  `script/coverfloor` over a `-coverpkg=./...` profile against per-package
  floors (`Makefile:64-68`; `floors.txt`: root 75, `internal/gen` 88,
  `internal/gen/cmd` 55, `internal/rowfile` 85); `fuzz-smoke` is
  `FuzzParse` alone (`Makefile:70-72`), 20 000 executions in CI
  (`ci.yml:121`); `vuln`, `licenses` (`:50`, `:58`). `Makefile:3` pins
  gofumpt v0.12.0 and `fmt-check` calls a bare `gofumpt` (`:31`).
- **CI shape.** Six jobs, `lint`, `security`, `test` (ubuntu, macOS,
  Windows, `-race -timeout=300s`, `ci.yml:86-97`), `coverage`,
  `fuzz-smoke`, `build` with the generated-rows drift check
  (`:123-137`); `cache: true` in every `setup-go` (`ci.yml:42`, `:69`,
  `:93`, `:107`, `:119`, `:131`; `codeql.yml:36`); concurrency cancels in
  progress on every ref, `main` included (`ci.yml:19-21`); no
  `timeout-minutes`.
- **Release.** `release-on-tag.yml` runs on any tag (`'**'`, `:5-6`) with
  `contents: write`, and its one job is disabled (`:23`, "until the first
  release"); ten tags `v0.x` exist without a GitHub release.
- **Repository settings** (measured with `gh api`, 2026-11-30): required
  checks `build`, `lint`, `test` × 3, `codeql (go)`, `security (vuln +
  licenses + secrets)`, all app 15368, strict; **`coverage` and
  `fuzz-smoke` are not required**; `enforce_admins` on; no required
  review; ruleset `release tags` (tag, active); `allowed_actions:
  selected` (GitHub-owned plus `dependabot/fetch-metadata@*`,
  `softprops/action-gh-release@*`, which nothing here uses),
  `sha_pinning_required: true`; immutable releases on; auto-merge and
  squash only; secret scanning and push protection on; 0 open
  code-scanning alerts.
- **Dependabot.** The gate merged as #55 (`dependabot-auto-merge.yml`,
  family modules excluded `:38`); `reviewers` in `dependabot.yml` for
  both ecosystems (go-modbus MB-P1-sup-55: `CODEOWNERS` instead).
- **Flakes in CI** (84 `ci` runs since 2026-10-24, 38 on `main`): no
  failure on `main`. Two failed `ci` runs elsewhere: `test
  (windows-latest)` on `h1/rows` (run 40155027229, 2026-10-25) and
  `govulncheck` on `chore/go-fabric-v0.22.0` (run 43194010124,
  2026-11-12); phase 0 reads both.
- **The consumer's reach** (`git grep` on go-ha2fabric `origin/main`,
  production files): `Map`, `Plan`, `Options`, `Verdict`, `StableKey`,
  `BuildError`, `Discard`, `WebRTCSessionBounds`, `WebRTCSessionEviction`
  and 31 `Method…` constants, in seven files. go-ha2fabric has a citation
  checker, `script/cite`, that pins its go-fabric and go-hamapping
  citations to `go.mod`'s version (go-ha2fabric decision 61); go-hamqtt
  has `script/citecheck` for core citations (with a known gap: a
  follow-on range after a word, go-hamqtt `phase-4-register.md`).
- **Citations.** 294 in rows (`cites:` lists); 166 more `file:line`
  references to go-ha-catalog data or code in `.go` files and docs; the
  go-ha-catalog ones name no version and point into v0.4.0's
  `data/*.json`, whose lines v0.5.0 moves.
- **Docs.** `CLAUDE.md:9` states "v0.10.1 (go-fabric v0.30.0)";
  `README.md:13-14` names two consumers where one is measured.

Carried in from the sibling reviews, each checked here in phase 0 or 3 and
recorded with its outcome (not findings until a reviewer reads them at this
baseline): go-ha-catalog CR-P1-api-155 (load once, above) and CR-P1-sup-03
(the Go cache in jobs that hold a write token: `release-on-tag.yml` holds
`contents: write`); go-modbus MB-P1-sup-52 (concurrency per event,
`timeout-minutes`), -sup-55 (`CODEOWNERS` instead of Dependabot
`reviewers`), -sup-56 (release only from a commit on `main`); go-mqtt's
release from `main` by `gh` (go-mqtt `c30d9f8`) and its `fuzz-smoke` over
every package with a target; go-hamqtt decision 78 (`softprops` off the
allow-list), decision 81 (a nested `notes/go.mod` keeps `notes/` out of the
module zip, "a family-wide pattern to carry to the other libraries later";
open question 6), its `go-version-file` and its citation guard; go-hamqtt's
lift-wave items name go-hamapping only as green under v0.42.0
(go-hamqtt `phase-4-register.md`, "api-180"). The lessons of the earlier
runs in `decisions.md`, section "Lessons carried in", apply to every fix
wave.

## Phases

| Phase | Content |
| --- | --- |
| 0 Basis | Pin the baseline (above). **The lift** (open question 1): go-hamqtt v0.42.0, go-ha-catalog v0.5.0 and go-fabric v0.31.0, the catalog loaded once (CR-P1-api-155, `value.go:85`, `binding.go:135`), no deprecated identifier (`make deprecated-check`), `make generate` byte-identical, every go-ha-catalog line citation re-pointed at v0.5.0's data. Mechanical evidence, each with HEAD and a summary line, run by the coordinator: `make ci`, `make race`, `make cover-check` with a statement-weighted re-measure beside it, `make vuln licenses`, `make generate` drift, `GOARCH=386 go test ./...`, `go test -race -count=50` of the timing-dependent tests, the two failed CI runs read (the Windows one, run 40155027229, failed on CRLF line endings in `TestRun`, `internal/gen/cmd`, not on timing; HM-P0-test-01). Fuzz, new: standing targets for `lookupState`/`path`, `toFloat`/`toInt`/`toText` and `conv` (no panic, no silent wrap), `convert`/`convertIn` (finite in, finite or refused out), `render` (a controller value into a payload: valid JSON, no key injection), `Apply` over arbitrary `model.State` for every row, `Map` over arbitrary descriptions; `make fuzz-smoke` over every package with a target. Home Assistant core fetched and pinned (open question 4). The threat model, new (`threat-model.md`): Home Assistant entity data into `Map` and `Apply` (types, sizes, NaN and infinity, units, option lists, strings into Matter's bounded strings), a controller's writes and commands into Home Assistant payloads (open question 5), the ports a consumer implements, the rows and the generator as supply chain, workflows, Dependabot, release, repository settings |
| 1 Package pass | Every hand-written Go file and every row, unit by unit (table below) |
| 2 Flows and adversarial | End to end: `Map` → `Build` → `Apply` → a write or command → `OnChange` → `model.Command`; reachability and event baselines across unavailable and back; ports; `Close` with callbacks in flight. Attacker roles, each exploit written as a failing test against go-fabric's `fabrictest` or a fuzz harness |
| 3 Architecture, tests, docs, supply chain | The package cut (`internal/arch`), the exported surface against the one consumer, the generated form; test quality, the coverage floors' arithmetic, fuzz corpus, flakes on the three OSes, no `t.Parallel`; every behavioural claim in `README.md`, `CONCEPT.md`, `changelog.md`, `CLAUDE.md`, `docs/rows.md`, `docs/by_design.md` and the doc comments; every citation (rows and code) at the pins of open question 4, with a standing guard; workflows, Dependabot, release, lint config, settings by `gh api` |
| 4 Convergence | A full-cut run over the HEAD of the day with the delta since the last phase, repeated until one yields no new high or medium; then the version (open question 2) and the release (decision 3) |

### Phase 1 units

Three reviewers and one verifier, within the cap of decision 7. The
hand-written code is 5 194 lines and the table 2 030; the cut follows the
three kinds of correctness this module has: what the runtime does with a
peer's data, what the generator makes of a row, and whether a row says
what the references say.

| Unit | Files | Lines | Model |
| --- | --- | --- | --- |
| R, the runtime | `plan.go`, `binding.go`, `value.go`, `options.go`, `row.go`, `ports.go`, `rowports.go`, `measure.go`, `events.go`, `doc.go`; the state path and the command path, conversions and bounds, locks and callbacks, the ports; the consumer's call sites as the API's measure (open question 3) | 2 454 | Opus |
| G, the generator | `internal/gen/*`, `internal/gen/cmd`, `internal/rowfile`, `script/coverfloor`; what the loader accepts and refuses, what `rows_gen.go` becomes for each row construct (read through the generator, sampled in the output), the drift check, the docs table | 2 881 + 5 532 generated | Opus |
| T, the table | `rows/*.yaml` (67 rows) against go-fabric v0.31.0's device types and cluster definitions, go-ha-catalog v0.5.0's tables and Home Assistant core at the pin (open question 4): device type, mandatory clusters, attribute and enum mappings, conversions, `when` conditions, caveats, verdicts, commands and their Home Assistant services; the row citations that are the reason for behaviour | 2 030 | Opus |
| verifier | every high and medium; a sample of the lows (about one in five per unit, at least two) | — | Opus |

### Phase 2 units

| Unit | Content | Model |
| --- | --- | --- |
| X1 hostile Home Assistant data | Whoever controls an entity's state and attributes: wrong types, huge or deep values, NaN and infinity, unknown units, option lists and labels beyond Matter's bounds, strings beyond Matter's lengths, ill-formed UTF-8, `unknown`/`unavailable` flapping, a description that changes between `Map` and `Apply` | Opus |
| X2 hostile controller | What a commissioned controller can write or invoke (open question 5): command fields into `render`, enum and range edges, writes that a row turns into a service call, `refuse` messages, the ports (lock, WebRTC sessions) | Opus |
| X3 life cycle and flows | `Build`/`Apply`/`Close` ordering, concurrent `Apply` on one entity, callbacks registered or delivered during `Close`, event baselines and reachability over a reconnect, `measure` subscriptions, goroutine and callback leaks; the timing-dependent tests as a class (Windows) | Opus |
| verifier | as phase 1 | Opus |

### Phase 3 units

| Unit | Content | Model |
| --- | --- | --- |
| arch and tests | The package cut and the exported surface (what the one consumer uses, what nobody does); tests that assert nothing, missing negative cases, round-trip coverage per row, the coverage floors (root 75) and their arithmetic, fuzz corpus, `t.Parallel`, flakes on three OSes | Opus |
| docs and supply | Every behavioural claim in the docs and doc comments against the code; workflows (permissions, pins, caches, timeouts, the disabled release job), Dependabot, `.golangci*.yaml`, `Makefile` against CI, repository settings, `notes/` in the module zip (open question 6) | Opus |
| cite | Every citation: 294 in rows and 166 in code and docs, at the pins of open question 4; the coordinator's script (go-ha2fabric's `script/cite` and go-hamqtt's `script/citecheck` as models) lists them and checks each file and line exists at its pin; the reviewer reads each that is the reason for behaviour, each doubtful one and a sample | Opus |
| verifier | as phase 1 | Opus |

## Aspects

Home Assistant entity data into typed Matter values (parse, convert,
bound, never panic) · a controller's writes and commands into Home
Assistant payloads · every row against go-fabric, matter.js, go-ha-catalog
and Home Assistant core · the generator and the generated code · peer data
into errors, status messages and labels · concurrency and life cycle
(plan and binding locks, callbacks, `Close`, event baselines) · resource
bounds a peer can push · error paths (fail open, swallowed errors, wrong
sentinel or status) · API and the consumer's needs · tests and guards,
flakes on three OSes · supply chain and release · docs and citations
against code.

## Method per phase

As go-ha2fabric's plan, "Method per phase": map (script, a map never a
citation) → review (findings into `phase-<N>-<unit>.md`: ID, severity,
`file:line`, claim, reference line, proposed fix; measured and inferred
apart) → verify (one verifier; highs and mediums re-read and refuted or
confirmed; a low or note verified by its fix's red regression test, plus a
sample) → fix (branch `review/p<N>`, red test first, one standing guard per
defect class, the local guard set of `CLAUDE.md` — `make ci`, `make race`,
`make cover-check fuzz-smoke`, `make vuln licenses`, `make generate`
leaving `rows_gen.go` and `docs/rows.md` unchanged — before the pull
request, one pull request per phase). Every API break gets its
`changelog.md` line and migration note in the commit that makes it and an
entry in the break ledger of the phase register. Repository settings
changes go to the owner as exact `gh api` calls before they run.
Decisions go to the owner as a wizard, the recommendation first.

This repository's `CLAUDE.md` adds: a row is a reference statement, so
every added or changed row and every comment citing go-fabric, matter.js,
go-ha-catalog or core gets the reference read and a second read of the
finished text (`CLAUDE.md`, "Which model does which work"; Opus for both
under the owner rule); `rows_gen.go` and the table of `docs/rows.md` are
regenerated, never patched; a new dependency is a decision with its
notices (`CLAUDE.md`, "Commands"); briefs are copied to `notes/briefs/`
in the wave's first commit; one agent per brief, two only on disjoint
paths. The family rule stands beside it: no sub-agent runs the full gate
or a repo-wide lint, the coordinator runs the gates (decision 7; the
go-ha-catalog and go-hamqtt `CLAUDE.md` rule, kept here as process).

Finding numbers per phase: phase 0 evidence 01–19, threat model 20–49,
verifier 50+; phase 1 R 01–49, G 50–99, T 100–149, verifier and pre-merge
read 150+; phase 2 X1 01–49, X2 50–99, X3 100–149, verifier 150+; phase 3
arch and tests 01–49, docs and supply 50–99, cite 100–149, verifier 150+;
phase 4 run `<r>` from `<r>01`.

## Agents per phase (estimates)

| Phase | Review and verification | Cut | Fix wave |
| --- | --- | --- | --- |
| 0 | 3 | 1 Opus evidence reading and fuzz targets (the gates run by the coordinator), 1 Opus threat model, 1 Opus verifier; inventory by script | ≤ 1 implementer beside the coordinator |
| 1 | 4 | R, G, T, verifier (Opus) | ≤ 2, disjoint paths |
| 2 | 4 | X1, X2, X3, verifier (Opus) | ≤ 1 |
| 3 | 4 | arch and tests, docs and supply, cite, verifier (Opus) | ≤ 2, disjoint paths |
| 4 | 3 per run | 1 peer side (R + X1/X2 with the delta), 1 caller and table side (G + T + API pass with the delta), 1 verifier (Opus) | ≤ 1 |

## Finding IDs

`HM-P<N>-<theme>-<nn>`. Themes:

| Theme | Covers |
| --- | --- |
| `state` | Home Assistant state, attributes and descriptions into `Map` and `Apply`: lookup, type and unit conversion, rounding, enums, options |
| `cmd` | a controller's writes and commands into `model.Command`: `when` gates, `render`, `derive`, refusals, discards |
| `row` | a row's mapping against go-fabric, matter.js, go-ha-catalog and core: device type, clusters, attributes, verdicts, caveats |
| `data` | peer data into errors, status messages, labels, Matter strings and logs |
| `bound` | resource and value bounds: list lengths, string lengths, numeric ranges, sizes |
| `conc` | races, locks, callbacks, `Close`, event baselines and reachability across unavailable |
| `gen` | the generator, the generated file, the docs table and their drift guard |
| `load` | the row loader: what it accepts and refuses, `FuzzParse` |
| `err` | error paths: fail open, swallowed error, wrong sentinel or status |
| `api` | the exported surface, the package cut, the consumer's needs, the lift |
| `test` | tests, guards, flakes, coverage floors, fuzz |
| `sup` | workflows, Dependabot, release, settings, licences |
| `doc` | docs against code |
| `cite` | a citation that does not hold at its pin |

Status: open / fixed (#PR) / struck (reason) / accepted (decision number,
and where it is documented) / upstream (issue in go-fabric, go-hamqtt or
go-ha-catalog) / consumer (issue or lift-wave item in go-ha2fabric, open
question 3).

## Done

Every finding down to note has one of the closing statuses; every defect
class found has one standing guard in `make ci` or a workflow; a
convergence run over the then-current HEAD yields no new high or medium;
held rows are published with the pull request that carries their fix; the
pins are go-hamqtt v0.42.0, go-ha-catalog v0.5.0 and go-fabric at its
newest tag with no deprecated identifier; every citation names its pin and
a guard turns red when a pin moves; the break ledger is closed with a
migration note per row; the release is tagged (decision 3, version per
open question 2) and the consumer lift wave is planned (go-ha2fabric, and
with it the items the earlier reviews left for go-ha2fabric, the six
bridges and openccu-loom).

## Open questions for the owner

1. **When go-hamqtt v0.42.0, go-ha-catalog v0.5.0 and go-fabric v0.31.0
   are lifted into this module.** (a) **Phase 0, the first commit of its
   fix wave** (recommended, as go-hamqtt decision 56): all three pins
   move, the catalog is loaded once (`value.go:85`, `binding.go:135`), no
   deprecated identifier, `make generate` and the round-trip tests read
   against the new tables, the go-ha-catalog line citations re-pointed;
   phase 1 then reads against the new pins. Reason: decision 2, and the
   trial lift is green with no generated change, so the lift costs little
   and every phase reads what will ship. (b) In the end-of-review lift
   wave with go-ha2fabric: the review reads tables and a kit nobody will
   ship.
2. **The version at the end.** (a) **v0.11.0** (recommended): breaks from
   the review as a minor bump (decision 4); v1.0.0 is a separate decision
   after the lift wave, as go-hamqtt decision 57. Reason: go-fabric,
   go-hamqtt and go-ha-catalog below stay v0, and go-fabric's device kit
   still moves with every minor, so a v1 here could not hold its promise.
   (b) v1.0.0 at the end: any later break needs a `/v2` path.
3. **How far the review reads the one consumer.** (a) **Call sites as
   evidence, defects as issues** (recommended, as go-mqtt decision 23 and
   go-hamqtt decision 58): phase 1 R and phase 3 read how go-ha2fabric
   calls this module to judge the API and the cost of a break; a defect in
   go-ha2fabric becomes an issue there or a lift-wave item. (b) API
   surface only. (c) Consumer misuse fixed in go-ha2fabric during the
   review.
4. **The reference pins.** (a) **One pin per reference** (recommended):
   Home Assistant core **2026.11.3** (the snapshot go-ha-catalog v0.5.0
   carries, go-hamqtt decision 59), fetched once in phase 0 with its
   SHA-256, the 55 rows citations at 2026.10.3 re-read against it;
   go-fabric at **the pinned `go.mod` version** (v0.31.0 after the lift),
   every go-fabric citation at nine older versions re-read and re-pinned,
   with a guard as go-ha2fabric's `script/cite` that turns red when
   `go.mod` moves; go-ha-catalog citations name the version too; matter.js
   (`@862ad75f`) and home-assistant-matter-hub (`@664575a`) stay at their
   commits, read but not moved. Reason: a row is a statement about what
   ships; the code and the tables then answer to one core and one kit.
   (b) Each citation at the version it names: no re-read, nine go-fabric
   and two core versions stay in use, and nothing says which kit or core
   a row matches.
5. **Is a commissioned Matter controller a peer here?** (a) **Yes, its
   values are untrusted** (recommended): go-fabric authenticates the
   controller and enforces the cluster constraints, but the values a
   controller writes or sends (positions, temperatures, modes, strings)
   reach `render` and become Home Assistant service payloads; the threat
   model and X2 treat them as peer data within what go-fabric already
   refuses. Reason: decision 6 names the peer by where the data comes
   from, and a controller on the fabric is outside this module and its
   consumer. (b) No, trusted as an authenticated fabric member: X2 shrinks
   to correctness of the mapping.
6. **`notes/` in the module zip** (go-hamqtt decision 81's family
   pattern). (a) **A nested `notes/go.mod` in this review's phase 3**
   (recommended): `notes/` (27 files) and `docs/reports/` are 9 188 lines
   every `go get` downloads; the pattern is already in go-hamqtt, so the
   family converges on it with this review. (b) Leave it to a later
   family sweep.
