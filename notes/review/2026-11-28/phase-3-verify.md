# Phase 3 — verifier (published with the phase-3 fix wave)

Scope: brief `2026-12-01-p3-verify.md` with the common part. Inputs `notes/review/2026-11-28/phase-3-{A,D,C}.md`
at `9bbaef8` (`review/p3`; code = `75c356c`); no held files of the units. Pins: go-fabric v0.31.0 (module cache, tags
read with `git -C ../go-fabric show`), core 2026.11.3 (scratch export), home-assistant-matter-hub `664575a`, matter.js
`862ad75f`/`db021da0`, connectedhomeip `6170af84`/`1dc3b69ed5e`, go-ha-catalog v0.5.0 (all `git show`), go-ha2fabric
`origin/main` `4144aba` (archive in `scratchpad/p3-V/ha2fabric`).

Scratch: `/tmp/claude-1000/-home-markus-Dokumente-GitHub/08b433fe-26cb-45d3-9fda-cf2f236d7a14/scratchpad/p3-V/`
(`repo` = copy of the worktree, every mutation reverted, `git status` clean; `inv/inv.jsonl` = unit C's inventory
re-run; `spot.py`, `amb.py` = my re-point checks; `coverfloor` + `cf/` = coverfloor probes; `lic{1,2,3}.log`,
`m02.log`, `m04.log`, `m04f.log`).

## 1. Verdicts

### High and medium

