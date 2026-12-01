# Phase 1 fix wave: pre-merge read

Pre-merge reader (Opus; the reference read of the two coordinator rows in the Fable role under the owner's
rule), 2026-12-01. Branch `review/p1` at HEAD `6bd3c18`; diff `git diff 73ca8e5 HEAD -- . ':!rows_gen.go'
':!docs/rows.md' ':!notes'`, plus the prose of `docs/rows.md` and the parts of `rows_gen.go` a finding needs.
Read: `CLAUDE.md`, decisions 95–102, `phase-1-fix-rows.md`, `phase-1-fix-loader.md`, `phase-1-second-read.md`.
Pins: go-fabric v0.31.0 (module cache), core 2026.11.3 (the export), home-assistant-matter-hub @664575a
(`git show`). Probes ran in a copy (`scratchpad/p1-pm/repo`), against `git archive 73ca8e5` (`base`) and
`git archive 9cd9c27` (`pre`, before the two coordinator rows); single `go test -run`, no gate.

Counts: 0 high, 3 medium, 2 low, 4 note.

Decisions: 98 (AutoMode stays, MinSetpointDeadBand 0, deadband refusal gone), 99 (FanMode preset, else
percentage, else refused) and 102 (OffHigh / OffHighAuto, High → `payload_on`, Fan kept, `docs/by_design.md`)
are implemented as stated. 100 is implemented for handlers and the veto, with one over-reach (pre-150: an optional
command now advertised) and one gap (pre-152: a fan's PercentSetting). 101 is scope only.

Reference read of the coordinator rows:
- `rows/climate.yaml:165-169,178-182` (cool-only cooling setpoint → `temperature` in Off/Dry/FanOnly): **the
  reference holds** — core `climate/services.py:86-163` @2026.11.3 has one `temperature` and no mode gate; the hub
  sends `climate.set_temperature {temperature}` whatever the mode (`climate-thermostat-server.ts:451-466`
  @664575a) and reads `temperature` as the setpoint in every non-range mode (`:345-361`). **The row's form does
  not**: the `when` on a write line is a veto failure for every other entity (pre-151).
- `rows/fan.yaml:43-44,115-118` (OffHigh / OffHighAuto, High → `payload_on`): **holds** — go-fabric
  `cluster/spec/fancontrol/definition_gen.go:107-112` @v0.31.0 (OffHigh `[!AUT]`, OffHighAuto `[AUT]`) agrees with
  the row's Auto feature (`when: preset_modes any [auto]`, `fan.yaml:35`); hub `fan-control-server.ts:756-766`
  and `fan/index.ts:49-72` @664575a say what the cite says. Probe: an on/off fan reports sequence 5; Low and
  Medium → CONSTRAINT_ERROR; High → `"ON"`; Off → `"OFF"`. Wording of the by_design entry: pre-157.

| ID | sev | file:line | claim | evidence | proposed fix |
| --- | --- | --- | --- | --- | --- |
| HM-P1-pre-150 | medium | `internal/gen/conformance.go:85-95`; `internal/gen/gen.go:1461-1476` | `commandPresence` treats an **optional** command as present (`Applicability != 0` includes Optional). An optional command is on go-fabric's server only once a handler is set (`cluster/spec/windowcovering/server_gen.go:416-434` @v0.31.0 pattern: `if d.Handle<X> != nil { decl.Elements.Commands = append(…) }`). So the refusing `else` handler *adds* the command. Live case: RvcOperationalState `GoHome` (conformance `O`, `rvcoperationalstate/definition_gen.go:538-540`) on a vacuum without `RETURN_HOME` is now in AcceptedCommandList and answers INVALID_COMMAND; before the wave it was not accepted (UNSUPPORTED_COMMAND). A controller now shows a "return to dock" it cannot use. Contradicts `docs/rows.md` Commands ("wherever go-fabric serves the command"), the changelog bullet ("wherever go-fabric serves it") and the function's own comment (`conformance.go:25-28`: a command not judged by features is "left to go-fabric", the code refuses it). Latent the same way for `GoToLift/TiltPercentage` with LF/TL without PA_* (`[LF]`), which no row selects today. | M: probe `TestProbeGoHomeAccepted` (vacuum `START, PAUSE, STATE`): HEAD accepts `0x00 0x03 0x80`, GoHome → InvalidCommand; base `73ca8e5` accepts `0x00 0x03`, GoHome → UnsupportedCommand | Count a feature subset as present only where the command is **mandatory** (`ApplicabilityMandatory`); an all-optional result is `"false"` (no handler, go-fabric answers unsupported). Keep `""` for a non-feature name only where the command is mandatory otherwise (Pause `"Resume, O"`: Resume is always handled). Fix the comment. Add `{"RvcOperationalState", "GoHome", "false"}` and `[LF]`-only cases to `TestCommandPresence` and a row test: vacuum without RETURN_HOME, AcceptedCommandList without `0x80`. |
| HM-P1-pre-151 | medium | `rows/climate.yaml:165-169` (commit `4173144`) | The cool-only **write** line has `if` SystemMode not in Auto/Heat/Cool and `when: *coolonly`. Under the veto rule (a line whose `if` holds and whose `when` excludes the entity counts as failed, `docs/rows.md` Commands; `phase-1-fix-rows.md` "Decided differently", item 3) every thermostat that has `heat` now refuses an OccupiedCoolingSetpoint write in Off, Dry or FanOnly with CONSTRAINT_ERROR. Before `4173144` the server held it (success), as it still does in Heat. A heat pump (`off, heat, cool`) switched off is the common case; a controller writing both setpoints while off gets an error. `TestClimateCoolOnlySetpointInEveryMode` covers only the cool-only entity, `TestClimateWriteOfTheOtherMode` only Heat and Cool. | M: probe `TestProbeDualOffCoolWrite` (modes `off, heat, cool, dry`, write 2300): HEAD off → ConstraintError, dry → ConstraintError, heat/cool → nil; `pre` (`9cd9c27`) and base: all nil | Drop the write line `:165-169`; give the cool-only change line `:178-182` `writes: true` (the form the Auto-without-RANGE lines use for exactly this reason). Add a heat+cool case in Off/Dry to `TestClimateWriteOfTheOtherMode` (write accepted, `noMore`). |
| HM-P1-pre-152 | medium | `rows/fan.yaml:63-73` | Decision 100 does not reach the fan's PercentSetting: a non-zero PercentSetting write (and its change line) goes to `percentage` with no `SET_SPEED` gate. On a one-speed fan (OffHigh, decision 102) the write succeeds and hands out `percentage 50`, which core refuses (`fan/services.py:70-79` @2026.11.3, the row's own cite). PercentSetting is mandatory in FanControl, and the hub moves exactly these fans to OnOffPlugInUnit to avoid controllers' speed sliders (`fan/index.ts:49-52` @664575a comment). Pre-existing, but decision 102 makes this the fan's served shape. | M: probe `TestProbeOffHighFan` (on/off fan): PercentSetting 50 → err nil, command `percentage "50"`; PercentSetting 20 → `percentage "20"` | Gate both `percentage` lines `when: {features: {any: [SET_SPEED]}}`, and for `none: [SET_SPEED]` either send `payload_on` (as FanMode High on OffHigh) or let the veto refuse. Which of the two is a decision for the owner (Fable verdict first); the hub's answer is "no FanControl at all". |
| HM-P1-pre-153 | low | `rows/climate.yaml:105-108` vs `:155-163` | Write and state are asymmetric outside the setpoint's own mode: the heating setpoint is written to `temperature` in Off/Dry/FanOnly (and the cool-only cooling setpoint in every mode, `4173144`), but `temperature` is read back only in `heat`/`cool`/`heat_cool` (`state_in`). A write in Off is held as written (Home Assistant's snap to its step is not reflected), and a change made in Home Assistant while off is not seen. The hub reads `temperature` in every non-range mode (`climate-thermostat-server.ts:345-361` @664575a). Not a regression. | M: probe `TestProbeOffSetpointState` (state off, temperature 24): heat-only → heating 2000, cool-only → cooling 2600 (the default), the same at HEAD and base | Phase 2 or later, with a Fable read: for an entity with one setpoint family, `state_in` the non-range states; for heat+cool the hub's choice (`temperature` feeds both outside range modes) collides with HM-P1-row-102. |
| HM-P1-pre-154 | low | `changelog.md` (`[Unreleased]`, the FanMode bullet after the OffHigh one) | "a fan with neither refuses it" contradicts the OffHigh bullet just above: a fan with neither `SET_SPEED` nor a speed preset now turns High into `payload_on` and does not advertise Low/Medium. | I | "…else, with `SET_SPEED`, to the percentage 33, 66 or 100; a fan with one speed turns High on (OffHigh); otherwise the speed is refused." |
| HM-P1-pre-155 | note | `internal/gen/conformance_internal_test.go` | `TestCommandPresence` has no optional (`O`, `[LF]` alone) and no non-feature (`Resume, O`) case, so it does not bite pre-150. | I | With pre-150's fix. |
| HM-P1-pre-156 | note | `rows/climate.yaml:155-163` (second read R10) | For a heat+cool entity the other mode's setpoint write is still held silently (heating in Cool; cooling in Heat). `docs/rows.md` states it ("an `if` that does not hold is not a refusal"), so it is the documented reading of decision 100, not a gap. Recorded so pre-151's fix keeps it, not turns it into a refusal. | M: `TestProbeDualOffCoolWrite` heat → nil | None; keep. |
| HM-P1-pre-157 | note | `docs/by_design.md:283-293` ("A fan with one speed") | "home-assistant-matter-hub serves such a fan as an OnOffPlugInUnit": the hub's test is no `SET_SPEED` and no preset other than `auto` (`fan/index.ts:40-52` @664575a, `speedPresets`); the row's is no `low`/`medium` preset. A fan with presets `sleep` or `high` is OffHigh here and a multi-speed Fan in the hub. | I (`git show 664575a:…/fan/index.ts`) | "…serves a fan without `SET_SPEED` and without a preset other than `auto` as an OnOffPlugInUnit". |
| HM-P1-pre-158 | note | `notes/review/2026-11-28/phase-1-fix-loader.md` (Choices, gen-57 and bound-53) | Two report statements do not match the code: the method rule is given as `[a-z][a-z0-9]*(_[a-z0-9]+)*`, but `rowfile.method` requires every word to start with a letter (`volume_2x` refused); "Switch's NumberOfPositions [is] not given by [its row]", but `rows/event.yaml:22` gives it (`const: 2`); CurrentPosition is a `const` there and exempt, so the outcome stands. | I | Notes only: correct the two lines, or leave and point here. |

