# Phase 3 fix wave — I1 (code, API, architecture, tests)

Branch `p3-i1` from `23ecfc4`; local commits only. Brief `notes/briefs/2026-12-01-p3-fix-I1.md`. Guards at the end:
`gofumpt -l .` empty, `golangci-lint run` 0 issues, `go test ./...`: everything green except the three tests that are red
by design until the other path sets land (below). Mutations were run in a scratch copy, never in the worktree.

## Items

| ID | Commit | Change | Guard and bite (mutation → red) |
| --- | --- | --- | --- |
| api-01 | `8c64b2c` | `internal/arch`: `packageImports`, a per-directory allow-list of the non-standard imports of non-test files (root, internal/gen, gen/cmd, rowfile, arch, coverfloor, script/cite), from `go list`; red on a directory without an entry and on a stale entry | root→`internal/rowfile`, root→`gopkg.in/yaml.v3`, root→`node`, root→`cluster/spec/spectest`: each red (`not in its package's allow-list`, the last two also by the facade rule); new `internal/zz`: red (`without an entry`); fixture test `TestPackageGuardSeesNewAndStale` |
| api-02 | `8c64b2c` | `isDef` refuses `spectest`, `testdata` and any name not lower-case letters and digits | `{"cluster/spec/spectest", false/true}`, `{"cluster/spec/testdata", false}` in `TestGuardRefuses` |
| test-03 | `8c64b2c` | `TestImports` counts the go-fabric imports it judged in non-test files (102 today, floor 40); `TestImportsSeesAPlantedViolation` walks `internal/arch/testdata/planted` | `isTest := true`: red (judged 0; planted walk sees nothing); prefix `go-fabricX/`: red (same) |
| test-06/07/08 | `566194e` | coverfloor: a `./file.go` key counts a file apart from its package (`./rows_gen.go`); every profiled package needs a floor or `exclude <reason>`; duplicate keys, a floor outside 0..100, `exclude` without a reason and a profile key without `:` refused (exit 2); `run()` testable; `main_test.go`; floors §5 (`.` 92, `./rows_gen.go` 76, gen 92, gen/cmd 59, rowfile 89, coverfloor 80) | no duplicate check, no colon check (panic), a missing line passing, the file key ignored: each red in `main_test.go`. Measured now: `.` 95.2, `./rows_gen.go` 82.1, gen 94.3, gen/cmd 63.6, rowfile 91.5, coverfloor 94.6 — all hold |
| api-04 | `bb33ad9` | `Rows` removed, `RideOnPrimary` → `rideOnPrimary`, the 16 row types → `rowSpec`, `clusterSpec`, … `setSpec` (a go/types rename; no shadowing found); `Value`'s embedded `Linear` becomes the named field `Linear linearSpec`; the generator emits the new names; `export_test.go` gives the external tests `Rows()` and aliases `Row`, `Cluster`, `Linear`, `When` (tests only, so `table_test.go` needs no move); `TestExportedSurface` against `testdata/exported.txt` (84 identifiers, `-update-surface` rewrites it) | a new exported `AllRows`: red |
| test-11 | `df3e696` | `TestFormatCharactersKept` (ZWJ sequence, ZWNJ word, TAG flag byte-identical); FuzzCut: the output is the longest run of kept runes within n | M04 (zwj dropped): red (test and FuzzCut seed) |
| test-12 | `df3e696` | `TestEventReplayIsNoPress`: the baseline instant in three other RFC 3339 spellings fires nothing | M02 (`t.Before(p)`): red |
| test-13 | `df3e696` | crossed limits with `max_mireds: 0` give 1..500; `TestRepeatedBatteryIsNoPatch`; `TestOptionsAtTheBound` (a switch with 1 024 options maps, 1 025 refused; a select would be refused for 255 modes first, so it cannot see the bound) | M09: red; M10: red; M05 (`>=`): red |
| test-15 | `df3e696` | `fzKeys` adds the colour keys only when `cmd.Derive != ""` | `derive` writing `color.r` for an unknown name: FuzzRender red in 1 s |
| test-16 | `df3e696` | `t.Fatal` on both `ReadFile` errors | — |
| test-10 | `081aa47` | FuzzApply, FuzzRender, FuzzMapBuilds take a `row string`: a known row ID wins, modulo otherwise (`fzPick`); the three corpus files name the rows they were saved for (44 sensor/pressure, 84 sensor/apparent_power, 71 light/color_temperature, from the verifier); `TestFuzzCorpusNamesItsRow` | a corpus file naming `sensor/gone`: red |
| test-14 | `081aa47` | `fzPlans` records a row it cannot serve unless `fzUnserved` names it (`camera/camera`); built + refused + named = eligible (59) | empty `fzUnserved`: red; the record removed: red (58 ≠ 59) |
| test-09 | `a1fb9fd` | test-only trace: `traceLine` (nil in production; `emit` on delivery, `Apply` on a cluster patch or a measurement change) set by `TestMain` (`trace_test.go`), which after a full run (no `-run`/`-skip`/`-fuzz`, all green) fails `TestEveryLineIsExercised`: every row with an Apply line patched, every delivering line (not discard/refuse) delivered. `neverDelivers` names five lines with reasons (climate/thermostat and climate/air_conditioner Thermostat 6, water_heater/thermostat Thermostat 1, fan/fan FanControl 18: the payload never renders, by design; fan/fan FanControl 3: see requests); a stale or delivered entry is red. `lines_test.go`: round trips for binary_sensor/occupancy and all 43 lines of phase-3-A's list | `TestLinesPlugOn` and `TestLinesOccupancy` disabled: red, naming both |
| doc-53 | `b9f2809` | `OnChange` doc: with no function (before, nil, after Close) a handled line is refused with an error status, a change line succeeds unseen | the pinning tests (`TestUndeliverableCommandIsRefused`, `TestChangeLineAfterCloseReachesNoOne`) |
| doc-54 | `b9f2809` | `eventSpec` doc: the RFC 3339 not-later rule | `TestEventReplayIsNoPress` |
| doc-64 | `b9f2809` | no review ID in an exported doc (`go doc -all .` has none); IDs stay in unexported comments and tests | — |
| doc-56 test | `1d02c64` | `notices_test.go`: each direct require has a `### ` section of the notices naming `` `module` `` and `` `version` `` | red now (4 modules) |
| sup-57 test | `1d02c64` | `toolpins_test.go`: one `<TOOL>_VERSION ?= v…` per tool (gofumpt, golangci-lint, govulncheck, go-licenses) in the Makefile; no `<TOOL>_VERSION:` and no `<tool>@v<digit>` in `.github/workflows/*.yml` | red now: Makefile lacks two pins (I2), `ci.yml:30-33` (coordinator) |
| cite-101/105/106/108/150 | `9d53840` | every go-fabric cite of my Go files at v0.31.0, applied by (file, line, span) from `repoint-map.json` (`same`) and `repoint-read.tsv` (`read`), in the form `go-fabric <path>:<lines> @v0.31.0`, full path, one line; `bounds.go:232-233`, `conformance.go:14`, `options.go:151`, `rows_test.go:619` (already v0.31.0) brought into the same form; `rows_select_test.go:76` and `plan.go:432-433` full paths; go-hamqtt `model/entity.go:27-40 @v0.42.0`; connectedhomeip `rows_test.go:720` full path, pin `6170af84` (decision 109); matter.js `rowports.go` full path | `script/cite` (I2) |
| — | `e0bc2a9` | lint fixes of the new tests | — |
| regen | last | `rows_gen.go` with the lower-case names (`docs/rows.md` unchanged) | — |

