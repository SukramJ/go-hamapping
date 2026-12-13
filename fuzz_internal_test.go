// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package hamapping

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"maps"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"unicode"
	"unicode/utf8"

	hacatalog "sukramj.dev/go-ha-catalog"
	"sukramj.dev/go-hamqtt/model"
	"thingfabric.dev/go-fabric/contract"
	"thingfabric.dev/go-fabric/device"
)

// The standing fuzz targets of the state and command paths. Every input
// is peer data: an entity's state, attributes and description, and the
// values a controller writes or sends. The properties state what the
// code must do with any of it.

// fzSrc turns fuzz bytes into values: every read past the end is zero.
type fzSrc struct{ b []byte }

func (s *fzSrc) byte() byte {
	if len(s.b) == 0 {
		return 0
	}
	c := s.b[0]
	s.b = s.b[1:]
	return c
}

func (s *fzSrc) u64() uint64 {
	var buf [8]byte
	n := copy(buf[:], s.b)
	s.b = s.b[n:]
	return binary.LittleEndian.Uint64(buf[:])
}

// fzSpecial are the floats at the edges: not finite, past the integer
// ranges, at the 53-bit mantissa, halves.
var fzSpecial = []float64{
	math.NaN(), math.Inf(1), math.Inf(-1), 0, math.Copysign(0, -1), 0.5, -0.5, 1.5, -1,
	1e300, -1e300, math.MaxFloat64, -math.MaxFloat64, math.SmallestNonzeroFloat64,
	math.MaxInt64, math.MinInt64, math.MaxUint64, 1 << 53, 1<<53 + 1, 1 << 63,
	math.MaxInt32 + 1, math.MinInt32 - 1, 65535.5, 255.5, -128.5, 127.5,
}

// fzSpecialText are numeric spellings strconv and json.Number accept or
// refuse at the edges.
var fzSpecialText = []string{
	"NaN", "nan", "Inf", "+Inf", "-Inf", "infinity", "-Infinity", "1e400", "-1e400",
	"1e300", "9223372036854775808", "-9223372036854775809", "18446744073709551616",
	"0x10", "0x1p4", " 42 ", "1_000", "", " ", "on", "off", "true", "false",
	"unknown", "unavailable", "-0", "4.9e-324",
}

func (s *fzSrc) str(dict []string) string {
	switch c := s.byte(); c % 4 {
	case 0, 1:
		if len(dict) > 0 {
			return dict[int(s.byte())%len(dict)]
		}
		fallthrough
	case 2:
		return fzSpecialText[int(s.byte())%len(fzSpecialText)]
	default:
		n := int(s.byte() % 48)
		if n > len(s.b) {
			n = len(s.b)
		}
		out := string(s.b[:n])
		s.b = s.b[n:]
		return out
	}
}

func (s *fzSrc) float() float64 {
	if s.byte()%2 == 0 {
		return fzSpecial[int(s.byte())%len(fzSpecial)]
	}
	return math.Float64frombits(s.u64())
}

// value is an arbitrary value of the shapes a decoded state or a
// controller's field takes, and a few it should not: nested maps and
// slices, every integer and float kind, json.Number, pointers.
func (s *fzSrc) value(dict []string, depth int) any {
	kind := s.byte() % 18
	if depth <= 0 && (kind == 9 || kind == 10) {
		kind = 2
	}
	switch kind {
	case 0:
		return nil
	case 1:
		return s.byte()%2 == 1
	case 2:
		return s.str(dict)
	case 3:
		return int64(s.u64())
	case 4:
		return int8(s.byte())
	case 5:
		return s.u64()
	case 6, 7:
		return s.float()
	case 8:
		return json.Number(s.str(nil))
	case 9:
		n := int(s.byte() % 6)
		m := make(map[string]any, n)
		for range n {
			m[s.str(dict)] = s.value(dict, depth-1)
		}
		return m
	case 10:
		n := int(s.byte() % 6)
		l := make([]any, 0, n)
		for range n {
			l = append(l, s.value(dict, depth-1))
		}
		return l
	case 11:
		return []string{s.str(dict), s.str(dict)}
	case 12:
		if s.byte()%2 == 0 {
			return (*float64)(nil)
		}
		f := s.float()
		return &f
	case 13:
		return float32(s.float())
	case 14:
		return s.str(fzSpecialText)
	case 15:
		return s.byte()
	case 16:
		return int(int64(s.u64()))
	default:
		return uint32(s.u64())
	}
}

