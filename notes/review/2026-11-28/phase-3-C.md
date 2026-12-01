# Phase 3 — unit C (citations)

Scope: every citation in `rows/*.yaml`, the hand-written `*.go` (root,
`internal/**`; `rows_gen.go` checked for fidelity only), `docs/*.md`,
`README.md`, `CONCEPT.md`, `CLAUDE.md`, `SECURITY.md`, `changelog.md`;
`docs/reports/` inventoried as history. HEAD `75c356c` (branch `review/p3`),
read in a scratch copy. Read: the briefs (common, C), `CLAUDE.md`,
`README.md` (phases, units, aspects, method, IDs, done), `decisions.md`
(86–108, "Reading for go-hamapping", lessons), the registers of phases 0–2,
`check_cites.py`, go-ha2fabric `script/cite/main.go`. References: core
2026.11.3 (export), and git trees at the pin of go-fabric (every cited tag
and v0.31.0; the v0.31.0 tree equals the module cache, `cmp` of
`device/device.go`), go-ha-catalog v0.5.0, go-hamqtt v0.38.0/v0.42.0,
matter.js `862ad75f`/`db021da0`, home-assistant-matter-hub `664575a`,
connectedhomeip `6170af84`/`1dc3b69ed5e` (all read with `git show`).

Scratch artefacts (not committed), under
`/tmp/claude-1000/-home-markus-Dokumente-GitHub/08b433fe-26cb-45d3-9fda-cf2f236d7a14/scratchpad/p3-C/`:
`citeinv/main.go` (the inventory tool, Go), `inv.jsonl` (its output, one
citation per line), `citeinv/repoint.py` → `repoint-map.json` and
`repoint.tsv` (the go-fabric re-point map), `repoint-read.tsv` (the read of
every "changed" entry), `citeinv/identcheck.py` → `ident.tsv` (triage),
`citeinv/sample.py` (the seeded sample).

## Findings

