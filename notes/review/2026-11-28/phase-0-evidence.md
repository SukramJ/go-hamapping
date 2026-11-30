# Phase 0 — mechanical evidence and fuzz (go-hamapping)

- **Code:** branch `p0-fuzz` from `review/p0` at `d717de6` (the lift:
  go-fabric v0.31.0, go-hamqtt v0.42.0, go-ha-catalog v0.5.0, the catalog
  decoded once). Every `file:line` below is at `d717de6` unless it names
  `fuzz_internal_test.go`, which the commit before this note adds.
- **Toolchain:** go1.27.4 linux/amd64, gofumpt v0.12.0.
- **Date:** 2026-11-30. The coordinator's gates (`scratchpad/gates/summary.txt`,
  HEAD `d717de6`, clean) ran before this agent's fuzz runs; every fuzz run
  here was pinned to two workers (`GOMAXPROCS=2`, `-parallel 2`).
- **Scope:** the brief's tasks (a)–(e). No gate, no repo-wide lint was run
  by this agent.

## Fuzz targets

None existed in the root package at the baseline; `internal/rowfile`
had `FuzzParse`. Six targets in `fuzz_internal_test.go` (package
`hamapping`, helpers prefixed `fz`). A byte-driven generator (`fzSrc`)
builds nested maps, slices, every integer and float kind, `json.Number`,
pointers and the edge floats and spellings (`fzSpecial`,
`fzSpecialText`); map keys come from a dictionary of every key, state,
unit and option the rows read (`fzDict`).

| Target | Property | Execs (60 s) | Result |
| --- | --- | --- | --- |
| `FuzzLookupState` | `lookupState` and `path` never panic on any state; a scalar state's primary value is the value itself | 53 699 | PASS |
| `FuzzScalars` | `toFloat`/`toInt`/`toText`/`conv` never panic; a number read as ok is finite; an integer read as ok is the number's integer part (an out-of-range value refused, never wrapped); `conv[T]` rounds and clamps into T for all eight kinds | 57 596 ¹ | **FAIL** at its seeds: HM-P0-state-05, HM-P0-state-06 |
| `FuzzConvert` | `convert`/`convertIn` over a finite number, any linear, func, unit table, `Per`/`Times` source: finite or refused | 66 684 | PASS |
| `FuzzRender` | every command of every row (parts included), any controller values: a JSON object whose every key path is one of the row's field keys or a `derive` key (a value never becomes a key), a raw payload, or a refusal | 41 835 | PASS |
| `FuzzApply` | every row with an endpoint of its own (56, built once on an unserved device through `endpoint` + `Build`, bound to the row directly so a shadowed row is reached), 1–3 arbitrary `model.State`s each: no panic, every patch set or `errNoEndpoint` | 59 756 ¹ | **FAIL**: HM-P0-bound-07, two corpus entries kept |
| `FuzzMap` | 0–5 entities of any catalog platform with arbitrary class, unit, state class, up to 299 options, min/max/step, `Extra` and `supported_features`, any device: one verdict per entity in order, keyed by the entity; `Build` succeeds or returns a `*BuildError` | 29 736 | PASS |
| `FuzzParse` (`internal/rowfile`, existing) | as before | 366 129 | PASS |

¹ With the known failure classes skipped through a local, uncommitted
switch, so the rest of the input space was searched; the committed
targets are strict.

`TestFuzzPlansCoverTheRows` holds that every row with an endpoint of its
own builds with the synthetic entity, so a refused entity cannot hide a
row from `FuzzApply`.

**Corpus:** `testdata/fuzz/FuzzApply/bddcc8626ce171f8` (`sensor/apparent_power`,
a value of 9.22e18) and `testdata/fuzz/FuzzApply/43ff036279d6e43f`
(`sensor/pressure`, −9.22e18). The `FuzzScalars` regression inputs are its
inline seeds (`fzSpecial`, `fzSpecialText`). **At this branch's HEAD
`go test .` and `make fuzz-smoke` are red** on these inputs by design;
they turn green with the fixes of HM-P0-state-05, -06 and HM-P0-bound-07.

### `Makefile`

