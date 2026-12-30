// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 The go-hamapping Authors.

package hamapping

import (
	"context"
	"fmt"
	"sync"

	"sukramj.dev/go-hamqtt/model"
	"thingfabric.dev/go-fabric/cluster/spec"
	doorlockdef "thingfabric.dev/go-fabric/cluster/spec/doorlock"
	fancontroldef "thingfabric.dev/go-fabric/cluster/spec/fancontrol"
	"thingfabric.dev/go-fabric/contract"
	"thingfabric.dev/go-fabric/device"
)

// The row ports of a row's `ports: row` clusters: the kit's server runs on
// a port the row itself serves, so the server runs the controller's
// commands — their authorization, state, events and timers — and asks the
// port to act; the row emits the action as the handle command of that
// name. The generated declaration calls b.rowPorts<Cluster>, which sets the
// Declare's port; the generated apply calls b.rowPorts<Cluster>Apply with
// the patch of a state, which the port answers from.

// lockSource is DoorLock's row port, doorlockdef.Declare.StateSource
// (go-fabric cluster/spec/doorlock/server_gen.go:901-937,1185 @v0.47.0;
// cluster/lock's Config.Source takes the same type:
// go-fabric cluster/lock/doorlock_server.go:31-35,148-150 @v0.47.0): the server
// reads LockState from it at every read and stores none
// (go-fabric cluster/lock/doorlock_server.go:637-656 @v0.47.0), and
// the port moves the lock — a controller's LockDoor or UnlockDoor once
// admitted, UnlockWithTimeout as UnlockDoor, and the auto-relock when the
// timeout is up as LockDoor
// (go-fabric cluster/lock/doorlock_server.go:838-870,971-991 @v0.47.0;
// matter.js packages/node/src/behaviors/door-lock/DoorLockServer.ts:203-205,956-974 @862ad75f).
// The port performs each command by its own method: LockDoor, UnlockDoor,
// UnboltDoor. The state is the entity's, applied; a command changes nothing
// until Home Assistant says so.
type lockSource struct {
	b  *binding
	ci int

	mu    sync.Mutex
	state *doorlockdef.LockStateEnum
}

// rowPortsDoorLock sets DoorLock's StateSource to the row's lock port.
func (b *binding) rowPortsDoorLock(d *doorlockdef.Declare, ci int) {
	if b.ports == nil {
		b.ports = map[int]any{}
	}
	src := &lockSource{b: b, ci: ci}
	b.ports[ci] = src
	d.StateSource = src
}

// rowPortsDoorLockApply takes the LockState of an applied state and reports
// the change: the attribute is served from the port, so no Set sees it move
// (the typed server's MarkChanged, reached through device.ServerOf, go-fabric
// device/server_of.go:31 @v0.47.0). A null LockState is the unknown state
// (nil).
func (b *binding) rowPortsDoorLockApply(ctx context.Context, ci int, p doorlockdef.Patch) error {
	src, _ := b.ports[ci].(*lockSource)
	if src == nil {
		return fmt.Errorf("hamapping: %s: DoorLock has no row port", quoted(b.key))
	}
	src.mu.Lock()
	src.state = valueOf(p.LockState)
	src.mu.Unlock()
	s, err := device.ServerOf[doorlockdef.Server](b.target)
	if err != nil {
		return err
	}
	return s.MarkChanged(ctx, doorlockdef.AttrLockState)
}

// rowPortsDoorLockNone takes an applied state the row maps to no LockState: a
// value that is no lock state is the unknown state, a null LockState, and not
// the last one. A state that does not carry the value leaves it.
func (b *binding) rowPortsDoorLockNone(ctx context.Context, ci int, st *model.State) (any, error) {
	if _, ok := lookupState(*st, fromState); !ok {
		return nil, nil
	}
	p := doorlockdef.Patch{LockState: new(spec.NullOf[doorlockdef.LockStateEnum]())}
	return p, b.rowPortsDoorLockApply(ctx, ci, p)
}

