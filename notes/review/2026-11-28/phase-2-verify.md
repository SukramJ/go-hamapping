# Phase 2 — verifier (held, git-excluded)

Scope: brief `2026-12-01-p2-verify.md` with the common part. Inputs `notes/review/2026-11-28/phase-2-{X1,X2,X3}.md`
at `2f9e35b` and `held/phase-2-X2-held.md`. HEAD `2f9e35b` (`review/p2`; code = `c330cd8`). Pins: go-fabric v0.31.0,
core 2026.11.3 (scratch export), home-assistant-matter-hub `664575a` (read with `git show` from the clone at
`../home-assistant-matter-hub`, HEAD bdd075cc), go-ha2fabric `origin/main` `4144aba` (archive).

Scratch copy: `/tmp/claude-1000/-home-markus-Dokumente-GitHub/9559ee4e-e0d0-4e10-9ae4-809a9aca2425/scratchpad/p2-V/repo`
with every reviewer probe copied in (x1_*, x2_*, x3_*, re-run there) and my own `v_cmd50_test.go`, `v_cmd50fix_test.go`,
`v_cmd51_test.go`, `v_cmd52_test.go`. Fix prototypes, measured then reverted: `…/p2-V/cmd50-local-fix.patch`,
`…/p2-V/cmd51-fix.patch`.

Read: the three reports and the held file; `binding.go:265-322`; `plan.go:619-668`; `rows/light.yaml:20-140`;
`rows/climate.yaml:140-185`; `rows/water_heater.yaml:40-60`; `undelivered_test.go:23-63`; phase-1 register (pre-151,
pre-153, carry); go-fabric `contract/change.go:1-90`, `cluster/levelcontrol/transitions.go:50-75,555-590`,
`device/defaults.go:569-603`, `cluster/attribute_changes.go:60-130`, `device/defaults_ports.go:60-86`,
`cluster/fan/fancontrol_server.go:645-685`, `notes/parity/by_design.md:5130-5132` (BD-Matter-CommandOrigin-PerServerFlag);
core `components/light/helper.py:225-290`, `light/entity.py:140-210`, `mqtt/light/schema_json.py:110-171`; hub
`color-control-server.ts:160-200,428-465`, `extended-color-light.ts`, `light-color-control-server.ts:39-55`;
go-ha2fabric `internal/adapt/command.go:310-345`, `internal/adapt/adapt.go:186-200`.

## 1. High and medium — verdicts

| ID | Reviewer sev | Verdict | Final sev | Evidence |
| --- | --- | --- | --- | --- |
| HM-P2-cmd-50 | high | **confirmed**; cause is a go-fabric defect (upstream issue); local fix = OnOff hook takes a switch-off the plan's own Apply did not make | high | below |
| HM-P2-cmd-52 | high | **confirmed**; fix = deliver `color_temp` (core emulates), not a local derive | high | below |
| HM-P2-cmd-51 | medium (held) | **confirmed**, re-measured; the X2 fix is right and loses one refusal (no `OnChange` / after `Close`), the cmd-53 class | medium | below |
| HM-P2-bound-01 | medium | **confirmed**; fix = order the pair at `Map` (as the hub does), not a refusal | medium | below |
| HM-P2-cmd-150 (new) | — | an `[color_temp, rgb…]` light lands on `light/rgb`: its native colour temperature is neither served nor commanded | high | below |

### HM-P2-cmd-50 — re-measured, cause located

Re-run in my copy: `TestX2LightOffKeepsOff` red, `TestX2CoupledOff` logs `light … cmds=[{"brightness":1,"state":"ON"}] … server OnOff false`
for MoveToLevelWithOnOff 0, StepWithOnOff down, MoveWithOnOff down.

