# Phase 2, unit X3 — life cycle and flows

Scope: brief `2026-12-01-p2-X3.md` (with the common part): `Build`/`Apply`/`Close`
ordering, re-entry from `OnChange`, concurrent `Apply`, lock order, callbacks during
`Close`, `OnChange` after `Build`, event baselines across unavailable and a reconnect,
`measure.go` subscriptions, leaks after `Close`, the timing-dependent tests as a class,
and the consumer's life cycle. IDs HM-P2-<theme>-100..149.

HEAD: `c330cd8` (branch `review/p2`, = origin/main after #58). Pins: go-fabric v0.31.0,
go-hamqtt v0.42.0, go-ha-catalog v0.5.0. Consumer: go-ha2fabric `origin/main` at
`4144aba` (pins go-hamapping v0.10.0), read from `git archive`.

Read: `plan.go` (Plan, Build, refused, Apply, OnChange, deliver, OnDiscard, Close),
`events.go`, `measure.go`, `binding.go` (match, changed, emit), one generated watch
hook (`rows_gen.go:2861-2875`) and the event row (`rows_gen.go:2160-2200`),
`roundtrip_test.go`, `undelivered_test.go:60-75`, `snapshot_internal_test.go:110-125`,
`plan_build_test.go:106-122`, `rows_input_test.go:75-144`; `README.md:90-160`,
`docs/rows.md:180-190`, `CONCEPT.md:85-92`, `changelog.md` lines naming `Close`/`OnChange`;
go-fabric `cluster/attribute_changes.go:1-130`, `cluster/spec/typed.go:178-209`,
`device/lifecycle.go:415-433`, `contract/change.go:54-84`, `fabrictest/site.go:51-100,
290-327,729-751`; go-ha2fabric `internal/bridge/bridge.go:365-400,680-770,1200-1280`,
`internal/bridge/command.go:25-80`. Registers of phases 0 and 1, `threat-model.md`
(roles), `decisions.md` "Reading for go-hamapping".

## Findings

| ID | Severity | file:line | Claim | Reference line | M/I | Proposed fix |
| --- | --- | --- | --- | --- | --- | --- |
| HM-P2-conc-100 | low | `plan.go:719-733` | `Close` says "a command after Close reaches no one and is refused". That holds only for rows that answer the command in a handler (the speaker of `TestClosedPlanStaysClosed`). A row whose command reaches the daemon through a change hook (light OnOff/Level/Color, fan, thermostat writes: the 20 `watch:` hooks in `rows_gen.go`) answers it with success after `Close`. The device keeps the controller's value, Home Assistant keeps its own, and nothing is handed on. The phase-1 guard (`TestClosedPlanStaysClosed`, conc-09) does not cover this class. | `plan.go:719-722` (doc); `binding.go:278-283` (a hook can only emit); go-fabric `cluster/attribute_changes.go:85-91` (listeners run after the change is stored) | M (X3-f) | Correct the doc: a change-hook row's command after `Close` succeeds on the device and reaches no one. Decide this together with the phase-0 carry "change hooks cannot refuse" (X2). Extend `TestClosedPlanStaysClosed` with a light so the guard covers both classes. |
| HM-P2-conc-101 | low | `plan.go:490-525` | `Build` does not check `p.closed`. After `Close`, `Build` returns working devices and installs change hooks (3 for a light) that no later `Close` removes (`Close` is final and `p.unsub` is only drained once). This contradicts conc-09's "Close is final". | `plan.go:516-523` (hooks appended after the `closed` flag); `plan.go:723-733` | M (X3-a, X3-a') | In `Build`, return `errors.New("hamapping: plan closed")` when `p.closed`, the same way as "built twice". Add a test next to `TestClosedPlanStaysClosed`. |
| HM-P2-conc-102 | low | `plan.go:688-697`, `:723-733` | `deliver` reads `fn` under `p.mu` and calls it after unlocking. `Close` does not wait. So (a) `Close` returns while a callback is still running, and (b) a callback whose command started before `Close` runs after `Close` has returned. Measured: in 6 of 10 runs of 2 000 iterations under `-race`, `OnChange` ran 1–3 times after `Close` returned. A consumer that tears down its queue after `Close` would get that call. The consumer is not affected today because it never closes a live plan (consumer-105). | `plan.go:719-722` ("a command after Close reaches no one") | M (X3-d, X3-e) | Make it a doc fix: a callback already running, or one whose request began before `Close`, may still run once after `Close` returns, so the consumer keeps its callback safe after `Close`. A waiting `Close` (RWMutex or WaitGroup around `fn`) would deadlock when `Close` is called from inside the callback, and today that call works (X3-b). |
| HM-P2-doc-103 | low | `README.md:97-106` | The README's example sets `OnChange` after `n.Aggregator().Add`. In that window a controller's command on a change-hook row is answered with success and is lost: OnOff is now true and nothing was delivered. On a handler row it is refused. The `OnChange` doc (`plan.go:672-678`) does not say to set it before the devices are served. go-ha2fabric is not affected: it sets `OnChange`/`OnDiscard` right after `Build` (`bridge.go:1214-1224`), before the batch adds the devices (`bridge.go:723-745`). So pre-69 holds for the consumer. | `README.md:97-106`; `changelog.md:36` | M (X3-j) | In the README order, set `OnChange` and `OnDiscard` before the devices are added: `Map` → `Build` → `OnChange`/`OnDiscard` → `Add` → `Apply`. Add one sentence to the `OnChange` doc. Close pre-69 as holding for the consumer. |
| HM-P2-consumer-104 | low | go-ha2fabric `internal/bridge/bridge.go:379-396` | The event baseline is reset only by `Apply(Available: false)` or an unknown value (`plan.go:630-638`, `events.go:42-53`). When Home Assistant goes away, the consumer marks the endpoints unreachable with `Device.SetReachable(false)` directly, bypassing `Apply`. The baseline survives, so the first state after the reconnect fires a press (InitialPress, ShortRelease) for an event entity whose timestamp moved during the outage. That replays a doorbell press late. Through `Apply(Available: false)` the same sequence fires nothing, as `docs/rows.md:187-189` describes. | `docs/rows.md:187-189`; `events.go:60-67` | M (X3-g) | Consumer (lift wave): mark the outage through `Plan.Apply(key, model.State{Available: false})` for each served entity, or the library offers a `Plan.Unreachable(ctx)` that sets reachability and forgets every baseline (a decision). Either way, add a test that has an outage followed by a new timestamp. |
| HM-P2-consumer-105 | note | go-ha2fabric `internal/bridge/bridge.go:688-766`, `:1242` | The consumer calls `Close` only on a refused plan. A plan superseded by a re-sync, or whose group was removed, keeps its hooks and callbacks on the unserved devices until GC. This is not a leak that grows: the measurement subscriptions go away when the node removes the device (X3-h), and the plan holds no goroutine. | `plan.go:719-722` | I | Consumer: `Close` the old group's plan once the batch has removed or replaced its endpoints. |
| HM-P2-doc-106 | note | `plan.go:613-618` | `Apply`'s doc gives no concurrency contract. Concurrent `Apply` on one key, on a primary and its rider, together with commands, `OnChange` and `DeviceFor`, is race-free (X3-c). But for one key the last `Set` wins in an unspecified order, and the event baseline may follow a different interleaving than the cluster. The consumer serializes `Apply` on its queue (`bridge.go:1262-1276` via `enqueue`). | `plan.go:619-668` | M for race-freedom (X3-c), I for the order | One sentence: `Apply` is safe for concurrent use, and calls for one key are ordered by the caller. |

