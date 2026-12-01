# Phase 2 X1 — hostile Home Assistant data

Scope: brief `2026-12-01-p2-X1.md` with the common part. HEAD `c330cd8` (branch `review/p2`). Read: `snapshot.go`,
`events.go`, `thermostat.go`, `value.go`, `options.go` whole; `plan.go` (`Map`, `verdict`, `unconvertible`,
`endpoint`, `serial`, `Build`, `owner`, `parts`, `Apply`); `binding.go:1-270`; `measure.go:55-76`; rows
`climate`, `water_heater`, `light` (colour temperature), `select`, `event`, `fan`, `lock` (slices); the fuzz harness
(`fuzz_internal_test.go`); go-fabric `cluster/spec/colorcontrol/definition_gen.go:1033,1330-1341` @v0.31.0; core
`light/entity.py`, `fan/entity.py` @2026.11.3; go-ha2fabric `internal/adapt/adapt.go`, `internal/bridge/bridge.go`
(build loop) at origin/main. Probes in the scratch copy (`p2-X1/repo/x1_test.go`,
`p2-X1/repo/x1_fuzz_internal_test.go`), every one through `Map` → `Build` → `Apply` and, where the test says so,
a fabrictest pair reading what a controller sees.

Counts: 0 high, 1 medium, 4 low, 3 notes; 0 held.

