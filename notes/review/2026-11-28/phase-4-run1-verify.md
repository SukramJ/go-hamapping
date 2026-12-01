# Phase 4, run 1 — verifier (units P and K)

- **Verifier:** Opus, 2026-12-01. IDs `HM-P4-<theme>-180…199`.
- **HEAD:** `b24959c` (`review/p4`; production = `f7aa052`). Pins: go-fabric v0.31.0, go-hamqtt v0.42.0,
  go-ha-catalog v0.5.0, core 2026.11.3 (scratch export). Consumer go-ha2fabric `origin/main` `4144aba`.
- **Input:** `phase-4-run1-P.md` (0H/0M; lows state-101, api-102, data-103, test-104; note row-105),
  `phase-4-run1-K.md` (0H/0M; lows api-140, -141, -142, row-143; notes api-144, -145, sup-146, doc-147).
- **Read:** both briefs; README phase 4 row; decisions 86–118; `phase-3-register.md` (register, ledger, carried);
  the phase-3 production delta `git diff 75c356c..f7aa052 -- '*.go' ':!*_test.go' ':!rows_gen.go'`, every
  non-comment line of `plan.go`, `measure.go`, `binding.go`, `value.go`, `options.go`, `ports.go`, `rowports.go`,
  `row.go`, `internal/rowfile/rowfile.go`, `internal/gen/{gen,keys,bounds}.go` (ports/rowports/options/value:
  rename or comment only); `measure.go` whole; `plan.go:202,370-400,500-560,642-690,785`; `binding.go:205-245`;
  rows diff `75c356c..f7aa052` filtered for non-cite lines (only decision 118's fan line); `rows/sensor.yaml:90-111`;
  `fuzz_internal_test.go:640-662`; `rows_sensor_test.go:46-120`; `surface_test.go:110-131`; release-on-tag
  `verify` step; changelog `[Unreleased]` (section headings, `### What a host must do` whole, Fixed 66-80, grep of
  break words); core `components/sensor/const.py:905-922`; go-hamqtt `discovery/inspect.go:224-228`,
  `discovery/validate.go:466-480`; consumer `internal/bridge/bridge_c1_e2e_test.go:115-131`.
- **Measured (own scratch `scratchpad/p4-V/{repo,mut,ha2fabric}`):** (1) negative and huge concentrations on
  co2/pm25/pm10 read through `fabrictest`; (2) the `Apply` patch sequence `0, unknown, 0, 5, unknown`; (3) the
  reason length of a 1 MiB `\xff` unit; (4) row-143 mutation (co2 `[Fair, ExtremelyPoor]`) → generate, loader
  tests, root tests; (5) consumer lifted by `replace` to the HEAD archive (offline tidy): `go vet ./...`,
  `go test ./...`; (6) `FuzzMap` 45 s.

## §1 Verdicts on the unit rows

| ID | Verdict | Sev | Evidence | Fix shape / red test / guard | Rec. |
| --- | --- | --- | --- | --- | --- |
| HM-P4-state-101 | confirmed, **not medium** | low | M(1): co2, pm25, pm10 at `-50`, `-0.0001`, `"-1"`, `-1e9` → MV 0, AQ 1 (Good) on all three; `3000` → co2 AQ 5, pm AQ 6. Not medium: the served pair is coherent — MeasuredValue is clamped to its constraint (decision 94: clamp, never null) and the grade of the raw value equals the grade of the clamped 0 (every first band is `v <= upTo`); a negative concentration is no normal-work value from a sensor entity | if wanted: `measurement:` rows read `< 0` as no reading (`measure.set(0,false)`); red test `Apply(-50)` → MV null, AQ Unknown; guard a case in `TestSensorAirQualityGraded`. Deviates from decision 94, so it needs a decision | accept (decision 94; one `docs/by_design.md` line) |
| HM-P4-api-102 | confirmed | low | M(2): `0 → Carbon Dioxide 0`, `unknown → Carbon Dioxide 0`, `5 → 5`, `unknown → 0`; `plan.go:664-669` sets `Value: v` regardless of `ok`; `Patch.Value` doc (`plan.go:104-108`) and the host bullet say "float64" | `Value: nil` when `!ok`, documented on `Patch.Value` and in the host bullet; red test: the `unknown` patch has `Value == nil`; guard: that test. Cheapest before v0.11.0 publishes the new patch shape | fix in phase 4 |
| HM-P4-data-103 | confirmed | low | M(3): 1 MiB `\xff` unit on a co2 sensor → Unmappable, `len(Reason)` 4 194 391; `plan.go:785` `strconv.Quote` uncut | `quoted` cuts its input (e.g. 128 bytes at a rune boundary, "…") before quoting; red test: reason of the 1 MiB unit ≤ bound; guard: `FuzzMap` property `len(v.Reason) ≤ bound + row-text` | fix in phase 4 (cheap) |
| HM-P4-test-104 | confirmed (I) | low | read `fuzz_internal_test.go:643-662`: the property is no panic, no `Patch.Err`; the measurement path returns no error, so no value can turn it red | add to `FuzzApply`: a float64 `Patch.Value` is finite; bite: drop `toFloat`'s finite check in scratch → red | fix in phase 4 |
| HM-P4-row-105 | confirmed, **raised to low** | low | core `sensor/const.py:913` rewrites `µg/m³` → `μg/m³`; go-hamqtt v0.42.0 `discovery/validate.go:466-480` calls the legacy spelling a warning, not an issue ("an entity spelled the old way works"), and exposes `relations.AmbiguousUnits`. A host feeding go-hamqtt discovery descriptions straight into `Map` gets pm25/pm10 Unmappable where Home Assistant maps the entity. Not reachable for the one consumer (HA states, already normalised) | `unitOf` maps the unit through go-hamqtt's `AmbiguousUnits` before the lookup (cite the go-hamqtt line; arch allow-list entry if the package is new to the root); red test: pm25 with `µg/m³` Mappable and graded; guard: that test | lift wave or fix in phase 4 (owner) |
| HM-P4-api-140 | confirmed | low | M(5): `--- FAIL: TestCoverCommandGates … bridge_c1_e2e_test.go:124: endpoint 9 command 0x2: interaction: status InvalidCommand`; the second failure `TestVersionBannerFindsItsModules` is the replace artefact; vet clean | ledger row 1 consumer column names the test; guard: lift wave runs the consumer suite at the replace | lift wave (ledger text now) |
| HM-P4-api-141 | confirmed | low | changelog `[Unreleased]` Added :7 and Changed :162 name the snapshot; `### What a host must do` (:221-254) and the ledger do not | ledger row + host bullet "map again after an entity's description changes" | fix in phase 4 (notes/changelog) |
| HM-P4-api-142 | confirmed | low | `plan.go:507-511,521-527,548-557`: `refused()` sets `built = true`, a second `Build` → "plan built twice"; Fixed :75-76 says so; host section and ledger do not | ledger row + host bullet "after a failed `Build`, map again" | fix in phase 4 (notes/changelog) |
| HM-P4-row-143 | confirmed, **not medium** | low | M(4): mutation generates (`AirQuality: contract.AirQualityFair \| contract.AirQualityExtremelyPoor`), `./internal/rowfile` ok, root: only `TestSensorAirQualityGraded` red. Not medium: a guard does bite on the class (the pinned FeatureMap per row), so a wrong Matter value cannot reach a release through CI; the gap is the loader's message, not the value | accept: a per-class grade set in `rowfile` would restate go-fabric's bands as a fact of this repo (CLAUDE.md rule); the pinned FeatureMap test is the standing guard. Optional: a comment in `checkMeasurement` naming that test | accept |
| HM-P4-api-144 | confirmed | note | `surface_test.go:118-130` compares names only; decision 112 scopes it to add/remove | — | accept (decision 112) |
| HM-P4-api-145 | confirmed (K's grep) | note | not re-grepped beyond K | owner question at v0.11.0 | owner |
| HM-P4-sup-146 | confirmed | note | release-on-tag :65-66 tests the heading only | optional non-blank check | accept (sup-66 watches the first run) |
| HM-P4-doc-147 | confirmed | note | `CLAUDE.md` state line "the phase-3 fix wave" | restate at the v0.11.0 commit | fix in phase 4 |

## §2 Own rows

| ID | Sev | file:line | Claim | M/I | Fix |
| --- | --- | --- | --- | --- | --- |
| HM-P4-doc-180 | note | `changelog.md` `[Unreleased]` `### What a host must do`, ledger row 7 | The host bullet for the measurement patch states `Value: float64` without saying what an unknown state carries (api-102); whichever way api-102 goes, the bullet must name it | M (M(2) above + read) | one clause in the bullet and in ledger row 7 |

No high or medium of my own. The production delta outside the measurement path is renames (`*Spec`), comments and
the test-only `traceLine`; the three measurement rows hold end to end: row (`sensor.yaml:90-111`) → loader
(`checkMeasurement`: class, two clusters, features only, no ride/parts) → generated
`measurementSpec{Class, Value{ppm scale 1}, AirQuality}` → `Build` (`device.Measurement(b.measure)`, no device-type
violation in `serve`) → `Apply` (`number` → `measure.set` → go-fabric MV/AQ; patch per change). `FuzzMap` 45 s,
49 586 execs, no failure.

## §3 Proposed final ledger v0.10.1 → v0.11.0

| Break | Decision | Changelog | Consumer impact (go-ha2fabric `4144aba`) | Host section |
| --- | --- | --- | --- | --- |
| Commands/writes that cannot be handed on refused (`INVALID_COMMAND`/`CONSTRAINT_ERROR`); `LockInvoke` errors | 95, 100 | Fixed, host | set `OnChange` before `Build`; **`TestCoverCommandGates` (StopMotion without STOP) must expect `INVALID_COMMAND`** (api-140) | covered |
| `change` line succeeds unseen without `OnChange` / after `Close` | 106 | host | documentation only | covered |
| `Map`: duplicate key, lists/maps > 1024 → Unmappable | 93 | Fixed, host | none known | covered |
| **`Map` snapshots the description; a later change has no effect** (api-141) | 93 | Added, Changed | none (re-maps on a description change) | **missing — add** |
| `Build` after `Close` errors | p2 conc-101 | host | close superseded plans (consumer-105) | covered |
| **A failed `Build` leaves the plan built; a second `Build` errors** (api-142) | p2 | Fixed | none (re-maps) | **missing — add** |
| New row ids `media_player/speaker_fixed_volume`, `…_mute_fixed_volume` | p1 | Changed, host | printed only | covered |
| `color_temp` on RGB rows | 105 | Fixed, host | method already served | covered |
| co2/pm25/pm10: `Patch{Cluster, Value float64}`; typed accessors nil; AQ FeatureMap 0x4/0xF; Min/Max 0/100000 | 117 | Added, Changed, host | none: consumer logs `Err`, ignores `Value` (K, measured) | covered; add the unknown-state value (doc-180 / api-102) |
| `Rows`, `RideOnPrimary`, 16 row types unexported | 112 | Removed, host | none | covered (`Rows()` named; the rest by `### Removed`) |

## §4 Convergence

**Yes — run 1 converges: no new high or medium** from P, K or this read. Open lows for the phase-4 fix wave:
api-102 (+doc-180), data-103, test-104, api-141, api-142, doc-147; owner/lift: row-105, api-140 (ledger text),
api-145; accept: state-101, row-143, api-144, sup-146.

## Not read / not done

- No full gate, race, cover-check; only `FuzzMap` fuzzed (P ran six other targets). Rows of unchanged platforms
  not re-read against core. go-fabric's band and clamp lines taken from P/K's cites plus the measured values,
  not re-read. Scratch tests deleted after the runs (outputs recorded above).
