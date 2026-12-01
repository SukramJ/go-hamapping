# Phase 1 — the dispositions

Branch `review/p1` from `73ca8e5`; the pull request is squashed, its single
commits stay retrievable through the pull request's reference. Sources:
`phase-1-{R,G,T}.md` (the reviews), `phase-1-verify.md` (verdicts and the
final register, published with this pull request), `decisions.md` rows
98–102, the fix reports `phase-1-fix-rows.md` and `phase-1-fix-loader.md`,
the second read `phase-1-second-read.md`, the pre-merge read
`phase-1-premerge.md`. Decision 101 puts every confirmed row into this pull
request.

Work split: coordinator (runtime, generator rule of decision 100, merges,
the rows after the second read); implementer `p1-rows` (the table, briefs
`notes/briefs/2026-12-01-p1-fix-rows.md`); implementer `p1-loader` (loader
and generator, `…-p1-fix-loader.md`). Every guard was shown red without its
fix (bite proof), unless the row says otherwise.

| ID | Disposition | Test or guard |
| --- | --- | --- |
| HM-P1-state-01 (high) | fixed `b027826` (decision 98): `MinSetpointDeadBand` 0 under AutoMode in both thermostat rows; the `autoDeadband` refusal dropped (`options.go`) | heat_cool 21/22 served 2100/2200, heat 34 → 3400, no `initial_setpoints_adjusted` WARN (`rows_climate_test.go`) |
| HM-P1-row-100 (high) | fixed `70768c3`: bar ×1000, cbar ×10 | table test over every pressure unit of catalog `sensor.json` against core's factors |
| HM-P1-row-101 (high) | fixed `e54828e` (decision 98): heat_cool without TARGET_TEMPERATURE_RANGE — both setpoints follow `temperature`, a write in Auto goes to `temperature`; an entity stating no features counts as without the range (second read R12: accepted, the one consumer go-ha2fabric always states `supported_features`) | row tests in `rows_climate_test.go` |
| HM-P1-row-102 (medium) | fixed `e54828e`: range lines `state_in: [heat_cool]` | row test heat with both keys → `temperature` |
| HM-P1-cmd-103 (medium) | fixed `e54828e`; coordinator `4173144` (second read R10): a thermostat without heat/heat_cool sends its cooling setpoint to `temperature` in every mode | `TestClimateCoolOnlySetpointInEveryMode` and the out-of-mode write tests |
| HM-P1-cmd-104, -105 (medium) | fixed `a8b5c53` (decision 99): same-name preset > `percentage` 33/66/100 with SET_SPEED > refused; `6bd3c18` (decision 102): a fan with one speed serves OffHigh/OffHighAuto, High is on | `TestFanModeEveryValueAnswered` (every value of the served sequence answered, per feature combination) |
| HM-P1-cmd-50 (low) | fixed `964f5bb` (decision 100): one rule — a handler none of whose commands applies is installed as a refusal (`INVALID_COMMAND`) wherever go-fabric serves the command, read from go-fabric's conformance against the declared features (`internal/gen/conformance.go`); a feature-conditional command off the cluster go-fabric answers as unsupported; `docs/rows.md` Commands | `TestCommandPresence`; cover StopMotion tests |
| HM-P1-cmd-106 (low) | fixed `964f5bb` by the rule (no row line) | `TestCoverOpenCloseOnly`, `TestCoverPositionNoStop` (`INVALID_COMMAND`) |
| HM-P1-cmd-107, -108 (low) | fixed `05edbc5`, `9cd9c27`: tv Play/Pause/Stop/SendKey keys gated on their features with `refuse: INVALID_COMMAND` (`rowfile.Refusals` gained it); speaker split into `speaker`/`speaker_mute` (VOLUME_SET) and `speaker_fixed_volume`/`speaker_mute_fixed_volume` refusing LevelControl | `rows_media_test.go` |
| HM-P1-cmd-109 (low) | fixed `e54828e`: SystemMode write values gated on `modes` | `TestClimateSystemModeOfTheEntity` |
| HM-P1-cmd-02 (low) | fixed `6df735f` | `TestUndeliverableModeChangeIsRefused` |
| HM-P1-state-03 (low) | fixed `8f69cd7`: a state that is no lock state makes LockState null | row test `locked` → `unknown` |
| HM-P1-data-04 (low) | fixed `6df735f`: `clean` before `ComposeNodeLabel` | `TestNameIsCleaned` |
| HM-P1-api-05 (low) | doc `a5f3e3a`: `Rows()` is read-only; the phase-3 API pass decides whether it stays | — |
| HM-P1-load-51, -52 (low) | fixed `74c33e3` | `TestParseRefuses` cases; int64/uint64 cases also under `GOARCH=386` |
| HM-P1-bound-53 (low) | fixed `1cb9327`, `59addb8`: the generator refuses a mapped number whose go-fabric bound the generated code does not hold unless the row states `min`/`max`; a bound naming an attribute the row never gives a value holds vacuously (go-fabric `write.go:604-609,657-685` @v0.31.0); exponent 256 and Parts as go-fabric reads them | generator tests (vacuous and refused cases) |
| HM-P1-row-110 (low) | fixed `8dee2ee`, header `4173144`: caveat names the modes served as Heat; another mode keeps SystemMode (divergence from the hub stated) | — |
| HM-P1-cite-111 (low) + doc-112 (note) | fixed `5f6ef4a`, `db42269`: every core cite at 2026.11.3 | `notes/review/2026-11-28/check_cites.py` (95 cites, 0 misses) — it checked core cites only, and only where the pin follows the path in the same segment (a cite whose pin stands earlier in the paragraph went unseen: core `script/__init__.py:606-610`, past the file end); retired in phase 3 (HM-P3-cite-104), replaced by `script/cite` (`make cite` in `make ci`, `make cite-check` at the exported pins) |
| HM-P1-doc-06, -07 (note) | doc `a5f3e3a` | — |
| HM-P1-conc-08 (note) | fixed `a5f3e3a`: a refused Build serves nothing and does not build again | `TestRefusedPlanServesNothing` |
| HM-P1-conc-09 (note) | fixed `a5f3e3a`: `Close` is final | `TestClosedPlanStaysClosed` |
| HM-P1-gen-10 (note) | fixed `c2c4379` | generator test |
| HM-P1-state-11 (note) | row comment `67d2c8d` (a caveat would make every select Partial) | — |
| HM-P1-bound-13, -14 (note) | fixed `e69b487` | `TestMapRefuses` (large map), `TestAboveInt64` |
| HM-P1-bound-54 (note) | fixed `08505fe`: reference holds after every assignment | generator test |
| HM-P1-load-55, -56, -58, -59 (note) | fixed `f72c1e8` (load-56: a literal's `when` refused, the table has none; load-59: non-MQTT platforms from the catalog's icon table); cites of unmappable rows → phase 3 | `TestParseRefuses` cases |
| HM-P1-gen-57 (note) | fixed `3275465` | `TestParseRefuses` / generator cases |
| HM-P1-doc-60, gen-61, gen-62 (note) | fixed `ea2501b`, `964f5bb` (guard dedup + rule doc), `9a4f747` | drift test; `cmd` test |
| HM-P1-test-63 (note) | → phase 3 (arch and tests) | — |
| HM-P1-consumer-12 (note) | → lift wave (go-ha2fabric: `unknown` stays available) | — |