| ID | Sev. | file:line | Claim | Reference | M/I | Proposed fix |
| --- | --- | --- | --- | --- | --- | --- |
| HM-P2-bound-01 | medium | `rows/light.yaml:41-44`; `rows_gen.go:3042`; `value.go:403-415` | When a light states colour temperature limits that cross (`min_kelvin` > `max_kelvin`, or `min_mireds` > `max_mireds`), `Map` says mappable and `Build` succeeds with ColorTempPhysicalMin > Max. From then on every `Apply` fails the whole ColorControl `Set`: `atMost(atLeast(x))` returns the maximum, which is below the minimum, and go-fabric refuses it. ColorMode, hue/saturation, x/y and the colour temperature are never served, and each state update returns a `Patch.Err`. The go-ha2fabric consumer passes these values on whenever they are numbers (`adapt.go:199-200`). | go-fabric `colorcontrol/definition_gen.go:1033` @v0.31.0 (ColorTemperatureMireds "colorTempPhysicalMinMireds to colorTempPhysicalMaxMireds"); core `light/entity.py:141-179` @2026.11.3 (the limits are whatever the integration states; core does not order them) | M (X1-03, X1-03b) | Check the limits at `Map`, as `setpointBounds` does for the thermostat (`options.go:133-147`), either making the entity unmappable with a reason or dropping the ColorTemperature feature behind a caveat. Optionally `atLeast`/`atMost` could skip a hold whose bounds cross, so the rest of the patch is still served. Standing guard: the `FuzzApply` property below. |
| HM-P2-state-02 | low | `options.go:158-167`; `binding.go:224-239` | If `min_temp` or `max_temp` is present but is not a number (a string, a list, a typed nil pointer), `limit` reports it as absent and `setpointBounds` skips the check. The initial mapping also leaves the attribute unset (`Absent` is used only for a key that is missing), so go-fabric's default is used (30 °C max). With a stated or absent-default minimum above that, `Map` says mappable and `Build` is refused (climate: `min_temp` 31 with `max_temp` "warm"; water_heater: only `max_temp` "hot", because its absent minimum of 110 °F is above 30 °C). go-ha2fabric is not affected: `copyNum` passes only numbers, and its build loop drops the refused owner (`bridge.go:1228-1244`). | go-fabric `cluster/thermo/setpoints.go:315-350` @v0.31.0 (the refusal; quoted in the probe output) | M (X1-01; found by `FuzzX1MapBuilds` in 13 s) | Treat a value that is stated but not a number like an absent one (use `Absent`) in both `attrNumber` and `limit`. Alternatively, have the verdict refuse it with a reason. |
| HM-P2-state-03 | low | `rows/climate.yaml:105-108` | Carried from pre-153, now measured. On a one-family thermostat (cool-only, or heat-only) outside its mode, the setpoint does not follow `temperature`. After `cool`/24 → `off`/20 the cooling setpoint stays at 2400 (the same happens with heating for heat-only). A controller writing in Off reaches `temperature` (cmd-103, `TestClimateCoolOnlySetpointInEveryMode`), but the value it reads back is stale. | core `climate/entity.py:219-239` @2026.11.3 (`temperature` is stated in every mode) | M (X1-02) | Add a read line next to the cool-only change line: OccupiedCoolingSetpoint from `state.temperature` with `when: {extra: {modes: {none: [heat, heat_cool]}}}` and no `state_in`, and the same for heating with `none: [cool, heat_cool]`. This needs the reference read (Opus under the owner rule) before it becomes a row. |
| HM-P2-data-04 | low | `options.go:84-91` | Carried from pre-70 (data-21), now measured. `clean` lets format characters (Cf: U+202E, U+200B, U+2066/U+2069, U+FEFF) and the line and paragraph separators U+2028/U+2029 through. They reach the controller unchanged in ModeSelect labels, the ModeSelect Description and the NodeLabel (`"Test device (Kitchen‮gnp)"`). An option made only of such characters is not "nothing printable", so it is not replaced by "Option n". | `options.go:65-70` (the doc promises a label that "prints as one line") | M (X1-04) | Drop `unicode.Cf`, Zl and Zp in `clean`, keeping U+200D (ZWJ) if emoji labels should survive. Extend the `FuzzCut` property to "no rune of Cc, Cf, Zl, Zp". |
| HM-P2-conc-05 | low | `events.go:54` | The event baseline only checks whether the value equals the last one. If a state with an earlier timestamp is delivered again (a resync or reconnect that replays an older state, followed by the current one), that counts as two new presses: T1, T2, T1, T2 emits 3 presses where 1 is expected. | `rows/event.yaml` header (a *new* timestamp is a press); core `event/entity.py:135-142` @2026.11.3 | M (X1-05) | Fire only when the new timestamp is later than the baseline, parsed as RFC 3339, and keep the later one as the baseline. A text that does not parse keeps today's behaviour. |
| HM-P2-state-06 | low | `rows/fan.yaml:54`; `value.go:285-286` | FanMode from `percentage` is an enum over the integer texts "1"…"100". A fractional percentage (12.5) matches no key, so FanMode keeps the old speed (High) while PercentSetting moves to 13: a controller sees two values that disagree. Core types `percentage` as `int` (`fan/entity.py:202` @2026.11.3), so this needs data outside core's contract, which makes it low. | `fan/entity.py:202` @2026.11.3 | M (X1-06) | Map FanMode from the rounded percentage (a `round`/`digits: 0` before the enum, or ranges in the row format). Alternatively, null or recompute FanMode when no key matches. |
| HM-P2-test-07 | note | `fuzz_internal_test.go:592-614`, `:630-698` | The standing targets do not catch the class behind bound-01 and state-02. `FuzzApply` uses only `fzEntity`'s fixed, well-formed description. `FuzzMap` accepts any `*BuildError`, so a verdict that says mappable while the build is refused passes. | — | M (60 s of `FuzzApply` at HEAD: 31 242 execs, green; `FuzzX1MapBuilds`, a FuzzMap variant with a mutated description, red in 13 s) | `FuzzMap`/`FuzzApply` should mutate the description (the limit keys, units, options, the name) and assert: one entity that is not unmappable builds, and `Apply` of any state returns no `Patch.Err` except `errNoEndpoint`. Seed it with bound-01 and state-02. |
| HM-P2-bound-08 | note | `snapshot.go:45-58`, `:63-99` | `maxListEntries` bounds each list or map but not the description as a whole. 1 024 lists of 1 024 entries each pass, and `snap` copies every `Extra` key, including keys no row reads. The cost is linear in what the consumer already holds (one copy), so the peer cannot grow it without bound. | — | I (cost argument; not probed for memory) | Copy only the `Extra` keys the table reads (the fzDict set, generated), or accept with this reason. |

