# Phase 4 — the dispositions

Branch `review/p4` from `f7aa052`; the pull request is squashed, its single commits stay retrievable through the
pull request's reference. Sources: `phase-4-run1-{P,K}.md` (run 1, the reviews), `phase-4-run1-verify.md` (verdicts,
proposed ledger), `decisions.md` rows 119–122, the fix report `phase-4-fix.md`, the pre-merge read
`phase-4-premerge.md`. Briefs `notes/briefs/2026-12-01-p4-*.md`. Nothing was held in this phase.

## Convergence

Run 1 over `b24959c` (= `f7aa052` plus a notes commit), with the phase-3 delta first and the review delta
`v0.10.1..HEAD` after it: unit P 0 high / 0 medium (4 low, 1 note), unit K 0 high / 0 medium (4 low, 4 notes), the
verifier's independent read of the phase-3 production delta and the three measurement rows end to end: no new high or
medium. **Run 1 converges**; a run 2 was not needed. The pre-merge read of the fix wave found one medium the fix wave
itself introduced (pre-190); it is fixed with a standing guard over the whole class (every row by every ambiguous unit
spelling), so it does not reopen the run. Gates at `b24959c`: `make ci`, `race`, `test-386`, `cover-check`,
`fuzz-smoke`, `vuln`, `licenses` green, `make generate` without drift.

Gates at `1600288` (the last code commit): the same set green, `go mod tidy -diff` and `gofumpt -l` clean.

Work split: coordinator (run-1 briefs, notes, integration, pre-190); one implementer (Opus, branch `p4-fix`, merged
fast-forward at `ef1df90`). Every code fix was shown red without it (bite in `phase-4-fix.md`), unless the row says
otherwise.

## Register

| ID | Disposition | Test or guard |
| --- | --- | --- |
| HM-P4-api-102 (+doc-180) (low) | fixed `56c30b7` (decision 119): a measurement patch of a state without a reading carries `Value` nil; `Patch.Value` doc and host bullet | `TestSensorMeasurementPatchValue` |
| HM-P4-data-103 (low) | fixed `85e3450`: `quoted` cuts peer text to 128 bytes (`clip`, shared with `cut`), every `%q` of peer text in reasons and errors goes through it (keys in errors too; the full key stays in the key fields) | `TestSensorLongUnitReason`; `FuzzMap` bounds `len(Reason)` |
| HM-P4-test-104 (low) | fixed `ef7ff7f`: `FuzzApply` asserts a float `Patch.Value` is finite and non-nil only with a reading (bite: both finite checks dropped, or api-102 reverted → red) | `FuzzApply` |
| HM-P4-row-105 (raised to low by the verifier) | fixed `430e1b6`, completed `4b0b1f3` (decision 121): the entity's unit read through go-ha-catalog's `AmbiguousUnits` | `TestSensorLegacyMicroSign`, `TestAmbiguousUnitsBuild` |
| HM-P4-api-140 (low) | ledger row 1 names the consumer's `TestCoverCommandGates` (below); lift wave | — |
| HM-P4-api-141, -142 (low) | fixed `6d057d9`: host bullets (description snapshot at `Map`; after a failed `Build` map again); ledger rows below | — |
| HM-P4-state-101 (low) | accepted (decision 120): a negative concentration clamps to 0 and grades as 0 (decision 94); `docs/by_design.md` `6d057d9` | — |
| HM-P4-row-143 (low) | accepted (decision 119): grade sets per class in the loader would put go-fabric's bands into this repository as its own fact; `TestSensorAirQualityGraded` pins each row's FeatureMap and turns red on a wrong grade (verifier, measured) | `TestSensorAirQualityGraded` |
| HM-P4-api-144 (note) | accepted (decision 112 scopes `TestExportedSurface` to names; apidiff at the release, K measured 18 removals, all in `### Removed`) | — |
| HM-P4-api-145 (note) | accepted (decision 122): the unused exports stay | — |
| HM-P4-sup-146 (note) | accepted: `verify` checks the heading; sup-66 watches the first release run | — |
| HM-P4-doc-147 (note) | fixed `6d057d9` | — |
| HM-P3-sup-66 (note) | open until the v0.11.0 release run | — |

## Pre-merge read (`phase-4-premerge.md`, 0 high, 1 medium, 1 low, 2 notes)

| ID | Disposition |
| --- | --- |
| pre-190 (medium) | fixed `4b0b1f3`: one helper `entityUnit` for every read of the entity's unit (`unitOf`, a row's `when: {unit}`, `from: unit`); carbon monoxide, nitrogen dioxide and ozone in `µg/m³` were Mappable and refused at `Build`. Guard `TestAmbiguousUnitsBuild` (every row × every `AmbiguousUnits` spelling: a Mappable verdict builds), `TestSensorLegacyMicroSignUnitValue`. Bite: `matches` back on the raw unit → both red (three rows). The `from: unit` site does not bite today: no row takes a value from a unit with a legacy spelling; the guard covers it the day one does |
| pre-191 (low) | fixed `4b0b1f3`: the host bullet names the riding battery's patch too (0 for no reading since v0.10.1, now nil) |
| pre-192 (note) | fixed `4b0b1f3`: the Fixed line names every row the spelling reaches (PM1, PM2.5, PM10, VOC, carbon monoxide, nitrogen dioxide, ozone) |
| pre-193 (note) | fixed `4b0b1f3`: the comment says the micro-sign entries come from core's `AMBIGUOUS_UNITS`, no longer that the tables are equal |

