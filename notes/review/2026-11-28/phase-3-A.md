# Phase 3 A — architecture and tests

Scope: the package cut (`internal/arch`), the exported surface against the
one consumer (HM-P0-api-08, HM-P1-api-05), the generated form; test quality
(mutation in scratch), round-trip coverage per row, the coverage floors
(HM-P0-test-04, HM-P1-test-63), fuzz targets and corpus, `t.Parallel`,
flakes. Reviewer Opus, 2026-12-01. HEAD `75c356c` (`review/p3`, = origin/main
after #59). Consumer: go-ha2fabric `origin/main` `4144aba` (`git archive`).
Pins: go-fabric v0.31.0, go-hamqtt v0.42.0, go-ha-catalog v0.5.0.

Read: `CLAUDE.md`; `README.md` (Phases, Phase 3 units, Aspects, Method,
Finding IDs, Done; "Facts the cut rests on" :120-128); `decisions.md` rows
86–108 and "Reading for go-hamapping"/lessons; the phase-0/1/2 registers;
`internal/arch/arch_test.go`; `script/coverfloor/{main.go,floors.txt}`;
`Makefile` :60-90; `.github/workflows/ci.yml` :1-12, :117-146;
`fuzz_internal_test.go` (every target); `roundtrip_test.go` :1-212;
`plan.go` :20-130, :624-760; `binding.go` :283-365; `events.go` :25-90;
`snapshot.go` :13-60; `options.go` :91-115; `measure.go` :60-76;
`rows_gen_test.go`; `internal/gen/cmd/main_test.go`; slices of
`hostile_test.go`, `rows_test.go`, `snapshot_internal_test.go`,
`table_test.go`; go-hamqtt `model/import_cut_test.go` :18-104 @v0.42.0.

All work in scratch copies (`scratchpad/p3-A/{repo,mut,cov,old,old2}`); no
tracked file changed. Severity counts: 0 high, 1 medium, 10 low, 9 notes.

| ID | Sev | file:line | Claim | Reference | M/I | Proposed fix (standing guard) |
| --- | --- | --- | --- | --- | --- | --- |
| HM-P3-api-01 | medium | `internal/arch/arch_test.go:23-52,82-85` | The guard looks only at imports under `thingfabric.dev/go-fabric/`. It has no per-package cut, so a runtime import of `internal/rowfile`, `gopkg.in/yaml.v3`, `internal/gen` or a go-hamqtt package other than `model` stays green. The review's threat-model fact "rows are build-time data… the runtime reads the generated table" (`notes/review/2026-11-28/README.md:122-125`) rests on a one-time grep. A new package needs no entry either, which is the family lesson (decisions, lesson "A new package directory breaks an import-cut allow-list…"). | go-hamqtt `model/import_cut_test.go:25-36,77,104` @v0.42.0: a per-package allow-list that fails on a directory with no entry and on an entry with no directory | M: scratch bites. A root file importing `internal/rowfile` (`go build .` ok) or `gopkg.in/yaml.v3` leaves `TestImports` ok. A root file importing `node`, or a new `internal/zz` importing `node`, turns it red. | Add a per-package allow-list beside the facade rule, from `go list` at HEAD. Root: go-ha-catalog, go-hamqtt/model, the facade and defs. `internal/gen`: rowfile, go-ha-catalog, `device`, defs. `internal/gen/cmd`: gen, rowfile. `internal/rowfile`: yaml.v3, go-ha-catalog. `script/coverfloor` and `internal/arch`: none. The test fails on a directory with no entry and on a stale entry, with bite cases in `TestGuardRefuses`. Restate `CLAUDE.md:36-38` to name both forms. |
| HM-P3-api-02 | low | `internal/arch/arch_test.go:45-48` | `isDef` accepts any one-segment name under `cluster/spec/`, so `cluster/spec/spectest` passes in non-test code. That is go-fabric's test kit, which imports `im`, `tlv`, `internal/paritytest` and `testing`. `CLAUDE.md:36-38` claims "the `<cluster>def` packages only". | go-fabric `cluster/spec/spectest/clone.go:5-9` @v0.31.0; the cluster/spec subdirectories without a generated file: `spectest/`, `testdata/` | M: a root file importing `spectest` leaves `TestImports` ok, and `go build .` ok | Make `isDef` refuse `spectest`, or better, accept only a directory holding go-fabric's generated server file. Add `{"cluster/spec/spectest", false}` to the refused cases. |
| HM-P3-test-03 | low | `internal/arch/arch_test.go:66-85` | The walker has no test of its own. `TestGuardRefuses` holds `allowed` only. Two mutations of the walk keep both tests green: `isTest := true` (every file counts as a test; with it, a non-test file importing `node` stays green) and a prefix that never matches (the guard sees nothing). A guard that can go blind without turning red. | the code lines | M: both mutations in scratch, `go test ./internal/arch` ok | `TestImports` counts the go-fabric imports it judged in non-test files and fails below a floor (HEAD has more than 40). Or walk a `testdata/` fixture with one planted violation and expect exactly that error. |
| HM-P3-api-04 | low | `plan.go:62-64`, `:761`; `row.go:17-268` | Decides HM-P1-api-05 and HM-P0-api-08: **`Rows()` goes.** `Rows` is the only reason the row tree is exported: `Row`, `Cluster`, `Attr`, `Command`, `Field`, `Value`, `Linear`, `Quantity`, `Measurement`, `Part`, `Caveat`, `Event`, `Feature`, `OptionList`, `When`, `Set` (16 types, 81 exported fields) plus `RideOnPrimary`. Neither `Endpoint` nor `Verdict` refers to the tree (`Row string`). The consumer uses none of it, in production or tests. In this repo only `table_test.go` (external package) does. The shallow-clone aliasing of HM-P1-api-05 goes with it. | consumer type-checked against HEAD (`go/packages` over go-ha2fabric with `replace`, every `types.Info.Uses` into the module): no `Rows`, no row type, no `RideOnPrimary` | M (scanner output in Measurements) | Unexport the tree and `Rows` in v0.11.0 (decision 4): generator emits lower-case names, `table_test.go` moves to `package hamapping`, and the commit carries a `changelog.md` break line, a migration note ("the table is `docs/rows.md` / `rows/*.yaml`") and the break-ledger row. Standing guard: `TestExportedSurface`, the sorted exported identifiers (`go/types`) against a committed list, so a new export is a reviewed decision. |
| HM-P3-api-05 | note | `plan.go:24,32-60,78-117,124-127` | The rest of the unused surface stays, with a reason for each. `ErrNotBuilt` is the sentinel of `Patch.Err` (`plan.go:633`). `Patch.Key`/`.Value`/`.Reachable`/`.Events` are `Apply`'s record, which the tests read. `Endpoint.Type`/`.Declarations`/`.Features`/`.Bindings` are documented introspection; `BuildError`'s doc names edits of `Declarations`. `BuildError.Row`/`.Part`/`.Riders` are the documented recovery contract. `Plan.Device` stays. The generated form exports only the 32 `Method*` constants (`rows_gen.go:57-92`), and the consumer uses all 32. HEAD builds unchanged against the consumer: no break has landed yet. | `uses.txt` (Measurements) | M | None. The list above is the input to the v0.11.0 break ledger: `Rows` and the tree only. |
| HM-P3-test-06 | low | `script/coverfloor/floors.txt:3`; `main.go:50` | HM-P1-test-63, measured. The root floor 75 covers 4 356 statements, of which `rows_gen.go` has 3 319 (78.2 % covered). The hand-written runtime (978/1 037 = 94.3 %) could fall to 64.8 % before the root floor trips. | merged profile (Measurements) | M | Count `rows_gen.go` under its own key (`./rows_gen.go`; coverfloor's key becomes the file when the floors file names it). Floors measured minus about 2: `.` (hand-written) 92, `./rows_gen.go` 76, `internal/gen` 92, `internal/gen/cmd` 59, `internal/rowfile` 89, `script/coverfloor` 80 once it has tests (test-07). |
| HM-P3-test-07 | low | `script/coverfloor/main.go:63-76` | HM-P0-test-04. A package in the profile with no floor line passes silently, shown as "floor 0.0 %". `script/coverfloor` itself is at 0.0 % (0/74) with no test file. A new package without tests would pass in the same way, the coverage twin of api-01. | the code lines | M: crafted profile with `internal/newpkg` at 0 % → exit 0; `go test ./script/coverfloor` → `[no test files]` | Every package in the profile needs a floor line or `<pkg> exclude <reason>`, otherwise red. `internal/arch` has no statements; say so in the file. Add `main_test.go` (merge across binaries, refusal cases) and a floor for coverfloor. |
| HM-P3-test-08 | low | `script/coverfloor/main.go:50,113-134` | HM-P1-test-63, measured. A duplicate floor line silently keeps the last one: appending `. 0` lets a root at 0.0 % pass. A profile line without `:` panics (`slice bounds out of range [:-1]`) instead of an error. | the code lines | M: crafted floors and profile, coverfloor binary built in scratch | `readFloors` refuses a duplicate package and `readProfile` refuses a key without `:`, each with a case in the new `main_test.go`. |
| HM-P3-test-09 | low | `roundtrip_test.go`, `rows_*_test.go` | Round trip per row, measured with an `Apply`/`emit` trace over `go test -run '^Test' .`. There are 69 rows (60 mappable or partial, 9 unmappable), not 67. Rows with no `Apply` patch in any test: **binary_sensor/occupancy** (camera/camera and event/generic_switch have no apply line). Rows with commands but no command ever delivered: **media_player/speaker_volume, speaker_fixed_volume, speaker_mute_fixed_volume**. 43 of 150 delivering command lines (discard and refuse lines excluded) are never delivered by any test (list in Measurements). Running the fuzz seeds too (`go test .`) changes nothing. | trace in scratch (`zz_trace.go`) | M | Add a row-table round trip over every row, plus a test-only trace like the scratch one, with `TestEveryLineIsExercised` comparing the lines hit against `rows`. A new row or line without a round trip is then red. Add the four missing rows first. |
| HM-P3-test-10 | low | `fuzz_internal_test.go:556,600,787`; `testdata/fuzz/FuzzApply/*` | `FuzzApply`, `FuzzRender` and `FuzzMapBuilds` pick their row by index modulo the table size, so a committed crasher silently changes row when the table grows. Seed `uint16(71)` (#57) drove light/color_temperature at `73ca8e5` (56 plans); it now drives event/generic_switch (58 plans). 44 went from sensor/pressure to sensor/power, 84 from sensor/apparent_power to media_player/video_player. The regression corpus no longer replays what it was saved for. The named tests from #57 (`clamp_internal_test.go`) still hold the fix. | `git archive 73ca8e5`/`fdcabae` + scratch `TestZZSeedRows` | M | Take the row by ID: a `string` fuzz argument that names a row when it matches one, modulo only otherwise. Rewrite the corpus with IDs. Or add `TestFuzzCorpusHitsItsRow` mapping each corpus file to its row ID. |
| HM-P3-test-11 | low | `options.go:101-105`; `hostile_test.go:98-117`; `fuzz_internal_test.go:716-734` | A fix whose guard does not bite. HM-P2-pre-162 made `clean` keep U+200C, U+200D and the TAG characters. The mutation that drops ZWJ (`r == zwnj \|\| r == zwj \|\|` → `r == zwnj \|\|`) survives every `Test` and `FuzzCut`, because FuzzCut's property only forbids characters and `TestFormatCharactersCut` checks only the dropped ones. | the code lines | M: mutation M04 survived | Add a positive case: a ZWJ emoji sequence and a TAG flag label survive byte-identical (`TestFormatCharactersCut`). FuzzCut's property: every kept rune of the input that fits in `n` bytes is in the output. |
| HM-P3-test-12 | low | `events.go:81`; `hostile_test.go:120-134` | A missing boundary case. With `!t.After(p)` mutated to `t.Before(p)`, the same instant spelled differently (`…02.000+00:00` against `…02Z`) fires a press. The mutation survives: `TestEventReplayIsNoPress` replays only identical text, which `prev == s` already stops. | the code lines | M: mutation M02 survived | Add a case to `TestEventReplayIsNoPress`: the baseline instant again in another RFC 3339 spelling must fire no press. |
| HM-P3-test-13 | note | `binding.go:314`; `measure.go:62`; `snapshot.go:47` | Three more mutations survive, each a missing edge case. (a) dropping `max(*hi, 1)` in the crossed colour-limit swap (no test crosses with a high of 0); (b) `measure.set` notifying on an unchanged value (no test asserts that a repeated battery reading yields no patch); (c) the options bound `>` → `>=` (1 025 is refused in the test, 1 024 is never shown to map). | the code lines | M: M09, M10, M05 survived | Add one case each: crossed limits with `max_mireds: 0` give Min 1; a repeated battery `Apply` returns no measurement patch; a select with exactly 1 024 options maps. |
| HM-P3-test-14 | note | `fuzz_internal_test.go:337-357,620-626` | `fzPlans` skips a row whose host ports the fuzz plan cannot serve without a word (`:348`, `b.noPorts`). 58 of the 59 eligible rows are built (camera/camera is missing). `TestFuzzPlansCoverTheRows` still says "reaches every row with an endpoint of its own". There is no harm today, since the camera row has no apply line. | the code lines | M: `-v` logs "58 rows built"; 60 non-unmappable rows, one riding | Record a skipped row in `refused` unless it is on a named list (`camera/camera`), and assert `len(plans)+len(expected) == eligible`. |
| HM-P3-test-15 | note | `fuzz_internal_test.go:507-524` | `fzKeys` allows `color`, `color.r/g/b/h/s` on every command, not only those with `Derive`. A value that became a `color…` key on any other command would pass `FuzzRender`'s injection property. | the code lines | I | Add the derive keys only when `cmd.Derive != ""`. |
| HM-P3-test-16 | note | `internal/gen/cmd/main_test.go:38-39` | `TestRun` ignores both `ReadFile` errors. Two missing files compare equal (nil = nil). | the code line | I | `t.Fatal` on either error. |
| HM-P3-test-17 | note | all `_test.go` | `t.Parallel`: 0 of 182 tests. **Can run in parallel:** the 86 `serve` tests (one fabrictest site each). Scratch: `t.Parallel()` in `serve`, once per top-level test, leaving out `TestClimateDeadbandZero`. The suite stays green in 3 of 3 runs, 28.6 s → 20–22 s. **Must stay serial:** `TestClimateDeadbandZero` (`slog.SetDefault`, `rows_climate_test.go:354`), `catalog_internal_test.go:25,28` (`AllocsPerRun`), `TestApplyCostIsIndependentOfListLength` (`testing.Benchmark`), and anything that reads the shared `fzPlans` while a fuzz target applies to them. | scratch runs | M | Optional. A gain of a quarter does not pay for the shared-state risk unless CI time matters. If adopted: `t.Parallel` in the test functions (not in `serve`, which some tests call twice; it panicked in scratch), with the serial tests named above in a comment. |
| HM-P3-test-18 | note | flakes | No flake found. `-race -count=20` (CGO on) over the timing tests passed (39.9 s): `TestCloseInsideOnChange` (20 s `time.After`), `TestLock` (fake clock), `TestLevelWithOnOff*`, `TestChangeLineAfterCloseReachesNoOne`, `TestEventReplayIsNoPress`, `TestCloseDropsTheCallbacks`, `TestBuildAfterCloseRefused`. No `time.Sleep` in tests; waits are `site.Eventually` with 10 s deadlines (`roundtrip_test.go:122,142`). CRLF: both golden comparisons are line-ending-neutral (`rows_gen_test.go:32,39`; `main_test.go:30,40`). `.gitattributes` has `eol=lf`. The fuzz corpus files are plain-text "go test fuzz v1" and LF. Paths use `filepath`. | scratch runs, greps | M | None. |
| HM-P3-test-19 | note | `.github/workflows/ci.yml:7` | The header says `fuzz-smoke (the row loader)`. There are 9 targets in 2 packages: 8 in the root, `FuzzParse` in `internal/rowfile`. The `fuzz-smoke` job runs `make fuzz-smoke FUZZTIME=20000x` (`:145`), which lists every package's targets. Counted both ways: grep 9, `go test -list '^Fuzz'` over `go list ./...` 9. The job is required. For unit D (workflow text). | the code line | M | Restate the comment: "every Fuzz target of every package". |
| HM-P3-api-20 | note | root package | The split is coherent. Plan/build (`plan.go`), binding and command path (`binding.go`), values (`value.go`), labels and options (`options.go`), snapshot, thermostat, events, measure and ports each own one concern, and helpers are unexported. Nothing else belongs in `internal/`: the row tree cannot move there, because `rows_gen.go` calls unexported runtime helpers, so api-04's unexporting is the cut. `internal/gen`, `internal/gen/cmd` and `internal/rowfile` are build-time and unexported by path. `script/coverfloor` is a tool (`package main`). | `go list -f '{{.Imports}}'` per package | M | None beyond api-01 and api-04. |

## Measurements

- **Imports** (`go list`, non-stdlib, without `cluster/spec/<x>`):
  - root: go-ha-catalog, go-hamqtt/model, go-fabric contract, device and eligibility.
  - root tests add: internal/gen, internal/rowfile, fabrictest, node, controller/client, cluster/spec, cluster/camera.
  - `internal/gen`: rowfile, go-ha-catalog, device.
  - `internal/gen/cmd`: gen, rowfile.
  - `internal/rowfile`: yaml.v3, go-ha-catalog.
  - `script/coverfloor` and `internal/arch`: none.
- **Arch bites** (`go test -run TestImports$ ./internal/arch` in scratch):
  - turn it red: a root file importing `node` (`zz_bite.go`); a new `internal/zz` importing `node`.
  - stay ok: a root file importing `cluster/spec/spectest`, `internal/rowfile` or `gopkg.in/yaml.v3`.
  - Walker mutations `isTest := true` and a never-matching prefix: ok, also with the `node` bite in place under the first.
- **Surface** (`go/types`, `scratchpad/p3-A/surface.txt`): 184 exported entries, 32 of them `Method*`.
- **Consumer use** (`go/packages` over go-ha2fabric `4144aba` with `replace` to the scratch HEAD; `go build ./...` and `go vet ./internal/...` clean):
  - top level: `Map`, `StableKey`, `Options`, `Plan`, `Verdict`, `BuildError`, `Discard`, `WebRTCSessionBounds`, `WebRTCSessionEviction`, and the 32 `Method*`.
  - fields: `Discard.{Cluster,Command,Entity}`, `Patch.{Cluster,Err}`, `Plan.Endpoints`, `Endpoint.{Key,Options,Riders,Row}`, `Verdict.{Key,Row,Verdict}`, `BuildError.{Key,Owner}`, `Options.{Name,Ports,StableKey}`.
  - methods: `Plan.{Apply,Build,Close,DeviceFor,OnChange,OnDiscard}`.
- **Coverage**: per-package `go test -count=1 -coverpkg=./... -coverprofile` for `.`, `internal/gen`, `internal/gen/cmd`, `internal/rowfile`, `internal/arch` and `script/coverfloor`, merged and run through the HEAD coverfloor binary.

  | Package | Covered | % |
  | --- | --- | --- |
  | `.` | — | 82.0 |
  | `.` hand-written | 978/1 037 | 94.3 |
  | `rows_gen.go` | 2 595/3 319 | 78.2 |
  | `internal/gen` | 1 272/1 349 | 94.3 |
  | `internal/gen/cmd` | 14/22 | 63.6 |
  | `internal/rowfile` | 302/330 | 91.5 |
  | `script/coverfloor` | 0/74 | 0.0 |

  Every floor holds. Phase 0 measured the root at 83.0 %.
- **Mutations** (`go test -count=1 -run '^Test' .`, scratch `mut`):

  | Mutation | Result |
  | --- | --- |
  | M01 `forget` dropped | killed (`TestEvent`) |
  | M02 `notLater` boundary | **survived** |
  | M03 `toText` Trunc | killed |
  | M04 ZWJ dropped | **survived** |
  | M05 options `>=` | **survived** |
  | M06 attribute `>=` | killed |
  | M07 `changedOrWritten` without writes | killed (9) |
  | M08 coupled arm without `applying` | killed (11) |
  | M09 colour-limit clamp | **survived** |
  | M10 measure notifies on equal | **survived** |
  | M11 `deliver` without fn succeeds | killed (4) |
- **Command lines never delivered in any test** (row, cluster, index into the cluster's `Commands`; discard and refuse lines excluded):

  | Row | Cluster | Lines |
  | --- | --- | --- |
  | climate/air_conditioner | Thermostat | 0–3, 5–11 |
  | climate/thermostat | Thermostat | 0, 3–6 |
  | cover/window_covering | WindowCovering | 1, 5 |
  | fan/fan | FanControl | 0, 3, 18 |
  | light/color_temperature | OnOff | 0 |
  | light/color_temperature | LevelControl | 0 |
  | light/extended_color | ColorControl | 0, 1 |
  | light/extended_color | OnOff | 0 |
  | light/extended_color | LevelControl | 0 |
  | light/rgb | ColorControl | 3 |
  | light/rgb | OnOff | 0 |
  | light/rgb | LevelControl | 0 |
  | media_player/speaker | OnOff | 0 |
  | media_player/speaker_fixed_volume | OnOff | 0–2 |
  | media_player/speaker_mute | LevelControl | 0 |
  | media_player/speaker_mute_fixed_volume | OnOff | 0–3 |
  | media_player/speaker_volume | LevelControl | 0 |
  | media_player/video_player | KeypadInput | 0 |
  | switch/plug | OnOff | 0 |
  | water_heater/thermostat | Thermostat | 1 |

  Total 43.
- **Shadowed rows** (`find(fzEntity(r)) != r`): only climate/no_heating_or_cooling (→ climate/thermostat), as the fuzz comment expects. A `binary_sensor` with device class `occupancy` maps to binary_sensor/occupancy.
- **Fuzz**: 9 targets, every one run by `make fuzz-smoke` and the required CI job. The committed corpus is FuzzApply ×3 and FuzzScalars ×1. Properties:
  - FuzzLookupState: no panic; the primary value is found.
  - FuzzScalars: finite; no wrap; `conv` clamps.
  - FuzzConvert: finite in, finite or refused out.
  - FuzzRender: JSON with the row's keys only.
  - FuzzApply: no `Patch.Err` but `errNoEndpoint`.
  - FuzzMap: one verdict per entity, in order; `*BuildError`.
  - FuzzCut: valid UTF-8, at most `n` bytes, no dropped class.
  - FuzzMapBuilds: mappable ⇒ builds, `Apply` without error.
  - FuzzParse: parsed ⇒ `Check` passes.

## Not read / not done

- No full gate (`make ci`, `make race`, `make cover-check`) over the repo, as the brief says. The coverage numbers come from single-package profiles merged in scratch.
- No fuzzing beyond the seed corpus runs (the `go test .` run includes them); no target was fuzzed for time.
- `internal/gen` and `internal/rowfile` were not mutated. Their tests were read only where a finding cites them.
- `gremlins` was not run, since the root suite takes 30 s per mutant. The 11 mutations were chosen by hand at fixed or documented branches.
- The `t.Parallel` experiment was not run under `-race`.
- Row semantics, citations and docs were not read (units C and D).
