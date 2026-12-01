# Phase 4, run 1 — unit K (generator and loader, the table, the API pass)

- Unit: K (caller and table side, API pass). Reviewer: Opus. Date: 2026-12-01.
- HEAD: `b24959c` (`review/p4`; = `f7aa052` + one notes commit). Delta read first: `git diff 75c356c..f7aa052`; then
  `v0.10.1..HEAD` for the API pass.
- Pins: go-fabric v0.31.0, go-hamqtt v0.42.0, go-ha-catalog v0.5.0, core 2026.11.3 (scratch export), matter.js
  `862ad75f`, home-assistant-matter-hub `664575a`, connectedhomeip `6170af84` (sibling clones, via `script/cite`'s
  `git show`). Consumer: go-ha2fabric `origin/main` `4144aba` (requires go-hamapping v0.10.0, go-fabric v0.28.0).
- Read: brief and common brief; `phase-2-register.md`, `phase-3-register.md` (incl. break ledger, Carried);
  `changelog.md` `[Unreleased]` (whole); `internal/rowfile` phase-3 diff (`measurement:`, `checkMeasurement`);
  `internal/gen/gen.go:405-450`; `plan.go` (`Patch`, `Build`, `refused`, `unconvertible`); `surface_test.go`;
  `notices_test.go`; `toolpins_test.go`; `internal/arch/arch_test.go:228-297`; `script/cite` (`loadEnv`,
  `TestRepository`); `.github/workflows/release-on-tag.yml`; rows diff `75c356c..f7aa052` for camera, climate, cover,
  fan, valve, media_player, sensor (carbon_dioxide, pm25, pm10); go-fabric
  `cluster/measurement/concentration_selection.go:155-240`, `cluster/lock/doorlock_server.go:672-692`,
  `device/defaults.go:534-553`; core `components/sensor/const.py:714-715`; catalog `data/sensor.json:383-385,547-552`.
- Measured: apidiff (built in scratch from x/exp `d6646c509b6d`), consumer lift (build, vet, test), release `verify`
  logic, `make cite-check` equivalent at the four pins, `make generate` drift, 9 scratch mutations (below).

## Findings

