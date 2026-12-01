// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package hamapping

import (
	"fmt"
	"slices"

	"sukramj.dev/go-hamqtt/model"
)

// maxListEntries bounds a list an entity's description carries (an
// Extra key such as hvac_modes or effect_list, the options' codes): an
// entity with a longer one is unmappable. The description is peer data,
// and Map copies and indexes it once; the bound keeps that copy, and every
// row condition read against it, proportionate.
const maxListEntries = 1024

// snapshot is an entity whose description is copied at [Map]: a plan
// reads the copy, so a description mutated after Map changes nothing
// (re-map instead), every row condition on it holds or fails for the
// plan's life, and Apply reads it without copying. The consumer's own
// entity (orig) is what the plan hands out: in a command, a discard and to
// the consumer's callbacks.
type snapshot struct {
	model.Entity
	orig model.Entity
	desc *model.Description
}

func (s *snapshot) Desc() *model.Description { return s.desc }

// outer is the consumer's entity behind e.
func outer(e model.Entity) model.Entity {
	if s, ok := e.(*snapshot); ok {
		return s.orig
	}
	return e
}

// snap copies e's description: deep, Extra's nested maps and lists
// included, a list of strings stored as a []string. why names a list
// longer, or a map larger, than [maxListEntries], or is "".
func snap(e model.Entity) (s *snapshot, why string) {
	d := e.Desc().Clone()
	if d.Options != nil && len(d.Options.Codes) > maxListEntries {
		why = fmt.Sprintf("the options list %d entries, more than %d", len(d.Options.Codes), maxListEntries)
	}
	for _, k := range sortedKeys(d.Extra) {
		v, n := deepCopy(d.Extra[k])
		d.Extra[k] = v
		if n > maxListEntries && why == "" {
			why = fmt.Sprintf("attribute %q holds %d entries, more than %d", k, n, maxListEntries)
		}
	}
	orderPairs(d.Extra)
	return &snapshot{Entity: e, orig: e, desc: d}, why
}

// crossedPairs are the Extra limits that bound one range: min first.
var crossedPairs = [][2]string{{"min_kelvin", "max_kelvin"}, {"min_mireds", "max_mireds"}}

// orderPairs swaps a pair of crossedPairs whose minimum is above its
// maximum, both numbers (HM-P2-bound-01, decision 107): Home Assistant
// passes the limits as the integration states them, unordered, and
// go-fabric refuses every colour temperature outside a crossed physical
// range; home-assistant-matter-hub orders them the same way
// (docs/by_design.md).
func orderPairs(x map[string]any) {
	for _, p := range crossedPairs {
		lo, okLo := toFloat(x[p[0]])
		hi, okHi := toFloat(x[p[1]])
		if okLo && okHi && lo > hi {
			x[p[0]], x[p[1]] = x[p[1]], x[p[0]]
		}
	}
}

// deepCopy copies a JSON-shaped value; n is the length of the longest
// list or the size of the largest map in it. A list whose entries are all
// strings becomes a []string.
func deepCopy(v any) (out any, n int) {
	switch t := v.(type) {
	case map[string]any:
		n = len(t)
		m := make(map[string]any, len(t))
		for k, x := range t {
			c, cn := deepCopy(x)
			m[k] = c
			n = max(n, cn)
		}
		return m, n
	case []string:
		return slices.Clone(t), len(t)
	case []any:
		n = len(t)
		strs := make([]string, 0, len(t))
		for _, x := range t {
			s, ok := x.(string)
			if !ok {
				strs = nil
				break
			}
			strs = append(strs, s)
		}
		if strs != nil {
			return strs, n
		}
		l := make([]any, len(t))
		for i, x := range t {
			c, cn := deepCopy(x)
			l[i] = c
			n = max(n, cn)
		}
		return l, n
	}
	return v, 0
}

func sortedKeys(m map[string]any) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return keys
}
