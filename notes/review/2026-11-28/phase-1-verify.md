# Phase 1 — verifier

Verifier (Opus), 2026-12-01. Inputs `notes/review/2026-11-28/phase-1-{R,G,T}.md` at `fc676b7`
(`review/p1`). Read-only on the repo; probes in the scratch copy
`/tmp/claude-1000/-home-markus-Dokumente-GitHub/55ae82f4-7566-4476-9631-841e3b7f39fe/scratchpad/p1-V/repo`
(the reviewers' probes copied in and re-run there, plus `zv_fan_test.go`, `zv_heat_test.go`,
`internal/rowfile/zv_test.go`; one fix probe with `rows/climate.yaml` edited and regenerated, then
restored; one with `binding.go:310-311` edited, kept only in the copy).

References read at their pins: go-fabric v0.31.0 `cluster/thermo/thermostat_typed.go:490-512`,
`setpoints.go:330-350,515-555`, `thermostat_server.go:170-186`,
`cluster/spec/thermostat/definition_gen.go:1982-1988`, `server_gen.go:294`; matter.js @862ad75f
(local clone, `git show`) `packages/node/src/behaviors/thermostat/ThermostatServer.ts:154-164,871-873,1139-1150,1770`,
`packages/model/src/standard/resources/pressure-measurement.resource.ts:24-27`,
`packages/node/src/behaviors/fan-control/FanControlServer.ts` (19 lines, no FanMode logic);
home-assistant-matter-hub @664575a `packages/backend/src/matter/behaviors/thermostat-server.ts:86-92`;
connectedhomeip @6170af84 `src/app/clusters/fan-control-server/FanControlCluster.cpp:85-110`;
core 2026.11.3 `util/unit_conversion.py:585-606`, `components/climate/services.py:86-163`,
`climate/entity.py:215-238`, `fan/entity.py:120-136`, `cover/services.py:44-50`,
`media_player/services.py:169-182`; go-ha2fabric `4144aba` `internal/adapt/command.go:140-170`.

## 1. Highs and mediums

