# L0 — cmd-55 residual: feasibility at go-fabric v0.31.0 (2026-12-01)

Lift-wave stage L0 (plan: go-ha2fabric `notes/lift/2026-12-01/README.md`,
decision L3). Question: can a row hand go-fabric's kit FanControl server a
`StateSource` without losing the row's writes and refusals (decisions 99,
100, 102, 103)?

**Verdict: feasible without a go-fabric change.** Read at v0.31.0 and
confirmed by a scratch probe (`device.NewFan` with a port, outside this
repository).

## What go-fabric gives

| Point | Where (v0.31.0) | Probe |
| --- | --- | --- |
| A `fancontroldef.Declare.StateSource` selects the kit's `fan.Server` | `device/defaults_ports.go:64-87` | server type `*fan.Server` |
| `Declare.OnWrite` still attaches: the kit server is a `spec.BeforeWriteSetter`, the veto runs after the value checks and the held-value comparison, before `ApplyFanSettings` | `cluster/fan/fancontrol_server.go:568-626,747-768,1046-1052`; `cluster/spec/typed.go:216-232` | veto called |
| The veto sees the **resolved** FanMode: On (4) → High, Smart (6) → Auto with the Auto feature, else High | `fancontrol_server.go:660-682,760` | veto saw 3 for 4, 5 for 6 |
| A veto error reaches the controller with its IM status (not wrapped away) | `fancontrol_server.go:531-542` | status kept |
| RockSetting outside RockSupport is CONSTRAINT_ERROR before the veto | `fancontrol_server.go:770-786` | refused |
| Attributes are read from `FanState()` on every read; nothing is stored | `fancontrol_server.go:423-459` | read-back = port state |
| A change the host reports reaches the bridge through the source's `contract.ChangeNotifier` (`OnMatterValueChanged`), which the kit server forwards and the bridge subscribes to | `fancontrol_server.go:1064-1079`; `bridge/subscribe.go:2689,2997` | server is a `ChangeNotifier` |

## What the row side must do (go-hamapping change)

1. **`ports: row` on the fan row's FanControl** and a `fanSource` in
   `rowports.go` beside `lockSource`: `FanState` from the applied state,
   `ApplyFanSettings` accepting the resolved settings (the commands are
   already emitted by the veto).
2. **Initial split**: the kit consumes only FanModeSequence, SpeedMax,
   RockSupport, WindSupport from `Declare.Initial`
   (`defaults_ports.go:72-86`); any other Initial value (FanMode,
   PercentCurrent, RockSetting, AirflowDirection, null PercentSetting)
   fails the build with `spec.ErrNotHeld` (probe:
   `initial values: … attribute 0x0000 is the source's or the Config's`).
   The generator puts those into the port's starting state instead.
3. **Apply path**: `rowPortsFanControlApply` merges the patch into the
   port's state (fields nil = unchanged, `Null` = null) and notifies through
   `OnMatterValueChanged`. Unlike the lock, `fandef.Wrap(…).MarkChanged`
   does **not** work on the kit fan server (probe: `only a server that owns
   its data version reports changes (no MarkChanged): *fan.Server`).
4. **Write lines stay in `OnWrite`** (decisions 99, 100, 102, 103
   unchanged); the On/Smart lines become unreachable (the kit resolves them
   first) and the RockSetting refusal line redundant — remove or keep as
   defence, to be decided in the change.

## Open for the owner

- Read-back after an accepted write: hold the resolved settings in the port
  until Home Assistant's next state (the generated server's behaviour today,
  and the plan's probe "the attribute reads back the resolved mode"), or
  store nothing as the lock row does (reads back the last HA state).
- `climate/air_conditioner` carries a FanControl on the generated server too
  (`rows_gen.go:1170-1250`): its write line covers Off/Low/Medium/High/Auto
  only, so On (4) and Smart (6) look stored raw with no command — the same
  residual, not yet confirmed by a probe. Same port, same change?

## Owner decisions (wizard 2026-12-01)

| # | Question | Decision |
| --- | --- | --- |
| L0-1 | Read-back after an accepted write | **Hold the resolved settings** in the port until Home Assistant's next state (recommendation) |
| L0-2 | `climate/air_conditioner` FanControl | **Include, probe first** (recommendation): a red probe for On/Smart on the climate fan; if confirmed, the same row port in the same pull request, else a register entry |

## Next

Step 2 of the plan on this branch: brief `notes/briefs/2026-12-01-l0-fan-port.md`;
probes red first (`TestFanModeEveryValueAnswered`, `TestFanRockOutsideSupport`,
a read-back probe, the climate On/Smart probe); `ports: row` for FanControl in
the generator (Initial split, `fanSource` with merge + `ChangeNotifier`);
gates; `apidiff`; then the notes commit for sup-66 CLOSED.