No finding is an exploitable security defect, so `held/` was not written.

## Checked, holds

- Ordering: `Apply` before `Build` returns `ErrNotBuilt`. `Close` twice is idempotent. `Apply` after `Close` still sets state (`Close` only removes hooks and callbacks). A second `Build` is refused, and so is `Build` after a refused `Build` (conc-08, `TestRefusedPlanServesNothing`). X3-i passes.
- Re-entry: `Close` called from inside `OnChange` in a controller's request does not deadlock, and the command in hand still arrives (X3-b, first half). `deliver` runs `fn` outside `p.mu`. The unsubscribe takes go-fabric's `AttributeChanges.mu`, which `notify` does not hold while calling listeners (`attribute_changes.go:85-91,105-130`). The second half of X3-b is conc-100.
- Lock order: `p.mu` → `b.mu` (`Build` → `declare` → `match`). `b.mu` never takes `p.mu`. `measure.set`, `event`'s `fire`, `emit`/`deliver` and `Close`'s unsubscribes all run outside every lock of this package. Host `Set` from `Apply` reaches the hooks with `OriginHostSet`, which `changed` drops (`binding.go:278-283`). There is no echo.
- `OnChange` replaced during delivery: the in-flight delivery uses the old function (snapshot under `p.mu`). That is the same class as conc-102.
- Event baselines: the first value, an unavailable period, `unknown`/empty and a repeat emit nothing (`TestEvent`). Concurrent `Apply` on one event entity updates the baseline atomically per slot (`events.go:42-53`). A rider's availability does not touch its primary's baseline. The gap is only the consumer path (consumer-104).
- `measure.go`: the node subscribes when it serves the device and unsubscribes when it removes it. Counts: 0 after `Build`, 1 served, 0 removed, 0 after `Close` (X3-h). There is no callback while the lock is held. The `owner()` probe builds subscribe nothing.
- Goroutines: non-test code starts none (`grep 'go '`), so there is nothing to leak. No leak guard exists, and none is needed. If one is added, it counts only this package's frames (family lesson).
- Timing-dependent tests as a class: no `time.Sleep`, ticker or `time.After` in any test. Every wait is `fabrictest`'s quiet protocol (`Site.Eventually`, `Site.Settle`) on the default fake clock (`fabrictest.Options{}`: `Clock` nil is a `clocktest.Fake`, `site.go:66-70`), so Settle is bounded by the grace, not by the runner's load. Delivery is synchronous in the controller's request, so `command()` holds on the first check and `noMore()` (Settle, then a non-blocking receive) cannot pass on an asynchronous mutant, because there is no asynchronous path. The 60 s and 10 s contexts are upper bounds, not races. No seam is missing. The phase-0 Windows failure was CRLF (test-01), not timing.
- Consumer life cycle: `Map` → `Build` → `OnChange`/`OnDiscard` → batch `Add`/`Replace` → `Apply` on one queue, and `Close` on a refused plan. This matches the documented contract except for consumer-104 and consumer-105.

