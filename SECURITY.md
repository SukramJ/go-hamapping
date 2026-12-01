# Security policy

## Supported versions

Only the latest release of `sukramj.dev/go-hamapping` receives fixes. The
module is v0.x: a fix ships in the next minor release.

## Reporting a vulnerability

Report it privately through GitHub's private vulnerability reporting:
<https://github.com/SukramJ/go-hamapping/security/advisories/new>. Do not
open a public issue. Include the version, the platform and row (`light`,
`cover/…`, …), and the entity description, state or controller command
that reproduces it.

## Scope

In scope: anything the Home Assistant data a consumer passes to `Map` and
`Apply` (entity descriptions, attributes, states), or a controller's
write or command through go-fabric, can do to a process using this
module — a crash, a hang, unbounded memory or CPU, a value outside the
attribute's constraint served to a controller, or a Home Assistant
command the controller did not ask for.

Out of scope: the consuming bridge's own code and configuration, the host
ports it implements (`Options.Ports`), and go-fabric's and go-hamqtt's
own code, each with its own policy. The trust model is in the README's
"Security" section.
