// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package hamapping

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"math"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"sync"
	"unsafe"

	hacatalog "sukramj.dev/go-ha-catalog"
	"sukramj.dev/go-hamqtt/model"
	"thingfabric.dev/go-fabric/cluster/spec"
	"thingfabric.dev/go-fabric/contract"
	"thingfabric.dev/go-fabric/datatype"
)

// Value sources of [valueSpec].From.
const (
	fromState  = "state"
	prefixSt   = "state."
	prefixEx   = "extra."
	fromClass  = "device_class"
	fromUnit   = "unit"
	fromMin    = "desc.min"
	fromMax    = "desc.max"
	fromStep   = "desc.step"
	keyFeature = "supported_features"
)

// lookupState returns the value a state carries under from: the primary
// value ("state") or a key of a map value, else of State.Extra. A key
// that is present with a nil value is found.
func lookupState(st model.State, from string) (any, bool) {
	m, isMap := st.Value.(map[string]any)
	if from == fromState {
		if isMap {
			v, ok := m["state"]
			return v, ok
		}
		return st.Value, st.Value != nil || st.Available
	}
	key, ok := strings.CutPrefix(from, prefixSt)
	if !ok {
		return nil, false
	}
	if isMap {
		if v, ok := path(m, key); ok {
			return v, true
		}
	}
	return path(st.Extra, key)
}

// path walks a dotted key through nested maps.
func path(m map[string]any, key string) (any, bool) {
	var cur any = m
	for part := range strings.SplitSeq(key, ".") {
		mm, ok := cur.(map[string]any)
		if !ok {
			return nil, false
		}
		if cur, ok = mm[part]; !ok {
			return nil, false
		}
	}
	return cur, true
}

// extra returns Description.Extra[key], else the catalog's default for the
// platform's key (go-ha-catalog data/mqtt.json, the platform's keys and its
// variants' keys).
func extra(e model.Entity, key string) (any, bool) {
	if v, ok := e.Desc().Extra[key]; ok && v != nil {
		return v, true
	}
	return catalogDefault(string(e.Platform()), key)
}

// catalogDefault is the default the catalog states for a platform key.
// A list default is returned as a copy, so a caller cannot change the
// table every later call reads.
func catalogDefault(platform, key string) (any, bool) {
	v, ok := catalogTables().defaults[platform][key]
	if l, isList := v.([]any); isList {
		return slices.Clone(l), ok
	}
	return v, ok
}

// tables is what the runtime reads of go-ha-catalog: each platform key's
// default (its own, else the first variant's in name order), the
// feature flags per platform and the unit spellings Home Assistant
// rewrites.
type tables struct {
	defaults  map[string]map[string]any
	features  map[string]map[string]int
	ambiguous map[string]string
}

// catalogTables decodes the catalog once per process. go-ha-catalog's
// Load* functions return a deep copy per call (v0.5.0), which Apply and
// every command would otherwise pay through extra and features. A table
// that fails to load leaves its part empty, as a failed load did before.
var catalogTables = sync.OnceValue(func() tables {
	t := tables{defaults: map[string]map[string]any{}}
	if mqtt, err := hacatalog.LoadMQTT(); err == nil {
		for platform, schema := range mqtt.Platforms {
			d := map[string]any{}
			for _, name := range slices.Sorted(maps.Keys(schema.Variants)) {
				for key, k := range schema.Variants[name].Keys {
					if _, seen := d[key]; !seen && k.Default != nil {
						d[key] = k.Default
					}
				}
			}
			for key, k := range schema.Keys {
				if k.Default != nil {
					d[key] = k.Default
				}
			}
			t.defaults[platform] = d
		}
	}
	if flags, err := hacatalog.LoadFeatures(); err == nil {
		t.features = flags
	}
	if rel, err := hacatalog.LoadRelations(); err == nil {
		t.ambiguous = rel.AmbiguousUnits
	}
	return t
})

// describe returns a value of the entity's description.
func describe(e model.Entity, from string) (any, bool) {
	d := e.Desc()
	switch from {
	case fromClass:
		return string(d.DeviceClass), true
	case fromUnit:
		u := entityUnit(e)
		return u, u != ""
	case fromMin:
		return deref(d.Min)
	case fromMax:
		return deref(d.Max)
	case fromStep:
		return deref(d.Step)
	}
	if key, ok := strings.CutPrefix(from, prefixEx); ok {
		return extra(e, key)
	}
	return nil, false
}

func describeNumber(e model.Entity, from string) (float64, bool) {
	v, ok := describe(e, from)
	if !ok {
		return 0, false
	}
	return toFloat(v)
}

func deref(p *float64) (any, bool) {
	if p == nil {
		return nil, false
	}
	return *p, true
}

// list reads a value as a list of strings: a []string, a []any of
// strings, or one string.
func list(v any) []string {
	switch t := v.(type) {
	case []string:
		return t
	case []any:
		out := make([]string, 0, len(t))
		for _, x := range t {
			if s, ok := x.(string); ok {
				out = append(out, s)
			}
		}
		return out
	case string:
		return []string{t}
	}
	return nil
}

