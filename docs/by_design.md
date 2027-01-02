# By design

Deliberate choices, and departures from matter.js, Home Assistant or
home-assistant-matter-hub, one paragraph each, with the citations.

## Every endpoint of a device carries its serial number

Home Assistant's device `serial_number` is stated as the
BridgedDeviceBasicInformation SerialNumber of every endpoint the device's
entities become, cut to 32 bytes; a device without one states none, which
go-fabric then does not serve (`endpoint/spec.go:64-79` at v0.52.0; "max 32"
in bytes,
`cluster/spec/bridgeddevicebasicinformation/definition_gen.go:418-424`,
`cluster/specserver/write.go:311`, `cluster/spec/bounds.go:49-51` at
v0.52.0). home-assistant-matter-hub uses the registry serial only behind its
flag `useHaRegistrySerial`, off by default since a controller may not cope
with a serial that changes once it has the device
(`packages/common/src/bridge-data.ts:102-110` at `664575a`), and otherwise,
where no per-entity `customSerialNumber` is set, states the entity's anchor
text
(`packages/backend/src/matter/behaviors/basic-information-server.ts:58-64,
96, 128-136` at `664575a`); with the flag on, every entity endpoint of a
device carries the same serial, as here. Nothing asks for a per-endpoint
unique serial — that is UniqueId, which go-fabric derives from the endpoint's
stable key where the host states none, as here (`endpoint/spec.go:72-78` at
v0.52.0) — and Home Assistant treats the serial as the physical device's,
fanned out over a composite's entries
(`homeassistant/helpers/device_registry.py:1003-1005` at `2026.12.2`). An
entity id dressed as a serial number states nothing true about the device;
the device's own serial does, and a fixed attribute appearing where none was
served is an addition, not a change of value. Issue #37.

## A bridged endpoint's ProductName is the device's model

Home Assistant's device `model`, else its `model_id`
(go-hamqtt `model/device.go:188-195` at v0.47.0), is stated as the
BridgedDeviceBasicInformation ProductName of every endpoint the device's
entities become, cut to 32 bytes; a device with neither states none.
Since v0.37.0 go-fabric serves VendorName, VendorID, ProductName,
ProductID and ProductLabel only when the host states them and derives
none (`endpoint/spec.go:64-79` at v0.52.0; "max 32",
`cluster/spec/bridgeddevicebasicinformation/definition_gen.go:321-327` at
v0.52.0). home-assistant-matter-hub states, after a per-entity custom
name and its node-label flag, `model_id` first and `model` after it as
ProductName, and `model` as ProductLabel
(`packages/backend/src/matter/behaviors/basic-information-server.ts:79-88`
at `664575a`); since v2.0.60 its opt-in flag `productNameFromModel` puts
`model` first, because Apple Home shows the bare id (commit `a2b8b183`). Here `model` comes first: it is the name Home Assistant
shows for the product, where `model_id` is often a bare part number, and
a controller that shows ProductName shows a name. ProductLabel is not
stated (one statement of the model, not two), nor VendorID or ProductID
(Home Assistant knows no CSA vendor or product id). Issue #71.

## Generic binary_sensor is a ContactSensor

A Home Assistant binary_sensor without a device class maps to ContactSensor
(BooleanState; Home Assistant's `on` is StateValue false, as for `opening`),
not to OnOffSensor: OnOffSensor's OnOff is a client cluster (matter.js
`packages/model/src/standard/elements/on-off-sensor.element.ts:25` at
`862ad75f`), so a controller would never see the sensor's state, while
ContactSensor serves it in BooleanState (`contact-sensor.element.ts:19`;
`packages/model/src/standard/resources/boolean-state.resource.ts:26-30` at
`862ad75f`: a contact sensor's StateValue is true while the contact is
closed). Row `binary_sensor/generic`.

## A switch is a plug-in unit

Every Home Assistant `switch` becomes an OnOffPlugInUnit, whatever its device
class (`outlet`, `switch` or none; `switch/const.py:19-23` at `2026.12.2`),
as home-assistant-matter-hub does: its `SwitchDevice` is an
`OnOffPlugInUnitDevice` and reads no device class
(`packages/backend/src/matter/endpoints/legacy/switch/index.ts:13-22, 34-68`
at `664575a`). An OnOffLight for `device_class: switch` would claim a lamp
the entity does not say it drives, and the plug-in unit is what controllers
already show for a matter-hub switch. Row `switch/plug`.