// fzDict is every key, state, unit and option a row reads: the dotted
// parts of its sources, its StateIn, enum names, When lists and units.
var fzDict = sync.OnceValue(func() []string {
	seen := map[string]bool{"state": true, "on": true, "off": true}
	add := func(s string) {
		if s != "" {
			seen[s] = true
		}
	}
	addFrom := func(from string) {
		for p := range strings.SplitSeq(from, ".") {
			add(p)
		}
	}
	addWhen := func(w *whenSpec) {
		if w == nil {
			return
		}
		for _, l := range [][]string{w.DeviceClass, w.Unit, w.StateClass} {
			for _, x := range l {
				add(x)
			}
		}
		for k, set := range w.Extra {
			add(k)
			for _, x := range slices.Concat(set.All, set.Any, set.None) {
				add(x)
			}
		}
	}
	addValue := func(v *valueSpec) {
		addFrom(v.From)
		add(v.Field)
		add(v.DefaultUnit)
		for u := range v.Units {
			add(u)
		}
		for _, n := range v.Enum {
			add(n)
		}
	}
	for i := range rows {
		r := &rows[i]
		addWhen(&r.When)
		if m := r.measurement(); m != nil {
			addValue(&m.Value)
		}
		cs := slices.Clone(r.Clusters)
		for _, p := range r.Parts {
			cs = append(cs, p.Clusters...)
		}
		for _, c := range cs {
			for _, a := range slices.Concat(c.Attributes, c.Initial) {
				addValue(&a.Value)
				addWhen(a.When)
				for _, x := range a.StateIn {
					add(x)
				}
			}
			for _, cmd := range c.Commands {
				if cmd.Raw != nil {
					addValue(cmd.Raw)
				}
				for _, fld := range cmd.JSON {
					addValue(&fld.Value)
				}
			}
			for _, ev := range c.Events {
				addFrom(ev.On)
			}
			if o := c.Options; o != nil {
				addFrom(o.List)
				addFrom(o.Current)
			}
		}
	}
	return slices.Sorted(maps.Keys(seen))
})

// fzState is an arbitrary state: a scalar or a map value, and Extra.
func fzState(s *fzSrc) model.State {
	dict := fzDict()
	st := model.State{Available: s.byte()%8 != 0}
	if s.byte()%2 == 0 {
		m := map[string]any{}
		for range int(s.byte() % 8) {
			m[s.str(dict)] = s.value(dict, 3)
		}
		st.Value = m
	} else {
		st.Value = s.value(dict, 3)
	}
	if s.byte()%2 == 0 {
		st.Extra = map[string]any{}
		for range int(s.byte() % 6) {
			st.Extra[s.str(dict)] = s.value(dict, 3)
		}
	}
	return st
}

// fzEntity is an entity that meets row r's predicate where it can: the
// first device class, unit and state class, options, the feature flags
// and the Extra keys the predicate asks for.
func fzEntity(r *rowSpec) model.Entity {
	w := &r.When
	d := model.Description{Name: model.L("Fuzz " + r.ID), Extra: map[string]any{}}
	if len(w.DeviceClass) > 0 {
		d.DeviceClass = model.DeviceClass(w.DeviceClass[0])
	}
	if len(w.Unit) > 0 {
		d.Unit = model.Unit(w.Unit[0])
	}
	if m := r.Measurement; m != nil && m.Value.Units != nil && m.Value.DefaultUnit == "" && d.Unit == "" {
		d.Unit = model.Unit(slices.Sorted(maps.Keys(m.Value.Units))[0])
	}
	if d.Unit == "" {
		for ci := range r.Clusters {
			for ai := range r.Clusters[ci].Attributes {
				a := &r.Clusters[ci].Attributes[ai]
				if a.Value.Units != nil && a.Value.DefaultUnit == "" && d.Unit == "" {
					d.Unit = model.Unit(slices.Sorted(maps.Keys(a.Value.Units))[0])
				}
			}
		}
	}
	if len(w.StateClass) > 0 {
		d.StateClass = hacatalog.StateClass(w.StateClass[0])
	}
	if w.Options == nil || *w.Options {
		d.Options = &model.Enum{Codes: []string{"one", "two", "three"}}
	}
	if f := w.Features; f != nil {
		names := slices.Clone(f.All)
		if len(f.Any) > 0 {
			names = append(names, f.Any[0])
		}
		d.Extra[keyFeature] = names
	}
	for key, set := range w.Extra {
		if set.Present != nil && !*set.Present {
			continue
		}
		l := slices.Clone(set.All)
		if len(set.Any) > 0 {
			l = append(l, set.Any[0])
		}
		switch {
		case set.True != nil:
			d.Extra[key] = *set.True
		case len(l) > 0:
			d.Extra[key] = l
		default:
			d.Extra[key] = "x"
		}
	}
	for ci := range r.Clusters {
		if o := r.Clusters[ci].Options; o != nil && o.List != fromOptions {
			key, _ := strings.CutPrefix(o.List, prefixEx)
			d.Extra[key] = []string{"one", "two", "three"}
		}
	}
	lo, hi, step := 0.0, 100.0, 1.0
	d.Min, d.Max, d.Step = &lo, &hi, &step
	key := strings.ReplaceAll(r.ID, "/", ".")
	return &model.Basic{
		EntityKey: key, EntityPlatform: hacatalog.Platform(r.Platform), Description: d,
		Binds: []model.Binding{
			{Role: model.RoleState, Mode: model.Read, Slot: model.S("dev1", key, model.BucketValues, "state")},
			{Role: model.RoleCommand, Mode: model.Write, Slot: model.S("dev1", key, model.BucketValues, "set")},
		},
	}
}

