// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 The go-hamapping Authors.

package gen

import (
	"math"
	"reflect"
	"testing"
)

// TestLiteralIntegerWidths: YAML hands a number over as int, int64 or uint64
// depending on the host's int width and the value; every form reads the same
// literal, and a value the target type cannot hold is refused instead of
// wrapping (a 32-bit host refused int64 before).
func TestLiteralIntegerWidths(t *testing.T) {
	g := &gen{imports: map[string]string{}}
	cases := []struct {
		t    reflect.Type
		v    any
		want string
	}{
		{reflect.TypeFor[int64](), int(7), "int64(7)"},
		{reflect.TypeFor[int64](), int64(-1 << 62), "int64(-4611686018427387904)"},
		{reflect.TypeFor[int64](), uint64(1 << 62), "int64(4611686018427387904)"},
		{reflect.TypeFor[uint64](), uint64(math.MaxUint64), "uint64(18446744073709551615)"},
		{reflect.TypeFor[int16](), int64(-32768), "int16(-32768)"},
		{reflect.TypeFor[uint8](), float64(255), "uint8(255)"},
		{reflect.TypeFor[float64](), int64(3), "float64(3)"},
	}
	for _, c := range cases {
		got, err := g.literal(c.t, c.v)
		if err != nil || got != c.want {
			t.Errorf("literal(%s, %#v) = %q, %v; want %q", c.t, c.v, got, err, c.want)
		}
	}
	refused := []struct {
		t reflect.Type
		v any
	}{
		{reflect.TypeFor[int16](), int(32768)},
		{reflect.TypeFor[int16](), int64(-32769)},
		{reflect.TypeFor[uint8](), int(-1)},
		{reflect.TypeFor[uint8](), int64(256)},
		{reflect.TypeFor[int64](), uint64(math.MaxInt64 + 1)},
		{reflect.TypeFor[uint32](), uint64(1 << 32)},
		{reflect.TypeFor[int8](), float64(1.5)},
		{reflect.TypeFor[int64](), float64(1 << 63)},
		{reflect.TypeFor[uint16](), float64(-1)},
	}
	for _, c := range refused {
		if got, err := g.literal(c.t, c.v); err == nil {
			t.Errorf("literal(%s, %#v) = %q; want an error", c.t, c.v, got)
		}
	}
}
