# Phase-2 fix wave (rows): second Opus read

Diff `fc5b2d7..a223a33 -- rows/ docs/by_design.md`; fact note `notes/review/2026-11-28/phase-2-fix-rows.md`.
Pins: go-fabric v0.31.0 (GF), go-ha-catalog v0.5.0, core 2026.11.3 (HA, paths below `homeassistant/`), hub @664575a (paths below `packages/backend/src/`).
Result: 32 lines read, 31 ok, 1 fix (wording).

## rows/light.yaml

| Line | Verdict | Reference | Note |
| --- | --- | --- | --- |
| extended_color `&light_ct_mireds` (anchor only) | ok | HA components/mqtt/light/schema_json.py:220-228 | Content unchanged; color_temp is read in mireds or kelvin per `color_temp_kelvin`. |
| extended_color `&light_ct_kelvin` (anchor only) | ok | same | Content unchanged. |
| extended_color `&light_ct_cmd_mireds`, `&light_ct_cmd_kelvin` (anchors only) | ok | HA mqtt/light/schema_json.py:468-478 | Content unchanged; the JSON light's command `color_temp` is kelvin or mireds by `color_temp_kelvin`. |
| rgb `verdict` (added clause on colour temperature) | **fix (wording)** | HA components/light/helper.py:239-262; go-ha2fabric internal/adapt/command.go:319-337 | The emulation is light.turn_on's: true where the command goes through a service call (go-ha2fabric turns `color_temp` into `color_temp_kelvin`). A go-*2mqtt daemon's own MQTT JSON light gets `color_temp` directly and HA does not convert it. Proposal: "...a colour temperature reaches it as color_temp; through light.turn_on (go-ha2fabric) Home Assistant turns it into a colour where the light has no color_temp mode (rgbww from its white channels, else through hue and saturation); a go-*2mqtt daemon receives color_temp itself". |
| rgb cite helper.py:239-262,265-286 | ok | HA components/light/helper.py:239-262,265-286 | rgbww uses `color_temperature_to_rgbww` with the light's kelvin limits; otherwise, if colour is supported, `color_temperature_to_hs`; then hs becomes rgb, rgbw, rgbww or xy. Exact. |
| rgb cite services.py:49 | ok | HA components/light/services.py:49 | `params = process_turn_on_params(...)` in the turn_on handler. |
| rgb cite hub color-control-server.ts:428-465 | ok | hub matter/behaviors/color-control-server.ts:428-465 | Mireds go to kelvin and then `config.setTemperature`; there is no check of colour modes. |
| rgb cite hub light-color-control-server.ts:52-55 | ok | hub matter/endpoints/legacy/light/behaviors/light-color-control-server.ts:52-57 | `light.turn_on {color_temp_kelvin}`; the data object closes at :57, so the range could be :52-57 (cosmetic, optional). |
| rgb attributes `*light_ct_mireds`, `*light_ct_kelvin` | ok | HA mqtt/light/schema_json.py:220-228 | color_temp is read only in color_mode color_temp, which a light can report only where it supports that mode (HA light/entity.py:300-319). |
| rgb ColorMode enum `color_temp: ColorModeColorTemperatureMireds` | ok | same | Same mapping as extended_color. |
| rgb EnhancedColorMode line (new) | ok | matter.js color-control (as extended_color :46-57) | Mirrors the extended_color line without hs/xy, which is correct because the rgb row never sees them. |
| rgb commands comment + `*light_ct_cmd_mireds`, `*light_ct_cmd_kelvin` | ok | HA light/helper.py:239-262 | Behaviour holds (test MoveToColorTemperature 370 gives 370 / 2703). Side note: an rgb-only light has no CT limits from HA (light/entity.py:199-207 states them only with COLOR_TEMP), so the 0..0 limits of B1 hit every rgb-only light that comes through go-ha2fabric. B1's `absent` closes this. |

## rows/climate.yaml

| Line | Verdict | Reference | Note |
| --- | --- | --- | --- |
| comment "A thermostat of one family ... (HM-P2-state-03)" | ok | HA components/climate/entity.py:219-224 | `temperature` is stated with TARGET_TEMPERATURE and has no hvac-mode condition. |
| `OccupiedHeatingSetpoint from state.temperature, when modes any [heat] none [cool, heat_cool]` | ok | same | Has no state_in, so off, dry and fan_only read it too. The `when` matches the HeatingOnly ControlSequence predicate, so it is placed only with Heating. |
| `OccupiedCoolingSetpoint from state.temperature, when modes any [cool] none [heat, heat_cool]` | ok | same | Symmetric; agrees with the cool-only write line (`none: [heat, heat_cool]`). |
| comment "A setpoint change ... (HM-P2-cmd-51)" | ok | GF cluster/thermo/thermostat_server.go:1152-1156,1172-1183,1384-1397 | The veto runs, then writeSetpoint asserts the limits (:1394) and its error returns before `NotifyFrom` (:1173-1183), so a refused write notifies no change line. Consequence (acceptable): a write of the held value returns no change (:1384-1386) and sends nothing. |
| `change: [OccupiedHeatingSetpoint] writes: true, not_in [Auto, Cool]` (anchor `&setpoint` moved) | ok | same | Payload unchanged. |
| `change: [OccupiedCoolingSetpoint] writes: true, in [Cool]` (anchor `&coolpoint` moved) | ok | same | Payload unchanged. |

