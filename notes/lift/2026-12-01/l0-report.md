# L0 report — cmd-55 residual: the kit fan server through a row port (2026-12-01)

Brief: `notes/briefs/2026-12-01-l0-fan-port.md`. Branch `fix/cmd-55-fan-port`, base 9b55eff (probes + brief).
Local only: no push, no pull request, no tag.

## Per section

| § | Commits | Red-test bite |
| --- | --- | --- |
| 1 Generator | b30f525 `gen: ports: row for FanControl, …Initial split…` | `TestGenerateRowPortInitialSplit`: the split in the generated declaration (config in `d.Initial`, the rest and the null PercentSetting in `start`), no split without `ports: row`, and `heldInitial` refuses a source attribute (value or null) left in `Declare.Initial` |
| 2 `fanSource`, 3 Rows | 10ace61 `fix(rows): …FanControl on the kit fan server through a row port (cmd-55 residual)` | `TestFanModeResolvedHeld`, `TestClimateFanModeOnSmart`: red at 9b55eff, green; `TestFanPercentHeld` and every fan, climate and lock test stay green |
| 4 Notification guard | 7b0dbce `test(rows): an applied state on the FanControl row port reaches a subscriber…` | `TestFanPortNotifies`: red with the subscriber call removed from `rowPortsFanControlApply` (0 notifications, data version unmoved), green with it |
| 5 Docs/ledger | bb8c861 `docs: FanControl on the row port (changelog, docs/rows.md ports)` | — |
| 6 Guards | — | see below |

## Guards

At HEAD bb8c861 (before and after): `make ci` exit 0, `make race` exit 0, `make test-386` exit 0,
`make cover-check fuzz-smoke` exit 0, `make generate` exit 0 with no drift (`rows_gen.go`, `docs/rows.md` unchanged;
the only untracked file was this report). Not run: `make vuln licenses` (no dependency change). This report commit is
notes only: no second guard run.

apidiff: `golang.org/x/exp/cmd/apidiff` not installed; `go doc -all .` of the only exported package
(`sukramj.dev/go-hamapping`) at a scratch worktree of v0.11.0 against HEAD: **no difference** (worktree removed).

## What changed

- `internal/gen/gen.go`: `rowPortMaterializers` + FanControl; `rowPortConfig` (FanControl: FanModeSequence, SpeedMax,
  RockSupport, WindSupport); `g.initial` writes the initial/start_null lines per destination; a split cluster's
  declaration is `var start fancontroldef.Patch … b.rowPortsFanControl(&d, ci, start)`; `heldInitial` is the
  generator error.
- `rowports.go`: `fanSource` (state under a mutex, `FanState` a clone, `ApplyFanSettings` merges and emits nothing,
  `OnMatterValueChanged` subscriber list); `rowPortsFanControlApply` merges the patch and calls the subscribers when
  the state moved.
- `rows/fan.yaml`: `ports: row`; On removed from the three High lines, Smart from the Auto line, the three Smart-only
  lines and the RockSetting refusal line removed; comments updated. `rows/climate.yaml`: `ports: row` on the air
  conditioner's FanControl (no write line changed). `trace_test.go`: the `neverDelivers` entry of the removed
  RockSetting line dropped. `make generate`.

## Changed cites (for the Fable read)

`rows/fan.yaml` (row `fan`):
- replaced `go-fabric device/defaults_ports.go:64-68 @v0.31.0 (… generated server … the rows carry them)` by
  `go-fabric device/defaults_ports.go:59-87 @v0.31.0 (a FanControl with a StateSource, the row's port (ports: row), is served by the kit's fan server, which takes only FanModeSequence, SpeedMax, RockSupport and WindSupport from the declaration's Initial)`
- replaced `go-fabric cluster/spec/server.go:105-110,520-531 @v0.31.0 (a write of the value the server holds reaches no veto …)` by
  `go-fabric cluster/fan/fancontrol_server.go:415-459,744-760,1045-1051 @v0.31.0 (the kit's fan server reads FanMode and the settings from the port at every read; a FanMode write is resolved first, a write of the mode FanState reads reaches no veto, the row's write veto runs before the port is handed the settings, so the port's state has to follow Home Assistant)`

