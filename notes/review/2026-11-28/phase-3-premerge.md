# Phase 3 fix wave — pre-merge read (Opus code review)

Branch `review/p3` at `d5244ed` against `origin/main` `75c356c`; scope `git diff origin/main...HEAD` without
`rows_gen.go`, the generated table of `docs/rows.md` and `notes/`. Work list `held/phase-3-verify.md` §5, decisions
109–116, reports `phase-3-fix-{I1,I2}.md`. Read-only; every mutation ran in a copy under the session scratchpad
(`pm/w`, one copy per mutation), single packages only; no `make ci`/`race`/`cover-check` over the repo.

Counts: **high 2, medium 1, low 4, note 7 = 14.**

Measured and green (no finding): `make generate` in the copy is byte-identical to the tree (`rows_gen.go`,
`docs/rows.md`); `go run ./script/cite` with `GOPROXY=off` → "505 citations hold" (offline from the module cache);
`go test ./internal/... ./script/...` ok; `go doc -all .` names no `*Spec` type and no `HM-P` id; README, CONCEPT,
`docs/*.md`, SECURITY name no `Rows()`, `RideOnPrimary` or row type (api-04 complete; generator emits `rowSpec` …);
rows diff changes `cites:` only plus the valve caveat reason (no behaviour change); runtime diff is the renames,
`Linear` embed → named field, and the nil-checked `traceLine` hook (never written outside `TestMain`).