| ID | severity | file:line | claim | reference line | measured / inferred | proposed fix |
| --- | --- | --- | --- | --- | --- | --- |
| HM-P4-api-140 | low | `notes/review/2026-11-28/phase-3-register.md` break ledger row 1 ("Consumer impact") | The lifted consumer goes red in `internal/bridge` `TestCoverCommandGates` (`bridge_c1_e2e_test.go:124`: StopMotion on `cover.scene_blind`, features OPEN\|CLOSE, now `InvalidCommand`; the test pins "answers success and calls nothing", :122-125). The cause is decision 100 (HM-P1-cmd-50), which ledger row 1 names, but its consumer column says only "set `OnChange` before `Build` (pre-69)": the lift wave does not learn that a consumer test pins the old success. | changelog `[Unreleased]` Fixed "A command none of whose row commands applies … a cover's `StopMotion` without `STOP`"; consumer `bridge_c1_e2e_test.go:122-131` | M: scratch lift, `go test ./...` → `--- FAIL: TestCoverCommandGates … endpoint 9 command 0x2: interaction: status InvalidCommand` | Add to ledger row 1's consumer column: "`TestCoverCommandGates` StopMotion without STOP → expect `INVALID_COMMAND` (lift wave)". Guard: the lift wave runs the consumer's tests at the replace before tagging (this run's procedure). |
| HM-P4-api-141 | low | `changelog.md` `[Unreleased]` `### What a host must do`; ledger | `Map` now snapshots each entity's description (a change after `Map` has no effect; "map again") — a behaviour break for a host that mutates the description it passed. The changelog has it under Changed with its migration ("map again"), but the break ledger and the host section do not name it. Consumer unaffected (it maps again when the description moves, `bridge.go` `stateChanged` doc). | changelog Changed, first bullet; `plan.go` `Map` | I (read; consumer read) | Add a ledger row and a host bullet: "Map again after a change of an entity's description; the plan holds a copy". Guard: none beyond the ledger read (doc). |
| HM-P4-api-142 | low | `plan.go:547-557` (`refused`), ledger | A failed `Build` now leaves the plan built and serving nothing; a second `Build` returns "plan built twice" (v0.10.1: `built` was not set on failure, a retry built again, `plan.go:471-498` @v0.10.1). Changelog Fixed says "the plan does not build again", but neither the ledger nor the host section names it. Consumer unaffected (it re-maps, `bridge.go:1208-1240`). | `plan.go:510-511,523-527` @HEAD | M (read of both versions; consumer read) | Ledger row + host bullet "After a failed `Build`, map again; the plan does not build twice". |
| HM-P4-row-143 | low | `internal/rowfile/rowfile.go` `checkMeasurement` (AirQuality feature loop) | The loader accepts any of Fair, Moderate, VeryPoor, ExtremelyPoor for every class; go-fabric's CO2 bands reach only Good, Poor, VeryPoor. A co2 row with `[Fair, ExtremelyPoor]` loads, generates and builds, advertising FeatureMap 0x9 with grades the device never reports (and folding VeryPoor readings to Poor). Only the pinned-value test catches it. The loader's own doc ("AirQuality's features are the grades the source selects") does not hold the class tie. | go-fabric `cluster/measurement/concentration_selection.go:193-195` @v0.31.0 (`co2Bands`), :214-239 (fold) | M: scratch `rows/sensor.yaml:109` → `[Fair, ExtremelyPoor]`; `make generate` equivalent OK; `go test .` → only `TestSensorAirQualityGraded` red (`FeatureMap 0x9, want 0x4`); `./internal/rowfile` green | Per-class grade set in `rowfile` (co2: VeryPoor; pm25/pm10: all four), refusal case in `TestParseRefuses`. |
| HM-P4-api-144 | note | `surface_test.go:20-131` | `TestExportedSurface` compares names only: a changed signature, field type or constant value of an export stays green. By decision 112 its class is add/remove, so this is a scope note; apidiff builds offline from the module cache and caught exactly the 18 removals. | `surface_test.go:118-130` | I (code read; a `Close() error` mutation was caught only by the compiler via `t.Cleanup`) | Optional: record `go doc -short`-style signatures (or the apidiff export file) in `testdata/exported.txt`. |
| HM-P4-api-145 | note | `plan.go:23-24,90-94`, `BuildError.Part` | Exported, unused by the only consumer (non-test grep = 0): `ErrNotBuilt`, `Endpoint.Declarations`, `Endpoint.Features`, `Endpoint.Bindings`, `BuildError.Part`, `Patch.Reachable`. v0.11.0 is the cheap moment to cut; the owner decides (open question 3: call sites as evidence). | consumer grep | M (grep over `origin/main` export) | Owner decision; if cut, `### Removed` line + ledger row + `exported.txt`. |
| HM-P4-sup-146 | note | `.github/workflows/release-on-tag.yml` verify "Require …" | The check accepts a section whose `### What a host must do` heading is present but empty. sup-66 (first real run) stays open. | workflow step | M: scratch run (below) | Optional: require a non-blank line after the heading. |
| HM-P4-doc-147 | note | `CLAUDE.md:9-12` | State line still says "the phase-3 fix wave"; phase 3 is merged (`f7aa052`). | — | M (read) | Restate at the v0.11.0 commit. |

No high, no medium. Nothing held.

## Measurements

1. **apidiff v0.10.1 → HEAD** (root package; every other package is `internal` or `main`): 18 incompatible
   changes, all removals — `Attr Caveat Cluster Command Event Feature Field Linear Measurement OptionList Part
   Quantity RideOnPrimary Row Rows Set Value When`; no compatible change, no signature change. Matches
   `### Removed` exactly (16 types + `Rows` + `RideOnPrimary`) and ledger row 8.
2. **`testdata/exported.txt`**: `go test -run TestExportedSurface .` green at HEAD (84 identifiers).
3. **Consumer lift** (`go mod edit -replace` to a HEAD archive, `go mod tidy` offline → go-fabric v0.31.0, go-hamqtt
   v0.42.0, go-ha-catalog v0.5.0): `go build ./...` 0, `go vet ./...` 0, `go test ./...` 2 failures:
   - `cmd/ha2fabric` `TestVersionBannerFindsItsModules`: the banner reads `(devel)` for a replaced module — an artefact
     of the scratch replace, not a break.
   - `internal/bridge` `TestCoverCommandGates`: decision 100 (ledger row 1) → HM-P4-api-140.
   No failure from the measurement rows (the consumer logs `Patch.Err` and ignores `Patch.Value`, `bridge.go:1260-1277`),
   from the unexported row tree, or from the go-fabric 0.28 → 0.31 jump.
4. **Release `verify` for v0.11.0**: `changelog.md` with `## [0.11.0] - 2026-12-02` under `[Unreleased]`, the step's
   awk + grep in scratch → section 254 lines, `VERIFY-PASS`, body non-empty; bite: heading deleted → red. The step's
   `go test ./...` needs `go mod download` (script/cite `TestRepository`): network on the runner, fine.
5. **Citations**: `go run ./script/cite -core … -matterjs … -hub … -chip …` → `528 citations hold`, 0 problems.
6. **Generate drift**: `go run ./internal/gen/cmd` in scratch → `rows_gen.go` and `docs/rows.md` unchanged (the
   generator validates every row's device type, clusters and features against go-fabric v0.31.0).
7. **Guard bites (scratch mutations)**: measurement loader — drop the two-cluster check, drop the
   ride/parts refusal, accept any AirQuality feature: each `./internal/rowfile` red. Measurement row type →
   TemperatureSensor: generator refuses. CO2 `units` dropped: `TestSensorAirQualityUnit` red. Notices version
   `v3.0.1`→`v3.0.0`: `TestNoticesNameEveryDirectRequire` red. `gofumpt@v0.11.0` literal in `ci.yml`: `TestToolPins`
   red. CO2 grades `[Fair, ExtremelyPoor]`: loader green, only the pinned FeatureMap test red (→ row-143).
8. **Rows**: phase-3 row diff outside sensor is citation repinning plus decision-113 valve caveat and decision-118 fan
   line; carbon_dioxide/pm25/pm10 bands as cited (`concentration_selection.go:193-211`), units ppm and μg/m³ as core
   `sensor/const.py:714-715` and catalog `sensor.json:383-385,547-552`. Unchanged sample: lock `LockState` cites
   (`doorlock_server.go:672-692`, `defaults.go:534-553` @v0.31.0) hold as stated.

## Not read / not done

- No full gate, no `make cover-check`, no fuzz; `TestModuleZip`, coverfloor and arch guards not re-bitten (phase-3
  bite proofs taken as stated).
- Rows of unchanged platforms beyond lock: checked mechanically (generate drift, cite ranges) only, not read
  against core line by line. Camera values at `6170af84` not re-read (phase-3 second read).
- Consumer cmd-51/55, consumer-104/105 are lift-wave items, not re-checked.