## rows/water_heater.yaml

| Line | Verdict | Reference | Note |
| --- | --- | --- | --- |
| comment + `write: [SystemMode] not_in [Off, Heat]`, enum payload that never renders | ok | (no reference; the row's own Off/Heat line, as climate's last SystemMode line) | Its `if` excludes Off and Heat, so the enum never matches and the write is refused. |
| `change: [OccupiedHeatingSetpoint] writes: true` (write line dropped) | ok | GF thermostat_server.go:1152-1183 | Same as climate cmd-51. |

## rows/fan.yaml

| Line | Verdict | Reference | Note |
| --- | --- | --- | --- |
| cite resolveFanMode :649-682 | ok | GF cluster/fan/fancontrol_server.go:649-682 | On becomes High; Smart becomes Auto where `supports(Auto)`, else High; a mode not offered is CONSTRAINT_ERROR. Exact. |
| cite RockSetting :762-773 | ok | GF fancontrol_server.go:762-773 | `rock&^RockSupport != 0` gives CONSTRAINT_ERROR (:769-771). |
| cite defaults_ports.go:64-68 | ok | GF device/defaults_ports.go:64-68 | No StateSource means notServed. |
| comment "The deprecated On is High, Smart is Auto ..." | ok | GF fancontrol_server.go:666-673 | The row's "has the preset auto" matches the kit's "sequence offers Auto", because the sequence carries Auto exactly when `preset_modes` contains auto (row initial lines, `*autop`). |
| three High lines `in: [FanModeHigh, FanModeOn]` | ok | GF :666-667 | On equals High. Where no High line applies the write is refused. The kit offers High in every sequence, so that refusal is pre-existing and unchanged. |
| preset High payload `const: high` (was `*preset`) | ok | — | Needed because `*preset` has no On key. |
| Auto line `in: [FanModeAuto, FanModeSmart]`, `const: auto` | ok | GF :668-672 | |
| three Smart lines (preset high ∖ auto; SET_SPEED ∖ high, auto; one speed ∖ low, medium, high, auto) | ok | GF :668-672 | They are exactly the three High lines restricted to `none: [auto]`, which is the kit's "High otherwise". |
| RockSetting comment + `in: ["1"]` + `not_in: ["0","1"]` refusal | ok | GF :769-771 | RockSupport is the constant LeftRight (bit 0 = 1). Any other bit is refused with 0x87 (CONSTRAINT_ERROR), as the kit does. |

## docs/by_design.md "Crossed colour-temperature limits are put in order"

| Line | Verdict | Reference | Note |
| --- | --- | --- | --- |
| paragraph | ok | HA mqtt/light/schema_json.py:113-114 (`max_kelvin`, `min_kelvin` cv.positive_int; :111-112 the mireds likewise), :163-171 (no ordering); HA light/entity.py:199-207; hub color-control-server.ts:167-180 (Math.min/Math.max incl. `currentKelvin`); go-hamapping snapshot.go:57-78 `orderPairs` | Every statement holds. The ordering is per pair (kelvin with kelvin, mireds with mireds). The paragraph claims nothing more. After B1, one stated limit that crosses the default of the other (e.g. only `min_kelvin: 7000`) stays crossed, as it does in HA. That is an edge case for the register, not a text fix. |

## B1: colour-temperature limits when the description states none

