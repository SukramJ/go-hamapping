# Brief: go-hamapping phase-3 fix wave — common part (implementers I1, I2; Opus)

Base: branch `review/p3` at the commit that adds this brief. Each implementer works in its own worktree and branch
(below). Local only: commits on your branch, no push, no PR, never `git stash` (a scratch copy for bite proofs).

Read first: `CLAUDE.md` (token rules), `notes/review/2026-11-28/decisions.md` rows 109–116, the verifier's register
`/home/markus/Dokumente/GitHub/go-hamapping-review/held/phase-3-verify.md` (git-excluded; §1 has the measured lines and
the re-point checks, §5 the final register = the work list with the path sets I1/I2/coordinator), and for each item the
finding row in `notes/review/2026-11-28/phase-3-{A,D,C}.md`. Do not re-survey the tree.

Path sets are disjoint (verifier §5 "Path sets"); a line outside your set that an item needs goes into your report
as a request to the coordinator, not into a commit. Neither implementer hand-edits `rows_gen.go` or the table of
`docs/rows.md`: run `make generate` locally to test, and commit the regenerated files in a **separate last commit
titled `regen`** (the coordinator drops it and regenerates once after both merges).

Pins: go-fabric v0.31.0 `/home/markus/go/pkg/mod/thingfabric.dev/go-fabric@v0.31.0` (tags of older versions via
`git -C /home/markus/Dokumente/GitHub/go-fabric show <tag>:<path>`); go-hamqtt v0.42.0 and go-ha-catalog v0.5.0 under
`/home/markus/go/pkg/mod/sukramj.dev/`; core 2026.11.3 export `/tmp/claude-1000/-home-markus-Dokumente-GitHub/cd548365-dbf2-4ad1-92b1-a977ed377c85/scratchpad/core/homeassistant` (archive SHA-256 94b1beb1…1911);
matter.js @862ad75f, home-assistant-matter-hub @664575a, connectedhomeip @6170af84 (decision 109): sibling clones under
`/home/markus/Dokumente/GitHub/`, read only with `git -C <dir> show <pin>:<path>`.
Re-point inputs (unit C's tools): `/tmp/claude-1000/-home-markus-Dokumente-GitHub/cd548365-dbf2-4ad1-92b1-a977ed377c85/scratchpad/p3-C/` (`repoint-map.json`, `repoint-read.tsv`, `citeinv/`, `inv.jsonl`).
The map is applied **by (file, line, span), never by string replace** (verifier §1 task 4, points 1–5): 45 of 111 live
`old` strings are normalised; `"new":"read"` entries take their lines from `repoint-read.tsv`; the 73
`md-table-gen` entries are regenerated, never edited; valve `rows/valve.yaml:18` is cite-100, not a re-point.

Rows and every comment citing a reference are reference statements (owner rule: Fable roles run on Opus): for every
changed citation that is not a mechanical `same` re-point you read the reference lines yourself and record them in the
fact note of your report; a second Opus reader reads the finished text against your note afterwards.

Tools in /home/markus/go/bin (put it on PATH yourself, also in background shells). Run the tests you touch and
`go test ./...` once at the end, `golangci-lint run` once at the end, `gofumpt -l .` empty. No full gate, no fuzz
beyond a single target ≤ 60 s where an item names it.

Report: `notes/review/2026-11-28/phase-3-fix-<I1|I2>.md` — per item: ID, commit, what changed, the guard and its bite
proof (mutation → red), the fact note (reference path:line @pin → statement, one line each) where cites changed,
anything left out or decided differently, requests to the coordinator. Back to the coordinator in ≤ 20 lines.