Guards that bite (mutation → red, M): `TestEveryLineIsExercised` (TestLinesOccupancy skipped → `--- FAIL …
binary_sensor/occupancy: Apply never patched it`, `go test` exit 1, so CI's `go test` fails); `TestPackageImports`
(root `options.go` imports `internal/rowfile` → "not in its package's allow-list"; new `internal/zz` → "without an
entry"); coverfloor (missing-floor and floor-without-statements `failed = true` removed → `TestRun` red each);
`TestExportedSurface` (new `AllRows` → red); `TestToolPins` (`go install mvdan.cc/gofumpt@v0.12.0` in `ci.yml` → red);
`TestNoticesNameEveryDirectRequire` (notices go-fabric `v0.30.0` → red); `TestModuleZip` (`notes/go.mod` removed →
82 "holds notes/…" errors; with it: 127 files, 390 148 bytes; `git ls-files` works in an actions checkout).

| ID | Sev | File:line | Claim | Measured / inferred | Fix |
| --- | --- | --- | --- | --- | --- |
| pre-170 | high | `trace_test.go:40`, `Makefile:103-106` | `TestMain` treats `go test -list` as a full run: `m.Run` lists, returns 0, `unexercised()` reports every line, exit 1. `make fuzz-smoke` runs `listed=$(go test -list '^Fuzz' "$pkg")` under `set -e`, so it dies on the first package (the root): the `fuzz-smoke` CI job (a required check) is red | M: `go test -list '^Fuzz' .` → `FAIL`, exit 1; `make fuzz-smoke FUZZTIME=1x` → `Fehler 1` before any target; with `"test.list"` added to the flag list → `ok`, exit 0 | add `"test.list"` to the `test.run/test.skip/test.fuzz` list in `TestMain` |
| pre-171 | high | `.github/workflows/ci.yml` (no step), `script/cite/main_test.go:198` | No CI job runs `make cite` or `make ci` (`grep -rn cite .github/` empty); `TestRepository` discards the problem count (`n, _, err := run(…)`), so `go test` is green on a red citation. The cite-101 guard (and "a bump of go.mod fails here until every citation is re-pinned") never gates a pull request; CLAUDE.md's "`make ci` … the pipeline's main jobs" is not true for `cite` | M: `rows/lock.yaml:22` → `:672-99990 @v0.30.0`: `go run ./script/cite` exit 1 ("1 of 505 … do not hold"), `go test ./script/cite` → `ok` | a `make cite` step in the `build` job (network and module cache are there; offline also works), and/or `TestRepository` fails on `problems > 0` (then the test matrix gates it on all three OSes) |
| pre-172 | medium | `rows/sensor.yaml:98` (anchor `&air_quality_cites`, also 121, 144, 165, …) | I2's request 1 is not carried anywhere (not in decisions, not in `held/`): the shared cite `concentration.go:121-124 @v0.31.0 (AirQuality reads Unknown beside a concentration)` is stated for carbon_dioxide, pm25, pm10, but the cited comment says the *seven other* kinds read Unknown and CO2/PM2.5/PM10 are graded by `airQualityBands` | M: read `concentration.go:120-124` at v0.31.0 in the module cache; the anchor is used by the CO2 row | owner/Fable decision before merge or a tracked item: narrow the cite to the seven kinds (and cite why the three rows hold `AirQualityUnknown`), or grade like the kit |
| pre-173 | low | `script/coverfloor/floors.txt:15` | `script/cite 80` is 1.0 point under the measured value: a few untested lines in a later cite change turn coverage red | M: `go test -cover ./script/cite` → 81.0 % | keep, or set the floor from a `make cover` run with a note |
| pre-174 | low | `.github/workflows/release-on-tag.yml:66` | the host-section check keys on `breaking\|refused\|^### Removed`; a break written in `### Changed` with other words ("no longer", "renamed", "returns an error") passes without the heading | I (read) | add `no longer\|returns an error` or require the heading whenever `### Changed` or `### Removed` is present |
| pre-175 | low | `notes/review/2026-11-28/phase-3-fix-I1.md` request 5 | fan/fan FanControl line 3 (`change: [PercentSetting]`) can never fire; it is parked in `neverDelivers` (`trace_test.go:66`) but the row question is not in the register or decisions | I (grep of `held/`, decisions) | carry as a row item (drop the line or select Step) |
| pre-176 | low | `script/cite/main.go:132-150` | the own tree is a walk of the working directory including the git-excluded `held/` and untracked files, so a bare-name or suffix resolution can differ between a local `make cite` and a CI checkout | I (read; `checked()` filters the files read, not the files resolved against) | build the own tree from `git ls-files` (as `TestModuleZip`), or skip `held/` and ignored files |
| pre-177 | note | `trace_test.go:46` | the trailing `--- FAIL: TestEveryLineIsExercised` is printed after `m.Run`'s `PASS`; exit code is right, but `go test -json`/test2json tools attribute it to no test | M: log shows `PASS` then `--- FAIL` then `FAIL pkg` | print to stderr with a `FAIL` line, or accept |
| pre-178 | note | `.github/workflows/ci.yml:46,73` | `make setup` puts the tools in `$(go env GOPATH)/bin`, which setup-go adds to PATH; only the ubuntu `lint` and `security` jobs call it (the OS matrix runs `go test` only), so the three-OS question does not arise; `lint` installs all four tools, two unused | I (setup-go behaviour, not run) | optional: `make setup` per tool group |
| pre-179 | note | `.github/workflows/ci.yml:146` | the crasher upload `**/testdata/fuzz/**` also uploads the committed corpus, on any failure of the job | I | path to new files only is not expressible; accept |
| pre-180 | note | `.github/workflows/codeql.yml` | matrix keeps the `codeql (go)` check name, adds `codeql (actions)`; `permissions: {}` top, `contents: read` + `security-events: write` per job; setup-go only for go; `dependabot-auto-merge.yml` scopes moved to the job — all as §5 sup-61/62 | I (read) | — (sup-61 PATCH after the first run, as planned) |
| pre-181 | note | `surface_test.go:46-60,82-88` | the surface walk misses methods on generic receivers (`T[K]`) and embedded `*T`/selector fields; none exists today | I (read) | accept, or `go/types`-based listing |
| pre-182 | note | `notices_test.go:27-44` | a `// comment` line inside `require (` would be taken as module `//`; no such line today | I (read) | skip lines starting `//` |
| pre-183 | note | `changelog.md` `### What a host must do` | the six bullets hold against the code: duplicate key and > 1024 entries → Unmappable (`plan.go:218-223`, `snapshot.go:47-54`), `Build` after `Close` errors (`plan.go:500-501`), `Verdict.Row`/`Endpoint.Row` exist, refusals per decisions 95/100/106 | I (read) | — |
