// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package hamapping

import (
	"context"
	"errors"
	"testing"

	"sukramj.dev/go-hamqtt/model"
	"thingfabric.dev/go-fabric/datatype"
)

// TestApplyClampsToTheConstraint: a reading beyond what go-fabric accepts
// for the attribute is set at the bound it passed, never at the nullable
// sentinel or a bound outside the constraint, so go-fabric takes it
// (HM-P0-bound-07, decision 94).
func TestApplyClampsToTheConstraint(t *testing.T) {
	plans, refused := fzPlans()
	type valuer interface {
		AttributeValues() map[datatype.AttributeID]any
	}
	cases := []struct {
		row  string
		in   float64
		want any // MeasuredValue (attribute 0), or nil for "set, unchecked"
	}{
		{"sensor/temperature", -400, int16(-32767)},
		{"sensor/temperature", 1000, int16(32767)},
		{"sensor/temperature", -1e300, int16(-32767)},
		{"sensor/pressure", -1e9, int16(-32767)},
		{"sensor/pressure", -9.223372e18, int16(-32767)},
		{"sensor/apparent_power", 9.223372e18, nil},
		{"sensor/power", 1e19, nil},
		{"sensor/power", -1e300, nil},
		{"sensor/energy", 1e12, nil},
		{"sensor/humidity", 1e9, nil},
	}
	for _, c := range cases {
		p, ok := plans[c.row]
		if !ok {
			t.Fatalf("%s: no plan (%v)", c.row, refused[c.row])
		}
		key := p.Endpoints[0].Key
		patches := p.Apply(context.Background(), key, model.State{Value: c.in, Available: true})
		if len(patches) == 0 {
			t.Fatalf("%s %v: no patch", c.row, c.in)
		}
		for _, patch := range patches {
			if patch.Err != nil && !errors.Is(patch.Err, errNoEndpoint) {
				t.Errorf("%s %v: %s: %v", c.row, c.in, patch.Cluster, patch.Err)
			}
		}
		if c.want == nil {
			continue
		}
		var v valuer
		for _, patch := range patches {
			if pv, isV := patch.Value.(valuer); isV && (patch.Cluster == "TemperatureMeasurement" || patch.Cluster == "PressureMeasurement") {
				v = pv
			}
		}
		if v == nil {
			t.Fatalf("%s: no measurement patch in %d", c.row, len(patches))
		}
		if got := v.AttributeValues()[0]; got != c.want {
			t.Errorf("%s %v: MeasuredValue %#v, want %#v", c.row, c.in, got, c.want)
		}
	}
}

// TestApplyKeepsSetpointsWithinTheirLimits: a setpoint beyond the
// thermostat's limits (a target above Home Assistant's own max_temp) is set
// at the limit instead of being refused by go-fabric (the fuzz-smoke
// crasher of the phase-0 pull request; decision 94).
func TestApplyKeepsSetpointsWithinTheirLimits(t *testing.T) {
	plans, refused := fzPlans()
	p, ok := plans["climate/air_conditioner"]
	if !ok {
		t.Fatalf("no plan (%v)", refused["climate/air_conditioner"])
	}
	key := p.Endpoints[0].Key
	for _, v := range []map[string]any{{"target_temp_low": 48}, {"target_temp_high": -40}, {"temperature": 1e6}, {"temperature": -1e6}} {
		for _, patch := range p.Apply(context.Background(), key, model.State{Value: v, Available: true}) {
			if patch.Err != nil && !errors.Is(patch.Err, errNoEndpoint) {
				t.Errorf("%v: %s: %v", v, patch.Cluster, patch.Err)
			}
		}
	}
}