## Fact note (non-`same` cites; read at the pin)

- go-fabric `device/defaults_declared.go:163-171 @v0.31.0` → `newModeSelectServer` returns `notServed` without a `ModeSource`, else `modeselect.NewServer` on it (`options.go:227`, holds).
- go-fabric `device/device.go:492-496 @v0.31.0` → a declared cluster with a port that the self-held server refuses fails the build; `:498-506` → otherwise the default selection keeps the generated server (logged), whose commands are unimplemented until handlers are registered (`ports.go:24-26`, holds).
- go-fabric `cluster/spec/doorlock/server_gen.go:932-958 @v0.31.0` → `StateSource`: LockState read at every read, none stored; UnlockWithTimeout and the auto-relock arrive as UnlockDoor and LockDoor; `:1067` → `Declare.StateSource`. `cluster/lock/doorlock_server.go:122-129` → `StateSource = lockdef.StateSource`; `:672-690` → `sourceAdapter` answers LockState from the source; `:856-884` → `lockCommand`: actuate, a lock stops the relock, an unlock arms it; `:1006-1019` → the actuation becomes `LockInvoke(CmdLockDoor|CmdUnlockDoor|CmdUnboltDoor)` (`rowports.go:22-33`, holds; the old `:131-132` port is now the generated type).
- go-fabric `cluster/spec/bridgeddevicebasicinformation/definition_gen.go:430-436 @v0.31.0` → VendorName "max 32"; `device/bridged_basic_information.go:75-82` → `checkBridgedInfoOptions` refuses an `Options.Vendor` beyond VendorName's constraint (ErrConfiguration); `endpoint/spec.go:56-61` → VendorName served as stated, one beyond the constraint refuses the assembly (`plan.go:426-430`). The old pinless `endpoint/spec.go:159-166` was `labelMaxBytes` at v0.23.0/v0.25.0 and is `ComposeNodeLabel` at v0.31.0: the inventory's inferred pin was wrong, so not a `same` re-point.
- go-fabric `cluster/spec/modeselect/definition_gen.go:252 @v0.31.0` → SupportedModes "max 255" (`rows_select_test.go:76`; `options.go:117-121` with `:54` Mode uint8, `:53` Label max 64, `:235` Description max 64).
- go-hamqtt `model/entity.go:27-40 @v0.42.0` → `type Entity interface`, Key the only identity (C: identical to v0.38.0).

