# Owner decisions, whole-codebase review

Each put as a wizard step with the recommendation first; the owner's choice
is the row. IDs are `HM-…` (`README.md`, "Finding IDs"). Decisions of the
earlier family reviews are cited as "ha2fabric decision n"
(`go-ha2fabric/notes/review/2026-11-23/decisions.md`), "go-mqtt decision
n" (`go-mqtt/notes/review/2026-11-28/decisions.md`) and "go-hamqtt
decision n" (`go-hamqtt/notes/review/2026-11-28/decisions.md`). Rows 1–20
are copied verbatim from go-hamqtt's `decisions.md`, which copied them
from go-mqtt's and go-ha-catalog's; the `CR-…` and `MB-…` IDs in them are
go-ha-catalog's and go-modbus's.

**Numbering.** One family numbering: rows 21–55 are go-mqtt's own
decisions and rows 56–85 go-hamqtt's; neither is copied here. The
decisions of this review continue at 86. A number cited without a
repository name below 21 is a family row of this file; 21–85 always carry
the repository's name.

## 2026-11-28, for the five libraries

The same rows stand in go-ha-catalog, go-modbus, go-mqtt, go-hamqtt and
go-hamapping. Two wizards of four questions; the owner took the
recommendation in seven of eight and chose otherwise in row 4.

| # | Subject | Decision |
| --- | --- | --- |
| 1 | Cut | **Staggered.** go-mqtt, go-hamqtt, go-hamapping: the adapted five phases of go-ha2fabric (0 basis with threat model and fuzz, 1 package pass, 2 flows and adversarial, 3 architecture, tests, docs and supply chain, 4 convergence). go-modbus and go-ha-catalog (each under 1 000 hand-written lines): **compact, three phases** (0 basis, 1 full pass including adversarial and supply chain, 2 convergence) |
| 2 | Order | **Bottom-up by dependency**: go-ha-catalog and go-modbus together, then go-mqtt, go-hamqtt, go-hamapping; fixes below are pinned before the libraries above are read |
| 3 | Releases | **One tag per repository at the end of its review.** Phase pull requests merge into main untagged; after a repository converges it is released, then one consumer lift wave (the bridges, openccu-loom, go-ha2fabric, the libraries above) |
| 4 | API breaks | **Allowed everywhere, go-mqtt included** (owner chose this over "v0 yes, go-mqtt no"): a clean API before compatibility; each break with a `CHANGELOG.md` line and a migration note; a break in go-mqtt means a `/v2` module (row 8) |
| 5 | The go-fabric-server audit (ha2fabric decision 55) | **After the five libraries**; go-ha2fabric and the server lift the new library versions in the consumer wave before the server is read |
| 6 | Trust in the threat models | **The caller trusted, the peer not**: the consuming code is trusted; everything from outside is not: the MQTT broker and its payloads (go-mqtt), the Modbus device or gateway (go-modbus), discovery payloads (go-hamqtt), Home Assistant entity data (go-hamapping); for go-ha-catalog the regeneration pipeline from Home Assistant's source is the supply-chain surface |
| 7 | Process | **As go-ha2fabric, unchanged**: every role Opus (owner rule of 2026-11-24 in place of Fable), at most five agents per phase for review and verification, at most two implementers, no sub-agents in implementer briefs, one fresh session per phase, one bundled fix pull request per phase (squash, auto-merge), open security items held back until their fix merges, owner questions as a wizard. go-ha-catalog and go-modbus run each phase in the same session, the cap counting both |
| 8 | go-mqtt v1 if a v2 is cut | **v1 frozen**: every consumer belongs to the owner and moves to v2 in the lift wave; v1 gets no further release, its README points to v2 |

## 2026-11-29, phase 0

Two wizards of four questions after the phase-0 verification (go-ha-catalog
and go-modbus together); the owner took the recommendation in seven of eight
and chose otherwise in row 16. Rows 9–10 stand family-wide; rows 11–14 concern
go-ha-catalog, row 15 go-modbus. The security rows they answer are held
(`held/phase-0-verify.md`) and are named here by ID only.

