# Brief: go-hamapping phase-3 fix wave — AirQuality graded as go-fabric (decision 117; implementer, Opus)

Worktree `/home/markus/Dokumente/GitHub/go-hamapping-p3-aq`, branch `p3-aq` from `review/p3` (the commit adding this
brief). Common rules: `notes/briefs/2026-12-01-p3-fix-common.md` (local commits only, no push/PR, never `git stash`,
no sub-agents; pins and scratchpad paths there, except the core export, which is now
`/tmp/claude-1000/-home-markus-Dokumente-GitHub/cd548365-dbf2-4ad1-92b1-a977ed377c85/scratchpad/core/homeassistant`). Nobody else edits the tree while you work.

Decision 117: the `sensor` rows carbon_dioxide, pm25 and pm10 (`rows/sensor.yaml`, anchor `&air_quality_cites` at
:95-98 and its users) serve the AirQuality that go-fabric derives from the concentration by its pollutant bands,
instead of `initial: [{attribute: AirQuality, const: AirQualityUnknown}]`. The seven other concentration rows keep
Unknown, with go-fabric's reason (`cluster/measurement/concentration.go:121-124` @v0.31.0). Findings:
`notes/review/2026-11-28/phase-3-premerge.md` pre-172, `phase-3-second-read.md` SR-26.

Read first (reference read, fact note in your report): go-fabric v0.31.0 `cluster/measurement/measurement.go:1375-1460`
(`AirQualityServer`, its source/class, FeatureMap from `contract.ConcentrationSelection`), `concentration_selection.go:150-230`
(`airQualityBands`), `concentration.go:110-130`, how the device kit wires an AirQuality server beside a concentration
cluster (`device/defaults_ports.go`, `device/defaults_declared.go`, and the example `examples/reference-bridge/fleet_sensors.go:400-470`),
and this repo's row-port mechanism (`rowports.go`, `ports.go`, `docs/rows.md` "ports", how other rows declare a
host port, e.g. lock/valve/camera rows). Find the smallest form in which the row says "AirQuality is go-fabric's
graded server over this row's concentration" — no grading table of our own (no Matter fact of our own, CLAUDE.md
"go-fabric is the gold standard"). If go-fabric offers no way to do this from a row without a new generator or
port feature, implement the smallest such feature in the generator/runtime with tests, and say so in the report.
If it cannot be done without changing go-fabric, stop and report (do not change behaviour then).

Also: which AirQuality FeatureMap grades (FAIR/MOD/VPOOR/XPOOR) the server serves, as go-fabric's selection decides;
units: the row's measured unit must be the unit go-fabric's bands are in (ppm for CO2, µg/m³ for PM) — check and cite.

Deliver: the row change for the three rows (cites split: go-fabric's grading cites for the three, the Unknown reason for
the other seven), tests (a CO2/PM2.5/PM10 value in each band reads the graded AirQuality; unknown/unavailable state;
the seven others stay Unknown; a bite proof), `changelog.md` `[Unreleased]` bullet (user words), `docs/rows.md`
prose if the row format grew, `make generate` + `make cite` green, `go test ./...`, `golangci-lint run`, `gofumpt -l .`.
Commit the regenerated files in your normal commits (no separate regen commit this time).

Report: `notes/review/2026-11-28/phase-3-fix-airquality.md` — commits, the fact note (path:line @pin → statement),
the mechanism chosen and why, tests and bite proof, open questions. Back in ≤ 15 lines.