Lift-wave items from this phase: go-ha2fabric `unknown` availability
(consumer-12); its core cites at 2026.10.3 (`internal/adapt/command.go`,
cite-111); the new row ids `media_player/speaker_fixed_volume` and
`media_player/speaker_mute_fixed_volume`; commands now refused
(`INVALID_COMMAND`/`CONSTRAINT_ERROR`) where they were silent successes.
Carried to phase 2: the read side of a cool-only thermostat's cooling
setpoint outside Cool (`state_in: [cool, heat_cool]`); the min > max case of
the reference holds (bound-54); a runtime hold for float references.
Carried to phase 3: unmappable rows' cites (load-55), test-63.

## Pre-merge read (`phase-1-premerge.md`, 0 high, 3 medium, 2 low, 4 notes)

| ID | Disposition | Test or guard |
| --- | --- | --- |
| HM-P1-pre-150 (medium) | fixed: `commandPresence` counts only a mandatory conformance as present; an optional command gets no refusing handler, so it stays off the cluster (a vacuum's GoHome without RETURN_HOME is unsupported again) | `TestCommandPresence` (+ GoHome, Pause, `[TL]`/`[LF]` alone) |
| HM-P1-pre-151 (medium) | fixed: the cool-only line is a change line with `writes: true`, not a write line whose `when` vetoed every other thermostat's write | `TestClimateDualOtherSetpointHeld`, `TestClimateCoolOnlySetpointInEveryMode` |
| HM-P1-pre-152 (medium) | fixed (decision 103): without `SET_SPEED` a PercentSetting above 0 turns the fan on; the `percentage` lines need `SET_SPEED` | `TestFanOneSpeedPercentTurnsOn` |
| HM-P1-pre-153 (low) | → phase 2 with the read side of a one-family thermostat outside its mode (above) | — |
| HM-P1-pre-154 (low) | fixed: the changelog's FanMode bullet | — |
| HM-P1-pre-155 (note) | fixed with pre-150 | — |
| HM-P1-pre-156 (note) | kept: the other mode's setpoint is held, as `docs/rows.md` states | — |
| HM-P1-pre-157 (note) | fixed: `docs/by_design.md` states the hub's condition | — |
| HM-P1-pre-158 (note) | accepted: the fix-loader report's two lines are corrected here — `rowfile.method` requires every word to start with a letter; `rows/event.yaml:22` gives NumberOfPositions (`const: 2`), CurrentPosition is a `const` and exempt | — |