Cause (go-fabric v0.31.0): the coupling switches OnOff through `device/defaults.go:586-593` `onOffPort.SetOnOff(_ context.Context, on bool)`,
which drops the context and calls `SetAttributes` — the host-set path (`cluster/spec/server.go:649`, `SetAttributesFrom(OriginHostSet…)`).
`levelcontrol/transitions.go:581-584` (`commit`, off at the minimum) and `:562-568` (on before a transition) both call it.
go-fabric's own contract says otherwise: `contract/change.go:33-34` "OriginCommand: a command the server ran, and what the
server does on its own after one"; `:24-29` and `BD-Matter-CommandOrigin-PerServerFlag` (`notes/parity/by_design.md:5130-5132`):
matter.js commits the coupling's `onOff.state.onOff = …` (LevelControlServer.ts:597-617, cited at `device/defaults.go:572`) inside the
command's ActionContext, so `onOff$Changed` carries the command's session. **Verdict: go-fabric defect, not documented behaviour** —
the LevelControl side even re-stamps its own level with `observeLevel(contract.OriginCommand)` after the switch-on (`transitions.go:568`);
only the OnOff side is mislabelled. Upstream issue below.

Local fix options, measured (`v_cmd50_test.go`, `TestVCmd50OnOffAtLevelHook`):

```
transition 0:  order ["level command onoff=on" "onoff host set"]; delivered [{"brightness":1,"state":"ON"}]; server OnOff false
transition 10: order ["level command onoff=on" "onoff host set"]; (same)
apply OFF then ON: order ["onoff host set" "level host set onoff=on"]
```

- **"Read OnOff on the level line" is refuted**: the level hook fires before `commit` switches off; OnOff reads `on` at that moment
  (both with and without a transition), so the line would still hand out ON.
