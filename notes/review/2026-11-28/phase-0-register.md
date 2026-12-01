# Phase 0 — the dispositions

Branch `review/p0` from `db67a3e`; the pull request is squashed, its single
commits stay retrievable through the pull request's reference. Sources:
`phase-0-evidence.md` (IDs 01–11), `threat-model.md` (IDs 20–39, published
whole with this pull request), `phase-0-verify.md` (verdicts, IDs 50+,
published with it), `decisions.md` rows 86–97. Decision 92 puts every
confirmed row into this pull request.

Commits of the wave: `d717de6` (lift, decision 86), `6c8b8d5` (fuzz targets,
`fuzz-smoke` over every package), coordinator `425ad71` (integers at every
width), `1e99243` (clamp to what go-fabric accepts; conditions hoisted),
`1d1bcb2` (description snapshot at `Map`, undeliverable commands refused,
`Close`, quoting, labels), `297a8e8` (`changelog.md`), `16aee6d`
(`Options.Ports` doc), `03c6d63` (pre-merge read); implementer (`p0-impl`, cherry-picked) `2b0adea`
(briefs), `f1d7b01` (row loader), `d1c0f8e` (catalog test), `8d10cea`,
`694237b`, `73305b4`, `e09436d` (workflows, CODEOWNERS, Dependabot),
`75576ad`, `d53bf45`, `9a26c76`, `68dbad5`, `66b656d`, `264e33d`,
`615706f` (docs, notes, `SECURITY.md`).

Every guard below was shown red without its fix (bite proof), unless the
row says otherwise.

