# Phase 2 fix wave — the table (rows part)

Brief `notes/briefs/2026-12-01-p2-fix-rows.md`. Branch `p2-rows` from `fc5b2d7`, HEAD at report: see the last
commit. Implementer Opus; reference lines read by the implementer (owner rule: Fable roles on Opus), for the second
Opus reader to check against the rows.

Guards: `go test ./...` green (once, at the end); `golangci-lint run` 0 issues; `make generate` leaves the tree clean.
Each new or changed test was run red against the HEAD rows (rows and `rows_gen.go` swapped back temporarily) and green
after. Skipped as the brief says: full gate, fuzz.

## 1. HM-P2-cmd-52 + cmd-150 [105] — `b5bcad0`

Row `light/rgb`: the two ColorTemperatureMireds attribute lines and the two CT `change` lines of `extended_color`
(now YAML anchors `&light_ct_mireds`, `&light_ct_kelvin`, `&light_ct_cmd_mireds`, `&light_ct_cmd_kelvin`, shared, not
copied); `color_temp` in ColorMode; an EnhancedColorMode line (the rgb row had none; added "as `:46-57`"); verdict
text names core's emulation; four cites added.

Fact note:
- core `components/light/helper.py:239-262` @2026.11.3 — `color_temp_kelvin` without `color_temp` in the supported modes: rgbww → `color_temperature_to_rgbww(…, min/max_color_temp_kelvin)`; else, if `color_supported`, → `color_temperature_to_hs`.
- core `components/light/helper.py:265-286` @2026.11.3 — hs without hs support → rgb, rgbw, rgbww (with the kelvin limits) or xy.
- core `components/light/services.py:49` @2026.11.3 — the turn_on service runs `process_turn_on_params`.
- hub `packages/backend/src/matter/behaviors/color-control-server.ts:428-465` @664575a — `moveToColorTemperatureLogic` converts mireds to kelvin and calls `config.setTemperature`, no check of the light's modes.
- hub `packages/backend/src/matter/endpoints/legacy/light/behaviors/light-color-control-server.ts:52-55` @664575a — `setTemperature` is `light.turn_on {color_temp_kelvin}`.

Tests (`rows_test.go`): `TestLightRGBColorTemperature` (`[rgb]` mireds and kelvin, `[rgbww]`, `[color_temp, rgb]`: MoveToColorTemperature 370 → `{"state":"ON","color_temp":370}` / `2703`); `TestLightRGBReadsColorTemperature` (`[color_temp, rgb]` after `{color_mode: color_temp, color_temp: 300}` → ColorMode and EnhancedColorMode CT, mireds 300).

## 2. HM-P2-cmd-51 [106] — `c02462a` (with item 4)

The verifier's `cmd51-fix.patch` applied as is (climate: the two setpoint `write:` lines dropped, their `change:` lines
`writes: true`; water_heater likewise); the climate comment above them rewritten to say why.

Fact note:
- go-fabric `cluster/thermo/thermostat_server.go:1152-1156` @v0.31.0 — the write veto runs before `writeSetpoint`.
- go-fabric `cluster/thermo/thermostat_server.go:1172-1183` @v0.31.0 — `writeSetpoint`'s error returns before `NotifyFrom(OriginControllerWrite, changed…)`: a refused write notifies no change line.

Tests (`undelivered_test.go`): `TestRefusedSetpointWriteIsNotDelivered` over the table `thermostats` (climate
air_conditioner in heat, thermostat heat+cool in cool, heat-only, cool-only in off, heat_cool with range; water_heater):
every setpoint the row serves, written −32768, min−1, max+1, 32767 → 0x87 and nothing handed out. The lost refusal
without `OnChange`/after `Close` is accepted (decision 106); doc is the coordinator's.

## 3. HM-P2-state-03 — `a00d13f`

Two read lines without `state_in`: OccupiedHeatingSetpoint from `state.temperature` with
`when: {extra: {modes: {any: [heat], none: [cool, heat_cool]}}}`, OccupiedCoolingSetpoint likewise with
`{any: [cool], none: [heat, heat_cool]}`. Deviation from X1's proposal (`none` only): the `any` names the family so the
line is never placed on a thermostat without that feature; same effect where the feature exists.

Fact note:
- core `components/climate/entity.py:219-224` @2026.11.3 — `temperature` is stated whenever TARGET_TEMPERATURE is supported, with no condition on the hvac mode (`:227-239` the range likewise, per feature). Already a platform cite of `rows/climate.yaml`.

Test: `TestClimateOneFamilySetpointOutsideMode` (X1-02: cool 24 → off 20 → cooling 2000; heat likewise).

## 4. HM-P2-cmd-54 — `c02462a`

