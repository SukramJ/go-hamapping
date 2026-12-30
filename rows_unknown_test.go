// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 The go-hamapping Authors.

package hamapping_test

import (
	"fmt"
	"testing"

	hacatalog "sukramj.dev/go-ha-catalog"
	"sukramj.dev/go-hamqtt/model"
	levelcontroldef "thingfabric.dev/go-fabric/cluster/spec/levelcontrol"
	valvedef "thingfabric.dev/go-fabric/cluster/spec/valveconfigurationandcontrol"
	windowcoveringdef "thingfabric.dev/go-fabric/cluster/spec/windowcovering"
)

// restart applies what an integration that restarts reports for an
// entity whose last state was last: last, unavailable, unknown.
func (r *rig) restart(key string, last, unknown map[string]any) {
	r.t.Helper()
	r.apply(key, on(last))
	r.apply(key, model.State{Value: "unavailable"})
	r.apply(key, on(unknown))
}

// TestCoverStateNotKnown: a cover whose state is unknown has no lift and no
// tilt position, with and without SET_POSITION; a position the state
// carries all the same is served.
func TestCoverStateNotKnown(t *testing.T) {
	for _, features := range []int{3, 15, 255} { // OPEN|CLOSE; with SET_POSITION|STOP; with every tilt feature
		t.Run(fmt.Sprint(features), func(t *testing.T) {
			r := serve(t, cover("garage", features))
			read := func() windowcoveringdef.State {
				st, _ := windowcoveringdef.StateFrom(r.values("cover", windowcoveringdef.ClusterID))
				return st
			}
			closed := map[string]any{"state": "closed"}
			if features != 3 {
				closed["current_position"] = 0
			}
			if features == 255 {
				closed["current_tilt_position"] = 0
			}
			r.apply("cover", on(closed))
			if st := read(); deref(st.CurrentPositionLiftPercent100ths) != any(uint16(10000)) {
				t.Fatalf("closed: lift %v, want 10000", deref(st.CurrentPositionLiftPercent100ths))
			}
			r.restart("cover", closed, map[string]any{"state": "unknown"})
			st := read()
			for name, p := range map[string]*uint16{
				"CurrentPositionLiftPercent100ths": st.CurrentPositionLiftPercent100ths,
				"TargetPositionLiftPercent100ths":  st.TargetPositionLiftPercent100ths,
				"CurrentPositionTiltPercent100ths": st.CurrentPositionTiltPercent100ths,
				"TargetPositionTiltPercent100ths":  st.TargetPositionTiltPercent100ths,
			} {
				if p != nil {
					t.Errorf("unknown: %s %d, want null", name, *p)
				}
			}
			r.apply("cover", on(map[string]any{"state": "unknown", "current_position": 40}))
			if st := read(); deref(st.CurrentPositionLiftPercent100ths) != any(uint16(6000)) {
				t.Errorf("unknown at position 40: lift %v, want 6000", deref(st.CurrentPositionLiftPercent100ths))
			}
		})
	}
}

// TestValveStateNotKnown: a valve whose state is unknown has neither a
// current nor a target state.
func TestValveStateNotKnown(t *testing.T) {
	r := serve(t, entity("valve", hacatalog.PlatformValve, model.Description{Extra: map[string]any{"supported_features": 3}}))
	r.restart("valve", map[string]any{"state": "closed"}, map[string]any{"state": "unknown"})
	st, _ := valvedef.StateFrom(r.values("valve", valvedef.ClusterID))
	if st.CurrentState != nil {
		t.Errorf("CurrentState %v, want null", *st.CurrentState)
	}
	if st.TargetState != nil {
		t.Errorf("TargetState %v, want null", *st.TargetState)
	}
}

// TestLevelStateNotKnown: a light's or a speaker's CurrentLevel is null while
// the entity's state is unknown and carries no level.
func TestLevelStateNotKnown(t *testing.T) {
	light := func(mode string) model.Entity {
		return entity("e", hacatalog.PlatformLight, model.Description{Extra: map[string]any{"supported_color_modes": []string{mode}}})
	}
	player := func(features ...string) model.Entity {
		return entity("e", "media_player", model.Description{DeviceClass: "speaker", Extra: map[string]any{"supported_features": features}})
	}
	for name, c := range map[string]struct {
		e     model.Entity
		key   string
		value any
	}{
		"dimmable":         {light("brightness"), "brightness", 200},
		"colour":           {light("hs"), "brightness", 200},
		"speaker":          {player("TURN_ON", "TURN_OFF", "VOLUME_SET"), "volume_level", 0.5},
		"fixed volume":     {player("TURN_ON", "TURN_OFF"), "volume_level", 0.5},
		"speaker, no mute": {player("VOLUME_SET"), "volume_level", 0.5},
	} {
		t.Run(name, func(t *testing.T) {
			r := serve(t, c.e)
			known := map[string]any{"state": "on", c.key: c.value}
			r.apply("e", on(known))
			if st, _ := levelcontroldef.StateFrom(r.values("e", levelcontroldef.ClusterID)); st.CurrentLevel == nil {
				t.Fatal("no level while the state carries one")
			}
			r.restart("e", known, map[string]any{"state": "unknown"})
			if st, _ := levelcontroldef.StateFrom(r.values("e", levelcontroldef.ClusterID)); st.CurrentLevel != nil {
				t.Errorf("CurrentLevel %d, want null", *st.CurrentLevel)
			}
		})
	}
}
