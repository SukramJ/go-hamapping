# Brief: go-hamapping review, phase 0, evidence and fuzz (Opus)

Worktree: /home/markus/Dokumente/GitHub/go-hamapping-p0-fuzz, branch p0-fuzz (from review/p0 at d717de6, the lift). Work and commit ONLY there. No push, no PR, no sub-agents.

Read first (slices, not whole trees): ../go-hamapping-review/notes/review/2026-11-28/README.md (sections "Pins and baseline", "Facts the cut rests on", "Phases" row 0, "Finding IDs", "Method per phase"), decisions.md (rows 6, 7, 86-90, "Lessons carried in"), CLAUDE.md of the repo (Rules, Token use). Model for the report shape: ../go-hamqtt-review/notes/review/2026-11-28/phase-0-evidence.md (read its head and one finding only).

## Rules
- You do NOT run `make ci`, `make race`, `make lint`, golangci-lint or any repo-wide gate: the coordinator runs them. You may run `go test -run <X> -count=1 .` or `./internal/...` for the tests you add, `go vet ./...`, `~/go/bin/gofumpt -l <your files>` (pinned v0.12.0), and `go test -run '^$' -fuzz <Target> -fuzztime 60s <pkg>` per target.
- Every test helper you add is prefixed `fz` (root package is shared by many authors).
- A new package directory needs its entry in internal/arch's allow-list (arch_test.go); prefer fuzz tests in existing packages.
- `rows_gen.go` and docs/rows.md are generated, never edited.
- No fact about Matter or Home Assistant goes into code comments; fuzz property comments state what the code must do.
- `.gitattributes` is `* text=auto eol=lf`; seed corpora under testdata/fuzz/ are fine.

## Task 1: standing fuzz targets (commit 1, "test(fuzz): …")
Properties (README.md phase 0 row): `lookupState`/`path` (value.go:37,:59) never panic on arbitrary nested maps/slices/scalars; `toFloat`/`toInt`/`toText` and the generic `conv` (value.go) never panic, never return a silently wrapped integer (an out-of-range value is refused, not wrapped), never NaN/Inf as ok; `convert`/`convertIn` finite in → finite or refused out; `render` (binding.go:331, with setPath/derive): a controller value into a payload is valid JSON (or refused), no key injection from a value into an object key; `Apply` over arbitrary `model.State` for EVERY row (iterate the generated rows table; build a Plan via Map + Build against go-fabric's fabrictest or the existing test helpers — read roundtrip_test.go for how): no panic, no error other than the documented ones; `Map` over arbitrary descriptions (device class, unit, state class, options, Extra, supported_features): no panic, a Verdict per entity. Then the Makefile `fuzz-smoke` target over EVERY package with a Fuzz target (model: go-mqtt's Makefile `fuzz-smoke`, ../go-mqtt-review/Makefile; keep the CI call `make fuzz-smoke` working, ci.yml:121 sets the fuzz time / executions — read it and keep that knob). Run each target locally ≥60 s. A crasher: keep its input as a regression seed under testdata/fuzz, write it up as a finding, do NOT fix the production code (the fix wave does).

## Task 2: evidence (commit 2, "notes(review): phase-0 evidence")
Write notes/review/2026-11-28/phase-0-evidence.md, IDs HM-P0-<theme>-01..19 (themes in README "Finding IDs"), each: severity (high/medium/low/note), file:line at d717de6, claim, measured vs inferred, proposed fix. Content:
a) The two failed CI runs: `gh run view 40155027229 -R SukramJ/go-hamapping --log-failed > file` and 43194010124 likewise; fetch once to a file under /tmp/claude-1000/-home-markus-Dokumente-GitHub/8386bab7-32b7-4ab5-9009-814391741b54/scratchpad/evidence/, grep. Cause of each; is the Windows one a test of the "reads state after starting the racing goroutine" class?
b) Timing-dependent tests: list every test that uses time.Sleep, deadlines, goroutines, channels with timeouts (grep), with file:line; per test: the class of flake risk. Give the coordinator an exact `go test -race -count=50 -run '<regex>' .` command over them (do not run -count=50 yourself).
c) Coverage: the coordinator's profile is at /tmp/claude-1000/-home-markus-Dokumente-GitHub/8386bab7-32b7-4ab5-9009-814391741b54/scratchpad/gates/cover.out (written when the gates finish; if absent, skip c and say so). Statement-weighted per-package coverage vs script/coverfloor/floors.txt, the 10 least-covered production functions of the runtime.
d) The consumer: `git -C ../go-ha2fabric archive origin/main | tar -x -C <scratch>/ha2fabric` (fetch first is NOT allowed — read origin/main as is). Every call site of this module in non-test files, file:line, and which exported identifiers nobody calls.
e) Anything the fuzzing found.
Security-relevant findings still open (an exploitable peer input: panic, unbounded allocation, injection into a payload) go to ../go-hamapping-review/held/phase-0-evidence-held.md (untracked, same ID space) and only by ID + "held" in the committed file.

## Report back (short)
Commits (SHA, subject), targets with exec counts, findings table (ID, severity, one line), the -count=50 command, anything you could not do.
