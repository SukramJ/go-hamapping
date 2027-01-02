// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 The go-hamapping Authors.

package hamapping

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sync"

	"sukramj.dev/go-hamqtt/model"
	"thingfabric.dev/go-fabric/cluster/spec"
	colorcontroldef "thingfabric.dev/go-fabric/cluster/spec/colorcontrol"
	doorlockdef "thingfabric.dev/go-fabric/cluster/spec/doorlock"
	fancontroldef "thingfabric.dev/go-fabric/cluster/spec/fancontrol"
	onoffdef "thingfabric.dev/go-fabric/cluster/spec/onoff"
	thermostatdef "thingfabric.dev/go-fabric/cluster/spec/thermostat"
	"thingfabric.dev/go-fabric/contract"
	"thingfabric.dev/go-fabric/datatype"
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
// (go-fabric cluster/spec/doorlock/server_gen.go:901-937,1185 @v0.52.0;
// cluster/lock's Config.Source takes the same type:
// go-fabric cluster/lock/doorlock_server.go:31-35,156-158 @v0.52.0): the server
// reads LockState from it at every read and stores none
// (go-fabric cluster/lock/doorlock_server.go:714-733 @v0.52.0), and
// the port moves the lock — a controller's LockDoor or UnlockDoor once
// admitted, UnlockWithTimeout as UnlockDoor, and the auto-relock when the
// timeout is up as LockDoor
// (go-fabric cluster/lock/doorlock_server.go:953-987,1124-1144 @v0.52.0;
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
// device/server_of.go:31 @v0.52.0). A null LockState is the unknown state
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

// invoke emits the row's handle command named as the lock command; a command
// the row does not name, that reaches no one or that the consumer refuses,
// fails the operation (the server answers the error's status, FAILURE without
// one, and emits LockOperationError).
func (s *lockSource) invoke(ctx context.Context, name string) error {
	err := s.b.act(ctx, s.ci, name)
	switch {
	case err == nil:
		return nil
	case !errors.Is(err, errUndelivered):
		return s.b.refusedBy(s.ci, err, name)
	default:
		return fmt.Errorf("hamapping: %s: %s was not delivered (the row has no such command, it does not apply, or no OnChange is set)", quoted(s.b.key), name)
	}
}

// act emits cluster ci's handle command name, a row port's action, with no
// fields, with [binding.emit]'s errors.
func (b *binding) act(ctx context.Context, ci int, name string) error {
	cmds := b.row.Clusters[ci].Commands
	for k := range cmds {
		if cmds[k].Kind == "handle" && len(cmds[k].On) == 1 && cmds[k].On[0] == name {
			return b.emit(ctx, ci, k, func(string) (any, bool) { return nil, false })
		}
	}
	return errUndelivered
}

// movedIn reports whether one of ids is among moved.
func movedIn(moved []datatype.AttributeID, ids ...datatype.AttributeID) bool {
	return slices.ContainsFunc(ids, func(id datatype.AttributeID) bool { return slices.Contains(moved, id) })
}

// setpointSink is the thermostat's port, thermostatdef.Declare.Sink: ask hands
// out the row's change lines for a setpoint a controller moved, st being the
// state the server will hold with it. An error refuses the write or the command
// and nothing is stored. A SystemMode is handed out by the write veto before.
type setpointSink struct {
	b   *binding
	ask func(ctx context.Context, st thermostatdef.State, moved []datatype.AttributeID) error
}

func (b *binding) setpointSink(ask func(context.Context, thermostatdef.State, []datatype.AttributeID) error) *setpointSink {
	return &setpointSink{b: b, ask: ask}
}

// SetSetpoint implements thermostatdef.Sink.
func (s *setpointSink) SetSetpoint(ctx context.Context, id datatype.AttributeID, value int16, companions []thermostatdef.SetpointChange) error {
	srv, err := device.ServerOf[thermostatdef.Server](s.b.target)
	if err != nil {
		return err
	}
	st := srv.Get(ctx)
	changes := append([]thermostatdef.SetpointChange{{AttrID: id, Value: value}}, companions...)
	moved := make([]datatype.AttributeID, len(changes))
	for i, c := range changes {
		moved[i] = c.AttrID
		switch c.AttrID {
		case thermostatdef.AttrOccupiedHeatingSetpoint:
			st.OccupiedHeatingSetpoint = c.Value
		case thermostatdef.AttrOccupiedCoolingSetpoint:
			st.OccupiedCoolingSetpoint = c.Value
		}
	}
	return s.ask(ctx, st, moved)
}