## Left out, decided differently

- `table_test.go` stays `package hamapping_test`: it uses the external rig (`rig`, `entity`, `testDevice`); `export_test.go` bridges the row tree instead of a move.
- Cites of core, matter.js, hub and go-ha-catalog in Go files keep their `path:lines at <pin>` form (pin after the path, not a cite-106 case); `thermostat.go:12` names symbols, no lines.
- `TestEveryLineIsExercised` is a `TestMain` check, not a test function: it runs on a full, green package run only (CI's `go test ./...`, `make cover`, `make race`).

## Requests to the coordinator

1. **CLAUDE.md:36-38** (I2): "non-test code imports `device`, `contract`, `schema`, `eligibility` and the generated `<cluster>def` packages only, and each package directory only what its allow-list in `internal/arch` names (the runtime: never the row loader, the YAML parser or the generator; test code may also use go-fabric's in-process test kit)".
2. **Red until integration:** `TestPackageImports` (stale `script/cite` entry until I2's package lands; if its non-test files import anything beyond the standard library, the entry changes); `TestNoticesNameEveryDirectRequire` (I2: each section names `` `module` `` and `` `version` ``, also a section for `golang.org/x/mod` once it is a direct require, decision 111); `TestToolPins` (I2 Makefile `GOVULNCHECK_VERSION ?= v1.10.0`, `GOLICENSES_VERSION ?=`; coordinator `ci.yml:30-33` env removed, `make setup`).
3. **floors.txt** needs a line for `script/cite` (a floor or `exclude <reason>`) once it is in the profile; otherwise coverfloor is red.
4. **Changelog** (I2): verifier §1 task 5 line; nothing to add for the internal `Linear` field.
5. **fan/fan FanControl line 3** (`change: [PercentSetting]`) can never fire: the row declares no FanControl command (no Step feature) and `changed` takes command origins only. Named in `neverDelivers`; a row question (drop the line or select Step) for I2/owner.
