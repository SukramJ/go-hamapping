# Phase 3 fix wave — second read (Opus, reference role)

- **Scope:** every changed citation that is not a mechanical `same` re-point, read against the fact notes of
  I1 (`phase-3-fix-I1.md`) and I2 (`phase-3-fix-I2.md`) and against the reference at its pin; plus a sample of
  22 `same` re-points. Read-only; nothing in the repo changed besides this file.
- **HEAD:** `review/p3` `d5244ed`; diff `origin/main...HEAD -- rows/ docs/ '*.go' CONCEPT.md README.md`
  (rows_gen.go and the generated table in docs/rows.md skipped).
- **Read:** the 7 camera cites at connectedhomeip `6170af84` (rows/camera.yaml:30-33, docs/by_design.md:245-248),
  valve caveat (decision 113), event (cite-102), core script/scene/automation (cite-103), every row of
  `p3-C/repoint-read.tsv` incl. I2's tighter ranges, I1's plan.go vendor re-point, the 9 unmappable rows'
  own cites (cite-111), the pin-only additions in by_design (cite-105/106/108).
- **Pins:** go-fabric v0.31.0 (module cache), go-ha-catalog v0.5.0, core 2026.11.3 (export), matter.js
  `862ad75f`, home-assistant-matter-hub `664575a`, connectedhomeip `6170af84` (`git show <pin>:<path>`).
- **Result:** 49 items: 44 hold, 4 wrong range, 1 wrong statement (SR-26). Nits (a line short or long, the
  statement unaffected) are named in the "holds" rows and need no fix.

## Table

