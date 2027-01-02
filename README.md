# go-hamapping

[![ci](https://github.com/SukramJ/go-hamapping/actions/workflows/ci.yml/badge.svg)](https://github.com/SukramJ/go-hamapping/actions/workflows/ci.yml)
[![codeql](https://github.com/SukramJ/go-hamapping/actions/workflows/codeql.yml/badge.svg)](https://github.com/SukramJ/go-hamapping/actions/workflows/codeql.yml)
[![License: Apache-2.0](https://img.shields.io/badge/License-Apache--2.0-blue.svg)](LICENSE)

The table from Home Assistant's component vocabulary (`light`, `switch`,
`cover`, `climate`, `lock`, `fan`, `sensor`, `binary_sensor`, `number`,
`select`, their attributes and capabilities such as `supported_color_modes`,
`hvac_modes` and `device_class`) to a Matter device type with its cluster
declaration, and back from a Matter command to a Home Assistant service
call, as a Go module on [go-fabric](https://github.com/thingfabric/go-fabric)'s
device kit. Its consumer is [`go-ha2fabric`](https://github.com/thingfabric/go-ha2fabric).

Twin of [`go-ha2fabric`](https://github.com/thingfabric/go-ha2fabric); both are built on
[go-fabric](https://github.com/thingfabric/go-fabric) and share its project
setup (pure Go, `CGO_ENABLED=0`, Apache-2.0 with a contributor licence
agreement, the same guards in CI).

> **Status: v0.23.0 (go-fabric v0.52.0, `thingfabric.dev/go-fabric`;
> go-hamqtt v0.47.0; go-ha-catalog v0.6.3). What changed and what a host
> must do: [`changelog.md`](changelog.md), `[0.23.0]`, `[0.22.0]`, `[0.21.0]`, `[0.20.0]`, `[0.19.0]`, `[0.18.0]`, `[0.17.0]`, `[0.16.0]`, `[0.15.3]`, `[0.15.2]`, `[0.15.1]`, `[0.15.0]`, `[0.14.0]`, `[0.13.1]`, `[0.13.0]`, `[0.12.1]`, `[0.12.0]`, `[0.11.2]`, `[0.11.1]` and `[0.11.0]`.**
> The design is in [`CONCEPT.md`](CONCEPT.md), the row format and the
> generated table of every row in [`docs/rows.md`](docs/rows.md).

## Why "Matter" is not in the name

"Matter" and the Matter logo are trademarks of the Connectivity Standards
Alliance. Their use in a product, project or repository name, as on a device,
is reserved to Alliance members and certified products under the
*Connectivity Standards Alliance Trademark and Logo Usage Guidelines and
Terms* (<https://csa-iot.org/resources/governing-documents/>; the terms are
restated in go-fabric's
[`licenses/NOTICE-matter.js.txt`](https://github.com/thingfabric/go-fabric/blob/main/licenses/NOTICE-matter.js.txt)).
This project is neither, so the mark is not part of its name; the word
appears only descriptively, as in "a bridge for Matter controllers", and
never to suggest certification or endorsement. Nothing built with this
project is certified by the Alliance, and using it does not convey any right
to describe a device, product or service as Matter compliant or certified.
See go-fabric's README, section "Not certified".

## Features

One row per Home Assistant capability: 21 platforms (automation,
binary_sensor, button, camera, climate, cover, event, fan, light, lock,
media_player, number, scene, script, select, sensor, switch, text, vacuum,
valve, water_heater) onto lights, plugs, sensors, a contact, occupancy,
leak, freeze and smoke/CO detector, window coverings, thermostats and a
room air conditioner, door locks, fans, a mode select, a generic switch,
a speaker and a video player, a robotic vacuum cleaner, a water valve and
a camera; what has no Matter counterpart (number, text, the sensor and
binary_sensor device classes without a device type) is Unmappable with its
reason. The table generated from the rows, with each row's predicate,
clusters, verdict and citations, is in
[`docs/rows.md`](docs/rows.md#the-rows); the deliberate choices are in
[`docs/by_design.md`](docs/by_design.md).

go-fabric's diagnostic reports carry the mapping's view:
`DiagnosticSection(kind, plans)` is the section source a host registers on
its node (`node.Node.AddDiagnosticSection`) for each of `DiagnosticKinds()` —
`command` (the entities on the endpoint, their row, device type and clusters,
and the last commands the mapping refused or discarded, with the reason class
and the status answered) and `composition` (a summary and every entity's
verdict, at most 256). The entity id, its name, the endpoint's label and the
device's name sit in attributes go-fabric hashes in the public variant.

A lock is served without a PIN: the door-lock row does not serve
`RequirePINforRemoteOperation` and forwards no `code` to Home Assistant
(`rowports.go:86-106`). A Home Assistant lock with a `code_format` is
mapped anyway; the control over who may lock or unlock it is the bridge's
access control, the ACL of the fabric it is commissioned into
([by design](docs/by_design.md#a-lock-is-served-without-a-code)).

## Quickstart

A daemon that holds go-hamqtt entities maps them, builds the devices and
adds them to its go-fabric node; the node, its configuration and its
lifecycle are go-fabric's
([embed in a daemon](https://github.com/thingfabric/go-fabric/blob/main/docs/guides/embed-in-a-daemon.md)):

```go
policies := node.SurfacePolicies{Version: node.Matter16} // the value of the node's Config.Surface
plan, verdicts, err := hamapping.Map(policies, dev, []model.Entity{lamp}) // lamp: a go-hamqtt light entity
if err != nil {
	return err
}
devices, err := plan.Build(ctx)
if err != nil {
	return err
}
plan.OnChange(func(ctx context.Context, c model.Command) error { // before the devices are served
	if !connected() {
		return errNotConnected // the controller hears FAILURE
	}
	commands <- c // to the daemon's model.Commander
	return nil
})
plan.Apply(ctx, lamp.Key(), state) // the state already known, before a controller can read the device
for _, d := range devices {
	if err := n.Aggregator().Add(ctx, d); err != nil { // n: the daemon's *node.Node
		return err
	}
}
plan.Apply(ctx, lamp.Key(), state) // again, then each state the daemon reads
```

The order counts. A device starts reachable with initial values, and one that
replaces another under the same key (`Aggregator().Replace`, after a new name or
firmware version) announces them: a closed window reads as open until the first
state. So the states go to the new devices first. They go there once more after
the devices are added, because the node restores the values it stored for an
endpoint, such as a level.

A new plan also ends what runs in the old devices: the relock of an
`UnlockWithTimeout` and the switch-off of an `OnWithTimedOff` do not come, and
neither do they after a restart of the daemon. A lock then stays unlocked until
someone locks it.

The daemon names the Matter version, once, in the policies it gives its node
and `Map`; the module chooses none. `Map` refuses policies without a version, or
with one go-fabric does not serve, with go-fabric's error
(`surface.ErrNoVersion`, `surface.ErrUnsupportedVersion`), and the node refuses
a device of other policies than its own.

`verdicts` says for each entity what Matter makes of it, with a reason an
operator can read for a Partial or Unmappable one. A source whose entity
key can change (a Home Assistant entity id the user renames) passes the
identity that survives the rename, so the endpoint keeps its number:

```go
plan, _, err := hamapping.Map(policies, dev, entities, hamapping.Options{
	StableKey: func(e model.Entity) string { return registryID[e.Key()] },
})
```

The device's own identifiers are part of that identity. An entity without a
device must not get one made from its entity id, or the rename changes the
endpoint after all.

A command handler compares `model.Command.Method` with the generated
constants (`hamapping.MethodSetPosition`, …), not with literals.

A cluster a row marks `ports: host` (the camera's stream and WebRTC
clusters) runs on ports the consumer implements: `Options.Ports` returns
the host object for an entity, which implements go-fabric's port
interfaces of those clusters. Without it, or with a host that lacks a
port, the entity gets no endpoint and a verdict that says so:

```go
plan, _, err := hamapping.Map(policies, dev, entities, hamapping.Options{
	Ports: func(e model.Entity) any { return relays[e.Key()] }, // nil: no ports
})
```

## Upgrades and the way back

An update from every release is supported, and releases may be skipped. The form
of an endpoint's key has been the same since v0.2.0, so paired devices keep their
endpoint numbers. What a host has to do is in the [changelog](changelog.md) of
each release on the way, under "What a host must do". This module stores
nothing; the numbers are in the store of the host's node. Go back to an older
release only with a copy of that store made before the update.

An endpoint keeps its number when its function changes. This happens when

- an entity with a smaller key comes to a device, or the smallest one goes: the
  battery of the device moves to another of its endpoints;
- a `select` states its options in another order: a mode a controller's scene
  stored now means another option.

## Configuration

The Matter version and the surface policies are the daemon's (above); the table
is the module's. A daemon states what its entities
support in `model.Description.Extra` under the catalog's key names
([`docs/rows.md`](docs/rows.md#the-format)); which `state.<key>` and
`extra.<key>` names each platform's rows read, and which have a catalog
default, is the generated table in
[`docs/rows.md`](docs/rows.md#the-keys-a-source-fills).

## Security

The Home Assistant data a `Map` or `Apply` reads is peer data: the
module bounds and converts it, and does not trust it.

- `Verdict.Reason` and `BuildError` messages may carry peer text (entity
  attributes such as names and option values); it is quoted, and a
  consumer that logs or shows it treats it as untrusted text.
- The description is read at `Map`, as a snapshot. Do not mutate it
  after `Map`; to change it, map again.
- The callbacks (`OnChange`, `OnDiscard`) run inline on go-fabric's
  goroutine; a slow callback holds that goroutine. Their `ctx` is the
  context go-fabric handed the mapping for the request (the handler, the
  write veto, the change hook, the lock port): the values of the host's
  `HandlerContext` and a span reach the daemon's own work through it.
- Attribute lists (options, modes and the like) are bounded at `Map`.
- Set `OnChange` before the devices are served. A command or write is refused
  while no `OnChange` is set and after `Close`; a light's or a speaker's level
  is answered with success and reaches no one.
- An error from `OnChange` refuses the command: the controller hears the
  status of its `contract.StatusError`, `FAILURE` without one, and the device
  keeps its state. Return it for what the daemon cannot carry out. It cannot
  refuse a level, which the server has run already; a level command that also
  switches the light off or moves a coupled colour temperature answers the
  refusal of that part, and the level stays moved until the next `Apply`.
- A level is handed out as the value the server holds when it reports the
  change: a state applied in between replaces it. Keep the callback short;
  while it runs, the endpoint's next command may wait, or its value change.

Reporting a vulnerability: [`SECURITY.md`](SECURITY.md).

## Development

```sh
make setup     # install the pinned gofumpt, golangci-lint, govulncheck, go-licenses
make build     # go build ./...
make test      # go test -count=1 ./...
make race      # go test -race (CGO_ENABLED=1 for this run only)
make test-386  # go test with GOARCH=386
make lint      # gofumpt + golangci-lint + go mod tidy -diff + go mod verify
make cite      # every citation at go.mod's version or its one pin
make generate  # rows/*.yaml -> rows_gen.go and the table of docs/rows.md
make cover-check fuzz-smoke   # the coverage floors, every fuzz target
make vuln licenses            # govulncheck, the licence allow-list
make ci        # build vet test lint deprecated-check cite
```

The guards, the tool versions and the workflow files follow the sibling
repositories.

## Acknowledgements

Built on [go-fabric](https://github.com/thingfabric/go-fabric), a Matter
implementation in Go that follows
[matter.js](https://github.com/matter-js/matter.js) (Apache-2.0) as its
reference implementation, and on [Home
Assistant](https://www.home-assistant.io/)'s entity vocabulary. Many rows
follow
[home-assistant-matter-hub](https://github.com/RiDDiX/home-assistant-matter-hub)
(Apache-2.0), which the head of such a row file names; where a row differs,
[`docs/by_design.md`](docs/by_design.md) says why. The works this tree has
portions of are in [`THIRD-PARTY-NOTICES.md`](THIRD-PARTY-NOTICES.md).

## License

Apache-2.0, see [LICENSE](LICENSE). Contributions are accepted under the
[contributor licence agreement](CLA.md); the use of AI tools is governed by
[`AI_POLICY.md`](AI_POLICY.md).
