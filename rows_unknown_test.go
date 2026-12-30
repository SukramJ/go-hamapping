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

// TestUnknownIsUnreachable: a binary_sensor is unreachable while its state is
// unknown, from its first state on, and reachable again with the next known
// one.
func TestUnknownIsUnreachable(t *testing.T) {
	binary := func(class string) model.Entity {
		return entity("e", hacatalog.PlatformBinarySensor, model.Description{DeviceClass: model.DeviceClass(class)})
	}
	for name, c := range map[string]struct {
		e     model.Entity
		known string
	}{
		"contact":   {binary("door"), "off"},
		"occupancy": {binary("occupancy"), "off"},
		"leak":      {binary("moisture"), "off"},
		"smoke":     {binary("smoke"), "off"},
		"co":        {binary("carbon_monoxide"), "off"},
	} {
		t.Run(name, func(t *testing.T) {
			r := serve(t, c.e)
			want := func(step string, reachable bool) {
				t.Helper()
				if got := r.reachable("e"); got != reachable {
					t.Errorf("%s: Reachable %v, want %v", step, got, reachable)
				}
			}
			r.apply("e", value("unknown"))
			want("first state unknown", false)
			r.apply("e", value(c.known))
			want("known", true)
			r.restart("e", map[string]any{"state": c.known}, map[string]any{"state": "unknown"})
			want("unknown after an outage", false)
			r.apply("e", value(c.known))
			want("known again", true)
			r.apply("e", on(map[string]any{"other": 1}))
			want("a state that does not say", true)
		})
	}
}

// TestUnknownStaysReachable: an unknown state says nothing against an entity
// whose attributes can be null, one whose state is the time of its last press,
// or one that is there to be operated and keeps its last value.
func TestUnknownStaysReachable(t *testing.T) {
	for name, e := range map[string]model.Entity{
		"cover":   entity("e", hacatalog.PlatformCover, model.Description{}),
		"valve":   entity("e", hacatalog.PlatformValve, model.Description{}),
		"lock":    entity("e", hacatalog.PlatformLock, model.Description{}),
		"sensor":  entity("e", hacatalog.PlatformSensor, model.Description{DeviceClass: "temperature", Unit: "°C"}),
		"button":  entity("e", hacatalog.PlatformButton, model.Description{}),
		"event":   entity("e", hacatalog.PlatformEvent, model.Description{DeviceClass: "button"}),
		"scene":   entity("e", hacatalog.PlatformScene, model.Description{}),
		"switch":  entity("e", hacatalog.PlatformSwitch, model.Description{}),
		"light":   entity("e", hacatalog.PlatformLight, model.Description{}),
		"fan":     entity("e", hacatalog.PlatformFan, model.Description{}),
		"climate": entity("e", hacatalog.PlatformClimate, model.Description{Unit: "°C", Extra: map[string]any{"modes": []string{"off", "heat"}}}),
		"vacuum":  entity("e", hacatalog.PlatformVacuum, model.Description{Extra: map[string]any{"supported_features": []string{"START"}}}),
		"select":  entity("e", hacatalog.PlatformSelect, model.Description{Options: &model.Enum{Codes: []string{"a", "b"}}}),
	} {
		t.Run(name, func(t *testing.T) {
			r := serve(t, e)
			r.apply("e", value("unknown"))
			if !r.reachable("e") {
				t.Error("unreachable")
			}
		})
	}
}
