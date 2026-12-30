# Security audit profile

What a security audit of this library starts from. It is the input of the
owner's `security-audit` method, which several repositories share and which is
kept outside this one. The page describes structure, assumptions and decisions.
It never names an open finding.
Report a vulnerability as [SECURITY.md](../../SECURITY.md) says; its scope and
the README's "Security" section are not repeated here.

go-hamapping is a library between two sides: Home Assistant's entities and the
clusters of a go-fabric bridge. "Entry points" are the functions that take data
of either side, through a consumer (go-ha2fabric).

## What is worth protecting

1. **Commands to Home Assistant.** A controller's command must become exactly the
   action it names, on the entity it names: locks, covers, heating, alarm.
2. **Truth of the state** a controller reads and automates on.
3. **Availability of the bridge process.**

## Attackers

| Attacker | Has | In scope |
| --- | --- | --- |
| Commissioned controller | writes and commands go-fabric's access control admits | yes for values and commands outside the constraint; what its access rights allow is accepted |
| Whoever shapes an entity in Home Assistant | names, attributes, option lists, states | yes, the reference attacker for crashes, resource use and wrong values |
| The consuming bridge | options, host ports | no, but a trap in the interface is a result |

## Entry points

| Entry point | Default | Protection | Code |
| --- | --- | --- | --- |
| Entity description | on | bounded lists, eligibility check, quoted text in reasons | `Map` in `plan.go`, `snapshot.go` |
| State updates | on | conversion and clamping to the attribute's constraint | `Apply` in `binding.go`, `value.go`, `measure.go` |
| Commands and writes of a controller | on | typed arguments, refused without a handler or after `Close` | `binding.go`, `rowports.go`, `ports.go`, `events.go`, `thermostat.go` |
| Mapping rows | compiled in | generator refuses a row without a source | `rows/*.yaml`, `rows_gen.go`, `internal/rowfile/`, `internal/gen/` |

## Outbound connections

None.

## Expected from libraries

| Module | Expectation |
| --- | --- |
| go-fabric | access control, constraint and type checks of an interaction happen before a handler runs |
| go-ha-catalog | embedded tables, no input at run time |
| go-hamqtt | types only, no connection of its own |

## Expected by consumers

- No entity description or state makes the process panic or hang.
- A controller's value outside the constraint never reaches Home Assistant.
- A command reaches the consumer once, with the entity it was sent to.

## Checks that already run

| Check | Covers | Does not cover |
| --- | --- | --- |
| Fuzzing in CI (`make fuzz-smoke`) | state and command paths, the row loader | |
| `hostile_test.go`, `bounds_test.go` | oversized and malformed descriptions, constraint limits | |
| gosec through golangci-lint, CodeQL (Go and actions), govulncheck, licences, secrets | data flow, advisories | meaning of a row |
| Citation check (`make cite`) | every row cites its source | whether the row is right |
| Coverage floors, race detector, 32-bit tests | all packages | |

## Accepted by decision

| Decision | Where it is recorded |
| --- | --- |
| Callbacks run on go-fabric's goroutine; a slow one holds it | README, "Security" |
| Text of a peer appears quoted in reasons and errors | README, "Security" |

## Slices

The topic letters are those of the method's catalogue: B authorization, E
parsers, F injection, J concurrency, K supply chain.

| # | Slice | Files | Topics | Last audit |
| --- | --- | --- | --- | --- |
| 1 | Run time: descriptions, states, commands | root package without `rows_gen.go`, rows of locks, covers, valves, climate, fans and switches in `rows/` | B, E, F, J | 2026-12-30, `2225df4` |
| 2 | Delivery and generator | `.github/`, `Makefile`, `script/`, `internal/` | K | 2026-12-30, `2225df4` |
