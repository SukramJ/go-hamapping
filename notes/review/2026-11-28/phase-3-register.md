# Phase 3 — the dispositions

Branch `review/p3` from `75c356c`; the pull request is squashed, its single commits stay retrievable through the
pull request's reference. Sources: `phase-3-{A,D,C}.md` (the reviews), `phase-3-verify.md` (verdicts, merges, the
final register; published with this pull request), `decisions.md` rows 109–118, the fix reports
`phase-3-fix-{I1,I2,airquality}.md`, the second read `phase-3-second-read.md`, the pre-merge read
`phase-3-premerge.md`. Decision 116 puts every confirmed row into this pull request.

Work split: coordinator (workflows `9d443a9`, notes, integration `d5244ed`, pre-merge and second-read fixes);
implementer I1 (code, API, architecture, tests; merge of `p3-i1`), implementer I2 (rows, docs, `script/cite`,
supply; merge of `p3-i2`), implementer `p3-aq` (decision 117). Briefs `notes/briefs/2026-12-01-p3-fix-*.md`. Every
guard was shown red without its fix (bite proof, in the fix reports), unless the row says otherwise.

## Register

| ID | Disposition | Test or guard |
| --- | --- | --- |
| HM-P3-api-01 (medium) | fixed `8c64b2c`: `internal/arch` `packageImports`, a per-directory allow-list of non-test imports; a directory without an entry and a stale entry fail; CLAUDE.md restated (`c7e0110`) | `TestPackageImports`, `TestGuardRefuses` cases root→rowfile, root→yaml.v3, root→node, new dir |
| HM-P3-doc-50 (medium) | fixed `c7e0110`: `### What a host must do` (six bullets, checked against the code by the pre-merge read, pre-183) and `### Removed` under `[Unreleased]`; break ledger below; release `verify` refuses a section naming a break without the heading (`9d443a9`, wording widened `7cd2bb8`) | release-on-tag `verify` step |
| HM-P3-sup-51 (medium) | fixed `644a61e`: `make licenses` allow-list `Apache-2.0,MIT,BSD-2-Clause,BSD-3-Clause`, `--ignore modernc.org/mathutil` | bite: without `--ignore` exit 1 |
| HM-P3-cite-101 (medium) | fixed `9d53840` (Go files), `2f3c1d9` (rows, docs): 111 go-fabric cites at v0.31.0, applied by (file, line, span); `script/cite` (`644a61e`) in `make ci`, in the CI `build` job and in `go test` (`7cd2bb8`, pre-171) | `TestRepository` (problems = 0, floor 480), go.mod bump → every go-fabric cite red |
| HM-P3-cite-100 (low) | fixed `2f3c1d9` (decision 113): valve caveat restated (generated server without Level; hub serves none either) | `script/cite` |
| HM-P3-api-02 (low) | fixed `8c64b2c`: `isDef` refuses `spectest`, `testdata` | `TestGuardRefuses` |
| HM-P3-test-03 (low) | fixed `8c64b2c`: judged go-fabric imports counted (102, floor 40) and a planted violation | `TestImportsSeesAPlantedViolation` |
| HM-P3-api-04 (low) | fixed `bb33ad9` (decision 112): `Rows`, `RideOnPrimary` and the 16 row types unexported; changelog `### Removed` | `TestExportedSurface` |
| HM-P3-test-06/07/08 (low) | fixed `566194e`: `./rows_gen.go` key, every profiled package a floor or `exclude`, duplicate/colon-less keys refused; floor `script/cite` 80 (`d5244ed`; measured 81.0 %, pre-173 accepted) | `script/coverfloor/main_test.go` |
| HM-P3-test-09 (low) | fixed `a1fb9fd`: round trip over every row, `TestEveryLineIsExercised` (test-only trace, only on an unfiltered run: `18fe39a`, pre-170) | itself |
| HM-P3-test-10 (low) | fixed `081aa47`: fuzz targets take a row ID | corpus naming an unknown row red |
| HM-P3-test-11 (low) | fixed `df3e696`: `TestFormatCharactersKept`, FuzzCut keeps every kept rune | M04 red |
| HM-P3-test-12 (low) | fixed `df3e696`: `TestEventReplayIsNoPress` | M02 red |
| HM-P3-doc-53 (+doc-52) (low) | fixed `b9f2809` (`OnChange` doc), `c7e0110` (rows.md, changelog, README) | `TestUndeliverableCommandIsRefused`, `TestChangeLineAfterCloseReachesNoOne` |
| HM-P3-doc-54 (low) | fixed `b9f2809`, `c7e0110` | `TestEventReplayIsNoPress` |
| HM-P3-doc-55 (low) | fixed `c7e0110` | generated-table drift |
| HM-P3-doc-56 (low) | fixed `c7e0110` (notices), `1d02c64` (test; comment lines skipped `7cd2bb8`, pre-182) | `TestNoticesNameEveryDirectRequire` |
| HM-P3-sup-57 (low) | fixed `644a61e` (Makefile pins, `make setup`, govulncheck v1.10.0), `9d443a9` (CI via `make setup`), `1d02c64` (test; aligned pins `d5244ed`) | `TestToolPins` |
| HM-P3-sup-58 (low) | fixed `9d443a9`: fuzz crashers uploaded on failure | — |
| HM-P3-cite-102 (+151), -103, -105, -106, -107, -109, -110, -111, -112 | fixed `2f3c1d9`, `9d53840`, `644a61e`, `c7e0110` (see `phase-3-fix-I2.md`); second read: 4 ranges corrected `7cd2bb8` (SR-19, SR-23, SR-43, SR-44) | `script/cite`, `make cite-check`, `TestParseRefuses/unmappable_no_cites` |
| HM-P3-cite-104 (low) | fixed `a99797c`: `check_cites.py` retired, `phase-1-register.md:37` names what it checked | `script/cite` |
| HM-P3-cite-108 (low) | fixed `2f3c1d9`, `9d53840` (decisions 109, 110): one pin per reference; the 7 camera cites read at connectedhomeip `6170af84` (every stated value holds, second read) | `script/cite` pin check |
| HM-P3-sup-59 (+test-19) (note) | fixed `9d443a9` (ci.yml header), `644a61e`/`c7e0110` (`make test-386`, CLAUDE.md guard set); name kept (decision 115) | — |
| HM-P3-sup-60, -61 (note) | `codeql (actions)` job `9d443a9`; settings calls after the merge on the owner's OK (decision 114) | — |
| HM-P3-sup-62 (note) | fixed `9d443a9`: `permissions: {}` at the top, scopes per job | — |
| HM-P3-sup-63 (note) | fixed `644a61e` (decision 111): `notes/go.mod`, zip test over `git ls-files` (x/mod direct, test only) | `TestModuleZip` (without `notes/go.mod`: 81 entries red) |
| HM-P3-doc-64, -65, -67, test-13/14/15/16 (notes) | fixed `b9f2809`, `c7e0110`, `df3e696`, `081aa47` | per `phase-3-fix-I1.md` |
| HM-P3-test-17, -18, api-05, api-20 (notes) | accepted, reasons in `phase-3-verify.md` §5 | — |
| HM-P3-sup-66 (note) | open: watch the first release run at v0.11.0 | — |
| HM-P3-consumer-152 (note) | lift wave | — |