| # | Subject | Decision |
| --- | --- | --- |
| 9 | Dependabot auto-merge (CR-P0-sup-25, -26, -36; MB-P0-sup-20, -21) | **One sweep across the family**: gate on the pull request's author, auto-merge only listed update types, never auto-merge `github-actions` in a repository whose workflows hold a PAT or App key (go-ha-catalog), exclude the family libraries from auto-merge in go-hamapping |
| 10 | Repository settings (CR-P0-sup-27; MB-P0-sup-22, -23, -24) | **All**: tag ruleset for `v*`, immutable releases, `enforce_admins`, SHA pinning required, required checks pinned to app 15368; each as an exact `gh api` call, run after the owner approves it |
| 11 | Gate before a catalog release (CR-P0-sup-21, -gen-20, -gen-22) | **Environment on the tag job**: regeneration pull requests keep auto-merging behind a path allow-list (`data/`, `hacatalog.go`, `gen_vocab.go`); the tag job waits in an environment `release` for the owner's approval |
| 12 | Identity of the catalog automation (CR-P0-sup-28) | **A GitHub App** installed on go-ha-catalog only (contents and pull requests write), short-lived tokens per run; `RELEASE_PAT` is retired once the App runs |
| 13 | The regeneration job (CR-P0-sup-20, -24) | **Two jobs, caches off**: an extract job without secrets (`contents: read`) uploading `data/*.json` only; a publish job with the App token and the path allow-list; the Go cache off in every workflow that holds a write token |
| 14 | The stalled 2026.11 regeneration (CR-P0-sup-01, CR-P0-data-50) | **Model, then catch up**: phase 1 G models core's "`components` or `child_devices`" rule and adjusts `TestDeviceBundleSchema`; the catch-up to 2026.11.x runs only behind row 11's gate |
| 15 | go-modbus API and docs | **All four recommendations**: MB-P0-peer-20 README corrected, behaviour accepted; MB-P0-conc-21 `Connect` dials outside the lock; MB-P0-api-20 unit ID 0 documented, go-mtec2mqtt gets a `MODBUS_SLAVE` default in the consumer wave; MB-P0-err-01 a cancelled or expired context yields an error matching `context.Canceled` / `context.DeadlineExceeded`, `Close` during a call yields `ErrNotConnected` |
| 16 | Scope of the phase-0 fix wave | **Everything in phase 0** (owner chose this over "code and docs now, settings later"): every confirmed row of both repositories, the catalog's pipeline rework (rows 11–13), and row 9's Dependabot sweep in go-mqtt, go-hamqtt and go-hamapping in this phase; one pull request per repository; the settings of row 10 and the App of row 12 need the owner's hand |
| 17 | Who may release the catalog (CR-P1-sup-01) | **A second, release-only GitHub App**: its key only in environment `release`; a tag ruleset lets only that App and the owner create `v*` tags; the regeneration App loses tag rights |
| 18 | Scope of the 2026.11 model (decision 14, CR-P1 G design) | **Full design** (owner chose this over the verifier's trimmed cut): `device_discovery_required_one_of` checked against core's own validator, `bundle_device_info_schema`, the child-device schema, `entity_platforms`, the identifiers/connections rule; `TestDeviceBundleSchema` asserts the rule; then the catch-up to 2026.11.3 behind row 11's gate |
| 19 | Allowed actions (CR-P1-sup-23) | **Allow-list in all five libraries**: GitHub-owned actions plus the actions in use, each as an exact `gh api` call run after the owner approves it |
| 20 | Scope of the phase-1 fix wave | **Everything**: every confirmed medium, low and actionable note of both repositories, including data and API breaks (decision 4); notes without an action are accepted with a reason |

## Reading for go-hamapping

How rows 1–20 bind this repository (the coordinator's reading, not a new
decision).

| Rows | Here |
| --- | --- |
| 1 | The five phases of go-ha2fabric (`README.md`, "Phases") |
| 2 | Fifth and last in the order; this review reads against go-hamqtt v0.42.0 (2026-11-30) and go-ha-catalog v0.5.0 (2026-11-29), the tags their reviews ended with, and against go-fabric v0.31.0 (2026-11-29), outside the five; when the pins move is open question 1 |
| 3 | One tag at the end (open question 2); then the lift wave, in which go-ha2fabric, this module's only consumer (`README.md`, "Pins and baseline"), lifts it together with go-hamqtt v0.42.0 and go-ha-catalog v0.5.0 |
| 4 | Breaks allowed; the module is v0 (`go.mod:1`), so a break is a minor bump with a `changelog.md` line and a migration note; no `/vN` path |
| 5 | The go-fabric-server audit follows this review and the lift wave |
| 6 | The consuming daemon and its `Options` (ports included) trusted; Home Assistant's entity data into `Map` and `Apply` not; a commissioned Matter controller is open question 5. The rows and the generator are build-time inputs: a supply-chain surface, not a runtime peer (`README.md`, "Facts the cut rests on") |
| 7 | As written; Opus for every role, also where `CLAUDE.md` names Fable (owner rule of 2026-11-24); this repository's `CLAUDE.md` adds its rules (`README.md`, "Method per phase") |
| 8 | No counterpart: go-mqtt cut no `/v2` (go-mqtt decision 46) |
| 9, 16 | Done here: the Dependabot gate merged as #55 (`db67a3e`, the baseline); phase 0 reads it, it does not redo it |
| 10, 19 | Applied in the family sweep, with gaps measured 2026-11-30: `coverage` and `fuzz-smoke` are CI jobs but not required checks; `softprops/action-gh-release@*` is on the allow-list with no user. Phase 0 reads the settings back; each change is one exact `gh api` call (the required checks by `PATCH …/required_status_checks` with the full list) after the owner's approval |
| 11–15, 17, 18 | go-ha-catalog and go-modbus only; no App, no PAT, no environment here. Row 18's 2026.11 model reaches this module through go-ha-catalog v0.5.0's tables |
| 20 | Scope of those repositories' phase-1 wave; the scope of each fix wave here is put to the owner at its phase |

## Lessons carried in

From the go-ha-catalog and go-modbus runs, the go-mqtt run and the
go-hamqtt run (each repository's `notes/review/2026-11-28/phase-*-register.md`
and the coordinator's notes of 2026-11-28 to 2026-11-30). Each applies to
every fix wave here.

| Lesson | Here |
| --- | --- |
| Python's YAML loader accepts duplicate keys; a workflow edit is linted with yamllint's `key-duplicates` | Every workflow change; also a reason to read what `internal/rowfile` does with a duplicate key in a row file (`yaml.v3` into structs) |
| Windows checks out text with CRLF; a test that compares committed bytes needs `.gitattributes` or a line-ending-neutral comparison | `.gitattributes` is in place (`* text=auto eol=lf`); a new fuzz corpus or fixture is checked against it |
| A golden comparison of generated text fails on Windows when the checkout has CRLF line endings; the comparison is line-ending-neutral | `test (windows-latest)` failed once on `h1/rows` (run 40155027229) on CRLF line endings (`TestRun`, `internal/gen/cmd`), not on a racing goroutine (HM-P0-test-01); a new golden or fixture comparison normalises line endings |
| A goroutine-leak guard counts only the package's own frames, never `runtime.NumGoroutine` (go-hamqtt phase 3) | Any leak guard phase 2 X3 writes around callbacks, `measure` subscriptions and `Close` |
| `actions/setup-python` needs a minor version the runner image has, not a patch | Only if a cross-check against core's own code is added |
| A sub-agent must not run the full gate or a repo-wide lint | The coordinator runs `make ci`, `make race`, `make cover-check`, `make vuln licenses`; an agent runs its package's tests with a pinned share |
| Held wording stays out of commit subjects, `changelog.md` and docs until the fix merges | Migration notes included |
| Release only from a commit on `main`; concurrency per event; `timeout-minutes`; `go-version-file` | `release-on-tag.yml` runs on `'**'` with `contents: write` and a disabled job; `GO_VERSION` is set by hand (`ci.yml:25`); no `timeout-minutes`; read in phase 0 and 3 |
| Run `gofumpt -l` and `golangci-lint` on a merge before the full gate: sed-inserted imports break the grouping, and linters fire on merged code each branch passed | Every integration of an implementer's branch or a scripted edit; `make generate` too, since it rewrites `rows_gen.go` |
| Local gofumpt may differ from the pinned one (go-ha-catalog: local v0.12.0 against a pinned v0.11.0) | Here `Makefile:3` pins v0.12.0 and `fmt-check` calls a bare `gofumpt` (`Makefile:31`); run the pinned version |
| A probe agent's exploit tests are good regression sources | Phase 2's failing tests become the fix wave's red tests, kept as standing guards |
| An existing test can pin the contract a fix wants to break; find a non-breaking shape before flipping it | The round-trip and row tests (`roundtrip_test.go`, `rows_*_test.go`) pin what each row does |
| Test helper names collide across parallel authors' files in one package | Every test of the runtime lives in the root package: prefix helpers per author or unit |
| A new package directory breaks an import-cut allow-list unless its entry comes with it (go-hamqtt phase 3) | `internal/arch.TestImports` (`arch_test.go:54`); a new fuzz or tool package needs its entry |
| A "standing guard" claim in `CLAUDE.md` or `changelog.md` names the forms it actually sees (go-hamqtt phase 3) | The citation guard of open question 4 and any guard named in docs |
| A citation guard's grammar misses a follow-on range after a word ("(… only, :833-857)"; go-hamqtt phase 4) | The citation script of phase 3 cite handles follow-on ranges, or the rows spell each range with its file |
| Reusing a settle or wait written for one caller in another drops an in-flight write; a "waits for X" test needs a seam or it passes on mutants (go-hamqtt phase 4) | `Apply` and the event baselines over unavailable (phase 2 X3) |
| A dependency release can break consumer tests while its register says "no code change" (go-mqtt v1.9.0, go-hamqtt HQ-P4-api-147) | The lift's effect on go-ha2fabric is measured with `-replace`, test failures by cause, not assumed |
| Never a bare `git stash` for a bite proof; use a scratch copy | Every bite proof |
| CodeQL taint needs a constant barrier; a sanitiser it cannot see through does not clear the alert | Peer text into `contract.StatusError` messages and logs (`binding.go:318-328`) |
| Required checks are set by `PATCH …/required_status_checks` with the full list, never one context at a time | Row 10's reading above |
| `gh pr merge --auto --squash` on every pull request the coordinator opens (owner rule of 2026-11-29) | Each phase pull request; Dependabot's own auto-merge (row 9) is separate |

## 2026-11-30, go-hamapping

Owner decisions on the plan's open questions 1–6 (two wizards,
2026-11-30); the owner took the recommendation in all six.

| # | Subject | Decision |
| --- | --- | --- |
| 86 | When go-hamqtt v0.42.0, go-ha-catalog v0.5.0 and go-fabric v0.31.0 are lifted (open question 1) | **Phase 0, the first commit of its fix wave** (as go-hamqtt decision 56): all three pins move, the catalog is loaded once (CR-P1-api-155, `value.go:85`, `binding.go:135`), no deprecated identifier, `make generate` byte-identical and the round-trip tests read against the new tables, the go-ha-catalog line citations re-pointed at v0.5.0; phase 1 reads against the new pins |
| 87 | The version at the end (open question 2) | **v0.11.0**: breaks from the review as a minor bump (decision 4); v1.0.0 is a separate decision after the lift wave (as go-hamqtt decision 57) |
| 88 | How far the review reads the consumer (open question 3) | **Call sites as evidence** (as go-mqtt decision 23, go-hamqtt decision 58): reviewers read how go-ha2fabric calls this module to judge API findings and the cost of a break; a defect in go-ha2fabric becomes an issue there or a lift-wave item, not a fix here |
| 89 | The reference pins (open question 4) | **One pin per reference**: Home Assistant core 2026.11.3, fetched in phase 0 with its SHA-256; go-fabric at `go.mod`'s version, with a guard as go-ha2fabric's `script/cite` that turns red when `go.mod` moves; go-ha-catalog citations name their version; matter.js `@862ad75f` and home-assistant-matter-hub `@664575a` stay at their commits. Phase 3 cite re-reads every citation at its pin; a changed line is a finding |
| 90 | A commissioned Matter controller (open question 5) | **A peer, its values untrusted**: go-fabric authenticates the controller and enforces the cluster constraints; what a controller writes or sends beyond that, into `render` and Home Assistant service payloads, is peer data in the threat model and phase 2 X2 (decision 6 names the peer by where the data comes from) |
| 91 | `notes/` in the module zip (open question 6, go-hamqtt decision 81's family pattern) | **A nested `notes/go.mod` in phase 3 of this review**: `notes/` leaves the module zip, repository browsing unchanged; `docs/reports/` is not under `notes/` and is read in phase 3 docs |

## 2026-11-30, phase 0

Two wizards after the phase-0 verification (six questions); the owner took
the recommendation in all six. Some rows they answer are held
(`held/phase-0-verify.md`) and are named here by ID only.

| # | Subject | Decision |
| --- | --- | --- |
| 92 | Scope of the phase-0 fix wave | **Everything in phase 0** (as decision 16, go-hamqtt decision 60): every confirmed low and actionable note, HM-P0-gen-50 with a `GOARCH=386` CI step; notes without an action accepted with a reason. HM-P0-state-05, -06 and -bound-07 land in the same pull request as the fuzz targets whose seeds they turn green |
| 93 | The description at `Map` (HM-P0-bound-20, -state-21) | **Snapshot at `Map`**: description-only `when` conditions evaluated once, attribute lists bounded at `Map` with a verdict; `Apply` reads the snapshot |
| 94 | A value outside the attribute's range (HM-P0-bound-07) | **Clamp to the attribute's constraint** from go-fabric's schema, never to the null sentinel |
| 95 | A command the row cannot deliver (HM-P0-cmd-20) | **Refuse with a status**; the lock invoke port returns an error; a behaviour change with a `changelog.md` line |
| 96 | Repository settings (HM-P0-sup-20, -22, -24) | **One full `PUT …/branches/main/protection`** (the nine required checks with app 15368, strict; a pull request with 0 approvals and stale dismissal, as go-hamqtt) **and the `selected-actions` PUT without `softprops`**, run after the phase-0 pull request merges, the exact calls shown to the owner first |
| 97 | Locks without a code (HM-P0-cmd-21) | **Documented** in `README.md` and `docs/by_design.md`; the bridge's access control is the control |

Correction to "Lessons carried in": the failed `test (windows-latest)`
run 40155027229 failed on CRLF line endings (`TestRun`,
`internal/gen/cmd`), not on a racing goroutine (HM-P0-test-01).

## 2026-12-01, phase 1

One wizard after the phase-1 verification (`phase-1-verify.md`, published
with the phase-1 pull request); the owner took the recommendation in all
four.

| # | Subject | Decision |
| --- | --- | --- |
| 98 | A heat_cool climate without `TARGET_TEMPERATURE_RANGE` (HM-P1-row-101) | **AutoMode stays**: in heat_cool both setpoints follow `temperature`, a setpoint write in Auto goes to `temperature`; together with HM-P1-state-01's `MinSetpointDeadBand` 0 (go-fabric constraint 0..127, matter.js ThermostatServer.ts:155-160 @862ad75f, home-assistant-matter-hub thermostat-server.ts:87-91 @664575a) and the `autoDeadband` refusal dropped |
| 99 | A FanMode write (HM-P1-cmd-104, -105) | **A preset of the same name wins; else with SET_SPEED `percentage` 33/66/100 for Low/Medium/High; else refused** |
| 100 | A command the entity cannot take (HM-P1-cmd-50, -106, -107, -108) | **One rule: refused, unless the row declares `discard`**; the handler guard installs a refusing handler instead of falling through to go-fabric's server. The fan row fix (decision 99) lands with or before it |
| 101 | Scope of the phase-1 fix wave | **Everything in phase 1** (as decision 92): every confirmed low and actionable note, HM-P1-cite-111 included; notes without an action accepted with a reason |
| 102 | A fan with one speed (no `SET_SPEED`, no `low`/`medium` preset; implementer question after decision 99) | **FanModeSequence OffHigh in phase 1** (OffHighAuto with the preset `auto`), High → on; the row keeps the Fan device type where home-assistant-matter-hub serves an OnOffPlugInUnit (`docs/by_design.md`) |
| 103 | A PercentSetting write on a fan without `SET_SPEED` (pre-merge HM-P1-pre-152) | **Above 0 turns the fan on** (`payload_on`), 0 turns it off; the `percentage` lines need `SET_SPEED` |
| 104 | A level command "with On/Off" that ends at the minimum (HM-P2-cmd-50; go-fabric reports the coupled OnOff switch as `OriginHostSet`) | **Local fix now and the upstream issue** (thingfabric/go-fabric#658): the OnOff change hooks also take an OnOff switch the plan's own `Apply` did not make; the arm goes when the go-fabric fix is lifted |
| 105 | Colour temperature on an RGB light (HM-P2-cmd-52, -150) | **Serve and deliver `color_temp_kelvin`** on the rgb row (core 2026.11.3 `components/light/helper.py:239-262` turns it into a colour on a colour light, as home-assistant-matter-hub @664575a sends it); a `[color_temp, rgb…]` light reads its colour temperature |
| 106 | Commands and writes a row delivers through a change line (HM-P2-cmd-51, -53, conc-100) | **Setpoint writes become change lines with `writes: true`; documented that a change-line command or write without `OnChange` or after `Close` succeeds and reaches no one** (`Close`, README; the consumer sets `OnChange` before serving) |
| 107 | Crossed colour-temperature limits (HM-P2-bound-01) | **Ordered at `Map`** (the hub's min/max), a line in `docs/by_design.md` |
| 108 | Scope of the phase-2 fix wave | **Everything in phase 2** (as decisions 92, 101): every confirmed low and actionable note; notes without an action accepted with a reason; consumer items to the lift wave |

## 2026-12-01, phase 3

Two wizards after the phase-3 verification (`phase-3-verify.md`, published
with the phase-3 pull request). The owner took the recommendation in all
but decision 109.

| # | Subject | Decision |
| --- | --- | --- |
| 109 | The connectedhomeip pin (HM-P3-cite-108) | **`6170af84`, go-fabric v0.31.0's own pin** (against the recommendation `1dc3b69ed5e`): the 7 camera cites now at `1dc3b69ed5e` move to `6170af84` with a reference read (three camera files differ between the pins) and a second read; one pin, checked by `script/cite` |
| 110 | The go-hamqtt and go-ha-catalog pins (HM-P3-cite-108) | **At go.mod's version, checked offline by `script/cite`** as go-fabric (decision 89): a bump turns red until the cites follow |
| 111 | Decision 91's form (HM-P3-sup-63) | **`notes/go.mod` in go-hamqtt's form and a zip test with `golang.org/x/mod/zip`** that fails on any `notes/` or `held/` entry; `golang.org/x/mod` (already in the graph, BSD-3-Clause) becomes a direct require, test-only; `docs/reports/` and `CONCEPT.md` stay in the zip |
| 112 | `Rows()` and the exported row tree (HM-P3-api-04, closes HM-P1-api-05) | **Unexported in v0.11.0**: `Rows`, `RideOnPrimary` and the 16 row types; changelog line and migration note; `TestExportedSurface` against a committed list |
| 113 | The valve position (HM-P3-cite-100) | **The caveat restated** (the generated valve server without Level, the position not mapped; go-fabric v0.31.0 and home-assistant-matter-hub `valve/index.ts:10-31` @664575a); mapping Level is later row work |
| 114 | Repository settings (HM-P3-sup-60, -61) | **`allow_update_branch` true, and a `codeql (actions)` job made a required check**; the exact `gh api` calls go to the owner before they run |
| 115 | The check "security (vuln + licenses + secrets)" without a secrets scan (HM-P3-sup-59) | **The name stays**; the deferral stays documented |
| 116 | Scope of the phase-3 fix wave | **Everything in phase 3** (as decisions 92, 101, 108): every confirmed low and actionable note; notes without an action accepted with a reason; consumer items to the lift wave |
| 117 | AirQuality of the carbon_dioxide, pm25 and pm10 rows (HM-P3-pre-172, second read SR-26; I2's finding) | **Graded as go-fabric grades them** (against the recommendation to restate the reason only): the three rows serve the AirQuality go-fabric derives from the concentration by its pollutant bands (`cluster/measurement/concentration_selection.go:163-189` @v0.31.0) instead of a constant Unknown; the seven other kinds keep Unknown with go-fabric's reason (`concentration.go:121-124`); a reference read and a second read |
| 118 | fan/fan FanControl `change: [PercentSetting]` (HM-P3-pre-175, I1's finding) | **The line is removed**: FanControl's only command is Step, the row selects no Step feature, so the line can never fire; no behaviour change |

## 2026-12-01, phase 4

One wizard after run 1 of the convergence (`phase-4-run1-{P,K,verify}.md`: 0 high, 0 medium; run 1 converges).
The owner took the recommendation in all four.

| # | Subject | Decision |
| --- | --- | --- |
| 119 | Scope of the phase-4 fix wave | **As the verifier recommends**: fixed in phase 4 api-102 (a measurement patch of an `unknown` state carries `Value` nil, not 0) with doc-180, data-103 (peer text cut before quoting in reasons and errors), test-104 (`FuzzApply` checks a float value is finite), api-140/-141/-142 (break ledger and `### What a host must do`), doc-147 (`CLAUDE.md` state line); accepted with a reason row-143, api-144, sup-146 |
| 120 | A negative concentration on the measurement rows (HM-P4-state-101) | **Accepted**: clamped to 0 and graded as 0 (decision 94: clamp to the constraint, never null); a line in `docs/by_design.md` |
| 121 | The legacy micro sign `µ` (U+00B5) in a pm unit (HM-P4-row-105) | **Fixed in phase 4**: the unit is mapped through go-ha-catalog's `Relations.AmbiguousUnits` (the table go-hamqtt v0.42.0 validates with, `discovery/validate.go:477`) before the lookup, as core normalises it (`sensor/const.py:908-913` @2026.11.3) |
| 122 | Exports the one consumer does not use (HM-P4-api-145) | **Kept**: `ErrNotBuilt`, `Endpoint.Declarations`/`Features`/`Bindings`, `BuildError.Part`, `Patch.Reachable` stay part of the documented plan and patch shape |