## A moisture sensor is a SoilSensor

A Home Assistant `sensor` of device class `moisture` (unit `%`,
go-ha-catalog `data/sensor.json:521-523` @v0.6.3) becomes a SoilSensor with
SoilMeasurement's `SoilMoistureMeasuredValue` in percent (matter.js
`packages/model/src/standard/elements/soil-sensor.element.ts:20`,
`packages/model/src/standard/resources/soil-measurement.resource.ts:36-37`
at `862ad75f`), not a HumiditySensor as home-assistant-matter-hub maps it
(`packages/backend/src/matter/endpoints/legacy/sensor/index.ts:102-111` at
`664575a`, its #273): relative humidity is water in air, and the device type
that measures water in soil exists. Row `sensor/moisture`.

## A button is a plug-in unit, not a switch

A Home Assistant `button` becomes an OnOffPlugInUnit whose On presses it
(the `press` service, `button/services.py:11-15` at `2026.12.2`) and whose
OnOff stays off, as home-assistant-matter-hub serves it
(`packages/backend/src/matter/endpoints/legacy/button/index.ts:22-49` at
`664575a`), not a GenericSwitch: a button is an action target a controller
triggers, while a GenericSwitch reports presses to the controller — the
other direction. Row `button/plug`.

## A script, scene or automation is a plug-in unit that always reads off

A Home Assistant `script`, `scene` or `automation` becomes an
OnOffPlugInUnit whose On calls `script.turn_on`, `scene.turn_on` or
`automation.trigger` (`script/services.yaml:4-8`, `scene/services.yaml:3-14`,
`automation/services.yaml:22-30` at `2026.12.2`) and whose OnOff stays off,
as home-assistant-matter-hub serves them since its #423
(`packages/backend/src/matter/endpoints/legacy/script/index.ts:8-14`,
`legacy/scene/index.ts:9-19`, `legacy/automation/index.ts:8-14` at
`664575a`, `isOn: () => false`). A controller's On is a trigger, while the
entity's own state means something else — a script is on while it runs
(`script/entity.py:294-298` at `2026.12.2`), a scene's state is its last activation's
timestamp (`scene/entity.py:20-26` at `2026.12.2`), an automation is on while it is
enabled (`automation/entity.py:322-326` at `2026.12.2`) — so the plug stays off and never
flips. Rows `script/plug`, `scene/plug`, `automation/plug`.

Every command of the plug's OnOff is bound (go-ha2fabric #51). The on family
— On, Toggle, OnWithTimedOff, OnWithRecallGlobalScene — activates: the plug
is always off, so each of them means "turn on", as matter-hub's
PlugOnOffServer, which its scripts, scenes and automations use, turns on for
an OnWithTimedOff from off, and for an OnWithRecallGlobalScene while
GlobalSceneControl is not set
(`packages/backend/src/matter/behaviors/on-off-server.ts:275-299` at
`664575a`) and matter.js's Toggle from off is `on()`
(`packages/node/src/behaviors/on-off/OnOffServer.ts:146-152` at `862ad75f`).
The off family — Off, OffWithEffect — has nothing to do and is discarded;
matter-hub discards it too, silently (`turnOff: null`: `off()` only schedules
the auto-reset, `on-off-server.ts:168-172` at `664575a`; the `off()` of its
button likewise, `legacy/button/index.ts:34-37` at `664575a`), while here the
discard reaches the daemon through `Plan.OnDiscard`, so a controller's "turn
off <scene>" is answered with success and logged, not answered with success
and lost. The alternative, trimming AcceptedCommandList, is not open: Off is
mandatory, On and Toggle are mandatory unless the OffOnly feature is set
(`!OFFONLY`), which the plug's Lighting feature excludes (`[!OFFONLY]`), and
Lighting makes the other three mandatory (go-fabric
`cluster/spec/onoff/definition_gen.go:310-313,350-402` at v0.52.0). Unbound,
the commands ran in go-fabric's own OnOff server
(`cluster/onoff/server.go:1241-1245` at v0.52.0), which stored Toggle's
flipped OnOff without a service call. Rows `button/plug`, `script/plug`,
`scene/plug`, `automation/plug`; the same rule closed Toggle on
`climate/air_conditioner` and the media players' OnOff (`climate.toggle`,
`media_player.toggle`: `climate/services.yaml:146-152`,
`media_player/services.yaml:17-24` at 2026.12.2), discarded Toggle on
`media_player/speaker_mute` (no service toggles mute) and bound
UnlockWithTimeout on `lock/door_lock` to the unlock (the relock after the
timeout stays open).

