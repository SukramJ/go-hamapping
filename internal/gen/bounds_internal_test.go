// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 The go-hamapping Authors.

package gen

import (
	"reflect"
	"testing"

	"thingfabric.dev/go-fabric/cluster/spec"
)

// TestIntBounds: the range read from go-fabric's definition is the width less a
// nullable type's null value, narrowed by a numeric constraint; a bound naming
// another attribute is left to the width.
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
		d, ok := tableDefs(t)[c.cluster]
		if !ok {
			t.Fatalf("no def %s", c.cluster)
		}
		lo, hi, ok := d.intBounds(c.attr, c.t)
		if !ok || lo.String() != c.lo || hi.String() != c.hi {
			t.Errorf("%s.%s: %v..%v, %v; want %s..%s", c.cluster, c.attr, lo, hi, ok, c.lo, c.hi)
		}
	}
	for _, c := range []struct {
		name string
		expr spec.BoundExpr
		want string
	}{
		{"-2^62", op(spec.BoundPow, num(-2), num(62)), "-4611686018427387904"},
		{"2^62 - 1", op(spec.BoundSub, op(spec.BoundPow, num(2), num(62)), num(1)), "4611686018427387903"},
		{"x + 1", op(spec.BoundAdd, spec.BoundExpr{Op: spec.BoundRef, Ref: "x"}, num(1)), ""},
		{"2 * 3 + 1", op(spec.BoundAdd, op(spec.BoundMul, num(2), num(3)), num(1)), "7"},
		{"1 / 0", op(spec.BoundDiv, num(1), num(0)), ""},
	} {
		r, ok := evalBound(reflect.ValueOf(c.expr))
		got := ""
		if ok {
			got = r.RatString()
		}
		if got != c.want {
			t.Errorf("%s = %q; want %q", c.name, got, c.want)
		}
	}
}

func num(n float64) spec.BoundExpr { return spec.BoundExpr{Op: spec.BoundNumber, Num: n} }

func op(o spec.BoundOp, args ...spec.BoundExpr) spec.BoundExpr {
	return spec.BoundExpr{Op: o, Args: args}
}

// TestBoundOps: the operators read by value are go-fabric's, and a bound
// whose expression has another form is not read as a bound without one.
func TestBoundOps(t *testing.T) {
	for got, want := range map[spec.BoundOp]spec.BoundOp{
		boundNumber: spec.BoundNumber, boundRef: spec.BoundRef, boundAdd: spec.BoundAdd, boundSub: spec.BoundSub,
		boundMul: spec.BoundMul, boundDiv: spec.BoundDiv, boundPow: spec.BoundPow,
	} {
		if got != want {
			t.Errorf("operator %d is go-fabric's %d", got, want)
		}
	}
	defer func() {
		if recover() == nil {
			t.Error("an expression as text is read as a bound without one")
		}
	}()
	boundValue(reflect.ValueOf(&struct {
		Int       int64
		Ref, Expr string
	}{Expr: "1"}))
}

// TestUnheld: a bound the generated code does not hold is named by side: an
// expression with a reference, a dotted reference, a constraint of parts, and
// every bound of a float; a numeric bound and a plain reference are held.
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
		d, ok := tableDefs(t)[c.cluster]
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
		if lo, hi, why := tableDefs(t)[c.cluster].unheld(c.attr, f32, none); lo || hi {
			t.Errorf("%s.%s without its peers: %v %v (%s)", c.cluster, c.attr, lo, hi, why)
		}
	}
	// A constraint of parts narrows nothing: go-fabric reads the parts only.
	if lo, hi, ok := tableDefs(t)["IlluminanceMeasurement"].intBounds("MeasuredValue", u16); !ok || lo.String() != "0" || hi.String() != "65534" {
		t.Errorf("illuminance: %v..%v %v", lo, hi, ok)
	}
	// go-fabric raises an integer to an exponent up to 256 exactly.
	for _, c := range []struct {
		name string
		expr spec.BoundExpr
		want bool
	}{
		{"2^256", op(spec.BoundPow, num(2), num(256)), true},
		{"2^257", op(spec.BoundPow, num(2), num(257)), false},
		{"0.5^2", op(spec.BoundPow, num(0.5), num(2)), false},
		{"1/2", op(spec.BoundDiv, num(1), num(2)), true},
		{"maxOf(1, 2)", op(spec.BoundMax, num(1), num(2)), false},
		{"x", spec.BoundExpr{Op: spec.BoundRef, Ref: "x"}, false},
		{"unresolved", spec.BoundExpr{Op: spec.BoundUnresolved}, false},
	} {
		if _, ok := evalBound(reflect.ValueOf(c.expr)); ok != c.want {
			t.Errorf("%s: %v; want %v", c.name, ok, c.want)
		}
	}
}
