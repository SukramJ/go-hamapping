# Phase 4 — pre-merge read of the fix wave

- **Reader:** Opus, 2026-12-01. IDs `HM-P4-pre-190…`.
- **HEAD:** `9f08230` (`review/p4`); fix diff `7ab0fbd..9f08230 -- . ':!notes'` (12 files, +220/−37), read line by line.
  Pins: go-fabric v0.31.0, go-hamqtt v0.42.0, go-ha-catalog v0.5.0 (`data/relations.json` `ambiguous_units`, 13 entries),
  core 2026.11.3 (scratch export). Consumer go-ha2fabric `origin/main` `4144aba` (archive).
- **Input:** decisions 119–122; `phase-4-run1-verify.md` §1/§3; `notes/briefs/2026-12-01-p4-fix.md`; `phase-4-fix.md`.
- **Scratch:** `git archive HEAD` and `git archive 7ab0fbd` under `scratchpad/p4-pre/`; single tests only.

## Verdict per row

| Row | Verdict |
| --- | --- |
| api-102 / doc-180 | correct: `plan.go:673-677` nil when `!ok`; doc `:105-109`; host bullet `changelog.md:237-240`. Red test bites (M1). See pre-191 for the battery path. |
| data-103 | correct and complete: every `%q` of peer text in non-test root Go goes through `quoted` (grep: 0 `%q` left outside `internal/`, `script/`); `clip`'s 3-byte bound is exact for `cut`'s callers (input `clean`ed, valid UTF-8: at most 3 continuation bytes) and only shortens the back-off on invalid UTF-8 (`quoted`). Bites (M2, M3). Consumer reads `BuildError.Key`/`Owner`, not the message (`internal/bridge/bridge.go:1228`): no break. |
| test-104 | correct; bite as the fix report states (not re-run beyond M1's test). |
| row-105 (decision 121) | **incomplete — regression, pre-190.** pm25/pm10 fixed and bite (M4). |
| api-141 / api-142 / decision 120 / doc-147 | correct: host bullets `changelog.md:264-268`; `docs/by_design.md` paragraph; cites hold (go-fabric `measurement.go:1529-1532`, `:1438-1446`, `concentration_selection.go:218-224` read at v0.31.0); `CLAUDE.md` state line as the brief. |
| `Patch.Value` nil readers | repo: only `FuzzApply` and `clamp_internal_test.go:57` (type-asserting, nil-safe). Consumer: `bridge.go:1272-1276` reads `p.Err` only — no break. |
| Citations | `go run ./script/cite` and `-core <export>`: 533 citations hold; core `sensor/const.py:908-913` and catalog `hacatalog.go:192-202` read and hold. |

## Findings

| ID | Sev | file:line | Claim | Evidence | Fix |
| --- | --- | --- | --- | --- | --- |
| HM-P4-pre-190 | **medium** | `value.go:306-309`, `binding.go:96` | `unitOf` canonicalises the unit but `matches` (a `when: {unit: …}` on an initial) still compares the raw `d.Unit`. carbon_monoxide, nitrogen_dioxide and ozone with `µg/m³` (U+00B5) now pass `unconvertible` → verdict **Mappable**, but no `MeasurementUnit` initial matches (`rows/sensor.yaml:130-131,260-261,283-284` list only `μg/m³`), so `Build` is **refused** for the whole plan (`…MeasurementUnit (0x0008) has no value`). At `7ab0fbd` the same entities were Unmappable and the plan built. A host feeding go-hamqtt descriptions loses the device; the consumer (HA-normalised states) isolates by `BuildError.Owner` and is not reachable (I). | M: scratch `Map`+`Build` of `{sensor x <class> "µg/m³", sensor t temperature "°C"}`: HEAD co/no2/o3 → mappable/mappable, Build error; `7ab0fbd` → unmappable/mappable, Build nil. voc, pm1, pm25 build at HEAD. | One helper `entityUnit(e)` (canonical spelling) used by `unitOf`, `matches`' unit test and `fromUnit` (`value.go:144-145`). Red test: co/no2/o3 with `µg/m³` build, MeasurementUnit `Ugm3`, MV 200. Standing guard: a table test over every row × every `AmbiguousUnits` key: Mappable ⇒ `Build` nil (or `FuzzMap` dict gains the 13 legacy spellings and asserts a plan whose verdicts are all Mappable builds). |
| HM-P4-pre-191 | low | `plan.go:663-677`, `changelog.md:237-240` | The nil also applies to the riding battery (`ride_measurement`, `rows/sensor.yaml:562`; `row.measurement()` returns it): since v0.10.1 an unknown battery state carried `Value` 0.0 (`git show v0.10.1:plan.go:604-611`), now nil. The changelog names only co2/pm25/pm10. Consumer ignores `Value`: no break. | M (read both versions) | One clause in the host bullet / `### Changed`: "and the riding battery's PowerSource patch". |
| HM-P4-pre-192 | note | `changelog.md:163-165` | The Fixed line names PM2.5/PM10 only; the mapping applies to every row's unit: pm1 and volatile_organic_compounds with `µg/m³` also turn Mappable (M, scratch), co/no2/o3 per pre-190. | M | Restate after pre-190: "a sensor whose unit is a legacy spelling Home Assistant rewrites (`AmbiguousUnits`) maps as the canonical one". |
| HM-P4-pre-193 | note | `value.go:299-304` | The comment equates the catalog table with core's `AMBIGUOUS_UNITS` (`sensor/const.py:908-913`, 6 µ entries); the catalog's has 13 (`VAr`→`var`, `µg`, `µs` …). No row lists a `var`/`VAr` unit today (grep 0), so no conversion changes; the reason text names the canonical unit, not the entity's (fix report). | M (grep, read) | Comment: "a superset of core's …"; optional: reason names the entity's spelling. |

0 high, 1 medium, 1 low, 2 notes. No held finding.

## Measurements (mutations in scratch, single tests)

- M1 `value = v` unconditionally → `TestSensorMeasurementPatchValue` red (`state unknown: … Value:0`).
- M2 `quoted` uncut → `TestQuoted` red, `TestSensorLongUnitReason` red (229 425 / 4 194 391 bytes).
- M3 `clip` back-off unbounded → `TestQuoted` red (`\x80` case).
- M4 `unitOf` mapping disabled → `TestSensorLegacyMicroSign` red (Unmappable).
- pre-190 measured at HEAD and `7ab0fbd` (scratch test, removed).

## Not read / not done

`FuzzApply`/`FuzzMap` not re-run (fix report's bites taken as read); no full gate; matter.js/CHIP not consulted.