| ID | Sev. | file:line | Claim | Reference line | M/I | Proposed fix (standing guard) |
| --- | --- | --- | --- | --- | --- | --- |
| HM-P3-cite-100 | medium | `rows/valve.yaml:14,18` | The `water_valve` caveat says "go-fabric's valve server serves no Level feature", citing `device/defaults_declared.go:137-149 @v0.15.4` ("serves no feature"). At go.mod's v0.31.0 the kit's valve server takes the selection's Level and TimeSync features (`valve.New`, no "serves no feature" refusal). A partial verdict a consumer surfaces gives a reason that is false at the pin, and a Home Assistant valve with `SET_POSITION` keeps an unmapped position go-fabric can now serve. | go-fabric `device/defaults_declared.go:138-160`, `cluster/valve/valve_server.go:5,16-18`, `cluster/valve/ahead.go:24` @v0.31.0 | M (diff v0.15.4→v0.31.0, `repoint-read.tsv`) | Re-read the row: map the position over Level (the kit's server through a row port) or restate the caveat as what the row does (the generated server without Level). Class guard: `script/cite` red on a go.mod move, and every "changed" entry of the re-point map read before it is re-pinned |
| HM-P3-cite-101 | medium | 111 live go-fabric cites (68 in rows, 26 Go, 17 docs) | Decision 89 is not met: go-fabric is cited at seven versions below go.mod (v0.11.0 5, v0.15.4 42, v0.15.5 12, v0.18.0 12, v0.25.0 16, v0.27.0 14, v0.30.0 10; 19 at v0.31.0), and no guard turns red when go.mod moves. One cite is past the end of its file at v0.31.0 (`docs/by_design.md:106`, `cluster/spec/onoff/definition_gen.go:312-350 @v0.18.0`, 345 lines now). | `go.mod:8`; re-point map | M (`inv.jsonl`, `repoint.py`) | Apply `repoint-map.json`: 76 citations carry the same text at v0.31.0 (mechanical, new lines given); 33 changed or moved — all read (`repoint-read.tsv`), all hold at the new lines except cite-100; 2 without lines. Then `script/cite` (design below) in `make ci` |
| HM-P3-cite-102 | low | `rows/event.yaml:17` (generated into `docs/rows.md:294`) | `legacy/event/index.ts:12-24,191-195 @664575a`: the file has 57 lines; the short press (InitialPress then ShortRelease, position 1) is in another file. | home-assistant-matter-hub `packages/backend/src/matter/behaviors/generic-switch-server.ts:190-194` @664575a | M (range check; read) | Split: `legacy/event/index.ts:12-24` and `behaviors/generic-switch-server.ts:190-194`. Guard: the range check |
| HM-P3-cite-103 | low | `docs/by_design.md:88-90` | The scene/script/automation plug paragraph cites core `script/__init__.py:606-610` (past the end: 215 lines), `scene/__init__.py:104-110` (`async_unload_entry`) and `automation/__init__.py:122-127` (`automations_with_area`) at 2026.11.3 — the 2026.10 lines. Phase 1 re-pointed the rows (R38), not this paragraph. | core `script/entity.py:292-296`, `scene/entity.py:20-26`, `automation/entity.py:320-324` @2026.11.3 | M (read) | Re-point to the `entity.py` lines and spell the pin after each. Guard: `make cite-check CORE=…` (range); the two in-range ones only a read catches |
| HM-P3-cite-104 | low | `notes/review/2026-11-28/check_cites.py`; `phase-1-register.md:37` | The phase-1 check ("every core cite at 2026.11.3", 0 misses) does not see a cite whose pin stands earlier in the paragraph: run today it reports `checked 110 core cites at 2026.11.3, 0 misses` while `script/__init__.py:606-610` (cite-103) is past the end of the file. The register's claim names more than the check sees (the family lesson on guard claims). | `check_cites.py` segment split at the tag | M (run) | Retire it for `script/cite` with the forms below; correct the register line to the forms checked |
| HM-P3-cite-105 | low | `docs/by_design.md:150,172,206,224`; `rows_select_test.go:76`; `plan.go:432-433` | Paths no tool can resolve: bare `definition_gen.go` (one of ~150 at the pin) under a WindowCovering heading (four places, `:224` also without a pin) or after "modeselect"; `plan.go` breaks `cluster/spec/bridgeddevicebasicinformation/` and `definition_gen.go:556-562` over two comment lines. The v0.25.0 line numbers moved (104→96, 128→120, 113→105, 280→252, 283→255 at v0.31.0). | go-fabric `cluster/spec/windowcovering/definition_gen.go:96,105,120,252,255` @v0.31.0 | M (resolve fails; lines read) | Spell the full path on one line with its pin. Guard: `script/cite` refuses a path it cannot resolve (unique suffix or an earlier full path of the same name in the block) |
| HM-P3-cite-106 | low | 26 live cites, e.g. `plan.go:428` (two, no pin at all), `ports.go:26`, `rowports.go:24`, `docs/by_design.md:12-23,38-39,101,108,194-195,292,310`, `docs/rows.md:262`, `internal/gen/bounds.go:233`, `internal/rowfile/rowfile.go:807` | The pin stands before the path (once per paragraph for the reference) or nowhere. go-ha2fabric's grammar takes the first version after the path, so these get another reference's pin or none (e.g. `by_design.md:12-13` would read `664575a`). | `inv.jsonl` `pin_form` before 24, none/inferred 4 (live) | M | Each cite names its pin after it (or the guard's documented rule: "a later pin of the same reference in the block"); the guard reports a cite without a pin |
| HM-P3-cite-107 | low | `docs/by_design.md:125` | The follow-on `(:644-662)` after the matter-hub test path means go-fabric's `doorlock_server.go`, named two sentences earlier; a follow-on belongs to the last path, so it reads as lines 644-662 of a 161-line test file. | go-fabric `cluster/lock/doorlock_server.go:672-690` @v0.31.0 | M (range check) | Spell the file. Guard: follow-on = last path (documented), so the range check turns it red |
| HM-P3-cite-108 | low | `rows/cover.yaml:36-37`, `docs/by_design.md:189` (matter.js `@db021da0`, 6); `rows/fan.yaml:20,27`, `rows/climate.yaml:56`, `rows_test.go:720` (`@6170af84`, 4) vs `rows/camera.yaml:30-33`, `docs/by_design.md:246-248` (`@1dc3b69ed5e`, 7); `plan.go:163` (go-hamqtt `@v0.38.0`) | Second pins. `db021da0` is a matter.js commit (2026-11-06, descendant of `862ad75f`); `WindowCoveringServer.ts` is byte-identical at both (654 lines). connectedhomeip has two pins; `FanControlCluster.cpp` is identical at both (559 lines); decision 89 names no connectedhomeip pin. go-hamqtt `model/entity.go:27-40` is identical at v0.42.0 (go.mod); decision 89 names no go-hamqtt pin. | `git diff` of each file between the pins (empty) | M | Re-point mechanically: `@db021da0`→`@862ad75f`, `@6170af84`→`@1dc3b69ed5e`, go-hamqtt → v0.42.0. Owner: one connectedhomeip pin (recommend `1dc3b69ed5e`); go-hamqtt at go.mod's version like go-fabric. Guard: each reference has one allowed pin token |
| HM-P3-cite-109 | low | `rows/water_heater.yaml:11` | `data/mqtt.json:6919-7141 @v0.5.0` ("water_heater schema") stops inside `temperature_unit`; the schema runs to 7163. The phase-0 short ranges were checked: media_player features 61-83 and vacuum 102-116 cover every flag (closing brace left out, as elsewhere); water_heater is still short, by 22 lines. All 19 other platform-block cites end on their block. | go-ha-catalog `data/mqtt.json:6919-7163` @v0.5.0 | M (block bounds of every `mqtt.json`/`features.json` platform cite) | `6919-7163`. Guard idea: the catalog's platform blocks are machine-known; `script/cite` can check "(X schema)" against the block |
| HM-P3-cite-110 | note | `rows/*.yaml` file cites (20, e.g. `light.yaml:6` "at 4229"); `rows/climate.yaml:16`; `docs/by_design.md:246-248` | "at N" as a line follow-on: prose numbers read the same ("at 640×480", "at 120 fps", "at 48 kHz"); "at 1739/1759" is not a range form, and its order is reversed (1739 is `temperature_high_command_topic`, 1759 `temperature_low_command_topic`; the note says "low/high"). All 20 "at N" lines name the key the note says (read). | go-ha-catalog `data/mqtt.json:1739,1759` @v0.5.0 | M | Write follow-ons as `:4229`; fix the climate note. The guard reads colon follow-ons only and says so |
| HM-P3-cite-111 | note | `rows/number.yaml`, `rows/text.yaml`; seven unmappable rows; `internal/rowfile/rowfile.go:442-453`; `CLAUDE.md:69` | HM-P1-load-55 (carried): the loader returns for an unmappable row before its `no cites` check, so number and text carry no cite, and the seven others rely on the file's schema cites, which say nothing about the verdict. `CLAUDE.md` says the loader "refuses a row without `cites`" without the exemption. | `rowfile.go:442-447,451-453` | M (read; `rows_gen.go` comparison) | Rule: every row, unmappable too, has cites of its own naming the reason — for "no counterpart" the list searched (go-fabric's device types at go.mod's version, matter.js's device-type index at the pin) and the Home Assistant domain; the `no cites` check before the unmappable return; `CLAUDE.md` restated |
| HM-P3-cite-112 | note | `README.md:81`, `docs/by_design.md:273` | Citations of this repository (`rowports.go:86-106`) have no pin and drift with edits; they hold today. | `rowports.go:86-106` | M (read) | `script/cite` checks own-file ranges against the working tree |