// SetSystemMode implements thermostatdef.Sink.
func (*setpointSink) SetSystemMode(context.Context, thermostatdef.SystemModeEnum) error { return nil }

// SetTemperatureSetpointHold implements thermostatdef.Sink; no row serves the
// hold.
func (*setpointSink) SetTemperatureSetpointHold(context.Context, thermostatdef.TemperatureSetpointHoldEnum) error {
	return nil
}

// limitWritten reports whether c is a write of a setpoint limit, which moves a
// setpoint without asking the Sink (go-fabric
// cluster/thermo/thermostat_server.go:295-297 @v0.52.0).
func limitWritten(c contract.Change) bool {
	return movedIn(c.Attributes, thermostatdef.AttrMinHeatSetpointLimit, thermostatdef.AttrMaxHeatSetpointLimit,
		thermostatdef.AttrMinCoolSetpointLimit, thermostatdef.AttrMaxCoolSetpointLimit)
}

// colorWriter is ColorControl's port, colorcontroldef.Declare.ColorWriter: ask
// hands out the row's change lines for the colour the server is about to hold.
// The server does not call it when a command converts the current colour into
// another mode. An error refuses the change and nothing is stored. What moved is
// read from the colour mode, which every colour command of the features the rows
// select sets; EnhancedHue and ColorLoop would need more.
type colorWriter struct {
	b   *binding
	ask func(ctx context.Context, st colorcontroldef.State, moved []datatype.AttributeID) error
}

func (b *binding) colorWriter(ask func(context.Context, colorcontroldef.State, []datatype.AttributeID) error) *colorWriter {
	return &colorWriter{b: b, ask: ask}
}

// SetColor implements colorcontroldef.ColorWriter.
func (w *colorWriter) SetColor(ctx context.Context, c colorcontroldef.Color) error {
	srv, err := device.ServerOf[colorcontroldef.Server](w.b.target)
	if err != nil {
		return err
	}
	st := srv.Get(ctx)
	st.EnhancedColorMode = c.Mode
	st.CurrentX, st.CurrentY = c.X, c.Y
	st.CurrentHue, st.CurrentSaturation = c.Hue, c.Saturation
	st.ColorTemperatureMireds = c.ColorTemperatureMireds
	var moved []datatype.AttributeID
	switch c.Mode {
	case colorcontroldef.EnhancedColorModeCurrentXAndCurrentY:
		st.ColorMode = colorcontroldef.ColorModeCurrentXAndCurrentY
		moved = []datatype.AttributeID{colorcontroldef.AttrCurrentX, colorcontroldef.AttrCurrentY}
	case colorcontroldef.EnhancedColorModeColorTemperatureMireds:
		st.ColorMode = colorcontroldef.ColorModeColorTemperatureMireds
		moved = []datatype.AttributeID{colorcontroldef.AttrColorTemperatureMireds}
	default:
		st.ColorMode = colorcontroldef.ColorModeCurrentHueAndCurrentSaturation
		moved = []datatype.AttributeID{colorcontroldef.AttrCurrentHue, colorcontroldef.AttrCurrentSaturation}
	}
	return w.ask(ctx, st, moved)
}

// onOffSink is OnOff's row port, onoffdef.Declare.Sink (go-fabric
// cluster/spec/onoff/server_gen.go:251-262,344-345 @v0.52.0; device/defaults.go:292-307
// @v0.52.0): the kit's server runs the controller's commands, the timers and the
// couplings, keeps OnOff, and asks the sink before it stores a value it was
// asked for, one it serves already included. The value is the command's: a
// state applied meanwhile does not change it, as it would the attribute a
// change notification reads later. The server serialises the calls and holds no
// lock that Apply's Set takes (go-fabric cluster/onoff/server.go:55-77 @v0.52.0).
type onOffSink struct {
	b  *binding
	ci int

	mu sync.Mutex
	// known: the entity's last applied state named an OnOff value.
	known bool
	// asked is the value last handed out that no state has confirmed yet.
	asked *bool
}