## Pre-merge read (`phase-3-premerge.md`, 2 high, 1 medium, 4 low, 7 notes)

| ID | Disposition |
| --- | --- |
| pre-170 (high) | fixed `18fe39a`: the line trace skips `-list` runs; `make fuzz-smoke` green (9 targets, 20000x) |
| pre-171 (high) | fixed `7cd2bb8`: `make cite` in the `build` job; `TestRepository` fails on any citation that does not hold (bite: a v0.30.0 pin → red) |
| pre-172 (medium) | fixed (decision 117) `5e24e2c` (row key `measurement:` → go-fabric's `device.Measurement`, whose AirQuality server grades by its bands), `561597c` (carbon_dioxide, pm25, pm10 rows; the seven others keep Unknown with go-fabric's reason), second-read fixes `de721d6` (loader ties the clusters to the class), `aa1d1c2` (cites, changelog, host section) | `TestMeasurementRow` (grades per band, unit check, four refusals) |
| pre-173 (low) | accepted: floor 80 at 81.0 %, a ratchet |
| pre-174 (low) | fixed `7cd2bb8`: also `no longer`, `returns an error` |
| pre-175 (low) | decision 118: line removed `2e40456` |
| pre-176 (low) | fixed `7cd2bb8`: `held/` outside the own tree |
| pre-177, -178, -179, -180, -181 (notes) | accepted (no tool reads the trace line by test; tools installed once; committed corpus uploaded with crashers; as planned; no generic receiver today) |
| pre-182 (note) | fixed `7cd2bb8` |
| pre-183 (note) | confirms doc-50 |