// IsJammed implements doorlockdef.StateSource: the entity's jammed state is
// NotFullyLocked.
func (s *lockSource) IsJammed(_ context.Context) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.state != nil && *s.state == doorlockdef.LockStateNotFullyLocked
}

// IsLocked implements doorlockdef.StateSource: observed false while the
// entity's state is not known (a null LockState); Unlatched is not locked.
func (s *lockSource) IsLocked(_ context.Context) (locked, observed bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.state == nil {
		return false, false
	}
	return *s.state == doorlockdef.LockStateLocked, true
}

// LockDoor implements doorlockdef.StateSource: the row's LockDoor
// handle command is emitted (lockSource.invoke).
func (s *lockSource) LockDoor(ctx context.Context) error { return s.invoke(ctx, "LockDoor") }

// UnlockDoor implements doorlockdef.StateSource: the row's UnlockDoor
// handle command is emitted (lockSource.invoke).
func (s *lockSource) UnlockDoor(ctx context.Context) error { return s.invoke(ctx, "UnlockDoor") }

// UnboltDoor implements doorlockdef.StateSource: the row's UnboltDoor
// handle command is emitted (lockSource.invoke).
func (s *lockSource) UnboltDoor(ctx context.Context) error { return s.invoke(ctx, "UnboltDoor") }

// invoke emits the row's handle command named as the lock command, with no
// fields; a command the row does not name fails the operation (the server
// answers FAILURE and emits LockOperationError).
func (s *lockSource) invoke(ctx context.Context, name string) error {
	cmds := s.b.row.Clusters[s.ci].Commands
	for k := range cmds {
		if cmds[k].Kind == "handle" && len(cmds[k].On) == 1 && cmds[k].On[0] == name {
			if !s.b.emit(ctx, s.ci, k, func(string) (any, bool) { return nil, false }) {
				return fmt.Errorf("hamapping: %s: %s was not delivered (the row's command does not apply, or no OnChange is set)", quoted(s.b.key), name)
			}
			return nil
		}
	}
	return fmt.Errorf("hamapping: %s: the row has no %s", quoted(s.b.key), name)
}

// fanSource is FanControl's row port, fancontroldef.Declare.StateSource
// (go-fabric cluster/spec/fancontrol/server_gen.go:273-291,349-350 @v0.47.0),
// on which the kit hands the cluster to its fan server (go-fabric
// device/defaults_ports.go:85-113 @v0.47.0): the server reads every attribute
// but its configuration from FanState at every read and stores none (go-fabric
// cluster/fan/fancontrol_server.go:192-234 @v0.47.0). A controller's write is
// resolved by the server first — the deprecated FanMode On to High, Smart to
// Auto or High, a mode the sequence does not offer and a RockSetting outside
// RockSupport refused — then put to the row's write veto (Declare.OnWrite),
// which emits the command, and only then handed to ApplyFanSettings, the rock,
// wind and airflow settings too (go-fabric
// cluster/fan/fancontrol_server.go:265-357,407-439,708-714 @v0.47.0). The port
// holds what it is handed until Home Assistant's next state, which then wins. A
// state Home Assistant reports reaches the bridge through OnMatterValueChanged,
// which the server forwards (go-fabric cluster/fan/fancontrol_server.go:716-732
// @v0.47.0).
type fanSource struct {
	b  *binding
	ci int

	mu    sync.Mutex
	state fancontroldef.State
	subs  map[int]func(context.Context)
	next  int
}

var (
	_ fancontroldef.StateSource = (*fanSource)(nil)
	_ contract.ChangeNotifier   = (*fanSource)(nil)
)

