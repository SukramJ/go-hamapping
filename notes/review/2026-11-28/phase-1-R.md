# Phase 1 — unit R, the runtime

Reviewer R (Opus), 2026-12-01. Branch `review/p1` at `0b78722` (origin/main
`73ca8e5` + notes), read-only. Pins: go-fabric v0.31.0, go-ha-catalog v0.5.0,
home-assistant-matter-hub `664575a` (local clone, `git show`); matter.js not
consulted. Consumer go-ha2fabric at its working tree (pins go-hamapping v0.10.0).

Read whole: `plan.go`, `binding.go`, `value.go`, `options.go`, `row.go`,
`ports.go`, `rowports.go`, `measure.go`, `events.go`, `snapshot.go`,
`thermostat.go`, `doc.go`. Sampled in `rows_gen.go`: the OnOff handlers
(:120-190), the thermostat row (`climate/air_conditioner` :893-1125), the
FanControl and OnOff change hooks (:2580-2640), the `atLeast`/`atMost` calls,
the DoorLock row (:3378-3420), the parts (:462-480). go-fabric:
`cluster/thermo/setpoints.go`, `thermostat_typed.go:470-530`,
`thermostat_server.go:176-184`, `cluster/spec/thermostat/definition_gen.go:1982-1988`,
`endpoint/spec.go:164-196`, `device/lifecycle.go:397-421`. Consumer:
`internal/bridge/bridge.go:1205-1280`, `internal/adapt/adapt.go:241-271`.
Phase-0 register read; nothing below repeats it.

Probes (scratch copy, not in the repo):
`/tmp/claude-1000/-home-markus-Dokumente-GitHub/55ae82f4-7566-4476-9631-841e3b7f39fe/scratchpad/p1-R/repo/zz_probe*_internal_test.go`,
each run `go test -count=1 -run TestZZ<name> -v .`.