| ID | file:line | verdict | reference path:line @pin | fix proposal |
| --- | --- | --- | --- | --- |
| SR-01 | rows/camera.yaml:30, docs/by_design.md:248 | holds | connectedhomeip data_model/1.7/clusters/CameraAVStreamManagement.xml:173-185 @6170af84 (VideoCodecEnum, H264 `mandatoryConform`) | — |
| SR-02 | rows/camera.yaml:31 | holds | camera-app/linux/include/camera-device.h:41-43 (4096, 128000000, 1), :47 (248832000), :51-52 (640x480), :57-58 (30, 120), :65-66 (1920x1080) @6170af84 | — |
| SR-03 | rows/camera.yaml:32 | holds | camera-device.cpp:1501-1506 GetVideoSensorParams, :1543-1555 MinViewport + one H264 RDTO point, :1582-1589 first JPEG snapshot entry, :1638-1642 {LiveView, Recording} @6170af84 | — |
| SR-04 | rows/camera.yaml:33 | holds | camera-device.cpp:1971-1972 mono LiveView Opus 1 ch 48000 Hz 24 bit; :1562-1570 GetMicrophoneCapabilities (8 ch, Opus, AAC-LC) @6170af84 | — |
| SR-05 | docs/by_design.md:245-246 | holds | camera-device.h:41-66, camera-device.cpp:1501-1589,1638-1642,1971-1972 @6170af84 (wide, contains every value named) | — |
| SR-06 | rows/camera.yaml:23,61; docs/by_design.md:253,265 | holds | go-fabric device/camera_gen.go:35-72 (Servers list: CAVSM M with VDO/ADO/SNP :37-41, WebRtcTransportProvider M :43-46, no OnOff) @v0.31.0 | — |
| SR-07 | rows/camera.yaml:24 | holds | device/device.go:568-578 `selection`: a selection missing a mandated feature → ErrConfiguration @v0.31.0 | — |
| SR-08 | rows/camera.yaml:25 | holds | device/defaults_camera.go:108-122 newAvStreamServer, :149-168 newProviderServer (ports + session bounds) @v0.31.0 | — |
| SR-09 | rows/valve.yaml:14 (caveat), :18 | holds | device/defaults_declared.go:138-160 @v0.31.0: Level/TimeSync only with a declared StateSource, else `notServed` → generated server; rows_gen declares `valveconfigurationandcontroldef.Declare` with HandleOpen/Close and no StateSource, so the row gets the generated server without Level | — |
| SR-10 | rows/valve.yaml:21 | holds | hub packages/backend/src/matter/endpoints/legacy/valve/index.ts:10-31 @664575a (opening/closing → Transitioning :15-17, open/close actions :22-23; the hub's ValveConfigurationAndControlServer names no Level) | — |
| SR-11 | rows/event.yaml:17 | holds | hub legacy/event/index.ts:12-24 @664575a (EventEndpointTypeMulti, EventEndpointTypeSimple: GenericSwitchDevice) | — |
| SR-12 | rows/event.yaml:18 | holds | hub behaviors/generic-switch-server.ts:191-195 @664575a (currentPosition 1, initialPress, currentPosition 0, shortRelease previousPosition 1) | — |
| SR-13 | docs/by_design.md:88-90 | holds | core script/entity.py:292-296 (is_on = script.is_running), scene/entity.py:20-26 (state = last activation; `@property` at :19, nit), automation/entity.py:320-324 (is_on: triggers attached or enabled) @2026.11.3 | — |
| SR-14 | rows/automation,button,scene,script.yaml:19 | holds | cluster/onoff/server.go:759-775 @v0.31.0 (MatterInvoke: registered handler first, else server; Handle registers; :776-782 Emit rightly left out) | — |
| SR-15 | docs/by_design.md:108 | holds | cluster/onoff/server.go:763-767 @v0.31.0 (falls to s.srv.MatterInvoke) | — |
| SR-16 | docs/by_design.md:106 | holds | cluster/spec/onoff/definition_gen.go:290-342 @v0.31.0 (Commands: Off M, On/Toggle !OFFONLY, OffWithEffect/OnWithRecallGlobalScene/OnWithTimedOff LT; 342 closes the list) | — |
| SR-17 | rows/lock.yaml:21, docs/by_design.md:121 | holds | cluster/lock/doorlock_server.go:122-129 (StateSource = lockdef.StateSource), :856-884 lockCommand (lock stops / unlock arms relock with the timeout), :1006-1019 LockInvoke Lock/Unlock/Unbolt @v0.31.0 (nit: :1008-1019 is the dispatch proper) | — |
| SR-18 | rows/lock.yaml:22, docs/by_design.md:127, rowports.go | holds | doorlock_server.go:672-690 sourceAdapter @v0.31.0 (jammed → NotFullyLocked, !observed → null; nit: the Unlocked branch is :691) | — |
| SR-19 | rows/lock.yaml:23 | wrong range | cluster/spec/doorlock/server_gen.go:932-958 (StateSource doc + interface) @v0.31.0; :959-963 is the AuthStore doc. :1066-1067 and device/defaults.go:534-553 hold | `932-963` → `932-958` (as rowports.go already cites; I2's fact note says the same span) |
| SR-20 | docs/rows.md:230, ports.go, plan.go | holds | device/device.go:492-496 (declared with port → error), :498-506 (else generated server, commands unimplemented until handlers) @v0.31.0 | — |
| SR-21 | rows/cover.yaml:22 | holds | cluster/cover/windowcovering_server.go:375-378 (Lift or Tilt), :393-400 (Type, EndProductType CheckValue loop) @v0.31.0 | — |
| SR-22 | rows/cover.yaml:21,30-31; docs/by_design.md:139-140,150,160,172,206,224 | holds | cluster/spec/windowcovering/definition_gen.go:96,105,120 (EndProductType), :245,252,253,255 (Type), :37,40,51 (PA_LF) @v0.31.0; the LF & TL list in cover.yaml:21 matches :104,106-109,120,253,255 | — |
| SR-23 | rows/light.yaml:117 | wrong range | cluster/spec/colorcontrol/colorconversion.go:118-171 @v0.31.0 (RGBToXY :118-134, XYToRGB :139-171); the TSV's 118-160 ends inside XYToRGB's max-normalisation block | `118-160` → `118-171` |
| SR-24 | rows/media_player.yaml:23 | holds | device/defaults_media.go:63-72 @v0.31.0 (newMediaPlaybackServer, notServed without Playback port) | — |
| SR-25 | rows/sensor.yaml:433,460 | holds | electricalpowermeasurement/definition_gen.go:659-666 (Frequency 0 to 1000000), :689-696 (PowerFactor -10000 to 10000) @v0.31.0 | — |
| SR-26 | rows/sensor.yaml:98 (carbon_dioxide), :165 (pm25), :186 (pm10) | wrong statement | cluster/measurement/concentration.go:121-124 @v0.31.0 says the *other seven* kinds read Unknown; CO2, PM2.5, PM10 are graded: cluster/measurement/concentration_selection.go:163-189 `airQualityBands` (co2Bands :193-195, pm25Bands :196-…) | see verdict 1 below |
| SR-27 | rows/sensor.yaml:121,144,207,229,251,274,297 | holds | concentration.go:121-124 @v0.31.0 (CO, NO2, Ozone, Formaldehyde, PM1, Radon, TVOC: no guideline, Unknown) | — |
| SR-28 | rows/sensor.yaml:319,568 | holds | go-fabric docs/guides/embed-in-a-daemon.md section 3 = lines 80-141 @v0.31.0 (NewElectricalSensor :91, powersourcedef.Declare :97, :125) | — |
| SR-29 | plan.go:429-431 (I1, old pinless `endpoint/spec.go:159-166`) | holds | bridgeddevicebasicinformation/definition_gen.go:430-436 (VendorName max 32), device/bridged_basic_information.go:75-82 (checkBridgedInfoOptions → ErrConfiguration), endpoint/spec.go:56-61 (VendorName served as stated, beyond refuses) @v0.31.0 | — |
| SR-30 | plan.go:436-439; docs/by_design.md:10-12,23 | holds | definition_gen.go:542-548 (SerialNumber max 32), cluster/spec/write.go:405,833-835 (StringLength bytes), device/bridged_basic_information.go:68-73, :21-25 (UniqueId assembler-owned), endpoint/spec.go:62-70 @v0.31.0 | — |
| SR-31 | options.go:32,117-121,229 | holds | im/status.go:72 (0x85); modeselect/definition_gen.go:252 (SupportedModes max 255, attr at :247), :54 Mode uint8, :53 Label max 64, :235 Description max 64; device/defaults_declared.go:163-171 (ModeSource needed) @v0.31.0 | — |
| SR-32 | plan.go:549-551 | holds | device/device.go:171-203,206-288 (New, buildDevice, `d.subscribe()` at :288), lifecycle.go:141-155, defaults_declared.go:351 (b.bind of the TimeSource notifier; nit: :348-352 is the whole subscription) @v0.31.0 | — |
| SR-33 | rows/binary_sensor.yaml:143-145 | holds | go-fabric device/types_gen.go:9-101 (committedTypes, file ends :101) @v0.31.0; core binary_sensor/const.py:11-99 (BinarySensorDeviceClass, :98 WINDOW last) @2026.11.3 | — |
| SR-34 | rows/camera.yaml:59-61 | holds | core camera/entity.py:513-536 (camera_capabilities: stream types only under STREAM) @2026.11.3; camera_gen.go:35-72 @v0.31.0 | — |
| SR-35 | rows/climate.yaml:282-284 | holds | thermostat/definition_gen.go:1812-1813 (HEAT, COOL "AUTO, O.a+") @v0.31.0; core climate/const.py:24-37 (HVACMode off/heat/cool/heat_cool) @2026.11.3 | — |
| SR-36 | rows/media_player.yaml:208-210 | holds | matter.js speaker.element.ts:18-19 (OnOff M, LevelControl M) @862ad75f; core media_player/services.py:96-106 (TURN_ON, TURN_OFF), :168-197 (VOLUME_SET, VOLUME_MUTE) @2026.11.3 | — |
| SR-37 | rows/number.yaml:6-8, rows/text.yaml:6-8 | holds | types_gen.go:9-101 @v0.31.0; core number/entity.py:78-79, text/entity.py:34-35 (class + docstring) @2026.11.3 | — |
| SR-38 | rows/sensor.yaml:588-590 | holds | types_gen.go:9-101 @v0.31.0; core sensor/const.py:105-558 (SensorDeviceClass) @2026.11.3 | — |
| SR-39 | rows/sensor.yaml:594-596 | holds | core sensor/entity.py:255-261 (device_class: attr, description, else None) @2026.11.3 | — |
| SR-40 | rows/vacuum.yaml:73-75 | holds | core vacuum/const.py:55,70 (VacuumEntityFeature, START = 8192), vacuum/services.py:94-99 (START needs START) @2026.11.3 | — |
| SR-41 | docs/by_design.md:39-40,101,121,188-195,292-293 (pin-only / cite-108) | holds | matter.js boolean-state.resource.ts:26-30, DoorLockServer.ts:203-205,956-974, WindowCoveringServer.ts:579-584,598-614,601-606,607-613 @862ad75f; hub on-off-server.ts:168-172, fan-control-server.ts:756-766, cover/index.ts:34-49, bridge-data.ts:102-110 @664575a | — |
| SR-42 | docs/rows.md:268-269 (pin-only) | holds | cluster/spec/write.go:657-685 boundExact (func :655-686), :604-609 (satisfiesInt doc: "a bound the runtime cannot evaluate holds, as in satisfies") @v0.31.0 | optional: `:584-603` (satisfies, where the rule runs) |
| SR-43 | rows/camera.yaml:28 (`same`) | wrong range | cluster/camera/avstream.go:279-322 @v0.31.0 (chipDefaults doc :279-282, func :283-322); :323-326 is checkAvStreamConfig's doc | `282-326` → `279-322` |
| SR-44 | rows/vacuum.yaml:21 (`same`) | wrong range | device/defaults_ports.go:32-34 @v0.31.0 ("without the port the cluster keeps the generated server"); :30-31 are `)` and a blank line | `30-33` → `32-34` |
| SR-45 | rows/event.yaml:14-15 (`same`) | holds | switchcluster/definition_gen.go:30-31,38,40,52-53; server_gen.go:181-193,227-239 @v0.31.0 | — |
| SR-46 | rows/camera.yaml:26-27,29 (`same`) | holds | webrtctransportprovider/server_gen.go:316-366 (MaxSessions … EvictAcrossFabrics); avstream.go:214-218 (ErrNoStreamPort); cameraavstreammanagement/definition_gen.go:443,617 @v0.31.0 | — |
| SR-47 | rows/climate.yaml:20-21,52-53,58,276; rows/fan.yaml:26 (`same`) | holds | thermo/thermostat_server.go:1166-1185 (OriginControllerWrite :1185), :1738-1753 (OriginCommand :1753); setpoints.go:180-197; presets.go:238-249; cluster/spec/server.go:105-110,520-531 @v0.31.0 | — |
| SR-48 | rows/light.yaml:21,209; media_player.yaml:21-22,101; select.yaml:16; sensor.yaml:97,520,539; cover.yaml:32 (`same`) | holds | levelcontrol/values.go:19-44,28-44; mediaplayback :45-48,159-162,178-183,473-476; keypadinput :91-94,230-232,243-245,262-264; modeselect :30-40,52-56; co2 :45,79-81,96-103; flow.go:34-38; soilmeasurement :41-47,120,146-155; device/defaults.go:449-458 @v0.31.0 | — |
| SR-49 | rows/vacuum.yaml:19-20; plan.go camera comments (`same`) | holds | rvcrunmode :52-67,89-93,139-142,186-198,221,240-243; rvcoperationalstate :42-47,67-85,172-182,203-206; device/options.go:288-315 (hasPorts); camera/provider_cap.go:54-56; provider.go:142; defaults_camera.go:149-153,154-156 @v0.31.0 | — |

## Verdict 1 — I2's observation (sensor.yaml carbon_dioxide / pm25 / pm10)

**The note is false for those three rows.** The cited lines, go-fabric `cluster/measurement/concentration.go:121-124`
@v0.31.0, say the seven kinds CO, NO2, Ozone, Formaldehyde, PM1, Radon and TVOC have no guideline in
`airQualityBands` and so read Unknown, and that they are installed "the same way the CO2 / PM2.5 / PM10 kinds
are". The cite itself sets the three apart. `cluster/measurement/concentration_selection.go:163-189` @v0.31.0
grades CO2 on the UBA indoor scale (Good ≤1000 ppm, Poor ≤2000, VeryPoor above, `co2Bands` :193-195) and
PM2.5/PM10 on the WHO 2021 24-h guideline (`pm25Bands`, `pm10Bands`, :196-…), through
`measurement.go:1440` (`bands, graded := airQualityBands(s.class)`). So "AirQuality reads Unknown beside a
concentration" does not hold for go-fabric's kit on these three kinds.

**What the row serves:** every one of the 10 rows declares AirQuality only with
`initial: [{attribute: AirQuality, const: AirQualityUnknown}]` and has no `attributes` line. The row does not go
through go-fabric's measurement materializer (the cite describes that path, not the row's). So the row serves
AirQuality = Unknown for its whole life on all 10 rows, CO2/PM2.5/PM10 included. That value is spec-valid (the
cluster is mandatory, Unknown its "no grade" member), so nothing on the wire is wrong. The row grades less than
go-fabric's own kit does, and its cite justifies the gap with a sentence that, for these three, says the opposite.

**Fix proposal:** split the shared air-quality cite list for carbon_dioxide, pm25 and pm10. Either
(a) narrow the note: cite `concentration_selection.go:163-189 @v0.31.0` with "go-fabric's kit grades CO2 (UBA)
and PM2.5/PM10 (WHO 2021); this row holds AirQuality Unknown: no grading", recorded as a known
divergence or caveat; or (b) grade like the kit. The row format has no range-to-enum mapping today, so that is
row-format work. (a) now and (b) as later row work is the owner's call, as I2 asked.

## Verdict 2 — I1's observation (fan/fan FanControl line 3, `change: [PercentSetting]`)

**Confirmed: the line can never fire.** Per docs/rows.md:129-139, `change` hands out a change that the kit's
server made while running a command. Without `writes: true` it catches nothing from a write. FanControl's only
command is Step, conformance `STEP` (go-fabric `cluster/spec/fancontrol/definition_gen.go:46,327` @v0.31.0).
The row selects Rocking, AirflowDirection and Auto only (rows/fan.yaml:34-37), never Step, so no command exists.
The row also declares no StateSource, so FanControl is the generated server
(`device/defaults_ports.go:64-68`, `device/device.go:498-507` @v0.31.0), which runs no kit write rules and no
command until a handler is registered. Selecting Step would not revive the line either: a Step on the generated
server needs a `handle: Step` line, not a `change` line. The `neverDelivers` entry
(trace_test.go:65) states this correctly.

**Fix proposal:** drop the `change: [PercentSetting]` line (rows/fan.yaml:80-84) and its `neverDelivers` entry.
Owner/I2 row question, as I1 asked. If Step is ever wanted, that is a new `handle: Step` line with its own
mapping.