| ID | Unit verdict | My verdict | Evidence |
| --- | --- | --- | --- |
| HM-P3-api-01 | medium | **confirmed, medium** | My copy: a root file importing `sukramj.dev/go-hamapping/internal/rowfile` (`go build .` ok), one importing `gopkg.in/yaml.v3`: `go test -run TestImports$ ./internal/arch` ok both times; a root file importing `thingfabric.dev/go-fabric/node`: FAIL. `arch_test.go:83` judges only `strings.CutPrefix(p, goFabric)`; there is no per-package rule, and the threat-model fact (README:122-125, build-time rows) has no guard |
| HM-P3-doc-50 | medium | **confirmed, medium** | `grep -i 'break ledger\|what a host must do'` over `phase-{0,1,2}-register.md`: 0 hits; `changelog.md` `[Unreleased]` has `### Added/Fixed/Changed` only (`:9,15,151`), the host section exists for 0.9.0 (`:228`). Plan README `:309-310`, `:376-377` require both. The consumer prints `Verdict.Row` (`cmd/ha2fabric/main.go:430-431`) |
| HM-P3-sup-51 | medium | **confirmed, medium** | go-licenses v1.6.0 in my copy: `--disallowed_types=forbidden,restricted,reciprocal` exit 0 with mathutil Unknown; `--allowed_licenses=Apache-2.0,MIT,BSD-2-Clause,BSD-3-Clause` exit 1 ("Not allowed license found for library modernc.org/mathutil"); plus `--ignore modernc.org/mathutil` exit 0. Auto-merge path: `dependabot-auto-merge.yml:31-44`. The consumer's `Makefile:107` has the same gap (family, §6) |
| HM-P3-cite-100 | medium | **confirmed, downgraded to low** | The claim is right: go-fabric v0.31.0 `device/defaults_declared.go:138-160` (`newValveServer`: the selection's Level and TimeSync features, `valve.New`), `cluster/valve/valve_server.go:5-7,16-18`; the caveat at `rows/valve.yaml:14` is false at the pin. But the behaviour (position unmapped) is parity with the second reference: home-assistant-matter-hub `endpoints/legacy/valve/index.ts:10-31` @664575a serves Open/Close and CurrentState only, no Level. So the harm is a false reason text in a partial verdict, not a lost function a reference serves → low. Mapping Level is feature work (owner, §4 Q5) |
| HM-P3-cite-101 | medium | **confirmed, medium** | Inventory re-run (`go run ./citeinv`, 2.7 s) byte-identical to C's `inv.jsonl` (1 135 lines). Live go-fabric cites by pin: v0.15.4 42, v0.25.0 16, v0.27.0 14, v0.18.0 12, v0.15.5 12, v0.30.0 10, v0.11.0 5, v0.31.0 19 = 130, 111 below go.mod's v0.31.0. `cluster/spec/onoff/definition_gen.go` has 345 lines at v0.31.0 (`by_design.md:106` cites 312-350). Decision 89's guard does not exist (no `script/cite`) |

### Lows and notes sampled

| ID | Unit | My verdict | Evidence |
| --- | --- | --- | --- |
| HM-P3-api-02 | A low | confirmed | root file importing `cluster/spec/spectest`: `go build .` ok, `TestImports` ok |
| HM-P3-test-03 | A low | confirmed | `isTest := true` with the `node` bite in place: `TestImports` ok, whole package ok; `goFabric` prefix mutated to `go-fabricX/`: ok. The `files < 15` floor (`:92`) counts files, not judged imports, so it does not bite |
| HM-P3-test-08 | A low | confirmed | coverfloor built in scratch: floors `. 75` + `. 0`, root at 0.0 % → "floor 0.0 %", exit 0; a profile key without `:` → `panic: runtime error: slice bounds out of range [:-1]` (exit 2) |
| HM-P3-test-07 | A low | confirmed (same probe) | `internal/newpkg` at 0 % with no floor line → "floor 0.0 %", exit 0 |
| HM-P3-test-11 | A low | confirmed | M04 (`zwj` dropped from `dropped`) in my copy: `go test -run '^Test' .` ok (27 s), and `-fuzz '^FuzzCut$' -fuzztime 20s` PASS |
| HM-P3-test-12 | A low | confirmed | M02 (`!t.After(p)` → `t.Before(p)`, `events.go:81`): `go test -run '^Test' .` ok (27 s) |
| HM-P3-test-16 | A note | confirmed | `internal/gen/cmd/main_test.go:37-38` `got, _ := …; want, _ := …` |
| HM-P3-doc-52 | D low | confirmed, **merged into doc-53** (§2) | `plan.go:684-685` "nil drops the commands"; `TestUndeliverableCommandIsRefused` pins 0x85 |
| HM-P3-doc-56 | D low | confirmed | `THIRD-PARTY-NOTICES.md:17` v0.30.0, `:28` v0.41.0, `:39` `d9582e02`; `go.mod:6-9` v0.5.0, v0.42.0, v0.31.0 |
| HM-P3-sup-60 | D note | confirmed | `GET repos/SukramJ/go-hamapping` → `allow_update_branch:false`; required checks `strict:true`, 9 contexts, app 15368 |
| HM-P3-sup-63 | D note | confirmed | at `9bbaef8`: 186 tracked files, 73 under `notes/` (70 at `75c356c` + the three phase-3 reports), 1 171 811 of 2 477 050 bytes; one `go.mod`. go-hamqtt's `notes/go.mod` read at origin/main (comment + `module sukramj.dev/go-hamqtt/notes` + `go 1.27.4`) |
| HM-P3-cite-102 | C low | confirmed, **fix amended** | `legacy/event/index.ts` has 57 lines @664575a. The press is `behaviors/generic-switch-server.ts:191-195` (192 `currentPosition = 1`, 193 `initialPress`, 194 `currentPosition = 0`, 195 `shortRelease`), not C's `190-194` (190 blank, misses ShortRelease) |
| HM-P3-cite-103 | C low | confirmed | core `script/__init__.py` 215 lines; `script/entity.py:292-296` (`is_on` = `script.is_running`), `scene/entity.py:20-26` (`state` = last activation), `automation/entity.py:320-324` (`is_on`) @2026.11.3 |
| HM-P3-cite-108 | C low | confirmed | `git diff 862ad75f db021da0 -- …/WindowCoveringServer.ts` empty, `db021da0` descends from `862ad75f`; connectedhomeip `FanControlCluster.cpp` identical between `6170af84` and `1dc3b69ed5e`; the three camera files cited at `1dc3b69ed5e` **differ** at `6170af84` (`CameraAVStreamManagement.xml`, `camera-device.h`, `camera-device.cpp`). go-fabric v0.31.0 itself cites connectedhomeip `6170af84` (31×) |
| HM-P3-cite-109 | C low | confirmed | go-ha-catalog `data/mqtt.json` @v0.5.0: `"water_heater": {` at 6919, its closing brace at 7163 |

Side notes on the reports (no finding): C's header says "1 133 citations"; its own split 574 + 439 + 122 = 1 135, as the
re-run gives. C's "Generated copies" says 67 rows; `rows/*.yaml` and `rows_gen.go` both have 69 `id`s (A's count is right).

