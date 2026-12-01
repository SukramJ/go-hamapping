# Phase 2, unit X2 — hostile controller

Scope: a commissioned controller (decision 90) driving writes and invokes through go-fabric's `fabrictest`
against built plans of every row with a command or writable attribute (light ×4, climate with and without
TARGET_TEMPERATURE_RANGE in heat/cool/heat_cool/off, water_heater, fan ×3 feature sets, cover ×4 feature
sets, media_player tv and speaker, vacuum, select), and the `model.Command` the consumer's `OnChange` receives.
HEAD `c330cd8` (`review/p2`). Pins as the common brief: go-fabric v0.31.0, core 2026.11.3, go-ha2fabric
`origin/main` (archive). Read: `CLAUDE.md`; README "Phases", "Phase 2 units", "Aspects", "Method per phase",
"Finding IDs"; `phase-0-register.md`, `phase-1-register.md`, `threat-model.md` §§ actors, surfaces 2–3,
findings; `binding.go:270-494`; `plan.go:688-733`; `options.go:61-91,195-278`; `rowports.go:30-108`;
`ports.go:50-135`; the generated handler, `OnWrite` and `watch` shapes in `rows_gen.go`; the command lines of
`rows/{light,climate,fan,cover,media_player,water_heater,vacuum,valve,lock,switch}.yaml`; go-fabric
`contract/change.go:17-37`, `cluster/thermo/thermostat_server.go:1140-1170`, `cluster/fan/fancontrol_server.go:645-682`,
`device/defaults_ports.go:64-86`, `cluster/lock/doorlock_server.go:985-1020`; core
`components/climate/services.py:105-156`, `components/water_heater/services.py:30-70`; go-ha2fabric
`internal/adapt/command.go:93-230`.

Every probe below lives in the scratch copy
`/tmp/claude-1000/-home-markus-Dokumente-GitHub/9559ee4e-e0d0-4e10-9ae4-809a9aca2425/scratchpad/p2-X2/repo/`
(files `x2_*_test.go`), run as `go test -count=1 -run <Test> -v .`; the sweep log is
`/tmp/claude-1000/-home-markus-Dokumente-GitHub/9559ee4e-e0d0-4e10-9ae4-809a9aca2425/scratchpad/p2-X2/sweep.log`.

## Findings