// rowPortsOnOff sets OnOff's Sink to the row's port.
func (b *binding) rowPortsOnOff(d *onoffdef.Declare, ci int) {
	if b.ports == nil {
		b.ports = map[int]any{}
	}
	sink := &onOffSink{b: b, ci: ci}
	b.ports[ci] = sink
	d.Sink = sink
}

// rowPortsOnOffApply sets an applied state's OnOff on the server, which keeps
// it, and tells the port that it is known now.
func (b *binding) rowPortsOnOffApply(ctx context.Context, ci int, p onoffdef.Patch) error {
	sink, _ := b.ports[ci].(*onOffSink)
	if sink == nil {
		return fmt.Errorf("hamapping: %s: OnOff has no row port", quoted(b.key))
	}
	s, err := device.ServerOf[onoffdef.Server](b.target)
	if err != nil {
		return err
	}
	if err := s.Set(ctx, p); err != nil {
		return err
	}
	sink.mu.Lock()
	defer sink.mu.Unlock()
	sink.known = true
	if sink.asked != nil && p.OnOff != nil && *sink.asked == *p.OnOff {
		sink.asked = nil
	}
	return nil
}

// rowPortsOnOffNone takes an applied state the row maps to no OnOff: the
// attribute cannot be null and keeps its value, which is not known any more. A
// state that does not carry the value says nothing about it.
func (b *binding) rowPortsOnOffNone(_ context.Context, ci int, st *model.State) (any, error) {
	if _, ok := lookupState(*st, fromState); ok {
		if sink, _ := b.ports[ci].(*onOffSink); sink != nil {
			sink.forget()
		}
	}
	return nil, nil
}

// forget marks OnOff as not known.
func (s *onOffSink) forget() {
	s.mu.Lock()
	s.known = false
	s.mu.Unlock()
}

// SetOnOff implements onoffdef.Sink: the row's On or Off handle command is
// emitted; one that reaches no one or that the consumer refuses is refused,
// and the server keeps its state. A value the server serves already is no command, unless the
// entity's state is not known, or has not confirmed the opposite command before
// it: that one may still be on its way.
func (s *onOffSink) SetOnOff(ctx context.Context, on bool) error {
	srv, err := device.ServerOf[onoffdef.Server](s.b.target)
	if err != nil {
		return err
	}
	served := srv.Get(ctx).OnOff
	s.mu.Lock()
	before := s.asked
	if s.known && served == on && (before == nil || *before == on) {
		s.mu.Unlock()
		return nil
	}
	s.asked = &on // before the callback, which may apply the confirming state
	s.mu.Unlock()
	name := "Off"
	if on {
		name = "On"
	}
	err = s.b.act(ctx, s.ci, name)
	if err == nil {
		return nil
	}
	s.mu.Lock()
	s.asked = before
	s.mu.Unlock()
	return s.b.unhanded(s.ci, err, contract.StatusInvalidCommand, name)
}

// fanSource is FanControl's row port, fancontroldef.Declare.StateSource
// (go-fabric cluster/spec/fancontrol/server_gen.go:273-291,349-350 @v0.52.0),
// on which the kit hands the cluster to its fan server (go-fabric
// device/defaults_ports.go:90-119 @v0.52.0): the server reads every attribute
// but its configuration from FanState at every read and stores none (go-fabric
// cluster/fan/fancontrol_server.go:200-242 @v0.52.0). A controller's write is
// resolved by the server first — the deprecated FanMode On to High, Smart to
// Auto or High, a mode the sequence does not offer and a RockSetting outside
// RockSupport refused — then put to the row's write veto (Declare.OnWrite),
// which emits the command, and only then handed to ApplyFanSettings, the rock,
// wind and airflow settings too (go-fabric
// cluster/fan/fancontrol_server.go:273-369,419-451,720-726 @v0.52.0). The port
// holds what it is handed until Home Assistant's next state, which then wins. A
// state Home Assistant reports reaches the bridge through OnMatterValueChanged,
// which the server forwards (go-fabric cluster/fan/fancontrol_server.go:728-744
// @v0.52.0).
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