var fzDevice = &model.Device{
	Identity: model.Identity{IDs: []model.Identifier{{Namespace: "fuzz", Value: "dev1"}}},
	Name:     model.L("Fuzz device"), Manufacturer: "Acme",
}

// fzPlans are one built plan per row with a device type that does not
// ride, each with the entity fzEntity makes, bound to the row directly
// (not through find, so a row an earlier one shadows is reached too).
// A row whose entity go-fabric refuses, or whose host ports the fuzz plan
// cannot serve, is left out and recorded in refused, unless its ID is in
// fzUnserved.
var fzPlans = sync.OnceValues(func() (map[string]*Plan, map[string]error) {
	plans, refused := map[string]*Plan{}, map[string]error{}
	for i := range rows {
		r := &rows[i]
		if r.Type == nil || r.State == contract.EligibilityUnmappable || r.Ride != "" {
			continue
		}
		e := fzEntity(r)
		if v := verdict(e, r); v.State == contract.EligibilityUnmappable {
			refused[r.ID] = errors.New(v.Reason)
			continue
		}
		p := &Plan{Device: fzDevice, bindings: map[string]*binding{}, devices: map[string]*device.Device{}}
		b := &binding{plan: p, row: r, entity: e, orig: e, key: e.Key(), stable: stableKey(fzDevice, e, p.opts)}
		ep := p.endpoint(b)
		if b.noPorts != "" {
			if !fzUnserved[r.ID] {
				refused[r.ID] = errors.New(b.noPorts)
			}
			continue
		}
		p.bindings[b.key] = b
		p.Endpoints = append(p.Endpoints, ep)
		if _, err := p.Build(context.Background()); err != nil {
			refused[r.ID] = err
			continue
		}
		plans[r.ID] = p
	}
	return plans, refused
})

// fzUnserved are the rows fzPlans leaves out on purpose: their host ports
// (a camera's media session) are the consumer's, and the fuzz plan has
// none to give.
var fzUnserved = map[string]bool{"camera/camera": true}

// fzEligible is the number of rows fzPlans tries: with a device type, not
// unmappable, not riding.
func fzEligible() int {
	n := 0
	for i := range rows {
		if r := &rows[i]; r.Type != nil && r.State != contract.EligibilityUnmappable && r.Ride == "" {
			n++
		}
	}
	return n
}

// FuzzLookupState: a state lookup through arbitrary nested maps, slices
// and scalars never panics, and finds the primary value of a scalar state.
func FuzzLookupState(f *testing.F) {
	f.Add([]byte{}, "state")
	f.Add([]byte{0, 3, 0, 0, 9, 3, 0, 5}, "state.a.b")
	f.Add([]byte{1, 10, 4}, "state.hs_color.0")
	f.Add([]byte{0, 1, 0, 0}, "extra.x")
	f.Fuzz(func(t *testing.T, data []byte, from string) {
		s := &fzSrc{b: data}
		st := fzState(s)
		v, ok := lookupState(st, from)
		if _, isMap := st.Value.(map[string]any); from == fromState && !isMap {
			if !fzSame(v, st.Value) || ok != (st.Value != nil || st.Available) {
				t.Fatalf("lookupState(%#v, state) = %#v, %v", st.Value, v, ok)
			}
		}
		if !ok && v != nil {
			t.Fatalf("lookupState not found but returned %#v", v)
		}
		if m, isMap := st.Value.(map[string]any); isMap {
			_, _ = path(m, from)
		}
		_, _ = path(st.Extra, from)
		_, _ = path(nil, from)
	})
}