| ID | Sev | file:line | Claim | Reference line | M/I | Proposed fix |
| --- | --- | --- | --- | --- | --- | --- |
| HM-P1-state-01 | high | `options.go:116-121`, `options.go:151-152`, `thermostat.go:19-68`; rows `climate/air_conditioner`, `climate/thermostat` (no `MinSetpointDeadBand`) | A thermostat with `heat_cool` gets AutoMode with go-fabric's default deadband, 2.0 °C. `setpointsWithinLimits` holds setpoints to the limits but not to the deadband, so go-fabric's host `Set` assigns each setpoint and reconciles it: the cooling setpoint moves. Home Assistant low 21 / high 22 (also 22.5) is served as heating 21, **cooling 23**; low 20 / high 21 as 20 / 22. The Build-time repair also cuts MaxHeatSetpointLimit to max_temp − 2 and raises MinCoolSetpointLimit to min_temp + 2 (WARN `matter.thermostat.initial_setpoints_adjusted` on every such device), so `heat` at 34 °C is served as 33, `cool` at 8 °C as 9; a heat-only thermostat serves 34. A controller's next setpoint change then sends `temperature_range` with the moved companion back to Home Assistant (the change hook, `rows_gen.go:1105`): a setting the user never made. | go-fabric `cluster/thermo/thermostat_typed.go:500-509` (assign + `reconcile` per setpoint), `setpoints.go:338-347` (deadband violation), `:519-551` (`fixSetpointRange` moves the companion), `thermostat_server.go:176-183` (nil deadband = 20, range 0..127), `cluster/spec/thermostat/definition_gen.go:1982-1988` (constraint 0 to 12.7 °C, default 20) @v0.31.0; home-assistant-matter-hub `packages/backend/src/matter/behaviors/thermostat-server.ts:87-91` @664575a ("minSetpointDeadBand: 0 allows heat/cool setpoints to be equal") | M: `TestZZDeadband`, `TestZZHeatHigh` (`zz_probe_internal_test.go`, `zz_probe2_internal_test.go`) | Reference read first (Fable role under the Opus rule: matter.js and the spec on a 0 deadband). Then declare `Initial.MinSetpointDeadBand = 0` (`thermostatdef.Patch.MinSetpointDeadBand`, `server_gen.go:294`) wherever the row selects AutoMode, as the hub does; drop the `autoDeadband` check in `setpointBounds` (or derive it from the declared value). Red test: `heat_cool` 21/22 served as 21/22, `heat` 34 served as 34. |
| HM-P1-cmd-02 | low | `options.go:59-62`, `options.go:230-236` | The ModeSelect materializer's `ChangeToMode` answers success when the choice reaches no one: `send` drops `deliver`'s result. Phase 0 (cmd-20, decision 95) made every generated handler, the write veto and `LockInvoke` refuse an undelivered command; this hand-written handler was left out. With no `OnChange` set (or after `Close`) a controller's mode change succeeds and nothing reaches Home Assistant. | `binding.go:327-335` (`undelivered`), `rows_gen.go:139-141` (the generated shape) | M: `TestZZSelectUndelivered` (`ChangeToMode` with no OnChange: `err=<nil>`) | `send` returns `deliver`'s bool; the handler answers `b.undelivered(ci, contract.StatusInvalidCommand, "ChangeToMode")` on false. Red test beside `TestUndeliverableCommandIsRefused`. |
| HM-P1-state-03 | low | `rowports.go:206-215`, `rows_gen.go:3398-3418` (generated from `rows/lock.yaml`) | `IsLocked` says "observed false while the entity's state is not known (a null LockState)", but no state sets a null LockState: `unknown`, `locking`, `unlocking`, `opening` give `n == 0`, so `rowPortsDoorLockApply` is not called and the port keeps the last state. A lock `locked` → `unknown` is served as locked, observed. Masked today by the consumer, which marks `unknown` unavailable (consumer-12). | the code lines | M: `TestZZLockUnknown` (`locked`, `unknown`, `unlocking` → `locked=true observed=true`) | A state that is no lock state sets the port's state to nil (a `null` case for LockState in the row, or `rowPortsDoorLockApply` taking a nil LockState when `b.text` names none); the row part goes to unit T. |
| HM-P1-data-04 | low | `plan.go:459-476` | The endpoint's NodeLabel (`device.Options.Name`) is peer text that skips `cut`: ill-formed UTF-8 and C0/C1 controls pass into it (entity name `"Lamp\xff\xfe"`, `"Lamp\nForged line\a"`, `"Lamp\u0085x"` all reach `Options.Name` unchanged), while the vendor, the serial and the ModeSelect labels are cleaned (phase-0 data-21). go-fabric's `ComposeNodeLabel` cuts bytes only; ill-formed bytes go out as U+FFFD (3 bytes each), so a label within 32 raw bytes can exceed 32 on the wire. | go-fabric `endpoint/spec.go:171-196` (no UTF-8 or control handling), `cluster/spec/write.go:833-845` (`StringLength` counts U+FFFD) @v0.31.0 | M (pass-through, `TestZZLabel`); I (the wire length) | Run the name (and `devName`, `key`) through `cut`'s cleaning before `ComposeNodeLabel`; `FuzzCut`-style assertion on `Options.Name`. |
| HM-P1-api-05 | low | `plan.go:709-710` | `Rows()` returns a shallow clone: a consumer that edits `Rows()[i].Clusters[j]` (or a `When`, `Units`, `Enum` map) edits the live table every later `Map` reads. | the code line | M: `TestZZRowsAlias` (`rows[0].Clusters[0].Name` became `"MUTATED"`) | Document it as read-only, or deep-copy the exported fields (the closures stay shared). Unused by go-ha2fabric; phase 3 API pass may drop it instead. |
| HM-P1-doc-06 | note | `plan.go:187`, `plan.go:205-208` | "every entity gets a verdict", but a nil entity or one with a nil description is skipped without one. | the code lines | I | Doc: say so, or give it an Unmappable verdict (no key for a nil entity). |
| HM-P1-doc-07 | note | `plan.go:100-106`, `plan.go:620-627` | `Patch.Value` is documented as the typed `<cluster>def.Patch`; for a measurement rider it is the `float64` measurement and `Cluster` the measurement kind's name. | the code lines | I | Doc line on `Patch.Value`. |
| HM-P1-conc-08 | note | `plan.go:481-516`, `plan.go:583-592` | A failed `Build` leaves `built` false but `p.devices` and earlier bindings' `target` set: `DeviceFor` then returns a device of the failed build, and a second `Build` runs although "a plan builds once". The consumer discards the plan on failure (`bridge.go:1214-1243`), so nothing uses it. | the code lines | I | Reset `devices`/`target` on failure, or say in the doc that a refused plan is discarded. |
| HM-P1-conc-09 | note | `plan.go:695-707` | `Close` says "a command after Close reaches no one", but a later `OnChange` re-arms the handlers and write vetoes (only the change hooks are gone). | the code lines | I | Doc ("until OnChange is set again"), or a `closed` flag that `deliver` checks. |
| HM-P1-gen-10 | note | `plan.go:549-556` | `parts` passes the part's cluster index to the part's `declare`, whose helpers (`b.number`, `b.match` via `pick`, `b.row.Clusters[ci]`) index the **row's** clusters. Today's parts declare constants only (`rows_gen.go:462-480`), so it is latent; a part mapping that reads a value would read the wrong cluster. | the code lines | I | A generator guard (unit G) that refuses a part cluster with `Attributes`/`Initial` from a non-constant, or a part-aware binding. |
| HM-P1-state-11 | note | `options.go:266-273` | A select whose state names no option (`unknown`, a renamed option) is served with CurrentMode 0, the first option, as if chosen. Documented; ModeSelect's CurrentMode is not nullable. | the code lines | I | None, or a caveat on the row (unit T). |
| HM-P1-bound-13 | note | `snapshot.go:45-58`, `:62-97` | The snapshot bounds list lengths only; a map in `Extra` with many keys, or deep nesting, is copied whole at `Map`. | the code lines | I | Count map entries towards `maxListEntries` (phase 2 X1 to size it). |
| HM-P1-bound-14 | note | `value.go:403-415` | `atLeast`/`atMost` compare `int64(x)`; a `uint64` x above MaxInt64 compares as negative. No uint64 attribute uses them today. | the code lines | I | Compare in the bound's sign, or a generator guard. |
| HM-P1-consumer-12 | note (consumer) | go-ha2fabric `internal/adapt/adapt.go:270` | The consumer passes `Available: false` for `unknown` as well as `unavailable`: every `unknown` entity makes its device unreachable, so the runtime's null path (`binding.go:239-249`, numeric attributes set Null) is never reached through it, and state-03 is masked. | the code line | I | Lift-wave item in go-ha2fabric: `unknown` stays available (Value `"unknown"`); decide with state-03's fix. |