// rowPortsFanControl sets FanControl's StateSource to the row's fan port,
// starting with the row's initial state.
func (b *binding) rowPortsFanControl(d *fancontroldef.Declare, ci int, start fancontroldef.Patch) {
	if b.ports == nil {
		b.ports = map[int]any{}
	}
	src := &fanSource{b: b, ci: ci}
	src.merge(start)
	b.ports[ci] = src
	d.StateSource = src
}

// rowPortsFanControlApply takes the patch of an applied state into the
// port and, where it moved the state, reports the change to the
// subscribers: the attributes are served from the port, so no Set sees
// them move.
func (b *binding) rowPortsFanControlApply(ctx context.Context, ci int, p fancontroldef.Patch) error {
	src, _ := b.ports[ci].(*fanSource)
	if src == nil {
		return fmt.Errorf("hamapping: %s: FanControl has no row port", quoted(b.key))
	}
	src.mu.Lock()
	before := src.state.Clone()
	src.merge(p)
	moved := !sameFan(before, src.state)
	subs := make([]func(context.Context), 0, len(src.subs))
	for _, cb := range src.subs {
		subs = append(subs, cb)
	}
	src.mu.Unlock()
	if moved {
		for _, cb := range subs {
			cb(ctx)
		}
	}
	return nil
}

// merge takes the patch's values into the state: a nil field is
// unchanged, a nullable field set null (spec.NullOf) null. The configuration
// (FanModeSequence, SpeedMax, RockSupport, WindSupport) is the server's
// and not read from the port.
func (s *fanSource) merge(p fancontroldef.Patch) {
	st := &s.state
	if p.FanMode != nil {
		st.FanMode = *p.FanMode
	}
	if p.PercentSetting != nil {
		st.PercentSetting = valueOf(p.PercentSetting)
	}
	if p.PercentCurrent != nil {
		st.PercentCurrent = *p.PercentCurrent
	}
	if p.SpeedSetting != nil {
		st.SpeedSetting = valueOf(p.SpeedSetting)
	}
	if p.SpeedCurrent != nil {
		st.SpeedCurrent = *p.SpeedCurrent
	}
	if p.RockSetting != nil {
		st.RockSetting = *p.RockSetting
	}
	if p.WindSetting != nil {
		st.WindSetting = *p.WindSetting
	}
	if p.AirflowDirection != nil {
		st.AirflowDirection = *p.AirflowDirection
	}
}

// sameFan reports whether two port states serve the same attributes.
func sameFan(a, b fancontroldef.State) bool {
	eq := func(x, y *uint8) bool { return x == nil && y == nil || x != nil && y != nil && *x == *y }
	return a.FanMode == b.FanMode && eq(a.PercentSetting, b.PercentSetting) && a.PercentCurrent == b.PercentCurrent &&
		eq(a.SpeedSetting, b.SpeedSetting) && a.SpeedCurrent == b.SpeedCurrent && a.RockSetting == b.RockSetting &&
		a.WindSetting == b.WindSetting && a.AirflowDirection == b.AirflowDirection
}

// FanState implements fancontroldef.StateSource: the state Home Assistant
// last reported, with the settings accepted since.
func (s *fanSource) FanState(_ context.Context) fancontroldef.State {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.state.Clone()
}

// ApplyFanSettings implements fancontroldef.StateSource: the settings a
// controller's write resolved to, held until Home Assistant's next state. It
// emits nothing: the row's write veto has emitted the command before the server
// calls it, and the server reports the change itself.
func (s *fanSource) ApplyFanSettings(_ context.Context, p fancontroldef.Patch) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.merge(p)
	return nil
}

// OnMatterValueChanged implements contract.ChangeNotifier: cb runs after
// an applied state moved the port's state.
func (s *fanSource) OnMatterValueChanged(cb func(context.Context)) (unsubscribe func()) {
	if cb == nil {
		return func() {}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.subs == nil {
		s.subs = map[int]func(context.Context){}
	}
	id := s.next
	s.next++
	s.subs[id] = cb
	return func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		delete(s.subs, id)
	}
}