- **"OnOff hook also takes a non-Apply HostSet change" works**. Prototype (`cmd50-local-fix.patch`): a per-binding counter
  `applying` raised around `Plan.Apply`'s cluster `Set`s (`plan.go:650`), and the OnOff hooks also fire on
  `OriginHostSet && applying == 0 && !OnOff`. Listeners run synchronously inside the `Set` (`device/lifecycle.go:399-407`,
  `attribute_changes.go:85-91`), so the counter is seen. `TestVCmd50Fix`: each of the three commands hands out
  `[{"brightness":1,"state":"ON"}, {"state":"OFF"}]` (ends off); `Apply` OFF/ON hands out nothing (no echo); `TestLight*`,
  `TestFan*`, `TestMedia*`, `TestUndeliver*`, `TestClosed*` green; the speaker (`spk`) unchanged (`volume_level=0`, OnOff stays on).
  Limit: a coupled switch-off racing an `Apply` of the same key is not handed out (the same per-server compromise as
  go-fabric's BD-…-PerServerFlag); acceptable, and it disappears when go-fabric labels the coupling OriginCommand.
- Restricting to `!OnOff` keeps the switch-on direction as today (the level line's constant `state: ON` covers it, no
  duplicate). After the upstream fix, the OnOff hook's `changed` fires on its own; the HostSet arm becomes dead and can go
  in the lift wave (the switch-on then also hands out a separate `{"state":"ON"}` before the level command — harmless).
- Red test for the fix PR: `TestVCmd50Fix` as is (three commands → last command `{"state":"OFF"}`, plus the no-echo assert).

### HM-P2-cmd-52 — reference read

- core 2026.11.3 `components/light/helper.py:239-262`: `light.turn_on` takes `color_temp_kelvin` on **any** light. Without
  `color_temp` in `supported_color_modes` it emulates: rgbww → `color_temperature_to_rgbww(…, min/max_color_temp_kelvin)`;
  otherwise, when the light supports colour, → `color_temperature_to_hs`, then `:265-290` hs → rgb/rgbw/rgbww/xy.
- hub `664575a`: ExtendedColorLight always advertises CT (`extended-color-light.ts`, #452 comment); `moveToColorTemperatureLogic`
  (`color-control-server.ts:428-465`) sends `light.turn_on {color_temp_kelvin}` (`light-color-control-server.ts:52-55`) with no
  check of the light's modes — it relies on core's emulation.
- The consumer maps a payload `color_temp` to `color_temp_kelvin` (`internal/adapt/command.go:334-338`; it states
  `extra.color_temp_kelvin: true` for every light, `adapt.go:196-198`).

**Verdict: deliver `color_temp`** on the rgb row — the same two `change: [ColorTemperatureMireds]` lines as `light/color_temperature`
(`rows/light.yaml:65-76`, mireds/kelvin by `extra.color_temp_kelvin`). Core does the conversion with the light's own white
channels (rgbww), which a local derive could not; a refusal would refuse a command of a mandatory feature. Name the emulation in
the row's verdict text (Fable read, then Opus writes). Re-measured: `TestX2RGBLightColorTemperature` red; `TestVCmd52RGBAndCT`:
`[rgb]`, `[rgbww]` → `ok cmds=[] disc=0 SILENT`.

### HM-P2-cmd-150 (new, high, M) — an RGB light with colour temperature loses it

`rows/light.yaml:99-136`: row `light/rgb` (`supported_color_modes any [rgb, rgbw, rgbww]`) comes before `light/color_temperature`, so a
light with `[color_temp, rgb]` (or rgbw/rgbww), a valid core combination, lands on it. The row has no ColorTemperatureMireds attribute
line and no `color_temp` key in its ColorMode/EnhancedColorMode enums, and no CT command line. Measured
(`v_cmd52_test.go`): `TestVCmd52RGBAndCT` `[color_temp rgb]: row light/rgb … CT 370 -> ok cmds=[] disc=0 SILENT`; `TestVCmd150RGBCTRead`
after `{color_mode: color_temp, color_temp: 300}`: `ColorMode 1, mireds 0` (want ColorTemperatureMireds, 300). Fix: with cmd-52's
lines, add to the rgb row the two ColorTemperatureMireds attribute lines and `color_temp` in both mode enums, exactly as
`rows/light.yaml:46-57`. One wave with cmd-52; a test for `[color_temp, rgb]` read and command.

### HM-P2-cmd-51 (held) — re-measured, fix judged

Re-run: `TestX2RefusedSetpointWriteIsNotDelivered` red (`hvac`/`boiler` ±32767 → 0x87 with `temperature=±327.7` handed out).

The X2 fix applied in the scratch copy (`cmd51-fix.patch`: the two climate setpoint `write:` lines dropped, their `change:` lines
get `writes: true`; the water heater likewise), regenerated with `go run ./internal/gen/cmd`:
- `TestX2RefusedSetpointWriteIsNotDelivered` green; every test matching `Climate|WaterHeater|Undeliver|Thermostat|Setpoint` green
  except `TestX2WaterHeaterSystemModeUnnamed` (cmd-54, unrelated).
- **Lost refusal** (`TestVCmd51NoOnChange`, heat mode, `OnChange(nil)`, heating setpoint write 2300): HEAD `0x87`, with the fix `0x00`.
  This is exactly the pre-151 lesson's class (a change line cannot refuse), limited to the window without `OnChange` and after
  `Close` — HM-P2-cmd-53. No other refusal is lost: the `if` of these lines never refused (docs/rows.md "an `if` that does not hold
  is not a refusal", pre-156), and they carry no `when` (the pre-151 trap).
- Severity stays medium: the water heater case needs a hostile controller (normal controllers honour Min/MaxHeatSetpointLimit);
  harm is real (core `water_heater/services.py:53-70` has no range check; the consumer passes the number unclamped,
  `command.go:209-213`), hence not low.
- Verdict: take the X2 fix, and accept the lost refusal under cmd-53's decision (owner question 3). Consumer item: clamp the water
  heater's `temperature` to `min_temp`/`max_temp`. Upstream question: go-fabric runs the write veto before `writeSetpoint`'s limit
  check although `cluster/spec/thermostat/server_gen.go:792-799` says it runs "behind the server's own rules".

### HM-P2-bound-01 — re-measured, fix judged

Re-run: `TestX1MiredsSwapped`, `TestX1KelvinSwapped` red (verdict mappable, Build ok, every `Apply` → `ColorTemperatureMireds … violates
"colorTempPhysicalMinMireds to colorTempPhysicalMaxMireds"`). Core: `mqtt/light/schema_json.py:113-114,163-171` validates
`min_kelvin`/`max_kelvin` as `positive_int` each, no ordering; `light/entity.py:199-207` reports them as the integration states them;
`helper.py` clamps nothing to them. The hub orders them (`color-control-server.ts:167-180` @664575a: `min = Math.min(min, max, current)`,
`max = Math.max(…)`). Verdict: **order the pair at `Map`** (swap a crossed pair, as the hub does), with a `docs/by_design.md` line —
not a refusal (it would drop on/off, level and colour for a CT misstatement) and not "ignore" (it throws away two stated values that
have one meaning). Defensive extra: `atLeast`/`atMost` skip a hold whose bounds cross, so the rest of the patch is served. Standing
guard: X1's `FuzzX1MapBuilds` property (test-07). Medium stands (reachable, unusual data, the whole ColorControl patch fails).

## 2. Duplicates

| Kept | Absorbed | Why |
| --- | --- | --- |
| HM-P2-cmd-53 (low) | HM-P2-conc-100 | same defect; cmd-53 measures both windows (no `OnChange`, after `Close`); take conc-100's guard (`TestClosedPlanStaysClosed` with a light) into its fix |
| HM-P2-data-04 (low) | HM-P2-data-56 | same `clean` gap (pre-70); data-04 also measures the NodeLabel; low, not note (the doc at `options.go:65-70` promises one line) |
| HM-P2-state-03 (low) | HM-P1-pre-153 | the phase-1 carry, now measured (`TestX1OneFamilyReadOutsideMode` red: cool 2400 / heat 2400, want 2000) |

## 3. Lows sampled

| ID | Verdict | How |
| --- | --- | --- |
| HM-P2-state-02 | confirmed | `TestX1LimitNotANumberBuilds` red (mappable, Build refused `absMinHeatSetpointLimit (3100) is above …`) |
| HM-P2-conc-05 | confirmed | `TestX1EventReplayIsAPress` red (6 events = 3 presses, want 1 press) |
| HM-P2-state-06 | confirmed | `TestX1FanFractionalPercentage` red (FanMode 3 after 12.5) |
| HM-P2-data-04 | confirmed | `TestX1FormatCharactersServed` red (4 labels, description, NodeLabel) |
| HM-P2-cmd-54 | confirmed | `TestX2WaterHeaterSystemModeUnnamed` red (SystemMode 8, nothing handed out) |
| HM-P2-cmd-55 | confirmed | `TestX2FanModeSmart`, `TestX2RockOutsideSupport` red; read: `device/defaults_ports.go:64-68` returns `notServed` without a StateSource, so the generated server serves; the kit's `resolveFanMode` (`fancontrol_server.go:660-682`) never runs |
| HM-P2-cmd-53 | confirmed | `TestX2ChangeHookWithoutOnChange`, `TestX2ChangeHookAfterClose`, `TestX3LightCommandAfterCloseRefused` red |
| HM-P2-conc-101 | confirmed | `TestX3BuildAfterCloseRefused`, `TestX3BuildAfterCloseInstallsHooks` red |
| HM-P2-conc-102 | confirmed; **doc-only is right** | `TestX3CloseWaitsForInflight` red; `TestX3NoCallbackAfterClose` passed in my one run (X3: 6 of 10) — a race, as stated. A waiting `Close` deadlocks the re-entrant `Close` from inside `OnChange` that works today (`TestX3CloseInsideOnChange` first half); without goroutine identity there is no safe wait. Doc: "a callback already running, or one whose request began before `Close`, may run once after `Close` returns" |
| HM-P2-doc-103 | confirmed | `TestX3ReadmeOrderLosesCommand` red |
| HM-P2-consumer-104 | confirmed | `TestX3ReconnectReplaysNoPress` red (`viaApply=false: 2 events`) |

Holds re-run green: `TestX3ConcurrentFlows` (-race), `TestX3MeasureSubscriptions`, `TestX3OrderingHolds`.

## 4. New findings

HM-P2-cmd-150 (high, M) above. No other.

## 5. Final register

| ID | Sev | Fix (one line) | Standing guard | API/behaviour break | Owner q? |
| --- | --- | --- | --- | --- | --- |
| HM-P2-cmd-50 | high | OnOff hooks also fire on a HostSet switch-off outside the plan's own `Apply` (counter around `Apply`'s Sets); go-fabric issue | `TestVCmd50Fix` (3 commands → OFF, Apply no echo) | behaviour: one more command (`{"state":"OFF"}`) after a coupled switch-off | Q1 |
| HM-P2-cmd-52 | high | rgb row: the two CT `change` lines of `light/color_temperature`; verdict text names core's emulation | rgb/rgbww light: MoveToColorTemperature hands out `color_temp` | behaviour: a command where there was none | Q2 |
| HM-P2-cmd-150 | high | rgb row: CT attribute lines and `color_temp` in ColorMode/EnhancedColorMode enums (with cmd-52) | `[color_temp, rgb]` read + command test | behaviour: CT served | Q2 |
| HM-P2-cmd-51 | medium (held) | setpoint `write:` lines → `change:` lines with `writes: true` (climate, water_heater) | every out-of-limit setpoint write of every thermostat row: 0x87, no command | behaviour: a setpoint write without `OnChange`/after `Close` succeeds (cmd-53 class) | Q3 |
| HM-P2-bound-01 | medium | order a crossed CT pair at `Map` (+ `atLeast`/`atMost` skip crossed holds); by_design line | X1-03/03b as tests; FuzzMap/FuzzApply property (test-07) | none | Q4 |
| HM-P2-state-02 | low | a stated non-number limit counts as absent (`Absent`) in `attrNumber`/`limit` | `FuzzX1MapBuilds` seed | none | — |
| HM-P2-state-03 | low | read lines for the one-family setpoint outside its mode (Fable read first) | X1-02 | behaviour: setpoint follows `temperature` | — |
| HM-P2-data-04 | low | `clean` drops Cf (keep U+200D?), Zl, Zp; FuzzCut property | X1-04 + FuzzCut | behaviour: labels lose those runes | — (ZWJ choice is the implementer's, note it) |
| HM-P2-conc-05 | low | fire only on a later RFC 3339 timestamp; keep the later baseline | X1-05 | none | — |
| HM-P2-state-06 | low | FanMode from the rounded percentage | X1-06 | none | — |
| HM-P2-cmd-53 | low | doc (`Close`, `OnChange`): change lines cannot refuse; guard `TestClosedPlanStaysClosed` + a light (documents current behaviour) | conc-100's extended guard | none if doc | Q3 |
| HM-P2-cmd-54 | low | water_heater SystemMode `not_in` line that never renders (CONSTRAINT_ERROR); guard over every thermostat row | `TestUndeliverableWriteIsRefused` over all thermostat rows | behaviour: refusal | — |
| HM-P2-cmd-55 | low | rows refuse FanMode Smart and RockSetting outside RockSupport (or map Smart as the kit) | X2 probes | behaviour: refusal | — |
| HM-P2-conc-101 | low | `Build` after `Close` → error | X3-a | API: `Build` after `Close` errors | — |
| HM-P2-conc-102 | low | doc only (see §3) | — | none | — |
| HM-P2-doc-103 | low | README order `Map → Build → OnChange/OnDiscard → Add → Apply`; one sentence in `OnChange` doc; pre-69 holds for the consumer | — | none | — |
| HM-P2-consumer-104 | low | consumer: outage via `Apply(Available:false)` per entity (lift wave) | consumer test outage + new timestamp | consumer | — |
| HM-P2-test-07 | note | FuzzMap/FuzzApply mutate the description; assert mappable ⇒ builds, Apply no `Patch.Err` | itself | none | — |
| HM-P2-bound-08 | note | accept (linear in what the consumer holds) | — | none | — |
| HM-P2-cmd-57 | note | a failed `field` render fails the command | — | none | — |
| HM-P2-cmd-58 | note | upstream question (SetpointRaiseLower Both order) | — | none | — |
| HM-P2-consumer-105 | note | consumer closes superseded plans | — | consumer | — |
| HM-P2-doc-106 | note | `Apply` doc: concurrent-safe, per-key order is the caller's | — | none | — |

Closed into others: HM-P2-conc-100 (→ cmd-53), HM-P2-data-56 (→ data-04), HM-P1-pre-153 (→ state-03).
Counts: high 3, medium 2 (1 held), low 12, note 6 = 23.

## 6. Upstream items

**go-fabric issue (draft), cmd-50:**

> Title: LevelControl's OnOff coupling reports the switch as `OriginHostSet`
>
> At v0.31.0 a "with On/Off" LevelControl command switches the endpoint's OnOff through `device/defaults.go` `onOffPort.SetOnOff`,
> which ignores its context and calls `SetAttributes` — the host-set path. A host listening on the OnOff server
> (`Device.OnChanged(onoff.ClusterID, …)`) gets `contract.Change{Attributes: [OnOff], Origin: OriginHostSet}` for
> MoveToLevelWithOnOff 0, StepWithOnOff/MoveWithOnOff down to the minimum (`levelcontrol/transitions.go` `commit`), and for the
> switch-on before a transition (`transitions.go` the `!c.turnsOff` branch). `contract/change.go` defines `OriginCommand` as "a
> command the server ran, and what the server does on its own after one", and matter.js commits the coupled `onOff.state.onOff`
> write (LevelControlServer.ts:597-617) in the command's ActionContext, so its `onOff$Changed` carries the command's session
> (BD-Matter-CommandOrigin-PerServerFlag). A host that, as `examples/host-view` suggests, ignores `OriginHostSet` to skip its own
> Sets misses a controller's switch-off. Expected: `OriginCommand` for both directions (e.g. `SetAttributesFrom(contract.OriginCommand, …)`
> in `onOffPort.SetOnOff`, or an origin parameter on `levelcontrol.OnOff.SetOnOff`), and an origin case "OnOff coupling" in
> `cluster/levelcontrol/origin_test.go` on the OnOff side. Repro: a dimmable light, `MoveToLevelWithOnOff{Level: 0}`; the OnOff
> listener sees `host set` after the level's `command`.

**go-fabric question, cmd-51:** the thermostat's write veto runs before `writeSetpoint`'s limit check (`cluster/thermo/thermostat_server.go:1145-1170`);
`cluster/spec/thermostat/server_gen.go:792-799` says the veto runs behind the server's own rules. Doc or code? (Wording for the
public issue: behaviour only — "a veto sees a setpoint the server then refuses".)

**go-fabric question, cmd-58:** SetpointRaiseLower Both order vs matter.js (X2's sweep lines).

## 7. Lift-wave / consumer items

- consumer-104 (outage through `Apply(Available:false)`), consumer-105 (close superseded plans), cmd-51 defence in depth (clamp the
  water heater `temperature` to `min_temp`/`max_temp` in `internal/adapt/command.go`).
- After the go-fabric cmd-50 fix lifts: drop the HostSet arm of the OnOff hooks; check the extra `{"state":"ON"}` on a coupled switch-on.

## 8. Owner questions (wizard material; recommendation first)

1. **cmd-50 — local fix before go-fabric fixes the origin?**
   (a) **Recommended:** yes — OnOff hooks also take a switch-off the plan's own `Apply` did not make (counter around `Apply`), plus the
   go-fabric issue; remove the arm at the lift. Measured to bite, no echo. (b) Wait for go-fabric only (lights stay on at level 1 until
   the lift). (c) Read OnOff on the level line — refuted by measurement (the level hook fires before the switch-off).
2. **cmd-52 / cmd-150 — colour temperature on RGB lights?**
   (a) **Recommended:** serve and deliver CT on the rgb row (`color_temp`, core emulates on rgb-only lights as
   `light/helper.py:239-262` does, which is also the hub's behaviour); read CT for `[color_temp, rgb…]` lights.
   (b) Derive r,g,b locally from the mireds (MiredsToXY + XYToRGB) — consumer-independent but ignores rgbww's white channels and adds a
   conversion core already does. (c) Refuse MoveToColorTemperature on rgb-only lights — a refused mandatory-feature command; still
   needs (a)'s read side for cmd-150.
3. **cmd-51 + cmd-53 — change lines cannot refuse: accept and document?**
   (a) **Recommended:** take the change-line fix for the setpoints and document that a change-line command or write without
   `OnChange` or after `Close` succeeds and reaches no one (the consumer sets `OnChange` before serving, doc-103 fixes the README).
   (b) Keep the setpoint `write:` lines and add a limit check before delivering (row-format extension: refuse outside
   Min/Max*SetpointLimit) — keeps the refusal, more machinery, duplicates go-fabric's check. (c) Make every change-line command a refusing
   handle when `deliver` has no function — the broadest behaviour change, larger generator work.
4. **bound-01 — crossed colour-temperature limits?**
   (a) **Recommended:** order the pair at `Map` (the hub's `Math.min/Math.max`), by_design line. (b) Drop both limits → go-fabric's
   defaults, with a caveat in the verdict. (c) Map refusal — loses the whole light.