Checked without a finding: `plan.go` `refused` (Build devices dropped, `built` set under `p.mu`; `Apply` reads
`built` under the lock), `Close`/`OnChange`/`OnDiscard` after Close; `options.go` `clean`/`cut` and the select's
undelivered refusal; `snapshot.go` map size; `value.go` `aboveInt64` (a uint64 peer above MaxInt64 is no bound in
`toInt`); generator holds (`hold`/`flushHolds` after the materializer, before the fixer, in declare and apply;
once per attribute); `unheld`/`boundRefs` incl. the vacuous rule; `partConstant`; `literal`'s identifier check;
`run` computing both outputs first; the loader's refusals (feature keys, platform, unmappable extras, finite
numbers, wide integers through `intLiteral`). Phase-0 fixes: the refusals of decision 95 (`undelivered`) and the
handler shape are unchanged apart from the guard's `else`; no regression found besides pre-150. The new tests
bite what they name (`TestRefusedPlanServesNothing` breaks the last endpoint after a built one;
`TestClimateCoolOnlySetpointInEveryMode` failed before `4173144`), except pre-155.

## Not read

- `rows_gen.go` beyond the vacuum, tv OnOff, WindowCovering and thermostat handlers; the table of `docs/rows.md`.
- `internal/rowfile/rowfile_test.go` and `gen_test.go` beyond the diff hunks; `rows_media_test.go`, the
  media_player and lock rows (second read R24–R33 taken as read).
- go-fabric's FanControl server logic for a PercentSetting write on OffHigh (the probe shows FanMode staying Off
  after PercentSetting 50; not followed).
- matter.js; connectedhomeip; go-ha-catalog; the consumers (how they fill `supported_features`, second read R12).
- `docs/by_design.md` other than the two entries the diff touched; `CONCEPT.md`; README.