Since v0.4.7 the lock row is the DoorLock server's actuator (`ports: row`,
go-hamapping #23): go-fabric's server runs LockDoor, UnlockDoor and
UnlockWithTimeout — authorization, LockOperation events, the auto-relock
timer armed with the request's timeout — and asks the row to lock or unlock
through its StateSource
(`cluster/lock/doorlock_server.go:31-35,953-987,1124-1144` at v0.52.0;
matter.js `DoorLockServer.ts:203-205,956-974` at 862ad75f); the relock when
the timeout is up arrives as LockDoor and calls the entity's lock, as
matter-hub relocks through Home Assistant
(`legacy/lock/lock-unlock-with-timeout-bringup.test.ts:126-141` at 664575a).
LockState is the entity's state, read from the row at every read (go-fabric
`cluster/lock/doorlock_server.go:714-733` at v0.52.0): a command changes
nothing until Home Assistant reports it, jammed is NotFullyLocked, an unknown
state is null. Toggle on `media_player/speaker_mute` (and
`media_player/speaker_mute_fixed_volume`, the same mute OnOff) is no longer
discarded: a handle may branch on the cluster's current state (`if: {state:
OnOff, …}`, #24), so Toggle calls `volume_mute` with the inverse of what the
controller sees.

## An unclassed cover with tilt is an InteriorBlind

A cover without a device class whose features state tilt (OPEN_TILT,
CLOSE_TILT or SET_TILT_POSITION) is Type TiltBlindLift with EndProductType
InteriorBlind, both allowed under Lift and Tilt
(`cluster/spec/windowcovering/definition_gen.go:104-128, 253-263` at
v0.52.0). home-assistant-matter-hub gives such a cover its feature-derived
default, SheerShade
(`packages/backend/src/matter/behaviors/window-covering-server.ts:359-376` at
`664575a`). Tilt is the blind's trait in Home Assistant's model (the
SwitchBot Blind Tilt is `blind`,
`homeassistant/components/switchbot/cover.py:189-194` at `2026.12.2`), and
InteriorBlind is Matter's generic tilting blind where SheerShade names one
shade product. Row `cover/window_covering`.

## A lift-only blind is a RollerShade

A `blind` without tilt is Rollershade / RollerShade
(`cluster/spec/windowcovering/definition_gen.go:104, 253`, LF & !TL, at
v0.52.0); home-assistant-matter-hub states Rollershade / Unknown for it
(`packages/backend/src/matter/endpoints/legacy/cover/behaviors/cover-window-covering-server.ts:104-109`
at `664575a`). Both build; RollerShade says more about the product than
Unknown. Row `cover/window_covering`.

## A window is a RollerShade, a tilting one TiltBlindLift

A `window` cover with Lift alone is Rollershade / RollerShade, both allowed
only under LF & !TL (`cluster/spec/windowcovering/definition_gen.go:104, 253`
at v0.52.0); with Tilt it is TiltBlindLift / Unknown (`definition_gen.go:128,
261` at v0.52.0), with the row's caveat. That is home-assistant-matter-hub's
shape
(`packages/backend/src/matter/endpoints/legacy/cover/behaviors/cover-window-covering-server.ts:57-64,
78-102` at `664575a`): for the lift-only window it gives Alexa as the reason
(its issue #312), for the tilting one that SheerShade does not fit a window —
both are matter-hub's claims, not measured here. A Type every controller
renders as a moving cover says more than Unknown, and the tilting window
takes the Type every other tilting class has in the row. Row
`cover/window_covering`.

## No threshold for a lift without SET_POSITION

Every cover serves PositionAwareLift
(`cluster/spec/windowcovering/definition_gen.go:39, 42, 53` at v0.52.0, as
matter-hub,
`packages/backend/src/matter/endpoints/legacy/cover/index.ts:34-49` at
`664575a`), so GoToLiftPercentage is mandatory, also for a cover Home
Assistant can only open and close (`set_cover_position` requires
SET_POSITION, `homeassistant/components/cover/services.py:35-45` at
`2026.12.2`). Without SET_POSITION 0 % opens and 100 % closes, and any
position between is refused with FAILURE and reaches no host;
home-assistant-matter-hub instead opens when the target is at least 50 % open
and closes otherwise (`cover-window-covering-server.ts:392-410` at
`664575a`). A threshold turns a request for a position between into a full
open or close, a move the user did not ask for; refusing it tells the
controller the position is not reachable. Row `cover/window_covering`
(`refuse: FAILURE`).

An end goes to `open_cover` / `close_cover` where the cover has OPEN / CLOSE,
else to `set_cover_position` 100 / 0 where it has SET_POSITION (UpOrOpen and
0 % the open end, DownOrClose and 100 % the closed end; with SET_POSITION
GoToLiftPercentage stays `set_cover_position` at every percentage). An end
the cover has neither the service nor SET_POSITION for (CLOSE alone asked to
open, OPEN alone asked to close, either end of a cover with no lift and no
tilt feature, such as features 0) is refused with INVALID_COMMAND and handed
out to no one, and a position between of the featureless cover with FAILURE
as above: `open_cover` requires OPEN, `close_cover` CLOSE,
`set_cover_position` SET_POSITION
(`homeassistant/components/cover/services.py:21-45` at `2026.12.2`), and Home
Assistant rejects the call on the entity
(`homeassistant/helpers/service.py:780-790` at `2026.12.2`), so the
controller learns it at once instead of a success the host cannot carry out;
as the tilt ends ("A tilt-only cover keeps Lift").

Tilt follows the same rule: every tilting cover serves PositionAwareTilt, so
GoToTiltPercentage carries a target (matter.js
`packages/node/src/behaviors/window-covering/WindowCoveringServer.ts:601-606`
at `862ad75f`). Without SET_TILT_POSITION 0 % is `open_cover_tilt`, 100 %
`close_cover_tilt` (0 is fully open, 10000 fully closed:
`packages/model/src/standard/resources/window-covering-cluster.resource.ts:157,
190` at `862ad75f`), an end the cover lacks the service for is refused with
INVALID_COMMAND ("A tilt-only cover keeps Lift"), and a tilt between is
refused with FAILURE. A tilt that is not PositionAware has to close on every
percentage but 0 (`window-covering-cluster.resource.ts:265-266`; matter.js
`WindowCoveringServer.ts:607-613` at `862ad75f`), which rules a refusal out;
home-assistant-matter-hub ties PositionAwareTilt to `set_tilt_position`
(`packages/backend/src/matter/endpoints/legacy/cover/index.ts:52-63` at
`664575a`) and so closes on any non-zero tilt. Declaring PositionAwareTilt
puts tilt on lift's footing: no move the user did not ask for, and no
departure from what the cluster requires. Its tilt position is unknown (null)
without SET_TILT_POSITION.

## A garage, gate, door or damper cover is Unknown

These device classes stay Type and EndProductType Unknown, with or without
tilt (allowed under any FeatureMap,
`cluster/spec/windowcovering/definition_gen.go:128, 263` at v0.52.0), with
the row's caveat; home-assistant-matter-hub gives the classes it does not map
its default shape, a roller or a sheer shade
(`packages/backend/src/matter/behaviors/window-covering-server.ts:359-376` at
`664575a`). A garage door stated as a roller shade claims a product the
device is not. Row `cover/window_covering`.

## A tilt-only cover keeps Lift

A cover with tilt but no OPEN, CLOSE or SET_POSITION (SwitchBot Blind Tilt,
features 240) is served with Lift and Tilt, Type TiltBlindLift, and its
UpOrOpen, DownOrClose and GoToLiftPercentage go to its tilt:
`open_cover_tilt` / `close_cover_tilt` for fully open and fully closed where
it has OPEN_TILT / CLOSE_TILT, else and between `set_cover_tilt_position`
where it has SET_TILT_POSITION (the position folded as the next entry says),
which Home Assistant requires the features for
(`homeassistant/components/cover/services.py:21-33, 58-70, 79-88` at
`2026.12.2`). That is home-assistant-matter-hub's shape
(`cover-window-covering-server.ts:242-258, 385-395` at `664575a`). An end the
cover has neither the service nor SET_TILT_POSITION for (CLOSE_TILT alone
asked to open, OPEN_TILT alone asked to close) is refused with
INVALID_COMMAND and handed out to no one, as is a GoToTiltPercentage to that
end of any cover: Home Assistant rejects the call on the entity
(`homeassistant/helpers/service.py:780-790` at `2026.12.2`, the feature check
of an entity service), so the controller learns it at once instead of a
success the host cannot carry out. A tilt-only FeatureMap (TiltBlindTiltOnly
/ TiltOnlyInteriorBlind) is spec-clean too
(`cluster/spec/windowcovering/definition_gen.go:113, 260` at v0.52.0) but
used by neither bridge, and how controllers render a WindowCovering without
Lift is not known. Row `cover/window_covering`.

## A two-sided tilt folds onto one axis

Home Assistant names a cover's open tilt position, `open_tilt_position`, and
its closed ones, `closed_tilt_positions` (one end or both), as capability
attributes of a cover with SET_TILT_POSITION
(`homeassistant/components/cover/entity.py:190-208, 300-309` at `2026.12.2`),
carried in the state attributes (`homeassistant/helpers/entity.py:1152-1167`
at `2026.12.2`); without them it resolves them from `tilt_start_angle` /
`tilt_end_angle`, else to open 100 and closed `[0]` (`[100]` when open is 0)
(`homeassistant/components/cover/entity.py:220-282` at `2026.12.2`); MQTT
declares all four (`data/mqtt.json:1838-1846, 1914-1918, 2043-2047,
2068-2072` at `v0.6.3`). Matter's tilt has one axis, 0 % open and 100 %
closed
(`packages/model/src/standard/resources/window-covering-cluster.resource.ts:121-124,
147-157, 180-190` at `862ad75f`); the row maps a position onto it as the
distance from open towards the closed end on the position's side, measured
against that end (the cover's other closed end where that side has none), at
most 100 %: open 50 with both ends closed reads 25 and 75 both as 50 %, and
open 40 with only 0 closed reads 100 as 100 %, not 150 %. A command goes from
open towards the first closed end, as Home Assistant's own reproduce_state
closes a tilt where the cover has no CLOSE_TILT
(`homeassistant/components/cover/reproduce_state.py:123-131, 234-236` at
`2026.12.2`); fully open and fully closed go to `open_cover_tilt` /
`close_cover_tilt` where the cover has them, which move to the open and to
one of the closed positions
(`homeassistant/components/cover/entity.py:190-208` at `2026.12.2`). The
default ends give 100 − position, as before. The fold loses which closed end
a two-sided tilt is at. MQTT's legacy `tilt_opened_value` /
`tilt_closed_value` (`data/mqtt.json:2028-2032, 2058-2062` at `v0.6.3`) are
not read: a cover configured with them is folded with the default ends,
although Home Assistant derives its open and closed positions from them
(`homeassistant/components/mqtt/cover.py:458-477` at `2026.12.2`), so opened
0 / closed 100 reads inverted, as it did before this change. Row
`cover/window_covering`.

## A select's mode is its option's index

A Home Assistant `select` becomes a ModeSelect whose modes are its options
in order, each mode the option's 0-based index, as home-assistant-matter-hub
numbers them (`packages/backend/src/matter/behaviors/mode-select-server.ts:
10-16` at `664575a`): the options carry no number of their own, and the same
numbering keeps a controller's scene stored against one bridge valid on the
other. Row `select/mode_select`. The price: when an integration sorts or extends
its options, a stored mode means another option, and the scene has to be stored
again.

## Camera: a nominal stream declaration

A Home Assistant camera with the STREAM feature becomes a Camera whose
CameraAvStreamManagement declares VDO, ADO and SNP with fixed capabilities,
although Home Assistant names no codec, resolution or frame rate: its
capabilities are the frontend stream types WEB_RTC and HLS and two-way
audio over WebRTC only (`homeassistant/components/camera/entity.py:513-536`
at `2026.12.2`).
The values are connectedhomeip's camera app's (`examples/camera-app/linux/include/camera-device.h:41-66`,
`examples/camera-app/linux/src/camera-device.cpp:1501-1589, 1638-1642, 1971-1972`
at `6170af84`): one H264 trade-off point at 640×480, the
mandatory codec (`data_model/1.7/clusters/CameraAVStreamManagement.xml:173-185`
at `6170af84`), a 1920×1080 sensor at 120 fps, one JPEG snapshot capability,
LiveView only, and a microphone of one Opus channel at 48 kHz and 24 bit —
the app's mono stream, narrower than its 8-channel MicrophoneCapabilities.
The Camera type mandates all three features (go-fabric
`device/camera_gen.go:37-42` at `v0.52.0`), and the host relays the
controller's offer and answer without reading the stream, so a declaration
it cannot measure is nominal by necessity; the verdict says so. Row
`camera/camera`.

## Camera without STREAM is unmapped

A camera without the STREAM feature has no live stream
(`camera/entity.py:516` at `2026.12.2` adds a stream type only under STREAM),
and the Camera type's mandatory WebRtcTransportProvider has nothing to offer;
the snapshot-only device type has no row yet. ON_OFF (`camera/const.py:81` at
`2026.12.2`) stays unmapped on a streaming camera too: the Camera type lists
no OnOff (`device/camera_gen.go:37-74` at `v0.52.0`). Row `camera/unmapped`.

## A lock is served without a code

The door-lock row serves no PIN: it does not serve
`RequirePINforRemoteOperation`, and its lock port emits the row's LockDoor,
UnlockDoor or UnboltDoor command with no fields, so no `code` reaches Home
Assistant (`rowports.go:86-106`). A Home Assistant lock with a `code_format`
is mapped anyway. Who may lock or unlock it is decided by the bridge's access
control, the ACL of the fabric it is commissioned into, which already admits
only the controllers the owner commissioned; a PIN that the bridge would have
to hold for Home Assistant adds no control over those. Row `lock/door_lock`.

## A fan with one speed stays a Fan, with OffHigh

A fan without `SET_SPEED` and without a `low` or `medium` preset is served as
a Fan whose FanModeSequence is OffHigh (OffHighAuto with the preset `auto`;
go-fabric `cluster/spec/fancontrol/definition_gen.go:123-128` at v0.52.0),
High turning it on (`rows/fan.yaml`). home-assistant-matter-hub serves a fan
without `SET_SPEED` and without a preset other than `auto` as an
OnOffPlugInUnit instead
(`packages/backend/src/matter/endpoints/legacy/fan/index.ts:40-72` at
664575a; a fan with other presets, `sleep` or `high`, is a multi-speed Fan
there and OffHigh here) and uses OffHigh only for a Fan without MultiSpeed
(`packages/backend/src/matter/behaviors/fan-control-server.ts:756-766` at
`664575a`). The row keeps the Fan device type, so a controller shows a fan,
and advertises only the one speed it can serve; a PercentSetting above 0
turns it on.

## Crossed colour-temperature limits are put in order

A light whose stated colour-temperature limits cross (`min_kelvin` above
`max_kelvin`, or `min_mireds` above `max_mireds`) is served with the pair in
order: `Map` takes the lower as ColorTempPhysicalMinMireds and the higher as
ColorTempPhysicalMaxMireds. The same holds for one stated limit that crosses
the other's default (core's `DEFAULT_MIN_KELVIN` 2000 and
`DEFAULT_MAX_KELVIN` 6535, `homeassistant/components/light/const.py:98-99` at
2026.12.2), which the light keeps crossed in Home Assistant. Home Assistant
does not order them: MQTT validates each limit as `positive_int` on its own
(`homeassistant/components/mqtt/light/schema_json.py:103-104,153-161` at
2026.12.2) and the light reports them as the integration states them
(`homeassistant/components/light/entity.py:167-175` at 2026.12.2).
home-assistant-matter-hub orders them with `Math.min` and `Math.max`
(`packages/backend/src/matter/behaviors/color-control-server.ts:167-180` at
664575a; it also widens them to the current temperature, which `Map` does
not). The two values have one meaning whichever way round they are stated, so
ordering keeps them, where refusing the pair would lose the whole light for a
misstatement of one feature.

## A negative concentration reads 0 and is graded as 0

A carbon dioxide, PM2.5 or PM10 sensor stating a negative concentration
(`-50`) is served as MeasuredValue 0 and the AirQuality of 0 (Good), not as
no reading: go-fabric holds MeasuredValue to its advertised
[MinMeasuredValue, MaxMeasuredValue]
(`cluster/measurement/measurement.go:727-730`,
`cluster/measurement/concentration_selection.go:146-156` at v0.52.0) and
grades the source's value, whose first band is `v <= upTo`
(`cluster/measurement/measurement.go:645-654`,
`cluster/measurement/concentration_selection.go:222-228` at v0.52.0), so the
grade of the negative value is the grade of the 0 served. A value out of
range is clamped to the attribute's constraint, never made null, and the
served pair stays coherent; a negative concentration is no normal reading of
a sensor entity.

## standby is still read as off

Home Assistant core no longer declares `standby` as a media player state:
MediaPlayerState lists off, on, idle, playing, paused and buffering
(`homeassistant/components/media_player/const.py:74-82` at `2026.12.2`). The
media_player rows keep `standby: false` all the same: the entity's state is
its `_attr_state`, returned unchecked
(`homeassistant/components/media_player/entity.py:202-204` at `2026.12.2`),
and core still defines the string (`homeassistant/const.py:312` at
`2026.12.2`), so an integration can go on reporting it; and the row format
has no default case, so without the key OnOff would stay at its last value.
Rows `media_player/*`.

## An unknown state is null where the attribute can be null

Home Assistant writes a state it does not know as `unknown`
(`homeassistant/helpers/entity.py:1106-1111` at `2026.12.2`) and leaves
out what belongs to it: a cover's `current_position` and
`current_tilt_position` (`homeassistant/components/cover/entity.py:132-136`
at `2026.12.2`), a media player's `volume_level`
(`homeassistant/components/media_player/entity.py:737-739` at `2026.12.2`).
The rows state null for such a state rather than leave the value of the
state before it: a cover's lift and tilt positions, a valve's CurrentState
and TargetState, a lock's LockState, the CurrentLevel of a light and of a
speaker, a sensor's measurement. A position or level the state carries all
the same is served. home-assistant-matter-hub's cover reads null too
(`packages/backend/src/matter/endpoints/legacy/cover/behaviors/cover-window-covering-server.ts:329-343`
at `664575a`); its valve reads Closed for every state it does not name
(`packages/backend/src/matter/endpoints/legacy/valve/index.ts:11-21` at
`664575a`), which says more than Home Assistant does. A fan's PercentSetting
follows `percentage` alone: null there is what FanMode Auto reads
(matter.js `packages/model/src/standard/resources/fan-control.resource.ts:82-84`
at `862ad75f`), not an unknown speed. Rows `cover/window_covering`,
`valve/water_valve`, `lock/door_lock`, `light/*`, `media_player/*`,
`sensor/*`.

## A valve's Open with a duration or a level is refused

Home Assistant's `open_valve` takes no field
(`homeassistant/components/valve/services.py:20-25` at `2026.12.2`), so
nothing closes the valve again when an Open's OpenDuration is up. go-fabric's
own valve server does not either: on a StateSource it hands the duration on
and keeps no timer (`cluster/valve/valve_server.go:431-468` at v0.52.0), so
serving the cluster through it (`ports: row`, as the lock, whose server does
time its relock) would move the question, not answer it. A timer of this
library's own would be lost with the process, with the valve left open. The
row therefore refuses an Open that is to end by itself and hands out
nothing: one with an OpenDuration, and one without while
DefaultOpenDuration is set, which is then its duration (matter.js
`packages/model/src/standard/resources/valve-configuration-and-control.resource.ts:46-52,212-219`
at `862ad75f`). An OpenDuration of null means open until closed, and opens.
The status is FAILURE, the answer to a value the entity cannot carry out:
the cluster names no status for it, and its one status code,
FailureDueToFault, says that the valve has a fault (same file, :259-265).
A controller's write of a DefaultOpenDuration is refused the same way, so that
it learns there and not at every later Open; null, no limit, is taken.
A TargetLevel is refused with CONSTRAINT_ERROR, as go-fabric's valve server
refuses it without the Level feature
(`cluster/valve/valve_server.go:625-629` at v0.52.0).
home-assistant-matter-hub opens without a limit for each of them
(`packages/backend/src/matter/behaviors/valve-configuration-and-control-server.ts:38-41`
at `664575a`). Row `valve/water_valve`.

## A binary_sensor with an unknown state is unreachable

BooleanState's StateValue, OccupancySensing's Occupancy and SmokeCoAlarm's
SmokeState and CoState have no null (matter.js
`packages/model/src/standard/elements/boolean-state.element.ts:24`,
`occupancy-sensing.element.ts:36` at `862ad75f`; go-fabric
`cluster/spec/smokecoalarm/definition_gen.go:32-34` at v0.52.0). While Home
Assistant reports the entity's state as `unknown`, such an attribute can
only read its last or its initial value: a door closed, an alarm normal. The
`binary_sensor` rows say `unknown: unreachable`, and Reachable is false until
the state is known: the one signal a bridged device has for "do not rely on
this", which the specification allows to be wrong in either direction
(matter.js
`packages/model/src/standard/resources/bridged-device-basic-information.resource.ts:66-78`
at `862ad75f`). home-assistant-matter-hub decides otherwise: it stays
reachable on `unknown`
(`packages/backend/src/matter/behaviors/basic-information-server.ts:94-95`
at `664575a`) and reads the state as not on
(`packages/backend/src/matter/behaviors/boolean-state-server.ts:35-41`,
`occupancy-sensing-server.ts:45-50` at `664575a`), so its contact with an
unknown state is closed. The cost is a sensor that reports rarely: it can
stay unreachable for a while after a restart of its integration.

Every other row that serves the state in an attribute that cannot be null
(`switch`, `light`, `fan`, `climate`, `water_heater`, `vacuum`, `select`,
`media_player`) keeps the last value and stays reachable. Such an entity is
there to be operated, and some never report a state: an MQTT switch without a
state topic
(`homeassistant/components/mqtt/switch.py:113-116,146-160` at `2026.12.2`)
would be unreachable until it was switched once in Home Assistant.

## On and Off reach a switch and a light also where nothing changes

go-fabric's OnOff server reports a change, not a command (`contract/change.go:61-72` at
v0.52.0), and an On to a device it holds as on is none. For a `switch` and a `light` the row is
therefore the server's Sink (`ports: row`), which the server asks before it
stores the value a command asks for (`cluster/onoff/server.go:55-77` at
v0.52.0). So an On stays an On when an older state is applied beside it, and
a command that reaches no one is refused instead of answered with success. An
On or Off equal to the OnOff served is handed out in two cases: while the
entity's state is not known (none yet, `unknown`, unavailable), since the value
served is then only the last or the initial one; and while no state has
confirmed the opposite command before it, which may still be on its way. In
every other case it is not handed out: the entity is in that state, and a
controller that repeats its commands would load the entity's radio for nothing.
A colour and a setpoint are handed out the same way, before the server holds
them: go-fabric's ColorControl server asks its `ColorWriter`
(`cluster/light/colorcontrol_transitions.go:188-200` at v0.52.0) and its
Thermostat server its `Sink` (`cluster/thermo/thermostat_server.go:325-353` at
v0.52.0), and a refusal of the daemon's answers the command and stores nothing.
A level stays a change line, with the limits [`Plan.OnChange`](../plan.go)
names: the LevelControl server the kit holds asks no port, so the line hands out
the value the server holds when the change is told, and the daemon cannot refuse
it. So is a setpoint that moves because a controller wrote a setpoint limit: the
server does not ask the Sink for it
(`cluster/thermo/thermostat_server.go:295-297` at v0.52.0).

A level command that ends at the minimum (MoveToLevelWithOnOff 0) switches a
light off. go-fabric asks the Sink for the Off inside the command and tells the
level, and a colour temperature coupled to it, once the command is done
(`cluster/levelcontrol/transitions.go:62-96` at v0.52.0). Both payloads say ON,
since Home Assistant takes a brightness only with a turn-on, so they are not
handed out for a light that is off with its level at the minimum
(`unless_switched_off`, [rows.md](rows.md#the-format)): the Off is the last
command. Rows `switch/plug`, `light/*`.

## A timed command ends with the plan

The timers of `UnlockWithTimeout` and `OnWithTimedOff` run in go-fabric's servers
(`cluster/lock/doorlock_server.go:953-987` at v0.52.0) and end with them: when a
host maps a device again, and when the process ends. Nobody locks the door then.
A valve's timed Open is refused for this very reason (see "A valve's Open with a
duration"). A lock keeps the command, since the relock only fails to come when one
of the two happens inside the timeout; go-fabric owns the timer and is where it
could be kept. Decided by the owner on 2027-01-01.

## A button press older than the last one is none

An event entity's state is the time of the press. A time that is not after the
last one seen is a replay after a reconnect, not a press (`events.go`, `notLater`).
Two presses are lost by it: the first one of an entity that never fired before,
which gives the baseline, and those after Home Assistant's clock was set back,
until the clock passes the last time seen or the entity was unavailable once.