### Task 4 — the go-fabric re-point map (`repoint-map.json`, 184 entries, 111 live)

Live: 76 `same`, 33 `read`, 2 `no-lines`. My checks against v0.31.0:

- **All 137 spans of the 76 live `same` entries** (`amb.py`): the cited text at the old tag (`git show <tag>:<path>`) equals
  the text at the new lines, whitespace-trimmed, and occurs **exactly once** in the v0.31.0 file — no ambiguous match.
- **By hand, 16 `same` entries** (`spot.py` + reading the first line): #0 CONCEPT.md:97 presets.go 246-257→238-249;
  #5 by_design:13 write.go 405,833-835; #12 by_design:159 windowcovering 96,245; #93 options.go:117 modeselect
  262,56,55,245→252,54,53,235; #99 plan.go:545 device.go 171-203,206-288; #105 ports.go:64 options.go 288-315;
  #110 ports.go:90 provider.go:142; #120 camera.yaml:26 webrtctransportprovider 316-366; #125 climate.yaml:21
  setpoints.go 180-197; #130 cover.yaml:21 windowcovering 104-128,273-283→96-120,245-255; #136 event.yaml:15
  switchcluster 181-193,227-239; #145 media_player.yaml:21 mediaplayback (4 spans); #154 sensor.yaml:120 CO2
  (3 spans); #176 sensor.yaml:539 soilmeasurement (3 spans); #181 valve.yaml:17 valve definition_gen 30-46,117-119→32-48,107-109;
  #183 rows_climate_test.go:30. All hold.
- **By hand, 6 `read` entries** against `repoint-read.tsv`: options.go:227 → `defaults_declared.go:163-171` (ModeSource
  needed); sensor.yaml:433 → EPM `definition_gen.go:659-666` (Frequency 0..1000000); light.yaml:117 →
  `colorconversion.go:118-160` (RGBToXY … the `max` normalisation); automation/button/scene/script.yaml:19 →
  `onoff/server.go:759-782` (MatterInvoke: registered handler first); ports.go:26 → `device.go:492-506`; valve.yaml:18 →
  CHANGED (cite-100). All as C reads them.

**Not safe to apply mechanically** (the fix wave must apply by file, line and span, never by string replace):

1. 45 of the 111 live entries' `old` strings are normalised (`path:a-b @pin`) and do not occur literally on their line
   (`at v0.15.4` form, a bare or abbreviated name such as `binding.go:294` "setpoints.go:180-197", a pin earlier in
   the block). A `old`→`new` replace misses them.
2. The 33 `read` entries carry `"new": "read"`: their lines come from `repoint-read.tsv`; the valve entry #182
   (`rows/valve.yaml:18`) is **not** a re-point but the cite-100 fix.
3. The 73 `md-table-gen` entries are the generated table of `docs/rows.md`: never edited, regenerated.
4. The 2 live `no-lines` entries (`docs/guides/embed-in-a-daemon.md` section 3, `rows/sensor.yaml:319,568`): pin bump only.
5. `docs/by_design.md:150,172,206,224`, `rows_select_test.go:76`, `plan.go:432-433` (cite-105) and the pin-before-path
   lines of cite-106: the path is spelled out first; e.g. `by_design.md:12-13` would otherwise take hub's `664575a`.

### Task 5 — API removal (HM-P3-api-04)

go-ha2fabric `4144aba`: 16 files import the module, every one as `hamapping` (or unnamed: `internal/bridge/command.go:11`).
Identifiers used (`grep -oE 'hamapping\.[A-Za-z]+'`): `Map`, `Plan`, `Options`, `Verdict`, `BuildError`, `Discard`,
`StableKey`, `WebRTCSessionBounds`, `WebRTCSessionEviction` and 32 `Method*`. No `Rows`, `RideOnPrimary` or row-tree
type, in production or tests (also no `.Rows()` call through a value). `Endpoint.Row`/`Verdict.Row` are `string`
fields and stay. In this repo only `table_test.go` (6 uses) and `keys_internal_test.go:19` call `Rows()`; `row.go`
exports 16 types (Row … Set). The consumer's `script/cite` resolves `hm:` cites at its go.mod version (v0.10.0); its
live cite of go-hamapping is `CONCEPT.md:112` (§7), none into `row.go`.

