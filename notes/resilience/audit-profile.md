# Resilience profile

What a resilience audit of this module starts from. It is the input of the
owner's `resilience-audit` method, which several repositories share and which
is kept outside this one. The page describes structure, promises and
decisions. It never names an open finding.

go-hamapping is a library and has no process. It turns Home Assistant devices
into Matter endpoints: `Map` gives a `Plan`, `Build` its devices, `Apply`
brings states in, `OnChange` hands commands out. go-ha2fabric is its host. The
profiles of go-fabric and go-hamqtt (`notes/resilience/audit-profile.md` in
each) cover the node's store and the entity model; this page does not repeat
it. "State" here is what the module asks the host to keep, and "events" are
what it promises the host to survive. "Not stated" means that neither the
documentation nor the code answers the question. Read at v0.21.0 plus one
documentation commit.

## What a user would lose

The module stores nothing. But it chooses the key under which go-fabric numbers
each endpoint. If that key changes, the bridge stays paired and the controllers
see new devices: names, rooms and automations of the old ones are gone. If only
the row changes, the device stays and its type or functions change.

## State

| State | Where it is kept | Written when | Can it be recreated | Version mark | Code |
| --- | --- | --- | --- | --- | --- |
| Stable key of an endpoint: device UID, `/`, and the identity of `Options.StableKey` or else the entity's key; a part adds `#` and its number | go-fabric's store in the host: endpoint number, UniqueID, label, versions and nonvolatile values hang on it | when the host serves the built device | yes, from the same device UID and identity | none | `StableKey`, `stableKey`, `parts` in `plan.go` |
| Identity of an entity that survives a new entity id | the host, or its source; go-ha2fabric takes the registry entry id | by the host | no; without it the entity id counts | none | `Options.StableKey` in `options.go` |
| The mapping table | the module itself | at each release | yes | release tag; row ids | `rows/`, `rows_gen.go` |
| Copy of each description, last event values, last 8 refusals | memory, in the plan | at `Map`, `Apply` and a command | by the next states; the first value after that is no event | none | `snapshot.go`, `events.go`, `diagnostics.go` |

What a change does to a bridge that is already paired:

| Change | Stable key, endpoint number | What a controller sees |
| --- | --- | --- |
| The device UID or the identity changes, or the host starts to pass `Options.StableKey` | new | a new device; the old one stays in the store until the host calls `Aggregator.Forget` |
| The entity id changes | the same with `Options.StableKey`, new without | nothing, or a new device |
| A release or a changed description picks another row | the same | another device type, other clusters |
| An entity with a smaller stable key comes, or the smallest one goes | the same | a battery moves to another endpoint of the device |
| The options of a `select` change their order | the same | the mode numbers mean other options |

## Supported upgrades

The module is v0.x: only the latest release gets fixes, and a minor release may
break the API. Each such release lists "What a host must do".

| From | To | Way back | Where it is promised |
| --- | --- | --- | --- |
| 0.1.0 | 0.2.0 and later: a host that starts to pass `Options.StableKey` gets new endpoint numbers once; without it the key stays as in 0.1.0 | not stated | `changelog.md`, 0.2.0 |
| before 0.6.0 | paired bridges show a serial number where there was none | not stated | `changelog.md`, 0.6.0 |
| before 0.9.0 | a battery can move once to another endpoint; covers change their features once | not stated | `changelog.md`, 0.9.0 |
| before 0.11.0 | air quality endpoints change their features once | not stated | `changelog.md`, 0.11.0 |
| before 0.13.0 | product name from the model; product label and ids are no longer served | not stated | `changelog.md`, 0.13.0 |
| 0.13.0 | 0.13.1: a tilt without a position is unknown again after a new plan | not stated | `changelog.md`, 0.13.1 |
| before 0.20.0 | a binary sensor with an unknown state is unreachable | not stated | `changelog.md`, 0.20.0 |
| before 0.21.0 | the host names the Matter version in its policies | not stated | `changelog.md`, 0.21.0 |

The form of the stable key is the same since 0.2.0. The store belongs to
go-fabric, so a way back also depends on its schema. The oldest version an
upgrade starts from is not stated.

## Decided by the owner

Decided on 2027-01-01. Where a table on this page says "not stated" on one of these
points, the documentation does not state it yet and this decision counts.

- **Upgrade:** from every release. Versions may be skipped. A step by hand is allowed
  where the documentation names it, for example a renamed option.
- **Way back:** only with a copy made before the update. An older release must not
  silently damage newer data. Ways back that are already documented stay valid.
- **Power cut, full disk, missing peer:** what was confirmed stays, files stay
  readable, and the service goes on without a person or a restart. A library
  must make this possible for its host.

## Dependencies