// FuzzScalars: toFloat, toInt and toText never panic; a number read as ok
// is finite; an integer read as ok is the number (to float64's
// precision), never a value wrapped from outside int64's range; conv rounds into T's range
// and clamps at its ends.
func FuzzScalars(f *testing.F) {
	for i := range fzSpecial {
		f.Add([]byte{6, 0, byte(i)})
	}
	for i := range fzSpecialText {
		f.Add([]byte{14, 2, byte(i)})
		f.Add([]byte{8, 2, byte(i)})
	}
	f.Add([]byte{5, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff})
	f.Fuzz(func(t *testing.T, data []byte) {
		s := &fzSrc{b: data}
		v := s.value(fzDict(), 3)
		x, okf := toFloat(v)
		if okf && (math.IsNaN(x) || math.IsInf(x, 0)) {
			t.Fatalf("toFloat(%#v) = %v, ok", v, x)
		}
		n, oki := toInt(v)
		if oki && okf {
			// An exact integer near int64's ends reads as itself while its
			// float64 rounds to ±2^63; a wrapped or truncated value differs.
			if float64(n) != math.Trunc(x) {
				t.Fatalf("toInt(%#v) = %d, ok; want %v", v, n, math.Trunc(x))
			}
		}
		if txt, okt := toText(v); okt && txt == "" {
			t.Fatalf("toText(%#v) = empty, ok", v)
		}
		for _, y := range []float64{x, s.float()} {
			if math.IsNaN(y) {
				continue
			}
			fzConv[int8](t, y, math.MinInt8, math.MaxInt8)
			fzConv[int16](t, y, math.MinInt16, math.MaxInt16)
			fzConv[int32](t, y, math.MinInt32, math.MaxInt32)
			fzConv[int64](t, y, math.MinInt64, math.MaxInt64)
			fzConv[uint8](t, y, 0, math.MaxUint8)
			fzConv[uint16](t, y, 0, math.MaxUint16)
			fzConv[uint32](t, y, 0, math.MaxUint32)
			fzConv[uint64](t, y, 0, math.MaxUint64)
		}
	})
}

// fzConv holds conv[T](y) against the rounded value clamped to [lo, hi].
func fzConv[T integer](t *testing.T, y, lo, hi float64) {
	t.Helper()
	got := float64(conv[T](y))
	r := math.Round(y)
	want := min(max(r, lo), hi)
	if got != want && !(r >= hi && got == hi) && !(r <= lo && got == lo) {
		t.Fatalf("conv[%T](%v) = %v, want %v", T(0), y, got, want)
	}
}

// FuzzConvert: a unit pipeline over a finite number yields a finite
// number or refuses; Per and Times read the description's bounds.
func FuzzConvert(f *testing.F) {
	f.Add(20.0, 0.0, 1.0, 0.0, uint8(0), "", 0.0, 100.0, uint8(0))
	f.Add(1e300, 0.0, 1e300, 0.0, uint8(2), "°F", 0.0, 0.0, uint8(3))
	f.Add(-5.0, 5.0, 1.0, 0.0, uint8(1), "", 0.0, 0.0, uint8(1))
	f.Add(0.0, 0.0, 1.0, 0.0, uint8(3), "", 0.0, 0.0, uint8(2))
	f.Fuzz(func(t *testing.T, x, offset, scale, add float64, fn uint8, unit string, dmin, dmax float64, ref uint8) {
		if math.IsNaN(x) || math.IsInf(x, 0) {
			return
		}
		funcs := []string{"", "log10", "pow10", "reciprocal", "tilt_closed", "tilt_position", "unknown"}
		v := &valueSpec{Linear: linearSpec{Offset: offset, Scale: scale, Add: add}, Func: funcs[int(fn)%len(funcs)]}
		refs := []string{"", fromMin, fromMax, fromStep, "extra.x"}
		switch ref % 4 {
		case 1:
			v.Per = refs[int(ref/4)%len(refs)]
		case 2:
			v.Times = refs[int(ref/4)%len(refs)]
		case 3:
			v.Units = map[string]linearSpec{"°F": {Offset: -32, Scale: 5.0 / 9}, "": {Scale: 1}}
		}
		e := &model.Basic{
			EntityKey: "sensor.x", EntityPlatform: "sensor",
			Description: model.Description{Unit: model.Unit(unit), Min: &dmin, Max: &dmax, Step: &dmax, Extra: map[string]any{"x": dmin}},
		}
		y, ok := convert(e, v, x)
		if ok && (math.IsNaN(y) || math.IsInf(y, 0)) {
			t.Fatalf("convert(%v) = %v, ok", x, y)
		}
		y, ok = convertIn(e, v, x, unit)
		if ok && (math.IsNaN(y) || math.IsInf(y, 0)) {
			t.Fatalf("convertIn(%v, %q) = %v, ok", x, unit, y)
		}
	})
}

