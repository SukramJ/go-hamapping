# Phase 0 verification — go-hamapping

**Held** (untracked, `held/`): carries the two held rows HM-P0-bound-20 and
HM-P0-data-20. Everything else may move into
`notes/review/2026-11-28/phase-0-register.md` with the phase-0 pull request.

- **Verifier:** Opus, 2026-11-30. Read-only on the worktree; probes in a
  scratch copy (`git archive HEAD`) at
  `/tmp/claude-1000/-home-markus-Dokumente-GitHub/8386bab7-32b7-4ab5-9009-814391741b54/scratchpad/verify/`
  (`zz_verify_internal_test.go`, `internal/rowfile/zz_verify_test.go`), every
  run `GOMAXPROCS=2 go test -count=1 -run …`; no gate, no repo-wide lint.
- **Code:** `review/p0` HEAD `931d78c` (fuzz targets red by design on the
  seeds of HM-P0-state-05/-06 and the corpus of HM-P0-bound-07); line numbers
  as in the inputs (`d717de6`, unchanged for the files cited).
- **Inputs:** `notes/review/2026-11-28/phase-0-evidence.md` (01–11),
  `held/threat-model.md` (20–39), the coordinator's gates at `d717de6`
  (`scratchpad/gates/summary.txt`, `test386.log`).
- **Settings:** `gh api` GET only, 2026-11-30.

## 1. High and medium

There was one medium: HM-P0-bound-07. Nothing was graded higher, and no
other finding was raised to medium.

### HM-P0-bound-07 — confirmed, re-graded medium → low, absorbs HM-P0-state-20

**Reproduction (M).** In the scratch copy at `931d78c`:

```sh
GOMAXPROCS=2 go test -count=1 -run 'FuzzApply' .
# FuzzApply/43ff036279d6e43f: sensor/pressure, State{Value:-9.223372e18}:
#   PressureMeasurement: MeasuredValue -32768 outside -32767..32767
# FuzzApply/bddcc8626ce171f8: sensor/apparent_power, State{Value:9.223372e18}:
#   ElectricalPowerMeasurement: ApparentPower 9223372036854775807 violates "-2^62 to 2^62"
```

The probe `TestZZVerifyRealistic` (`fzPlans()` and then `Apply` with one
value each) shows where the class starts:

| Row | Value | Result |
| --- | --- | --- |
| `sensor/temperature` | −400 (°C) | refused: `MeasuredValue -32768 outside -32767..32767`, attribute stale |
| `sensor/temperature` | 1000 | accepted, saturated at 32767 (327.67 °C), no error |
| `sensor/energy` | −1.5, 0 | accepted (the row's own bound holds) |
| `sensor/energy` | 1e12 | refused: `CumulativeEnergyImported.Energy 9223372036854775807 violates "0 to 2^62"` |
| `sensor/power` | −3000 | accepted |
| `sensor/power` | 1e19 | refused: `ActivePower … violates "-2^62 to 2^62"` |
| `sensor/pressure` | −1e9 | refused, the nullable sentinel −32768 |
| `sensor/humidity`, `sensor/illuminance` | −5, 150, 1e9 | accepted |

**Code.** `value.go:347-368` (`conv`) clamps to T's range. Two outcomes
come from it:
(1) the value saturates at a type bound that is valid, so the controller
reads a wrong value with no error (1000 °C reads as 327.67 °C; this was
HM-P0-state-20's half);
(2) the value saturates at the nullable signed sentinel, or at a bound
outside go-fabric's constraint, so go-fabric refuses the cluster `Set` and
the attribute keeps its last value.

**Why low and not medium.** Outcome (2) needs a value no working sensor
reports: below absolute zero, or above 4.6e18 in the attribute's unit. Its
effect stays on the one entity that sent it, and it shows as a stale
value, not as a wrong one. Outcome (1) is reachable by real devices, such
as a pizza-oven or kiln probe above 327.67 °C, but there Matter's type
range is the limit and the open question is only the representation
(owner question 2). The stale value is still logged at debug only in the
consumer (go-ha2fabric `internal/bridge/bridge.go:1274`), so the fix stays
in this wave.

**Merge.** HM-P0-state-20 is the same class (`conv`, the same lines and
the same sentinel). **HM-P0-bound-07 survives.** It is the measured ID with
corpus entries, and range bounds are what the `bound` theme covers.

## 2. Lows and notes

| ID | Verdict | Read / run | Reason |
| --- | --- | --- | --- |
| HM-P0-test-01 | confirmed, note | `evidence/run-40155027229.log:34-36`; `internal/gen/cmd/main_test.go:25-45` | The failure is `TestRun` reporting "differs from the committed one" (CRLF). The test is now line-ending-neutral. Only the wording of the lesson row needs fixing |
| HM-P0-sup-02 | confirmed, note, closed | `evidence/run-43194010124.log:259-261`; `go.mod:3` `go 1.27.4`; gates `vuln exit 0` | Closed by the toolchain bump. Nothing to do |
| HM-P0-test-03 | **re-graded low → note** | the rig's lines as cited | No flake has been observed. It is a risk inventory, not a defect. The `-count=50` stress run has not run: `gates/count50.log` is empty (0 bytes). If it flakes, the row reopens as low |
| HM-P0-test-04 | confirmed, note | `gates/summary.txt` (90.0 % total over `-coverpkg`) | Phase 3 adds a floor or an exclusion for `script/coverfloor` |
| HM-P0-state-05 | confirmed, low; **absorbs HM-P0-state-24** | `value.go:230-239`; `FuzzScalars` red at HEAD (seeds 9–16) | **New measurement:** the result is platform-dependent. `toInt(1e300)` is MinInt64 on amd64 and **0 on 386** (`GOARCH=386 go test -run FuzzScalars .`). On arm64, Go's conversion saturates to MaxInt64 (I, no emulator here). There, `supported_features: 1e300` would claim every flag, while on amd64 it claims none. The fix is to refuse a value outside [−2^63, 2^63) and a non-integral value (the truncation half of state-24) |
| HM-P0-state-06 | confirmed, **re-graded low → note**; **absorbs HM-P0-state-23** | `value.go:195-197`, `:330-338` | `encoding/json` never produces `json.Number("NaN"/"Inf")`. A JSON `"NaN"` decodes to a string, which is refused. Only a consumer-built value reaches this path, and go-ha2fabric builds none. state-23 adds one effect: `+Inf` is clamped to a row's `max` in `convertIn` before the finiteness check (`:330-338`), so it passes as finite. The fix is still required, because `FuzzScalars` is red on these seeds |
| HM-P0-api-08 | confirmed, note | go-ha2fabric `origin/main` `4144aba` (git grep) | Input to phase 3 |
| HM-P0-state-09 | **struck** | `binding.go:130-139` | Behaves as Home Assistant does. In Python, `-1 & flag == flag`, so core reads a mask of −1 as every flag too. A peer can also claim every flag with a positive all-ones mask (for example `0x7fffffff`), and refusing negatives would not stop that. The real range defect (1e300, 2^63) is HM-P0-state-05 |
| HM-P0-doc-10 | confirmed, note | `rows_test.go:481-485` | Two comments, and the second is correct |
| HM-P0-doc-11 | confirmed, note | `CLAUDE.md:110` | — |
| HM-P0-bound-20 | confirmed, low, **hold** | `binding.go:59-95` (`matches`), `value.go:168-188` (`list` copies a `[]any`) | `Apply` re-runs `matches` per attribute, and every `list()` of a `[]any` allocates. The probe numbers were not re-run. Peer data, amplification about 12×, the consumer pays the transport first |
| HM-P0-state-20 | **merged into HM-P0-bound-07** | — | — |
| HM-P0-state-21 | confirmed, **re-graded low → note** | `options.go:202-226` (the build clones `l`), `:253-259` (`Apply` reads `optionList` live) | The caller is trusted (decision 6), and go-ha2fabric does not mutate a Description in place (git grep for assignments to `Desc().…`/`Description.…` outside tests: none). **Added effect (I):** `SupportedModes` and the `ChangeToMode` handler use the build-time copy while `Apply` uses the live list. An in-place reorder therefore reports the wrong `CurrentMode` without wrapping. This goes with owner question 1 |
| HM-P0-state-22 | confirmed, **re-graded low → note** | `plan.go:199-221`, `:476-488` | `p.bindings[b.key]` is overwritten, so both endpoints are built and `Build` points both keys at the last device. Only a caller that passes duplicate keys can trigger it, and Home Assistant entity IDs are unique. The fix is still cheap: a "duplicate key" verdict |
| HM-P0-cmd-20 | confirmed (I), low | `binding.go:283-300` (three silent returns), `rowports.go:99-103` (`return nil` after `emit`), `plan.go:649-656` | As written. Reproduction through `fabrictest` stays with phase 2 X2. The trigger is any valid enum the row does not map, such as a `SystemMode` |
| HM-P0-data-20 | confirmed, low, **hold** | `plan.go:321-348`; `binding.go:319-322` | **Consumer reach (M by grep):** go-ha2fabric prints `v.Reason` into a terminal table (`cmd/ha2fabric/main.go:430`) and into a web error (`internal/exposure/exposure.go:231`, `%s`). Its slog `TextHandler` (`internal/web/operation.go:20`) quotes control characters. So the forged-line risk is in the table and the UI, not in slog |
| HM-P0-data-21 | confirmed, **re-graded low → note** | `options.go:64-76` | `encoding/json` replaces invalid UTF-8 with U+FFFD, so through the one consumer only control characters (`\u0000`, `\u001b`) reach a label. That is cosmetic on a controller. `cut`'s comment ("s is valid UTF-8") is still a claim the code does not enforce. The fix stands |
| HM-P0-load-20 | confirmed, low | `internal/rowfile/rowfile.go:344-352`, `:316` | **Measured, and stronger than stated:** `button.yaml` plus `---\nplatform: evil\nrows: []` parses as `button` with no error. So does `button.yaml` plus `---\nnonsense: [` (malformed YAML after the first document) |
| HM-P0-sup-20 | confirmed, low | GET `branches/main/protection` | 7 required checks, all app 15368, strict. `coverage` and `fuzz-smoke` run on `main` (check runs of `db67a3e`, app 15368, success) but are not required |
| HM-P0-sup-21 | confirmed, low | `release-on-tag.yml:1-30` | `tags: '**'`, `contents: write`, `cancel-in-progress: true`, job `if: false` |
| HM-P0-sup-22 | confirmed, low | GET `actions/permissions/selected-actions` | `softprops/action-gh-release@*` is still allowed. Nothing uses it: only a comment mentions it (`release-on-tag.yml:22`) |
| HM-P0-state-23 | **merged into HM-P0-state-06** | — | — |
| HM-P0-state-24 | **merged into HM-P0-state-05** (range, truncation) **and struck for the −1 half** (see state-09) | — | — |
| HM-P0-bound-21 | confirmed, note | `ports.go:57-112` | Doc fix |
| HM-P0-cmd-21 | confirmed, note | `rowports.go:86-106` | No PIN path. Owner question 5 |
| HM-P0-conc-20 | confirmed, note | `plan.go:676-685` | `Close` drops `unsub` only. `fn` and `discardFn` stay set |
| HM-P0-err-20 | confirmed, note | `value.go:103-131` | Both `err == nil` branches swallow the error. The comment says so on purpose ("as a failed load did before") |
| HM-P0-sup-23 | confirmed (sampled), note | `ci.yml` job heads, `release-on-tag.yml:11-13`, `:16` | Every item was not re-read. `GO_VERSION` and `cancel-in-progress` were seen |
| HM-P0-sup-24 | confirmed, note; **correction to the proposed call** | §5 | — |
| HM-P0-doc-20 | confirmed, note | no `SECURITY.md` in the tree | — |

## 3. New findings

### HM-P0-gen-50 — low — the generator cannot run on a 32-bit host

**Reproduction (M):**
`GOMAXPROCS=2 GOARCH=386 go test -count=1 -run TestGenerateRepository ./internal/gen`
fails with `sensor.yaml: row power: cluster ElectricalPowerMeasurement:
initial Accuracy: MeasurementAccuracyStruct.MinMeasuredValue: int64 from
int64`. The same error appears in `TestGeneratedRowsAreCurrent` and
`TestRun` (`gates/test386.log:57-86`). Every other package passes on 386,
`internal/rowfile` and `internal/arch` included.

**Cause.** `internal/gen/gen.go:678-689`. `literal` accepts only `int`
and `float64` for a numeric YAML value. On a 32-bit `int`, yaml.v3
decodes ±4611686018427387904 (`rows/sensor.yaml:332`, `:352`, `:372`,
and the other electrical rows) as `int64`, and the fall-through refuses
it. The same refusal hits a `uint64` (a value ≥ 2^63) on every platform;
no row has one today.

**Reach.** Build time only. The generated `rows_gen.go` and the runtime
work on 386. `go test ./...` and `make generate` fail on 32-bit ARM
(armv7 Raspberry Pi, the class of host this bridge targets) and on 386.
No CI job runs a 32-bit architecture.

**Fix.** Add `case int64` and `case uint64` to `literal`, with
`reflect.Zero(t).OverflowInt`/`OverflowUint` range checks, which also
refuse an out-of-range literal early instead of failing at compile time.

**Guard.** A unit test of `literal` with `int64(1<<62)` and `uint64(1<<63)`
inputs, plus a `GOARCH=386 go test ./...` step in the `test
(ubuntu-latest)` job. That is a new step, not a new required check.

No other new finding. The added effects are recorded on their rows:
the platform dependence on state-05, the build/live list mismatch on
state-21, the malformed second document on load-20, and the consumer
reach on data-20.

## 4. Merges and strikes

- **HM-P0-state-20 → HM-P0-bound-07** (the brief's "state-05/bound-07 vs
  state-20" class). The surviving ID is bound-07. state-05 is a different
  class: `toInt`'s float-to-int64 conversion, not `conv`'s clamp, so it
  stays separate.
- **HM-P0-state-23 → HM-P0-state-06.**
- **HM-P0-state-24 → HM-P0-state-05** (range, truncation). Its −1 half is
  struck with state-09.
- **HM-P0-state-09 struck**: Home Assistant behaves the same way, and the
  peer can already claim every flag.

## 5. The threat model's `gh api` calls against the current state

GET, 2026-11-30:

- `branches/main/protection`: `required_status_checks.strict: true`;
  `checks` is the 7 contexts listed under sup-20, each `app_id: 15368`;
  `enforce_admins` on; `required_conversation_resolution` on; force-push
  and deletion off; `required_linear_history`, `block_creations`,
  `lock_branch`, `allow_fork_syncing` and `required_signatures` all off;
  **no `required_pull_request_reviews` key**.
- `actions/permissions`: `allowed_actions: selected`,
  `sha_pinning_required: true`.
- `actions/permissions/selected-actions`: `github_owned_allowed: true`,
  `verified_allowed: false`,
  `patterns_allowed: ["dependabot/fetch-metadata@*", "softprops/action-gh-release@*"]`.
- Ruleset 28322321 `release tags`: active, `refs/tags/v*`, creation,
  update, deletion and non-fast-forward rules, admin bypass `always`.
- Check runs on `main` (`db67a3e`): `coverage` and `fuzz-smoke` are
  reported with exactly these names by app 15368.

How each call holds up:

1. **sup-20, `PATCH …/branches/main/protection/required_status_checks`.**
   **Exact.** The endpoint and method are right. The body is the 7
   current contexts plus `coverage` and `fuzz-smoke`: all 9, all
   `app_id: 15368`, `strict: true`. The context names match the check
   runs. **Order:** run it after the phase-0 fix pull request merges.
   Until then `fuzz-smoke` is red at `review/p0` by design, and
   requiring it earlier changes nothing for `main` but invites confusion.
2. **sup-22, `PUT …/actions/permissions/selected-actions`.** **Exact.**
   The body equals the current state minus `softprops/action-gh-release@*`.
   Its precondition, `allowed_actions: selected`, holds. When the release
   job arrives, the pattern comes back with it, or a `gh release create`
   step replaces it.
3. **sup-24, `PATCH …/required_pull_request_reviews`.** **Not exact as
   written:**
   - The threat model says this endpoint answers 404 when the block is
     absent. **Measured: the GET answers 200** with a default body
     (`required_approving_review_count: 1`, `dismiss_stale_reviews: false`),
     even though the protection object has no reviews key. Whether a
     PATCH then enables the block is undocumented and cannot be tested
     with GET only.
   - "As go-hamqtt" does not match go-hamqtt's state (GET:
     `dismiss_stale_reviews: true`, count 0).

   Use one deterministic call instead:

   ```sh
   gh api -X PUT repos/SukramJ/go-hamapping/branches/main/protection --input - <<'EOF'
   {"required_status_checks": {"strict": true, "checks": [
     {"context": "build", "app_id": 15368}, {"context": "lint", "app_id": 15368},
     {"context": "test (ubuntu-latest)", "app_id": 15368},
     {"context": "test (macos-latest)", "app_id": 15368},
     {"context": "test (windows-latest)", "app_id": 15368},
     {"context": "codeql (go)", "app_id": 15368},
     {"context": "security (vuln + licenses + secrets)", "app_id": 15368},
     {"context": "coverage", "app_id": 15368}, {"context": "fuzz-smoke", "app_id": 15368}]},
    "enforce_admins": true,
    "required_pull_request_reviews": {"dismiss_stale_reviews": true,
      "require_code_owner_reviews": false, "required_approving_review_count": 0},
    "restrictions": null,
    "required_conversation_resolution": true, "required_linear_history": false,
    "allow_force_pushes": false, "allow_deletions": false,
    "block_creations": false, "lock_branch": false, "allow_fork_syncing": false}
   EOF
   ```

   This one call does sup-20 and sup-24 together. If the owner takes
   sup-20 only, call 1 stands alone. Read the protection back with a GET
   afterwards.

## 6. Register — the fix wave's work list

The severity is final. "Owner" marks the rows that wait for an owner
decision (Q-n in §7). Rows without a fix are closed as stated.

| ID | Sev | Held | Fix (one line) | Standing guard | API break | Owner |
| --- | --- | --- | --- | --- | --- | --- |
| HM-P0-bound-07 (+state-20) | low | no | Clamp to the attribute's constraint (or null, per Q2), never the nullable sentinel; generator emits the bound | `FuzzApply` corpus `43ff…`, `bddc…` green; edge test ±1e300, −400 °C, 1000 °C | no (behaviour, `changelog.md`) | Q2 |
| HM-P0-state-05 (+state-24) | low | no | `toInt` refuses non-finite, non-integral and out-of-[−2^63,2^63) values | `FuzzScalars` seeds; `GOARCH=386` step (platform difference) | no | — |
| HM-P0-gen-50 | low | no | `literal` accepts `int64`/`uint64` with overflow checks | unit test of `literal`; `GOARCH=386 go test ./...` step in CI | no | — |
| HM-P0-bound-20 | low | **yes** | Evaluate description-only `when`s once at `Map`/`Build`; bound attribute lists at `Map` (verdict above a limit) | allocation test: `Apply` allocations independent of list length | no (behaviour: long lists become unmappable) | Q1 |
| HM-P0-cmd-20 | low | no | `emit` reports delivery; handler answers a status, `OnWrite` a `StatusError`, `LockInvoke` an error (or `Discard`, per Q3) | phase 2 X2 `fabrictest` test: unmapped `SystemMode` and lock `when` miss | no API; behaviour change to controllers | Q3 |
| HM-P0-data-20 | low | **yes** | Quote peer text in reasons/errors (`%q`, constant barrier); document that `Verdict.Reason`/`BuildError` carry peer text | test over every reason path with a control-character `device_class`/unit/key | no (text of reasons changes) | — |
| HM-P0-load-20 | low | no | Second `Decode` must return `io.EOF`; refuse (or glob) `*.yml` | `FuzzParse` seeds with a second document, valid and malformed; `Load` test with a `.yml` | no | — |
| HM-P0-sup-20 | low | no | Make `coverage` and `fuzz-smoke` required (call 1 or the PUT of §5) | GET of the protection in the phase register | no | Q4 |
| HM-P0-sup-21 | low | no | `tags: ['v*']`, `permissions: {}` at the top with `contents: write` only on the job when enabled, `cancel-in-progress: false`, `timeout-minutes`; release from `main` only | yamllint `key-duplicates`; workflow review checklist | no | — |
| HM-P0-sup-22 | low | no | Drop `softprops/action-gh-release@*` from the allow-list | GET of `selected-actions` in the phase register | no | Q4 |
| HM-P0-state-06 (+state-23) | note | no | Finiteness check in the `json.Number` branch | `FuzzScalars` seeds | no | — |
| HM-P0-state-21 | note | no | Snapshot the Description at `Map` (with bound-20), or document "no mutation after `Map`" | the probe as a test: mutate after `Map`, `Apply` unchanged | no (doc or behaviour) | Q1 |
| HM-P0-state-22 | note | no | `Map` gives a duplicate key an unmappable "duplicate key" verdict | test: two entities with one key | no (behaviour) | — |
| HM-P0-data-21 | note | no | `cut` applies `strings.ToValidUTF8` and drops C0/C1 controls; empty label falls back | fuzz `cut`: valid UTF-8, ≤ n bytes, no controls | no | — |
| HM-P0-test-01 | note | no | Correct the lesson row in `decisions.md` and the phase 0 row of `README.md` | — (notes) | no | — |
| HM-P0-sup-02 | note | no | none; closed by Go 1.27.4 | `make vuln` in CI | no | — |
| HM-P0-test-03 | note | no | Run the `-count=50 -race` stress run; reopen as low if it flakes (then `t.Fatal` on a full channel) | stress run result in the register | no | — |
| HM-P0-test-04 | note | no | Floor for `script/coverfloor` or its exclusion stated (phase 3) | `make cover-check` | no | — |
| HM-P0-api-08 | note | no | Input to phase 3 API pass | — | phase 3 decides | — |
| HM-P0-doc-10 | note | no | Drop the first comment | — | no | — |
| HM-P0-doc-11 | note | no | `CLAUDE.md:110`: skip `fuzz-smoke` only when neither the loader's nor the runtime's inputs moved | — | no | — |
| HM-P0-bound-21 | note | no | Document the unbounded default on `Options.Ports`/`WebRTCSessionBounds` | — (doc) | no | — |
| HM-P0-cmd-21 | note | no | Per Q5 (document as recommended) | — (doc), or a row test if Q5 (b)/(c) | no | Q5 |
| HM-P0-conc-20 | note | no | `Close` also clears `fn`/`discardFn` (documented: commands after `Close` are dropped) | test: command after `Close` reaches no callback | no (behaviour) | — |
| HM-P0-err-20 | note | no | A test that both catalog tables load non-empty (or a panic on load error) | `catalog_internal_test.go` case | no | — |
| HM-P0-sup-23 | note | no | Phase 3: concurrency per event, `timeout-minutes`, `go-version-file`, CodeQL `cache: false`, `persist-credentials: false`, one checkout pin, job name or gitleaks | workflow review in phase 3 | no | — |
| HM-P0-sup-24 | note | no | `CODEOWNERS` instead of `reviewers`; required PR with 0 approvals (PUT of §5) | GET in the phase register | no | Q4 |
| HM-P0-doc-20 | note | no | `SECURITY.md` and a README security section (peer inputs, reasons carry peer text, no mutation after `Map`, inline callbacks, bounds) | — (doc) | no | — |
| HM-P0-state-09 | — | no | **struck**: as Home Assistant (`-1 & flag == flag`); a positive mask claims every flag too | — | — | — |
| HM-P0-state-20 | — | no | **merged** into bound-07 | — | — | — |
| HM-P0-state-23 | — | no | **merged** into state-06 | — | — | — |
| HM-P0-state-24 | — | no | **merged** into state-05; the −1 half struck with state-09 | — | — | — |

**Counts (final):** high 0, medium 0, low 10, note 18. Struck 1, merged 3
(32 IDs in total). Held: 2 (bound-20, data-20).

**Ordering note for the fix wave.** At `931d78c`, `go test .` and `make
fuzz-smoke` are red by design. The fixes of state-05, state-06 and
bound-07 must land in the same pull request as the targets, or CI is red.

## 7. Owner questions, consolidated

Each question lists the recommendation first.

1. **The Description at `Map` (HM-P0-bound-20, HM-P0-state-21).**
   (a) **Recommended:** snapshot at `Map`, evaluate description-only
   `when`s once, and bound attribute lists at `Map` with a verdict. That
   is one change for the cost and for the stale/mismatch class, and
   go-ha2fabric already re-maps on a change.
   (b) Read live and add bounds checks in `Apply`.
   (c) Document only.
2. **A value outside the attribute's range (HM-P0-bound-07).**
   (a) **Recommended:** clamp to the attribute's constraint from
   go-fabric's schema, never the sentinel. It keeps the direction, so a
   threshold automation ("above 300 °C") still fires, and an absurd
   reading is indistinguishable from a real extreme anyway.
   (b) Null it. This is the threat model's recommendation: honest, but it
   hides a real extreme reading.
   (c) Keep saturating at the Go type.
   The verifier differs from the threat model here, which is why both
   reasons are given.
3. **A command the row cannot deliver (HM-P0-cmd-20).**
   (a) **Recommended:** refuse it with a status, and have `LockInvoke`
   return an error. A behaviour change with a `changelog.md` line.
   (b) Answer success and report a `Discard`.
   (c) Keep the silent success.
4. **Repository settings (HM-P0-sup-20, -22, -24).**
   (a) **Recommended:** the single `PUT …/branches/main/protection` of §5
   (9 checks, a pull request with 0 approvals and stale dismissal as in
   go-hamqtt) plus the `selected-actions` PUT, run after the phase-0 pull
   request merges.
   (b) sup-20 by the `required_status_checks` PATCH and sup-22 only, with
   no required pull request.
   (c) None now, phase 3.
   The threat model's sup-24 PATCH is replaced by the PUT, because the
   reviews endpoint answers 200 with defaults while the block is absent.
5. **Locks without a code (HM-P0-cmd-21).**
   (a) **Recommended:** document it in the README and
   `docs/by_design.md`; the bridge's ACL is the control.
   (b) Treat a lock with `code_format` as unmappable.
   (c) Serve `RequirePINforRemoteOperation` and forward the PIN as `code`.

No new owner question comes from HM-P0-gen-50. Its fix and CI step stay
inside the existing jobs.

## 8. Not done

- The `-count=50 -race` timing stress run: `gates/count50.log` is empty.
  It is the coordinator's run, and HM-P0-test-03 waits on it.
- The arm64 behaviour of state-05 is inferred, not run: there is no
  emulator on this host.
- The HM-P0-bound-20 probe numbers were not re-run. The mechanism was
  confirmed by reading only.
- HM-P0-cmd-20 has no `fabrictest` reproduction (phase 2 X2).
- The wire side of HM-P0-data-21 (go-fabric's encoder on control
  characters) was not checked.
- HM-P0-sup-23: sampled, not every item re-read.
- The PATCH behaviour of `required_pull_request_reviews` when the block is
  absent cannot be tested with GET only, hence the PUT.