`fuzz-smoke` (model: go-hamqtt's): for each package of `go list ./...`,
lists `^Fuzz` with `go test -list` (a compile failure aborts, `set -e`),
runs each target for `FUZZTIME` with `GOMAXPROCS=$(FUZZPROCS)` and
`-parallel $(FUZZPROCS)` (default 2), and fails when no target ran. The CI
call `make fuzz-smoke FUZZTIME=20000x` (`ci.yml:121`) keeps working: the
knob is passed to `-fuzztime` unchanged. Seven targets are listed (six
root, `FuzzParse`). Checked with `make fuzz-smoke FUZZTIME=200x`: lists
and runs, stops at `FuzzScalars` (above). `CLAUDE.md:18` now says "every
fuzz target"; `CLAUDE.md:110` ("No `make fuzz-smoke` when the row
loader's inputs did not move") is stale, HM-P0-doc-11.

## Findings

| ID | Severity | One line |
| --- | --- | --- |
| HM-P0-test-01 | note | Windows run 40155027229 failed on CRLF, not on a racing goroutine; fixed in #4 |
| HM-P0-sup-02 | note | run 43194010124 failed on GO-2026-6859 in go1.27.3's `net/http`; closed by Go 1.27.4 |
| HM-P0-test-03 | low | 56 timing-dependent tests share three wall-clock risks (budgets, the 16-slot channels, `noMore`) |
| HM-P0-test-04 | note | coverage: root 83.0 % (runtime 93.1 %, `rows_gen.go` 79.4 %), floors hold; ten least-covered functions |
| HM-P0-state-05 | low | `toInt` wraps a value outside int64 to MinInt64 and reports ok |
| HM-P0-state-06 | low | `toFloat` reads `json.Number("NaN"/"Inf")` as ok with a non-finite value |
| HM-P0-bound-07 | medium | `conv` clamps to the Go type, not the attribute's constraint: the Set is refused and the value goes stale |
| HM-P0-api-08 | note | the consumer calls 7 functions/methods and every `Method*`; the row type tree, `Rows`, `RideOnPrimary`, `ErrNotBuilt` are unused there |
| HM-P0-state-09 | low | a negative `supported_features` mask turns on every feature flag |
| HM-P0-doc-10 | note | `rows_test.go:481-487` carries two contradicting comments on the relock clock |
| HM-P0-doc-11 | note | `CLAUDE.md:110` ties `fuzz-smoke` to the row loader only |

No finding is held: no panic, no unbounded allocation and no injection
into a payload was found (`FuzzRender` held for 41 835 inputs), so
`held/phase-0-evidence-held.md` was not written.

### HM-P0-test-01 — note — the Windows failure was line endings

Run 40155027229 (2026-10-25, PR #4 at `a89aa54`, job `test (windows-latest)`).

**Measured** (log fetched once, grepped): `--- FAIL: TestRun`,
`main_test.go:39: rows_gen.go differs from the committed one` and the same
for `docs/rows.md`, package `internal/gen/cmd`; every other package ok.
`.gitattributes` did not exist at `a89aa54` (`git show a89aa54:.gitattributes`:
no such path); it arrived in the squash `8f80074` of the same PR with
`* text=auto eol=lf`, and `internal/gen/cmd/main_test.go:29-42` now
compares line-ending-neutrally.
**Claim.** The failure is the CRLF class, not the "reads state after
starting the racing goroutine" class: the test that failed starts no
goroutine. The plan's lesson row (`decisions.md`, "Lessons carried in",
the `h1/rows` line) and the `README.md` phase 0 row name the wrong class.
**Fix.** Correct the lesson row's wording; nothing in code.

### HM-P0-sup-02 — note — the security run failed on a standard-library vulnerability

Run 43194010124 (2026-11-12, `chore(deps): go-fabric v0.22.0`, job
`security (vuln + licenses + secrets)`). **Measured:** `govulncheck`:
GO-2026-6859 (HTTP/1 server crash, `MaxBytesReader` header race,
`net/http@go1.27.3`, fixed in 1.27.4), trace
`plan.go:547:4: hamapping.Plan.Close calls levelcontrol.listen, which
eventually calls http.bodyEOFSignal.Read`. `go.mod:3` is now `go 1.27.4`
and the coordinator's `make vuln` at `d717de6` exited 0.
**Claim.** Closed by the toolchain bump; the trace is reachability
through go-fabric's graph, not this module's use of `net/http`.
**Fix.** None.

### HM-P0-test-03 — low — the timing-dependent tests

**Measured** (`grep` for `time.Sleep`, timers, `WithTimeout`/`WithDeadline`,
`go func`, `select`, `Eventually`, `t.Parallel`): no `time.Sleep`, no
`go func`, no `t.Parallel` in any test. The timing lives in the rig
(`roundtrip_test.go`) and every test that serves a plan through it: 56
tests (list below). Three classes:

1. **Wall-clock budgets.** `serve` gives the whole test 60 s
   (`roundtrip_test.go:60`); `command` and `discard` wait 10 s each
   (`:122`, `:142`) through `Site.Eventually`. A loaded Windows `-race`
   runner that stalls past a budget fails the test. Low risk: the budgets
   are two orders above a normal run (`make race` root package: 38.6 s for
   124 tests).
2. **The 16-slot channels.** `OnChange`/`OnDiscard` push into buffered
   channels of 16 (`:64-66`); `deliver` runs inline in the controller's
   request (`plan.go:643-656`). A test that triggers more than 16
   commands without reading blocks the node's handler until the 60 s
   context ends. No test does today (inferred from the helpers' use:
   every invoke is followed by `command()` or `noMore()`).
3. **`noMore`** (`:161-174`): `Site.Settle`, then a non-blocking
   `select`. A command delivered after `Settle` returns is missed: the
   risk is a false pass, not a flake.

None is of the HM-P0-test-01 class. `TestLock`'s relock
(`rows_test.go:488`) runs on the site's fake clock, which `Eventually`
advances.

**For the coordinator** (not run here):

```sh
CGO_ENABLED=1 go test -race -count=50 -timeout 60m -run '^(TestVacuum|TestValve|TestWaterHeater|TestClimateAirConditioner|TestClimateRangeOnWrite|TestClimateRangeOnRaiseLower|TestClimateRangeOnWriteOfBoth|TestClimateHeatCoolUnchanged|TestCoverTypeByTilt|TestCoverTiltOnlyPositional|TestCoverTiltOnlyBinary|TestCoverLiftBinaryTilt|TestCoverLiftTilt|TestCoverStopTilt|TestCoverLiftPositionFromState|TestCoverGoToLiftWithoutSetPosition|TestCoverPositionAwareTiltWithTilt|TestButton|TestScript|TestScene|TestAutomation|TestEvent|TestMediaPlayerSpeaker|TestMediaPlayerMute|TestMediaPlayerTV|TestSelect|TestSelectRepeatedLabels|TestSensorCarbonDioxide|TestSensorConcentrationUnits|TestSensorElectricalQuantities|TestSensorFlowAndSoil|TestBinarySensorCold|TestSwitchRoundTrip|TestLightOnOff|TestLightDimmable|TestLightBrightnessScale|TestLightColorTemperature|TestLightExtendedColor|TestLightHSWithoutXY|TestLightRGB|TestSensorTemperature|TestSensorHumidity|TestSensorPressure|TestSensorIlluminance|TestSensorElectrical|TestSensorBatteryRidesOnPrimary|TestSensorBatteryAlone|TestBinarySensors|TestCover|TestCoverOpenCloseOnly|TestCoverPositionNoStop|TestClimate|TestLock|TestFanModeBands|TestFan|TestWaveRowsServe)$' .
```

The test files: `rows_appliance_test.go` 3, `rows_climate_test.go` 5,
`rows_cover_test.go` 9, `rows_input_test.go` 5, `rows_media_test.go` 3,
`rows_select_test.go` 2, `rows_sensor_test.go` 5, `rows_switch_test.go` 1,
`rows_test.go` 22, `rows_wave_test.go` 1 (each test's `file:line` in
`scratchpad/evidence/timing-tests.txt`).
**Fix.** None required before the stress run; if it flakes, a
`t.Fatal` when the channel is full instead of a blocking send.

### HM-P0-test-04 — note — coverage

**Measured** from the coordinator's `gates/cover.out` (`-coverpkg=./...`,
HEAD `d717de6`), blocks merged across test binaries (a block covered by
any binary counts), statements weighted:

| Package | Covered / statements | % | Floor (`floors.txt`) |
| --- | --- | --- | --- |
| `.` | 2 793 / 3 367 | 83.0 | 75 |
| — hand-written runtime (without `rows_gen.go`) | 809 / 869 | 93.1 | — |
| — `rows_gen.go` | 1 984 / 2 498 | 79.4 | — |
| `internal/gen` | 972 / 1 032 | 94.2 | 88 |
| `internal/gen/cmd` | 13 / 22 | 59.1 | 55 |
| `internal/rowfile` | 262 / 286 | 91.6 | 85 |
| `script/coverfloor` | 0 / 74 | 0.0 | (none) |

The re-measure agrees with `make cover-check`'s numbers to the tenth.
Every floor holds with 4–8 points of headroom. The ten least-covered
runtime functions (`go tool cover -func`): `options.go:263 name` 50.0 %,
`binding.go:248 server` 66.7 %, `options.go:35 optionList` 66.7 %,
`rowports.go:86 LockInvoke` 69.2 %, `binding.go:419 derive` 72.4 %,
`binding.go:402 isNil` 75.0 %, `binding.go:148 attr` 77.8 %,
`plan.go:306 find` 80.0 %, `value.go:191 toFloat` 81.0 %,
`plan.go:191 Map` 81.5 %. The fuzz targets cover `derive`, `isNil`,
`toFloat` and `Map`'s branches now; the profile predates them.
**Fix.** Phase 3 (floors' arithmetic): a floor for `script/coverfloor`
or its exclusion stated.

### HM-P0-state-05 — low — `toInt` wraps an out-of-range number

`value.go:230-239`: `int64(f)` of a float outside int64's range is
implementation-defined in Go; on amd64 it yields MinInt64.

**Measured** (`FuzzScalars` seeds): `toInt(1e300)`, `toInt(-1e300)`,
`toInt(±MaxFloat64)`, `toInt(2^63)`, `toInt(uint64 max)`,
`toInt("9223372036854775808")`, `toInt(json.Number("1e19"))` all return
`-9223372036854775808, true`.
**Inferred** reach: `features` (`binding.go:130`, a `supported_features`
of 1e300 reads as no flags) and a controller field into an `Enum` value
(`binding.go:381`, where a miss refuses, so harmless there). The consumer
decodes Home Assistant's attributes as `float64`.
**Fix.** Refuse a float outside [−2^63, 2^63) (and a non-integral
`supported_features`) in `toInt`; the seeds turn green.

### HM-P0-state-06 — low — `json.Number` bypasses the finite check

`value.go:195-197`: `json.Number.Float64` accepts `"NaN"`, `"Inf"`,
`"-Infinity"`; the `string` branch (`:198-200`) refuses them, this one
does not.

**Measured:** `toFloat(json.Number("NaN"))` = NaN, ok (seven spellings,
`FuzzScalars` seeds).
**Inferred** reach: `convert` refuses NaN at its end (`value.go:336`), but
`null` (`binding.go:225`) reads a NaN as a number (not null), and `derive`
(`binding.go:425`) feeds it into the colour conversions, where
`json.Marshal` then fails and `render` refuses. go-ha2fabric decodes
without `UseNumber` (no `json.Number` in its tree), so its states do not
carry one; another source on the same API can.
**Fix.** The same `IsNaN`/`IsInf` check in the `json.Number` branch.

### HM-P0-bound-07 — medium — clamping to the Go type, not to the attribute

`value.go:347-368` (`conv`), used 85 times in `rows_gen.go`. `conv[T]`
clamps to T's range; several attributes allow less: the signed minimum
is outside the constraint of a nullable signed attribute, and the
electrical attributes are bounded at ±2^62.

**Measured** (`FuzzApply`, 60 s, the violations logged): Set refused with
`spec: value outside the attribute's type or constraint` for
`sensor/temperature` and `sensor/pressure` (`MeasuredValue -32768 outside
-32767..32767`), `sensor/energy` (`CumulativeEnergyImported.Energy …
violates "0 to 2^62"`), `sensor/power`, `sensor/current`,
`sensor/voltage`, `sensor/apparent_power`, `sensor/reactive_power`
(`… violates "-2^62 to 2^62"`, and `-9223372036854775808 outside
-9223372036854775807..9223372036854775807`). Inputs: a state of about
±9.2e18, or for temperature any reading below −327.68 °C.
**Inferred:** go-fabric refuses the whole patch, so the attribute keeps
its last value while the source reads something else; the consumer logs
`Patch.Err` at debug only (go-ha2fabric `internal/bridge/bridge.go:1274`).
A broken sensor or a unit mix-up is enough; no exploit beyond a stale
value.
**Fix.** Clamp to the attribute's constraint, not the type: the
generator knows the attribute (a bound from go-fabric's generated
constraint, or the row's `min`/`max`), or the signed type's minimum
excluded for a nullable attribute; the two corpus entries turn green.
Phase 1 R/G to choose where.

### HM-P0-api-08 — note — what the consumer calls

go-ha2fabric `origin/main` `4144aba` (`git archive`, not fetched),
`go.mod:8` `sukramj.dev/go-hamapping v0.10.0`. Non-test call sites:

| Identifier | Call sites |
| --- | --- |
| `Map` | `internal/plan/plan.go:350`, `internal/bridge/bridge.go:1212` |
| `StableKey` | `internal/plan/plan.go:392` |
| `Options` (`StableKey`, `Name`, `Ports`) | `internal/plan/plan.go:328-345` |
| `Verdict` (`Key`, `Row`, `State`, `Reason`, `DeviceType`, embedded `eligibility.Verdict`) | `internal/plan/plan.go:294-306`, `internal/bridge/bridge.go:129`, `:1208-1251` |
| `Plan.Build`, `.OnChange`, `.OnDiscard`, `.Close` | `internal/bridge/bridge.go:1214`, `:1223`, `:1224`, `:1242`, `:1046` |
| `Plan.Apply` (`Patch.Err`, `.Cluster`) | `internal/bridge/bridge.go:1272-1274` |
| `Plan.DeviceFor` | `internal/bridge/bridge.go:794`, `:821` |
| `Plan.Endpoints` (`Key`, `Row`, `Riders`, `Options.StableKey`) | `internal/bridge/camera.go:44-50`, `internal/bridge/bridge.go:1020-1028`, `:1219-1220` |
| `BuildError` (`Owner`, `Key`) | `internal/bridge/bridge.go:1228-1234` |
| `Discard` (`Entity`, `Cluster`, `Command`) | `internal/bridge/command.go:53-54` |
| `WebRTCSessionBounds`, `WebRTCSessionEviction` | `internal/camera/camera.go:628-629` |
| every `Method*` constant (32) | `internal/adapt/command.go:55-229` |

**Not called** by the consumer (production or tests): `Rows`, the row
type tree (`Row`, `When`, `Set`, `Cluster`, `Attr`, `Command`, `Field`,
`Value`, `Linear`, `Quantity`, `Measurement`, `Part`, `Caveat`, `Event`,
`Feature`, `OptionList`), `RideOnPrimary`, `ErrNotBuilt` (only `Patch.Err`
generically), `Patch.Value`, `.Reachable`, `.Events`, `Endpoint.Type`,
`.Declarations`, `.Features`, `.Bindings`, `BuildError.Row`, `.Part`,
`.Riders`, `.Err` (read through `err.Error()`), `Plan.Device`.
`script/cite/main.go:61` and `internal/version/version.go:33` name the
module path only.
**Fix.** Input to phase 3's API pass (decision 88): the row tree is
exported for `Rows` and the docs; a break there costs the consumer
nothing.

### HM-P0-state-09 — low — a negative feature mask sets every flag

`binding.go:130-139`: `mask&int64(bit) == int64(bit)` with a negative
mask. **Measured** (probe test, removed): `supported_features: -1` on a
cover yields all nine cover flags; `1e300` and `2^63` yield none (via
HM-P0-state-05). **Inferred:** a row predicate on features then matches
features the entity does not have, and a command the entity cannot run
is declared. **Fix.** Refuse a negative mask (no flags), with
HM-P0-state-05's range check.

### HM-P0-doc-10 — note — two comments for one step

`rows_test.go:481-487`: "the relock through the row when the timeout is
up (the site's clock is the system clock)" followed by "… (the site's
fake clock, which the rig's wait advances)". The second is what the rig
does (`Site.Eventually` advances the fake clock). **Fix.** Drop the first.

### HM-P0-doc-11 — note — the skip rule for `fuzz-smoke`

`CLAUDE.md:110`: "No `make fuzz-smoke` when the row loader's inputs did
not move" — `fuzz-smoke` now runs the runtime's targets too. **Fix.** "when
neither the row loader's nor the runtime's inputs moved", or drop the
skip.