| ID | Reviewer sev | Verdict | Final sev | Lines and probe |
| --- | --- | --- | --- | --- |
| HM-P1-state-01 | high | **confirmed** | high | Re-measured (`TestZZDeadband`, `TestZZHeatHigh`): HA low/high 21/22 → Matter 2100/**2300**, 21/22.5 → 2100/2300, 20/21 → 2000/2200; heat 34 → 3300, cool 8 → 900; WARN `initial_setpoints_adjusted` on every heat+cool entity. Reference on a 0 deadband: go-fabric `definition_gen.go:1987` (constraint 0..127, default 20), `thermostat_server.go:176-183` (`*int8`, 0..127, negative refused); `setpoints.go:338-347` and `:532` compare `cool-heat < deadband`, so 0 moves nothing while cool ≥ heat. matter.js @862ad75f `ThermostatServer.ts:155-160` (accepts 0..127, resets only >127), `:871-873` (deadband used = value × 10, only under AutoMode); hub `thermostat-server.ts:87-91` declares `minSetpointDeadBand: 0` for heat+cool+auto. Fix probe: `{attribute: MinSetpointDeadBand, const: 0, when: *auto}` in the thermostat's `initial` (generated `d.Initial.MinSetpointDeadBand = new(int8(0))`, `rows_gen.go:986,1399` in the copy): 21/22 → 2100/2200, 21/22.5 → 2100/2250, 20/21 → 2000/2100, heat 34 → 3400, cool 8 → 800, no WARN. The fix also needs `options.go:116-152` (`autoDeadband`, the "closer than 2.0 °C" refusal) removed or derived from the declared value; that refusal is then a behaviour change (entities with max−min < 2 °C become mappable). The fix is a row line (Fable read under the Opus rule), not runtime code. |
| HM-P1-row-100 | high | **confirmed** | high | Core `unit_conversion.py:589-604`: factors per Pa — HPA 1/100, BAR 1/100000, CBAR 1/1000. MeasuredValue = 10 × kPa = hPa (matter.js resource :24-27). So bar → ×1000, cbar → ×10; the row (`rows/sensor.yaml:61-62`) has 10000 and 100. All other units of the row (atm, hPa, inHg, inH₂O, kPa, mbar, mmHg, mPa, Pa, psi; `:60-71`) re-derived: correct. Re-measured T7: 1.5 bar → 15000, 150 cbar → 15000 (both should be 1500), 4 bar → 32767 (saturated). |
| HM-P1-row-101 | high | **confirmed** | high | Re-measured T3 (features 1\|8\|128\|256, i.e. no TARGET_TEMPERATURE_RANGE = 2): `heat_cool`, `temperature` 22 → heating 2000 / cooling 2600 (defaults); write heating 23 °C → `temperature_range {"target_temp_high":26,"target_temp_low":23}`. No line of `rows/climate.yaml:66-126` reads `supported_features`. Refusal re-read, not inferred any more: core `climate/services.py:98-106` raises `missing_target_temperature_range_entity_feature` when `target_temp_low` is sent without the feature; the consumer sends exactly that (`command.go:144-156`). Lost command on a normal entity and normal controller: high stands. With state-01's deadband 0, Auto with heating = cooling = `temperature` becomes servable (owner question 1). |
| HM-P1-row-102 | medium | **confirmed** | medium | Re-measured T1: `heat`, `temperature` 21, low 18, high 25 → heating 1800. Core `climate/entity.py:219-238` states low/high per feature, not per mode. New probe `TestZVHeatNullRange`: when the integration states the range keys as null outside heat_cool (show_temp of None), heating stays 2100, i.e. the defect needs an integration that keeps non-null range values in heat/cool (MQTT climate, `mqtt/climate.py:582-596` as T cites). Reachable but not universal: medium stands. |
| HM-P1-cmd-103 | medium | **confirmed** | medium | Re-measured T2: modes off/heat/cool, state cool, write OccupiedHeatingSetpoint 1800 → `temperature 18`. `rows/climate.yaml:98-105` gate the writes `not_in: [SystemModeAuto]` only; the change lines `:106-113` gate per mode. With the proposed gates the out-of-mode write has no emitting command and no `failed`, so it is accepted and held by the server (no refusal: the `if` is the veto's `cond`, `gen.go:1449`), which is right for the other mode's setpoint. |
| HM-P1-cmd-104 | medium | **confirmed, absorbs the harm of cmd-50** | medium | Re-measured T5 (`SET_SPEED` only, write FanMode High → `status ConstraintError`). Line refs in T's note are off: the sequence is `rows/fan.yaml:33`, the FanMode write lines `:64-74` (the gated one `:70-74`), the caveat `:14-16`. CHIP @6170af84 `FanControlCluster.cpp:85-110`: Low 33, Medium 66, High 100 (Auto null) — confirmed; matter.js @862ad75f has no FanMode→percent logic (FanControlServer.ts, 19 lines). New probe with cmd-50's proposed fix applied in the copy (`emit` answers true for a `when`-excluded command; `zv_fan_test.go`): FanMode Low/Medium/High are **accepted**, the server shows the new FanMode, PercentSetting stays 20, **no command** — silent loss, worse than the refusal. So the row fix (percentage 33/66/100 with `when` on SET_SPEED) is the fix of the harm and must land with or before any change to cmd-50. |
| HM-P1-cmd-105 | medium | **confirmed** | medium | Re-measured T6 (`preset_modes [auto sleep nature]`, FanMode High → `preset_mode high`). Core `fan/entity.py:126-136` raises `NotValidPresetModeError` for a preset not in `preset_modes`. One row rewrite with cmd-104: per FanMode value a `preset_mode` line `when: {extra: {preset_modes: {any: [<name>]}}}`, else `percentage` (owner question 2). |
| HM-P1-cmd-50 | medium | **re-graded** | low | Reading confirmed: `binding.go:309-311` returns false for a `when`-excluded command, the veto (`gen.go:1449-1451`) and handlers (`:1367,1372`) count it as `failed`, the handler guard (`gen.go:1322-1330`) instead skips the handler so go-fabric's server answers (cmd-106's silent Success). Merge with cmd-104: **yes, one symptom** (the fan's refused speeds); **cmd-104 survives** for it, because the harm is the table's missing path, not the refusal. The refusal is the right answer for a write no command of the entity takes (decision 95: never a silent success), and G's proposed fix (treat as absent) measured as silent loss (above). What remains of cmd-50 is low: the conflation of "not the entity's" with "render failed" and the two different rules (veto/handler body refuse, handler guard falls through to go-fabric). Fix: one rule, documented in `docs/rows.md` (owner question 3). |

## 2. Sample of the lows

| ID | Unit | Verdict | How |
| --- | --- | --- | --- |
| HM-P1-cmd-02 | R | confirmed | `TestZZSelectUndelivered` re-run: `ChangeToMode` with no OnChange → `err=<nil>`; `options.go:60-62` drops `deliver`'s result, `:233-234` returns success. |
| HM-P1-state-03 | R | confirmed | `TestZZLockUnknown` re-run: `locked` → `unknown` / `unlocking` → `locked=true observed=true`. Masked by the consumer (consumer-12). |
| HM-P1-load-51 | G | confirmed | `zv_test.go` `TestZVFeatureTypo`: `{name: Lighting, whne: …}` → accepted, `When:<nil>`. `rowfile.go:174` `n.Decode` (no `KnownFields`); `Parse` sets it only on the top decoder (`:358`). |
| HM-P1-load-52 | G | confirmed | G's P3 re-run: amd64 `const 5000000000` and `enum 5000000000` accepted; `GOARCH=386` both refused (`const … (int64)`, `enum value 5000000000`); `18446744073709551615` refused on both. Switches at `rowfile.go:718-723,726-735,738-741`. |
| HM-P1-cmd-106 | T | confirmed | T4 re-run: StopMotion on features 3 → `Success`, `noMore` passes. Core `cover/services.py:47-49` (`stop_cover` needs STOP). Same rule question as cmd-50 (owner question 3). |
| HM-P1-cmd-108 | T | confirmed | T8 re-run: MoveToLevel 200 on TURN_ON\|TURN_OFF speaker → `Success`, no command, no discard. Core `media_player/services.py:169-182` (`volume_set` needs VOLUME_SET). |
| HM-P1-cite-111 | T | confirmed (sample) | `climate/__init__.py` has 213 lines at 2026.11.3; `rows/climate.yaml:19` cites `:239-254,653-668 @2026.10.3`. |

Seven lows sampled of 13 (R 2/4, G 2/3, T 3/6). None refuted.

## 3. New findings

None of their own. Two corrections to the inputs, recorded under the IDs above: T's `rows/fan.yaml`
line numbers (cmd-104/105), and G's proposed fix for cmd-50 (measured as silent loss). Not a finding,
for phase 3 cite: `options.go:116-120` cites go-fabric `thermostat_server.go:135-139 @v0.27.0`; at
v0.31.0 the deadband doc is `:176-183`.

## 4. Register (final)

Counts: **high 3, medium 4, low 14, note 20** (R: 1 high, 4 low, 9 note incl. consumer-12; G: 4 low
incl. cmd-50, 10 note; T: 2 high, 4 medium, 6 low, 1 note). Held (security): 0.

| ID | Sev | Fix (one line) | Standing guard | API/behaviour break | Owner? |
| --- | --- | --- | --- | --- | --- |
| HM-P1-state-01 | high | `MinSetpointDeadBand: 0` initial under AutoMode in both thermostat rows; drop/derive `autoDeadband` in `setpointBounds` | row test: heat_cool 21/22 served 21/22, heat 34 served 34, no `initial_setpoints_adjusted` | behaviour: MinSetpointDeadBand 0 on the wire; min/max < 2 °C no longer refused | no (reference clear) |
| HM-P1-row-100 | high | `bar: {scale: 1000}`, `cbar: {scale: 10}` | table test over every unit of catalog `sensor.json:579-592` against core's factors (1 unit = x hPa) | behaviour (values ÷10) | no |
| HM-P1-row-101 | high | gate AutoMode/range lines on TARGET_TEMPERATURE_RANGE; without it per Q1 | row test: heat_cool without RANGE → setpoints from `temperature`, write → `temperature` | behaviour | **Q1** |
| HM-P1-row-102 | medium | `state_in: [heat_cool]` on the `target_temp_low/high` lines | row test: heat with both keys → `temperature` | behaviour | no |
| HM-P1-cmd-103 | medium | heating write `not_in: [Auto, Cool]`, cooling write `in: [Cool]` (mirror the change gates) | row test: out-of-mode write → no command | behaviour | no |
| HM-P1-cmd-104 | medium | FanMode Low/Medium/High → `percentage` 33/66/100 when SET_SPEED and no matching preset | guard: every FanModeSequence value a row declares has, for each feature combination, a command, a discard or a refusal — a table test over the fan rows | behaviour | **Q2** |
| HM-P1-cmd-105 | medium | per-value `preset_mode` line gated on `preset_modes any [<name>]` | same test as cmd-104 | behaviour | **Q2** |
| HM-P1-cmd-50 | low | one rule for a `when`-excluded command in veto, handler and handler guard; `emit` distinguishes "not the entity's" from "not rendered" | generator test: the three kinds answer the same for an excluded command | behaviour (status of some answers) | **Q3** |
| HM-P1-cmd-02 | low | `send` returns `deliver`'s bool; `undelivered` on false | beside `TestUndeliverableCommandIsRefused` | no | no |
| HM-P1-state-03 | low | non-lock state sets LockState nil (row `null` case) | row test `locked`→`unknown` | behaviour | with consumer-12 |
| HM-P1-data-04 | low | clean NodeLabel through `cut` | fuzz assertion on `Options.Name` | no | no |
| HM-P1-api-05 | low | doc read-only or deep copy | — | maybe (phase 3 API) | phase 3 |
| HM-P1-load-51 | low | strict keys in `Feature.UnmarshalYAML` | `TestParseRefuses` case | no | no |
| HM-P1-load-52 | low | `int64, uint64` in the three switches | P3 cases in the 386 step | no | no |
| HM-P1-bound-53 | low | generator refuses an inexpressible constraint without row `min`/`max` | generator test per constraint kind | no | no |
| HM-P1-cmd-106 | low | `StopMotion` `when: {features: {none: [STOP, STOP_TILT]}}` `discard: true` (or per Q3) | `TestHandledClustersBindEveryCommand` extended to guard-skipped handlers | behaviour | Q3 |
| HM-P1-cmd-107 | low | `when` per handle on the feature | row test | behaviour | Q3 |
| HM-P1-cmd-108 | low | gate or caveat/discard LevelControl without VOLUME_SET | row test | behaviour | Q3 |
| HM-P1-cmd-109 | low | gate SystemMode write values on `modes` | row test | behaviour | no |
| HM-P1-row-110 | low | caveat (or a generator default case) for unknown operation modes | — | no | no |
| HM-P1-cite-111 | low | re-point core cites at 2026.11.3 (phase 3 cite); consumer item | cite check script | no | no |
| HM-P1-doc-06, -07 | note | doc lines | — | no | no |
| HM-P1-conc-08, -09 | note | doc or reset/closed flag | — | no | no |
| HM-P1-gen-10 | note | generator guard on part clusters | generator test | no | no |
| HM-P1-state-11 | note | none or caveat | — | no | no |
| HM-P1-consumer-12 | note | go-ha2fabric lift item: `unknown` stays available | — | consumer | with state-03 |
| HM-P1-bound-13, -14 | note | count map entries; sign-aware bounds | — | no | no |
| HM-P1-bound-54 | note | holds after all assignments | — | no | no |
| HM-P1-load-55 | note | refuse unmappable with parts/caveats/rider; decide cites for unmappable | `TestParseRefuses` | no | phase 3 (CLAUDE.md wording) |
| HM-P1-load-56, -58, -59 | note | loader refusals | `TestParseRefuses` cases | no | no |
| HM-P1-gen-57 | note | `ident()` on string literals and command methods | `TestParseRefuses` | no | no |
| HM-P1-doc-60, gen-61, gen-62 | note | docs table, guard dedup + doc, write both outputs after computing | drift test | no | no |
| HM-P1-test-63 | note | phase 3 | — | no | phase 3 |
| HM-P1-doc-112 | note | wording with cite-111 | — | no | no |

## 5. Owner questions (recommendation first)

**Q1 — heat_cool without TARGET_TEMPERATURE_RANGE (row-101).**
- **(a, recommended)** Keep AutoMode; in heat_cool both setpoints follow `temperature`; a setpoint
  write or SetpointRaiseLower in Auto goes to `temperature` (the last written setpoint). Needs
  state-01's deadband 0 (heating = cooling is then legal; matter.js and go-fabric both allow it).
- (b) No AutoMode without the feature: heat_cool gets no SystemMode (caveat), the device is Heat/Cool only.
- (c) heat_cool mapped to Auto read-only: setpoint writes in Auto refused (InvalidCommand).

**Q2 — FanMode Low/Medium/High on a fan (cmd-104, cmd-105).**
- **(a, recommended)** A preset named `low`/`medium`/`high` in `preset_modes` wins; otherwise, with
  SET_SPEED, `percentage` 33/66/100 (CHIP `FanControlCluster.cpp:85-110 @6170af84`); otherwise refused.
- (b) Always `percentage` when SET_SPEED (presets only for `auto`).
- (c) Presets only; a fan without matching presets advertises no Low/Medium/High (FanModeSequence
  without speeds is not available: OffHigh at most) — loses function.

**Q3 — one rule for a command or write the entity cannot take (cmd-50, cmd-106, cmd-107, cmd-108).**
- **(a, recommended)** Refuse (InvalidCommand for commands, ConstraintError for writes) whenever no
  command of the entity takes it and the row declares no `discard`; the handler guard installs a
  refusing handler instead of falling through to go-fabric's server. Rows that should succeed
  silently say `discard: true` (visible to OnDiscard). Consistent with decision 95.
- (b) Treat as absent everywhere (go-fabric's server answers): uniform, but silent success and,
  measured on the fan, silent loss.
- (c) Leave as is, document the two rules.
