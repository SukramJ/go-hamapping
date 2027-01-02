// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 The go-hamapping Authors.

package hamapping

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"reflect"
	"slices"
	"strings"
	"sync"

	"sukramj.dev/go-hamqtt/model"
	colorcontroldef "thingfabric.dev/go-fabric/cluster/spec/colorcontrol"
	levelcontroldef "thingfabric.dev/go-fabric/cluster/spec/levelcontrol"
	onoffdef "thingfabric.dev/go-fabric/cluster/spec/onoff"
	"thingfabric.dev/go-fabric/contract"
	"thingfabric.dev/go-fabric/datatype"
	"thingfabric.dev/go-fabric/device"
)

// binding is one entity bound to its row: what the generated closures of
// rows_gen.go read the entity, its state and its device through.
type binding struct {
	plan *Plan
	row  *rowSpec
	// entity is the snapshot Map took ([snapshot]); orig the consumer's
	// entity, which the plan hands out (commands, discards, callbacks).
	entity model.Entity
	orig   model.Entity
	key    string
	// stable is the entity's stable key ([StableKey]), the order of the
	// plan's endpoints and riders.
	stable string
	// decls are the declarations the binding contributed to its
	// endpoint: a primary's own (its row's and the bridged basic information), a rider's
	// added to its primary's. [Plan.Build] rebuilds from them to find
	// the owner of a refused endpoint (BuildError.Owner).
	decls []device.Declaration
	// target is the device the row's clusters live on: the entity's own,
	// or for a row that rides, its primary's.
	target *device.Device
	// measure is the source of a row riding as a measurement or of a
	// Measurement row.
	measure *measure
	// hostObj is the consumer's host object (Options.Ports), asked once
	// (hostAsked); noPorts names the first `ports: host` cluster it serves
	// no ports for (ports.go).
	hostObj   any
	hostAsked bool
	noPorts   string
	// ports are the row ports of `ports: row` clusters, by cluster index
	// (rowports.go).
	ports map[int]any

	// mu guards last: the baseline of each event's value (events.go),
	// and whens: each row condition's result on the snapshot, which
	// cannot change after Map.
	mu    sync.Mutex
	last  map[[2]int]string
	whens map[*whenSpec]bool
	// refusals are the last commands the binding refused or discarded,
	// oldest first (diagnostics.go); guarded by mu.
	refusals []refusal

	// verbatim and ownStable record the options Map applied: the source
	// named the entity verbatim (Options.Name), and gave it an identity
	// of its own (Options.StableKey).
	verbatim, ownStable bool
}

