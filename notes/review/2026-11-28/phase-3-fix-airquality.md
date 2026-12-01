# Phase-3 fix wave — decision 117: AirQuality graded as go-fabric (implementer, Opus)

Branch `p3-aq`, base `807037a` (brief). Local commits only.

## Commits

| Commit | What |
| --- | --- |
| `5e24e2c` | Generator/runtime feature: a row's `measurement: {class: co2\|pm25\|pm10, from, units}` serves its own endpoint from go-fabric's measurement source (loader, generator, `measure.go`, plan, tests' plumbing). Green on its own (`go test ./...` in a scratch worktree at 5e24e2c). |
| `561597c` | The rows: carbon_dioxide, pm25 and pm10 as `measurement` rows; the seven other concentration rows keep `AirQualityUnknown` with go-fabric's reason restated; regenerated `rows_gen.go` and `docs/rows.md` (table + prose); row tests; changelog. |

Guards at `561597c`: `make generate` (no diff), `make cite` (528 citations hold), `go test ./...` ok,
`golangci-lint run` 0 issues, `gofumpt -l .` empty. Not run (brief: no full gate): race, 386,
cover-check, fuzz-smoke (the runtime's apply path moved: the coordinator's gate should run
`make cover-check fuzz-smoke`).

## Mechanism and why

go-fabric grades AirQuality only in `cluster/measurement` (`AirQualityServer`, `airQualityBands`). The root may not
import that package (`internal/arch`, CLAUDE.md), and `contract.MeasurementMaterializerFor` answers false for built-in
classes. The facade's way is `device.Measurement(src)`: the device kit hands the source to the assembler, which runs
cluster/measurement's materialiser for the class — for CO2, PM2.5 and PM10 the AirQuality server beside the
concentration server. The repo already used this for the riding battery (`ride_measurement`, `measure.go`). The
smallest form was to let a non-riding row declare the same source on its own endpoint:

- Row format: `measurement: {class, from, units, …}` (classes `co2`, `pm25`, `pm10` only). The row's `clusters` keep
  only names and features. AirQuality's features are the grades the source selects (`Fair`, `Moderate`, `VeryPoor`,
  `ExtremelyPoor` → `contract.AirQuality<Name>`). The concentration cluster allows `NumericMeasurement` only. The
  loader refuses anything else (initial, start_null, attributes, commands, events, options, ports, `when` on a
  feature, ride, ride_measurement, parts, other classes, no `from`).
- Generator: `Measurement: &measurementSpec{Class, Value, AirQuality}`. For each cluster it emits the name, ID and
  features only, with no declare and no apply. The table names the row "served as go-fabric's <class> measurement".
- Runtime: `declarations` returns `device.Measurement(b.measure)` for such a row. `measure` implements
  `contract.ConcentrationSelectionSource` (`{AirQuality: grades}`). `Apply` reuses the riding measurement path
  (`row.measurement()`). `unconvertible` checks the measurement's units, so a unit not in `units` is Unmappable, as
  for the declared rows.
- No grading table of our own: the bands and the folding are go-fabric's. The row only selects the grades.

