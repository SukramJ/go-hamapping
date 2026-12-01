# Phase 2 X2 — held finding

Git-excluded. Probe in the scratch copy:
`/tmp/claude-1000/-home-markus-Dokumente-GitHub/9559ee4e-e0d0-4e10-9ae4-809a9aca2425/scratchpad/p2-X2/repo/x2_findings_test.go`
(`TestX2RefusedSetpointWriteIsNotDelivered`), sweep `x2_sweep_probe_test.go` (`TestX2SweepThermostat`, log
`/tmp/claude-1000/-home-markus-Dokumente-GitHub/9559ee4e-e0d0-4e10-9ae4-809a9aca2425/scratchpad/p2-X2/sweep.log`).

## HM-P2-cmd-51 (medium, M) — a refused setpoint write is handed to Home Assistant first

Where: the write lines `rows/climate.yaml:157-164` (heating outside Auto/Cool, cooling in Cool) and
`rows/water_heater.yaml:53` → generated `OnWrite` (`rows_gen.go:997` ff., `:1473`, `:6801`) → `binding.emit`
(`binding.go:308`) → `Plan.deliver`.

Claim: the setpoint write lines deliver from go-fabric's write veto, and the veto runs before the thermostat
server checks the setpoint against its limits. go-fabric `cluster/thermo/thermostat_server.go:1145-1170` @v0.31.0:
`ValidateWrite` (type and the int16 range only), then `s.veto.Check` (our `OnWrite`, which emits), then
`writeSetpoint`, which refuses a value outside Min/MaxHeat/CoolSetpointLimit with CONSTRAINT_ERROR. The
controller is answered CONSTRAINT_ERROR, nothing is stored, but the `model.Command` has already gone out.
(go-fabric's own doc, `cluster/spec/thermostat/server_gen.go:792-799` @v0.31.0, says the veto "runs behind the
server's own rules" — for the setpoint limits it does not; upstream question.)

Measured (entity limits 7–30 °C climate, 40–65 °C water heater):

| entity, mode | write | controller sees | `model.Command` |
| --- | --- | --- | --- |
| climate heat, heat+cool, off | OccupiedHeatingSetpoint 32767 / −32768 | 0x87 | `temperature 327.7` / `temperature -327.7` |
| climate cool | OccupiedCoolingSetpoint 32767 / −32768 | 0x87 | `temperature 327.7` / `-327.7` |
| climate heat | 3001 / 699 | 0x87 | `temperature 30` / `temperature 7` (rounded into range: applied by Home Assistant although refused) |
| water_heater eco | OccupiedHeatingSetpoint 32767 | 0x87 | `temperature 327.7` |

In Auto (the `writes: true` change lines) the same writes hand out nothing: the change notification comes after
the store, so the route that already exists does not have the defect.

Impact: climate — Home Assistant core refuses a temperature outside `min_temp`/`max_temp`
(`homeassistant/components/climate/services.py:105-111,150-153` @2026.11.3), so the out-of-range value stops
there; an in-range rounding (6.99 → 7.0) is applied while the controller was told it was refused. water_heater
— core has no range check (`homeassistant/components/water_heater/services.py:53-70` @2026.11.3: convert and
`async_set_temperature`), and the one consumer passes the number unclamped
(go-ha2fabric `internal/adapt/command.go:209-213` @origin/main), so a commissioned controller with Operate
privilege bypasses the water heater's 40–65 °C limits and hands the integration any value from −327.68 to
327.67 °C. Whether the device accepts it is the integration's; the limit the bridge advertises is not enforced.
Severity medium (hostile controller, real impact); the verifier may weigh it high for the water heater.

Proposed fix: deliver setpoint writes from the change notification (`change` lines with `writes: true`, as the
Auto lines already do; `changedOrWritten` reads the stored value after the server's limits), and drop the
`write:` setpoint lines; a standing test: every out-of-limit setpoint write of every thermostat row is
CONSTRAINT_ERROR with no `model.Command`. Upstream: ask go-fabric whether the veto should run after
`writeSetpoint`'s limit check (doc vs code). Consumer: clamp water_heater `temperature` to the entity's
`min_temp`/`max_temp` as defence in depth (lift wave).
