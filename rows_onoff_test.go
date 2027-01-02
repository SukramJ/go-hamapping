// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 The go-hamapping Authors.

package hamapping_test

import (
	"context"
	"testing"
	"time"

	hacatalog "sukramj.dev/go-ha-catalog"
	"sukramj.dev/go-hamqtt/model"
	"thingfabric.dev/go-fabric/cluster/spec"
	onoffdef "thingfabric.dev/go-fabric/cluster/spec/onoff"
	"thingfabric.dev/go-fabric/contract"
	"thingfabric.dev/go-fabric/datatype"
	"thingfabric.dev/go-fabric/device"
	"thingfabric.dev/go-fabric/fabrictest"
)

// switched are the entities a controller's On and Off reach by their command
// binding, with the payloads of both.
var switched = map[string]struct {
	e       model.Entity
	on, off string
}{
	"switch": {entity("e", hacatalog.PlatformSwitch, model.Description{}), "ON", "OFF"},
	"light":  {entity("e", hacatalog.PlatformLight, model.Description{}), `{"state":"ON"}`, `{"state":"OFF"}`},
}

// onOff invokes a command of e's OnOff cluster.
func (r *rig) onOff(cmd datatype.CommandID) error {
	_, err := fabrictest.Invoke(r.ctx, r.pair, r.ep("e"), spec.CustomRequest{Cluster: onoffdef.ClusterID, Command: cmd})
	return err
}

// served is the OnOff the device holds.
func (r *rig) served() bool {
	r.t.Helper()
	s, err := device.ServerOf[onoffdef.Server](r.plan.DeviceFor("e"))
	if err != nil {
		r.t.Fatal(err)
	}
	return s.Get(r.ctx).OnOff
}

// TestOnOffKeepsItsValue: a command hands out what the controller asked for,
// also when a state of the entity is applied while the command before it is
// still being handed out.
func TestOnOffKeepsItsValue(t *testing.T) {
	for name, c := range switched {
		t.Run(name, func(t *testing.T) {
			r := serve(t, c.e)
			r.apply("e", value("off"))
			entered, release := make(chan struct{}), make(chan struct{})
			first := true
			r.plan.OnChange(func(_ context.Context, cmd model.Command) error {
				if first { // the calls come one after another
					first = false
					close(entered)
					<-release
				}
				r.cmds <- cmd
				return nil
			})
			// Past the wire: a session's commands wait for the callback.
			srv := r.plan.DeviceFor("e").Server(onoffdef.ClusterID)
			done := make(chan error, 2)
			invoke := func(cmd datatype.CommandID) {
				_, err := srv.MatterInvoke(r.ctx, cmd, nil)
				done <- err
			}
			go invoke(onoffdef.CmdOn)
			<-entered
			go invoke(onoffdef.CmdOff)
			for end := time.Now().Add(5 * time.Second); r.served() && time.Now().Before(end); {
				time.Sleep(time.Millisecond)
			}
			r.apply("e", value("on"))
			close(release)
			for range 2 {
				if err := <-done; err != nil {
					t.Fatal(err)
				}
			}
			expect(t, r.command(), "", c.on)
			expect(t, r.command(), "", c.off)
			r.noMore()
		})
	}
}

// TestOnOffStateNotKnown: a command equal to the served OnOff is handed out
// while the entity's state is not known, and is none while it is.
func TestOnOffStateNotKnown(t *testing.T) {
	for name, c := range switched {
		t.Run(name, func(t *testing.T) {
			r := serve(t, c.e)
			invoke := func(cmd datatype.CommandID) {
				t.Helper()
				if err := r.onOff(cmd); err != nil {
					t.Fatal(err)
				}
			}
			invoke(onoffdef.CmdOff)
			expect(t, r.command(), "", c.off) // no state yet
			r.apply("e", value("unknown"))
			invoke(onoffdef.CmdOff)
			expect(t, r.command(), "", c.off)
			r.apply("e", value("off")) // confirms it
			r.apply("e", value("on"))
			invoke(onoffdef.CmdOn)
			r.noMore()
			r.apply("e", model.State{Value: "unavailable"})
			invoke(onoffdef.CmdOn)
			expect(t, r.command(), "", c.on)
			r.restart("e", map[string]any{"state": "on"}, map[string]any{"state": "unknown"})
			invoke(onoffdef.CmdOn)
			expect(t, r.command(), "", c.on)
			r.apply("e", value("on"))
			r.apply("e", on(map[string]any{"other": 1})) // says nothing about the state
			invoke(onoffdef.CmdOn)
			r.noMore()
		})
	}
}

// TestOnOffNotConfirmed: a state from before a command does not make the
// opposite command one without effect; the state that confirms the command
// does.
func TestOnOffNotConfirmed(t *testing.T) {
	for name, c := range switched {
		t.Run(name, func(t *testing.T) {
			r := serve(t, c.e)
			r.apply("e", value("off"))
			if err := r.onOff(onoffdef.CmdOn); err != nil {
				t.Fatal(err)
			}
			expect(t, r.command(), "", c.on)
			r.apply("e", value("off")) // from before the On
			if err := r.onOff(onoffdef.CmdOff); err != nil {
				t.Fatal(err)
			}
			expect(t, r.command(), "", c.off)
			r.apply("e", value("off"))
			if err := r.onOff(onoffdef.CmdOff); err != nil {
				t.Fatal(err)
			}
			r.noMore()
		})
	}
}

// TestOnOffUndelivered: an On that reaches no one, without an OnChange or after
// Close, is refused, and the device stays off.
func TestOnOffUndelivered(t *testing.T) {
	for name, c := range switched {
		for how, stop := range map[string]func(*rig){
			"no OnChange": func(r *rig) { r.plan.OnChange(nil) },
			"closed":      func(r *rig) { r.plan.Close() },
		} {
			t.Run(name+" "+how, func(t *testing.T) {
				r := serve(t, c.e)
				r.apply("e", value("off"))
				stop(r)
				if s := statusOf(r.onOff(onoffdef.CmdOn)); s != contract.StatusInvalidCommand {
					t.Errorf("status %v, want INVALID_COMMAND", s)
				}
				if r.served() {
					t.Error("on, though the command reached no one")
				}
			})
		}
	}
}
