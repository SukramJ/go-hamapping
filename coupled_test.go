package hamapping_test

import (
	"testing"

	"thingfabric.dev/go-fabric/cluster/spec"
	levelcontroldef "thingfabric.dev/go-fabric/cluster/spec/levelcontrol"
)

// HM-P2-cmd-50 (decision 104): a level command "with On/Off" that ends at the
// minimum switches the light off, and the switch-off reaches Home Assistant;
// the plan's own Apply hands out nothing.
func TestLevelWithOnOffToMinimumDeliversOff(t *testing.T) {
	cases := []struct {
		name string
		cmd  uint32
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
