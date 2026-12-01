# Phase 1 fix wave: the loader and the generator

Brief `notes/briefs/2026-12-01-p1-fix-loader.md`. Branch `p1-loader` from `36500ad`, local only. Implementer: Opus.

**State: every item done; the branch is red until the rows gain 10 lines (bound-53, below).** With those lines
(checked in a scratch copy of the tree): `go test ./internal/... .` and `GOARCH=386 go test ./internal/...` pass,
`make generate` changes only what bound-53 and bound-54 emit. `golangci-lint run ./...`: 0 issues. In the branch as it
is, `TestGenerateRepository`, `TestRun` (`internal/gen/cmd`) and `TestGeneratedRowsAreCurrent` fail on the refusal,
and `rows_gen.go` is not regenerated (it cannot be without the lines).

## Per item

"Bites" means the test was run against the pre-fix source (`git show HEAD:<file>` swapped in) and failed.

| Item | Commit | Test | Bites |
| --- | --- | --- | --- |
| load-51 strict feature keys | `74c33e3` | `TestParseRefuses/feature_key` | yes |
| load-52 int64/uint64 in the three switches | `74c33e3` | `TestParseWideIntegers` (const, attribute enum, command enum, 5e9 and 2^64-1); runs in CI's 386 step | yes: amd64 the three uint64 cases, 386 all six |
| bound-53 refuse an unheld bound | `1cb9327` (+ `03201c6` gofumpt) | `TestUnheld` (`bounds_internal_test.go`), `TestGenerateUnheldBound` | yes (Switch, Soil, Illuminance, CO2 sides; exponent 256; fractional base; the generator case) |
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
- **bound-54**: the holds are recorded per attribute while the patch is assigned and written after every
  assignment (after the options materializer, before the patch fixer), in `declare` and `apply`, as
  `if p.X != nil { p.X = new(atMost(b, atLeast(b, *p.X, …))) }`. A hold applies once per attribute.

## Emitted-form changes

- `rows_gen.go` (bound-54): the 16 inline holds become plain assignments (`new(clamp[…](v, …))`, `new(conv[…](v))`)
  plus 14 hold blocks after the patch's assignments (the two ColorTemperatureMireds mappings of a row share one).
- `rows_gen.go` (bound-53, from the row lines below): `Min:`/`Max:` on the 10 concentration `MeasuredValue`
  values.
- `docs/rows.md` table (doc-60): the caveats in the Verdict column of the rows that have them (committed,
  regenerated in `ea2501b`). No row uses `options` in a `when`.

## Rows that need a line (bound-53)

Each concentration `MeasuredValue` maps a float32 with go-fabric's constraint `minMeasuredValue to
maxMeasuredValue`, which the generated code does not hold. `rows/sensor.yaml`, after the `from: state` of the
`- attribute: MeasuredValue` at:

| Row | Cluster | `from: state` line |
| --- | --- | --- |
| `sensor/carbon_dioxide` | CarbonDioxideConcentrationMeasurement | 112 |
| `sensor/carbon_monoxide` | CarbonMonoxideConcentrationMeasurement | 135 |
| `sensor/pm1` | Pm1ConcentrationMeasurement | 156 |
| `sensor/pm25` | Pm25ConcentrationMeasurement | 177 |
| `sensor/pm10` | Pm10ConcentrationMeasurement | 198 |
| `sensor/volatile_organic_compounds` | TotalVolatileOrganicCompoundsConcentrationMeasurement | 220 |
| `sensor/volatile_organic_compounds_parts` | TotalVolatileOrganicCompoundsConcentrationMeasurement | 242 |
| `sensor/nitrogen_dioxide` | NitrogenDioxideConcentrationMeasurement | 265 |
| `sensor/ozone` | OzoneConcentrationMeasurement | 288 |
| `sensor/radon` | RadonConcentrationMeasurement | 310 |

The line: `min: <lo>` and `max: <hi>` at the same indentation. Verified with the float32 range
(`min: -3.4028234663852886e+38`, `max: 3.4028234663852886e+38`): it states no reference fact and holds nothing
beyond the type, which is what the table does today (MinMeasuredValue and MaxMeasuredValue are not set by these
rows, so go-fabric's bound is inert). A tighter value (a concentration is not negative) is a reference statement:
Fable's to give. No other row of today's table trips the rule (SoilMoisture states 0..100, Switch CurrentPosition
is a const, Illuminance states 0..65534).

## Left out

- Unmappable rows without cites (load-55's second half): phase 3, per the brief.
- A runtime hold for float references (G's optional alternative to the row lines): `atLeast`/`atMost` are integer
  only and live in the root package (`value.go`), the coordinator's.
- The min > max case of bound-54 (phase 2 X1, per G).
- No full gate, no fuzz (per the brief); `FuzzParse` seeds still parse or refuse as before.

## Questions

1. The 10 row lines: the float32 range (mechanical) or a reference bound from Fable?
2. Platform check: is go-ha-catalog's icon table an acceptable source for the non-MQTT domains (`automation`,
   `script`, `media_player`), or should the catalog gain a domain list?
