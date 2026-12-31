// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 The go-hamapping Authors.

package hamapping_test

import (
	"strings"
	"testing"
	"time"

	"thingfabric.dev/go-fabric/cluster/spec"
	levelcontroldef "thingfabric.dev/go-fabric/cluster/spec/levelcontrol"
	onoffdef "thingfabric.dev/go-fabric/cluster/spec/onoff"
	"thingfabric.dev/go-fabric/datatype"
)

// A level command "with On/Off" that ends at the minimum switches the light
// off, and the switch-off reaches Home Assistant; the plan's own Apply hands
// out nothing. Since go-fabric v0.32.0 the switch arrives as OriginCommand
// (thingfabric/go-fabric#658) and the plain change hook delivers it; against
// v0.31.0 this test is red.
func TestLevelWithOnOffToMinimumDeliversOff(t *testing.T) {
	cases := []struct {
		name string
		cmd  datatype.CommandID
		req  spec.Encodable
	}{
		{"MoveToLevelWithOnOff 0", levelcontroldef.CmdMoveToLevelWithOnOff, levelcontroldef.MoveToLevelWithOnOffRequest{Level: 0, TransitionTime: spec.ValueOf[uint16](0)}},
		{"StepWithOnOff down", levelcontroldef.CmdStepWithOnOff, levelcontroldef.StepWithOnOffRequest{StepMode: levelcontroldef.StepModeDown, StepSize: 254, TransitionTime: spec.ValueOf[uint16](0)}},
		{"MoveWithOnOff down", levelcontroldef.CmdMoveWithOnOff, levelcontroldef.MoveWithOnOffRequest{MoveMode: levelcontroldef.MoveModeDown, Rate: spec.ValueOf[uint8](254)}},
	}
	for _, c := range cases {
		r := serve(t, light("brightness"))
		r.apply("light", on(map[string]any{"state": "ON", "brightness": 128}))
		r.apply("light", on(map[string]any{"state": "OFF"}))
		r.apply("light", on(map[string]any{"state": "ON", "brightness": 128}))
		if echo := r.handedOut(); len(echo) != 0 {
			t.Errorf("Apply echoed %q", echo)
		}
		r.invoke("light", levelcontroldef.ClusterID, c.cmd, c.req)
		_ = r.site.Step(r.ctx, 0)
		got := r.handedOut()
		t.Logf("%s: %q", c.name, got)
		if len(got) == 0 || got[len(got)-1] != ` {"state":"OFF"}` {
			t.Errorf("%s: last command %q, want OFF", c.name, got)
		}
	}
}

// handedOut settles the site and returns every command handed out since
// the last call, as "method payload".
func (r *rig) handedOut() []string {
	r.t.Helper()
	if err := r.site.Settle(r.ctx); err != nil {
		r.t.Fatal(err)
	}
	var out []string
	for {
		select {
		case c := <-r.cmds:
			out = append(out, c.Method+" "+string(c.Payload))
		default:
			return out
		}
	}
}

// A "with On/Off" command to the level the light already holds switches it on
// without a level change; the switch-on is handed out.
func TestLevelWithOnOffSameLevelDeliversOn(t *testing.T) {
	r := serve(t, light("brightness"))
	r.apply("light", on(map[string]any{"state": "ON", "brightness": 128}))
	r.apply("light", on(map[string]any{"state": "OFF", "brightness": 128}))
	if echo := r.handedOut(); len(echo) != 0 {
		t.Fatalf("Apply echoed %q", echo)
	}
	lvl, _ := levelcontroldef.StateFrom(r.values("light", levelcontroldef.ClusterID))
	if lvl.CurrentLevel == nil {
		t.Fatal("no CurrentLevel")
	}
	r.invoke("light", levelcontroldef.ClusterID, levelcontroldef.CmdMoveToLevelWithOnOff, levelcontroldef.MoveToLevelWithOnOffRequest{Level: *lvl.CurrentLevel, TransitionTime: spec.ValueOf[uint16](0)})
	_ = r.site.Step(r.ctx, 0)
	got := r.handedOut()
	if len(got) == 0 || !strings.Contains(got[len(got)-1], `"state":"ON"`) {
		t.Fatalf("same-level MoveToLevelWithOnOff handed out %q, want ON", got)
	}
}

// Off is the last command of a light a level command switches off, whatever
// moved with the level: over a transition, with the colour temperature coupled
// to the level, and where an Off ends a running transition. A brightness or a
// colour temperature handed out after it, which says ON, would switch the light
// on again.
func TestSwitchOffIsTheLastCommand(t *testing.T) {
	couple := levelcontroldef.OptionsCoupleColorTempToLevel
	to := func(level uint8, tenths uint16) spec.Encodable {
		return levelcontroldef.MoveToLevelWithOnOffRequest{Level: level, TransitionTime: spec.ValueOf(tenths), OptionsMask: couple, OptionsOverride: couple}
	}
	for _, c := range []struct {
		name, mode string
		tenths     uint16
		offAfter   time.Duration
	}{
		{"at once", "color_temp", 0, 0},
		{"over a transition", "color_temp", 20, 0},
		{"a dimmable light over a transition", "brightness", 20, 0},
		{"Off during the transition", "color_temp", 100, 3 * time.Second},
	} {
		t.Run(c.name, func(t *testing.T) {
			r := serve(t, light(c.mode))
			r.apply("light", on(map[string]any{"state": "ON", "brightness": 200, "color_temp": 300}))
			r.handedOut()
			if c.offAfter > 0 {
				r.invoke("light", levelcontroldef.ClusterID, levelcontroldef.CmdMoveToLevelWithOnOff, to(20, c.tenths))
				if err := r.site.Advance(r.ctx, c.offAfter); err != nil {
					t.Fatal(err)
				}
				r.invoke("light", onoffdef.ClusterID, onoffdef.CmdOff, nil)
			} else {
				r.invoke("light", levelcontroldef.ClusterID, levelcontroldef.CmdMoveToLevelWithOnOff, to(0, c.tenths))
			}
			if err := r.site.Advance(r.ctx, 15*time.Second); err != nil {
				t.Fatal(err)
			}
			got := r.handedOut()
			t.Logf("%q", got)
			if len(got) == 0 || got[len(got)-1] != ` {"state":"OFF"}` {
				t.Errorf("last command of %q, want OFF", got)
			}
		})
	}
}