Changelog line (`### Removed` under `[Unreleased]`, and `### What a host must do`):

> - `Rows()`, `RideOnPrimary` and the exported row tree (`Row`, `Cluster`, `Attr`, `Command`, `Field`, `Value`,
>   `Linear`, `Quantity`, `Measurement`, `Part`, `Caveat`, `Event`, `Feature`, `OptionList`, `When`, `Set`) are no
>   longer exported. **Migration:** the table is documented in `docs/rows.md` and its source is `rows/*.yaml`; a
>   host reads a row's id from `Verdict.Row` and `Endpoint.Row`, which are unchanged. No known consumer uses them.

## 2. Merges

| Kept | Absorbed | Why |
| --- | --- | --- |
| HM-P3-sup-59 (note) | HM-P3-test-19 (A note) | same stale `ci.yml:7` header ("fuzz-smoke (the row loader)"); sup-59 covers the rest of the header and the guard set |
| HM-P3-doc-53 (low) | HM-P3-doc-52 (D low) | one defect: decision 106's rule (change line succeeds unseen; handled line refused) is not stated in `OnChange`'s doc, rows.md, the changelog and README; one fix, one pinning test pair (`TestUndeliverableCommandIsRefused`, `TestChangeLineAfterCloseReachesNoOne`) |

Kept apart, one implementer each: api-01/api-02/test-03 (same file, three defects); cite-101/cite-104 (the guard replaces
`check_cites.py`, but the register correction is separate); doc-55 (README development block) and sup-59 (ci.yml/
CLAUDE.md/Makefile) touch disjoint files; doc-64 depends on sup-63 (IDs in exported docs once `notes/` leaves the zip).

## 3. New findings

| ID | Sev | file:line | Claim | M/I | Fix |
| --- | --- | --- | --- | --- | --- |
| HM-P3-cite-150 | note | `scratchpad/p3-C/repoint-map.json` (fix-wave input) | The map is safe as data but not as a string replace: 45 of 111 live `old` strings are normalised, 33 entries say `"new":"read"`, 73 are generated-table copies (§1 task 4) | M (`amb.py`, literal test) | Apply by (file, line, span): `same` spans from the map, `read` spans from `repoint-read.tsv`, table regenerated; `script/cite` afterwards is the check |
| HM-P3-cite-151 | note | `notes/review/2026-11-28/phase-3-C.md` cite-102 | C's proposed range `generic-switch-server.ts:190-194` misses the ShortRelease line; the press is `191-195` @664575a | M (`git show … \| nl`) | Use `191-195` |
| HM-P3-consumer-152 | note | go-ha2fabric `CONCEPT.md:110-112` | The consumer cites go-hamapping `CONCEPT.md:20-22, 26-29` for "one table serves the go-*2mqtt daemons too"; doc-65 rewrites exactly that consumer list (`CONCEPT.md:26-33`). At the lift to v0.11.0 the consumer's `script/cite` (hm at go.mod's version) checks the range but not the sentence | M (read both) | Lift wave: re-read and re-point the consumer's cite when it lifts; `CONCEPT.md` must stay in the module zip (sup-63 excludes `notes/` only) |

## 4. Owner decisions (wizard material; recommendation first)

1. **cite-108 — the connectedhomeip pin.**
   (a) **Recommended: `1dc3b69ed5e`.** The 4 fan cites at `6170af84` are byte-identical there (mechanical); the 7 camera
   cites are already at it. (b) `6170af84`, go-fabric v0.31.0's own pin (31 cites there): the three camera files differ
   between the pins, so 7 camera cites need a Fable re-read. (c) Allow both (no single-pin guard for chip). Why (a): no
   re-read, one pin, the newer tree.
2. **cite-108 — the go-hamqtt (and go-ha-catalog) pin rule.**
   (a) **Recommended: at go.mod's version, checked offline by `script/cite` like go-fabric** (the one go-hamqtt cite,
   `model/entity.go:27-40`, is identical at v0.42.0; catalog cites already name v0.5.0). (b) A fixed tag per reference
   independent of go.mod. Why (a): a Dependabot bump of either turns red until the cites follow, the decision-89 pattern.
