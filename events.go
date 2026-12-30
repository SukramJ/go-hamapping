// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 The go-hamapping Authors.

package hamapping

import (
	"context"
	"errors"
	"strings"
	"time"

	"sukramj.dev/go-hamqtt/model"
)

// errNoEndpoint is the error of an event on a device the node has not
// numbered yet: go-fabric records an event on the endpoint its server is
// mounted on (<cluster>def.Server.Record<Event>), which a device has
// once it is served (device.Device.EndpointNumber).
var errNoEndpoint = errors.New("hamapping: the device has no endpoint number yet")

// Home Assistant's states that carry no value: STATE_UNKNOWN and
// STATE_UNAVAILABLE (homeassistant/const.py:303, :313 at 2026.12.2).
const (
	stateUnknown     = "unknown"
	stateUnavailable = "unavailable"
)

// event emits event ei of cluster ci when its value changed from a known
// value to another; it returns the events emitted (nil for none) and the
// first error of an emission. An unknown value clears the baseline, so
// the next known value only sets it.
func (b *binding) event(ctx context.Context, ci, ei int, st *model.State) ([]string, error) {
	c := &b.row.Clusters[ci]
	ev := &c.Events[ei]
	var raw any
	if ev.On == fromState || strings.HasPrefix(ev.On, prefixSt) {
		raw, _ = lookupState(*st, ev.On)
	} else {
		raw, _ = describe(b.entity, ev.On)
	}
	s, ok := toText(raw)
	known := ok && s != stateUnknown && s != stateUnavailable
	slot := [2]int{ci, ei}
	b.mu.Lock()
	prev, had := b.last[slot]
	older := had && known && notLater(s, prev)
	switch {
	case !known:
		delete(b.last, slot)
	case older:
		// a replayed older state keeps the later baseline
	default:
		if b.last == nil {
			b.last = map[[2]int]string{}
		}
		b.last[slot] = s
	}
	b.mu.Unlock()
	if !known || !had || prev == s || older {
		return nil, nil
	}
	if _, numbered := b.target.EndpointNumber(); !numbered {
		return ev.Emit, errNoEndpoint
	}
	return ev.Emit, c.fire(ctx, b, ei)
}

// notLater reports whether s and prev are both RFC 3339 timestamps (an event
// entity's state, core event/entity.py) and s is not after prev: a state
// replayed by a resync or a reconnect is no new press. A text that is no
// timestamp compares by inequality alone, as before. Both are toText's
// lower-cased form, so the "T" and "Z" of RFC 3339 are upper-cased again. A
// Home Assistant clock that steps back fires no press until its timestamps pass
// the last one seen, or the entity becomes unavailable (which forgets the
// baseline).
func notLater(s, prev string) bool {
	t, err := time.Parse(time.RFC3339Nano, strings.ToUpper(s))
	if err != nil {
		return false
	}
	p, err := time.Parse(time.RFC3339Nano, strings.ToUpper(prev))
	return err == nil && !t.After(p)
}

// forget clears every event's baseline, and tells the row ports that keep one
// that the state is not known: the entity became unavailable.
func (b *binding) forget() {
	b.mu.Lock()
	b.last = nil
	b.mu.Unlock()
	for _, p := range b.ports {
		if f, ok := p.(interface{ forget() }); ok {
			f.forget()
		}
	}
}
