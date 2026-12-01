# Phase 3 fix wave — I2 (rows, docs, cite tool, supply)

Branch `p3-i2` from `23ecfc4`. Commits: `2f3c1d9` (citations), `644a61e` (script/cite, Makefile, notes/go.mod,
x/mod), `c7e0110` (docs), `3234e35` (errcheck), then `regen` (last; the coordinator drops it).
Guards at `3234e35` + regen: `go test -count=1 ./...` ok (6 packages), `golangci-lint run` 0 issues (main and
`.golangci-deprecated.yaml`), `gofumpt -l .` empty, `go mod tidy -diff` clean, `make licenses` exit 0. `go run
./script/cite`: 30 of 499 citations red, all in I1's files (`ports.go`, `plan.go`, `options.go`, `binding.go`,
`rowports.go:24`, `rows_*test.go`, `internal/gen/bounds.go:233`); none in rows, docs, README, CONCEPT, CLAUDE,
`internal/rowfile`. `make cite-check` with the core export and the three clones: the same 30 + 1 (`rowports.go:24`
attributes its doorlock path to matter.js until I1 pins it), nothing in my set.

## Items

| ID | Commit | What changed | Guard, bite (mutation → red) |
| --- | --- | --- | --- |
| cite-101 (+150) | `2f3c1d9` | 68 row cites, 17 doc cites re-pointed to v0.31.0 by (file, line, span): the `same` spans of the map, the `read` entries read again (fact note); the 2 `no-lines` guide cites pin bump only | `script/cite`: M1 pin compare off → `TestForms`, `TestRepository` red; go.mod's go-fabric set to an unnamed `v0.99.0` → every go-fabric cite red (`TestRepository`) |
| script/cite (cite-101, -112; dec. 89, 109, 110) | `644a61e`, `3234e35` | new tool, stdlib only; `make cite` in `make ci`, `make cite-check CORE= MATTERJS= HUB= CHIP=` local; forms in its doc (colon follow-ons only, "at N" not read) | M2 range end off, M3 follow-ons off, M5 no-pin off, M6 Go comment lines not joined, M7 own-file check off → `TestForms` red; M4 table skip off → `TestGeneratedTableSkipped` red |
| `-list` floor | `644a61e` | floor **480**, not 574: unit C's 574 counted the word "matter.js" as a path 94 times (`inv.jsonl`: 474 cites with lines + 6 file sections + 94 "matter.js"); the tool recognises 499 now | `TestRepository` |
| [109] chip `6170af84` | `2f3c1d9` | 4 fan cites already at `6170af84`; the 7 camera cites read at `6170af84` and re-pointed; every stated fact holds there (fact note) | pin check |
| cite-108 | `2f3c1d9` | matter.js `db021da0` → `862ad75f` (cover.yaml:36-37, by_design:188); go-hamqtt `plan.go:163` is I1's | pin check (bite test "a second matter.js pin") |
| cite-100 [113] | `2f3c1d9` | valve caveat: "the row serves the generated valve server without the Level feature"; cites defaults_declared.go:138-160 @v0.31.0, hub valve/index.ts:10-31 @664575a | range check |
| cite-102 (+151) | `2f3c1d9` | event.yaml: two cites, `legacy/event/index.ts:12-24` and `behaviors/generic-switch-server.ts:191-195` @664575a | range check |
| cite-103 | `2f3c1d9` | by_design:88-90 → `script/entity.py:292-296`, `scene/entity.py:20-26`, `automation/entity.py:320-324` at `2026.11.3` | `make cite-check` |
| cite-105/106/107 | `2f3c1d9` | by_design full paths with pins (150, 172, 206, 224), pins after every cite (12-23, 38-39, 101, 108, 160, 194-195, 247-249, 292, 310), the doorlock follow-on spelled (`:672-690` @v0.31.0); rows.md:262; rowfile.go:807 `@v0.5.0` | "a bare name that does not resolve", "no pin", "a follow-on after another path" |
| cite-109 | `2f3c1d9` | water_heater.yaml:11 `6919-7163` | range check |
| cite-110 | `2f3c1d9` | all catalog "at N" → `:N` (8 lines); climate: `temperature_high_command_topic :1739, temperature_low_command_topic :1759` | "at N is no follow-on" |
| cite-111 | `2f3c1d9`, `c7e0110` | 9 unmappable rows carry own cites; `no cites` checked before the unmappable return; fixture and fuzz seed get cites; CLAUDE.md:69 restated | `TestParseRefuses/unmappable_no_cites`; the old order → red |
| cite-112 | `644a61e` | own-file ranges against the working tree | M7 |
| doc-50 | `c7e0110` | `### What a host must do` (6 bullets) and `### Removed` (verifier's api-04 line) under `[Unreleased]`; each bullet checked against its entry (Fixed 17-21, 51-73, 112-119; Changed 153-157, 186-191) | — (release `verify` step is the coordinator's) |
| doc-53 | `c7e0110` | rows.md "Commands" change-line exception; changelog refusal bullets narrowed to handle/write lines; README Security bullet | the two pinning tests (I1's) |
| doc-54 | `c7e0110` | rows.md "Events": RFC 3339 not-later rule | `TestEventReplayIsNoPress` (I1) |
| doc-55 | `c7e0110` | README status, feature summary + link to the generated table, development block | — |
| doc-56 | `c7e0110` | notices v0.31.0 / v0.42.0 / v0.5.0, module paths named, x/mod section | I1's `notices_test.go` |
| doc-65 | `c7e0110` | CONCEPT status, consumers, `node` test-only, `Record<Event>`; lines 20-22 and 26-29 keep their sentences (consumer-152) | — |
| doc-67 | `c7e0110` | issue template → `thingfabric/go-ha2fabric/issues` | — |
| sup-51 | `644a61e` | `--allowed_licenses=Apache-2.0,MIT,BSD-2-Clause,BSD-3-Clause --ignore modernc.org/mathutil` | without `--ignore`: exit 1, "Not allowed license found for library modernc.org/mathutil"; with: exit 0 |
| sup-57 | `644a61e` | four `_VERSION ?=` pins, `make setup` installs all four, govulncheck v1.10.0 | I1's `TestToolPins` |
| sup-59 | `644a61e`, `c7e0110` | `make test-386`; CLAUDE.md guard set and commands | — |
| sup-63 [111] | `644a61e` | `notes/go.mod` in go-hamqtt's form; `script/cite/zip_test.go` (`golang.org/x/mod/zip` over `git ls-files`) | without `notes/go.mod`: 81 `notes/` entries → red (194 files, 814 915 bytes); with: 113 files, 356 428 bytes, green |

## Fact note (reference path:line @pin → statement; every changed cite that is not a `same` re-point)

go-fabric @v0.31.0 (module cache):
- `cluster/onoff/server.go:759-775` → MatterInvoke runs a registered handler first, else the server; Handle registers (rows automation/button/scene/script:19). TSV said 759-782; 776-782 is `Emit`, left out.
- `cluster/onoff/server.go:763-767` → MatterInvoke falls to `s.srv.MatterInvoke` (by_design:108; same text).
- `cluster/spec/onoff/definition_gen.go:290-342` → the Commands list: Off M, On/Toggle `!OFFONLY`, the three LT commands `LT` (by_design:106; TSV 290-337 cut OnWithTimedOff).
- `cluster/lock/doorlock_server.go:122-129` StateSource = lockdef.StateSource; `:856-884` lockCommand: unlock arms the auto-relock with UnlockWithTimeout's timeout; `:1006-1019` LockInvoke with LockDoor/UnlockDoor/UnboltDoor (lock.yaml:21, by_design:121). `:672-690` sourceAdapter: NotFullyLocked while jammed, null while not observed (lock.yaml:22, by_design:127).
- `cluster/spec/doorlock/server_gen.go:932-963` StateSource doc and interface (relock arrives as LockDoor); `:1066-1067` Declare.StateSource. `device/defaults.go:534-553` newDoorLockServer hands it to lock.New (lock.yaml:23).
- `device/device.go:568-578` selection: a selection leaving out a mandated feature is ErrConfiguration (camera.yaml:24). `:492-506` a declared cluster without its port fails, otherwise the generated server (rows.md:230).
- `device/defaults_camera.go:108-122` newAvStreamServer on the Declare's ports; `:149-168` newProviderServer on ProviderPort with the session bounds (camera.yaml:25).
- `cluster/cover/windowcovering_server.go:375-378` Lift or Tilt required; `:393-400` Type and EndProductType checked by CheckValue (cover.yaml:22; TSV 393-401 took the next loop's first line).
- `cluster/spec/colorcontrol/colorconversion.go:118-160` RGBToXY and XYToRGB through the max normalisation (light.yaml:117).
- `device/defaults_media.go:63-72` newMediaPlaybackServer, not served without its port (media_player.yaml:23).
- `cluster/spec/electricalpowermeasurement/definition_gen.go:659-666` Frequency 0 to 1000000; `:689-696` PowerFactor -10000 to 10000 (sensor.yaml:433, 460).
- `cluster/measurement/concentration.go:121-124` the seven kinds without a guideline read AirQuality Unknown (sensor.yaml, 10 rows) — **see request 1**.
- `device/defaults_declared.go:138-160` newValveServer: on a declared StateSource, the selection's Level and TimeSync features; without one notServed → generated server (valve.yaml:18, caveat :14).
- `cluster/spec/windowcovering/definition_gen.go`: `:96` EndProductType RollerShade LF & !TL, `:245` Type Rollershade LF & !TL, `:105` TiltOnlyInteriorBlind !LF & TL, `:120` EndProductType Unknown M, `:252` TiltBlindTiltOnly !LF & TL, `:253` TiltBlindLift LF & TL, `:255` Type Unknown O, `:37,40,51` the PA_LF lift attributes and GoToLiftPercentage (by_design:139-224).
- `device/types_gen.go:9-101` committedTypes, every generated device type (the "no counterpart" rows). `cluster/spec/thermostat/definition_gen.go:1812-1813` HEAT and COOL `AUTO, O.a+` (climate/no_heating_or_cooling). `device/camera_gen.go:35-72` Camera with WebRtcTransportProvider mandatory (camera/unmapped). `docs/guides/embed-in-a-daemon.md` section 3 is lines 80-141 at v0.31.0 (ElectricalSensor, powersourcedef.Declare).

connectedhomeip @6170af84 (older than `1dc3b69ed5e`; diffs: XML copyright line only, header drops the AmbientContextSensing manager, cpp −24 lines before the cited functions):
- `data_model/1.7/clusters/CameraAVStreamManagement.xml:173-185` VideoCodecEnum, H264 `mandatoryConform` (holds).
- `examples/camera-app/linux/include/camera-device.h:41-43,47,51-52,57-58,65-66` MaxContentBufferSize 4096, bandwidth 128000000, encoders 1, pixel rate 248832000, min resolution 640x480, snapshot 30 fps, video 120 fps, sensor 1920x1080 (holds).
- `examples/camera-app/linux/src/camera-device.cpp:1501-1506` VideoSensorParams; `:1543-1555` MinViewport and the one H264 RateDistortionTradeOff point; `:1582-1589` the first JPEG SnapshotCapabilities entry; `:1638-1642` supported stream usages LiveView and Recording (no Analysis at this pin; "LiveView among" holds); `:1971-1972` mono LiveView audio, Opus, 1 channel, 48000 Hz, 24 bit; `:1562-1570` MicrophoneCapabilities 8 channels, Opus and AAC-LC. No stated fact changed; the row's behaviour is untouched.

home-assistant-matter-hub @664575a: `legacy/valve/index.ts:10-31` ValveServer (Open/Transitioning/Closed, open/close actions), no Level; `legacy/event/index.ts:12-24` the two GenericSwitch endpoint types; `behaviors/generic-switch-server.ts:191-195` currentPosition 1, initialPress, currentPosition 0, shortRelease.

core @2026.11.3 (export): `script/entity.py:292-296` is_on = script.is_running; `scene/entity.py:20-26` state = last activation; `automation/entity.py:320-324` is_on; `climate/const.py:24-37` HVACMode off, heat, cool, heat_cool; `binary_sensor/const.py:11-99` BinarySensorDeviceClass; `sensor/const.py:105-558` SensorDeviceClass; `sensor/entity.py:255-261` device_class None when unset; `number/entity.py:78-79` NumberEntity; `text/entity.py:34-35` TextEntity; `camera/entity.py:513-536` stream types under STREAM; `media_player/services.py:96-106,168-197` turn_on TURN_ON, turn_off TURN_OFF, volume_set VOLUME_SET, volume_mute VOLUME_MUTE; `vacuum/const.py:55,70` START 8192, `vacuum/services.py:94-99` start needs START. matter.js @862ad75f `speaker.element.ts:18-19` OnOff and LevelControl mandatory.

go-ha-catalog @v0.5.0: `data/mqtt.json:1739` temperature_high_command_topic, `:1759` temperature_low_command_topic, `:6919-7163` the water_heater block; `data/icons.json:32,542,787` automation, media_player, script.

## Left out, decided differently

- `-list` floor 480 instead of 574 (above).
- Read lines differ from `repoint-read.tsv` where I read a tighter construct: onoff 759-775, onoff definition 290-342, cover 393-400 (noted above); by_design:150 cites `:96, 245` (both enums of the sentence) where the map had `:96`.
- The zip test lists `git ls-files` (tracked files), as the proxy zips a commit: `CreateFromVCS` refuses a git worktree (`isGitRepo` wants `<dir>/.git`), and `CreateFromDir` would count the untracked `held/` of the review worktree.
- CLAUDE.md:36-38 is written with the per-package rule in my words; I1's final wording was not available.

## Requests to the coordinator

1. **New finding (reference, rows/sensor.yaml carbon_dioxide, pm25, pm10):** the cite `concentration.go:121-124 @v0.31.0` ("AirQuality reads Unknown beside a concentration") states the seven kinds *without* a guideline; go-fabric grades CO2, PM2.5 and PM10 by `airQualityBands` (`cluster/measurement/concentration_selection.go:163-189` @v0.31.0; already so at v0.15.4, `airQualityGoodBelow`, `cluster/measurement/measurement.go:1176`). The rows hold AirQuality `const: AirQualityUnknown`; the cite's claim does not hold for those three rows. Re-pointed only; the row text and behaviour unchanged — a decision (narrow the note, or grade like the kit) for the owner.
2. After merging I1: `make cite` must be green — the 30 reds are I1's Go cites (incl. `rowports.go:24` pin after the path, `rows_select_test.go:76`, `internal/gen/bounds.go:233`); README:81 and by_design:273 cite `rowports.go:86-106` (own-file, checked against the tree) — re-check after api-04's renames.
3. `internal/arch` allow-list: `script/cite` (stdlib; `golang.org/x/mod/module`, `/zip` in its test). `script/coverfloor/floors.txt`: a floor or `exclude` line for `script/cite` (test-07), I1's file.
4. ci.yml (yours): run `make setup`, drop the env pins; `make cite` is in `make ci`; the `make test-386` step.
5. The `regen` commit is last; drop it and regenerate once.