## Break ledger v0.10.1 → v0.11.0 (closed)

| Break | Phase, decision | Changelog | Consumer impact (go-ha2fabric `4144aba`) |
| --- | --- | --- | --- |
| Handled commands/writes that cannot be handed on are refused (`INVALID_COMMAND`/`CONSTRAINT_ERROR`); `LockInvoke` returns an error | p0 95, p1 100 | Fixed, host section | set `OnChange` before `Build` (pre-69); `TestCoverCommandGates` (StopMotion without STOP) must expect `INVALID_COMMAND` (api-140) |
| A `change` line succeeds unseen without `OnChange` / after `Close` | p2 106 | host section | documentation only |
| `Map`: duplicate key and lists/maps > 1 024 entries → Unmappable | p0 93 | Fixed, host section | none known |
| `Map` keeps a snapshot of each description; a later change of the entity's description has no effect on the plan | p0 93 (api-141) | Changed, host section | none (it maps again on a description change) |
| `Build` after `Close` returns an error | p2 (conc-101) | host section | close superseded plans (consumer-105) |
| A failed `Build` spends the plan; a second `Build` returns an error | p2 (api-142) | Fixed, host section | none (it maps again) |
| New row ids `media_player/speaker_fixed_volume`, `…/speaker_mute_fixed_volume` | p1 | Changed, host section | ids are printed only |
| `color_temp` handed out on the RGB rows | p2 105 | Fixed, host section | method already served |
| carbon_dioxide, pm25, pm10: `Patch{Cluster, Value float64}` (nil without a reading); typed accessors nil; AirQuality FeatureMap 0x4 / 0xF; Min/MaxMeasuredValue 0/100000. The riding battery's patch: nil without a reading (was 0) | p3 117, p4 119 | Changed, host section | none: the consumer reads `Err` only (K, pre-merge, measured) |
| `Rows`, `RideOnPrimary`, 16 row types unexported | p3 112 | Removed, host section | none |

apidiff v0.10.1 → HEAD (K, measured at `b24959c`): exactly the 18 removals of the last row; `testdata/exported.txt`
matches. Every row has its changelog line and migration note; the ledger is closed.

## Carried

- **Release v0.11.0** (decision 87) only on the owner's go: a release pull request moving `[Unreleased]` to
  `## [0.11.0] - <date>`, then the annotated tag; watch the release run (sup-66, sup-146: `verify` and its
  "What a host must do" check).
- **Lift wave (go-ha2fabric):** the ledger above (api-140: `TestCoverCommandGates`), consumer-152, sup-51 allow-list in
  the consumer, consumer-104/105, cmd-51 defence, cmd-55 residual, thingfabric/go-fabric#658 arm removal (decision 104).

## Lift wave (2026-12-01 – 2026-12-02, done)

| Stage | Consumer | Took | Pull request, merge commit |
| --- | --- | --- | --- |
| L0 | go-hamapping | cmd-55 residual: FanControl on the kit fan server through a row port (fan and climate/air_conditioner); sup-66 closed | #63 `e95da4c`; release v0.11.1 #64 `87e5418` |
| L1a | go-ha2fabric | v0.11.1; the break ledger above (api-140 `TestCoverCommandGates` expects `INVALID_COMMAND`), pre-69 `OnChange` before `Build`, consumer-104/105/12/152, cmd-51, sup-51 allow-list | #89 `7fd99bc` |
| L1b | go-ha2fabric | core pin 2026.11.3 (`has_entity_name` dropped from the entity registry list) | #90 `f85b9e2`; release 0.8.0 #91 `6c5788d` |

thingfabric/go-fabric#658 was closed on 2026-12-02 by go-fabric#659 and
released in go-fabric v0.32.0; the lift to v0.32.0 removed the `coupledOff`
arm and the `applying` counter (decision 104, HM-P2-pre-164) on 2026-12-03.
The extra `{"brightness":1,"state":"ON"}` before the switch-off of a level
command "with On/Off" to the minimum is the LevelControl line's, unchanged
by the lift (same output on v0.31.0 with the arm and v0.32.0 without).
Notes from L0/L1a, not filed: a presets-only fan reads Medium for a
percentage of 50 (L0-r1, unreachable from Home Assistant); whether
`unknown` should reset non-nullable attributes.

Releases of the wave, each on the owner's go: go-ha2fabric 0.8.0 (#91
`6c5788d`), go-daikin2mqtt v0.19.0 (#120 `d2e55f5`), go-homeconnect2mqtt
v0.21.0 (#86 `7fa0d8b`), go-keba2mqtt v0.5.0 (#20 `dd3260c`), go-mtec2mqtt
v4.2.0 (#100 `24cf1c9`), go-unifi2mqtt v3.2.0 (#65 `cf02801`),
go-zendure2mqtt v0.17.0 (#88 `ddcb289`). openccu-loom is merged and not
released (owner, 2026-12-02).