| ID | Disposition | Test or guard |
| --- | --- | --- |
| HM-P0-bound-07 (low, + state-20) | fixed `1e99243` (decision 94): the generator reads each integer attribute's width, nullability and numeric constraint from go-fabric's definition (`internal/gen/bounds.go`) and emits `clamp[T](v, lo, hi)`; a bound naming another attribute is read at run time (`atLeast`/`atMost`, the patch's value or the server's), and the thermostat's setpoints are held to their limits before `Set` (`setpointsWithinLimits`) — both added after `fuzz-smoke` on the pull request found a setpoint above `max_temp` and a local run a colour temperature below the lamp's minimum | `FuzzApply` corpus `43ff…`, `bddc…` (red at `931d78c`), `1e2c…` (colour temperature); `TestApplyClampsToTheConstraint` (−400 °C, 1000 °C, ±1e300, 1e19); `TestApplyKeepsSetpointsWithinTheirLimits` (red without the fixer); `TestIntBounds` |
| HM-P0-state-05 (low, + state-24) | fixed `425ad71`: `toInt` refuses non-finite, non-integral and out-of-int64 values; an exact integer of any width reads as itself | `FuzzScalars` seeds (red at `931d78c`); `TestToIntRefusesWhatItCannotHold`; CI `GOARCH=386` step |
| HM-P0-gen-50 (low) | fixed `425ad71`: `literal` takes `int64`/`uint64` with range checks; `8d10cea` adds the `GOARCH=386` step | `TestLiteralIntegerWidths` (also under `GOARCH=386`); the CI step |
| HM-P0-bound-20 (low) | fixed `1d1bcb2` (decision 93): the description is copied at `Map`, a list of more than 1 024 entries makes the entity unmappable, each condition is decided once per binding; `1e99243` hoists the generated conditions into package variables (no literal per call) | `TestApplyCostIsIndependentOfListLength` (bytes per `Apply`, 1 024 vs 3 flags: 108 280 vs 1 304 without the fix); `TestMapRefuses` |
| HM-P0-cmd-20 (low) | fixed `1d1bcb2` (decision 95): `emit` reports delivery; a handler answers `INVALID_COMMAND`, the write veto `CONSTRAINT_ERROR`, `LockInvoke` an error when a command was meant and could not be handed on. A write whose condition does not hold stays a success: the change hook delivers it (the thermostat's setpoint range) | `TestUndeliverableWriteIsRefused` (`SystemMode` EmergencyHeat); `TestUndeliverableCommandIsRefused`; `TestLockInvokeReportsAnUndeliveredCommand` |
| HM-P0-data-20 (low) | fixed `1d1bcb2`: key, `device_class` and platform are Go-quoted in reasons and in `BuildError`; `66b656d` documents that reasons carry peer text | `TestMapRefuses` (no raw control character in any reason); `TestBuildError*` |
| HM-P0-load-20 (low) | fixed `f1d7b01`: a second YAML document refuses the file; a `.yml` file in the rows directory is refused by name | `FuzzParse` seeds; `TestParseRefuses`, `TestLoad` cases |
| HM-P0-sup-20 (low) | fixed 2026-12-01 after #56/#57 merged (decision 96, owner approved the exact call): the full `PUT …/branches/main/protection` of `phase-0-verify.md` §5 | GET 2026-12-01: `strict: true`; 9 checks, each `app_id: 15368`: `build`, `lint`, `test (ubuntu-latest)`, `test (macos-latest)`, `test (windows-latest)`, `codeql (go)`, `security (vuln + licenses + secrets)`, `coverage`, `fuzz-smoke`; `enforce_admins` on; conversation resolution on; force push and deletion off |
| HM-P0-sup-21 (low) | fixed `694237b`: `tags: ['v*']`, `permissions: {}` with `contents: write` on the release job only, `cancel-in-progress: false`, timeouts, release only from a commit on `main`, notes from `changelog.md` by `gh release create` | workflow review |
| HM-P0-sup-22 (low) | fixed 2026-12-01 (decision 96): `selected-actions` PUT without `softprops/action-gh-release@*` | GET 2026-12-01: `github_owned_allowed: true`, `verified_allowed: false`, `patterns_allowed: ["dependabot/fetch-metadata@*"]` |
| HM-P0-state-06 (note, + state-23) | fixed `425ad71`: the `json.Number` branch checks finiteness | `FuzzScalars` seeds; `TestToIntRefusesWhatItCannotHold` |
| HM-P0-state-21 (note) | fixed `1d1bcb2` with bound-20: `Apply`, the options and the handlers read one snapshot | `TestDescriptionIsReadAtMap` (reorder after `Map`, `CurrentMode` unchanged; the command carries the consumer's entity) |
| HM-P0-state-22 (note) | fixed `1d1bcb2`: a second entity with a mapped key is unmappable ("duplicate key") | `TestMapRefuses` |
| HM-P0-data-21 (note) | fixed `1d1bcb2`: `cut` replaces invalid UTF-8 and drops C0/C1 controls; an option with nothing printable is labelled by its position | `FuzzCut` |
| HM-P0-test-01 (note) | fixed `68dbad5`: the lesson row and the phase-0 row say CRLF | — (notes) |
| HM-P0-sup-02 (note) | closed: Go 1.27.4 | `make vuln` in CI |
| HM-P0-test-03 (note) | closed: `-race -count=50` over the 56 timing tests green (1 349 s, no race, no failure) | the stress run |
| HM-P0-test-04 (note) | carried to phase 3: a floor for `script/coverfloor` or its exclusion | `make cover-check` |
| HM-P0-api-08 (note) | carried to phase 3 (API pass) | — |
| HM-P0-doc-10 (note) | fixed `d53bf45` | — |
| HM-P0-doc-11 (note) | fixed `9a26c76` | — |
| HM-P0-bound-21 (note) | fixed `75576ad`, `16aee6d`: `WebRTCSessionBounds` and `Options.Ports` say the default is unbounded | — (doc) |
| HM-P0-cmd-21 (note) | fixed `264e33d` (decision 97): README and `docs/by_design.md` | — (doc) |
| HM-P0-conc-20 (note) | fixed `1d1bcb2`: `Close` clears `OnChange` and `OnDiscard` | `TestCloseDropsTheCallbacks` |
| HM-P0-err-20 (note) | fixed `d1c0f8e`: both catalog tables load non-empty | `TestCatalogTablesLoad` (not bite-proven: the tables load) |
| HM-P0-sup-23 (note) | fixed `73305b4`: timeouts, `go-version-file`, concurrency per event, CodeQL `cache: false`, `persist-credentials: false`, one checkout pin | workflow review |
| HM-P0-sup-24 (note) | fixed `e09436d` (`CODEOWNERS`, no Dependabot `reviewers`); the required pull request came with the PUT of sup-20 | GET 2026-12-01: `required_pull_request_reviews`: `required_approving_review_count: 0`, `dismiss_stale_reviews: true`, `require_code_owner_reviews: false` |
| HM-P0-doc-20 (note) | fixed `66b656d`: `SECURITY.md`, README "Security" | — (doc) |
| HM-P0-state-09 | struck (verifier) | — |
| HM-P0-state-20, -23, -24 | merged into bound-07, state-06, state-05 | — |

## Carried

- The change hooks (a write delivered after the fact) cannot refuse; a
  failed `emit` there stays silent. Phase 2 X2 with `fabrictest`.
- test-04, api-08: phase 3.

## Pre-merge read

`phase-0-premerge.md` (Opus, IDs pre-60 to pre-71: 0 high, 1 medium, 3
low, 8 notes), dispositions at its end: pre-61, -62, -63 and -68 fixed in
`03c6d63`; pre-60 accepted (the held files are published with this pull
request); pre-69 to the lift wave (go-ha2fabric sets `OnChange` before
`Build`); pre-70 to phase 2 X2; the rest accepted with a reason.

## After the merge

#56 merged as `fdcabae` with `fuzz-smoke` red: the check was not required
yet, so auto-merge did not wait for it. The crasher (a thermostat target
above `max_temp`) and one found locally (a colour temperature below the
lamp's minimum) were fixed in #57 (`73ca8e5`, all checks green before
auto-merge was enabled). `fuzz-smoke` is required since the PUT above.
