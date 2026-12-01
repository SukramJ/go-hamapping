# Phase 4, run 1 — unit P (the peer side)

- **Unit:** P (phase-1 R + phase-2 X1/X2, with the delta), Opus. IDs `HM-P4-<theme>-101…139`.
- **HEAD:** `b24959c` (branch `review/p4`; production = origin/main `f7aa052`).
- **Pins:** go-fabric v0.31.0, go-hamqtt v0.42.0, go-ha-catalog v0.5.0, core 2026.11.3 (scratch export), matter.js
  `@862ad75f` (via `git show`); consumer go-ha2fabric origin/main (scratch archive).
- **Read:** the briefs; README (phases, aspects, method, agents, IDs, done); decisions 86–118; phase 0–3 registers
  (ledgers, carried, lift-wave lists); threat-model headings and findings table; the phase-3 production delta on
  `row.go`, `plan.go`, `measure.go`, `binding.go`, `options.go`, `ports.go`, `rowports.go`, `value.go` (rename-only
  except decision 117's `measurement:` path and `traceLine`); `rows/fan.yaml` (decision 118); then `plan.go`
  `Map`/`Apply`, `binding.go:212-551` (pick, number, emit, undelivered, refuse, render, out, derive),
  `value.go:185-360`, `options.go:60-306`, `events.go`, `rowports.go:40-113`, `ports.go`; go-fabric
  `cluster/measurement/measurement.go:1400-1450,1505-1560` and `concentration_selection.go:160-240`; core
  `components/sensor/const.py:908-922`, `const.py:798`; matter.js `ModeSelectServer.ts` @862ad75f (refusal status);
  the consumer's `internal/adapt/adapt.go:125`, `internal/bridge/bridge.go:1265-1277`.
- **Measured (scratch copy `scratchpad/p4-P/repo`, single tests and single fuzz targets only):** hostile values
  into the carbon_dioxide and pm25 rows (18 values each); a battery riding on a Measurement-row primary; the
  measurement patch for `unknown`; reason length under a 1 MiB peer string; 6 fuzz targets × 45 s; the phase-2
  life-cycle and refusal tests; two bite probes (scratch `scratchpad/p4-P/mut`).

## Findings

| ID | Severity | file:line | Claim | Reference line | M/I | Proposed fix (red test, standing guard) |
| --- | --- | --- | --- | --- | --- | --- |
| HM-P4-state-101 | low | `rows/sensor.yaml:95,162,183` (no `min`); `plan.go:663-670`; `measure.go:79-95` | A negative concentration on carbon_dioxide, pm25 or pm10 (a broken or hostile entity, `-50`) is served as MeasuredValue 0 and AirQuality **Good**: go-fabric clamps MeasuredValue to [0, 100000] but grades the raw source value, and every band starts at −∞. A value that is no concentration becomes a positive "Good" instead of no reading. Huge values are coherent (MeasuredValue 100000, AirQuality VeryPoor / ExtremelyPoor) | go-fabric `cluster/measurement/measurement.go:1531-1535` (clamp), `:1438-1446` (grade the raw value), `concentration_selection.go:218-224` (first band `v <= upTo`) @v0.31.0 | M: `TestZZPMeasurementHostile`, co2 `-50` → MV 0 AQ 1 (Good); pm25 `-50` → MV 0 AQ 1 | A negative reading of a concentration measurement reads as no reading (`measure.set(0, false)`: MV null, AQ Unknown), either through a row `min: 0` read as "below min is unknown" for `measurement:` rows only, or an upstream question to go-fabric (grade the clamped value, or treat < 0 as no reading). Red test: `Apply(-50)` → MV null, AQ Unknown on all three rows; guard: a case in `TestSensorAirQualityGraded` |
| HM-P4-api-102 | low | `plan.go:663-670` | The measurement patch of an `unknown` (or non-numeric) state carries `Value: 0.0`, the same as a reading of 0: `0 → unknown → 0` gives three identical `Patch{Cluster:"Carbon Dioxide", Value:0}`. The `Patch` doc (`plan.go:104-108`) says "the float64 measurement"; nothing marks "no reading". The one consumer only logs `Err` (`bridge.go:1272-1276`), so no harm today; newly reachable for three Mappable rows through decision 117 (before only the riding battery) | `plan.go:664-669`: `v, ok := b.number(...)`; `Patch{…, Value: v}` regardless of `ok` | M: `TestZZPPatchUnknown` | `Value: nil` when `!ok` (as a cluster patch's null), documented on `Patch.Value`; red test: the `unknown` patch has a nil Value; ledger line (behaviour of the decision-117 patch) |
| HM-P4-data-103 | low | `plan.go:389,400,343-345,221,350,370`; `options.go:199`; `binding.go:381,404`; `plan.go:785` | Peer text in `Verdict.Reason` and error text is quoted but not bounded in length, and quoting multiplies invalid bytes by 4: a 1 MiB unit or device class gives a 4 194 391-byte reason. The class predates phase 3; decision 117 adds one instance (`plan.go:389`). HM-P0-data-20 fixed the forging, HM-P2-bound-08 accepted copies "linear in what the consumer already holds" — this is ×4, and the reason is what a consumer logs | `plan.go:785` `strconv.Quote(s)` without a cut | M: `TestZZPReasonLength` (1 MiB `\xff` unit / device class → 4 194 391 / 4 194 353 bytes) | `quoted` cuts its input to a bound (e.g. 128 bytes, between characters, with "…") before quoting; red test: the reason of a 1 MiB unit ≤ bound; guard: `FuzzMap` property `len(v.Reason) ≤ bound` |
| HM-P4-test-104 | low | `fuzz_internal_test.go:643-662` | `FuzzApply`'s property is "no panic, no `Patch.Err`"; the measurement path never returns an error, so the target cannot see a wrong value on the three decision-117 rows (state-101 was found by hand, not by the target). The target reaches the rows (`TestFuzzPlansCoverTheRows`) but asserts nothing on what they serve | code | I (the property cannot turn red on a value) | Add to `FuzzApply`: every float64 patch value is finite, and for a concentration row the served MeasuredValue is null or in [0, 100000] and AirQuality is Unknown exactly when MeasuredValue is null (read through `fabrictest` once per input, or through `measure.MatterFloatValue`) |
| HM-P4-row-105 | note | `rows/sensor.yaml:162,183` | pm25 and pm10 accept only `μg/m³` (U+03BC). An entity that states `µg/m³` (U+00B5, the micro sign many MQTT integrations send) is unmappable ("unit … has no conversion"). Core normalises U+00B5 to U+03BC on the sensor entity, and the one consumer reads Home Assistant's states (`adapt.go:125`), so it never sees U+00B5; a source that feeds MQTT discovery straight in would. It was this way before decision 117 (`75c356c:rows/sensor.yaml:178`) | core `components/sensor/const.py:908-913` (`AMBIGUOUS_UNITS`, `"µg/m³"`) @2026.11.3 | M (byte dump: rows `316 274`, core `const.py:798` `316 274`) | None needed for the consumer; if wanted, a `units` alias line for U+00B5 on the μg/m³ rows with the core cite (reference read first) |

Held: none.

## Answers to the brief's questions

1. **Panic, hang, non-finite or out-of-constraint Matter value from a peer value: no.** 6 fuzz targets × 45 s, no
   failure (FuzzApply 3 915 execs, FuzzMapBuilds 8 786, FuzzRender 16 190, FuzzConvert 11 538, FuzzScalars
   20 175, FuzzCut 21 801). Measurement path: `NaN`, `±Inf`, `"inf"`, `"-Infinity"`, `"1e400"`, `true`, list, map →
   MV null, AQ Unknown; `1e12`, `1e308`, `float32(3.4e38)`, `MaxUint64` → MV 100000 (go-fabric's clamp). A wrong
   *grade*: state-101 (negative → Good).
2. **Every refused command or write answers the status the docs promise: yes.** The phase-0/1/2 refusal and
   life-cycle tests are green at HEAD (`TestUndeliverable*`, `TestRefusedSetpointWrite*`, `TestBuildAfterCloseRefused`,
   `TestChangeLineAfterClose*`, `TestCloseInsideOnChange`, `TestCloseDropsTheCallbacks`, `TestLevelWithOnOff*`);
   ModeSelect's out-of-range `INVALID_COMMAND` matches matter.js `ModeSelectServer.ts:67,90-92` @862ad75f; the lock
   port returns an error (`rowports.go:101-112`). Decision 118 removed a change line that could not fire; the
   PercentSetting write lines (`rows/fan.yaml:65-79`) still carry the write.
3. **Measurement rows and hostile values:** NaN/Inf/non-numeric → no reading (correct); huge → clamp + top grade
   (correct); wrong unit → unmappable at `Map` (`TestSensorAirQualityUnit`; the description is a snapshot, so the
   unit cannot change before `Apply`); **negative → MeasuredValue 0 and AirQuality Good** (state-101, low). A battery
   riding on a Measurement-row primary serves both (`TestZZPBatteryOnMeasurementPrimary`: BatPercentRemaining 110,
   pm25 20 → Fair; `unknown` battery → null).
4. **A peer string unbounded in an error, label or log: yes, in reasons and error text** (data-103, low). Labels are
   bounded (`cut` to 64 bytes, `options.go:72-81,237-260`); event baselines hold one string per slot.

## Regressions of earlier fixes

None found. Bite probes: removing decision 117's unit check (`plan.go:386`) turns `TestSensorAirQualityUnit` red;
dropping the `applying` counter from `coupledOff` (`binding.go:332`) turns `TestLightRGBColorTemperature` red (an
extra `{"state":"ON"}`). The description snapshot, `Build` after `Close`, the coupled OnOff arm and the applying
counter are unchanged by phase 3 (rename-only diff).

## Measurements

- `scratchpad/p4-P/repo/zz_p_meas_test.go` — 18 hostile values × {co2, pm25}, MV and AQ read through `fabrictest`.
- `zz_p_ride_test.go` — pm25 + battery on one device.
- `zz_p_misc_test.go` — `0 → unknown → 0` patches; reason length for a 1 MiB `\xff` unit and device class.
- `scratchpad/p4-P/fuzz.log` — the six fuzz runs.
- `scratchpad/p4-P/mut` — the two bite probes.

## Not read / not done

- `rows_gen.go` beyond what the tests exercise; rows other than sensor (measurement) and fan; generator,
  loader and `script/*` (unit K).
- WebRTC and AV stream ports beyond `ports.go` (consumer-trusted; phase-2 X2 read them).
- No race run (`make race` is the coordinator's); `FuzzLookupState`, `FuzzMap`, `FuzzParse` not run (not touched
  by the phase-3 delta on the runtime).