// match reports whether the entity satisfies w. A condition reads only
// the description, which is the snapshot Map took, so it is decided once.
func (b *binding) match(w *whenSpec) bool {
	if w == nil {
		return true
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	ok, known := b.whens[w]
	if !known {
		ok = matches(b.entity, w)
		if b.whens == nil {
			b.whens = map[*whenSpec]bool{}
		}
		b.whens[w] = ok
	}
	return ok
}

func matches(e model.Entity, w *whenSpec) bool {
	if w == nil {
		return true
	}
	d := e.Desc()
	if w.DeviceClass != nil && !slices.Contains(w.DeviceClass, string(d.DeviceClass)) {
		return false
	}
	if w.Unit != nil && !slices.Contains(w.Unit, entityUnit(e)) {
		return false
	}
	if w.StateClass != nil && !slices.Contains(w.StateClass, string(d.StateClass)) {
		return false
	}
	if w.Options != nil && *w.Options != (d.Options != nil && len(d.Options.Codes) > 0) {
		return false
	}
	if w.Features != nil && !w.Features.holds(features(e), true) {
		return false
	}
	for key, set := range w.Extra {
		// Present asks the entity; the lists and truth read the catalog's
		// default for a key the entity leaves out.
		own, stated := d.Extra[key]
		v, _ := extra(e, key)
		if !set.holds(list(v), stated && own != nil) {
			return false
		}
		if set.True != nil {
			t, _ := v.(bool)
			if t != *set.True {
				return false
			}
		}
	}
	return true
}

// holds tests the set against a list; present says whether the key was
// there at all.
func (s *setSpec) holds(l []string, present bool) bool {
	if s.Present != nil && *s.Present != present {
		return false
	}
	for _, x := range s.All {
		if !slices.Contains(l, x) {
			return false
		}
	}
	if len(s.Any) > 0 && !slices.ContainsFunc(s.Any, func(x string) bool { return slices.Contains(l, x) }) {
		return false
	}
	return !slices.ContainsFunc(s.None, func(x string) bool { return slices.Contains(l, x) })
}

// features returns the feature flag names an entity states in
// Extra["supported_features"]: an integer bit mask decoded with the
// catalog's flag values (go-ha-catalog data/features.json), or a list of
// flag names.
func features(e model.Entity) []string {
	v, ok := e.Desc().Extra[keyFeature]
	if !ok {
		return nil
	}
	if names := list(v); names != nil {
		out := make([]string, len(names))
		for i, n := range names {
			out[i] = strings.ToUpper(n)
		}
		return out
	}
	mask, ok := toInt(v)
	if !ok {
		return nil
	}
	var out []string
	for name, bit := range catalogTables().features[string(e.Platform())] {
		if bit != 0 && mask&int64(bit) == int64(bit) {
			out = append(out, name)
		}
	}
	slices.Sort(out)
	return out
}

// attr returns the raw value of an attribute mapping: from the state, or
// from the description for a mapping that reads no state (an initial
// value). ok is false when the mapping does not apply or the value is
// absent.
func (b *binding) attr(st *model.State, a *attrSpec) (any, bool) {
	if !b.applies(st, a) {
		return nil, false
	}
	if a.Value.HasConst {
		return a.Value.Const, true
	}
	if a.Value.From == fromState || strings.HasPrefix(a.Value.From, prefixSt) {
		if st == nil {
			return nil, false
		}
		return lookupState(*st, a.Value.From)
	}
	return describe(b.entity, a.Value.From)
}

// applies reports whether attribute mapping a applies to the entity and,
// with a StateIn, to the state.
func (b *binding) applies(st *model.State, a *attrSpec) bool {
	if a.When != nil && !b.match(a.When) {
		return false
	}
	if len(a.StateIn) > 0 {
		if st == nil {
			return false
		}
		v, _ := lookupState(*st, fromState)
		s, _ := toText(v)
		if !slices.Contains(a.StateIn, s) {
			return false
		}
	}
	return true
}

func (b *binding) pick(ci, ai int, initial bool) *attrSpec {
	if ci < 0 {
		return &attrSpec{Name: "measurement", Value: b.row.measurement().Value}
	}
	c := &b.row.Clusters[ci]
	if initial {
		return &c.Initial[ai]
	}
	return &c.Attributes[ai]
}

// number is the converted value of attribute mapping ai of cluster ci.
func (b *binding) number(st *model.State, ci, ai int) (float64, bool) {
	return b.attrNumber(st, b.pick(ci, ai, st == nil))
}

// attrNumber is the converted value of attribute mapping a; an extra.<key> the
// entity does not state as a number (missing, or a text, a list, null) reads
// the mapping's Absent value, converted from its own unit (a limit that is no
// number is Home Assistant's default, the same in the Map check and in the
// device).
func (b *binding) attrNumber(st *model.State, a *attrSpec) (float64, bool) {
	raw, ok := b.attr(st, a)
	x, num := toFloat(raw)
	if !ok || !num {
		if q := a.Value.Absent; q != nil && b.applies(st, a) {
			return convertIn(b.entity, &a.Value, q.Value, q.Unit)
		}
		return 0, false
	}
	return convert(b.entity, &a.Value, x)
}

// null reports whether attribute mapping ai reads a value that is there
// but no number: null, "unknown", "unavailable".
func (b *binding) null(st *model.State, ci, ai int) bool {
	a := b.pick(ci, ai, st == nil)
	raw, ok := b.attr(st, a)
	if !ok {
		return false
	}
	_, num := toFloat(raw)
	return !num
}

// text is the mapped string of attribute mapping ai, the key the
// generated switch matches.
func (b *binding) text(st *model.State, ci, ai int) string {
	a := b.pick(ci, ai, st == nil)
	raw, ok := b.attr(st, a)
	if !ok {
		return ""
	}
	s, _ := toText(raw)
	return s
}

// server is the device's server of a cluster.
func (b *binding) server(id datatype.ClusterID) contract.ClusterServer {
	if b.target == nil {
		return nil
	}
	return b.target.Server(id)
}

// changed reports whether a change from a command touched one of ids.
func changed(c contract.Change, ids ...datatype.AttributeID) bool {
	if c.Origin != contract.OriginCommand {
		return false
	}
	return touched(c, ids)
}

// switchedOff reports whether a level command has switched the device off: its
// OnOff is false and its CurrentLevel at the minimum, where a command "with
// On/Off" ends. go-fabric asks the OnOff sink for the Off inside the level
// command and tells what moved with the level once the command is done
// (go-fabric cluster/levelcontrol/transitions.go:62-96 @v0.52.0). The
// ColorWriter is asked for a colour temperature coupled to the level after that
// Off too (:843-864).
func (b *binding) switchedOff(ctx context.Context) bool {
	onOff, err := device.ServerOf[onoffdef.Server](b.target)
	if err != nil {
		return false
	}
	level, err := device.ServerOf[levelcontroldef.Server](b.target)
	if err != nil {
		return false
	}
	st := level.Get(ctx)
	return !onOff.Get(ctx).OnOff && st.CurrentLevel != nil && *st.CurrentLevel <= st.MinLevel
}

// changedOrWritten reports whether a change from a command, or a
// controller's write the server admitted, touched one of ids: the server's
// change notification after the write is stored, so its state is the one
// the server holds after its own adjustments (go-fabric
// cluster/thermo/thermostat_server.go:1205-1218 @v0.52.0 and go-fabric
// cluster/thermo/setpoints.go:188-200 @v0.52.0: a setpoint write notifies
// every setpoint that moved, the companion included).
func changedOrWritten(c contract.Change, ids ...datatype.AttributeID) bool {
	if c.Origin != contract.OriginCommand && c.Origin != contract.OriginControllerWrite {
		return false
	}
	return touched(c, ids)
}

// colorTempLimitsInOrder swaps a crossed ColorTempPhysicalMin/MaxMireds pair:
// Home Assistant passes the limits as the integration states them, unordered,
// and a limit the entity states may cross the other's default (light/const.py
// DEFAULT_MIN_KELVIN, DEFAULT_MAX_KELVIN @2026.12.2); go-fabric refuses every
// colour temperature against a crossed physical range.
// home-assistant-matter-hub orders them the same way (docs/by_design.md).
func colorTempLimitsInOrder(d *colorcontroldef.Declare) {
	lo, hi := d.Initial.ColorTempPhysicalMinMireds, d.Initial.ColorTempPhysicalMaxMireds
	if lo != nil && hi != nil && *lo > *hi {
		*lo, *hi = max(*hi, 1), *lo // Min's constraint starts at 1
	}
}

func touched(c contract.Change, ids []datatype.AttributeID) bool {
	return slices.ContainsFunc(ids, func(id datatype.AttributeID) bool { return slices.Contains(c.Attributes, id) })
}

// emit delivers command k of cluster ci, its payload rendered from the
// fields f reads. errUndelivered says that it reached no one: the command does
// not apply to the entity, a value has no payload (an enum value the row does
// not map), or no [Plan.OnChange] function is set. Any other error is that
// function's: the consumer refused the command.
func (b *binding) emit(ctx context.Context, ci, k int, f func(name string) (any, bool)) error {
	cmd := &b.row.Clusters[ci].Commands[k]
	if cmd.When != nil && !b.match(cmd.When) {
		return errUndelivered
	}
	payload, ok := b.render(cmd, f)
	if !ok {
		return errUndelivered
	}
	mc := model.Command{Entity: b.orig, Method: cmd.Method, Payload: payload}
	if cmd.Method == "" {
		mc.Role = model.RoleCommand
		if bd, ok := model.Bind(b.entity, model.RoleCommand); ok {
			mc.Slot = bd.Slot
		}
	}
	if err := b.plan.deliver(ctx, mc); err != nil {
		return err
	}
	if traceLine != nil {
		traceLine(b.row.ID, ci, k)
	}
	return nil
}

// errUndelivered is a command that reached no consumer.
var errUndelivered = errors.New("hamapping: the command reached no one")

// errNoConsumer is the errUndelivered of a plan without a [Plan.OnChange]
// function.
var errNoConsumer = fmt.Errorf("%w: no OnChange is set", errUndelivered)

// report delivers command k of cluster ci for a change the server has made
// already. The controller has its answer, so a consumer's refusal only goes
// into the record.
func (b *binding) report(ctx context.Context, ci, k int, f func(name string) (any, bool)) {
	if err := b.emit(ctx, ci, k, f); err != nil && !errors.Is(err, errUndelivered) {
		c := &b.row.Clusters[ci]
		b.note(refusal{cluster: c.Name, command: strings.Join(c.Commands[k].On, ","), status: contract.StatusSuccess, kind: refusalByConsumer})
	}
}

// handOut is one request of a controller on its way to the consumer: the
// commands the row makes of it, and what became of them.
type handOut struct {
	b            *binding
	ci           int
	sent, failed bool
	// unheard: no [Plan.OnChange] function was set.
	unheard bool
	refused error
}

func (b *binding) hand(ci int) *handOut { return &handOut{b: b, ci: ci} }

// emit is [binding.emit]; after a refusal nothing more of the request is
// handed out.
func (h *handOut) emit(ctx context.Context, k int, f func(name string) (any, bool)) {
	if h.refused != nil {
		return
	}
	switch err := h.b.emit(ctx, h.ci, k, f); {
	case err == nil:
		h.sent = true
	case errors.Is(err, errUndelivered):
		h.failed = true
		h.unheard = h.unheard || errors.Is(err, errNoConsumer)
	default:
		h.refused = err
	}
}

// answer is the request's answer: the consumer's refusal, status when nothing
// was delivered, else nil. what names the command or the write.
func (h *handOut) answer(status contract.Status, what string) error {
	switch {
	case h.refused != nil:
		return h.b.refusedBy(h.ci, h.refused, what)
	case h.failed && !h.sent:
		return h.b.undelivered(h.ci, status, what)
	}
	return nil
}

// consent is the answer to a change the server asks for before it makes it: an
// error when the consumer refused it or none is set. A change that is no command
// of the entity's (a setpoint of the mode it is not in) is the server's to hold.
func (h *handOut) consent(status contract.Status, what string) error {
	if h.refused == nil && !h.unheard {
		return nil
	}
	return h.answer(status, what)
}

// refusedBy is the answer to a command or write the consumer refused with
// err: the status err carries, FAILURE without one.
func (b *binding) refusedBy(ci int, err error, what string) error {
	se, ok := errors.AsType[contract.StatusError](err)
	if p, isPtr := errors.AsType[*contract.StatusError](err); !ok && isPtr && p != nil {
		se, ok = *p, true
	}
	if !ok || se.Status == contract.StatusSuccess {
		se = contract.StatusError{Status: contract.StatusFailure, Message: err.Error()}
	}
	b.note(refusal{cluster: b.row.Clusters[ci].Name, command: what, status: se.Status, kind: refusalByConsumer})
	return se
}

// unhanded is the answer to one command that emit did not hand out.
func (b *binding) unhanded(ci int, err error, status contract.Status, what string) error {
	if errors.Is(err, errUndelivered) {
		return b.undelivered(ci, status, what)
	}
	return b.refusedBy(ci, err, what)
}

// traceLine sees each row line a test run exercises: command k of cluster
// ci delivered (emit), or cluster ci patched by Apply (k -1). Only a test
// sets it (trace_test.go, TestMain); nil otherwise, and never set while
// the package runs.
var traceLine func(row string, ci, k int)

// undelivered is the answer to a controller's command or write the row
// could not hand on ([errUndelivered]): the status, never a silent
// success.
func (b *binding) undelivered(ci int, status contract.Status, what string) error {
	kind := refusalNotDelivered
	b.plan.mu.Lock()
	if b.plan.fn == nil {
		kind = refusalNoConsumer
	}
	b.plan.mu.Unlock()
	b.note(refusal{cluster: b.row.Clusters[ci].Name, command: what, status: status, kind: kind})
	return contract.StatusError{
		Status:  status,
		Message: fmt.Sprintf("%s: %s %s: %s cannot take it", b.row.ID, b.row.Clusters[ci].Name, what, quoted(b.key)),
	}
}

// discard reports command k of cluster ci as discarded: answered with the
// cluster's success, handed to no one but the plan's OnDiscard.
func (b *binding) discard(ctx context.Context, ci, k int) {
	c := &b.row.Clusters[ci]
	b.note(refusal{cluster: c.Name, command: c.Commands[k].On[0], status: contract.StatusSuccess, kind: refusalDiscarded})
	b.plan.deliverDiscard(ctx, Discard{Entity: b.orig, Cluster: c.Name, Command: c.Commands[k].On[0]})
}

// refuse is the refusal of command k of cluster ci, a
// contract.StatusError with the command's status, or nil when the command
// does not apply to the entity. Nothing is handed out: the entity has no
// action for the value.
func (b *binding) refuse(ci, k int) error {
	c := &b.row.Clusters[ci]
	cmd := &c.Commands[k]
	if cmd.When != nil && !b.match(cmd.When) {
		return nil
	}
	b.note(refusal{cluster: c.Name, command: cmd.On[0], status: cmd.Refuse, kind: refusalNoAction})
	return contract.StatusError{
		Status:  cmd.Refuse,
		Message: fmt.Sprintf("%s: %s %s: %s has no action for the value", b.row.ID, c.Name, cmd.On[0], quoted(b.key)),
	}
}

// render is a command's payload: one value, or a JSON object. A JSON field
// whose value is absent (a command field the request leaves out, an entity key
// the entity does not state) is left out of the object; a command field that is
// there but does not render fails the whole payload, so the command is not
// delivered in part.
func (b *binding) render(cmd *commandSpec, f func(string) (any, bool)) ([]byte, bool) {
	if cmd.Raw != nil {
		v, ok := b.out(cmd.Raw, f)
		if !ok {
			return nil, false
		}
		return []byte(format(v)), true
	}
	obj := map[string]any{}
	for i := range cmd.JSON {
		fld := &cmd.JSON[i]
		v, ok := b.out(&fld.Value, f)
		if !ok {
			if fld.Value.Field != "" {
				if raw, there := f(fld.Value.Field); there && !isNil(raw) {
					return nil, false
				}
			}
			continue
		}
		setPath(obj, fld.Key, v)
	}
	derive(obj, cmd.Derive, f)
	if len(obj) == 0 {
		return nil, false
	}
	out, err := json.Marshal(obj)
	return out, err == nil
}

func setPath(obj map[string]any, key string, v any) {
	parts := strings.Split(key, ".")
	for _, p := range parts[:len(parts)-1] {
		next, ok := obj[p].(map[string]any)
		if !ok {
			next = map[string]any{}
			obj[p] = next
		}
		obj = next
	}
	obj[parts[len(parts)-1]] = v
}

// out is one payload value: a constant (a number with a func converted for
// the entity), the entity's value (a catalog default), or a command field
// converted for the entity.
func (b *binding) out(v *valueSpec, f func(string) (any, bool)) (any, bool) {
	if v.HasConst && v.Func == "" {
		return v.Const, true
	}
	var raw any
	var ok bool
	switch {
	case v.HasConst:
		raw, ok = v.Const, true
	case v.Field != "":
		raw, ok = f(v.Field)
	default:
		raw, ok = describe(b.entity, v.From)
	}
	if !ok || isNil(raw) {
		return nil, false
	}
	if v.Enum != nil {
		n, ok := toInt(raw)
		if !ok {
			return nil, false
		}
		s, ok := v.Enum[n]
		return s, ok
	}
	if s, isString := raw.(string); isString {
		return s, true
	}
	x, ok := toFloat(raw)
	if !ok {
		return nil, false
	}
	y, ok := convert(b.entity, v, x)
	if !ok {
		return nil, false
	}
	return round(y, v.Digits), true
}

func isNil(v any) bool {
	if v == nil {
		return true
	}
	rv := reflect.ValueOf(v)
	return rv.Kind() == reflect.Pointer && rv.IsNil()
}

// derive adds the keys a conversion of several fields computes: the
// colour of an RGB light from the CIE x/y or the hue and saturation a
// controller set, or the hue and saturation of a light without xy from
// the CIE x/y, through go-fabric's colour conversions (matter.js
// ColorConversionUtils.ts xyToRgb, hsvToRgb; colorcontroldef.XYToRGB,
// HSVToRGB), at full brightness. CurrentX/Y are x/y times 65536,
// CurrentHue is the hue times 254/360 and CurrentSaturation the saturation
// times 254 (matter.js color-control.resource.ts:41-47, :58-64, :97-104 at
// 862ad75f).
func derive(obj map[string]any, name string, f func(string) (any, bool)) {
	num := func(field string) (float64, bool) {
		v, ok := f(field)
		if !ok {
			return 0, false
		}
		return toFloat(v)
	}
	var r, g, b float64
	switch name {
	case "rgb_from_xy":
		x, okx := num("CurrentX")
		y, oky := num("CurrentY")
		if !okx || !oky {
			return
		}
		r, g, b = colorcontroldef.XYToRGB(x/65536, y/65536)
	case "rgb_from_hs":
		h, okh := num("CurrentHue")
		s, oks := num("CurrentSaturation")
		if !okh || !oks {
			return
		}
		r, g, b = colorcontroldef.HSVToRGB(h*360/254, s/254, 1)
	case "hs_from_xy":
		x, okx := num("CurrentX")
		y, oky := num("CurrentY")
		if !okx || !oky {
			return
		}
		h, s := colorcontroldef.XYToHSV(x/65536, y/65536)
		setPath(obj, "color.h", round(h, 1))
		setPath(obj, "color.s", round(s*100, 1))
		return
	default:
		return
	}
	setPath(obj, "color.r", math.Round(r*255))
	setPath(obj, "color.g", math.Round(g*255))
	setPath(obj, "color.b", math.Round(b*255))
}
