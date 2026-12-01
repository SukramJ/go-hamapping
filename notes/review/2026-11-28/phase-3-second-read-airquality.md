# Phase-3 fix wave — decision 117 (AirQuality graded as go-fabric): second read

Second reader (Opus, reference-reading role), 2026-12-01. Read: decision 117 (`decisions.md:180`), the brief
`notes/briefs/2026-12-01-p3-fix-airquality.md`, the implementer report `phase-3-fix-airquality.md`, and the diff
`0f891a1..8b61c9f` without `rows_gen.go` and the generated table. Pins: go-fabric v0.31.0 (module cache),
matter.js @862ad75f, go-ha-catalog v0.5.0, home-assistant/core 2026.11.3 (export). Read-only; no guard was run.

| ID | file:line | verdict | reference path:line @pin | fix |
| --- | --- | --- | --- | --- |
| SRA-01 | rows/sensor.yaml:96-106,163-173,184-194 (the three rows' new cites) | **holds.** Every range names the construct its sentence states: device.Measurement + subscribe (15-30,48-52); the CO2/PM2.5/PM10 materialisers and `airQualityServers` (57-73,117-129); `NewAirQualityServer` levels from the selection + `level()` Unknown without a reading/bands/NaN (1410-1416,1438-1446); folding (214-239); the levels bits (919-923) and the selection (937-957); NumericMeasurement always (59-64); Min 0/Max 100000, null, clamp, unit, Air (1514-1543); the bands with their numbers (163-211) | go-fabric device/measurement.go:15-52; cluster/measurement/materializers.go:57-73,117-129; measurement.go:1410-1446,1514-1543; concentration_selection.go:59-64,163-239; contract/matter.go:919-957 @v0.31.0 | none |
| SRA-02 | rows/sensor.yaml:104,171,192 | **holds (nit).** 1613-1616 / 1627-1630 / 1641-1644 carry the unit only as the constant (`concUnitPPM`, `concUnitMicroGramPerCubicMeter`); the prose "Model unit: ppm" / "µg/m³" sits on the doc comment just above | measurement.go:1604-1606,1618-1620,1632-1634 @v0.31.0 | optional: widen to 1604-1616 / 1618-1630 / 1632-1644 |
| SRA-03 | rows/sensor.yaml:119,144,207 and the four further rows (the seven rows' Unknown reason) | **holds.** go-fabric's seven kinds are CO, NO2, Ozone, Formaldehyde, PM1, TVOC, Radon; each of our seven rows (VOC and VOC-parts both TVOC) is one of them, and `airQualityBands` answers false for all | cluster/measurement/concentration.go:121-135; concentration_selection.go:178-189 @v0.31.0 | none |
| SRA-04 | measure.go:12-20,41-51; plan.go:344-347 | **holds.** No grading table of our own: the row hands go-fabric a `ConcentrationSelection{AirQuality}` only; bands and folding stay in go-fabric. The comments' cites hold (as SRA-01) | concentration_selection.go:7-9,193-211; measurement.go:1380-1382 @v0.31.0 | none |
| SRA-05 | rows/sensor.yaml:95,162,183 | **holds.** Units: go-fabric's bands are ppm (CO2) and µg/m³ (PM); Home Assistant allows exactly `ppm` for CO2 and `μg/m³` (U+03BC, same byte form as the rows) for PM2.5/PM10; catalog agrees; scale 1 | concentration_selection.go:167-175; core homeassistant/components/sensor/const.py:668,714-715, homeassistant/const.py:798,805 @2026.11.3; go-ha-catalog data/sensor.json:383-385,547-552 @v0.5.0 | none |
| SRA-06 | changelog.md:14-20 | **imprecise.** "reads Good, Fair, Moderate, Poor, Very poor or Extremely poor" holds for PM2.5/PM10 only; CO2 reads Good, Poor or Very poor | concentration_selection.go:193-195 @v0.31.0 | reword: "… (carbon dioxide Good, Poor or Very poor; PM2.5 and PM10 also Fair, Moderate and Extremely poor)" |
| SRA-07 | plan.go:663-673 (Apply's measurement branch), plan.go:105-109 | **host-visible break, not in the changelog.** For the three rows `Patch.Cluster` is now the measurement kind's name ("Carbon Dioxide", "PM2.5", "PM10") and `Patch.Value` a `float64`, where it was the cluster name with a typed `co2def`/`pm25def`/`pm10def.Patch`; `Endpoint.Declarations` carries `device.Measurement`, and `Device.Server`/typed accessors answer nil for the two clusters | contract/matter.go:660-662; device/measurement.go:31-39 @v0.31.0 | add to `[Unreleased]` "What a host must do" (wording in verdict (4)) |
| SRA-08 | rows/sensor.yaml:107-108,175-176,196-197 | **host-/controller-visible.** The AirQuality FeatureMap of an existing endpoint changes on upgrade (0x0 → 0x4 CO2, 0xF PM); the repo's precedent states such a change ("On upgrade the FeatureMap of an existing cover endpoint changes once", changelog.md:350-351) | matter.js packages/model/src/standard/elements/air-quality.element.ts:22-26 @862ad75f | state it in the same "What a host must do" bullet |
| SRA-09 | internal/rowfile/rowfile.go:553-571 (`checkMeasurement`) | **gap.** The loader does not tie the clusters to the class: a `co2` row naming `Pm25ConcentrationMeasurement`, omitting AirQuality or the concentration cluster, listing a third cluster without features (e.g. `OnOff`), or a concentration cluster with no features all load; the table then states clusters go-fabric's materialiser does not serve (it always serves exactly AirQuality + the class's concentration cluster with NumericMeasurement) | materializers.go:62-73,121-128; concentration_selection.go:59-64 @v0.31.0 | require exactly two clusters: `AirQuality` and the class's concentration cluster (co2 → CarbonDioxideConcentrationMeasurement, pm25 → Pm25…, pm10 → Pm10…) with `features: [NumericMeasurement]`; three refusal cases in `TestMeasurementRow` (wrong cluster, missing cluster, extra cluster). Minor: commands/events/options refusals untested |
| SRA-10 | docs/rows.md:36-48,71 | **holds.** The key is documented (classes, the clusters' allowed content, folding, null/Unknown, Unmappable unit, the table phrase) | — | add the cluster-set rule of SRA-09 to the prose once the loader enforces it |

## Verdict on (3) — AirQuality FeatureMap grades

**Keep the reachable grades only (CO2 `VeryPoor` = 0x4; PM2.5/PM10 all four = 0xF).** Matter/matter.js: the four
features are each plain optional (`conformance: "O"`), the enum members Fair/Moderate/VeryPoor/ExtremelyPoor are
gated by them, Unknown/Good/Poor mandatory (air-quality.element.ts:22-26,33-39 @862ad75f) — nothing requires or
forbids advertising a grade the device never reports. go-fabric's selection serves exactly what the source names,
default none (contract/matter.go:937-940; measurement.go:1380-1382,1413-1415 @v0.31.0), and its grading never emits
Fair, Moderate or ExtremelyPoor for CO2 (concentration_selection.go:193-195,219-239), so 0xC/0xF on CO2 grade
identically and differ only in advertising grades that cannot occur. The reference bridge's all-four
(examples/reference-bridge/fleet_sensors.go:406-414,446-449) is a declared **constant** AirQuality (not the graded
server) on a sensor that serves every feature so the CHIP cases read each gated attribute — a conformance demo, not
a statement about which grades a graded endpoint should select. The FeatureMap honestly states the reachable set;
the one cost is that a later go-fabric CO2 band split (e.g. a Fair band) would fold until the row adds the grade —
acceptable at a pinned dependency, and the lift wave reads the bands anyway.

## Verdict on (4) — behaviour changes

- **Min/MaxMeasuredValue 0/100000 (was null), MeasuredValue clamped to it**: correct — it is go-fabric's
  concentration server (measurement.go:1514-1539 @v0.31.0), the same values go-fabric's reference bridge declares
  (fleet_sensors.go:430,444). Controller-visible but not a host action; the changelog's Added bullet already states it.
- **Other unit → Unmappable**: not a behaviour change. At 0f891a1 the declared rows' `MeasuredValue` attribute had
  the same `units` map, and `unconvertible`'s attribute loop made any other unit Unmappable already
  (plan.go:392-402); the new check (plan.go:386-391) keeps that. No changelog entry needed.
- **Belongs in "What a host must do"** (SRA-07, SRA-08), e.g.: "Expect the `sensor/carbon_dioxide`, `sensor/pm25`
  and `sensor/pm10` endpoints to be served by go-fabric's measurement source: `Apply` returns
  `Patch{Cluster: "Carbon Dioxide" | "PM2.5" | "PM10", Value: float64}` instead of the concentration cluster's typed
  patch, the device's typed accessors answer nil for these clusters, and the AirQuality FeatureMap of an existing
  endpoint changes once on upgrade (0x4 carbon dioxide, 0xF PM2.5/PM10)."
