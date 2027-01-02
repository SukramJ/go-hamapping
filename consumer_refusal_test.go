// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 The go-hamapping Authors.

package hamapping_test

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	hacatalog "sukramj.dev/go-ha-catalog"
	"sukramj.dev/go-hamqtt/model"
	"thingfabric.dev/go-fabric/cluster/spec"
	colorcontroldef "thingfabric.dev/go-fabric/cluster/spec/colorcontrol"
	doorlockdef "thingfabric.dev/go-fabric/cluster/spec/doorlock"
	levelcontroldef "thingfabric.dev/go-fabric/cluster/spec/levelcontrol"
	modeselectdef "thingfabric.dev/go-fabric/cluster/spec/modeselect"
	onoffdef "thingfabric.dev/go-fabric/cluster/spec/onoff"
	thermostatdef "thingfabric.dev/go-fabric/cluster/spec/thermostat"
	"thingfabric.dev/go-fabric/contract"
	"thingfabric.dev/go-fabric/datatype"
	"thingfabric.dev/go-fabric/fabrictest"
)

var errAway = errors.New("the source is away")

// refuseWith makes the consumer refuse every command with err; the returned
// function counts what it was asked.
func (r *rig) refuseWith(err error) (asked func() int) {
	n := make(chan struct{}, 64)
	r.plan.OnChange(func(context.Context, model.Command) error { n <- struct{}{}; return err })
	return func() int { return len(n) }
}

// take makes the consumer take every command again.
func (r *rig) take() {
	r.plan.OnChange(func(_ context.Context, c model.Command) error { r.cmds <- c; return nil })
}

// TestConsumerRefusesACommand: the controller hears the status of the error
// the consumer refuses a handled command or a write with, FAILURE without one,
// and the next command is handed out again.
func TestConsumerRefusesACommand(t *testing.T) {
	for _, c := range []struct {
		name string
		err  error
		want contract.Status
	}{
		{"a plain error", errAway, contract.StatusFailure},
		{"a status", contract.StatusError{Status: contract.StatusBusy}, contract.StatusBusy},
		{"a wrapped status", fmt.Errorf("x: %w", contract.StatusError{Status: contract.StatusBusy}), contract.StatusBusy},
		{"a pointer to a status", &contract.StatusError{Status: contract.StatusBusy}, contract.StatusBusy},
		{"a refusal that says success", contract.StatusError{Status: contract.StatusSuccess}, contract.StatusFailure},
	} {
		t.Run(c.name, func(t *testing.T) {
			r := serve(
				t, player("sw", "speaker", "TURN_ON", "TURN_OFF", "VOLUME_SET"),
				entity("sel", hacatalog.PlatformSelect, model.Description{
					Name: model.L("Program"), Options: &model.Enum{Codes: []string{"eco", "normal"}},
				}),
				entity("th", hacatalog.PlatformClimate, model.Description{Extra: thermostats[1].extra}),
				entity("btn", hacatalog.PlatformButton, model.Description{}),
			)
			r.apply("th", on(thermostats[1].state))
			asked := r.refuseWith(c.err)
			r.refused("btn", onoffdef.ClusterID, onoffdef.CmdOn, nil, c.want)
			r.refused("sw", onoffdef.ClusterID, onoffdef.CmdOn, nil, c.want)
			r.refused("sel", modeselectdef.ClusterID, modeselectdef.CmdChangeToMode, modeselectdef.ChangeToModeRequest{NewMode: 1}, c.want)
			r.refusedWrite("th", thermostatdef.ClusterID, thermostatdef.AttrSystemMode, spec.Uint8(uint8(thermostatdef.SystemModeOff)), c.want)
			if n := asked(); n != 4 {
				t.Errorf("the consumer was asked %d times, want 4", n)
			}
			r.take()
			r.invoke("btn", onoffdef.ClusterID, onoffdef.CmdOn, nil)
			r.command()
		})
	}
}

// TestConsumerRefusesAnOn: a refused On leaves the device off, and the same On
// is handed out again once the consumer takes it.
func TestConsumerRefusesAnOn(t *testing.T) {
	for name, c := range switched {
		t.Run(name, func(t *testing.T) {
			r := serve(t, c.e)
			r.apply("e", value("off"))
			r.refuseWith(errAway)
			if s := statusOf(r.onOff(onoffdef.CmdOn)); s != contract.StatusFailure {
				t.Errorf("status %v, want FAILURE", s)
			}
			if r.served() {
				t.Error("on, though the consumer refused")
			}
			r.take()
			if err := r.onOff(onoffdef.CmdOn); err != nil {
				t.Fatal(err)
			}
			expect(t, r.command(), "", c.on)
		})
	}
}