Checked and holding (M unless marked): a description changed after `Map` (unit °C→°F, `max_temp` lowered, `modes`
replaced) changes nothing at `Apply`, and the setpoint and local temperature keep the Map-time unit and limits (X1-08;
outside the command and discard paths only `Options.Name`/`StableKey`/`Ports` read the consumer's entity). Entity
keys and device fields at the edges (invalid UTF-8, NUL, 600-byte key, a 41-byte serial with an invalid lead byte, a
manufacturer of 20 × U+202E, a name of 200 × "n\x00") map and build (X1-07; for U+202E, see data-04).
Unknown/unavailable with Available false clears the event baselines; a value that is no number nulls the attribute
(phase 0, `TestEvent`). Runtime hold for float references: no row sets a float peer, and the concentration
`MeasuredValue`s start null with their Min/Max (`rows/sensor.yaml:20,38,55,82`), so the hold holds trivially. bound-54
min > max: see bound-01, the only peer pair the entity sets. `FuzzApply` 60 s: green. `FuzzX1MapBuilds` 60 s with
state-02 filtered: no second class (39 142 execs).

## Probes

Scratch dir `/tmp/claude-1000/-home-markus-Dokumente-GitHub/9559ee4e-e0d0-4e10-9ae4-809a9aca2425/scratchpad/p2-X1/repo`
(the HEAD copy and two scratch files). Run: `go test -count=1 -run TestX1 -v .`

- X1-01 `TestX1LimitNotANumberBuilds` (`x1_test.go:22`): climate `min_temp: 31, max_temp: "warm"`;
  water_heater `max_temp: "hot"`. Red: `verdict mappable (climate/thermostat), Build: … absMinHeatSetpointLimit (3100) is above absMaxHeatSetpointLimit (3000)`; `verdict partially_mappable (water_heater/thermostat), Build: … (4333) is above … (3000)`.
- X1-02 `TestX1OneFamilyReadOutsideMode` (`:46`): modes `[off cool dry fan_only]` (and `[off heat]`), apply
  `{state: cool, temperature: 24}` then `{state: off, temperature: 20}`. Red: `cool setpoint 2400, want 2000`; `heat setpoint 2400, want 2000`.
- X1-03 `TestX1MiredsSwapped` (`:74`): light `supported_color_modes: [color_temp], min_mireds: 500, max_mireds: 153`.
  Verdict `mappable light/color_temperature`, Build ok. Apply `color_temp: 300`. Red: `ColorTemperatureMireds 153 violates "colorTempPhysicalMinMireds to colorTempPhysicalMaxMireds"`; served `phys 500..153`.
  X1-03b `TestX1KelvinSwapped` (`:145`): `color_temp_kelvin: true, min_kelvin: 6500, max_kelvin: 2000`, `color_temp: 4000`. Red: `ColorTemperatureMireds 154 violates …`.
- X1-04 `TestX1FormatCharactersServed` (`:99`): select options `"eco‮txt.exe"`, `"a b"`,
  `"​⁦x⁩"`, `"﻿"`, name `"Kitchen‮gnp"`. Red: four labels, the description and
  `NodeLabel "Test device (Kitchen‮gnp)"` carry the characters.
- X1-05 `TestX1EventReplayIsAPress` (`:120`): T1, T2, T1, T2. Red: `6 events after replaying two known timestamps, want 2`.
- X1-06 `TestX1FanFractionalPercentage` (`:133`): SET_SPEED fan, percentage 90 then 12.5. Red: `FanMode 3`
  (High), want Low.
- X1-07 `TestX1KeysBuild` (`:157`) and X1-08 `TestX1DescriptionMutatedAfterMap` (`:175`): green (holds).
- `FuzzX1MapBuilds` (`x1_fuzz_internal_test.go`): `fzEntity(row)` with up to five description mutations (an `Extra` key from
  the row dictionary, `desc.min/max/step`, unit, an extra option, name, a limit key with an arbitrary value); for an
  entity `find` puts on that row and `Map` does not refuse, `Build` must succeed and three arbitrary `Apply`s must return no
  `Patch.Err`. Red in 13 s on corpus `uint16(58) []byte("1770")` (water_heater, `max_temp: (*float64)(nil)`,
  state-02). With state-02 filtered: green for 60 s.

## Not read / not done

- `binding.go:270-494` (`emit`, `render`, `out`, `derive`): the command side, X2's.
- `rowports.go`, `ports.go`, the camera and WebRTC rows: X2 and X3.
- A memory probe for bound-08; deep nesting beyond what `fzState` draws (depth 3).
- Not every row family has a dedicated probe. Climate, water_heater, light, select, event, fan and lock (read) were
  probed or read. The rest (cover, valve, vacuum, media_player, sensor, binary_sensor, switch, button, scene, script,
  automation, text) are covered only through `FuzzApply` (every non-riding row with a device type) and
  `FuzzX1MapBuilds`, with the properties "no panic, no `Patch.Err`, a mappable entity builds".
- go-ha2fabric was read only for state-02 and bound-01 reachability (`copyNum`, the build loop). Its availability
  for `unknown` is consumer-12 (phase 1) and is not repeated here.