| ID | Sev | file:line | Claim | Reference line | M/I | Proposed fix |
| --- | --- | --- | --- | --- | --- | --- |
| HM-P2-cmd-50 | high | `rows/light.yaml:24-34` (OnOff `change` line, LevelControl `change` line with `state: {const: "ON"}`); `binding.go:278-283` (`changed`: OriginCommand only); generated `rows_gen.go:2871` | A "with On/Off" level command that ends at the minimum — MoveToLevelWithOnOff 0 or 1, StepWithOnOff down, MoveWithOnOff down — switches the served light off, but Home Assistant gets only `{"brightness":1,"state":"ON"}`: the light stays on at the lowest brightness while the controller shows it off. go-fabric reports the coupled switch-off with origin `host set` (raw change log: `0x0006 [0] origin host set` after `0x0008 [0] origin command`), so the OnOff hook never fires, and the level line's constant `state: ON` turns it back on. Every dimmable/colour light row; a slider to 0 % in a normal controller sends these | go-fabric `contract/change.go:33-34` @v0.31.0 ("OriginCommand: a command the server ran, and what the server does on its own after one") | M (`TestX2LightOffKeepsOff`, `TestX2CoupledOff`) | Upstream: go-fabric reports the coupled OnOff change as OriginCommand (issue). Here, independent of it: the LevelControl line's `state` reads OnOff from the endpoint (OFF when the server holds off) instead of the constant, or the OnOff hook also takes a non-Apply HostSet change; red test: each of the three commands to the minimum hands out OFF |
| HM-P2-cmd-51 | medium | — | held: `held/phase-2-X2-held.md` | — | M | — |
| HM-P2-cmd-52 | high | `rows/light.yaml:99-136` (row `light/rgb`: ColorTemperature feature served, commands only for XY and HS) | MoveToColorTemperature (any mireds) on an RGB light is answered success, the server switches ColorMode to ColorTemperatureMireds and stores the mireds, and nothing reaches Home Assistant (no command, no discard). ExtendedColorLight makes CT mandatory, so every Home Assistant light with rgb/rgbw/rgbww and no hs/xy offers a white-temperature control that does nothing; the verdict's reason does not name it | `light.yaml:104` (verdict text); decision 100 (no silent success) | M (`TestX2RGBLightColorTemperature`: `ok cmds=[] disc=0`, server ColorMode 2, mireds 370) | A `change: [ColorTemperatureMireds]` line on the rgb row with a derive from the colour temperature to r, g, b (as `rgb_from_xy`), or a refusal handle; name it in the verdict either way |
| HM-P2-cmd-53 | low | `plan.go:719-722` (Close doc); `binding.go:308-322`; every `change` line | The carried change-hook item, measured: a command a `change` line delivers is answered success when no `OnChange` is set (the window between `Build` and `OnChange`) and after `Close` — light Off and MoveToLevel: `ok cmds=[] disc=0`, the server holds the new state. `Close`'s doc says "a command after Close reaches no one and is refused"; that holds for `handle` and `write` lines only | `plan.go:719-722` | M (`TestX2ChangeHookWithoutOnChange`, `TestX2ChangeHookAfterClose`) | Doc: say the change lines cannot refuse. Behaviour, if wanted: install the light/thermostat/fan change commands as handles that refuse when `deliver` has no function (the hook still delivers after the fact) |
| HM-P2-cmd-54 | low | `rows/water_heater.yaml:49-52` | SystemMode EmergencyHeat, FanOnly, Dry or Sleep on a water heater is answered success, stored (server SystemMode 8 after Dry) and handed out nowhere: the row's only SystemMode write line names Off and Heat and has no catch-all, unlike the climate rows' `not_in` line (`rows/climate.yaml`, the line HM-P0-cmd-20's fix relies on). The phase-0 guard `TestUndeliverableWriteIsRefused` covers only climate | phase-0 register HM-P0-cmd-20 | M (`TestX2WaterHeaterSystemModeUnnamed`) | A `not_in: [SystemModeOff, SystemModeHeat]` write line whose payload never renders (refused CONSTRAINT_ERROR), and the guard over every thermostat row |
| HM-P2-cmd-55 | low | `rows/fan.yaml:31` (FanControl without a StateSource) → go-fabric `device/defaults_ports.go:64-68` falls back to the generated server | The fan is served by go-fabric's generated FanControl server, not the kit's (`cluster/fan`), so the kit's write rules do not run: FanMode Smart (6) is stored raw and answered success with no command (the kit maps it to Auto/High, `fancontrol_server.go:660-682`); RockSetting Round or UpDown with RockSupport LeftRight is accepted and handed out as `oscillate_on` (the kit refuses bits outside RockSupport). FanMode On (4) stays On on the server while the row sends `payload_on` | go-fabric `cluster/fan/fancontrol_server.go:648-682` @v0.31.0 | M (`TestX2FanModeSmart`: server FanMode 6; `TestX2RockOutsideSupport`: `ok cmds=[oscillation=oscillate_on]`) | Refuse in the rows: a FanMode Smart write line (CONSTRAINT_ERROR, or the kit's mapping to auto/high), a RockSetting line refusing values outside `RockRockLeftRight\|0`; or serve the kit's server through a row port |
| HM-P2-data-56 | note | `options.go:84-91` (`clean`), `:236-248` (`modeLabels`) | Wire side of HM-P0-pre-70: ModeSelect labels and Description keep U+2028/U+2029, the bidi controls and zero-width characters (measured: `"safe INFO forged"`, `"‮evil"`, `"a​b"`, `"Prog ram‮"` reach the controller); bounded at 64 bytes, so not unbounded. A label of only format characters (21 × U+202E) is not treated as "nothing printable" and is not replaced by "Option n" | `phase-0-premerge.md` pre-70 | M (`TestX2LabelFormatChars`) | Drop `unicode.Cf`, Zl and Zp in `clean`, or accept with a line in `docs/by_design.md` |
| HM-P2-cmd-57 | note | `binding.go:369-378` (`render`, `continue` on a field that does not convert) | A JSON command sends the fields that converted and silently drops one that did not: a level line whose `brightness` fails becomes `{"state":"ON"}` (on at the old brightness), reported as delivered. No controller value measured that fails (every field is a go-fabric-typed integer in range); reachable through entity data (`extra.brightness_scale`), X1's side | — | I | Treat a failed `field` value as a failed render (drop the command, refuse), keeping `continue` for absent optional entity values only |
| HM-P2-cmd-58 | note | thermostat `change` lines 9–11 (`rows/climate.yaml:165-181`) | SetpointRaiseLower moves the hidden mode's setpoint and its companion as go-fabric orders them, and Home Assistant gets the visible one: in Heat, `Cool −12.8 °C` hands out `temperature 17.2` (the heating setpoint dragged down by a cooling setpoint Home Assistant never sees); in Cool, `Both −0.1 °C` is success with no command (cooling unmoved), `Both −12.8 °C` hands out 19.8 instead of 8.2. Consistent with the server's state each time; whether go-fabric's Both order (cooling bounded by the old heating setpoint) is matter.js's is an upstream question | go-fabric `cluster/thermo` (not read to the line) | M (outcome, sweep log), I (cause) | Upstream question to go-fabric with the sweep lines; no change here |

Counts: high 2, medium 1 (held), low 3, note 3 (9). Held: 1.

## Holds (checked, no finding)

- No controller string or list reaches `render`: the rows use 19 command fields, all go-fabric-typed integers or
  enums (`grep -ho 'field: [A-Za-z]*' rows/*.yaml`); keys are row constants. Select sends the entity's own option
  by index (`options.go:220-228`). No payload carries controller text, so quote/backslash/U+2028 key injection has
  no entry.