// TestConsumerRefusesAnUnlock: the lock answers with the consumer's status and
// stays as Home Assistant reported it.
func TestConsumerRefusesAnUnlock(t *testing.T) {
	r := serve(t, entity("lock", hacatalog.PlatformLock, model.Description{}))
	r.apply("lock", value("LOCKED"))
	asked := r.refuseWith(errAway)
	_, err := fabrictest.InvokeTimed(r.ctx, r.pair, r.ep("lock"), spec.CustomRequest{
		Cluster: doorlockdef.ClusterID, Command: doorlockdef.CmdUnlockDoor, Fields: doorlockdef.UnlockDoorRequest{},
	})
	if s := statusOf(err); s != contract.StatusFailure {
		t.Errorf("status %v (%v), want FAILURE", s, err)
	}
	if asked() != 1 {
		t.Errorf("the consumer was asked %d times, want once", asked())
	}
	r.wantLockState("lock", new(doorlockdef.LockStateLocked))
}

// TestConsumerRefusesAChange: a level the server has run already is answered
// success whatever the consumer says; the refusal is in the diagnostic record.
func TestConsumerRefusesAChange(t *testing.T) {
	r, n := diagRigWith(t, light("brightness"))
	r.apply("light", on(map[string]any{"state": "ON", "brightness": 128}))
	asked := r.refuseWith(errAway)
	r.invoke("light", levelcontroldef.ClusterID, levelcontroldef.CmdMoveToLevel, levelcontroldef.MoveToLevelRequest{Level: 40, TransitionTime: spec.ValueOf[uint16](0)})
	if asked() != 1 {
		t.Fatalf("the consumer was asked %d times, want once", asked())
	}
	rep, err := n.DiagnoseCommand(r.ctx, r.ep("light"), time.Time{})
	if err != nil {
		t.Fatal(err)
	}
	secs := sectionsOf(rep)
	if len(secs) != 1 || attr(secs[0], "refusal.1.kind") != "consumer-refused" || attr(secs[0], "refusal.1.command") != "CurrentLevel" {
		t.Errorf("sections %+v", secs)
	}
}

// TestConsumerRefusesWhatALevelBrings: the Off of a level command "with On/Off"
// and the colour temperature coupled to a level are asked for, so their refusal
// answers the level command; the level has moved already, and the next Apply
// puts it back.
func TestConsumerRefusesWhatALevelBrings(t *testing.T) {
	couple := levelcontroldef.OptionsCoupleColorTempToLevel
	now := spec.ValueOf[uint16](0)
	for _, c := range []struct {
		name, mode string
		cmd        datatype.CommandID
		req        spec.Encodable
	}{
		{"the Off at the minimum", "brightness", levelcontroldef.CmdMoveToLevelWithOnOff, levelcontroldef.MoveToLevelWithOnOffRequest{Level: 0, TransitionTime: now}},
		{"a coupled colour temperature", "color_temp", levelcontroldef.CmdMoveToLevel, levelcontroldef.MoveToLevelRequest{Level: 40, TransitionTime: now, OptionsMask: couple, OptionsOverride: couple}},
	} {
		t.Run(c.name, func(t *testing.T) {
			r := serve(t, light(c.mode))
			home := on(map[string]any{"state": "ON", "brightness": 200, "color_temp": 300})
			r.apply("light", home)
			level := func() uint8 {
				st, _ := levelcontroldef.StateFrom(r.values("light", levelcontroldef.ClusterID))
				return *st.CurrentLevel
			}
			held := level()
			r.refuseWith(errAway)
			r.refused("light", levelcontroldef.ClusterID, c.cmd, c.req, contract.StatusFailure)
			if level() == held {
				t.Errorf("level %d as before: the documentation says it has moved", held)
			}
			st, _ := onoffdef.StateFrom(r.values("light", onoffdef.ClusterID))
			if !st.OnOff {
				t.Error("off, though the consumer refused")
			}
			r.apply("light", home)
			if got := level(); got != held {
				t.Errorf("level %d after Apply, want %d", got, held)
			}
		})
	}
}

