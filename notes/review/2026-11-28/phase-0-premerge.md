# Phase 0 pre-merge review — go-hamapping (review/p0, 0c9bc78..16aee6d)

Scope: `git diff 0c9bc78..HEAD` without notes/briefs (checked only for
held IDs) and rows_gen.go (checked for shape). Register: held/phase-0-verify.md §6,
decisions 92–97. Single tests run: the 9 new root tests and TestIntBounds /
TestLiteralIntegerWidths, all green. Scratch proofs in
/tmp/claude-1000/-home-markus-Dokumente-GitHub/55ae82f4-7566-4476-9631-841e3b7f39fe/scratchpad/premerge/repo.

## Register rows

Every §6 row with a code or doc fix is present: bound-07 (value.go:396 clamp,
internal/gen/bounds.go, gen.go:1080-1082; 33 clamp sites generated, e.g.
`clamp[int16](v, -32767, 32767)`, `clamp[int64](v, ±2^62)`), state-05/06
(value.go:197, 232-261), gen-50 (gen.go:714-774, ci.yml GOARCH=386 step),
bound-20/state-21 (snapshot.go, plan.go:204-219, binding.go:63-79),
cmd-20 (binding.go:304-324, gen.go:1336-1355, 1418-1434, rowports.go:101-103),
data-20 (plan.go:55-57, 337-388, 711-713), load-20 (rowfile.go:316-324,
365-368), state-22 (plan.go:213-215), data-21 (options.go:70-76, 247-250),
conc-20 (plan.go:702), err-20, doc-10/11, bound-21, cmd-21, sup-21, sup-23,
doc-20, test-01. sup-20/-22/-24 are the post-merge PUTs (decision 96), test-03
(stress run) is still open (verify §8:323).

Guards bite: disabling the memo and the snapshot in a scratch copy fails
TestApplyCostIsIndependentOfListLength (182008 vs 1496 bytes) and
TestDescriptionIsReadAtMap. Exception: pre-61.

## Findings

| ID | Sev | File:line | Finding | Proposed fix |
| --- | --- | --- | --- | --- |
| HM-P0-pre-60 | medium | snapshot_internal_test.go:49; notes/briefs/2026-11-30-p0-verify.md:7; notes/briefs/2026-12-01-p0-fix-impl.md:18; notes/review/2026-11-28/decisions.md:134 | A held ID is in tracked files the push publishes. A test comment says "(HM-P0-bound-20)". Both briefs name bound-20 and data-20. Decision row 93 names bound-20 and comes from 0c9bc78, which is not on origin/main yet (5 local commits). Commit bodies and changelog/docs are clean. | Drop the ID from the test comment. Reword decisions row 93 and the two brief lines without the held IDs, e.g. "the two held rows". Optional: neutral literal at snapshot_internal_test.go:90 ("x\nERROR forged" → "x\nsecond line"). |
| HM-P0-pre-61 | low | internal/gen/gen.go:1355 (43 sites in rows_gen.go) | The generated command handlers' `failed && !sent → INVALID_COMMAND` path has no behavioural test. When it is neutered in a scratch copy, only TestGeneratedRowsAreCurrent fails, and regenerating clears that. The write path and LockInvoke are tested (undelivered_test.go, snapshot_internal_test.go:115). | Add one fabrictest test: a mapped command whose emit fails (no OnChange set, or an enum value without payload) answers 0x85. |
| HM-P0-pre-62 | low | options.go:176 (`text := fmt.Sprint(raw)`) | Peer text in a verdict reason is not quoted. `min_temp`/`max_temp` given as a numeric string with surrounding whitespace passes toFloat's TrimSpace, and the raw value goes into the reason. Proved: reason `"min_temp \n30\n is above max_temp 16"`. Only whitespace can be injected, but data-20's "every reason path" is not met, and TestMapRefuses covers only device_class and platform. | Use the parsed number (`strconv.FormatFloat(y…)`) or `%q`. Add a min_temp case to TestMapRefuses. |
| HM-P0-pre-63 | low | README.md:13 (and :15, older) | The consumer link points at github.com/SukramJ/go-ha2fabric. The repository moved to github.com/thingfabric/go-ha2fabric (module thingfabric.dev/go-ha2fabric). | Point both links at thingfabric. |
| HM-P0-pre-64 | note | snapshot.go:46-57, 63-71 | The bound counts list lengths only. The number of keys in Extra or in a nested map, Options.Labels and Name.Lang are copied without a bound. The copy is linear and happens once at Map, and Apply is unaffected. | Accept. Or state "lists" explicitly in the README's Security section (it already says lists). |
| HM-P0-pre-65 | note | plan.go:213-219 | The duplicate-key verdict marks the key seen even when the first entity is unmappable. A later, mappable entity with the same key is then refused too. | Accept (both are suspect). The reason could say so. |
| HM-P0-pre-66 | note | rows_gen.go:1149 (OnWrite FanMode), gen.go:1418-1434 | OnWrite refuses only when an emit was attempted and failed. A write whose value matches no command's condition (a FanMode outside the listed set) still succeeds silently. This matches "refuse only when a command was meant" (decision 95). | Accept. Or one changelog clause: "a write no command of the row is meant for is unchanged". |
| HM-P0-pre-67 | note | internal/gen/bounds.go:117-169 vs go-fabric@v0.31.0 cluster/spec/bound_expr.go:83-223 | evalBound differs from go-fabric's evalBoundExact. maxOf/minOf are not evaluated (go-fabric uses the numeric arguments). The exponent cap is 255 (go-fabric: 256), and negative or fractional exponents are left out (go-fabric: float). In every case the bound falls back to the width, so the clamp is only ever wider than go-fabric's range, never narrower. | Accept. Optionally a comment naming the difference. |
| HM-P0-pre-68 | note | internal/gen/gen.go:507-523 (constLit) | There is no `uint64` case. A row const above MaxInt64, which YAML decodes as uint64, is emitted as `nil` without an error. No row has one. | Add the case, or return an error for an unhandled type. |
| HM-P0-pre-69 | note | ../go-ha2fabric internal/bridge/bridge.go:1214-1223 | The consumer sets OnChange after Build. A command or write in that window now gets INVALID_COMMAND or CONSTRAINT_ERROR instead of a silent success. This is stated in changelog.md ("no OnChange is set"). No API break: emit and deliver are unexported, and Command.Entity, Discard.Entity and the Options callbacks still get the consumer's own entity (binding.go:317,341; plan.go:310,462; ports.go:34). | None. Mention it at the ha2fabric lift. |
| HM-P0-pre-70 | note | options.go:70-76 | cut drops C0, DEL and C1 only. U+2028/U+2029 and the bidi controls (Cf) pass through. | Accept, or also drop `unicode.Cf` and Zl/Zp. |
| HM-P0-pre-71 | note | held/phase-0-verify.md §8:323 | test-03: the `-count=50 -race` stress run has not been recorded. | Run it before closing the register. |