Checked and clean (no finding): `conv`/`clamp` saturation and the int64/uint64
edges; `toInt`/`toFloat`/`toText` on `json.Number`, pointers, non-finite values;
`convertIn` (log10 of ≤0 meets `Min`, NaN and ±Inf refused after the clamps);
`render`/`setPath` (keys are row data, controller values only as JSON values or
a whole raw payload); `derive` at CurrentY 0 (finite: `TestZZXY`); `emit` and
the generated undelivered refusal; locks (`p.mu` and `b.mu` never held across a
consumer callback, `measure.set` notifies outside its lock); event baselines
(cleared on unknown and on unavailable; a rider is only the battery
measurement, which has no events); the consumer's window before `OnChange`
(set after `Build`, before the node serves; phase-0 pre-69).

## Not read / not done

- matter.js not read (clone present, pin not checked out); state-01's fix
  needs the matter.js and spec read on a 0 deadband.
- `rows_gen.go` sampled, not read; the rows themselves are unit T's.
- No `fabrictest` end-to-end probe (controller writes through a node);
  `Close` with callbacks in flight and concurrent `Apply` left to phase 2 X3.
- Citation lines in comments (e.g. `events.go:163-164` cites core 2026.10.3,
  the pin is 2026.11.3) not checked: phase 3 cite.
- Held: none.
