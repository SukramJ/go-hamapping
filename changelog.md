# Changelog

All notable changes to this project are documented here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/); versions follow
[Semantic Versioning](https://semver.org/).

## [Unreleased]

## [0.23.0] - 2027-01-02

### Changed

- **Breaking:** `Plan.OnChange` takes a function that returns an error. An error
  refuses the command or write: the controller hears the status of its
  `contract.StatusError`, `FAILURE` without one, and the device keeps its state.
  A light's or speaker's level cannot be refused.
- A colour and a setpoint are handed out before the server stores them
  (go-fabric's `ColorWriter` and `Sink`), so they can be refused as well. While
  no `OnChange` is set, and after `Close`, they are refused instead of answered
  with success. A level command that moves a coupled colour temperature hands
  out the colour temperature before the level.

### Added

- The diagnostic record names a command the host refused (`consumer-refused`).

### What a host must do

- Give the function of `Plan.OnChange` an error result: return nil for a command
  the daemon took, an error for one it cannot carry out, as while the entity's
  source is away. Without a use for it, `return nil` keeps the behaviour of
  0.22.0.
- Set `OnChange` before the devices are served, as before: without it a colour
  and a setpoint are refused now too.

## [0.22.0] - 2027-01-01

### Changed

- go-hamqtt `v0.46.0` → `v0.47.0` and go-ha-catalog `v0.6.2` → `v0.6.3`. The
  catalog's snapshot is Home Assistant 2026.12.4 with the same vocabulary;
  every citation of the two modules is pinned at the new versions.
- A `select` whose state names no option (`unknown`, an option it does not list)
  keeps its last mode, as `docs/by_design.md` says; it was served as the first
  option.
- Two entities for which `Options.StableKey` returns the same identity: the
  second is Unmappable, with a reason that names the first. go-fabric refused its
  endpoint before, after a verdict that called it mappable.

### Added

- README, "Upgrades and the way back", and the order of `Plan.Apply` around
  serving the devices. `docs/by_design.md`: what ends a timed unlock, and which
  button presses are none.
- `testdata/shape.txt` holds what fixed entities become (device type, clusters,
  features, commands), so a release that changes one shows it in review.

### What a host must do

- Apply the known states to the devices of a new plan before the node serves
  them, and once more after. Until the first state a replaced device reports
  initial values: a closed window as open.

## [0.21.0] - 2026-12-31

### Changed

- **Breaking:** `Map` takes the surface policies of the host's node first and
  returns an error: `Map(policies, dev, entities, opts...) (*Plan, []Verdict,
  error)`, with `policies` a go-fabric `surface.Policies`
  (`node.SurfacePolicies`). They name the Matter version, which the module does
  not choose: a row's device type is the one of that version, and `Plan.Build`
  gives every device, a part included, the policies (`device.Options.Surface`).
  Policies go-fabric does not accept are the only error, go-fabric's own —
  `surface.ErrNoVersion`, `surface.ErrUnsupportedVersion`,
  `surface.ErrLevelAboveVersion` — and then there is no plan and no verdict.
  An entity whose device type the version does not have is Unmappable, with a
  reason that names the version. Migration: `plan, verdicts, err :=
  hamapping.Map(policies, dev, entities, opts)` with the value the host gives
  `node.Config.Surface`, `node.SurfacePolicies{Version: node.Matter16}`.
- go-fabric `v0.47.0` → `v0.52.0`; a host moves to `v0.52.0` or later with it
  and names its Matter version. Every go-fabric citation is pinned at
  `v0.52.0`.
- A specification level in the policies (`Policies.Level`) that does not know
  an entity's device type is not in the verdict: `Plan.Build` returns a
  `*BuildError` with `surface.ErrWithheld`, whose `Owner` is the entity to
  leave out.
- The row format has `unless_switched_off` for a `change` line
  (`docs/rows.md`).

### Fixed

- A light that a level command switches off (MoveToLevelWithOnOff to the
  minimum, a step or a move down to it) stays off where the colour temperature
  is coupled to the level: the colour temperature was handed out after the OFF
  with `state: ON`. The brightness of the minimum is no longer handed out
  before the OFF.

### What a host must do

- Name the Matter version once and hand the same policies to its node and to
  `Map`; the node refuses a device of other policies.
- Handle the error of `Map`.

## [0.20.0] - 2026-12-30

### Changed

- go-ha-catalog `v0.6.1` → `v0.6.2` and go-hamqtt `v0.44.0` → `v0.46.0`. The
  catalog's snapshot is Home Assistant 2026.12.3 with the same vocabulary;
  every citation of the two modules is pinned at the new versions.
- An entity whose state is `unknown` no longer keeps the values of its last
  known state where the attribute can be null: a cover's lift and tilt
  positions (current and target, whatever its features), a valve's
  CurrentState and TargetState and the CurrentLevel of a light or a speaker
  read null, as a lock's LockState did. A position or level the state
  carries all the same is served. A controller shows such a cover or valve
  without a position instead of, for example, closed
  (`docs/by_design.md`, "An unknown state is null where the attribute can
  be null").
- A valve refuses an Open it cannot carry out as asked and hands out nothing:
  one that is to end by itself — with an `OpenDuration`, or without one while
  `DefaultOpenDuration` is set — with `FAILURE`, since Home Assistant's
  `open_valve` takes no duration, and one with a `TargetLevel` with
  `CONSTRAINT_ERROR`, since the row serves no Level feature. A write of a
  `DefaultOpenDuration` other than null is refused with `FAILURE` too, before it
  would make every plain Open fail. An Open without
  a duration, or with the duration null, opens as before. Every valve's
  verdict is now partial and names it: a host that shows or filters by
  `Verdict.State` sees `partial` where it saw `mappable`.
- A binary_sensor whose state is `unknown` is unreachable (Reachable false):
  its state is served in an attribute that cannot be null, which would go on
  reading a door closed or an alarm normal. The next known state makes it
  reachable again. `Plan.Apply` reports it as it reports an unavailable one,
  in `Patch.Reachable`. Every other entity stays reachable; a switch, a
  light, a fan, a climate, a water_heater, a vacuum, a select and a
  media_player keep the last value, and can be operated (`docs/by_design.md`,
  "A binary_sensor with an unknown state is unreachable").
- A lock whose state is a value the row does not name (an empty one, `none`,
  null, a word that is no lock state) reads LockState null, as an `unknown`
  one, instead of the last known state. A map state without a `state` key
  still leaves it.
- `Verdict.Reason` quotes a `min_temp` or `max_temp` given as a `json.Number`,
  and cuts it to 128 bytes, as it does one given as a string: `min_temp "21"
  is above max_temp "20"`. A Go number is written as before.
- A room air conditioner refuses a fan setting whose fan mode the entity does
  not list in `fan_modes`, with `CONSTRAINT_ERROR`, and hands out nothing:
  Home Assistant refuses such a `set_fan_mode`, which the controller had been
  told was a success. This includes the fan's off (FanMode Off, PercentSetting
  0) on an entity without a fan mode `off`; its power is OnOff. An MQTT climate
  that states no `fan_modes` has Home Assistant's default ones (auto, low,
  medium, high).
- On and Off of a `switch` and a `light` hand out what the controller asked
  for. A state applied at the same moment no longer turns an On into the OFF
  payload; an On or Off equal to the OnOff served is handed out while the
  entity's state is not known (none yet, `unknown`, unavailable) and while no
  state has confirmed the opposite command before it, where it was answered
  with success and dropped. While no `OnChange` is set, and after `Close`,
  one that would be handed out is refused with `INVALID_COMMAND` and the
  device keeps its state, where it was answered with success. The callback now runs before the
  server stores the value, and the endpoint's next OnOff command waits for it
  (`docs/by_design.md`, "On and Off reach a switch and a light also where
  nothing changes").
- The limits of the other commands that follow a change (a level, a colour, a
  setpoint) are stated in `Plan.OnChange`, the README and `docs/rows.md`.

### Fixed

- A climate whose state names an hvac mode it does not list, such as `cool`
  on one with `off` and `heat`, keeps its last SystemMode. `Plan.Apply`
  reported an error for the Thermostat and dropped the temperatures of that
  state with it.

### What a host must do

- Expect `partial` from every valve's `Verdict.State`; a host that takes
  `mappable` entities only leaves valves out from now on.
- Expect a binary_sensor to be unreachable while its state is `unknown`, and
  say so where the host explains why a device is not reachable.
- Set `Plan.OnChange` before its devices are served and leave it set until they
  no longer are: without it an On or Off is refused, where it was answered with
  success.
- Keep the `Plan.OnChange` callback short, as before: the next OnOff command of
  the endpoint now waits for it.
- go-fabric stays at `v0.47.0` or later, and the store keeps its schema. This
  module's own API is unchanged.

## [0.19.0] - 2026-12-24

### Changed

- go-fabric `v0.46.0` → `v0.47.0`; a host moves to `v0.47.0` or later with
  it. That release is about the controller half: links between devices
  (`controller/link`), what becomes of a request to a sleeping node
  (`Node.Delivery`), and the order in which a client reports `Reconnecting`
  and `Connected`. This module uses none of it, and the packages it does use
  are the same. Every go-fabric citation is pinned at `v0.47.0`.
- The source files name the go-hamapping authors ([`AUTHORS`](AUTHORS)) in
  their copyright line, and a file with a portion of another project gives
  that project's notice there; the row files (`rows/*.yaml`) have such a head
  too, and `rows_gen.go` gives the notices of the rows it is generated from.
  The API and what a controller or Home Assistant receives are unchanged.
- The reasons of a lock's `open` and of a camera without `STREAM` say what is
  not mapped and why, without a date. A host that compares
  `Verdict.Reason` with the old texts compares with the new ones.

### What a host must do

- Require go-fabric `v0.47.0` or later. The store keeps its schema.
- A host that also uses go-fabric's `controller/link` follows the breaks in
  go-fabric's changelog under `[0.47.0]`.
- This module's own API is unchanged.

## [0.18.0] - 2026-12-24

### Changed

- go-fabric `v0.44.0` → `v0.46.0`; a host moves to `v0.46.0` or later with
  it. The generator reads the constraint bounds of go-fabric's definitions
  as the expression trees they are now, where they were text up to
  `v0.45.0`; the generated rows are the same. What reaches Home Assistant is
  unchanged. A controller sees go-fabric's own changes; one of them meets
  every dimmable light and speaker: a Step of size 0 is refused, and so is
  a Move or Step with a rate while the level is not known. Every go-fabric
  citation is pinned at `v0.46.0`, and each one whose construct changed is
  read again.
- The `camera/camera` row states the Viewport: the whole sensor, as
  connectedhomeip's camera app does. A controller read an empty one up to
  go-fabric `v0.45.0`.

### What a host must do

- Require go-fabric `v0.46.0` or later and follow its changelog from
  `[0.45.0]` on. Its store moves to a new schema at the first start, and an
  older go-fabric refuses the store afterwards: take a backup before the
  update.
- This module's own API is unchanged.

## [0.17.0] - 2026-12-19

### Fixed

- A speaker served through a mute row (`media_player/speaker_mute`,
  `speaker_mute_fixed_volume`) states OnOff at every `Apply`: without
  `is_volume_muted`, which Home Assistant leaves out while the player is
  off, it is "not muted" (true), as home-assistant-matter-hub reads it.
  The row left OnOff unwritten before, so the endpoint served what the
  server held as the mute state: false ("muted") on a fresh endpoint, and
  after a re-plan at the same endpoint key from a power row (a speaker
  that lost `TURN_ON` and `TURN_OFF`) the power state go-fabric restored
  as the stored nonvolatile OnOff (#75).

### Changed

- go-fabric `v0.41.0` → `v0.44.0`. go-fabric's host callbacks and host
  entry points take a `context.Context` first (go-fabric issue 811); the
  generator and the runtime follow end to end — a generated command
  handler, write veto and change hook pass the context go-fabric hands
  them on to the consumer's callback, `Plan.Apply` passes its context to
  every typed `Set`, `MarkChanged` and `Record<Event>`, the row ports
  (DoorLock, FanControl) and the measurement source take the new port
  signatures, and the change notifications they raise carry the applying
  call's context. Every go-fabric citation is read again and re-pinned at
  `v0.44.0` (where go-fabric issue 811 moved a cited construct, the range
  follows it). What reaches Home Assistant and what a
  controller sees are unchanged.
- **Breaking:** `Plan.OnChange` and `Plan.OnDiscard` take a callback with
  the request's context first, as go-fabric's own callbacks do:
  - `func (p *Plan) OnChange(fn func(model.Command))` →
    `func (p *Plan) OnChange(fn func(ctx context.Context, c model.Command))`
  - `func (p *Plan) OnDiscard(fn func(Discard))` →
    `func (p *Plan) OnDiscard(fn func(ctx context.Context, d Discard))`

  `ctx` is the context go-fabric handed the mapping for the controller's
  request (the command handler, the write veto, the change hook, the lock
  port): the values of the node's `HandlerContext` and a tracing span
  reach the daemon's own work through it.
  - Migration: see What a host must do.

### What a host must do

- Require go-fabric `v0.44.0` or later and migrate to its context-first
  callbacks (its changelog, `[0.44.0]`).
- Give the functions passed to `Plan.OnChange` and `Plan.OnDiscard` a
  first parameter `ctx context.Context`, and pass it on to the work the
  callback starts (the daemon's command queue, its log calls), not
  `context.Background()`.

## [0.16.0] - 2026-12-15

### Added

- Sections for go-fabric's diagnostic reports:
  `DiagnosticSection(kind, plans)` returns the section source of a report
  kind, and `DiagnosticKinds()` the kinds it serves — `command` and
  `composition`. A host registers it on its node
  (`node.Node.AddDiagnosticSection`). A command report gets one section
  per entity on the endpoint: the row (`entry`), device type (`kind`),
  clusters, verdict, the options Map applied (`detail`) and the last
  eight commands the mapping refused or discarded (`refusal.N.cluster`,
  `command`, `kind` — `no-action`, `not-delivered`, `no-consumer`,
  `out-of-range`, `discarded` — `status`, `age`), the "why" go-fabric's
  public variant drops with the host's error text. A composition report
  gets a summary and one section per entity the plans decided on (changed
  endpoints first, then the entities not fully mapped; at most 256). The
  entity id, its name, the endpoint's label and the device's name are in
  attributes the public variant hashes (`entity`, `name`, `label`,
  `device`); the source name is `SectionSource` (`go-hamapping`).
  An entity in two live plans (a host's earlier plan kept while the node
  still serves its device) is listed and counted once, from the plan the
  node serves. A command report's window is measured on the report's own
  clock. go-fabric scrubs hashed values only from 3 characters up, so a
  name shorter than that can stay in a public report's free text.

### Changed

- go-fabric `v0.38.1` → `v0.41.0` (no break for this module). Every
  go-fabric citation is re-pinned at `v0.41.0`: no cited file changed
  between the two tags. The architecture guard admits go-fabric's
  `diagreport` (the section types `node.AddDiagnosticSection` takes).

## [0.15.3] - 2026-12-13

### Fixed

- A cover with no lift and no tilt feature (none of `OPEN`, `CLOSE`,
  `SET_POSITION`, `OPEN_TILT`, `CLOSE_TILT`, `SET_TILT_POSITION`, e.g.
  features 0 or `STOP` alone) no longer hands out a lift end Home
  Assistant rejects (`cover/services.py:21-45` and
  `helpers/service.py:780-790` at `2026.12.2`): UpOrOpen and
  GoToLiftPercentage 0 % are refused with `INVALID_COMMAND` instead of
  sending `payload_open`, DownOrClose and GoToLiftPercentage 100 % instead
  of sending `payload_close`; a position between stays refused with
  `FAILURE` (docs/by_design.md, "No threshold for a lift without
  SET_POSITION"). Lift covers, tilt-only covers and the tilt commands are
  unchanged.

### What a host must do

- Nothing but bump; a host no longer receives the open command
  (`payload_open`) or the close command (`payload_close`) for a cover
  without any lift or tilt feature.

## [0.15.2] - 2026-12-13

### Fixed

- A lift cover (any of `OPEN`, `CLOSE`, `SET_POSITION`) no longer hands
  out a lift end Home Assistant rejects (`cover/services.py:21-45` and
  `helpers/service.py:780-790` at `2026.12.2`): an end goes to the open
  or close command where the cover has `OPEN` / `CLOSE`, else to
  `set_position` 100 / 0 where it has `SET_POSITION`, else it is refused
  with `INVALID_COMMAND`. With `CLOSE` alone, UpOrOpen and
  GoToLiftPercentage 0 % are refused instead of sending `payload_open`;
  with `OPEN` alone, DownOrClose and GoToLiftPercentage 100 % instead of
  sending `payload_close`; with `SET_POSITION` but not `OPEN` (`CLOSE`),
  UpOrOpen (DownOrClose) is `set_position` 100 (0) instead of
  `payload_open` (`payload_close`) (docs/by_design.md, "No threshold for a
  lift without SET_POSITION"). Tilt-only covers, the tilt commands and
  GoToLiftPercentage of a cover with `SET_POSITION` are unchanged.

### What a host must do

- Nothing but bump; a host no longer receives the open command
  (`payload_open`) for a cover without `OPEN`, nor the close command
  (`payload_close`) for one without `CLOSE`; a cover with `SET_POSITION`
  but without `OPEN` (`CLOSE`) now receives `set_position` 100 (0) for
  UpOrOpen (DownOrClose), a method it already handles.

## [0.15.1] - 2026-12-13

### Fixed

- A cover with one of `CLOSE_TILT` and `OPEN_TILT` but neither the other
  nor `SET_TILT_POSITION` no longer hands out a tilt end Home Assistant
  rejects (`helpers/service.py:780-790` at `2026.12.2`): with `CLOSE_TILT`
  alone, a tilt-only cover's UpOrOpen and GoToLiftPercentage 0 % and any
  such cover's GoToTiltPercentage 0 % are refused with `INVALID_COMMAND`
  instead of calling `open_cover_tilt`; with `OPEN_TILT` alone,
  DownOrClose, GoToLiftPercentage 100 % and GoToTiltPercentage 100 % in
  the same way instead of calling `close_cover_tilt`
  (docs/by_design.md, "A tilt-only cover keeps Lift"). A cover with
  `SET_TILT_POSITION` is unchanged.

### What a host must do

- Nothing but bump; a host no longer receives `open_tilt` for a cover
  without `OPEN_TILT` and `SET_TILT_POSITION`, nor `close_tilt` for one
  without `CLOSE_TILT` and `SET_TILT_POSITION`.

## [0.15.0] - 2026-12-13

### Changed

- go-hamqtt `v0.43.0` → `v0.44.0`; go-ha-catalog `v0.5.0` → `v0.6.1`
  (Home Assistant snapshot 2026.12.2); go-fabric `v0.38.0` → `v0.38.1`.
  Every go-hamqtt and go-ha-catalog citation is pinned at the new
  version: the cited ranges of go-hamqtt `model/device.go` and
  `model/entity.go` and of go-ha-catalog's `data/*.json`, `gen_vocab.go` and
  `hacatalog.go` are at the same lines, so only the pin changed.
- Home Assistant core citations are pinned at `2026.12.2` (the catalog's
  snapshot; `2026.12.0` before). Every cited range reads the same in both
  exports.
- A cover's tilt follows its `open_tilt_position` and
  `closed_tilt_positions`, each resolved on its own where the cover states
  it not: from `tilt_start_angle` / `tilt_end_angle`, else open 100,
  closed `[0]` (`[100]` when open is 0): the tilt position is the closed share from open towards the
  closed end on its side (row func `tilt_closed`), a GoToTiltPercentage —
  and a tilt-only cover's GoToLiftPercentage, UpOrOpen and DownOrClose —
  goes from open towards the first closed end (`tilt_position`); fully
  open and fully closed call `open_cover_tilt` / `close_cover_tilt` where
  the cover has OPEN_TILT / CLOSE_TILT. The default ends map as before
  (100 − position). A command value's numeric `const` with a `func` is
  converted (docs/by_design.md, "A two-sided tilt folds onto one axis").

### What a host must do

- Bump go-fabric, go-hamqtt and go-ha-catalog with go-hamapping (go-fabric `v0.38.1`, go-hamqtt `v0.44.0`, go-ha-catalog `v0.6.1`).
- To fold a cover's tilt onto its own ends, put the cover's `open_tilt_position`, `closed_tilt_positions`,
  `tilt_start_angle` and `tilt_end_angle` state attributes into `Description.Extra`, as the other `extra.*` keys.
  A host that does not keeps the default ends, and with them the mapping of v0.14.0.

## [0.14.0] - 2026-12-12

### Changed

- go-fabric `v0.37.0` → `v0.38.0`. Every go-fabric citation was read again
  at `v0.38.0` and re-pinned: a range whose lines moved points at their new
  place, a range whose code changed at the code it now names.
- **Breaking (passed through):** `Patch.Value`, the typed
  `<cluster>def.Patch`, carries a nullable attribute as
  `*spec.Nullable[T]`; a null is that field set to
  `spec.NullOf`, no longer an id in `Patch.Null`, which go-fabric removes.
  A host that reads a patch's nullable field reads `.Null` / `.Value`.
- The generated rows set nullable attributes through `spec.ValueOf` and
  `spec.NullOf` and reach a cluster's typed server through
  `device.ServerOf` (go-fabric removes `<cluster>def.Wrap`). An apply
  for a cluster the device does not serve now returns
  `device.ErrClusterNotServed` in `Patch.Err` instead of panicking.
  `internal/arch` admits go-fabric's `cluster/spec` (the package of
  `spec.Nullable`) to the runtime's imports.
- The DoorLock row port implements `LockDoor`, `UnlockDoor` and
  `UnboltDoor` in place of `LockInvoke`; the emitted
  commands are unchanged.

### What a host must do

- Bump go-fabric with go-hamapping; read a nullable field of
  `Patch.Value` as `*spec.Nullable[T]`.

## [0.13.1] - 2026-12-10

### Fixed

- A tilting cover without `SET_TILT_POSITION` serves its tilt position
  unknown (null) again after a re-plan at the same endpoint key: the row
  now states CurrentPositionTiltPercent100ths and
  TargetPositionTiltPercent100ths null instead of leaving them to the
  server's initial null, which go-fabric `v0.37.0` replaces with the
  stored nonvolatile value (a cover whose `supported_features` went from
  240 to 112 served its last tilt, a regression of #44 in `v0.13.0`).

### Added

- The row format's `set_null: true` on an attribute mapping: the
  attribute is set null at every `Apply` for the entities its `when`
  matches (`docs/rows.md`).

### What a host must do

- Nothing but bump to `v0.13.1`.

## [0.13.0] - 2026-12-10

### Changed

- go-fabric `v0.36.0` → `v0.37.0`; Go 1.27.5. Every go-fabric citation
  is read again and re-pinned at `v0.37.0` (ranges that moved follow the
  code; the fan, door-lock and valve servers' cited ranges changed only by
  a logger, a context argument or the status-error helper).
- **Breaking (wire):** a bridged endpoint's `device.Options` carries
  `DeviceKey: device.KeyOf(uid)` (the Home Assistant device's UID; every
  endpoint and part of one device shares it, it never reaches the wire)
  in place of `DeviceAddress` and `ChannelAddress`, which go-fabric
  `v0.37.0` removes. go-fabric no longer derives a bridged endpoint's
  ProductName or ProductLabel from the device address, nor takes the
  node's VendorName, VendorID or ProductID: it serves them only when the
  host states them (issue #71).

### Added

- A bridged endpoint states the Home Assistant device's `model`, else its
  `model_id`, as BridgedDeviceBasicInformation ProductName, cut to 32
  bytes; a device with neither states none (`docs/by_design.md`, "A
  bridged endpoint's ProductName is the device's model"). VendorName
  stays the manufacturer; ProductLabel, VendorID and ProductID are not
  stated and so not served.

### What a host must do

- Require go-fabric `v0.37.0` or later together with this release.
- Read the grouping of a device's endpoints from
  `Endpoint.Options.DeviceKey` (compare with `device.KeyOf(device.UID())`)
  where the code read `Options.DeviceAddress`; `Options.ChannelAddress`
  is gone — the entity's address is `Endpoint.Key`.
- Expect the wire to change on a re-commissioned or re-read bridge: a
  bridged endpoint serves ProductName only when the device has a model,
  and no longer serves a ProductLabel, VendorID or ProductID, nor a
  VendorName when the device has no manufacturer. A controller that
  cached the old values may show the new ones after its next read.

## [0.12.1] - 2026-12-08

### Fixed

- The release notes of `v0.12.0` gain the section What a host must do
  (the migration of its `Verdict` change, step by step); the tag `v0.12.0`
  carried the migration only inline, so its release job did not publish
  it. The code is the same as `v0.12.0`; take `v0.12.1`.

## [0.12.0] - 2026-12-08

### Changed

- go-fabric `v0.32.0` → `v0.36.0`. go-fabric types the Matter identifiers
  (`datatype`) and removes the `eligibility` aliases of the verdict; the
  generator and the runtime follow end to end — cluster, attribute,
  command and event ids are `datatype.ClusterID`, `AttributeID`,
  `CommandID` and `EventID` in the generated table and the binding, and the
  row verdicts are `contract.EligibilityMappable`, `…Partial` and
  `…Unmappable`. `Plan.Build` hands its context to `device.New`; the
  binding reads a peer bound or a thermostat limit from its own server as
  the node itself (`contract.InternalSubject`). `internal/arch` admits
  `datatype` beside the facade. Every go-fabric citation is read again and
  re-pinned at `v0.36.0` (the content of `cluster/spec/write.go` cited
  there now lives in `cluster/specserver/write.go` and
  `cluster/spec/bounds.go`). What reaches Home Assistant and what a
  controller sees are unchanged.
- **Breaking:** `Verdict` embeds `contract.EligibilityVerdict` (was
  `eligibility.Verdict`, an alias go-fabric v0.36.0 removed): the embedded
  field is named `EligibilityVerdict` instead of `Verdict`, `DeviceType` is
  a `datatype.DeviceTypeID` (32 bits, was `uint16`) and `Clusters` a
  `[]datatype.ClusterID`. The promoted fields (`State`, `Reason`,
  `DeviceType`, `Clusters`) keep their names.
  - Migration: see What a host must do.

### What a host must do

- Require go-fabric `v0.36.0` or later (`datatype`, `contract.Eligibility*`).
- Compare `Verdict.State` with `contract.EligibilityMappable`,
  `contract.EligibilityPartial` and `contract.EligibilityUnmappable`
  instead of the `eligibility` constants.
- Write `v.EligibilityVerdict` where the code named the embedded `v.Verdict`;
  the promoted fields keep their names.
- Drop a `uint16(…)` conversion of `Verdict.DeviceType`, and take
  `Verdict.Clusters` as `[]datatype.ClusterID`.

## [0.11.2] - 2026-12-03

### Changed

- go-fabric `v0.31.0` → `v0.32.0`. go-fabric reports the OnOff switch a
  LevelControl "with On/Off" command makes as `contract.OriginCommand`
  (thingfabric/go-fabric#658), so the generated OnOff change hooks no
  longer carry the workaround that also took a switch-off outside the
  plan's own `Apply`: the `coupledOff` arm
  and the binding's `applying` counter are gone. What reaches Home
  Assistant is unchanged — a level command "with On/Off" to the minimum
  still hands out the switch-off, one to the current level the switch-on
  (`coupled_test.go`, red against go-fabric v0.31.0 without the arm).

## [0.11.1] - 2026-12-01

### Fixed

- A fan's FanControl answers the deprecated FanMode On and Smart with the
  mode they stand for (On High; Smart Auto where the fan offers it, else
  High) and reads that mode back until Home Assistant's next state; before,
  the written 4 or 6 was read back. The air conditioner's FanControl does
  the same and now sends `fan_mode` for On and Smart, which before were
  answered with success and no command. Both are served by go-fabric's fan
  server through a row port (`ports: row` on FanControl).

## [0.11.0] - 2026-12-01

### Added

- `SECURITY.md` (how to report a vulnerability, and the scope) and a
  "Security" section in the README: the Home Assistant data is peer data,
  the description is a snapshot at `Map`, the callbacks run inline.
- A carbon dioxide, PM2.5 or PM10 sensor reports its air quality: the
  AirQuality cluster now reads a grade from the measured concentration,
  graded the way go-fabric grades it (carbon dioxide Good, Poor or Very
  poor; PM2.5 and PM10 also Fair, Moderate and Extremely poor); before, it
  always read Unknown. The other air
  quality sensors (carbon monoxide, PM1, VOC, nitrogen dioxide, ozone,
  radon) still read Unknown, as in go-fabric. The concentration of these
  three sensors now states a measuring range of 0 to 100000.
- Rows may serve an endpoint from go-fabric's measurement source of a
  concentration class (`measurement:`, docs/rows.md).

### Fixed

- An RGB light (rgb, rgbw or rgbww without hs or xy) takes a controller's
  colour temperature: it goes out as `color_temp`, which Home Assistant
  turns into a colour; before, it was answered with success and reached
  no one. A light with `color_temp` and rgb serves its colour temperature
  and colour mode.
- A thermostat setpoint write outside the setpoint limits is refused and
  hands nothing out; before, the climate and water heater rows sent the
  out-of-range temperature to Home Assistant and then refused the write.
- A heat-only or cool-only climate's setpoint follows `temperature` in
  every mode, Off included; before, it kept the value of its own mode.
- A water heater refuses a SystemMode other than Off and Heat
  (CONSTRAINT_ERROR); before, it was answered with success and stored.
- A fan takes the deprecated FanMode On as High and Smart as Auto (with
  the preset `auto`) or High, and refuses a RockSetting other than
  LeftRight; before, Smart was stored and reached no one, On only turned
  the fan on, and any rock direction was sent as oscillation on.
- A fan's FanMode follows a fractional percentage (12.5 as 13, as
  PercentSetting); before, it kept the old speed.
- The row loader refuses a row file with a second YAML document and a
  `.yml` file in the rows directory; both were skipped without a word.
- A reading beyond what go-fabric accepts for an integer attribute is set
  at the bound it passed: the attribute's width less a nullable type's
  null value, narrowed by its constraint, including a bound that names
  another attribute (`colorTempPhysicalMinMireds`, `maxLevel`), read from
  the device at run time; a thermostat setpoint is held to the setpoint
  limits. Before, it was clamped to the Go type, which could hit the null
  value or a bound outside the constraint; go-fabric refused that and the
  attribute kept its last value (a temperature below −327.67 °C, a power
  or energy beyond 2^62, a target temperature above `max_temp`, a colour
  temperature outside the lamp's range).
- An integer attribute value (`supported_features`, an enum) that is not
  finite, not integral or outside int64's range is no longer read; it was
  truncated, and wrapped differently on 32-bit and 64-bit hosts.
- The generator runs on a 32-bit host (a 64-bit literal in a row).
- A command or attribute write a `handle` or `write` line meant to hand
  on but could not (the command does not apply to the entity, the value
  has no payload such as a `SystemMode` Home Assistant has no mode for,
  or no `OnChange` is set) is refused: `INVALID_COMMAND` for a command,
  `CONSTRAINT_ERROR` for a write, an error from the lock port's
  `LockInvoke`. It was answered with success and dropped. A `change` line
  without `OnChange` is still answered with success and reaches no one.
- `Plan.Close` also clears the `OnChange` and `OnDiscard` functions: a
  command after `Close` reaches no one (refused on a `handle` or `write`
  line, answered with success on a `change` line).
- A command none of whose row commands applies to the entity is refused
  with `INVALID_COMMAND` where the cluster must serve it (mandatory by its
  conformance; an optional one stays off the cluster), as a command the
  row meant but could not hand on already was: one rule (`docs/rows.md`,
  Commands). Before, go-fabric's own server answered it with success and
  nothing reached Home Assistant (a cover's `StopMotion` without `STOP`).
- The select's `ChangeToMode` refuses a choice that reaches no one
  (`INVALID_COMMAND`); it answered success.
- The endpoint's label (`Options.Name`) is cleaned as every other label:
  ill-formed UTF-8 becomes U+FFFD, control characters are dropped.
- A failed `Build` leaves no device behind (`DeviceFor` answers nil) and
  the plan does not build again; `OnChange` and `OnDiscard` after `Close`
  set nothing, so a command a `handle` or `write` line hands on stays
  refused after `Close`.
- A map in an entity's attributes with more than 1024 entries makes the
  entity Unmappable, as a list that long does.
- A ModeSelect label or a vendor or serial string drops control
  characters and replaces invalid UTF-8; an option with nothing printable
  is labelled by its position.
- A thermostat with the hvac mode `heat_cool` declares
  `MinSetpointDeadBand` 0, as home-assistant-matter-hub does: Home
  Assistant's setpoints are served as they are. Before, the 2.0 °C default
  moved the cooling setpoint away from the heating one (21/22 °C was
  served as 21/23 °C), cut the setpoint limits by 2 °C, and refused an
  entity whose `min_temp` and `max_temp` were closer than 2 °C.
- A pressure sensor in `bar` or `cbar` reads the right value; it read ten
  times too high (1.5 bar as 15000 hPa).
- A climate in `heat_cool` without `TARGET_TEMPERATURE_RANGE` keeps the
  thermostat's Auto mode with both setpoints at its `temperature`, and a
  setpoint change in Auto goes to `temperature`. Before, the setpoints
  showed the defaults and every change was a `temperature_range`, which
  Home Assistant refuses without the feature.
- `target_temp_low` and `target_temp_high` are the setpoints only in
  `heat_cool`; in `heat` or `cool` the setpoint is `temperature` even
  when the entity also states the range.
- A write of the other mode's setpoint (the heating setpoint while the
  climate cools, the cooling one while it heats) is kept by the
  thermostat and no longer sets Home Assistant's `temperature`. A
  climate without `heat` and `heat_cool` has only the cooling setpoint,
  which goes to `temperature` in every mode.
- A `SystemMode` write goes to the climate's `mode` only for an hvac mode
  the entity lists; another one is refused with `CONSTRAINT_ERROR`
  instead of sent to Home Assistant, which refuses it.
- A fan without `SET_SPEED` and without a `low` or `medium` preset
  serves FanModeSequence OffHigh (OffHighAuto with the preset `auto`):
  High turns it on, and so does any PercentSetting above 0 (Home
  Assistant refuses a percentage without `SET_SPEED`). It advertised Low
  and Medium it could not serve, and sent percentages that were lost.
- A fan's FanMode Low, Medium or High goes to the preset of that name
  when the fan has one, else, with `SET_SPEED`, to the percentage 33, 66
  or 100; a fan with one speed turns High on (OffHigh); otherwise the
  speed is refused. Before, a fan without presets
  refused the speeds it advertised, and one with other presets sent a
  preset Home Assistant does not know.
- A tv's Play, Pause, Stop and its Power, volume and mute keys go to Home
  Assistant only when the entity has the feature the service needs; else
  the command is refused with `INVALID_COMMAND` instead of answered with success.
- A speaker without `VOLUME_SET` (rows
  `media_player/speaker_fixed_volume` and
  `media_player/speaker_mute_fixed_volume`) shows its volume and refuses
  every LevelControl command with `INVALID_COMMAND`; the level moved and nothing
  reached Home Assistant.
- A lock whose state is `unknown`, `locking`, `unlocking` or `opening`
  has a null `LockState` (not observed); it kept the last state.

- A level command "with On/Off" that ends at the minimum
  (MoveToLevelWithOnOff 0, StepWithOnOff or MoveWithOnOff down) now turns
  the light off in Home Assistant too: the switch-off go-fabric makes on
  its own was not handed out, so the light stayed on at the lowest
  brightness while the controller showed it off. Likewise a "with On/Off"
  command to the level the light already holds turns it on.
- A light whose colour-temperature limits cross (`min_kelvin` above
  `max_kelvin`, `min_mireds` above `max_mireds`) gets them in order; before,
  every state update of its colour failed.
- A `min_temp` or `max_temp` that is not a number counts as missing (Home
  Assistant's default); before, the entity was mappable and its device was
  refused.
- Labels, the select description and the node label drop format
  characters (bidirectional overrides, zero-width space, byte order mark)
  and line or paragraph separators; the zero width non-joiner and joiner
  and the TAG characters of flag emoji stay.
- An event entity's older timestamp delivered again (a resync replay) is no
  longer a press; only a later timestamp is.
- A command field that is there but cannot be rendered (an enum value the
  row does not map) no longer leaves a partial payload: nothing is handed
  out. A field the request leaves out is still just left out.

- A colour-temperature light that states no limits gets Home Assistant's
  defaults (2000 K to 6535 K); before, it served an empty range and every
  colour temperature read as 0.
- A climate entity with heating and cooling, in off, dry or fan_only, reads
  its heating setpoint from `temperature`, where a heating write goes.
- An entity whose unit is a spelling Home Assistant rewrites (go-ha-catalog's
  `AmbiguousUnits`, most importantly the legacy micro sign of `µg/m³`,
  U+00B5) is read as the canonical unit (`μg/m³`, U+03BC) everywhere — the
  conversion, a row's unit condition, the unit a cluster declares: a PM1,
  PM2.5, PM10, VOC, carbon monoxide, nitrogen dioxide or ozone sensor
  spelled the old way maps, builds and grades as Home Assistant's own does;
  before, it was Unmappable.
- A reason or an error quotes at most 128 bytes of a peer's text (a unit,
  a device class, a key), marked `…` when cut; before, a megabyte unit
  made a megabyte reason.

### Changed

- `Map` reads each entity's description once, into a copy: a change to
  the description after `Map` has no effect on the plan (map again), and
  `Apply` decides each row condition once instead of per call. An entity
  whose description carries a list of more than 1024 entries, or whose
  key an earlier entity already has, is unmappable.
- A verdict's reason and a `BuildError` quote the entity's text (key,
  `device_class`, platform) with Go quoting.
- go-fabric `v0.31.0` (was `v0.30.0`), go-hamqtt `v0.42.0` (was
  `v0.41.0`) and go-ha-catalog `v0.5.0` (was `v0.4.0`). No mapping
  changes: the generated table is the same apart from its citations.
- go-ha-catalog's tables are decoded once per process. Since `v0.5.0`
  each of its `Load*` calls returns a deep copy, which `Plan.Apply` and
  every command would otherwise pay for each row condition on a catalog
  default or the feature flags.
- The rows' go-ha-catalog citations name their version (`@v0.5.0`) and
  point at that version's lines.
- Every go-fabric citation names go.mod's `v0.31.0` and that version's
  lines; connectedhomeip is cited at one pin, `6170af84`, and matter.js at
  `862ad75f`. `make cite` (in `make ci`) fails on a citation of go-fabric,
  go-ha-catalog or go-hamqtt that does not hold at go.mod's version and on
  any other pin; `make cite-check` checks the files and lines of the
  core, matter.js, home-assistant-matter-hub and connectedhomeip
  citations locally.
- The valve's caveat names what the row serves: the generated valve
  server without the Level feature (go-fabric's own valve server serves
  Level since `v0.31.0`; mapping the position is later row work).
- Every row cites its own lines, an unmappable one too, and the row loader
  refuses an unmappable row without `cites`.
- `golang.org/x/mod` (BSD-3-Clause) is a direct requirement, for a test
  only: the module zip leaves out `notes/`, now its own module.
- The water heater's caveat names the operation modes served as Heat; another
  one keeps `SystemMode`. The fan's preset caveat names the presets that
  are not mapped.
- The rows' Home Assistant citations point at `2026.11.3`'s lines (many
  moved to the components' `entity.py`); the climate and water heater
  limits are stated in Home Assistant's configured temperature unit.
- The row loader and the generator refuse more of what they would emit
  wrongly or drop (`docs/rows.md`, "The loader"): an unknown key in a
  feature, a platform other than the file's name or the catalog's,
  extras on an unmappable row, an initial's `state_in` and a literal's
  `when`, non-finite numbers, a method not in lower snake case, a
  constant name that is no identifier, a part that maps the entity, and a
  number whose go-fabric bound the generated code does not hold unless the
  row states `min` and `max`; a reference hold now reads a peer the same
  patch sets later. The row table names a `when`'s `options` and the
  caveats.

- `Build` after `Close` returns an error; `Close` is final.
- Documented: set `OnChange` before the devices are served (the README
  example does so now); a command a row delivers through a change line is
  answered success and reaches no one without `OnChange` or after `Close`;
  a callback may run once after `Close` returns; `Apply` is safe for
  concurrent use, its order per key is the caller's.

### Removed

- `Rows()`, `RideOnPrimary` and the exported row tree (`Row`, `Cluster`, `Attr`, `Command`, `Field`, `Value`,
  `Linear`, `Quantity`, `Measurement`, `Part`, `Caveat`, `Event`, `Feature`, `OptionList`, `When`, `Set`) are no
  longer exported. **Migration:** the table is documented in `docs/rows.md` and its source is `rows/*.yaml`; a
  host reads a row's id from `Verdict.Row` and `Endpoint.Row`, which are unchanged. No known consumer uses them.

### What a host must do

- Expect the `sensor/carbon_dioxide`, `sensor/pm25` and `sensor/pm10`
  endpoints to be served by go-fabric's measurement source: `Apply`
  returns `Patch{Cluster: "Carbon Dioxide" | "PM2.5" | "PM10", Value:
  float64}` instead of the concentration cluster's typed patch — `Value`
  nil when the state holds no reading (`unknown`, `unavailable`, no
  number), never 0 (the same now holds for a riding
  battery's PowerSource patch, which carried 0 for no reading since
  v0.10.1) —
  `Endpoint.Declarations` carries `device.Measurement`, and the device's
  `Server` and typed accessors answer nil for AirQuality and the
  concentration cluster.
- Expect the AirQuality FeatureMap of an existing carbon dioxide, PM2.5 or
  PM10 endpoint to change once on upgrade: 0x4 (VeryPoor) for carbon
  dioxide, 0xF (Fair, Moderate, VeryPoor, ExtremelyPoor) for PM2.5 and
  PM10, where it was 0.
- Set `OnChange` before the devices are served, and expect refusals where
  a controller saw success: a command or write a `handle` or `write` line
  cannot hand on — the entity lacks the feature, the value has no
  payload, no `OnChange` is set, or the plan is closed — is answered
  `INVALID_COMMAND` (a command) or `CONSTRAINT_ERROR` (a write), and the
  lock port's `LockInvoke` returns an error. A
  command or write a `change` line delivers is answered with success and
  reaches no one without `OnChange` or after `Close`.
- Expect two new row ids in `Verdict.Row` and `Endpoint.Row`:
  `media_player/speaker_fixed_volume` and
  `media_player/speaker_mute_fixed_volume`, a speaker without
  `VOLUME_SET`.
- Expect `Map` to make an entity Unmappable whose key an earlier entity
  already has, or whose description carries a list or a map of more than
  1024 entries.
- Do not `Build` after `Close`: it returns an error.
- Map again after a failed `Build`: the plan is spent, and a second
  `Build` returns an error.
- Map again after an entity's description changes: `Map` keeps a
  snapshot of each description, and a later change to the entity's
  description has no effect on the plan.
- Serve `color_temp` on the RGB light rows (rgb, rgbw or rgbww without hs
  or xy): a controller's colour temperature goes out as the light's JSON
  command with `color_temp`, which Home Assistant turns into a colour.
- Read the table from `docs/rows.md` (its source is `rows/*.yaml`), not
  from `Rows()`, which is no longer exported (Removed).

## [0.10.1] - 2026-11-29

### Changed

- go-fabric `v0.30.0` (was `v0.28.0`). Its one incompatible change since
  `v0.28.0`, the value of `schema.SchemaSnapshotSHA256` (`v0.29.0`), is
  not read here; no row declares MatterScheduleConfiguration or names the
  extension `BD-chip-Thermostat-Schedules`, which `v0.29.0` retires. The
  rows and the API are unchanged. A host building with this release takes
  go-fabric `v0.30.0` at least, with that release's behavioural changes
  (go-fabric's changelog, `[0.29.0]` and `[0.30.0]`).

## [0.10.0] - 2026-11-27

### Added

- `WebRTCSessionEviction`: an optional interface of the host object a
  camera's `Options.Ports` returns, beside `WebRTCSessionBounds`. Its
  `WebRTCSessionEviction() (idle time.Duration, acrossFabrics bool)` is
  copied unchanged into the WebRtcTransportProvider declaration as
  `EvictIdle` and `EvictAcrossFabrics` (a zero idle evicts nothing; `EvictAcrossFabrics` only extends a positive one), only
  together with the host's `ProviderPort`; no relation to the bounds is
  checked, and go-hamapping sets no default. A negative `idle` fails
  `Plan.Build` with a `*BuildError` wrapping go-fabric's
  `camera.ErrNegativeEvictIdle`. A host implementing neither interface
  builds the same declaration as at v0.9.0 (thingfabric/go-ha2fabric#83).

### Changed

- go-fabric `v0.28.0` (was `v0.27.0`), for the kit's eviction at the
  WebRTC session bounds. go-fabric reports no incompatible change against
  `v0.27.0`; none was needed here.

## [0.9.0] - 2026-11-26

### What a host must do

- Serve a new command method on `cover`: `MethodStopTilt` (`stop_tilt`)
  calls `cover.stop_cover_tilt` without data; the payload is a constant.
  A cover with STOP_TILT and no STOP now hands StopMotion out as this
  method instead of answering it with success and handing out nothing; a
  cover with STOP keeps `stop_cover` (#43).
- Serve a new command method on `climate`: `MethodTemperatureRange`
  (`temperature_range`), a JSON object `{"target_temp_low": …,
  "target_temp_high": …}` in the entity's unit. Map it to **one**
  `climate.set_temperature` with both values, which Home Assistant takes
  only together. It replaces `MethodTemperatureLow` and
  `MethodTemperatureHigh` in heat_cool (SystemMode Auto) and carries the
  pair the thermostat holds after its deadband adjustment; a write request
  with both setpoints yields two, the last with both written values.
  Outside heat_cool a setpoint is `MethodTemperature` as before (#39).
- Expect a `cover` without SET_POSITION to be served with
  PositionAwareLift: a controller's GoToLiftPercentage of 0 % reaches the
  host as `payload_open` (or `MethodOpenTilt` on a tilt-only cover), of
  100 % as `payload_close` (or `MethodCloseTilt`); any position between is
  refused with FAILURE and reaches no host. Before, any non-zero
  percentage closed. The same holds for a tilting cover without
  SET_TILT_POSITION, now served with PositionAwareTilt: GoToTiltPercentage
  0 % is `MethodOpenTilt`, 100 % `MethodCloseTilt`, a tilt between is
  refused with FAILURE (#44).

### Added

- `StableKey(dev, e, opts...)`: the stable key `Map` gives an entity's
  endpoint (`Endpoint.Options.StableKey`) — the device UID, `/` and
  `Options.StableKey`'s identity or the entity's key — so a consumer can key
  what it keeps about an endpoint without a plan. `Map` derives its keys
  through it, with the same options merge (#40).
- `BuildError.Owner`: the key of the entity whose declarations go-fabric
  refused — `Key` or one of `Riders`. It is measured, not parsed from
  go-fabric's error: `Build` builds the refused endpoint again from the
  primary's own declarations, then adds each rider's in `Riders` order, and
  names the first whose addition is refused. When no rider isolates the
  refusal, and for a refused part, it is `Key`. A consumer drops `Owner` and
  maps the rest again. `Error()` is unchanged (#46).
- `WebRTCSessionBounds`: an optional interface of the host object a
  camera's `Options.Ports` returns. Its `WebRTCSessionBounds() (total,
  perFabric int)` is copied unchanged into the WebRtcTransportProvider
  declaration as `MaxSessions` and `MaxSessionsPerFabric` (0 is no bound),
  only together with the host's `ProviderPort`; a negative bound fails
  `Plan.Build` with a `*BuildError` wrapping go-fabric's
  `camera.ErrNegativeMaxSessions` (#50).

### Changed

- **Breaking:** `MethodTemperatureLow` and `MethodTemperatureHigh` are gone:
  no row emits them. In heat_cool a setpoint write, a deadband-adjusted
  write and a SetpointRaiseLower are one `MethodTemperatureRange` each
  (before: one `temperature_low` / `temperature_high` per attribute from
  the write veto, before the deadband adjustment, and two for a
  SetpointRaiseLower Both). The row format has `writes: true` on a
  `change` and a method `doc` (`docs/rows.md`) (#39).
- `cover`: every cover serves PositionAwareLift, as home-assistant-matter-hub
  does. Without SET_POSITION the lift position is the state's — `closed`
  100 %, `open` 0 %, `opening` / `closing` unknown — unless the state carries
  `current_position`, and GoToLiftPercentage moves only fully open or
  closed (see What a host must do; `docs/by_design.md`). A `window` cover is
  Rollershade / RollerShade with Lift alone and TiltBlindLift / Unknown with
  Tilt (was Unknown / Unknown); only the tilting window keeps a caveat.
  Every tilting cover serves PositionAwareTilt; without SET_TILT_POSITION
  its tilt position is unknown (null). **On upgrade the FeatureMap of an
  existing cover endpoint changes once**: a cover without SET_POSITION
  gains PositionAwareLift, a tilting one without SET_TILT_POSITION gains
  PositionAwareTilt, and a controller sees the new FeatureMap with its
  position attributes and GoTo commands (#44).
- `climate` / `water_heater`: a missing `min_temp` or `max_temp` is read
  as Home Assistant's own default for the entity — 7 / 35 °C for a climate,
  110 / 140 °F for a water heater — instead of go-fabric's Thermostat
  default (the row format's new `absent` value). `Map` calls such an entity
  Unmappable, with a reason naming both bounds, when go-fabric could not
  build its setpoint limits: the lower above the upper (now also when one
  of them is the default; compared as the int16 hundredths go-fabric is
  given), or, with the hvac mode `heat_cool`, a span below the 2.0 °C
  heat/cool deadband. Before, both shapes were mappable and failed
  `Plan.Build`. A climate with `min_temp` alone now gets AbsMax 35 °C
  (was go-fabric's 30 °C); a water heater with `max_temp` below 43.33 °C
  alone is Unmappable, as the Home Assistant entity states (#45).
- The row format has `refuse: <status>` on a `handle`: the command is
  answered with that Interaction Model status (`FAILURE`) when its `if`
  holds, and nothing is handed out (`docs/rows.md`) (#44).
- go-fabric `v0.27.0` (was `v0.26.0`). No API change here and no other
  module in the graph moved; the bump alone leaves the generated rows
  unchanged. One of its
  changes reaches a plan: `node` refuses an endpoint whose tree holds a part
  whose key is nil or renders empty with `node.ErrNoStableKey` at `Add` and
  `Replace`.
- The primary endpoint no longer depends on the order of the entities:
  `Map` orders `Plan.Endpoints` by stable key (`StableKey`, compared
  byte-wise; the key breaks a tie), so `Endpoints[0]` — the primary — is the
  mapped entity with the smallest stable key among those whose row does not
  ride, and a primary's `Riders` follow the same order. Permuting the input
  yields the same plan; the verdicts still follow the input order. **On
  upgrade a rider can move once**: a device whose primary was the first
  mapped entity in the consumer's order gets the one with the smallest
  stable key, and its battery rides there from then on (#41).

## [0.8.0] - 2026-11-26

### Changed

- **Breaking:** the module path is now `sukramj.dev/go-hamapping` (was
  `github.com/SukramJ/go-hamapping`). Update imports and `go.mod`; the vanity
  path resolves to the same repository.
- Dependencies moved to their vanity paths: `sukramj.dev/go-hamqtt` v0.41.0
  and `sukramj.dev/go-ha-catalog` v0.4.0 (was a pseudo-version after v0.3.1).
  The generated rows are unchanged.

## [0.7.1] - 2026-11-24

### Changed

- go-fabric `v0.26.0` (was `v0.25.0`). No API change here; two of its
  changes reach a plan: `device.Device.AddPart` refuses a duplicate part
  key with `node.ErrDuplicateKey`, and `node`'s batches judge a key
  refusal against their end state.
- The generated row code emits a row's events through the typed server's
  `Record<Event>`, on the endpoint the server is mounted on, instead of
  the deprecated `Emit<Event>` with the device's endpoint number; the
  events and their endpoint are unchanged.

## [0.7.0] - 2026-11-24

### What a host must do

- Serve two new command methods on `cover`: `MethodOpenTilt`
  (`open_tilt`) calls `cover.open_cover_tilt`, `MethodCloseTilt`
  (`close_tilt`) calls `cover.close_cover_tilt`, both without data; the
  payload is a constant and carries nothing the service needs. A
  tilt-only cover's UpOrOpen and DownOrClose now arrive as `MethodTilt`
  with `100` / `0` (`set_cover_tilt_position`) or as these methods, no
  longer as the command binding's `payload_open` / `payload_close`.

### Added

- `BuildError`: `Plan.Build`'s refusal of one endpoint is a
  `*BuildError{Key, Row, Part, Riders, Err}`; `Error()` keeps the text
  of before, `Unwrap()` reaches go-fabric's error. A host can drop the
  refused entity and build its device's other entities again.
- Methods `open_tilt` and `close_tilt` (above).

### Fixed

- A cover with tilt builds: Type TiltBlindLift and the EndProductType its
  device class allows under Lift and Tilt (blind and none InteriorBlind,
  shade SheerShade, shutter ExteriorVenetianBlind, curtain
  VerticalBlindStripCurtain, awning Unknown); before, go-fabric refused
  every cover with tilt but garage, gate, door, damper and window.
- A tilt-only cover (no OPEN, CLOSE, SET_POSITION) routes its lift
  commands to its tilt; GoToTiltPercentage without SET_TILT_POSITION
  opens the tilt at 0 and closes it otherwise. Home Assistant refused
  the services sent before.
- A climate or water_heater entity that states a `min_temp` above its
  `max_temp` is unmappable with a reason (the bounds are not swapped);
  before it was mappable and refused by go-fabric ("setpoint
  configuration cannot be fixed").
- A select with 256 options is unmappable (ModeSelect holds at most 255
  modes); before it was mappable and refused by go-fabric.
- ModeSelect labels that repeat after the 64-byte cut, or equal options,
  are numbered " (n)" within 64 bytes.

## [0.6.0] - 2026-11-23

### Added

- A bridged endpoint's BridgedDeviceBasicInformation `SerialNumber` is the
  Home Assistant device's `serial_number`, the same on every endpoint of
  the device, cut to 32 UTF-8 bytes between two characters; a device
  without one (or with a blank one) states none (issue #37). Since go-fabric
  v0.23.0 nothing is derived when the host states none, so controllers saw
  no serial number for a bridged device. For a bridge already
  commissioned, the fixed attribute appears where none was served
  (`docs/by_design.md`).

## [0.5.0] - 2026-11-23

### What a host must do

- Import go-fabric from its new module path: `github.com/SukramJ/go-fabric/...`
  becomes `thingfabric.dev/go-fabric/...` (go-fabric v0.25.0 is v0.24.1
  under the new path). go-hamapping's API carries go-fabric types
  (`Plan.Build` returns `[]*device.Device`, `Endpoint.Type`,
  `Endpoint.Declarations`), so a host moves to the same path and to
  go-fabric v0.25.0 together with this version.
- Compare device types by ID, not by pointer: since go-fabric v0.23.0
  `device.<Name>Type()` and `device.Lookup` return copies, so
  `Endpoint.Type == device.FanType()` is false; use
  `Endpoint.Type.ID == device.FanType().ID`.
- Read `Patch.Err` on a reachability patch: it carries what
  `Device.SetReachable` returned (an error since go-fabric v0.23.0).

### Added

- Row format: an attribute line's `enum` may map a key to `null`, which sets
  a nullable attribute null; a later line's value replaces it
  (`docs/rows.md`).

### Changed

- go-fabric `v0.25.0` under `thingfabric.dev/go-fabric` (was
  `github.com/SukramJ/go-fabric v0.22.2`); no deprecated go-fabric
  identifier is used, tests included. What v0.23.0 and v0.24.x change for a
  row is below; BooleanState's ChangeEvent on by default, a bridged
  device's SerialNumber no longer derived and cover positions starting null
  come from go-fabric and need nothing here.
- Labels and descriptions of a select are cut to 64 UTF-8 bytes between
  two characters (was 64 UTF-16 units): go-fabric counts a string's bytes
  since v0.24.0, and a non-ASCII option label within the old count failed
  `Plan.Build`.
- A device's manufacturer is cut to 32 UTF-8 bytes between two characters
  before it becomes `Options.Vendor`: go-fabric refuses a longer one since
  v0.23.0 instead of cutting it, and `Plan.Build` failed.

### Fixed

- Fan: FanMode follows a running fan's percentage (1–33 Low, 34–66 Medium,
  67–100 High; High when on without one), PercentSetting is null under
  the preset auto and 0 when the fan is off. Before, a fan on without a
  preset held FanMode Off; since
  go-fabric v0.23.0 a write of the held value reaches no handler, so a
  controller's FanMode Off on such a fan sent no command.
- Air conditioner: PercentSetting and PercentCurrent follow the fan mode
  (off 0, low 33, medium 66, high 100 — the PercentSetting connectedhomeip's
  fan control gives a FanMode), so a controller's write is no longer dropped
  because the server still held a setting Home Assistant had since left.
  Under fan mode auto PercentSetting is null, as there; PercentCurrent
  keeps the last speed.

## [0.4.12] - 2026-11-12

### Changed

- go-fabric `v0.22.2` (was `v0.22.1`, patch): the dependency only — its fix
  is in the nested `ble/esphome` module (go-fabric PR 512), which is not
  imported here; the root module carries no code change.

## [0.4.11] - 2026-11-12

### Changed

- Built with Go 1.27.4: `GO-2026-6859` (`net/http`, fixed in 1.27.4); `go.mod`, the workflows and the Dockerfiles move together.
- go-fabric `v0.22.1` (was `v0.21.0`). What `v0.22.0` carries for a host: BLE and
  Wi-Fi commissioning on the device side (`contract.BLEPeripheral`, `node.Network.BLE`, `node.Network.WiFi.Driver`,
  the nested `wifi/wpasupplicant` module); `fabrictest.UseWiFiCommissioning`
  is removed; the mDNS responder joins interfaces that come up after start;
  the controller's pairing timeout bounds the search only. None touches a
  row or its tests; the rows, their citations at `v0.18.0` and the
  generated table are unchanged.
- go-fabric `v0.22.1` (patch): the dependency only — its fix in
  `client/peer` (go-fabric issue 507) is controller-side and not imported here.

## [0.4.10] - 2026-11-10

### Changed

- go-fabric `v0.21.0` (was `v0.20.0`). What it carries for a host: the
  controller serves diagnostics (the new package `diag`, which `node`'s
  diagnostic types now alias, with no source change for a consumer); the
  reconnect residuals of go-fabric#488 (a peer learns its proven operational
  host from discovery, a link-local address leaves the service on every
  interface); BlueZ reports the ATT_MTU exchange; the CommodityTariff server
  reads its declared `TimeSource` inside a node again. None touches a row or
  its tests; the rows, their citations at `v0.18.0` and the generated table
  are unchanged.

## [0.4.9] - 2026-11-10

### Changed

- go-fabric `v0.20.0` (was `v0.19.1`). What it carries for a host: the
  fabric-leaving flush (`Node.FactoryReset`, `Node.RemoveFabric`) sends the
  Leave event and the attributes owed as one report and waits at most 500 ms
  for its answer (0.19.2); the controller reconnects to a node through the
  host its last session proved, so a border router answering a Thread node's
  instance with its own host no longer delays every reconnect (0.20.0).
  Neither touches a row or its tests; the rows, their citations at `v0.18.0`
  and the generated table are unchanged.

## [0.4.8] - 2026-11-09

### Changed

- go-fabric `v0.19.1` (was `v0.18.0`). What it carries for a host: every
  device-side reader of real time on the node's UTC, `Node.SetNodeLabel`,
  the mDNS interface allow-list, a session's datagrams handled in arrival
  order, the acknowledgement pump idle while nothing is owed (a `fabrictest`
  site on a fake clock moves to the next real deadline) and a bounded
  `fabrictest` quiet-period check (0.19.0); the camera's Answer before the
  requestor holds the session (0.19.1). None of the breaks below the facade
  touches a row or its tests; the rows, their citations at `v0.18.0` and the
  generated table are unchanged.

## [0.4.7] - 2026-11-08

The lock as the DoorLock server's actuator; a handle on the cluster's state
(go-hamapping #23, #24).

### Added

- `ports: row` on a cluster: the kit's server runs on a port the row itself
  serves, runs the controller's commands and asks the row to act; the
  row's `handle` commands are those actions (`rowports.go`,
  `docs/rows.md` Ports). DoorLock's StateSource is the first.
- `if: {state: <Attribute>, in|not_in: […]}` on a command: the condition
  reads the cluster's current state when the command arrives, beside
  `field` (`docs/rows.md` Commands).

### Fixed

- A lock's UnlockWithTimeout relocks when the timeout is up (#23): the row
  is go-fabric's DoorLock server's actuator, so the server keeps the
  auto-relock timer and asks the row to lock through it; LockState is the
  entity's state through the row port — null until known, NotFullyLocked
  for jammed — and a command changes it only once Home Assistant reports
  it (`rows/lock.yaml`, `docs/by_design.md`). AutoRelockTime works the
  same way.
- Toggle on `media_player/speaker_mute` calls `volume_mute` with the
  inverse of the plug's OnOff instead of being discarded (#24).

## [0.4.6] - 2026-11-08

Every command of an entity-run cluster is bound; a discard is visible
(go-ha2fabric #51).

### Added

- `discard: true` on a `handle` command: the command is answered with the
  cluster's success and handed to the new `Plan.OnDiscard` (`Discard`:
  entity, cluster, command) instead of `Plan.OnChange`, so a daemon can
  log what a controller asked for and the entity has no action for
  (`docs/rows.md`, Commands).
- `MethodToggle` (`toggle`).
- The rule, held by every row test through the rig: a cluster whose
  commands the entity runs (`handle`, no `change`) binds every command the
  device accepts — the served AcceptedCommandList names only handled or
  discarded commands (`bindsEveryCommand`, `table_test.go`).

### Fixed

- Off, Toggle, OffWithEffect, OnWithRecallGlobalScene and OnWithTimedOff on
  a `button`, `script`, `scene` or `automation` plug fell to go-fabric's
  OnOff server: answered with success, no service call, no trace — and
  Toggle stored OnOff true (go-ha2fabric #51). The on family now activates
  (press, `turn_on`, `trigger`), the off family is discarded through
  `Plan.OnDiscard` (`rows/button.yaml`, `rows/script.yaml`,
  `rows/scene.yaml`, `rows/automation.yaml`, `docs/by_design.md`).
- Toggle on `climate/air_conditioner`, `media_player/speaker` and
  `media_player/video_player` is `toggle` (`climate.toggle`,
  `media_player.toggle`, 2026.10.3); on `media_player/speaker_mute` it is
  discarded (no service toggles mute). UnlockWithTimeout on
  `lock/door_lock` unlocks, as UnlockDoor; the relock after the timeout is
  left open.

## [0.4.5] - 2026-11-08

### Added

- Rows for Home Assistant's `script`, `scene` and `automation`: each is an
  OnOffPlugInUnit whose OnOff always reads off and whose On calls
  `script.turn_on`, `scene.turn_on` or `automation.trigger` (the new
  `MethodTrigger`), as home-assistant-matter-hub serves them
  (`rows/script.yaml`, `rows/scene.yaml`, `rows/automation.yaml`,
  `docs/by_design.md`). go-ha2fabric showed scripts exposed to Assist as
  "no row for platform script".

## [0.4.4] - 2026-11-07

### Fixed

- A cover without `SET_POSITION` or `STOP` no longer gets
  `set_cover_position` or `stop_cover` calls, which Home Assistant refuses
  with `ServiceNotSupported` (go-ha2fabric #42). `StopMotion` is handed
  out only with `STOP`; without `SET_POSITION`, `GoToLiftPercentage` follows
  matter.js's fallback for Lift without PositionAwareLift: 0 opens the
  cover, any other value closes it (`rows/cover.yaml`).

## [0.4.3] - 2026-11-07

### Changed

- go-fabric `v0.18.0` (was `v0.17.0`). What a row sees: the device kit
  mounts `cluster/sensing.Occupancy` for OccupancySensing, which emits
  OccupancyChanged only with the OccupancyEvent feature; the motion and
  occupancy rows declare PassiveInfrared and Other without it, so their
  FeatureMap stays `0x2` and `0x1` (the new `0x202` default belongs to
  `cluster/measurement`'s projected server, which no row uses).
  `cluster/light.ColorControlServerConfig` is no longer comparable; no row
  or test compares one.

## [0.4.2] - 2026-11-05

### Changed

- go-fabric `v0.17.0` (was `v0.15.6`). The removed symbols took the
  routes of go-fabric's `docs/guides/migrating-to-the-facade.md`: the
  generated device-type variables `device.<Name>Type` are the accessors
  `device.<Name>Type()` (the generator emits `device.<Name>Type()` in
  `rows_gen.go`); `device.TypeByID(id)` is `device.Lookup(uint32(id))`;
  `fabrictest.Device.Bridge()` is `pair.Device.Node().Bridge()` in the
  round-trip rig.

## [0.4.1] - 2026-11-01

### Changed

- go-fabric `v0.15.6` (was `v0.15.5`): `camera.ErrPayloadTooLarge` in
  `cluster/camera` and a port's `contract.StatusError` answering its own
  status instead of FAILURE (go-fabric #356, go-ha2fabric's two
  questions); test fixes.

## [0.4.0] - 2026-10-31

Host ports in a row and the
camera.

### Added

- The row format's `ports: host` on a cluster: the kit's server runs on
  ports the consumer supplies; the generator refuses it on a cluster
  without a port materializer (WebRtcTransportProvider,
  CameraAvStreamManagement in this release).
- `Options.Ports func(model.Entity) any`: the host object whose
  interfaces those clusters run on, asked once per entity. Without it, or
  with a host that lacks a port, `Map` builds no endpoint and the verdict
  is Unmappable: "<row>: the consumer serves no host ports for <cluster>".
- camera: a Camera for a camera with the STREAM feature
  (`camera/camera`), CameraAvStreamManagement (VDO, ADO, SNP) and
  WebRtcTransportProvider on the host's ports, the capabilities nominal
  after connectedhomeip's camera app; a camera without STREAM is
  Unmappable (`camera/unmapped`).

### Changed

- go-fabric `v0.15.5`: the camera's signals to the controller's requestor
  (go-fabric #351); the notices name the pinned version again.

## [0.3.0] - 2026-10-31

The roadmap rows R1–R5 (go-ha2fabric `docs/roadmap.md`):
sensors, buttons, events, selects, climate, vacuum, valve, water heater,
media player, and the row format's `events`, `options` and `otherwise`.

### Added

- The row format's `events` on a cluster: events emitted through the
  cluster's typed server (`<cluster>def.Server.Emit<Event>`) when a value
  of the entity changes; `Patch.Events` reports them.
- The row format's `options` on a cluster: a list of the entity
  (`desc.options` or `extra.<key>`) a materializer turns into the cluster's
  attributes and command — ModeSelect's modes.
  `OptionList` is the runtime form, `Row.Clusters[].Options`.
- select: a ModeSelect from the entity's options (`select/mode_select`).
- sensor: carbon_dioxide, carbon_monoxide, pm1, pm25, pm10,
  volatile_organic_compounds(_parts), nitrogen_dioxide, ozone and radon
  as an AirQualitySensor with the class's concentration cluster; a class
  with ratio and mass units keeps the unit's family on the wire
  (`MeasurementUnit` by the entity's unit), no molar mass is assumed.
- sensor: apparent_power, reactive_power, frequency and power_factor as an
  ElectricalSensor (ApparentPower mVA, ReactivePower mVAR, Frequency mHz,
  PowerFactor in 1/100 %; a power factor without a unit is a ratio).
- sensor: volume_flow_rate as a FlowSensor (0.1 m³/h), moisture as a
  SoilSensor; binary_sensor: cold as a WaterFreezeDetector.
- button: an OnOffPlugInUnit whose On presses the button (`press`), its
  OnOff always off.
- event: a GenericSwitch (MomentarySwitch, MomentarySwitchRelease) whose
  every new event is a short press (InitialPress, ShortRelease); partial
  until long and multi presses are read from the event type.
- climate: a RoomAirConditioner for an entity with FAN_MODE, TURN_ON and
  TURN_OFF — OnOff (`turn_on`, `turn_off`), the thermostat's Thermostat,
  FanControl from `fan_mode` (writes of FanMode and of PercentSetting by
  bands go to `fan_mode`) and RelativeHumidityMeasurement from
  `current_humidity`.
- vacuum: a RoboticVacuumCleaner for an entity with START — RvcRunMode
  Idle/Cleaning (`run_mode`), RvcOperationalState from the activity
  (`pause`, `resume`, `go_home`), on the clusters' generated servers.
- valve: a WaterValve — CurrentState and TargetState from the state,
  Open and Close to `open_valve` and `close_valve`, on the generated
  server; a position is a caveat.
- water_heater: a heating-only Thermostat — SystemMode Off for `off`, Heat
  for every other operation mode (writes to `operation_mode` with `off` or
  `on`), the setpoint to `temperature`, the limits from min_temp and
  max_temp.
- media_player: a tv is a BasicVideoPlayer (OnOff, MediaPlayback with
  `media_play`, `media_pause`, `media_stop`, KeypadInput's Power and volume
  keys to `key`); every other player a Speaker — OnOff from the power
  (`turn_on`, `turn_off`) or, without it, from the mute (`volume_mute`),
  LevelControl from `volume_level` (writes to `volume_level`, 0 to 254).
- The row format's `otherwise` on a handled command: the handler's
  response when none of its commands' `if` holds (RvcRunMode's
  UnsupportedMode, KeypadInput's UnsupportedKey).
- Method constants for the new methods: `MethodPress`, `MethodSelectOption`,
  `MethodTurnOn`, `MethodTurnOff`, `MethodFanMode`, `MethodRunMode`,
  `MethodPause`, `MethodResume`, `MethodGoHome`, `MethodOpenValve`,
  `MethodCloseValve`, `MethodOperationMode`, `MethodVolumeMute`,
  `MethodVolumeLevel`, `MethodMediaPlay`, `MethodMediaPause`,
  `MethodMediaStop`, `MethodKey`.
- `docs/by_design.md`: a switch is a plug-in unit, a moisture sensor a
  SoilSensor, a button a plug-in unit, a select's mode its option's index.

### Changed

- go-fabric v0.15.4, go-hamqtt v0.39.0.
- The unmappable verdicts of `sensor/no_device_type` and
  `binary_sensor/no_device_type` no longer say "in H1" and list only the
  classes no row maps; `number/unmapped` no longer says "in H1".
- `climate/thermostat`'s caveats no longer say "in H1"; the preset caveat
  names go-fabric's setpoint requirement, the fan caveat the missing
  turn_on and turn_off.
- `TestSensorUnitsAreTheCatalogs` holds the catalog's null unit as the
  units key "" instead of dropping it.

### Note for consumers

- go-ha2fabric translates the new methods into Home Assistant service
  calls: `press`, `select_option` (the option), `turn_on`/`turn_off`,
  `fan_mode` (the fan mode's name), `run_mode` (`0` idle, `1` cleaning),
  `pause`, `resume`, `go_home`, `open_valve`, `close_valve`,
  `operation_mode` (`off` or `on`), `volume_mute` (`true`/`false`),
  `volume_level` (0 to 254), `media_play`, `media_pause`, `media_stop`,
  `key` (the CEC key code: 64 power, 65 volume up, 66 volume down, 67 mute).

## [0.2.1] - 2026-10-26

The verbatim name, for go-ha2fabric.

### Added

- `Options.Name func(model.Entity) (name string, verbatim bool)`: when it
  returns a non-empty name with `verbatim` true, that name is the
  endpoint's NodeLabel as given — without the device name in front, cut to
  32 bytes the way `device.ComposeNodeLabel` cuts — because a name a user
  typed in a UI is final. Nil, an empty name or `verbatim` false keeps the
  composed label (device name and entity name).

### Changed

- go-fabric `v0.13.3` (was `v0.12.0`); the generated rows are unchanged.
  None of go-fabric's 0.13 breaks reaches this module: it calls no
  `MarkComplete` and implements no `thermo.Sink`.

## [0.2.0] - 2026-10-25

Follow-ups of go-ha2fabric's first release.

### Added

- `hamapping.Options` and `Map(dev, entities, opts ...Options)`:
  `Options.StableKey func(model.Entity) string` supplies the identity of an
  entity that survives a change of its key (a registry id). The endpoint's
  stable key — the one go-fabric numbers the endpoint by — is the device
  UID, `/` and this identity; the entity's `Key()` stays the address of the
  verdict, the endpoint, `Plan.Apply` and `Plan.DeviceFor`. Nil or an empty
  result keeps v0.1.0's stable key (`uid/Key()`). go-hamqtt's model carries
  no entity identity besides `Key()`, so the source passes it.
- Method constants (`MethodDirection`, `MethodMode`, `MethodOscillation`,
  `MethodPercentage`, `MethodPresetMode`, `MethodSetPosition`,
  `MethodTemperature`, `MethodTemperatureHigh`, `MethodTemperatureLow`,
  `MethodTilt`), generated from the rows' `method` names by
  `internal/gen`; a test holds them equal to the rows.
- `docs/rows.md` §The keys a source fills: per platform, every `state`,
  `state.<key>` and `extra.<key>` the rows read, by which rows, as
  predicate or value, and whether the catalog states a default — generated
  from the rows and held current by `TestGeneratedRowsAreCurrent`.

### Changed

- go-fabric `v0.12.0` (was `v0.11.0`); the generated rows are unchanged.

### Note for consumers

- A consumer that starts passing `Options.StableKey` changes the stable
  key, and with it the endpoint number, of every entity once. go-ha2fabric
  moves in its v0.2.0 (the registry entry id), so a controller re-learns
  its bridged endpoints once at that upgrade.

## [0.1.0] - 2026-10-25

The first release: the row format, its generated Go form, the
guards and the first rows, each with a round trip through go-fabric's
in-process controller.

### Added

- `hamapping.Map(dev, entities)`: a verdict per go-hamqtt entity
  (eligibility's Mappable, Partial or Unmappable, with a reason) and a
  `Plan` with one endpoint per mapped entity; `Plan.Build` constructs the
  go-fabric kit devices, `Plan.Apply` carries a `model.State` onto them as
  typed `Set` calls and `SetReachable`, `Plan.OnChange` hands a
  controller's command or write back as a `model.Command`.
- The table as data: `rows/<platform>.yaml`, read by `internal/rowfile`
  and generated into `rows_gen.go` and the row table of `docs/rows.md` by
  `internal/gen` (`make generate`); `docs/rows.md` describes the format.
- Rows: `light` (OnOffLight, DimmableLight, ColorTemperatureLight,
  ExtendedColorLight; an RGB-only light Partial), `switch`
  (OnOffPlugInUnit), `sensor` (temperature, humidity, pressure and
  atmospheric pressure, illuminance, power, voltage, current, energy;
  battery riding on the device's primary endpoint, Partial), `binary_sensor`
  (ContactSensor, OccupancySensor, WaterLeakDetector, SmokeCoAlarm for smoke
  and carbon monoxide, ContactSensor for a sensor without device class), `cover` (WindowCovering),
  `climate` (Thermostat), `lock` (DoorLock), `fan` (Fan); `number`,
  `select`, `button`, `event` and `text` Unmappable with their reasons.
- Guards: the generated rows are current; every row names go-fabric's
  device types and clusters; every sensor and binary_sensor device class of
  the catalog has exactly one row; a mapped sensor converts exactly the
  catalog's units; predicates name only the catalog's feature flags and
  keys; the import guard (`internal/arch`); coverage floors
  (`make cover-check`) and the fuzz target of the row loader
  (`make fuzz-smoke`), both now jobs of the CI workflow.