## Second read (`phase-3-second-read.md`, 49 items: 44 hold)

SR-19, SR-23, SR-43, SR-44 (ranges) fixed `7cd2bb8`; SR-26 (AirQuality reason) → decision 117.

Second read of decision 117 (`phase-3-second-read-airquality.md`, SRA-01…10): citations and units hold; grades as selected (CO2 0x4, PM 0xF: only what go-fabric's bands reach); SRA-02, -06, -07, -08, -09, -10 fixed `de721d6`, `aa1d1c2`.

## Break ledger v0.10.1 → v0.11.0 (phases 0–3)

| Break | Phase, decision | Changelog | Consumer impact (go-ha2fabric `4144aba`) |
| --- | --- | --- | --- |
| Handled commands/writes that cannot be handed on are refused (`INVALID_COMMAND`/`CONSTRAINT_ERROR`); `LockInvoke` returns an error | p0 95, p1 100 | Fixed, host section | set `OnChange` before `Build` (pre-69) |
| A `change` line succeeds unseen without `OnChange` / after `Close` | p2 106 | host section | documentation only |
| `Map`: duplicate key and lists/maps > 1 024 entries → Unmappable | p0 93 | Fixed, host section | none known |
| `Build` after `Close` returns an error | p2 (conc-101) | host section | close superseded plans (consumer-105) |
| New row ids `media_player/speaker_fixed_volume`, `…/speaker_mute_fixed_volume` | p1 | Changed, host section | ids are printed only (`main.go:430-431`) |
| `color_temp` handed out on the RGB rows | p2 105 | Fixed, host section | method already served |
| carbon_dioxide, pm25, pm10: `Apply` returns `Patch{Cluster, Value float64}` for the concentration instead of the typed cluster patch; typed accessors nil for these clusters; AirQuality FeatureMap 0 → 0x4 / 0xF; Min/MaxMeasuredValue 0/100000 | p3 117 | Changed, host section | the daemon serves the patch generically (check at the lift) |
| `Rows`, `RideOnPrimary`, 16 row types unexported | p3 112 | Removed, host section | none (verified, `phase-3-verify.md` §1 task 5) |

## Carried

- Lift wave (go-ha2fabric): consumer-152 (re-point its `CONCEPT.md` cite), the ledger above, sup-51 allow-list in the
  consumer, consumer-104/105, cmd-51 defence, cmd-55 residual, thingfabric/go-fabric#658 arm removal.
- Phase 4: convergence over the phase-3 delta; v0.11.0 on the owner's go; sup-66.
- After the merge (decision 114, owner OK first): `allow_update_branch` PATCH; `codeql (actions)` into the required
  checks after its first run on main.

## After the merge

#60 squash-merged → `f7aa052`; main `ci` and `codeql` green, 0 open code-scanning alerts. Decision 114 applied on the
owner's OK. Read back 2026-12-01 (`gh api`): `repos/SukramJ/go-hamapping` → `allow_update_branch: true`,
`allow_auto_merge: true`; `branches/main/protection` → `required_status_checks.strict: true`, 10 contexts, each
app 15368: `build`, `lint`, `test (ubuntu-latest)`, `test (macos-latest)`, `test (windows-latest)`, `codeql (go)`,
`codeql (actions)`, `security (vuln + licenses + secrets)`, `coverage`, `fuzz-smoke`; `enforce_admins: true`.