Held: none.

## Measurements

- **Inventory** (`go run ./citeinv -repo <copy> -core … -git …`, 5 s):
  1 133 citations: 574 live (rows 420, Go 69, docs 85), 439 in the
  generated table of `docs/rows.md`, 122 history (`docs/reports/`;
  `changelog.md` has none with lines). Live by reference and pin: matter.js
  `862ad75f` 188, `db021da0` 6; core `2026.11.3` 115; go-fabric 130
  (v0.11.0 5, v0.15.4 42, v0.15.5 12, v0.18.0 12, v0.25.0 16, v0.27.0 14,
  v0.30.0 10, v0.31.0 19); home-assistant-matter-hub `664575a` 64;
  go-ha-catalog `v0.5.0` 55; connectedhomeip `1dc3b69ed5e` 7, `6170af84`
  4; go-hamqtt `v0.38.0` 1; unresolved 4 (cite-105). The brief's counts are
  raw `@` tokens over every file including `rows_gen.go` and the table;
  these count citations once. Status (live): ok 562; past the end 3
  (cite-102, -103, -107); file not resolvable 3 and no pin 4 (cite-105,
  -106); own-file 2. A grep of every `file.ext:N` in the scanned files
  finds no line the tool skipped (Go 60, docs and rows 815 lines).
