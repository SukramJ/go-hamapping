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
	doorlockdef "thingfabric.dev/go-fabric/cluster/spec/doorlock"
	levelcontroldef "thingfabric.dev/go-fabric/cluster/spec/levelcontrol"
	modeselectdef "thingfabric.dev/go-fabric/cluster/spec/modeselect"
	onoffdef "thingfabric.dev/go-fabric/cluster/spec/onoff"
	thermostatdef "thingfabric.dev/go-fabric/cluster/spec/thermostat"
	"thingfabric.dev/go-fabric/contract"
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

// TestConsumerRefusesAnUnlock: the lock answers FAILURE, also where the error
// carries another status, and stays as Home Assistant reported it.
func TestConsumerRefusesAnUnlock(t *testing.T) {
	r := serve(t, entity("lock", hacatalog.PlatformLock, model.Description{}))
	r.apply("lock", value("LOCKED"))
	asked := r.refuseWith(contract.StatusError{Status: contract.StatusBusy})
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