// fzCommands are every command of every row, with the row.
type fzCommand struct {
	row *rowSpec
	cmd *commandSpec
}

var fzCommands = sync.OnceValue(func() []fzCommand {
	var out []fzCommand
	for i := range rows {
		r := &rows[i]
		cs := r.Clusters
		for _, p := range r.Parts {
			cs = append(slices.Clip(cs), p.Clusters...)
		}
		for ci := range cs {
			for k := range cs[ci].Commands {
				out = append(out, fzCommand{r, &cs[ci].Commands[k]})
			}
		}
	}
	return out
})

// fzKeys are the object keys a command's payload may carry: its fields'
// dotted keys and their prefixes, and the keys derive adds when the
// command derives (a command without Derive carries no color key).
func fzKeys(cmd *commandSpec) map[string]bool {
	keys := map[string]bool{}
	add := func(k string) {
		parts := strings.Split(k, ".")
		for i := range parts {
			keys[strings.Join(parts[:i+1], ".")] = true
		}
	}
	for i := range cmd.JSON {
		add(cmd.JSON[i].Key)
	}
	if cmd.Derive != "" {
		for _, k := range []string{"color.r", "color.g", "color.b", "color.h", "color.s"} {
			add(k)
		}
	}
	return keys
}

// fzWalk reports the first object key path of v not in keys.
func fzWalk(v any, prefix string, keys map[string]bool) string {
	m, ok := v.(map[string]any)
	if !ok {
		return ""
	}
	for k, x := range m {
		p := k
		if prefix != "" {
			p = prefix + "." + k
		}
		if !keys[p] {
			return p
		}
		if bad := fzWalk(x, p, keys); bad != "" {
			return bad
		}
	}
	return ""
}

// FuzzRender: a controller's values into any row's command payload give
// a JSON object with only the row's keys (a value never becomes a key),
// or a raw payload, or a refusal; never a panic. row names the row by ID
// (which then picks among its commands), so a saved input keeps its row
// when the table grows; an unknown row picks among all commands.
func FuzzRender(f *testing.F) {
	f.Add(uint16(0), "", []byte{})
	f.Add(uint16(1), "", []byte{6, 0, 0, 6, 0, 0})
	f.Add(uint16(2), "", []byte{2, 3, 12, '"', ':', '{', '}', '.', 'a', '"', '\\', 'x', 0xff, 0xfe})
	f.Add(uint16(0), "light/extended_color", []byte{1, 0, 0, 6, 0, 0})
	f.Fuzz(func(t *testing.T, which uint16, row string, data []byte) {
		cmds := fzCommands()
		if own := slices.DeleteFunc(slices.Clone(cmds), func(c fzCommand) bool { return c.row.ID != row }); len(own) > 0 {
			cmds = own
		}
		c := cmds[int(which)%len(cmds)]
		s := &fzSrc{b: data}
		dict := fzDict()
		vals := map[string]any{}
		fields := func(name string) (any, bool) {
			v, ok := vals[name]
			if !ok {
				if s.byte()%8 == 0 {
					vals[name] = nil
					return nil, false
				}
				v = s.value(dict, 2)
				vals[name] = v
			}
			return v, true
		}
		b := &binding{row: c.row, entity: fzEntity(c.row), key: "fuzz"}
		payload, ok := b.render(c.cmd, fields)
		if !ok {
			return
		}
		if c.cmd.Raw != nil {
			return
		}
		var obj any
		if err := json.Unmarshal(payload, &obj); err != nil {
			t.Fatalf("%s %v: payload %q is not JSON: %v", c.row.ID, c.cmd.On, payload, err)
		}
		if bad := fzWalk(obj, "", fzKeys(c.cmd)); bad != "" {
			t.Fatalf("%s %v: payload %s carries key %q", c.row.ID, c.cmd.On, payload, bad)
		}
	})
}

// fzPick is the row a fuzz input names: row when ids holds it, otherwise
// ids[which % len(ids)]. A saved input names its row, so it replays the
// row it was saved for however the table grows (TestFuzzCorpusNamesItsRow).
func fzPick(ids []string, which uint16, row string) string {
	if slices.Contains(ids, row) {
		return row
	}
	return ids[int(which)%len(ids)]
}