Facts:
- HA components/light/const.py:98-99: `DEFAULT_MIN_KELVIN = 2000  # 500 mireds`, `DEFAULT_MAX_KELVIN = 6535  # 153 mireds`.
- HA components/light/entity.py:87-88: `_attr_max_color_temp_kelvin = DEFAULT_MAX_KELVIN`, `_attr_min_color_temp_kelvin = DEFAULT_MIN_KELVIN` (class defaults of every light).
- HA components/mqtt/light/schema_json.py:163-171: min kelvin = from `max_mireds`, else `min_kelvin`, else DEFAULT_MIN_KELVIN; max kelvin = from `min_mireds`, else `max_kelvin`, else DEFAULT_MAX_KELVIN. The order of precedence is mireds, then kelvin, then the default, per limit independently. The catalog gives `default: null` for all four (go-ha-catalog data/mqtt.json:4317-4340), so the default comes from core, not the catalog.
- HA light/entity.py:199-207: the limits are capability attributes only with COLOR_TEMP in the supported modes, so an rgb/rgbw/rgbww-only light states none, while its emulation uses the class defaults (helper.py:244-256 passes `light.min/max_color_temp_kelvin`).
- Hub: color-control-server.ts:167-170 falls back to 1500 K / 8000 K when unstated (mireds 125..667 via :188-193). The initial default in initialize() (:76-79) is 147..500 mireds, and update() narrows it later. The hub's defaults are its own and are not core's; the row follows core (a by_design candidate: "the hub widens to 1500–8000 K").
- docs/rows.md:111-117 + internal/rowfile/rowfile.go:791-797: `absent` only on an attribute mapping `from: extra.<key>` without `catalog`, and it requires `units` containing `absent.unit`. rowfile.go:770-772: `units` cannot be combined with offset/scale/add, so the scale moves into `units`. value.go:295-300,308-346: the stated value converts in `unitOf` (entity unit, else `default_unit`), the absent value in its own unit; `func: reciprocal` runs before the unit's scale. rows_gen.go:2970-2981: a later initial line overwrites an earlier one.
- Conclusion: put `absent` on the two kelvin lines only. If the mireds lines carried an `absent`, it would overwrite a stated `min_kelvin`/`max_kelvin`. With absent on the kelvin lines and none on the mireds lines, the row reproduces core's precedence (mireds > kelvin > default). Both limits come out as 1e6/6535 = 153.02 → 153 and 1e6/2000 = 500. The rgb-only and color_temperature rows share the anchor, so they get the fix too.

Proposed YAML (rows/light.yaml:40-44):

```yaml
        initial: &light_ct_initial
          - {attribute: ColorTempPhysicalMinMireds, from: extra.max_kelvin, func: reciprocal, absent: {value: 6535, unit: "K"}, default_unit: "K", units: &kelvin {"K": {scale: 1000000}}}
          - {attribute: ColorTempPhysicalMaxMireds, from: extra.min_kelvin, func: reciprocal, absent: {value: 2000, unit: "K"}, default_unit: "K", units: *kelvin}
          - {attribute: ColorTempPhysicalMinMireds, from: extra.min_mireds}
          - {attribute: ColorTempPhysicalMaxMireds, from: extra.max_mireds}
```

Row-level cites to add: `"home-assistant/core homeassistant/components/light/const.py:98-99 @2026.11.3 (DEFAULT_MIN_KELVIN 2000, DEFAULT_MAX_KELVIN 6535: the absent values)"`, `"home-assistant/core homeassistant/components/mqtt/light/schema_json.py:163-171 @2026.11.3 (a limit from mireds, else kelvin, else the default)"`, `home-assistant/core homeassistant/components/light/entity.py:87-88,199-207 @2026.11.3 (class defaults; limits stated only with color_temp)`.
Caveat: `unit: "K"` relies on a light having no `Desc().Unit`. The MQTT light schema has no unit_of_measurement, so the line converts with `default_unit`. Test: an entity with no limits gives 153..500, and a CT reading of 300 is served as 300.

## B2: a heat+cool climate in hvac mode off (also dry, fan_only)

Facts:
- HA components/climate/entity.py:219-224: `temperature` is stated with TARGET_TEMPERATURE in every hvac mode, off included. :227-239 states the range per feature.
- rows/climate.yaml write side: in Off, Dry and FanOnly a heating-setpoint change goes to `temperature` (`not_in: [SystemModeAuto, SystemModeCool]`), and the cooling setpoint is held. The read side reads `temperature` into the heating setpoint only in heat/heat_cool (line `state_in: [heat, heat_cool]`), so in off/dry/fan_only the heating setpoint is stale while writes go to the value it should show.
- Hub climate-thermostat-server.ts:321-336 (`isTemperatureRangeActive` only in heat_cool/auto with the feature), :347-362 (outside range mode, heating and cooling both read `temperature`, falling back to target_temperature, then target_temp_low/high); thermostat-server.ts:382-394,515-543 (applied in every SystemMode; in Off nudged by 0.01 °C).
- Proposal, consistent with the write side and the one-family lines: the heating setpoint reads `temperature` in every mode outside cool, where the write side sends it. The cooling setpoint stays held outside cool/heat_cool. This mirrors the row's comment "the other mode's setpoint is held by the server". The hub also sets cooling, but that would show a cooling value no write reaches. In heat_cool the later `target_temp_low` line still wins where the range is a number. In off, a range thermostat that states no `temperature` reads no number and keeps the held value.

Proposed YAML (replace rows/climate.yaml:108):

```yaml
          - {attribute: OccupiedHeatingSetpoint, from: state.temperature, state_in: [heat, heat_cool, "off", dry, fan_only], when: *heat, default_unit: "°C", units: *centi}
```

The one-family heating line (:109) stays; on a heat-only thermostat both lines give the same value. Cite: the existing `climate/entity.py:219-239` row cite covers it. Optionally add `home-assistant-matter-hub packages/backend/src/matter/endpoints/legacy/climate/behaviors/climate-thermostat-server.ts:321-336,347-362 @664575a (outside the range mode both setpoints read temperature)`. Test: heat+cool, heat 21 → off with temperature 19 gives heating 1900, cooling held.