`rows/climate.yaml` (row `air_conditioner`), added (the `server.go` cite stays: it holds for the Thermostat):
- `go-fabric device/defaults_ports.go:59-87 @v0.31.0` (same text as the fan's)
- `go-fabric cluster/fan/fancontrol_server.go:649-682,744-760 @v0.31.0 (resolveFanMode before the row's write veto: the deprecated On resolves to High, Smart to Auto where the FanModeSequence offers Auto and to High otherwise; a write of the mode FanState reads reaches no veto)`

Code comments, new:
- `rowports.go` `fanSource`: `cluster/spec/fancontrol/server_gen.go:257-270,307-308`, `device/defaults_ports.go:59-87`,
  `cluster/fan/fancontrol_server.go:415-459`, `:649-682,744-786,1045-1051`, `cluster/fan/port.go:52-86`,
  `cluster/fan/fancontrol_server.go:1064-1079`, all `@v0.31.0`.
- `internal/gen/gen.go` `rowPortConfig`: `device/defaults_ports.go:59-87`, `cluster/fan/fancontrol_server.go:1007-1026`
  (SetAttributes: `spec.ErrNotHeld`), `@v0.31.0`.

## Differences from the brief

1. `rowPortsFanControl(&d, ci, start)` takes the port's starting state as a third argument (the brief: `(&d, ci)`);
   DoorLock keeps two.
2. No `rockSetter`/`airflowSetter`/`windSetter` methods on `fanSource`: with a `fancontroldef.StateSource` the kit wraps
   the port in its own `portSource`, which implements the three setters as `ApplyFanSettings` with a one-field Patch
   (`cluster/fan/port.go:52-86`); `fanSource.ApplyFanSettings` merges every field.
3. The generator error "a non-config Initial left in `Declare.Initial`" is a check over the generated declaration
   (`heldInitial`): the routing itself never leaves one, so the test drives the check directly with planted bodies
   besides the end-to-end split.
4. `rowPortsFanControlApply` notifies only when the applied patch moved the port's state (the lock marks every apply).
5. The fan row's `cluster/spec/server.go` cite was replaced as well (it named the generated server).

## Decisions

L0-1 (hold the resolved settings until the next state) and L0-2 (air conditioner in the same change) applied as briefed.
No new decision.

## Noted (brief): a FanMode outside the sequence

Probed in a scratch test (not committed): fan with PRESET_MODE, preset `auto`, no SET_SPEED (sequence OffHighAuto),
state `on` with `percentage` 50 → the kit server serves FanMode Medium (2). Its read check admits by the enum and the
Auto feature only, not by the sequence (`cluster/fan/fancontrol_server.go:415-421,462-474`). Same as before the port;
not reachable from a real Home Assistant state (brief). Register entry for the coordinator.

## Left out

`make vuln licenses` (no dependency change). No `by_design` candidate.

## Questions

None.

## Coordinator

- Cite read (Opus in the Fable role, owner rule 2026-11-24): every added or changed go-fabric cite OK at v0.31.0; the
  port rightly does not notify on `ApplyFanSettings` (the kit server bumps once and names the changed attributes,
  `cluster/fan/fancontrol_server.go:517-553`). Stale: `rows/climate.yaml`'s `cluster/spec/server.go:105-110,520-531`
  → `cluster/thermo/thermostat_server.go:1149-1156` (76eb4da; `make generate`, `make ci` 0).
- Full guard set at fb7d6fa: `make ci`, `race`, `test-386`, `cover-check fuzz-smoke`, `vuln licenses`, `generate`
  all 0, no drift.
- Register: **HM-P3-sup-66 CLOSED** — the v0.11.0 release run (`release-on-tag.yml`, run 46701774359,
  2026-12-01) succeeded. **L0-r1** (note, open): FanMode outside the sequence for an unreachable state (above).
