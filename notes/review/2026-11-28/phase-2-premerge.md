# Phase 2 fix wave: pre-merge read

Pre-merge reader (Opus), 2026-12-01. Branch `review/p2` at HEAD `bdb61e9`; diff `git diff c330cd8 bdb61e9 --
':!notes' ':!rows_gen.go' ':!docs/rows.md'`, plus the parts of `rows_gen.go` the generator change shows
(`b.coupledOff` at 2885/3148/3392/3568/3667/6511/6514, `colorTempLimitsInOrder(&d)` at 2982/3242/3476).
Read: `CLAUDE.md`, `phase-2-register.md`, decisions 104–108. Row reference facts not re-read (second read).
Pins: go-fabric v0.31.0 (module cache: `device/defaults.go:586-593` onOffPort.SetOnOff,
`cluster/levelcontrol/transitions.go:151-180,555-590` report-then-couple order, `contract/change.go:60-84`).
Probes in a copy (`scratchpad/premerge/repo` at `bdb61e9`, `scratchpad/premerge/base` = `git archive c330cd8`);
single `go test -run`, `-race -count=3` on the new lifecycle/coupled/event tests (clean). No gate run.

Counts: 0 high, 1 medium, 2 low, 4 note.

| ID | sev | file:line | claim | evidence | proposed fix |
| --- | --- | --- | --- | --- | --- |
| HM-P2-pre-160 | medium | `binding.go:316-329` (`coupledOff`, `!on`); `internal/gen/gen.go:1629-1637` | The switch-**on** half of decision 104 is not covered: `coupledOff`'s comment says "the switch-on is the level line's own `state: ON`", but a "with On/Off" command to the level the light already holds switches OnOff on (OriginHostSet, `onOffPort.SetOnOff`) and changes no level, so neither line fires. Light at 128, HA turns it off (CurrentLevel kept), controller MoveToLevelWithOnOff(current level): Matter OnOff true, nothing handed out; HA stays off until its next state. Pre-existing (same at `c330cd8`), but it is the same coupling and the comment states the opposite. | M: probe `TestProbeSwitchOnSameLevel` at head and base: "same level: handed [] onoff now true"; to another level: one `{"brightness":201,"state":"ON"}` (no double). | Drop `!on` from `coupledOff` (deliver any OnOff Host-set outside Apply; the on-edge then goes out as `{"state":"ON"}` before the level line's ON+brightness, idempotent in HA) or gate the on-edge on "level unchanged"; fix the comment; add the same-level case to `TestLevelWithOnOffToMinimumDeliversOff` (or a sibling). |
| HM-P2-pre-161 | low | `changelog.md:139-140`; `binding.go:392-416` (render) | The cmd-57 bullet says a command whose field cannot render "is refused as a whole (a level command without its brightness)". (a) A change line is not refused: `emit` returns false and the server already answered success — nothing is handed out, not even `state: ON`. (b) A brightness that is absent is still left out (only a present-but-unrenderable field fails). (c) No current row has a JSON field that can be present yet fail to render (light: enum `true/false` complete, `times: extra.brightness_scale` falls back to the catalog default, `reciprocal` of mireds ≥ 1), so the new branch is defensive and no test bites it ("existing render/round-trip tests" in the register do not reach it). | I (`binding.go:340-357` emit; `value.go:77-82` catalog default; rows JSON fields `light.yaml:29-200`) | Reword: "…is not handed out in part: a handled command is refused, a change line hands out nothing"; drop the brightness example. Add an internal `render` test: present field with an enum miss → false; absent field → key omitted, rest rendered. |
| HM-P2-pre-162 | low | `options.go:99-107` (`dropped`) | `clean` keeps only U+200D among Cf. It also drops U+200C ZERO WIDTH NON-JOINER (Cf; required spelling in Persian and some Indic scripts) and the TAG characters U+E0020–U+E007F (Cf; subdivision-flag emoji, e.g. England's flag degrades to a black flag). The comment's reason for keeping ZWJ ("emoji sequences need it, neither reorders nor breaks a line") applies to both. | I (`unicode.Cf` table) | Keep U+200C and U+E0020–U+E007F with ZWJ (they neither reorder nor break a line); extend `FuzzCut`'s property and `TestFormatCharactersCut` with a kept case. Or record the choice in the comment. |
| HM-P2-pre-163 | note | `internal/gen/gen.go:1629-1637`; `rows_gen.go:3667` (light/onoff), `:6511,6514` (switch/plug) | The arm is gated on the cluster name, so rows without a LevelControl (light/onoff, switch/plug) get it too. Harmless today (no coupled switch-off there; the switch-on line gets `coupledOff(c, true)` = false), but any OnOff Host-set outside `Apply` on those devices (a consumer setting the cluster through `DeviceFor`) is now handed back to HA as `turn_off`. Timed-off (`OnWithTimedOff`) was already delivered before the arm. | M: probe `OnWithTimedOff{OnTime:10}` + 3 s: `{"state":"OFF"}` at head and base. | Gate the arm on the row having a LevelControl (OO) sibling, or say in the gen comment that it is deliberate for every OnOff change line. |
| HM-P2-pre-164 | note | `binding.go:316-329`; `plan.go:655-656` | A coupled switch-off made by a controller while an `Apply` of the same entity runs is lost (counter > 0). Documented in the comment; the window is the duration of the light's Sets, the held level server is immediate (no Transitions declared). Recorded so the lift of go-fabric#658 removes the arm and the counter together. | I | None now; at the #658 lift delete `applying`, `coupledOff` and the gen arm. |
| HM-P2-pre-165 | note | `events.go:66-80` (`notLater`) | A Home Assistant host clock stepped back (NTP correction, RTC reset) suppresses every press until the clock passes the kept baseline; before, any new text fired. Accepted trade-off for the replay fix, not documented. | I | One sentence in the `notLater` comment (or `docs/by_design.md`). |
| HM-P2-pre-166 | note | `rows/fan.yaml` (RockSetting `not_in: ["0","1"]` line); `rows/water_heater.yaml` (SystemMode `not_in: [Off, Heat]` line) | Both refusals are written as a write line whose enum can never match its own `if`, so `render` fails and `undelivered` refuses (CONSTRAINT_ERROR). Works and the tests bite (`TestFanRockOutsideSupport`, `TestUnmappedSystemModeRefused` per row), but the `method` is dead text and adding an enum key would silently turn the refusal into a delivery. The idiom is the climate's existing one (comment says so). | M: tests pass; I for fragility | Later: a `refuse:` form for write lines (`refuse` exists for handle lines only, `docs/rows.md:154`). |

Checked without a finding:
- `coupledOff` / `applying`: atomic counter raised after the early returns (unknown key, not built, unreachable,
  rider measurement) — none of those Sets touch OnOff; the only rider row (sensor battery) sets PowerSource only;
  `c.apply` has one caller (`plan.go:662`); go-fabric reports the level (OriginCommand) before the coupled
  switch-off (`transitions.go:174-180,575-583`), so HA gets `ON brightness 1` then `OFF`, last state off; no
  double delivery on switch-on to another level (probe); `TestLevelWithOnOffToMinimumDeliversOff` fails at base
  for all three commands (measured) and passes at head, also under `-race -count=3`.
- `render`: the `isNil` guard matches `out`'s; raw payloads unchanged; no row regresses (pre-161 c).
- `toText` rounding: callers `binding.go:203` (state_in: climate HVAC strings), `:270` (`text`: only numeric keys
  are fan `state.percentage` 1..100, consistent with `conv`'s `math.Round` for PercentSetting), `events.go:40`
  (event state is an RFC 3339 string; strings are not rounded). `json.Number` goes through `toFloat` (rounded),
  a string number stays text. `-0.4` → `"0"` tested.
- `attrNumber`: every `absent:` mapping is a limit (climate 90-97, water_heater 40-43, light 46-47); `limit`
  marks a non-number as not stated, so the reason names the default; consistent with the device.
- `colorTempLimitsInOrder`: distinct pointers (`new` per line), RHS evaluated before assignment, Min ≥ 1 kept
  (`max(*hi,1)`; Min is already clamped ≥ 1, Max ≥ 0); runs after the ports check in `declare`;
  `TestCrossedColorTemperatureLimits`, `TestColorTemperatureLimitsAbsent` assert the range and the served value.
- `Build` after `Close`: error under `p.mu`; `TestBuildAfterCloseRefused` bites. Close/OnChange/Apply docs match
  the code; README calls `OnChange` before `Aggregator().Add`.
- Setpoint change lines with `writes: true`: a refused write never reaches `changedOrWritten`
  (`TestRefusedSetpointWriteIsNotDelivered` over all six thermostat rows); companion moves in Heat/Cool do not
  double-deliver (the other family's line's `if` excludes the mode); Off/Dry/FanOnly heating writes go out,
  the other-family write is held silently as documented (pre-156 of phase 1).
- Fan On/Smart lines: High/On and Smart resolve to the same target per entity shape (preset high → `high`;
  SET_SPEED without the preset → 100; neither → `payload_on`); Smart prefers `auto` when the preset exists;
  the uncovered shape (no SET_SPEED, presets low/medium only) is refused for High and Smart alike.
- New tests bite what they name: `TestFanModeOfFractionalPercentage` (12.5 matched no key before),
  `TestEventReplayIsNoPress` (older state fired before), `TestFormatCharactersCut`, `TestToFloatAndText`.

## Not read

- `rows_gen.go` beyond the arms and the ColorControl declare; the table of `docs/rows.md`; row reference facts
  (second read).
- `hostile_test.go` / `fuzz_internal_test.go` beyond the test names and assertions; `FuzzMapBuilds` not run.
- go-fabric's OnOff server timers and scenes beyond the timed-off probe; matter.js; Home Assistant.
- No `make ci`/`race`/`cover-check`/`fuzz-smoke`/`generate` run (reader, not gate).