// toFloat reads a number: any integer or float kind, a json.Number or a
// numeric string.
func toFloat(v any) (float64, bool) {
	switch t := v.(type) {
	case nil:
		return 0, false
	case json.Number:
		f, err := t.Float64()
		return f, err == nil && !math.IsNaN(f) && !math.IsInf(f, 0)
	case string:
		f, err := strconv.ParseFloat(strings.TrimSpace(t), 64)
		return f, err == nil && !math.IsNaN(f) && !math.IsInf(f, 0)
	case bool:
		return 0, false
	}
	rv := reflect.ValueOf(v)
	for rv.Kind() == reflect.Pointer {
		if rv.IsNil() {
			return 0, false
		}
		rv = rv.Elem()
	}
	switch rv.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return float64(rv.Int()), true
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return float64(rv.Uint()), true
	case reflect.Float32, reflect.Float64:
		f := rv.Float()
		return f, !math.IsNaN(f) && !math.IsInf(f, 0)
	case reflect.Bool:
		if rv.Bool() {
			return 1, true
		}
		return 0, true
	default:
		return 0, false
	}
}

// toInt reads an enum constant or a bool as its integer. A value that is
// not finite, not integral or outside int64's range is no integer: a
// conversion would truncate it, or wrap it differently per platform.
func toInt(v any) (int64, bool) {
	switch t := v.(type) {
	case bool:
		if t {
			return 1, true
		}
		return 0, true
	case json.Number:
		if n, err := t.Int64(); err == nil {
			return n, true
		}
	}
	rv := reflect.ValueOf(v)
	for rv.Kind() == reflect.Pointer && !rv.IsNil() {
		rv = rv.Elem()
	}
	switch rv.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return rv.Int(), true
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		u := rv.Uint()
		return int64(u), u <= math.MaxInt64 //nolint:gosec // checked: u fits
	default:
	}
	f, ok := toFloat(v)
	if !ok || f != math.Trunc(f) || f < -(1<<63) || f >= 1<<63 {
		return 0, false
	}
	return int64(f), true
}

// toText reads a value as the lower-case string a row's map matches: a
// bool and its "true"/"false" spellings read "on"/"off", as Home
// Assistant's binary states; a number reads as the nearest integer, as
// an integer attribute rounds it (conv), so a map keyed by integers
// matches a fractional value too (HM-P2-state-06).
func toText(v any) (string, bool) {
	switch t := v.(type) {
	case nil:
		return "", false
	case string:
		s := strings.ToLower(strings.TrimSpace(t))
		switch s {
		case "true":
			return "on", true
		case "false":
			return "off", true
		}
		return s, s != ""
	case bool:
		if t {
			return "on", true
		}
		return "off", true
	}
	if f, ok := toFloat(v); ok {
		return strconv.FormatFloat(math.Round(f)+0, 'f', -1, 64), true // +0: -0 reads "0"
	}
	return "", false
}

// unitOf is the unit a value converts from: the entity's ([entityUnit]),
// else the row's default.
func unitOf(e model.Entity, v *valueSpec) string {
	if u := entityUnit(e); u != "" {
		return u
	}
	return v.DefaultUnit
}

// entityUnit is the entity's unit as Home Assistant stores it: a spelling
// go-ha-catalog's Relations.AmbiguousUnits (hacatalog.go:192-202 @v0.5.0)
// lists is read as the canonical form it maps to — the legacy micro sign
// U+00B5 of "µg/m³" as U+03BC, as core's sensor AMBIGUOUS_UNITS rewrites
// it (sensor/const.py:908-913 at 2026.11.3) — so an entity spelled the old
// way converts, matches a row's unit and declares its unit as Home
// Assistant's own does (decision 121). Every read of the entity's unit goes
// through it (HM-P4-pre-190).
func entityUnit(e model.Entity) string {
	u := string(e.Desc().Unit)
	if canonical, ok := catalogTables().ambiguous[u]; ok && u != "" && canonical != u {
		return canonical
	}
	return u
}

// convert runs the pipeline of v over x for the entity's unit.
func convert(e model.Entity, v *valueSpec, x float64) (float64, bool) {
	return convertIn(e, v, x, unitOf(e, v))
}

