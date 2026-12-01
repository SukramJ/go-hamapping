# Phase-4 fix wave (implementer, Opus)

Branch `p4-fix`, base `review/p4` `7ab0fbd` (brief `2026-12-01-p4-fix.md`). Local commits only, no push.

## 1. api-102 + doc-180 (decision 119)

- Commit `56c30b7`: `plan.go` measurement branch: `Patch.Value` nil when the state holds no reading, the float64
  otherwise; `Patch.Value` doc says so; host bullet for decision 117 in `changelog.md` names the nil.
- Red test `TestSensorMeasurementPatchValue` (states `0`, `unknown`, `612`, nil, `"0"` → `0.0`, nil, `612.0`, nil,
  `0.0`). Bite without the fix: `state unknown: … Value:0 …, want … Value <nil>`.

## 2. data-103

- Commit `85e3450`: `quoted` cuts its input to `maxQuoted` = 128 bytes between two characters and puts `…` after the
  closing quote. The byte cut is `cut`'s, factored out as `clip` (`options.go`; `cut` = `clip(clean(s), n)`);
  `clip` backs off over at most three continuation bytes, so invalid UTF-8 (a run of 0x80) still keeps 125 bytes.
  Every `%q` of peer text in a reason or an error now goes through `quoted`: unit and device class
  (`unconvertible`), platform/device class (no row), duplicate key, `BuildError` key, snapshot attribute key,
  the binding's discard messages and the lock row-port errors.
- Red test `TestSensorLongUnitReason` (1 MiB `\xff` unit, long device class) and `TestQuoted`. Bite without the
  fix: reasons of 4 194 391 and 229 425 bytes.
- Standing guard: `FuzzMap` asserts `len(v.Reason) <= fzReasonBound()` (longest row reason + caveats with each
  `{device_class}` a cut quote, or Map's own formats with three cut quotes: 1807 at HEAD). `FuzzMap` now feeds
  long texts (`x+"\xff"` × 512) for unit, device class and key. Bite (scratch, `quoted` = `strconv.Quote`):
  `verdict 0: reason of 4158 bytes, more than 1807` at once.

## 3. test-104

- Commit `ef7ff7f`: `FuzzApply` asserts a float64 `Patch.Value` is finite, and a measurement patch's non-nil
  `Value` only for a state whose value `toFloat` reads as a number.
- Bites (scratch): (a) dropping `toFloat`'s finite checks alone is **not** red — `convertIn` re-checks
  (`value.go` end: NaN/Inf → no value), so no non-finite value reaches a patch; (b) dropping `toFloat`'s and
  `convertIn`'s checks: red on a cluster row via the existing `Err` check (go-fabric refuses NaN), and with
  `FuzzApply` pinned to `sensor/carbon_dioxide`: `Carbon Dioxide: Value NaN is not finite`; (c) reverting item 1:
  `sensor/pm10: Apply(Value:false …): PM10: Value 0 for a state without a reading` (45 s).

## 4. row-105 (decision 121)

- Commit `430e1b6`: `catalogTables` (loaded once) also holds `Relations.AmbiguousUnits` (`LoadRelations`);
  `unitOf` maps the entity's unit to its canonical spelling when it differs. Comment cites go-ha-catalog
  `hacatalog.go:192-202 @v0.5.0` and core `sensor/const.py:908-913 at 2026.11.3` (`make cite` ok; `script/cite
  -core` ok for both). Changelog `### Fixed` lines for this and data-103.
- Red test `TestSensorLegacyMicroSign` (pm25, pm10 with `µg/m³` U+00B5: Mappable AirQualitySensor, MV 200,
  ExtremelyPoor). Bite without the fix: `unit "µg/m³" of device_class "pm25" has no conversion in row sensor/pm25`.

## 5. Docs (decisions 119, 120; api-141, api-142, doc-147)

- Commit `6d057d9`: `### What a host must do` gains "map again after a failed `Build`" (api-142) and "map again
  after a description change; `Map` keeps a snapshot" (api-141); `docs/by_design.md` "A negative concentration
  reads 0 and is graded as 0" (decision 120, decision 94; go-fabric `measurement.go:1529-1532`, `:1438-1446`,
  `concentration_selection.go:218-224 @v0.31.0`); `CLAUDE.md` state line as the brief.

## Guards

At `6d057d9` (HEAD before = after, tree clean): `make ci` 0, `make race` 0, `make test-386` 0,
`make cover-check fuzz-smoke` 0, `make generate` 0 with no drift. Not run (brief): vuln, licenses.

## Differences from the brief

- data-103 goes beyond `quoted`'s existing call sites: the `%q` reasons and errors that carried peer text
  (unit, device class, platform, keys) did not use `quoted`, so the 1 MiB unit would not have been bounded.
  Reasons now print the cut quote; long keys in errors are cut too (the full key stays in `Verdict.Key` /
  `BuildError.Key`).
- `unconvertible`'s reason now names the canonical unit (U+03BC) for a legacy spelling with no conversion.
- by_design clamp cite is `measurement.go:1529-1532` (P cited `:1531-1535`; 1533-1535 are Min/Max cases).
- test-104: the brief's bite (drop `toFloat`'s check) is not red on its own; see 3.

## Questions

- The phase-3 break ledger (`phase-3-register.md`) still marks api-141/-142 and doc-180 "missing"; notes were
  out of scope here — the coordinator updates it.
- Is cutting keys in `BuildError`/lock-port errors at 128 bytes wanted, or should keys stay whole?