// FuzzApply: any state on any row's built device never panics, every
// patch is set or names a documented error (the event of a device not yet
// numbered), and a measurement patch carries a finite float64 for a state
// that holds a number, else nil (HM-P4-test-104, decision 119).
func FuzzApply(f *testing.F) {
	f.Add(uint16(0), "", []byte{})
	f.Add(uint16(3), "", []byte{1, 1, 6, 0, 0})
	f.Add(uint16(7), "", []byte{1, 0, 3, 0, 2, 0, 0, 6, 0, 1})
	f.Fuzz(func(t *testing.T, which uint16, row string, data []byte) {
		plans, _ := fzPlans()
		id := fzPick(slices.Sorted(maps.Keys(plans)), which, row)
		p := plans[id]
		key := p.Endpoints[0].Key
		s := &fzSrc{b: data}
		for range 1 + int(s.byte()%3) {
			st := fzState(s)
			for _, patch := range p.Apply(context.Background(), key, st) {
				if patch.Err != nil && !errors.Is(patch.Err, errNoEndpoint) {
					t.Fatalf("%s: Apply(%#v): %s: %v", id, st, patch.Cluster, patch.Err)
				}
				if f, isFloat := patch.Value.(float64); isFloat && (math.IsNaN(f) || math.IsInf(f, 0)) {
					t.Fatalf("%s: Apply(%#v): %s: Value %v is not finite", id, st, patch.Cluster, f)
				}
				if p.bindings[key].measure != nil && patch.Reachable == nil && patch.Value != nil {
					if _, num := toFloat(st.Value); !num {
						t.Fatalf("%s: Apply(%#v): %s: Value %v for a state without a reading", id, st, patch.Cluster, patch.Value)
					}
				}
			}
		}
	})
}

// TestFuzzPlansCoverTheRows: the Apply target reaches every row with an
// endpoint of its own but the ones fzUnserved names, so a refused
// synthetic entity or an unserved port cannot hide a row; built, refused
// and named rows add up to the eligible ones.
func TestFuzzPlansCoverTheRows(t *testing.T) {
	plans, refused := fzPlans()
	for id, err := range refused {
		t.Errorf("%s: the fuzz entity does not build: %v", id, err)
	}
	if len(plans) == 0 {
		t.Fatal("no plan built")
	}
	if got, want := len(plans)+len(refused)+len(fzUnserved), fzEligible(); got != want {
		t.Fatalf("%d built, %d refused, %d unserved by name: %d rows, want %d", len(plans), len(refused), len(fzUnserved), got, want)
	}
	for id := range fzUnserved {
		if _, built := plans[id]; built {
			t.Errorf("%s is named unserved but builds: drop it from fzUnserved", id)
		}
	}
	t.Logf("%d rows built", len(plans))
}

// FuzzMap: any set of described entities gets one verdict per entity,
// in order, keyed by the entity, with a reason no longer than
// [fzReasonBound] (HM-P4-data-103), and a plan that builds or refuses
// with a *BuildError; never a panic.
func FuzzMap(f *testing.F) {
	f.Add([]byte{})
	f.Add([]byte{3, 0, 1, 2, 3, 4, 5, 6, 7, 8, 9})
	f.Add([]byte{1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0})
	f.Fuzz(func(t *testing.T, data []byte) {
		s := &fzSrc{b: data}
		dict := fzDict()
		platforms := hacatalog.Platforms()
		n := int(s.byte() % 6)
		entities := make([]model.Entity, 0, n)
		// long is x, or x repeated past maxQuoted: the text a reason quotes.
		long := func(x string) string {
			if s.byte()%4 == 0 {
				return strings.Repeat(x+"\xff", 512)
			}
			return x
		}
		for i := range n {
			var d model.Description
			d.Name = model.L(s.str(dict))
			d.DeviceClass = model.DeviceClass(long(s.str(dict)))
			d.Unit = model.Unit(long(s.str(dict)))
			d.StateClass = hacatalog.StateClass(s.str(dict))
			if s.byte()%2 == 0 {
				d.Options = &model.Enum{}
				for range int(s.byte()) % 300 {
					d.Options.Codes = append(d.Options.Codes, s.str(dict))
				}
			}
			if s.byte()%2 == 0 {
				x := s.float()
				d.Min = &x
			}
			if s.byte()%2 == 0 {
				x := s.float()
				d.Max = &x
			}
			if s.byte()%2 == 0 {
				x := s.float()
				d.Step = &x
			}
			if s.byte()%2 == 0 {
				d.Extra = map[string]any{keyFeature: s.value(dict, 2)}
				for range int(s.byte() % 6) {
					d.Extra[s.str(dict)] = s.value(dict, 2)
				}
			}
			p := platforms[int(s.byte())%len(platforms)]
			key := string(p) + "." + string(rune('a'+i)) + long(s.str(nil))
			entities = append(entities, &model.Basic{EntityKey: key, EntityPlatform: p, Description: d})
		}
		dev := fzDevice
		if s.byte()%2 == 0 {
			dev = &model.Device{
				Identity:     model.Identity{IDs: []model.Identifier{{Namespace: "fuzz", Value: s.str(nil)}}},
				Name:         model.L(s.str(nil)),
				Manufacturer: s.str(nil), SerialNumber: s.str(nil),
			}
		}
		plan, verdicts := Map(dev, entities)
		if len(verdicts) != len(entities) {
			t.Fatalf("%d verdicts for %d entities", len(verdicts), len(entities))
		}
		for i, v := range verdicts {
			if v.Key != entities[i].Key() {
				t.Fatalf("verdict %d is %q, entity %q", i, v.Key, entities[i].Key())
			}
			if n, bound := len(v.Reason), fzReasonBound(); n > bound {
				t.Fatalf("verdict %d: reason of %d bytes, more than %d", i, n, bound)
			}
		}
		if _, err := plan.Build(context.Background()); err != nil {
			if be := (*BuildError)(nil); !errors.As(err, &be) {
				t.Fatalf("Build: %v is not a *BuildError", err)
			}
		}
	})
}

