# Phase 1 fix wave: the table

Implementer (Opus), 2026-12-01. Branch `p1-rows` (from `review/p1` `90e7133`), local only.
Brief: `notes/briefs/2026-12-01-p1-fix-rows.md`. Pins: go-fabric v0.31.0, go-ha-catalog v0.5.0,
core 2026.11.3 (the export; the clone `/home/markus/Dokumente/GitHub/core` at tags `2026.10.3` and
`2026.11.3` for the cite moves), matter.js @862ad75f, home-assistant-matter-hub @664575a,
connectedhomeip @6170af84 (clone present, read with `git show`).

Guards at HEAD `db42269`: `go test -count=1 ./...` ok (all five packages); `golangci-lint run`
0 issues (after `4aee8ae`); `make generate` leaves the tree clean; the cite check 95 core cites,
0 misses. Skipped as the brief says: the full gate, fuzz, race.

Every new test was run once against the rows before its fix (the old YAML regenerated in place,
then restored) and failed there; the failure lines are under each item.

## 1. HM-P1-state-01 [98] — `b027826`

`{attribute: MinSetpointDeadBand, const: 0, when: *auto}` in the thermostat's `initial`
(`rows/climate.yaml`, both rows through `*thermostat`); `autoDeadband` and the "closer than 2.0 °C"
refusal removed from `options.go` (`setpointBounds` keeps lo > hi, comment and cite re-pointed at
`setpoints.go:315-350 @v0.31.0`); `docs/rows.md` "How a row is chosen" rewritten.

Fact note:
- go-fabric `cluster/spec/thermostat/definition_gen.go:1982-1988 @v0.31.0` — MinSetpointDeadBand:
  conformance AUTO, constraint 0 to 12.7 °C (0..127), default 20.
- go-fabric `cluster/thermo/thermostat_server.go:178-183 @v0.31.0` — Declare's `*int8`; nil is 20;
  a negative one is refused; 0 is accepted.
- go-fabric `cluster/thermo/setpoints.go:315-350 @v0.31.0` — the limit and pair checks compare
  `cool - heat < deadband`: with 0 only cool below heat violates; lo > hi per side still refused.
- matter.js `packages/node/src/behaviors/thermostat/ThermostatServer.ts:155-160 @862ad75f` — 0..127
  accepted (above 127 reset to 20, below 0 an error); `:871-873` — the deadband applies only under
  AutoMode (`minSetpointDeadBand * 10`).
- home-assistant-matter-hub `packages/backend/src/matter/behaviors/thermostat-server.ts:87-91 @664575a`
  — `minSetpointDeadBand: 0` for heating + cooling + AutoMode ("allows heat/cool setpoints to be equal").

Tests: `TestClimateDeadbandZero` (heat_cool 21/22 → 2100/2200, 21/22.5 → 2100/2250, 21/21 →
2100/2100, heat 34 → 3400, cool 8 → 800, MinSetpointDeadBand 0, no WARN
`matter.thermostat.initial_setpoints_adjusted` in a captured `slog` default); `TestSetpointBoundsRefused`
(the three deadband cases now mappable, a new 21 > 20 case refused); `TestClimateRangeOnWrite` (heat 25
with cool 26 → 25/26; heat 27 → 27/27). Before the fix: deadband 20, 21/22 → 2100/2300, heat 34 →
3300, the WARN logged.

## 2. HM-P1-row-100 — `70768c3`

`bar: {scale: 1000}`, `cbar: {scale: 10}` (`rows/sensor.yaml`).

Fact note:
- core `homeassistant/util/unit_conversion.py:587-604 @2026.11.3` — PressureConverter, units per Pa:
  mPa 1000, Pa 1, hPa 1/100, kPa 1/1000, bar 1/100000, cbar 1/1000, mbar 1/100, inHg via
  `_IN_TO_M`·1000·g·ρHg, inH₂O 1/`_INH2O_TO_PA`, psi 1/6894.757, mmHg via `_MM_TO_M`, atm 1/101325;
  constants `:41,45,83-85`.