// convertIn runs the pipeline of v over x stated in unit.
func convertIn(e model.Entity, v *valueSpec, x float64, unit string) (float64, bool) {
	lin := v.Linear
	if v.Units != nil {
		u, ok := v.Units[unit]
		if !ok {
			return 0, false
		}
		lin = u
	}
	if v.Per != "" {
		d, ok := describeNumber(e, v.Per)
		if !ok || d == 0 {
			return 0, false
		}
		x /= d
	}
	y := x + lin.Offset
	switch v.Func {
	case "":
	case "log10":
		if y <= 0 {
			y = math.Inf(-1)
		} else {
			y = math.Log10(y)
		}
	case "pow10":
		y = math.Pow(10, y)
	case "reciprocal":
		if y == 0 {
			return 0, false
		}
		y = 1 / y
	default:
		return 0, false
	}
	if lin.Scale == 0 {
		lin.Scale = 1 // an omitted scale; a zero scale is never a conversion
	}
	y = y*lin.Scale + lin.Add
	if v.Times != "" {
		m, ok := describeNumber(e, v.Times)
		if !ok {
			return 0, false
		}
		y *= m
	}
	if v.Min != nil && y < *v.Min {
		y = *v.Min
	}
	if v.Max != nil && y > *v.Max {
		y = *v.Max
	}
	if math.IsNaN(y) || math.IsInf(y, 0) {
		return 0, false
	}
	return y, true
}

// integer is the Go type of an integer attribute.
type integer interface {
	~int8 | ~int16 | ~int32 | ~int64 | ~uint8 | ~uint16 | ~uint32 | ~uint64
}

// conv rounds v to T, clamped to T's range.
func conv[T integer](v float64) T {
	var zero T
	bits := unsafe.Sizeof(zero) * 8
	hi := ^zero
	lo := zero
	if ^zero < 0 {
		hi = T(1)<<(bits-1) - 1
		lo = -hi - 1
	}
	r := math.Round(v)
	switch {
	case r <= float64(lo):
		return lo
	case r >= float64(hi):
		return hi
	}
	if lo < 0 {
		return T(int64(r))
	}
	return T(uint64(r))
}

// clamp is conv narrowed to lo..hi: the range go-fabric accepts for the
// attribute (its width less the null value, and its constraint), which the
// generator reads from the cluster's definition. A reading beyond it keeps
// its direction at the bound instead of being refused.
func clamp[T integer](v float64, lo, hi T) T { return min(max(conv[T](v), lo), hi) }

// atLeast and atMost hold x to the value of another attribute of the
// cluster, the bound go-fabric checks x against: set holds it when the
// same patch (or the initial values) sets it, else the server answers it.
// A bound that is null, unset or unanswered bounds nothing; so does any
// bound before the device is built.
func atLeast[T, P integer](b *binding, x T, cluster datatype.ClusterID, attr datatype.AttributeID, set *P) T {
	if lo, ok := peerValue(b, cluster, attr, set); ok && !aboveInt64(x) && int64(x) < lo { //nolint:gosec // in int64 range: aboveInt64 is false
		return T(lo)
	}
	return x
}

func atMost[T, P integer](b *binding, x T, cluster datatype.ClusterID, attr datatype.AttributeID, set *P) T {
	if hi, ok := peerValue(b, cluster, attr, set); ok && (aboveInt64(x) || int64(x) > hi) { //nolint:gosec // as atLeast
		return T(hi)
	}
	return x
}

// valueOf is the value a nullable Patch field sets: nil when the patch does
// not set the attribute or sets it null (go-fabric #46 types the field
// *spec.Nullable[T]), so a bound then comes from the server as for a peer
// the patch does not name. The value is a copy: the result does not alias
// the patch.
func valueOf[T any](n *spec.Nullable[T]) *T {
	if n == nil || n.Null {
		return nil
	}
	return new(n.Value)
}

// aboveInt64 reports whether x is above math.MaxInt64 (a uint64): its
// int64 conversion would compare as negative.
func aboveInt64[T integer](x T) bool { return x > 0 && int64(x) < 0 } //nolint:gosec // the wrap is what it detects

// ownRead is the context of the binding's own reads of its servers (a bound,
// a limit): the node itself reads, no peer asked (go-fabric
// contract/subject.go:124-129,203-213 @v0.37.0, InternalSubject and
// SubjectOf). Nothing a read here answers depends on the reader — the
// bounds and limits are not fabric-scoped — so no caller's context is
// threaded through the generated code for it.
var ownRead = contract.WithSubject(context.Background(), contract.InternalSubject())

// peerValue is the value of attribute attr of the cluster: set, else the
// server's answer.
func peerValue[P integer](b *binding, cluster datatype.ClusterID, attr datatype.AttributeID, set *P) (int64, bool) {
	if set != nil {
		return toInt(*set)
	}
	srv := b.server(cluster)
	if srv == nil {
		return 0, false
	}
	v, ok := srv.MatterRead(ownRead, attr)
	if !ok {
		return 0, false
	}
	return toInt(v)
}

// round keeps digits decimals.
func round(v float64, digits int) float64 {
	p := math.Pow(10, float64(digits))
	return math.Round(v*p) / p
}

// format is a payload value's text.
func format(v any) string {
	switch t := v.(type) {
	case string:
		return t
	case float64:
		return strconv.FormatFloat(t, 'f', -1, 64)
	case bool:
		return strconv.FormatBool(t)
	}
	return fmt.Sprint(v)
}
