# Phase 1 fix wave: the loader and the generator

Brief `notes/briefs/2026-12-01-p1-fix-loader.md`. Branch `p1-loader` from `36500ad`, local only. Implementer: Opus.

**State: every item done, the branch is green.** HEAD `59addb8`: `go test ./internal/... .` and
`GOARCH=386 go test ./internal/...` pass (`TestGenerateRepository`, `TestRun`, `TestGeneratedRowsAreCurrent`
included), `make generate` is committed and changes only what bound-54 emits, `golangci-lint run ./...` 0 issues.
No row edited.

## Per item

"Bites" means the test was run against the pre-fix source (`git show HEAD:<file>` swapped in) and failed.

| Item | Commit | Test | Bites |
| --- | --- | --- | --- |
| load-51 strict feature keys | `74c33e3` | `TestParseRefuses/feature_key` | yes |
| load-52 int64/uint64 in the three switches | `74c33e3` | `TestParseWideIntegers` (const, attribute enum, command enum, 5e9 and 2^64-1); runs in CI's 386 step | yes: amd64 the three uint64 cases, 386 all six |
| bound-53 refuse an unheld bound | `1cb9327` (+ `03201c6` gofumpt), refined in `59addb8` | `TestUnheld` (`bounds_internal_test.go`), `TestGenerateUnheldBound`, `TestGenerateRepository` (today's table generates) | yes: against pre-53 the refusal cases (peer mapped, no min and max, max only); against `1cb9327`'s rule the vacuous cases (no peer given, min only, Switch and CO2 without peers) and the repository |
| bound-54 holds after the patch | `08505fe` | `TestGenerateHoldsAfterPatch` | yes |
| gen-10 part guard in the generator | `c2c4379` | `TestGeneratePartConstant` (initial from, attribute, command on an unchecked `File`) | yes |
| load-55 unmappable extras | `f72c1e8` | `TestParseRefuses/unmappable_{parts,caveats,ride_m}` | yes |
| load-56 initial `state_in`, literal `when` | `f72c1e8` | `TestParseRefuses/{initial_state_in,literal_when}` | yes |
| load-58 non-finite numbers | `f72c1e8` | `TestParseRefuses/{offset NaN, scale Inf, add -Inf, min NaN, max Inf, units offset/scale/add, const NaN}` | yes |
| load-59 `extra.` key, platform, `unique` comment | `f72c1e8` | `TestParseRefuses/{per,times}_empty_key`, `/platform`; `TestLoad` (switch in `light.yaml`) | yes |
| gen-57 identifiers and methods | `3275465` | `TestParseRefuses/{method_case,command_method,command_method_words}`, `TestGenerateRefuses/{const_name,event_literal_name}` | yes (the generator accepted both at HEAD: `format.Source` passes `X + 0*Y`) |
| doc-60 table | `ea2501b` | `TestTableAndSplice` (options, caveat, `a\|b/r`) | yes |
| gen-62 both outputs first | `9a4f747` | `TestRun` (a page without markers writes no `rows_gen.go`) | yes |

Docs: `fffbabb` (`docs/rows.md` "The loader" paragraph: the refusals, the bound rule, the holds; a sentence on the
table's Predicate and Verdict columns). Changelog: `015c422`, one bullet under `[Unreleased]` "Changed".

## Choices

- **load-56**: no row has a `literal` initial with `when` (checked over every `rows/*.yaml`), so refused, not honoured.
- **load-58**: `const` (a float) refused when not finite as well, the same class; `absent` uses the shared `finite`.
- **load-59 catalog platform**: `automation`, `script` and `media_player` are rows of today's table but not MQTT
  platforms (`hacatalog.Platform.Valid`). Accepted: an MQTT platform, or a domain of go-ha-catalog's icon table
  (`LoadIcons`, keyed by Home Assistant domain). The equality with the file name is checked in `Load` (Parse has no
  name).
- **gen-57**: the identifier check sits in the generator's `literal` (the one place a string becomes `<alias>.<name>`;
  const, enum, otherwise and event data all pass through it), with `go/token.IsIdentifier`. Methods (command and
  `options.method`) must be lower snake case in the loader (`[a-z][a-z0-9]*(_[a-z0-9]+)*`).
- **gen-10**: the generator mirrors the loader's whole part rule (no attributes, commands, events, options, ports;
  initial const or literal), not only attributes and initial.
- **doc-60**: a caveat is written into the Verdict cell as `; partial where <predicate>: <reason>` (`any` for an empty
  `when`); the id cell goes through `cell()`.
- **bound-53**: `unheld` names the side(s) per attribute; a row needs `min` for an unheld lower side and `max` for an
  unheld upper side, both for parts or `Constraint.Value`; a `const` or an `enum` mapping is exempt. Every bound of a
  float counts as unheld (the generated code clamps no float to go-fabric's constraint at all, numbers included).
  `intBounds` and `refBounds` ignore a top-level Min/Max beside `Parts` (go-fabric's `satisfiesInt` reads the parts
  only); no change in today's output (illuminance's range was already the width). `evalBound`'s power: exponent up
  to 256 and an integer base only, as go-fabric's `exactOp`.
- **bound-53, vacuous references** (coordinator's decision, replacing the row lines): a bound that names an
  attribute the cluster never gives a value (no `attributes` mapping, no `initial`; unset or `start_null`) holds
  vacuously — go-fabric v0.31.0 cannot evaluate a bound whose peer is unresolved, null or no number
  (`cluster/spec/write.go:657-685`, `boundExact`) and lets a bound it cannot evaluate hold (`:604-609`). A plain or
  dotted `Ref` and every reference inside an `Expr` count (one ungiven peer makes the expression unevaluable). Cited
  in `bounds.go` (`unheld`) and `docs/rows.md`. The refusal stays for a reference whose peer the row sets and for
  the non-reference cases. Today's table needs no line: the concentration peers and Switch's `NumberOfPositions`
  are not given by their rows. Not checked here: whether go-fabric's device kit gives such a peer a non-null default
  value of its own (the rule takes the row's view only).
- **load-59 platform source** accepted by the coordinator; `catalogPlatform`'s comment cites go-ha-catalog
  `gen_vocab.go:11-46,54`, `hacatalog.go:317-323` and `data/icons.json:32,542,787` @v0.5.0.
- **bound-54**: the holds are recorded per attribute while the patch is assigned and written after every
  assignment (after the options materializer, before the patch fixer), in `declare` and `apply`, as
  `if p.X != nil { p.X = new(atMost(b, atLeast(b, *p.X, …))) }`. A hold applies once per attribute.

## Emitted-form changes

- `rows_gen.go` (bound-54): the 16 inline holds become plain assignments (`new(clamp[…](v, …))`, `new(conv[…](v))`)
  plus 14 hold blocks after the patch's assignments (the two ColorTemperatureMireds mappings of a row share one).
- `docs/rows.md` table (doc-60): the caveats in the Verdict column of the rows that have them (committed,
  regenerated in `ea2501b`). No row uses `options` in a `when`.

## Left out

- Unmappable rows without cites (load-55's second half): phase 3, per the brief.
- A runtime hold for float references (G's optional alternative): `atLeast`/`atMost` are integer
  only and live in the root package (`value.go`), the coordinator's.
- The min > max case of bound-54 (phase 2 X1, per G).
- No full gate, no fuzz (per the brief); `FuzzParse` seeds still parse or refuse as before.

## Questions

None open (both answered by the coordinator, recorded above).
