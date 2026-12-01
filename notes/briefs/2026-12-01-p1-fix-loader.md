# Brief: go-hamapping phase-1 fix wave — the loader and the generator (implementer, Opus)

Worktree `/home/markus/Dokumente/GitHub/go-hamapping-p1-loader`, branch `p1-loader` from `review/p1` (HEAD at
creation). Local only: commits on your branch, no push, no PR, never `git stash`. Paths: `internal/rowfile/`,
`internal/gen/` (not `conformance.go`, the coordinator's), `internal/gen/cmd/`, `docs/rows.md` prose about the
loader. Another implementer edits `rows/*.yaml`, `rows_*_test.go`, `options.go:115-155`; the coordinator the root
package. Do not touch those. If a new refusal would refuse a row of today's table, do not edit the row: list the row
and the line it needs in your report (the coordinator adds it at merge).

Read first: `CLAUDE.md` (token rules), `notes/review/2026-11-28/phase-1-G.md` (the findings, with probes),
`notes/review/2026-11-28/decisions.md` rows 100–101 (everything in phase 1). go-fabric v0.31.0 at
`/home/markus/go/pkg/mod/thingfabric.dev/go-fabric@v0.31.0` (`cluster/spec/bound_expr.go`, `write.go`, `model.go`).
G's probes are in `/tmp/claude-1000/-home-markus-Dokumente-GitHub/55ae82f4-7566-4476-9631-841e3b7f39fe/scratchpad/p1-G/repo`.

## Items (each with a `TestParseRefuses` or generator test case that fails before the fix)

1. **HM-P1-load-51** — strict keys in `Feature.UnmarshalYAML` (`rowfile.go:167-175`): {name, when} only.
2. **HM-P1-load-52** — `int64, uint64` in the three switches (`rowfile.go:714-741`); G's P3 cases as a test that
   also runs under `GOARCH=386` (CI's 386 step runs `go test ./...`).
3. **HM-P1-bound-53** — the generator refuses a mapped integer or float attribute whose go-fabric constraint the
   bound reader cannot express (Expr with a reference, dotted reference, maxOf/minOf, Parts, Constraint.Value,
   non-integer quotient, exponent 256, float with min/max refs) unless the row states `min`/`max` or a `const` for it;
   fix `bounds.go:152` (go-fabric's `maxExactExponent` is 256). Name in the report every row line today's table needs.
4. **HM-P1-bound-54** — reference holds (`atLeast`/`atMost`) emitted after every assignment of the patch (a second
   pass), so a peer set later in the same patch counts.
5. **HM-P1-gen-10** — a generator guard: a part cluster with `attributes`/`initial` from a non-constant is refused.
6. **HM-P1-load-55** — an unmappable row with `parts`, `caveats` or `ride_measurement` is refused (cites of
   unmappable rows: phase 3, leave).
7. **HM-P1-load-56** — `state_in` on `initial` refused; `when` on a `literal` initial honoured (wrap in `b.match`) or
   refused — choose honoured if the table uses it, else refused.
8. **HM-P1-load-58** — NaN and ±Inf refused in `offset`, `scale`, `add`, `min`, `max`, `units`, `Linear`.
9. **HM-P1-load-59** — `per`/`times` need a key after `extra.`; `platform` equals the file's base name and is a catalog
   platform; `unique`'s comment fixed.
10. **HM-P1-gen-57** — `ident()` on string `const`/`literal`/`otherwise`/event `literal` values and on every command
    `method` (lower snake case, as `MethodConst` expects).
11. **HM-P1-doc-60** — the docs table: a `when`'s `options` and the caveats described; the `platform/id` cell escaped.
12. **HM-P1-gen-62** — `internal/gen/cmd` computes both outputs, then writes both.

Mechanics: `make generate` must leave `rows_gen.go` byte-identical except where an item changes the emitted form
(say which). Run `go test ./internal/... .` and `GOARCH=386 go test ./internal/...`, `golangci-lint run` once at the
end (`/home/markus/go/bin` on PATH). No full gate, no fuzz. A `changelog.md` line only for user-visible changes
(loader refusals are developer-facing: one bullet under `[Unreleased]` "Changed").

## Report

`notes/review/2026-11-28/phase-1-fix-loader.md`: per item the commit, the test and its bite (fails without the fix),
emitted-form changes, rows that need a line, left out, questions. Back to the coordinator in ≤ 15 lines.
