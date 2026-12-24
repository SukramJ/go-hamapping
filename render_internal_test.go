// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 The go-hamapping Authors.

package hamapping

import "testing"

// A JSON field the request leaves out is left out of the payload; a field that
// is there but does not render fails the whole payload, so no command goes out
// in part.
func TestRenderFieldThatDoesNotRender(t *testing.T) {
	r := &rows[0]
	b := &binding{row: r, entity: fzEntity(r), key: "render"}
	cmd := &commandSpec{Kind: "handle", JSON: []fieldSpec{
		{Key: "brightness", Value: valueSpec{Field: "Level", Enum: map[int64]string{1: "low"}}},
		{Key: "state", Value: valueSpec{Const: "ON", HasConst: true}},
	}}
	for _, tc := range []struct {
		name   string
		fields map[string]any
		want   string
		ok     bool
	}{
		{"absent", map[string]any{}, `{"state":"ON"}`, true},
		{"renders", map[string]any{"Level": 1}, `{"brightness":"low","state":"ON"}`, true},
		{"does not render", map[string]any{"Level": 7}, "", false},
	} {
		got, ok := b.render(cmd, func(n string) (any, bool) { v, there := tc.fields[n]; return v, there })
		if ok != tc.ok || string(got) != tc.want {
			t.Errorf("%s: %q %v, want %q %v", tc.name, got, ok, tc.want, tc.ok)
		}
	}
}