// fzReasonBound is the longest reason Map writes: a row's reason and
// every caveat of it, each {device_class} in them a cut quote, or one of
// Map's own formats (no row, a unit without conversion, a duplicate key,
// a long list, a limit) with at most three cut quotes.
var fzReasonBound = sync.OnceValue(func() int {
	q := len(strconv.Quote(strings.Repeat("\xff", maxQuoted))) + len("…")
	bound := 256 + 3*q
	for i := range rows {
		r := &rows[i]
		texts := []string{r.Reason}
		for _, c := range r.Caveats {
			texts = append(texts, c.Reason)
		}
		n := 0
		for _, t := range texts {
			n += len(t) + len("; ") + strings.Count(t, "{device_class}")*q
		}
		bound = max(bound, n)
	}
	return bound
})

// fzSame is identity of two values, NaN equal to itself.
func fzSame(a, b any) bool {
	if reflect.DeepEqual(a, b) {
		return true
	}
	isNaN := func(v any) bool {
		rv := reflect.ValueOf(v)
		return rv.IsValid() && rv.CanFloat() && math.IsNaN(rv.Float())
	}
	return isNaN(a) && isNaN(b) && reflect.TypeOf(a) == reflect.TypeOf(b)
}

// FuzzCut: cut's result is valid UTF-8, at most n bytes, and carries no
// control, format or separator character but the kept ones (U+200C,
// U+200D, the TAG characters), whatever the peer's
// text (HM-P0-data-21, HM-P2-data-04).
func FuzzCut(f *testing.F) {
	f.Add("Living room", uint8(64))
	f.Add("a\x00b\x1b[31mc\u0085d", uint8(4))
	f.Add("\xff\xfe\xc3", uint8(2))
	f.Add("äöü€𝄞", uint8(5))
	f.Add("eco\u202etxt\u2028\u200b\ufeff\u200d", uint8(64))
	f.Add("\U0001F469\u200d\U0001F4BB \U0001F3F4\U000E0067\U000E0062\U000E007F", uint8(64))
	f.Fuzz(func(t *testing.T, s string, n uint8) {
		got := cut(s, int(n))
		if !utf8.ValidString(got) || len(got) > int(n) {
			t.Fatalf("cut(%q, %d) = %q", s, n, got)
		}
		for _, r := range got {
			if !keep(r) && unicode.In(r, unicode.Cc, unicode.Cf, unicode.Zl, unicode.Zp) {
				t.Fatalf("cut(%q, %d) = %q carries %U", s, n, got, r)
			}
		}
		// Every kept rune of the input that fits in n bytes is in the
		// output: got is the longest run of the kept runes within n.
		var want strings.Builder
		for _, r := range strings.ToValidUTF8(s, "\uFFFD") {
			if !keep(r) && unicode.In(r, unicode.Cc, unicode.Cf, unicode.Zl, unicode.Zp) {
				continue
			}
			if want.Len()+utf8.RuneLen(r) > int(n) {
				break
			}
			want.WriteRune(r)
		}
		if got != want.String() {
			t.Fatalf("cut(%q, %d) = %q, want %q", s, n, got, want.String())
		}
	})
}