3. **Decision 91 measured (sup-63) — how `notes/go.mod` is guarded, and what else leaves the zip.**
   (a) **Recommended: `notes/go.mod` in go-hamqtt's form plus a zip test with `golang.org/x/mod/zip`** that fails on any
   `notes/` or `held/` entry — `golang.org/x/mod` v0.43.0 is already in the module graph (`go list -m all`), BSD-3-Clause,
   test-only, so the graph gains no module (but go.mod gains a direct require: a dependency decision under CLAUDE.md).
   (b) `notes/go.mod` with its comment only (go-hamqtt's form, no guard). (c) (a) or (b) and also keep `docs/reports/`,
   `.claude/` out. Recommend keeping `docs/reports/` and `CONCEPT.md` in: the consumer cites go-hamapping files through
   the module cache (§3 consumer-152). Why (a): 46 % of the zip, and a deleted `notes/go.mod` would go unseen.
4. **api-04 — `Rows()` and the exported row tree.**
   (a) **Recommended: unexport them in v0.11.0** with the changelog/migration line above and `TestExportedSurface`
   (sorted exported identifiers against a committed list). (b) Keep `Rows()`, make it a deep clone (closes HM-P1-api-05's
   aliasing; 16 types and 81 fields stay public API). (c) Keep as is. Why (a): no consumer use (§1 task 5), the tree is
   internal design; v0.x allows the break (decision 4, 87).
5. **cite-100 — the valve position.**
   (a) **Recommended: restate the caveat now** ("the row serves the generated valve server without Level; the position is
   not mapped", citing v0.31.0 and the hub's `valve/index.ts:10-31` @664575a, which serves no Level either), and keep
   Level mapping as later row work. (b) Map the position over Level in this wave: the kit's valve server through a row
   port with a `StateSource`/`LevelSource`, a Fable read of matter.js/chip/core first — feature work in a review wave.
   Why (a): parity with the second reference, no new port in a fix wave.
6. **sup-60 — `allow_update_branch`.** (a) **Recommended: true** (as go-hamqtt; with `strict:true` a behind PR otherwise
   cannot be updated in the UI). (b) Keep false.
7. **sup-61 — CodeQL for `actions`.** (a) **Recommended: add a `codeql (actions)` job here now and make it required**
   (exact calls §5), family sweep later. (b) Family sweep only. Why: the `pull_request_target` workflow is the one place
   a workflow flaw matters, and it is unscanned.
8. **sup-59 — the required check named "security (vuln + licenses + secrets)" runs no secrets scan** (documented as
   deferred, `ci.yml:3-4,85-86`). (a) **Recommended: keep the name** (renaming needs a full protection PATCH; the
   deferral is written down). (b) Add the consumer's gitleaks step (`go-ha2fabric Makefile:112-113`) — a new tool pin.
   (c) Rename the check and PATCH the protection.

## 5. Final register — the fix-wave work list

Counts (final): **high 0, medium 4, low 25, note 23 = 52** (A 20, D 18, C 13, new 3 = 54 IDs; closed into others: test-19 → sup-59, doc-52 → doc-53).

| ID | Sev | Set | Fix (one line) | Standing guard | Break | Q |
| --- | --- | --- | --- | --- | --- | --- |
| HM-P3-api-01 | medium | I1 | per-package import allow-list from `go list` (root, internal/gen, gen/cmd, rowfile, script/coverfloor, internal/arch, **script/cite** stdlib(+x/mod per Q3)); red on a directory without entry and on a stale entry; `CLAUDE.md:36-38` restated (I2) | `TestGuardRefuses` cases: root→rowfile, root→yaml.v3, new dir | none | — |
| HM-P3-doc-50 | medium | I2 + coord | `### What a host must do` under `[Unreleased]` (one bullet per break: handled commands/writes refused without a function (dec. 95/100); new row ids `media_player/speaker_fixed_volume`, `…_mute_fixed_volume`; `Map` unmappable on duplicate key / list > 1 024; `Build` after `Close` errors; `OnChange` before serving; `color_temp` on the rgb row; api-04 if Q4a); break-ledger table in the phase-3 register (coord) | `verify` step of release-on-tag: section with "Breaking"/"refused" needs the heading (coord) | doc | Q4 |
| HM-P3-sup-51 | medium | I2 | `make licenses`: `--allowed_licenses=Apache-2.0,MIT,BSD-2-Clause,BSD-3-Clause --ignore modernc.org/mathutil`, comment kept | the allow-list (bite: without `--ignore` exit 1) | none | — |
| HM-P3-cite-101 | medium | I1 (Go) + I2 (rows, docs) + coord (`script/cite` skeleton → I2) | re-point the 111 live go-fabric cites per §1 task 4 (Go-file cites I1, the rest I2); `script/cite` (C's design: offline go-fabric/catalog/hamqtt at go.mod, one pin per exported reference, forms as listed) in `make ci` | bite tests listed in phase-3-C "The guard"; `-list` floor 574 | none | Q1, Q2 |
| HM-P3-api-02 | low | I1 | `isDef` refuses `spectest` (better: only dirs with a generated server file) | `{"cluster/spec/spectest", false}` | none | — |
| HM-P3-test-03 | low | I1 | `TestImports` counts judged go-fabric imports in non-test files, floor 40; or a `testdata` fixture with one planted violation | itself | none | — |
| HM-P3-api-04 | low | I1 (+ changelog line by I2) | unexport `Rows`, `RideOnPrimary`, the 16 row types; generator emits lower-case; `table_test.go` → package `hamapping` | `TestExportedSurface` | **API** (line in §1) | Q4 |
| HM-P3-test-06 | low | I1 | `rows_gen.go` under its own key; floors `.` 92, `./rows_gen.go` 76, gen 92, gen/cmd 59, rowfile 89, coverfloor 80 | coverfloor | none | — |
| HM-P3-test-07 | low | I1 | every profiled package needs a floor or `exclude <reason>`; `main_test.go` for coverfloor | itself | none | — |
| HM-P3-test-08 | low | I1 | refuse duplicate floor lines and keys without `:` | `main_test.go` cases | none | — |
| HM-P3-test-09 | low | I1 | round trip over every row + `TestEveryLineIsExercised` (test-only trace); first binary_sensor/occupancy and the 3 media_player rows | itself | none | — |
| HM-P3-test-10 | low | I1 | fuzz row by ID (string arg), corpus rewritten; or `TestFuzzCorpusHitsItsRow` | itself | none | — |
| HM-P3-test-11 | low | I1 | positive ZWJ/TAG case in `TestFormatCharactersCut`; FuzzCut keeps every kept rune | M04 red | none | — |
| HM-P3-test-12 | low | I1 | `TestEventReplayIsNoPress`: same instant, other RFC 3339 spelling | M02 red | none | — |
| HM-P3-doc-53 (+doc-52) | low | I2; `plan.go:684-691` sentence I1 | state decision 106 in `OnChange` doc, rows.md "Commands", changelog bullet narrowed, one README Security bullet | the two pinning tests | doc | — |
| HM-P3-doc-54 | low | I1 (`row.go` Event doc) + I2 (rows.md "Events") | the RFC 3339 not-later rule | `TestEventReplayIsNoPress` | doc | — |
| HM-P3-doc-55 | low | I2 | README status line, feature list → summary + link to the generated table, development block | (generated table drift) | doc | — |
| HM-P3-doc-56 | low | I2 (test: I1, root `notices_test.go`) | notices to v0.31.0/v0.42.0/v0.5.0; test: each direct require `module version` appears in the notices | the test | none | — |
| HM-P3-sup-57 | low | I2 (Makefile) + coord (ci.yml) | Makefile sole pin source for 4 tools, CI runs `make setup`, govulncheck v1.10.0 | `TestToolPins` (one `_VERSION ?=` per tool, no literal in workflows) — I1 (root test) | none | — |
| HM-P3-sup-58 | low | coord | `upload-artifact` step on fuzz failure (go-hamqtt `ci.yml:129-136`, SHA `cf430e03…` v7.0.2) | — | none | — |
| HM-P3-cite-100 | low | I2 | restate the valve caveat and cite (Q5a) | `script/cite` | verdict text | Q5 |
| HM-P3-cite-102 | low | I2 | `legacy/event/index.ts:12-24` + `behaviors/generic-switch-server.ts:191-195` @664575a | range check | none | — |
| HM-P3-cite-103 | low | I2 | `script/entity.py:292-296`, `scene/entity.py:20-26`, `automation/entity.py:320-324` @2026.11.3 | `make cite-check CORE=…` | none | — |
| HM-P3-cite-104 | low | coord | retire `check_cites.py`; `phase-1-register.md:37` names the forms checked | `script/cite` | none | — |
| HM-P3-cite-105 | low | I1 (`plan.go`, `rows_select_test.go`) + I2 (`by_design.md`) | full path on one line with pin | `script/cite` resolve | none | — |
| HM-P3-cite-106 | low | I1 (Go) + I2 (docs, `rowfile.go:807`) | pin after each cite | `script/cite` no-pin | none | — |
| HM-P3-cite-107 | low | I2 | `by_design.md:125` spell `cluster/lock/doorlock_server.go:672-690` @v0.31.0 | follow-on rule | none | — |
| HM-P3-cite-108 | low | I1 (`plan.go:163`, `rows_test.go:720`) + I2 | `db021da0`→`862ad75f`; chip per Q1; go-hamqtt → v0.42.0 | one pin token per reference | none | Q1, Q2 |
| HM-P3-cite-109 | low | I2 | `water_heater.yaml:11` → `6919-7163` | (block check idea) | none | — |
| HM-P3-sup-59 (+test-19) | note | coord (ci.yml) + I2 (Makefile `test-386`, CLAUDE.md guard set) | correct the comments; `make test-386` | — | none | Q8 |
| HM-P3-sup-60 | note | coord | settings call below | — | none | Q6 |
| HM-P3-sup-61 | note | coord | `codeql (actions)` job + checks PATCH | — | none | Q7 |
| HM-P3-sup-62 | note | coord | `permissions: {}` top, scopes per job (`dependabot-auto-merge.yml`, `codeql.yml`) | — | none | — |
| HM-P3-sup-63 | note | I2 (`notes/go.mod`) + test per Q3 (in `script/cite/zip_test.go`, I2) | decision 91 | Q3 | none | Q3 |
| HM-P3-doc-64 | note | I1 | review IDs out of exported doc comments (`plan.go:620-623,686-691,735-744`) | — | none | — |
| HM-P3-doc-65 | note | I2 | CONCEPT: status line, consumers, `node` test-only, `Record<Event>` | — | none | — |
| HM-P3-sup-66 | note | coord | watch the first release run at v0.11.0 (`## [0.11.0] - …` heading) | — | none | — |
| HM-P3-doc-67 | note | I2 | `.github/ISSUE_TEMPLATE/config.yml:4` → `thingfabric/go-ha2fabric/issues` | — | none | — |
| HM-P3-cite-110 | note | I2 | "at N" → `:N`; climate note low/high order | `script/cite` colon follow-ons only | none | — |
| HM-P3-cite-111 | note | I2 | unmappable rows carry own cites; `no cites` check before the unmappable return (`internal/rowfile`); `CLAUDE.md:69` restated | `TestParseRefuses` case | none | — |
| HM-P3-cite-112 | note | I2 (`script/cite`) | own-file ranges checked against the working tree | `script/cite` | none | — |
| HM-P3-test-13 | note | I1 | three cases (crossed limits with max 0 → Min 1; repeated battery no patch; 1 024 options map) | M05/M09/M10 red | none | — |
| HM-P3-test-14 | note | I1 | `fzPlans` records a skipped row unless named (`camera/camera`); count assert | itself | none | — |
| HM-P3-test-15 | note | I1 | derive keys only with `cmd.Derive` | FuzzRender | none | — |
| HM-P3-test-16 | note | I1 | `t.Fatal` on both `ReadFile` errors | — | none | — |
| HM-P3-test-17 | note | — | accepted: `t.Parallel` not adopted (a quarter of 30 s against shared `slog`/`fzPlans` state) | — | none | — |
| HM-P3-test-18 | note | — | accepted: no flake (measured) | — | none | — |
| HM-P3-api-05 | note | — | accepted: the rest of the surface stays (input to the ledger) | `TestExportedSurface` | none | — |
| HM-P3-api-20 | note | — | accepted: the package cut is coherent | — | none | — |
| HM-P3-cite-150 | note | I1 + I2 | apply the map by (file, line, span) per §1 task 4 | `script/cite` | none | — |
| HM-P3-cite-151 | note | I2 | (with cite-102) | — | none | — |
| HM-P3-consumer-152 | note | lift wave | §7 | — | consumer | — |

**Path sets (disjoint):**

- **I1 — code, API, architecture, tests:** every hand-written root `*.go` and `*_test.go` (incl. `row.go`, `plan.go`,
  `binding.go`, `options.go`, `ports.go`, `rowports.go`, `value.go`, … — api-04 renames types across them, so their
  comment cites go here too), `internal/arch/**`, `internal/gen/**` (incl. `bounds.go:233` cite), `script/coverfloor/**`,
  `testdata/**`.
- **I2 — rows, docs, cites tool, supply:** `rows/*.yaml`, `docs/*.md` (prose only), `README.md`, `CONCEPT.md`,
  `CLAUDE.md`, `changelog.md` (incl. I1's api-04 line from §1), `THIRD-PARTY-NOTICES.md`, `internal/rowfile/**`,
  `script/cite/**` (new; stdlib only unless Q3a adds `x/mod/zip` in its test), `Makefile`, `notes/go.mod`,
  `.github/ISSUE_TEMPLATE/config.yml`.
- **Neither:** `rows_gen.go` and the table of `docs/rows.md` — each implementer regenerates locally; the coordinator
  regenerates once after integrating both (`make generate`, drift check), then runs `script/cite` and hands any
  leftover red cite to the owner of the file.
- **Coordinator only:** `.github/workflows/**` (sup-57 CI part, sup-58, sup-59 comments, sup-61, sup-62, doc-50 release
  `verify` step), `notes/**` (phase-3 register with the break ledger, cite-104), settings after the PR merges and the
  owner's OK:

```sh
# sup-60 (Q6)
gh api -X PATCH repos/SukramJ/go-hamapping -F allow_update_branch=true
# sup-61 (Q7), after the `codeql (actions)` job has run once on main:
gh api -X PATCH repos/SukramJ/go-hamapping/branches/main/protection/required_status_checks --input - <<'EOF'
{"strict":true,"checks":[
 {"context":"build","app_id":15368},{"context":"lint","app_id":15368},
 {"context":"test (ubuntu-latest)","app_id":15368},{"context":"test (macos-latest)","app_id":15368},
 {"context":"test (windows-latest)","app_id":15368},{"context":"codeql (go)","app_id":15368},
 {"context":"codeql (actions)","app_id":15368},
 {"context":"security (vuln + licenses + secrets)","app_id":15368},
 {"context":"coverage","app_id":15368},{"context":"fuzz-smoke","app_id":15368}]}
EOF
```

`script/cite` skeleton: delegate to I2 from C's design (phase-3-C "The guard") and its scratch tool
(`scratchpad/p3-C/citeinv/main.go` as the parser start); C's `repoint-map.json` + `repoint-read.tsv` are the inputs.
Cross-set dependency: I1's allow-list (api-01) names `script/cite` with the imports I2 ends with; the coordinator
reconciles at integration.

## 6. Upstream / family

- No new go-fabric issue. Carried: thingfabric/go-fabric#658 (cmd-50), the unfiled cmd-51 and cmd-58 questions.
- Family sweeps (not here): sup-51 licence allow-list — go-ha2fabric `Makefile:107` has the same
  `--disallowed_types` form; sup-61 CodeQL `actions` and sup-62 job-level permissions — go-hamqtt's workflows are
  identical; sup-60 `allow_update_branch` per repository.
- Note for the owner: go-fabric v0.31.0 cites matter.js `db021da0` (132×) and connectedhomeip `6170af84` (31×); this
  repo's decision 89 keeps matter.js `862ad75f` (identical for the one `db021da0` file here).

## 7. Lift wave (go-ha2fabric)

- consumer-152: re-read the cite `CONCEPT.md:110-112` → go-hamapping `CONCEPT.md:20-22, 26-29` after doc-65 rewrites them.
- At the v0.11.0 lift: api-04 has no consumer impact (verified); the doc-50 ledger rows to check — `Verdict.Row` ids
  (printed only, `main.go:430-431`; no id literal in production code), handled commands now refused without
  `OnChange`, `OnChange` set before serving (doc-103 holds).
- sup-51 in the consumer (allow-list).
- Carried: consumer-104, consumer-105, cmd-51 defence in depth, cmd-55 residual, the #658 arm removal.