- Enum and range edges are refused by go-fabric before any delivery (CONSTRAINT_ERROR, no command): SystemMode 2,
  5–255 where not listed; FanMode 7, 8; PercentSetting 101, 255; RockSetting 8, 255; AirflowDirection 2;
  LiftPercent100ths 10001, 65535; level 255; mireds 65280; ColorX 65535; hue/saturation 255; SetpointRaiseLower
  mode 3. Off-feature attributes answer UNSUPPORTED_ATTRIBUTE (0x86), off-feature commands UNSUPPORTED_COMMAND
  (0x81), a light without colour 0xC3.
- Decision-100 refusals as stated: cover open/close-only intermediate positions FAILURE (row `refuse`), StopMotion
  without STOP INVALID_COMMAND, tv mute key without VOLUME_MUTE INVALID_COMMAND, other keys `UnsupportedKey` in the
  response, vacuum mode 2/255 `UnsupportedMode` in the response, ModeSelect mode out of range INVALID_COMMAND.
- Colour-mode switches (hs/xy/ct → each other, hue-only, saturation-only) each hand out exactly one command; a 2 s
  MoveToLevel transition and a Move at rate 254 each hand out one command (no flood).
- Refusal text (`binding.go:330-360`, `options.go:222`) carries the consumer's key and the row id only and is not
  sent (go-fabric `contract/status.go:28-29`, threat model surface 2).
- Ports: the WebRTC and stream ports are the consumer's objects copied into the declaration (`ports.go:103-135`);
  no module code on the controller's path, bounds as HM-P0-bound-21. The lock port emits the row's constant
  payload; an undelivered lock command is an error (FAILURE), as HM-P0-cmd-20's fix.

## Probes

All in the scratch copy named above. Failing output (abridged, `go test -count=1 -run … -v .`):

```
x2_light_probe_test.go: MoveToLevelWithOnOff 1: [" {\"brightness\":1,\"state\":\"ON\"}"]
x2_light_probe_test.go: after: OnOff=false CurrentLevel=1
--- FAIL: TestX2LightOffKeepsOff
x2_more_test.go: light StepWithOnOff down 254: ok cmds=[={"brightness":1,"state":"ON"}] disc=0; server OnOff false
x2_more_test.go: light MoveWithOnOff down 254: ok cmds=[={"brightness":1,"state":"ON"}] disc=0; server OnOff false
x2_findings_test.go: MoveToColorTemperature on an RGB light: ok cmds=[] disc=0 SILENT; server ColorMode 2, mireds 370
x2_findings_test.go: Off with no OnChange: ok cmds=[] disc=0 SILENT, server OnOff false
x2_findings_test.go: Off after Close: ok cmds=[] disc=0 SILENT, want a refusal
x2_findings_test.go: SystemMode Dry on a water heater: ok cmds=[] disc=0 SILENT, server SystemMode 8
x2_findings_test.go: FanMode Smart: ok cmds=[] disc=0 SILENT, server holds FanMode 6; Home Assistant got nothing
x2_findings_test.go: RockSetting Round with RockSupport LeftRight: ok cmds=[oscillation=oscillate_on] disc=0, want CONSTRAINT_ERROR
x2_label_test.go: label "safe INFO forged" carries a line or bidi separator
```

The core of HM-P2-cmd-50 as a standalone red test for the fix (`rows_test.go` helpers):

```go
r := serve(t, light("brightness"))
r.apply("light", on(map[string]any{"state": "ON", "brightness": 128}))
r.invoke("light", levelcontroldef.ClusterID, levelcontroldef.CmdMoveToLevelWithOnOff,
	levelcontroldef.MoveToLevelWithOnOffRequest{Level: 1, TransitionTime: spec.ValueOf[uint16](0)})
// server: OnOff false, CurrentLevel 1; want the last command {"state":"OFF"}
```

`TestX2Sweep{Thermostat,Cover,Fan,Light,TV}` (`x2_sweep_probe_test.go`) classify every action as status /
commands / discards and flag `SILENT` (success, nothing handed out); the SILENT rows not listed above are writes
of the value the server already holds (go-fabric's veto hears changes only) or the held mode's setpoint
(by design, phase-1 pre-156).

## Not read / not done

- OnWithTimedOff: the timed switch-off did not happen within 2.5 s under `fabrictest` (clock not advanced); what
  Home Assistant gets when the off-timer fires is not measured.
- A write during `Apply` of the same attribute: the `watch` hooks read `Get()` after the notification, so an
  `Apply` landing in between routes by the new SystemMode; needs a seam to measure (X3's concurrency scope).
- Sessions left open at `Close` (WebRTC, the lock's auto-relock timer): go-fabric's and the consumer's life cycle,
  X3.
- valve, switch/plug, button, scene, script, lock beyond the existing tests: constant payloads, not swept.
- go-fabric's SetpointRaiseLower order (cmd-58) not read to the line.