water_heater: a `write: [SystemMode]` line `if: not_in: [SystemModeOff, SystemModeHeat]` whose enum payload never
renders (as climate's last SystemMode line). No reference fact (the existing row's own Off/Heat line).

Test: `TestUndeliverableWriteIsRefused` now runs over the `thermostats` table: every SystemMode 0–9 (2 is no value)
the entity does not take → 0x87, nothing handed out. Red at HEAD only for the water heater.

## 5. HM-P2-cmd-55 — `3a9e939`

Taken the kit's mapping (the row format expresses it): On is High (the three High lines take `[FanModeHigh,
FanModeOn]`; the bare `payload_on` line for On is gone, the preset line's payload is `const: high`), Smart is the
preset auto where the fan has it (the Auto line takes Smart, `const: auto`), else three High lines restricted to
`none: [auto]`. RockSetting: `in: ["1"]` for oscillation on, plus a `not_in: ["0", "1"]` line that never renders. The
`@v0.25.0 :667-668` cite replaced by the three below.

Fact note:
- go-fabric `cluster/fan/fancontrol_server.go:649-682` @v0.31.0 — `resolveFanMode`: On → High; Smart → Auto if the sequence supports Auto, else High; a mode the sequence does not offer → CONSTRAINT_ERROR (connectedhomeip `FanControlCluster.cpp:401-411` @6170af84, as quoted there).
- go-fabric `cluster/fan/fancontrol_server.go:762-773` @v0.31.0 — a RockSetting bit outside RockSupport → CONSTRAINT_ERROR.
- go-fabric `device/defaults_ports.go:64-68` @v0.31.0 — no StateSource → the kit's server is not served (generated server).

Tests: `TestFanModeEveryValueAnswered` extended (On and Smart in every case: High's expectation, Smart Auto's where
the sequence has Auto, refused where High is); `TestFanRockOutsideSupport` (UpDown, Round, LeftRight|Round → 0x87;
LeftRight → `oscillate_on`).

Residual (not fixable in the rows): the generated server stores the raw On (4) or Smart (6) until Home Assistant's
state comes back through `Apply` (measured: the next `Apply` sets FanMode from the state). If the command changes
nothing in Home Assistant (already at 100 %), no state may come back and 4/6 stays. Serving the kit's server through a
row port would close it.

## 6. HM-P2-state-06 — `1b5727a` (code), test in `3a9e939`

The row format cannot round before an enum, so `value.go` `toText`: a number reads as `math.Round(f)+0` (the `+0`
turns −0 into "0"). Fan is the only row with numeric map keys; `TestToFloatAndText` updated (2.5 → "3", 12.4 → "12",
−0.4 → "0"). Note for the coordinator: `toText` also feeds `events.go:39` (an event value that is a number would now
compare rounded) and `state_in`; both read strings in every row today.

Test: `TestFanModeOfFractionalPercentage` (X1-06: 90 → 12.5 → FanMode Low, PercentSetting 13).

## 7. HM-P2-bound-01 [107], doc part — `07dc21c`

`docs/by_design.md` "Crossed colour-temperature limits are put in order". The code (`Map`) is the coordinator's; the
paragraph says `Map` takes the lower as Min and the higher as Max.

Fact note:
- core `components/mqtt/light/schema_json.py:113-114` @2026.11.3 — `max_kelvin`, `min_kelvin` each `cv.positive_int`, no ordering.
- core `components/mqtt/light/schema_json.py:163-171` @2026.11.3 — min kelvin from `max_mireds` else `min_kelvin`, max from `min_mireds` else `max_kelvin`; no check.
- core `components/light/entity.py:199-207` @2026.11.3 — the limits are reported as stated (only with COLOR_TEMP).
- hub `color-control-server.ts:167-180` @664575a — `min = Math.min(min, max, current)`, `max = Math.max(min, max, current)` (also widens to the current temperature; said in the paragraph).

## 8. changelog — `c015f69`

Six `Fixed` bullets under `[Unreleased]`, one per behaviour change of items 1–6.

## Questions

1. A light with CT but no stated limits serves ColorTempPhysicalMin/MaxMireds 0..0 (Min below its constraint 1), and
   `atMost` then clamps every CT reading to 0 (found writing `TestLightRGBReadsColorTemperature`, which now states
   limits). Core states the limits for every light with `color_temp` (`light/entity.py:199-207`), so only a consumer
   that drops them hits it; an `absent:` from the catalog defaults would close it. Pre-existing; a finding for the register?
2. A heat+cool climate in Off: writes go to the heating setpoint (temperature), but the heating setpoint reads
   `temperature` only in heat/heat_cool — the same stale read as state-03 for the dual thermostat. Out of this brief.
3. cmd-55 residual above: accept, or a row port for the kit's fan server in the lift wave?