// TestConsumerRefusesASetpoint: the thermostat asks before it stores a
// setpoint, written or raised by a command, so a refused one is not served and
// the same one is handed out again.
func TestConsumerRefusesASetpoint(t *testing.T) {
	for _, c := range thermostats {
		t.Run(c.name, func(t *testing.T) {
			r := serve(t, entity("th", c.p, model.Description{Extra: c.extra}))
			r.apply("th", on(c.state))
			attrID := c.setpoints[0]
			if c.state["state"] == "cool" { // the other one is the server's to hold
				attrID = c.setpoints[len(c.setpoints)-1]
			}
			held := r.setpoint("th", attrID)
			want := held + 100
			asked := r.refuseWith(errAway)
			r.refusedWrite("th", thermostatdef.ClusterID, attrID, spec.Int16(want), contract.StatusFailure)
			r.refused("th", thermostatdef.ClusterID, thermostatdef.CmdSetpointRaiseLower, thermostatdef.SetpointRaiseLowerRequest{Mode: thermostatdef.SetpointRaiseLowerModeBoth, Amount: 10}, contract.StatusFailure)
			if n := asked(); n != 2 {
				t.Errorf("the consumer was asked %d times, want 2", n)
			}
			if got := r.setpoint("th", attrID); got != held {
				t.Errorf("setpoint %d after the refusal, want %d", got, held)
			}
			r.take()
			r.write("th", thermostatdef.ClusterID, attrID, spec.Int16(want))
			r.command()
			r.noMore()
		})
	}
}

func (r *rig) setpoint(key string, id datatype.AttributeID) int16 {
	r.t.Helper()
	st, _ := thermostatdef.StateFrom(r.values(key, thermostatdef.ClusterID))
	if id == thermostatdef.AttrOccupiedCoolingSetpoint {
		return st.OccupiedCoolingSetpoint
	}
	return st.OccupiedHeatingSetpoint
}

// TestConsumerRefusesAColour: the colour a refused command asked for is not
// served, in each colour mode, and the same command is handed out again.
func TestConsumerRefusesAColour(t *testing.T) {
	for _, c := range []struct {
		name string
		cmd  datatype.CommandID
		req  spec.Encodable
	}{
		{"xy", colorcontroldef.CmdMoveToColor, colorcontroldef.MoveToColorRequest{ColorX: 20000, ColorY: 30000}},
		{"hue and saturation", colorcontroldef.CmdMoveToHueAndSaturation, colorcontroldef.MoveToHueAndSaturationRequest{Hue: 40, Saturation: 200}},
		{"colour temperature", colorcontroldef.CmdMoveToColorTemperature, colorcontroldef.MoveToColorTemperatureRequest{ColorTemperatureMireds: 400}},
	} {
		t.Run(c.name, func(t *testing.T) {
			r := serve(t, light("hs", "xy", "color_temp"))
			r.apply("light", on(map[string]any{"state": "ON", "brightness": 128, "color_mode": "color_temp", "color_temp": 250}))
			colour := func() [5]uint16 {
				st, _ := colorcontroldef.StateFrom(r.values("light", colorcontroldef.ClusterID))
				return [5]uint16{st.CurrentX, st.CurrentY, uint16(st.CurrentHue), uint16(st.CurrentSaturation), st.ColorTemperatureMireds}
			}
			asked := r.refuseWith(errAway)
			r.refused("light", colorcontroldef.ClusterID, c.cmd, c.req, contract.StatusFailure)
			held := colour()
			if n := asked(); n != 1 {
				t.Errorf("the consumer was asked %d times, want once", n)
			}
			r.refused("light", colorcontroldef.ClusterID, c.cmd, c.req, contract.StatusFailure)
			if got := colour(); got != held {
				t.Errorf("colour %v after a second refusal, want %v", got, held)
			}
			r.take()
			r.invoke("light", colorcontroldef.ClusterID, c.cmd, c.req)
			r.command()
			r.noMore()
			if got := colour(); got == held {
				t.Errorf("colour %v, as before the command", got)
			}
		})
	}
}

// TestChangeWithoutAConsumer: a colour and a setpoint that reach no one are
// refused, as every other command.
func TestChangeWithoutAConsumer(t *testing.T) {
	th := thermostats[2] // heat
	r := serve(t, light("xy"), entity("th", th.p, model.Description{Extra: th.extra}))
	r.apply("light", on(map[string]any{"state": "ON", "brightness": 128}))
	r.apply("th", on(th.state))
	r.plan.OnChange(nil)
	r.refused("light", colorcontroldef.ClusterID, colorcontroldef.CmdMoveToColor, colorcontroldef.MoveToColorRequest{ColorX: 20000, ColorY: 30000}, contract.StatusInvalidCommand)
	r.refusedWrite("th", thermostatdef.ClusterID, thermostatdef.AttrOccupiedHeatingSetpoint, spec.Int16(2200), contract.StatusConstraintError)
}
