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
