# Phase 2 — the dispositions

Branch `review/p2` from `c330cd8`; the pull request is squashed, its single
commits stay retrievable through the pull request's reference. Sources:
`phase-2-{X1,X2,X3}.md` (the reviews), `phase-2-X2-held.md` (the held
finding, published with this pull request now that it is fixed),
`phase-2-verify.md` (verdicts and the final register, published with this
pull request), `decisions.md` rows 104–108, the fix report
`phase-2-fix-rows.md`, the second read `phase-2-second-read.md`, the
pre-merge read `phase-2-premerge.md`. Decision 108 puts every confirmed row
into this pull request.

Work split: coordinator (generator arm of decision 104, runtime, docs,
merges, the rows after the second read); implementer `p2-rows` (the table,
brief `notes/briefs/2026-12-01-p2-fix-rows.md`). Every guard was shown red
without its fix (bite proof), unless the row says otherwise.

| ID | Disposition | Test or guard |
| --- | --- | --- |
| HM-P2-cmd-50 (high) | fixed `558b09c` (decision 104): the generated OnOff change hooks also take a switch-off outside the plan's own `Apply` (`binding.coupledOff`, a per-binding counter around `Apply`'s Sets); upstream thingfabric/go-fabric#658, the arm goes at its lift | `TestLevelWithOnOffToMinimumDeliversOff` (three "with On/Off" commands → last `{"state":"OFF"}`; `Apply` echoes nothing) |
| HM-P2-cmd-52 (high) | fixed `b5bcad0` (decision 105): the rgb row delivers `color_temp` (mireds/kelvin); verdict names core's emulation through `light.turn_on` (second read: wording, `e29dc12`) | `TestLightRGBColorTemperature` |
| HM-P2-cmd-150 (high) | fixed `b5bcad0` (decision 105): the rgb row reads ColorTemperatureMireds and `color_temp` in ColorMode/EnhancedColorMode | `TestLightRGBReadsColorTemperature` |
| HM-P2-cmd-51 (medium, held) | fixed `c02462a` (decision 106): setpoint `write:` lines → `change:` lines `writes: true` (climate, water_heater); the lost refusal without `OnChange`/after `Close` documented (`558b09c`) | `TestRefusedSetpointWriteIsNotDelivered` over six thermostat entities |
| HM-P2-bound-01 (medium) | fixed (decision 107): first `9354eb2` ordered a crossed pair in Map's snapshot; after B1 a single stated limit could cross the other's default, so the final fix orders the declared ColorTempPhysicalMin/MaxMireds (generator `declFixers`, `colorTempLimitsInOrder`), which covers both; `docs/by_design.md` `07dc21c` + this commit. The `atLeast`/`atMost` skip is left out: with the declaration ordered no crossed hold remains | `TestCrossedColorTemperatureLimits`, `FuzzMapBuilds` |
| HM-P2-state-02 (low) | fixed `9354eb2`: a stated non-number reads as the mapping's `absent` value in `attrNumber` and in the Map check | `TestLimitNotANumberBuilds` |
| HM-P2-state-03 (low) | fixed `a00d13f`: one-family read lines (`modes any/none`) | `TestClimateOneFamilySetpointOutsideMode` |
| HM-P2-data-04 (low) | fixed `9354eb2`: `clean` drops Cc, Cf, Zl, Zp; U+200D (ZWJ) stays for emoji labels | `TestFormatCharactersCut`, `FuzzCut` property |
| HM-P2-conc-05 (low) | fixed `9354eb2`: an RFC 3339 timestamp not after the baseline is no press and keeps the later baseline; other texts as before | `TestEventReplayIsNoPress` |
| HM-P2-state-06 (low) | fixed `1b5727a`: `toText` reads a number as its nearest integer (the row format has no rounding before an enum); fan is the only row with numeric map keys | `TestFanModeOfFractionalPercentage`, `TestToFloatAndText` |
| HM-P2-cmd-53 (low) | documented `558b09c` (decision 106): `Close`/`OnChange` docs say a change line cannot refuse | `TestChangeLineAfterCloseReachesNoOne` (pins the behaviour) |
| HM-P2-cmd-54 (low) | fixed `c02462a`: water_heater SystemMode `not_in` line that never renders | `TestUndeliverableWriteIsRefused` over every thermostat entity |
| HM-P2-cmd-55 (low) | fixed `3a9e939`: FanMode On → High, Smart → auto preset else High (go-fabric's kit), RockSetting outside LeftRight refused. Residual: the generated server keeps the raw 4/6 until the next state; closing it needs the kit's fan server through a row port — lift-wave candidate | `TestFanModeEveryValueAnswered`, `TestFanRockOutsideSupport` |
| HM-P2-conc-101 (low) | fixed `558b09c`: `Build` after `Close` errors | `TestBuildAfterCloseRefused` |
| HM-P2-conc-102 (low) | documented `558b09c`: a callback may run once after `Close` returns (a waiting Close would deadlock the re-entrant one) | `TestCloseInsideOnChange` |
| HM-P2-doc-103 (low) | fixed `9354eb2`: README sets `OnChange` before the devices are added; `OnChange` doc; pre-69 holds for the consumer | — (doc) |
| HM-P2-consumer-104 (low) | lift wave (go-ha2fabric: outage through `Apply(Available:false)`) | — |
| HM-P2-test-07 (note) | fixed `9354eb2`: `FuzzMapBuilds` mutates the description; mappable ⇒ builds, `Apply` without `Patch.Err` | itself |
| HM-P2-bound-08 (note) | accepted: the copy is linear in what the consumer already holds | — |
| HM-P2-cmd-57 (note) | fixed `558b09c`: a command field that is there but does not render fails the whole payload | existing render/round-trip tests |
| HM-P2-cmd-58 (note) | upstream question (go-fabric SetpointRaiseLower Both order), not filed | — |
| HM-P2-consumer-105 (note) | lift wave (consumer closes superseded plans) | — |
| HM-P2-doc-106 (note) | documented `558b09c` (`Apply` concurrency) | — |
| B1 (second read, new, low) | fixed `e29dc12`: a CT light stating no limits gets core's 2000 K / 6535 K (`absent` on the kelvin lines; stated mireds still win); before 0..0, every reading 0 | `TestColorTemperatureLimitsAbsent` |
| B2 (second read, new, low) | fixed `e29dc12`: a heat+cool climate in off/dry/fan_only reads its heating setpoint from `temperature` | `TestClimateBothFamiliesHeatingSetpointOutsideMode` |

Closed into others (verifier): HM-P2-conc-100 → cmd-53, HM-P2-data-56 → data-04, HM-P1-pre-153 → state-03.

## Lift wave (go-ha2fabric and the go-fabric lift)

- consumer-104, consumer-105; cmd-51 defence in depth (clamp the water heater's `temperature` in `internal/adapt/command.go`).
- After thingfabric/go-fabric#658 is fixed and lifted: drop the `coupledOff` arm (generator) and the `applying` counter; check the extra `{"state":"ON"}` of a coupled switch-on.
- cmd-55 residual: the kit's fan server through a row port.
- Open upstream questions (not filed): cmd-51 veto-before-limit (doc or code), cmd-58 SetpointRaiseLower Both order.

## Pre-merge read (`phase-2-premerge.md`, 0 high, 1 medium, 2 low, 4 notes)

| ID | Disposition |
| --- | --- |
| HM-P2-pre-160 (medium) | fixed: the coupled arm takes both directions (a "with On/Off" command to the held level switches on without a level change); `TestLevelWithOnOffSameLevelDeliversOn` (red with the off-only arm) |
| HM-P2-pre-161 (low) | fixed: changelog wording; `TestRenderFieldThatDoesNotRender` (internal) covers the render branch no row reaches today |
| HM-P2-pre-162 (low) | fixed: `clean` keeps U+200C, U+200D and the TAG characters U+E0020–U+E007F; FuzzCut's property restated |
| HM-P2-pre-163 (note) | accepted: the arm sits on every OnOff change line (light/onoff, switch/plug too); without LevelControl nothing switches OnOff outside Apply |
| HM-P2-pre-164 (note) | lift wave: remove the arm and the `applying` counter together when go-fabric#658 is lifted |
| HM-P2-pre-165 (note) | documented (`notLater`): a clock stepping back fires no press until it passes the last timestamp or the entity becomes unavailable |
| HM-P2-pre-166 (note) | accepted: the fan RockSetting and water heater SystemMode refusal lines use an enum that never matches their `if`, the pattern of climate's catch-all |