| Needs | If it is gone at start | If it goes while running | Code |
| --- | --- | --- | --- |
| Policies go-fabric accepts | `Map` returns an error | does not apply | `Map` |
| Descriptions from the host | a bad, double or too large one gives the verdict `Unmappable`, no error | a later change has no effect until the host maps again | `Map`, `snapshot.go` |
| Declarations go-fabric accepts | `Build` fails with `BuildError`; `Owner` names the entity to leave out; the plan is spent | does not apply | `Build` |
| States from Home Assistant | endpoints start without a value | `unavailable`: unreachable; `unknown`: no value or unreachable, by row | `Apply` |
| `OnChange` of the host | commands are refused | the same after `Close`; lines marked `change` answer success and reach no one | `deliver` |
| Host ports for a camera | the camera is unmappable | not stated | `ports.go` |

## Promises

| Event | What the documentation promises | Where |
| --- | --- | --- |
| The entity id changes | with `Options.StableKey` the endpoint stays | `options.go`, `changelog.md`, 0.2.0 |
| Entities come in another order | the same plan | `changelog.md`, 0.9.0 |
| A bad description | every entity gets a verdict; only bad policies are an error | comment of `Map` |
| One entity is refused at `Build` | nothing of the plan is served; the host maps the rest again | `BuildError`, `Build` |
| `Apply` before `Build` | `ErrNotBuilt` | `Apply` |
| `Close` inside a callback | allowed; final for the plan | `Close` |
| A callback that waits | it must be short: the next command of the endpoint waits for it | `OnChange`, `changelog.md`, 0.20.0 |
| An old press comes again after a reconnect | no second press | `events.go` |
| The same device types and features after an upgrade | not promised; a change is reviewed | `testdata/shape.txt` |

## Growth

| What grows with time or use | Limit | Code |
| --- | --- | --- |
| Entries of a list or map in a description | 1024 | `maxListEntries` |
| Modes of a select | 255 | `maxModes` |
| Refusals kept | 8 per entity | `maxRefusals` |
| Last event values | one per event of a row | `events.go` |
| WebRTC sessions of a camera | none, unless the host sets one | `WebRTCSessionBounds` |
| Entities of a plan, plans not closed | not stated; the host's | |

## Checks that already run

| Check | Covers | Does not cover |
| --- | --- | --- |
| `test` job: `TestStableKeySurvivesARename`, `TestStableKeyDefaultsToKey`, `TestExportedStableKeyIsMapsKey` | the form of the stable key, with and without an identity | a store with numbers of an older release |
| `test` job: `TestPlanIsInputOrderIndependent`, `TestPrimarySurvivesARename` | order of entities, a renamed primary | an entity that comes or goes |
| `test` job: `TestDescriptionIsReadAtMap`, `TestDescriptionMutatedAfterMap` | a description that changes later | mapping again on a running node |
| `test` job: `TestBuildErrorOwner`, `TestRefusedPlanServesNothing` | one refused entity | |
| `test` job: `TestPlanOrderingHolds`, `TestCloseInsideOnChange`, `TestBuildAfterCloseRefused`, `TestClosedPlanStaysClosed` | wrong order of calls, `Close` in a callback | a callback that waits for long |
| `test` job: `TestUnknownIsUnreachable`, `TestUnknownStaysReachable` | the state `unknown` | |
| `test` job: `TestExportedSurface` | a changed Go API is seen in review | changed rows, device types or clusters |
| `test` job: `TestServedShapeIsReviewed` | device types, clusters, features and commands of fixed entities | attributes and values |
| `fuzz-smoke` job | bad descriptions and states | long runs |
| `lint`, `security`, `coverage`, `build` jobs | generated rows, known vulnerabilities, licences | behaviour over time |

## Accepted by decision

| Limit | Where it is recorded |
| --- | --- |
| The mode of a select is the place of the option in the list | `docs/by_design.md` |
| A battery moves to another endpoint when an entity with a smaller key comes | `README.md`, "Upgrades and the way back" |
| A timed unlock or switch-on ends with the plan or the process; the timer is go-fabric's | `docs/by_design.md` |
| The first press of a new event entity, and presses after a clock set back, are lost | `docs/by_design.md` |
| An unknown state is null where Matter allows it; an unknown binary sensor is unreachable | `docs/by_design.md` |
| Serial number and product name come from the Home Assistant device | `docs/by_design.md` |

## Slices

The topic letters are those of the method's catalogue: A upgrade, D start and
stop, F long runs, G locks and callbacks, I notice and repair, K Matter.

| # | Slice (event, process) | Files | Catalogue topics | Last audit |
| --- | --- | --- | --- | --- |
| 1 | A paired bridge gets a release with other rows or keys, or its entities change; the host's process | `plan.go`, `options.go`, `snapshot.go`, `rows/`, `rows_gen.go` | A, I, K | 2027-01-01, on 190cb87 |
| 2 | States are missing, the host maps again or closes a plan, callbacks wait; the host's process | `plan.go`, `binding.go`, `events.go`, `ports.go`, `rowports.go`, `measure.go` | D, F, G | 2027-01-01, on 190cb87 |