- matter.js `packages/model/src/standard/resources/pressure-measurement.resource.ts:24-27 @862ad75f`
  — MeasuredValue = 10 × kPa = hPa (the row's own cite).
- go-ha-catalog `data/sensor.json:579-592 @v0.5.0` — the twelve pressure units.

Tests: `TestSensorPressureUnits` — every catalog unit, a reading per unit, expected hPa from core's
factors (±1 for the rows' rounded constants). Before: `1.5 bar` read 15000.

## 3–6. HM-P1-row-101 [98], -row-102, -cmd-103, -cmd-109 — `e54828e`

`rows/climate.yaml` (thermostat cluster, shared by both rows):
- State: `temperature` lines `state_in: [heat, heat_cool]` / `[cool, heat_cool]`; the
  `target_temp_low/high` lines `state_in: [heat_cool]`, later in the list, so the range wins where it
  is a number and `temperature` serves an entity without it (row-101 state side, row-102).
- Setpoint writes: heating `if not_in [Auto, Cool]`, cooling `if in [Cool]` (cmd-103, the change
  gates mirrored).
- Auto without RANGE: two `change` lines, `writes: true`, `if Auto`, `when: {features: {none:
  [TARGET_TEMPERATURE_RANGE]}}`, method `temperature`; the heating one `unless: [OccupiedCoolingSetpoint]`,
  so a change that moved both (companion pushed, or SetpointRaiseLower Both) sends the cooling value
  once. Auto with RANGE: the existing `temperature_range` line, now `when: {features: {any:
  [TARGET_TEMPERATURE_RANGE]}}`.
- SystemMode: one write line per enum value, `if` the value and `when: {extra: {modes: {any:
  [<hvac mode>]}}}`; a last line `if not_in` the six with the shared enum, whose payload never
  renders, keeps EmergencyHeat & co. refused (cmd-109).

Fact note:
- core `climate/entity.py:219-239 @2026.11.3` — `temperature` stated with TARGET_TEMPERATURE,
  `target_temp_high/low` with TARGET_TEMPERATURE_RANGE, per feature, not per hvac mode.
- core `climate/services.py:90-106 @2026.11.3` — set_temperature refuses `temperature` without
  TARGET_TEMPERATURE and `target_temp_low` without TARGET_TEMPERATURE_RANGE.
- core `climate/services.py:86-163 @2026.11.3` — `temperature` is the single target of the current
  mode (no mode argument picks heating vs cooling).
- core `climate/entity.py:448-466,500-503 @2026.11.3` — set_hvac_mode raises for an hvac mode not in
  `hvac_modes`.
- go-fabric `cluster/thermo/thermostat_server.go:1165-1184,1737-1752` and `setpoints.go:180-197`
  (the row's existing cites @v0.27.0, not re-read at v0.31.0) — a setpoint write notifies the moved
  companion too; the measured behaviour at v0.31.0 is in the tests below.

Tests: `TestClimateHeatCoolWithoutRange` (features TARGET_TEMPERATURE|TURN_ON|TURN_OFF: Auto with
2200/2200; heating 23 → `temperature 23` once; heating 21 → `21`; cooling 20.5 → `20.5`; RaiseLower
Heat +1 → `23`; Both −1 → `22`); `TestClimateRangeOnlyInHeatCool` (heat 21 with low 18 → 2100; cool
24 with high 25 → 2400; heat_cool → 1800/2500); `TestClimateWriteOfTheOtherMode` (cool: heating
write → nothing, cooling write → `23`; heat: the reverse); `TestClimateSystemModeOfTheEntity` (modes
heat, cool: Off, Auto, Dry, FanOnly, EmergencyHeat → CONSTRAINT_ERROR; Heat → `mode heat`).
`heatCoolClimate` now states TARGET_TEMPERATURE and TARGET_TEMPERATURE_RANGE. Before: 2000/2600
defaults in heat_cool, heat with low 18 → 1800, Off/Dry/FanOnly admitted and `mode off` sent.

## 7. HM-P1-cmd-104/105 [99] — `a8b5c53`

`rows/fan.yaml`: per Low/Medium/High a `preset_mode` line `when: {extra: {preset_modes: {any:
[<name>]}}}` and a `percentage` 33/66/100 line `when: {features: {any: [SET_SPEED]}, extra:
{preset_modes: {none: [<name>]}}}`; Auto only as the preset `auto`; neither → the write veto refuses
(CONSTRAINT_ERROR). Caveat reworded: "only the preset modes named low, medium, high or auto map to
FanMode; the others are not mapped".

Fact note:
- connectedhomeip `src/app/clusters/fan-control-server/FanControlCluster.cpp:84-110 @6170af84` —
  ApplyFanModeSideEffects: Off 0, Low 33, Medium 66, High 100, Auto null.
- core `fan/entity.py:115-117,126-136 @2026.11.3` — set_preset_mode validates; a preset not in
  `preset_modes` raises NotValidPresetModeError.
- core `fan/services.py:70-79 @2026.11.3` — set_percentage requires SET_SPEED.

Tests: `TestFanModeEveryValueAnswered` — the guard: six combinations (SET_SPEED on/off × presets none
/ auto,sleep / low,medium,high), every FanMode of the declared FanModeSequence (Auto with the preset
auto), the held FanMode moved off the target first (a write of the held value reaches no veto):
either the expected command or CONSTRAINT_ERROR, never success without a command. Before:
CONSTRAINT_ERROR on a speed-only fan, `preset_mode low` with presets auto,sleep.

## 8. HM-P1-cmd-107 — `05edbc5`

`rows/media_player.yaml` video_player: Play/Pause/Stop each `when: {features: {any: [<F>]}}` plus a
`refuse: FAILURE` line `when: {features: {none: [<F>]}}`; SendKey per key group (Power: all TURN_ON,
TURN_OFF; VolumeUp/Down: any VOLUME_SET, VOLUME_STEP; Mute: VOLUME_MUTE), each with refuse lines on
the negated features; `otherwise: {Status: StatusUnsupportedKey}` for any other key.

Fact note:
- core `media_player/services.py:108-149 @2026.11.3` — toggle needs TURN_OFF|TURN_ON, volume_up/down
  VOLUME_SET or VOLUME_STEP, media_play PLAY, media_pause PAUSE, media_stop STOP.
- core `media_player/services.py:183-197 @2026.11.3` — volume_mute needs VOLUME_MUTE.
- go-ha2fabric `internal/adapt/command.go:287-308 @4144aba` (call site, evidence only) — Power is
  `toggle`, VolumeUp/Down `volume_up/down`, Mute `volume_mute`.

Tests: `TestMediaPlayerTVWithoutFeatures` (tv with PLAY only: Play → `media_play`; Pause, Stop, Power,
VolumeUp/Down, Mute → FAILURE; tv with TURN_ON, VOLUME_STEP, VOLUME_MUTE: VolumeDown and Mute out,
Power FAILURE, Select UnsupportedKey). Before: Pause → success.

## 9. HM-P1-cmd-108 — `05edbc5`

Decided differently from the brief: rows split instead of handlers `when: VOLUME_SET`.
`media_player/speaker` and `speaker_mute` now require VOLUME_SET (LevelControl stays the server's,
change → `volume_level`); new `speaker_fixed_volume` (TURN_ON, TURN_OFF) and
`speaker_mute_fixed_volume` (VOLUME_MUTE) serve a LevelControl that shows `volume_level` and refuses
all eight commands (`refuse: FAILURE`). Why: under the coordinator's decision-100 generator a handler
gated on VOLUME_SET installs on VOLUME_SET speakers too, so MoveToLevel/Move/Step/Stop would leave
go-fabric's server and Move/Step (today run by the server, caught by the change hook) would need
volume_up/down methods the consumer lacks; the split keeps today's VOLUME_SET path unchanged and
refuses without depending on either generator.

Fact note:
- matter.js `packages/model/src/standard/elements/speaker.element.ts:18-19 @862ad75f` — OnOff and
  LevelControl mandatory.
- home-assistant-matter-hub `packages/backend/src/matter/endpoints/legacy/media-player/index.ts:56-71
  @664575a` — the hub adds LevelControl only with VOLUME_SET (it diverges from the mandatory cluster;
  go-fabric's Speaker keeps it, so a refusing one).
- core `media_player/services.py:168-182 @2026.11.3` — volume_set needs VOLUME_SET.
- go-fabric `cluster/spec/levelcontrol/definition_gen.go:50-57 @v0.31.0` — the eight commands
  (MoveToClosestFrequency only with FQ).

Tests: `TestMediaPlayerSpeakerFixedVolume` (TURN_ON|TURN_OFF and VOLUME_MUTE: MoveToLevel,
MoveToLevelWithOnOff, Step, Move → FAILURE, CurrentLevel stays 127, no command;
`bindsEveryCommand` holds the new cluster); `TestMediaPlayerPredicates` (+4 row cases). Before:
MoveToLevel success, level moved.

## 10. HM-P1-state-03 — `8f69cd7`

`rows/lock.yaml`: `unknown: null, locking: null, unlocking: null, opening: null` in the LockState
enum. The generated apply sets the patch's LockState nil and `rowPortsDoorLockApply` stores it;
`rowports.go` unchanged.

Fact note:
- core `lock/const.py:27-36 @2026.11.3` — LockState: jammed, opening, locking, open, unlocking,
  locked, unlocked.
- go-fabric `cluster/lock/doorlock_server.go:672-692 @v0.31.0` — sourceAdapter: NotFullyLocked while
  jammed, null while `IsLocked` is not observed.

Tests: `TestLockStateNotKnown` (locked → each of the four → LockState null; unlocked after). Before:
`LockState 1` after `unknown`.

## 11. HM-P1-state-11, HM-P1-row-110 — `8dee2ee`

`rows/select.yaml` caveat `when: {}`: "a state that names no option (unknown, an option not in the
list) is served as the first mode: ModeSelect's CurrentMode is not nullable" — every select is now
Partial (`TestSelect`, `TestSelectModeLimit` updated). `rows/water_heater.yaml` caveat: "the
operation modes on, eco, electric, performance, high_demand, heat_pump and gas are all SystemMode
Heat; another operation mode (an integration's own) leaves SystemMode at its last value; …".

Fact note:
- core `select/entity.py:47-54 @2026.11.3` — state is None when current_option is None or not in
  options.
- go-fabric `cluster/spec/modeselect/definition_gen.go:256-261 @v0.31.0` — CurrentMode uint8,
  mandatory, no nullable quality.
- core `water_heater/entity.py:75,87-92,121-122 @2026.11.3` — the state is `current_operation`; the
  operation list is the integration's.
- core `water_heater/const.py:57-62 @2026.11.3` and `homeassistant/const.py:299-300` — the named
  operation states and on/off.

## 12. HM-P1-cite-111, HM-P1-doc-112 — `5f6ef4a`, `db42269`

Every core `@2026.10.3` cite in `rows/*.yaml` (59), `docs/by_design.md` (11) and `events.go` (1)
re-pointed at 2026.11.3 (`CONCEPT.md`, the prose of `docs/rows.md` and the other Go comments have
none). Method: the old block read with `git show 2026.10.3:<path>` and located at `2026.11.3` by an
exact match of its stripped lines in the file or its directory's siblings (40 blocks); the 28 blocks
whose text changed (the `SERVICE_*` → `<Domain>Service.*` rewrite, the entity classes) located by
reading the new registration or method. Changes of wording where 2026.11.3 says more: camera
capabilities add two-way audio over WebRTC (`camera/entity.py:513-536`, also in `by_design.md`);
climate and water_heater min/max (doc-112) "stated in Home Assistant's configured temperature unit",
with `helpers/temperature.py:10-15,25-28` and the defaults' const lines as their own cites;
automation's `is_on` at the entity's property (`automation/entity.py:320-324`), not the module
helper the old cite named. Unchanged files kept their lines (`unit_conversion.py`, the
`services.yaml` files, `cover/const.py`, `valve/const.py`, `switchbot/cover.py`, `const.py`).

Check script: `/tmp/claude-1000/-home-markus-Dokumente-GitHub/1b8e3929-f0bc-465e-b74c-28cdedb7c615/scratchpad/cite/check_cites.py
<repo> <export>` — every core cite at 2026.11.3 in the rows, docs and Go files (`rows_gen.go`
skipped): file exists, last line ≤ file length. Final run: 95 cites, 0 misses; a probe with a
pre-move path and a past-the-end line reported both. Not in scope (as the brief): the consumer's
cites; historical files (`changelog.md` entries, `docs/reports/`, `THIRD-PARTY-NOTICES.md`'s
snapshot note).

## 13. changelog — `3d4c2c7`

`[Unreleased]`: one Fixed bullet per behaviour change of items 1–10; Changed: the select and caveat
wording, the cites.

## Decided differently or left out

- Item 3: an entity that states no `supported_features` counts as without TARGET_TEMPERATURE_RANGE
  (the table's convention for every feature predicate): its Auto setpoint change goes to
  `temperature`. The state side needs no feature gate (the range lines win only where they are a
  number).
- Item 3: the Auto-without-RANGE commands are `change` lines with `writes: true`, not write-veto
  lines: a veto line whose `if` holds but whose `when` excludes the entity counts as failed and would
  refuse a RANGE entity's Auto write.
- Item 7: no caveat for a fan with neither SET_SPEED nor a speed preset (it would make every plain
  on/off fan Partial, `TestPredicates/fan`); its Low/Medium/High are refused.
- Items 8, 9: refusals are `refuse: FAILURE` (the only status the loader knows), not INVALID_COMMAND.

## For the coordinator (merge)

- Items 6 and 7 rely on today's write-veto rule: a line whose `if` holds and whose `when` excludes
  the entity is failed → CONSTRAINT_ERROR when no other line sent. If the decision-100 change touches
  the veto, `TestClimateSystemModeOfTheEntity` and `TestFanModeEveryValueAnswered` hold it.
- Items 8, 9 do not rely on the handler-guard change: every gated handler has a refusing line for
  the negated features (guard always true), the fixed-volume LevelControl has no `when`.
- `rows_gen.go` and `docs/rows.md` regenerated at every commit; regenerate after merging the
  generator.

## Questions

1. Refusal status for a command the entity lacks (tv keys, playback, fixed-volume LevelControl):
   FAILURE now; INVALID_COMMAND (decision 100's wording) needs `rowfile.Refusals` to know it.
2. Every select is Partial now (item 11's caveat `when: {}`). Keep, or document the first-mode
   fallback in `docs/rows.md` only?
3. A plain on/off fan advertises FanModeSequence OffLowMedHigh and refuses Low/Medium/High: a caveat
   (Partial), or a sequence OffHigh with High → payload_on (a later wave)?
4. New row ids `media_player/speaker_fixed_volume` and `speaker_mute_fixed_volume`: a consumer that
   keys on the row id sees them for speakers without VOLUME_SET.

## Coordinator at merge

- The `refuse` lines added for HM-P1-cmd-107/-108 answer `INVALID_COMMAND` (decision 100: a command the entity
  cannot take), not `FAILURE`: `rowfile.Refusals` gained `INVALID_COMMAND`; `FAILURE` stays for a value the
  entity cannot carry out (the cover's positions).
- The select caveat (`when: {}`) became a row comment: a caveat makes every select Partial for a state, not for
  what the entity is (HM-P1-state-11); the select tests are back to Mappable.