Grades selected: exactly the optional grades go-fabric's bands for the class reach. For CO2 that is `VeryPoor`: its
bands are Good / Poor / VeryPoor, so FeatureMap 0x4. For PM2.5 and PM10 it is all four (FeatureMap 0xF). With the
zero selection (go-fabric's default), every reading above Good would fold to Poor.

Units: the source value is the row's converted value, and go-fabric's bands and concentration server use the model
unit: ppm for CO2, µg/m³ for PM. The catalog's only units are `ppm` (carbon_dioxide) and `μg/m³` (pm25, pm10), and
the rows convert them with scale 1. Any other unit is Unmappable (test).

Behaviour changes beyond AirQuality: the three concentration clusters are now go-fabric's server. MinMeasuredValue
reads 0 and MaxMeasuredValue 100000; before, both were null (measured with a scratch test). MeasuredValue is held to
that range. MeasurementUnit and Medium are unchanged (Ppm or Ugm3, Air).

## Fact note (reference lines read; go-fabric @v0.31.0 module cache, catalog @v0.5.0)

- `device/measurement.go:15-30,48-52`: `device.Measurement(src)`. The source's class names the clusters,
  cluster/measurement's materialiser builds their servers, and src is read on every dispatch. The bridge subscribes
  when src is a ChangeNotifier. The clusters are the assembler's, and other declarations of them are refused.
- `cluster/measurement/materializers.go:57-73,117-129`: CO2, PM2.5 and PM10 materialise
  `[NewAirQualityServer(class, f), New<X>ConcentrationServer(f)]`.
- `cluster/measurement/measurement.go:1410-1416`: `NewAirQualityServer` takes its levels from
  `concentrationSelectionOf(src).AirQuality` and binds the FeatureMap instance to them.
- `measurement.go:1438-1446`: `level()` is Unknown when there is no reading, the class has no bands, or the value is
  NaN. Otherwise it is `airQualityGrade(bands, levels, v)`.
- `cluster/measurement/concentration_selection.go:163-170,178-189,193-195`: CO2 in ppm, Good ≤ 1000, Poor ≤ 2000,
  VeryPoor above.
- `concentration_selection.go:163-166,170-189,196-203`: PM2.5 in µg/m³, Good ≤ 15, Fair ≤ 25, Moderate ≤ 37.5,
  Poor ≤ 50, VeryPoor ≤ 75, ExtremelyPoor above.
- `concentration_selection.go:163-166,170-189,204-211`: PM10 in µg/m³, Good ≤ 45, Fair ≤ 50, Moderate ≤ 75,
  Poor ≤ 100, VeryPoor ≤ 150, ExtremelyPoor above.
- `concentration_selection.go:214-239`: a grade not selected folds towards Poor (Fair→Moderate→Poor,
  ExtremelyPoor→VeryPoor→Poor).
- `concentration_selection.go:59-64`: the concentration FeatureMap is NumericMeasurement always.
- `measurement.go:1514-1543`: MinMeasuredValue 0 and MaxMeasuredValue 100000. MeasuredValue is null without a reading
  or on NaN, else clamped. MeasurementUnit is the server's unit, MeasurementMedium is Air.
- `measurement.go:1613-1616 / 1627-1630 / 1641-1644`: the unit is ppm for CO2 and µg/m³ for PM2.5 and PM10.
- `contract/matter.go:919-923`: AirQualityLevels bits are AirQuality FeatureMap bits 0-3 (Fair, Moderate, VeryPoor,
  ExtremelyPoor).
- `contract/matter.go:937-957`: `ConcentrationSelection.AirQuality` holds the grades the endpoint's AirQuality
  cluster reports. The zero value is graded Unknown, Good or Poor.
- `cluster/measurement/concentration.go:121-124`: the seven further kinds have no guideline in airQualityBands, so
  their AirQuality reads Unknown. This is now the cite text of the seven rows: carbon_monoxide, pm1,
  volatile_organic_compounds, volatile_organic_compounds_parts, nitrogen_dioxide, ozone, radon.
- go-ha-catalog `data/sensor.json:383-385` (carbon_dioxide: ppm), `:547-549` (pm10: μg/m³), `:550-552` (pm25: μg/m³).

Changed cites (for the second read): the three rows' cites are new, per row, in `rows/sensor.yaml`. The seven rows'
`concentration.go:121-124` note is re-worded. `measure.go` has new code comments with the cites above. The unused
anchor `&air_quality_cites` is gone. The `&air_quality` cluster anchor moved to carbon_monoxide.

## Tests and bite proofs

- `TestSensorAirQualityGraded` (co2, pm25, pm10) checks:
  - the AirQuality FeatureMap (0x4, 0xF, 0xF);
  - Unknown before a state;
  - a value in every band and at the band edges reads its grade, with MeasuredValue equal to the value;
  - unavailable makes the endpoint unreachable;
  - an `unknown` state reads AirQuality Unknown and MeasuredValue null.
- `TestSensorAirQualityUnknown`: the seven other kinds read Unknown at 5000.
- `TestSensorAirQualityUnit`: carbon_dioxide in ppb is Unmappable, with the reason.
- `TestSensorCarbonDioxide` now expects Good at 612 ppm.
- `TestMeasurementRow` (loader): one good row and 14 refusals.
- Fuzz, table and trace helpers now cover `Measurement`: `fzDict`, `fzEntity`'s unit, the catalog-units test, the
  trace coverage.

Bite proofs (mutation → red, then restored):

1. `MatterConcentrationSelection` returns the zero selection. `TestSensorAirQualityGraded` fails with
   "FeatureMap 0x0, want 0x4 / 0xf".
2. The measurement unit check in `unconvertible` is dropped. `TestSensorAirQualityUnit` fails (the row is mappable).
3. The loader's cluster-content check is disabled. `TestMeasurementRow/initial` fails.

## Left out / decided differently

- Riding measurement rows stay battery-only. A `measurement` row may not ride.
- The LevelIndication, Peak and Average features of the concentration selection are not offered. The loader refuses
  any concentration feature but NumericMeasurement.

## Questions / requests to the coordinator

1. Decide whether to select only the grades the bands reach (done: CO2 `VeryPoor`) or always all four, as go-fabric's
   reference bridge does (`examples/reference-bridge/fleet_sensors.go:446-447`). This is a one-line row change.
2. Owner rule check: the arch allow-list is unchanged. The graded server comes in through `device.Measurement`, which
   is facade.
3. The coordinator's gate should run `make cover-check fuzz-smoke`. The apply and declaration paths moved; the
   coverage floors may need regenerating.

## Second-read fixes (phase-3-second-read-airquality.md)

Base: ff to review/p3 `4739638`.

- SRA-09/10: `checkMeasurement` now requires exactly two clusters, `AirQuality` and the class's concentration
  cluster with one feature. The feature loop already limits that feature to `NumericMeasurement`.
  - Four refusal cases were added to `TestMeasurementRow`: wrong, missing and extra cluster, and a concentration
    cluster without features. The second read asked for these in `TestMeasurementRow`, not in `TestParseRefuses`.
  - Bite proof: disabling the check turns all four cases red.
  - The rule is now in the `docs/rows.md` prose.
- SRA-02: the unit cites now cover 1604-1616 / 1618-1630 / 1632-1644. I read each range: the doc comment gives the
  model unit, and the constructor uses the matching unit constant.
- SRA-06: the changelog now says CO2 reads Good, Poor or Very poor, and PM2.5 and PM10 also Fair, Moderate and
  Extremely poor. This matches `concentration_selection.go:193-211`.
- SRA-07/08: two bullets added under `[Unreleased]` "What a host must do", checked against the code:
  - `Patch` now carries the kind name and a float64 (`plan.go` Apply; `contract/matter.go:660-662`).
  - `Endpoint.Declarations` carries `device.Measurement`.
  - `Server` and the typed accessors answer nil (`device/measurement.go:31-39`).
  - The FeatureMap changes from 0 to 0x4 (CO2) and to 0xF (PM2.5 and PM10).
- Guards: `make generate` and `make cite` (528) pass, `go test ./...` passes, golangci-lint reports 0 issues,
  gofumpt is clean.