## Probes

Files in the scratch copy `/tmp/claude-1000/-home-markus-Dokumente-GitHub/9559ee4e-e0d0-4e10-9ae4-809a9aca2425/scratchpad/p2-X3/repo/`:
`x3_probe_test.go` (external package, the `serve` rig), `x3_internal_probe_test.go`,
`x3_measure_probe_test.go`. Output is in `…/p2-X3/probe-output.txt`. Command:
`CGO_ENABLED=1 go test -race -count=1 -run TestX3 .`

```go
// X3-a (conc-101): fails "Build after Close: 1 devices, nil error"
p, _ := hamapping.Map(testDevice, []model.Entity{light("onoff")}); p.Close()
if _, err := p.Build(ctx); err == nil { t.Fatal(...) }
// X3-a' (internal): fails "3 change hooks installed after Close"

// X3-f (conc-100): fails "Off after Close: err <nil>, OnOff now false"
r := serve(t, light("onoff")); r.apply("light", on({"state":"ON"})); r.plan.Close()
_, err := fabrictest.Invoke(ctx, r.pair, client.CommandAt(r.ep("light"), onoffdef.ClusterID, onoffdef.CmdOff), nil)
// want statusOf(err) == 0x85

// X3-d (conc-102, internal): 2 000 × {OnChange(fn flags calls after Close); go deliver ×50; Close; closed=true}
// fails in 6 of 10 runs: "OnChange ran 1 (3) times after Close returned"
// X3-e: fn blocks; go deliver; <-entered; p.Close() returns at once: fails "Close returned while OnChange was still running"

// X3-j (doc-103): fails "On before OnChange: success, OnOff now true, nothing delivered"
r.plan.OnChange(nil); r.apply("light", on({"state":"OFF"})); Invoke(On) → err == nil

// X3-g (consumer-104): fails "viaApply=false: 2 events after the reconnect"
r.apply("ev", value(T0)); r.plan.DeviceFor("ev").SetReachable(ctx, false); r.apply("ev", value(T1))
// switchEvents == [InitialPress ShortRelease]; with r.apply("ev", State{Available:false}) instead: none

// holds: X3-b (Close inside OnChange, no deadlock), X3-c (concurrent flows, -race clean),
// X3-h (measure subscribers 0/1/0/0), X3-i (ordering)
```

## Not read / not done

- The carried read side of a cool-only thermostat outside Cool, bound-54 (min > max reference), and the runtime hold for float references (phase-1 carry). These are X1/X2 territory and not life cycle.
- `rowports.go` and `ports.go` life cycle (lock and WebRTC ports after `Close`) is not probed. The ports are the consumer's (trusted), and X2 covers them.
- No `-count=50` stress run of the existing timing tests (phase-0 test-03 recorded it). The class was judged by reading.
- go-fabric's own behaviour for a hook unsubscribed during `notify` was read, not probed beyond X3-b.