- **Forms seen** (live): pin `@X` 534, `at X` 123 (backticks and a line
  break between allowed), pin before the path 24, none 4; spans: own 474,
  comma continuation 185, colon follow-on 15, "at N" follow-on 23 (3 false,
  cite-110); abbreviation of an earlier full path 6, path broken over a
  line 2.
- **Generated copies**: the multiset of `Cites` in `rows_gen.go` (67 rows)
  equals each row's cites plus its file's, in order (`internal/gen/gen.go:383`);
  the `make generate` drift guard holds them.
- **Re-point** (`repoint.py`, difflib on lines, v0.31.0 tree from git):
  111 live go-fabric citations below v0.31.0 — 76 the same text (240 of
  307 spans incl. table copies), 33 changed or moved (each read,
  `repoint-read.tsv`: 32 hold at new lines, 1 changed = cite-100), 2 without
  lines (the guide's section 3 holds at v0.31.0, lines 80-141).
- **Read**: every changed go-fabric cite (above); the core, matter.js,
  hub and catalog cites the triage flagged (`ident.tsv` "none": 77, every
  row one read, all hold except the findings — `show_temp` is core's alias
  of `display_temp`, `climate/entity.py:21`); a seeded sample per reference
  of the row cites: core 9 of 81, matter.js 16 of 155, hub 6 of 55,
  catalog 6 of 50, plus every catalog platform-block cite by bounds and
  every "at N" catalog line. Phase-0 short ranges: cite-109.
- `check_cites.py` run today: `checked 110 core cites at 2026.11.3, 0 misses`
  (cite-104).

## The guard (`script/cite`, decision 89)

- **Offline in `make ci`** (module cache via `go mod download -json`, as
  go-ha2fabric): go-fabric, go-ha-catalog and go-hamqtt — each citation
  names go.mod's version, the file exists there, every range is inside it;
  red on a go.mod move. Plus, with no export: every core, matter.js, hub
  and connectedhomeip citation names the one allowed pin (`2026.11.3`,
  `862ad75f`, `664575a`, the owner's connectedhomeip pin); own-file
  citations against the working tree.
- **Local, not in CI**: `make cite-check CORE=… MATTERJS=… HUB=… CHIP=…`
  (as go-hamqtt's `citecheck`): file and range at the pin for the four
  exported references (the core export is 15 382 files; the clones are read
  with `git show`).
- **Files**: `rows/*.yaml`, `*.go` without `rows_gen.go`, `internal/**`,
  `script/**`, `docs/*.md` without the generated table, `README.md`,
  `CONCEPT.md`, `CLAUDE.md`, `SECURITY.md`; history left out (`changelog.md`,
  `docs/reports/`, `notes/`, `held/`), as go-ha2fabric and the "historical
  docs" lesson.
- **Forms** (the docs claim exactly these): `path:a[-b][, c[-d]]…` with
  `@X` or `at X` after it in the same block (a YAML line, a Go comment
  group, a Markdown paragraph, item or table row; wrapped lines joined);
  a follow-on `:a-b` after a separator belongs to the last path; a bare
  name resolves as a unique suffix or as an earlier full path of the same
  name in the block; `section N` cites check the file only. Refused (red):
  no pin, an unresolvable path, a range outside the file, a second pin of a
  reference. Not read: "at N" (cite-110) — rows are rewritten first.
- **Bite tests** (red without the check): go.mod's go-fabric moved in a
  temp module → every go-fabric cite red; a span one past the end; a
  missing file; `@db021da0` in a matter.js cite; a follow-on after another
  path (cite-107); a pin wrapped onto the next comment line still found; a
  `-list` count floor (574 live) so a grammar regression that drops
  citations turns red.

## Not read / not done

- The 76 "same text" go-fabric citations were not re-read (their text is
  identical to the version an earlier phase read); nor every core cite —
  a 1-in-9 sample plus the flagged ones.
- `docs/reports/` (history) only inventoried: 10 of its 122 citations
  carry no pin.
- connectedhomeip read only for the cited files; the owner's pin choice is
  open (cite-108).
- No repository edit, no commit; the tool stays in scratch for the fix
  wave.