// fzMutated is fzEntity(row) with its description mutated by s: the
// limit keys, units, options and the name a hostile integration states.
func fzMutated(r *rowSpec, s *fzSrc) model.Entity {
	e := fzEntity(r).(*model.Basic)
	d := e.Description.Clone()
	dict := fzDict()
	for range int(s.byte() % 6) {
		switch s.byte() % 8 {
		case 0:
			d.Extra[s.str(dict)] = s.value(dict, 2)
		case 1:
			x := s.float()
			d.Min = &x
		case 2:
			x := s.float()
			d.Max = &x
		case 3:
			x := s.float()
			d.Step = &x
		case 4:
			d.Unit = model.Unit(s.str(dict))
		case 5:
			if d.Options != nil {
				d.Options.Codes = append(d.Options.Codes, s.str(dict))
			}
		case 6:
			d.Name = model.L(s.str(nil))
		default:
			key := []string{"min_temp", "max_temp", "min_mireds", "max_mireds", "min_kelvin", "max_kelvin", "min_humidity", "max_humidity", "supported_features"}[int(s.byte())%9]
			d.Extra[key] = s.value(dict, 1)
		}
	}
	e.Description = *d
	return e
}

// FuzzMapBuilds: an entity with a mutated description that Map does not
// refuse builds (the verdict is what the consumer acts on), and Apply of an
// arbitrary state returns no Patch.Err but errNoEndpoint (HM-P2-test-07;
// the class of HM-P2-bound-01 and HM-P2-state-02).
func FuzzMapBuilds(f *testing.F) {
	f.Add(uint16(0), "", []byte{})
	f.Add(uint16(5), "", []byte{3, 7, 0, 2, 7, 1, 6, 0})
	f.Add(uint16(0), "", []byte{5, 7, 2, 7, 3, 7, 4, 7, 5})
	f.Add(uint16(9), "", []byte{4, 0, 9, 7, 1, 1, 7, 5, 5})
	f.Fuzz(func(t *testing.T, which uint16, row string, data []byte) {
		var ids []string
		byID := map[string]*rowSpec{}
		for i := range rows {
			if rows[i].Type != nil && rows[i].State != contract.EligibilityUnmappable && rows[i].Ride == "" {
				ids = append(ids, rows[i].ID)
				byID[rows[i].ID] = &rows[i]
			}
		}
		r := byID[fzPick(ids, which, row)]
		s := &fzSrc{b: data}
		e := fzMutated(r, s)
		if find(e) != r {
			return
		}
		p, v := Map(fzDevice, []model.Entity{e})
		if v[0].State == contract.EligibilityUnmappable {
			return
		}
		if _, err := p.Build(context.Background()); err != nil {
			t.Fatalf("%s mappable (%s) but Build: %v\nextra %v min %v max %v unit %q", r.ID, v[0].Reason, err, e.Desc().Extra, e.Desc().Min, e.Desc().Max, e.Desc().Unit)
		}
		for range 1 + int(s.byte()%3) {
			st := fzState(s)
			for _, patch := range p.Apply(context.Background(), e.Key(), st) {
				if patch.Err != nil && !errors.Is(patch.Err, errNoEndpoint) {
					t.Fatalf("%s: Apply(%#v): %s: %v", r.ID, st, patch.Cluster, patch.Err)
				}
			}
		}
	})
}

// keep is clean's list of kept format characters, restated.
func keep(r rune) bool {
	return r == '\u200c' || r == '\u200d' || r >= '\U000E0020' && r <= '\U000E007F'
}

// TestFuzzCorpusNamesItsRow: every committed input of a fuzz target that
// picks a row names one the target can pick, so it replays the row it was
// saved for (fzPick); an input whose row is renamed or gone is red.
func TestFuzzCorpusNamesItsRow(t *testing.T) {
	plans, _ := fzPlans()
	applyIDs := slices.Collect(maps.Keys(plans))
	all := make([]string, 0, len(rows))
	for i := range rows {
		all = append(all, rows[i].ID)
	}
	n := 0
	for target, ids := range map[string][]string{"FuzzApply": applyIDs, "FuzzRender": all, "FuzzMapBuilds": all} {
		files, err := filepath.Glob(filepath.Join("testdata", "fuzz", target, "*"))
		if err != nil {
			t.Fatal(err)
		}
		for _, name := range files {
			b, err := os.ReadFile(name) //nolint:gosec // the committed corpus
			if err != nil {
				t.Fatal(err)
			}
			lines := strings.Split(string(b), "\n")
			var row string
			if len(lines) > 2 {
				if q, ok := strings.CutPrefix(lines[2], "string("); ok {
					row, _ = strconv.Unquote(strings.TrimSuffix(q, ")"))
				}
			}
			if !slices.Contains(ids, row) {
				t.Errorf("%s: names row %q, which %s cannot pick", name, row, target)
			}
			n++
		}
	}
	if n == 0 {
		t.Fatal("no committed fuzz input")
	}
}
