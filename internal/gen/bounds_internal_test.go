// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package gen

import (
	"encoding/json"
	"reflect"
	"testing"
)

// TestIntBounds: the range read from go-fabric's definition is the width
// less a nullable type's null value, narrowed by a numeric constraint; a
// bound naming another attribute is left to the width (HM-P0-bound-07).
func TestIntBounds(t *testing.T) {
	cases := []struct {
		cluster, attr string
		t             reflect.Type
		lo, hi        string
	}{
		{"PressureMeasurement", "MeasuredValue", reflect.TypeFor[int16](), "-32767", "32767"},
		{"ElectricalPowerMeasurement", "ApparentPower", reflect.TypeFor[int64](), "-4611686018427387904", "4611686018427387904"},
	}
	for _, c := range cases {
		d, ok := defs[c.cluster]
		if !ok {
			t.Fatalf("no def %s", c.cluster)
		}
		lo, hi, ok := d.intBounds(c.attr, c.t)
		if !ok || lo.String() != c.lo || hi.String() != c.hi {
			t.Errorf("%s.%s: %v..%v, %v; want %s..%s", c.cluster, c.attr, lo, hi, ok, c.lo, c.hi)
		}
	}
	for expr, want := range map[string]string{
		`{"type":"^","lhs":-2,"rhs":62}`:                             "-4611686018427387904",
		`{"type":"-","lhs":{"type":"^","lhs":2,"rhs":62},"rhs":1}`:   "4611686018427387903",
		`{"type":"+","lhs":{"type":"reference","name":"x"},"rhs":1}`: "",
		`{"type":"/","lhs":1,"rhs":0}`:                               "",
	} {
		r, ok := evalBound(json.RawMessage(expr))
		got := ""
		if ok {
			got = r.RatString()
		}
		if got != want {
			t.Errorf("evalBound(%s) = %q; want %q", expr, got, want)
		}
	}
}

// TestUnheld: a bound the generated code does not hold is named by side
// (HM-P1-bound-53): an expression with a reference, a dotted reference, a
// constraint of parts, and every bound of a float; a numeric bound and a
// plain reference are held.
func TestUnheld(t *testing.T) {
	u16, f32, i16 := reflect.TypeFor[uint16](), reflect.TypeFor[float32](), reflect.TypeFor[int16]()
	cases := []struct {
		cluster, attr string
		t             reflect.Type
		lo, hi        bool
	}{
		{"Switch", "CurrentPosition", reflect.TypeFor[uint8](), false, true},
		{"SoilMeasurement", "SoilMoistureMeasuredValue", reflect.TypeFor[uint8](), true, true},
		{"IlluminanceMeasurement", "MeasuredValue", u16, true, true},
		{"CarbonDioxideConcentrationMeasurement", "MeasuredValue", f32, true, true},
		{"PressureMeasurement", "MeasuredValue", i16, false, false},
		{"ColorControl", "ColorTemperatureMireds", u16, false, false},
	}
	for _, c := range cases {
		d, ok := defs[c.cluster]
		if !ok {
			t.Fatalf("no def %s", c.cluster)
		}
		lo, hi, why := d.unheld(c.attr, c.t, func(string) bool { return true })
		if lo != c.lo || hi != c.hi {
			t.Errorf("%s.%s: %v %v (%s); want %v %v", c.cluster, c.attr, lo, hi, why, c.lo, c.hi)
		}
	}
	// A reference to a peer the row never gives a value holds vacuously:
	// go-fabric cannot evaluate it and lets the value pass.
	none := func(string) bool { return false }
	for _, c := range []struct{ cluster, attr string }{{"Switch", "CurrentPosition"}, {"CarbonDioxideConcentrationMeasurement", "MeasuredValue"}} {
		if lo, hi, why := defs[c.cluster].unheld(c.attr, f32, none); lo || hi {
			t.Errorf("%s.%s without its peers: %v %v (%s)", c.cluster, c.attr, lo, hi, why)
		}
	}
	// A constraint of parts narrows nothing: go-fabric reads the parts only.
	if lo, hi, ok := defs["IlluminanceMeasurement"].intBounds("MeasuredValue", u16); !ok || lo.String() != "0" || hi.String() != "65534" {
		t.Errorf("illuminance: %v..%v %v", lo, hi, ok)
	}
	// go-fabric raises an integer to an exponent up to 256 exactly.
	for expr, want := range map[string]bool{
		`{"type":"^","lhs":2,"rhs":256}`:  true,
		`{"type":"^","lhs":2,"rhs":257}`:  false,
		`{"type":"^","lhs":0.5,"rhs":2}`:  false,
		`{"type":"/","lhs":1,"rhs":2}`:    true,
		`{"type":"maxOf","args":[1,2]}`:   false,
		`{"type":"reference","name":"x"}`: false,
	} {
		if _, ok := evalBound(json.RawMessage(expr)); ok != want {
			t.Errorf("evalBound(%s): %v; want %v", expr, ok, want)
		}
	}
}