Concurrency: no issue found. binding.mu (binding.go:68-79) is held only around
the whens map and `matches`. `matches` reads the snapshot and the catalog (a
sync.OnceValue) and calls no callback. events.go:42-53 and :65-67 take the lock
without calling out, so there is no re-entry. The lock order p.mu → b.mu (Build)
is never reversed. deliver releases p.mu before it calls fn (plan.go:666-674).
The memo keys are stable: package-level `whenN` vars in rows_gen.go:6051ff,
and pointers into the rows table (binding.go:189, 310, 351; options.go:138).

Workflows: job names are unchanged (lint, security (vuln + licenses + secrets),
test (matrix.os), coverage, fuzz-smoke, build, codeql (go)). release-on-tag
triggers on `v*`, has top-level `permissions: {}`, a read-only `verify` job
with the origin/main ancestry check and no cache, and contents: write only on
`release`, which runs no repository code. `cancel-in-progress: false`.
Timeouts are set and persist-credentials is false. The GOARCH=386 step is
ubuntu-only and runs without CGo.

## Verdict

**Fix first:** pre-60 (held IDs in a tracked test comment and in tracked
notes). These are text-only edits that need no further guard runs. pre-61 to
pre-63 are cheap lows that fit the same pull request. After that, ready to push.

## Dispositions (coordinator)

| ID | Disposition |
| --- | --- |
| HM-P0-pre-60 | accepted: the held files are published whole with this pull request (`threat-model.md`, `phase-0-verify.md`, this file), so an ID in a test comment, a brief or decision 93 is public together with its fix. Commit texts, `changelog.md` and docs stay free of held wording |
| HM-P0-pre-61 | fixed `03c6d63`: `TestUndeliverableCommandIsRefused` (speaker `On` without `OnChange` → `INVALID_COMMAND`; red with the generated refusal removed) |
| HM-P0-pre-62 | fixed `03c6d63`: a limit stated as text is quoted in the reason; a number stays bare |
| HM-P0-pre-63 | fixed `03c6d63`: both README links point at `thingfabric/go-ha2fabric` |
| HM-P0-pre-64 | accepted: lists are the amplifier the finding measured; map keys and labels are copied once at `Map` and not read per `Apply` |
| HM-P0-pre-65 | accepted: a second entity with a key already seen is refused whatever the first's verdict; keys are unique in Home Assistant |
| HM-P0-pre-66 | accepted (decision 95): a write that no command is meant for stays a success; the change hook may deliver it |
| HM-P0-pre-67 | accepted: an unevaluated bound falls back to the width, so the clamp is never narrower than go-fabric's range; phase 1 G reads whether a row attribute has such a bound |
| HM-P0-pre-68 | fixed `03c6d63`: `constLit` takes `uint64` |
| HM-P0-pre-69 | carried to the lift wave: go-ha2fabric sets `OnChange` before `Build` (a command in the window was dropped before, it is refused now; `changelog.md` states it) |
| HM-P0-pre-70 | carried to phase 2 X2 with the wire side of data-21 (line and bidi separators) |
| HM-P0-pre-71 | closed: the `-count=50 -race` run over the 56 timing tests was green on 2026-11-30 (1 349 s), recorded in `phase-0-register.md` |
