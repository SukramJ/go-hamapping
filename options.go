// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 The go-hamapping Authors.

package hamapping

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"sukramj.dev/go-hamqtt/model"
	"thingfabric.dev/go-fabric/cluster/spec"
	modeselectdef "thingfabric.dev/go-fabric/cluster/spec/modeselect"
	thermostatdef "thingfabric.dev/go-fabric/cluster/spec/thermostat"
	"thingfabric.dev/go-fabric/contract"
	"thingfabric.dev/go-fabric/datatype"
)

// The materializers of a row's options (Cluster.Options): a list of the
// entity becomes the cluster's attributes and a controller's choice a
// model.Command of the options' method, its payload the chosen string.
// The generated code calls b.options<Cluster> from the declaration and
// b.options<Cluster>Apply from the state mapping; unmaterializable is
// the verdict's check at Map time.

// fromOptions is Options.List for Description.Options' codes.
const fromOptions = "desc.options"

// optionList is the list o names for the entity.
func optionList(e model.Entity, o *optionListSpec) []string {
	if o.List == fromOptions {
		if d := e.Desc().Options; d != nil {
			return d.Codes
		}
		return nil
	}
	key, _ := strings.CutPrefix(o.List, prefixEx)
	return list(e.Desc().Extra[key])
}

// optionCurrent is the entry the state names, as the entity spells it.
func (b *binding) optionCurrent(st *model.State, o *optionListSpec) (string, bool) {
	var raw any
	var ok bool
	if o.Current == fromState || strings.HasPrefix(o.Current, prefixSt) {
		raw, ok = lookupState(*st, o.Current)
	} else {
		raw, ok = describe(b.entity, o.Current)
	}
	s, isString := raw.(string)
	return s, ok && isString
}

// send delivers a choice to the entity's method, with [binding.emit]'s
// errors.
func (b *binding) send(ctx context.Context, method, payload string) error {
	return b.plan.deliver(ctx, model.Command{Entity: b.orig, Method: method, Payload: []byte(payload)})
}

// cut shortens s to at most n bytes, between two characters: go-fabric
// bounds a string by its UTF-8 bytes since v0.24.0, as matter.js does
// since #4995 (spec.StringLength; go-fabric CHANGELOG [0.24.0]). s is
// peer text: an invalid UTF-8 sequence becomes U+FFFD and a control,
// format or separator character is dropped first ([clean]), so a label is
// valid UTF-8 and prints as one line. n is not negative.
func cut(s string, n int) string { return clip(clean(s), n) }

// clip shortens s to at most n bytes, between two characters: it backs
// off over at most three continuation bytes, so on invalid UTF-8 it
// still keeps all but the last few bytes of n. n is not negative.
func clip(s string, n int) string {
	if len(s) <= n {
		return s
	}
	for i := 0; i < utf8.UTFMax-1 && n > 0 && !utf8.RuneStart(s[n]); i++ {
		n--
	}
	return s[:n]
}

// clean is peer text as a label carries it: an invalid UTF-8 sequence becomes
// U+FFFD, and a C0 or C1 control character (Cc), a format character (Cf:
// bidirectional overrides and isolates, zero-width space, byte order mark) and
// the line and paragraph separators (Zl, Zp) are dropped. Kept are the format
// characters text and emoji need and that neither reorder nor break a line: the
// zero width non-joiner and joiner U+200C, U+200D (Persian, emoji sequences)
// and the TAG characters U+E0020–U+E007F (subdivision flag emoji).
func clean(s string) string {
	return strings.Map(func(r rune) rune {
		if dropped(r) {
			return -1
		}
		return r
	}, strings.ToValidUTF8(s, "\uFFFD"))
}

// dropped reports whether clean drops r.
func dropped(r rune) bool {
	if r == zwnj || r == zwj || r >= tagFirst && r <= tagLast {
		return false
	}
	return unicode.In(r, unicode.Cc, unicode.Cf, unicode.Zl, unicode.Zp)
}

// The format characters clean keeps.
const (
	zwnj     = '\u200c'
	zwj      = '\u200d'
	tagFirst = '\U000E0020'
	tagLast  = '\U000E007F'
)

// The limits a list must fit: SupportedModes holds at most 255 entries
// (go-fabric cluster/spec/modeselect/definition_gen.go:277 @v0.52.0,
// "max 255"), so every mode 0..254 is a uint8 (ModeOptionStruct.Mode:
// go-fabric cluster/spec/modeselect/definition_gen.go:63 @v0.52.0); a
// label and the description at most 64 bytes
// (go-fabric cluster/spec/modeselect/definition_gen.go:62,260 @v0.52.0).
const (
	maxModes     = 255
	maxLabel     = 64
	selectNoName = "Select"
)

// unmaterializable names why a row's options cannot be materialized for
// the entity, or returns "".
func unmaterializable(e model.Entity, row *rowSpec) string {
	for ci := range row.Clusters {
		c := &row.Clusters[ci]
		if c.ID == thermostatdef.ClusterID {
			if why := setpointBounds(e, row, ci); why != "" {
				return why
			}
		}
		if c.Options == nil {
			continue
		}
		if why := checkOptions(c.ID, optionList(e, c.Options)); why != "" {
			return why
		}
	}
	return ""
}

// setpointBounds names why a Thermostat entity's setpoint limits cannot be
// built, or returns "". The limits are the row's AbsMin/AbsMax
// SetpointLimit mappings of cluster ci, a missing min_temp or max_temp
// read as Home Assistant's default for it (the mapping's Absent), each
// compared as the int16 go-fabric is given. go-fabric refuses the device
// (go-fabric cluster/thermo/setpoints.go:303-351 @v0.52.0) when, on a served
// side, the lower limit is above the upper — the bounds are not swapped,
// which one is wrong is the source's to say. A row that selects AutoMode
// declares MinSetpointDeadBand 0 (rows/climate.yaml), so the deadband
// sets no span of its own.
func setpointBounds(e model.Entity, row *rowSpec, ci int) string {
	b := &binding{entity: e, row: row}
	c := &row.Clusters[ci]
	for _, side := range []string{"Heat", "Cool"} {
		lo, okLo := b.limit(c, "AbsMin"+side+"SetpointLimit")
		hi, okHi := b.limit(c, "AbsMax"+side+"SetpointLimit")
		if !okLo || !okHi {
			continue
		}
		if lo.n > hi.n {
			return fmt.Sprintf("min_temp %s is above max_temp %s", lo.text, hi.text)
		}
	}
	return ""
}

// boundValue is a setpoint limit as go-fabric is given it, and as the
// entity states it for a reason.
type boundValue struct {
	n    int16
	text string
}

// limit is the value of the cluster's initial mapping of attr that
// applies to the entity.
func (b *binding) limit(c *clusterSpec, attr string) (boundValue, bool) {
	for i := range c.Initial {
		a := &c.Initial[i]
		if a.Name != attr || !b.applies(nil, a) {
			continue
		}
		y, ok := b.attrNumber(nil, a)
		if !ok {
			return boundValue{}, false
		}
		raw, stated := b.attr(nil, a)
		if _, num := toFloat(raw); !num {
			stated = false
		}
		text := fmt.Sprint(raw)
		switch raw.(type) {
		case string, json.Number: // peer text: quoted as every reason quotes it
			text = quoted(text)
		}
		if q := a.Value.Absent; !stated && q != nil {
			text = fmt.Sprintf("%v %s (Home Assistant's default)", q.Value, q.Unit)
		}
		return boundValue{n: conv[int16](y), text: text}, true
	}
	return boundValue{}, false
}

// checkOptions is the check of one materializer's list.
func checkOptions(cluster datatype.ClusterID, l []string) string {
	if cluster == modeselectdef.ClusterID {
		if len(l) == 0 {
			return "a select without options has no modes"
		}
		if len(l) > maxModes {
			return fmt.Sprintf("a select with %d options has more than ModeSelect's %d modes", len(l), maxModes)
		}
	}
	return ""
}

// --- ModeSelect ---------------------------------------------------------

// optionsModeSelect serves a select on ModeSelect's generated server: one
// mode per option, its index the mode (0-based, as matter-hub's
// mode-select-server.ts:10-16 at 664575a), the label the option; the
// description the entity's name; ChangeToMode for a known mode delivers
// the option, for another answers INVALID_COMMAND. The kit's server needs
// a live ModeSource (go-fabric device/defaults_declared.go:153-161 @v0.52.0);
// without one the declaration keeps the generated server, which the
// handler and the Initial serve.
func (b *binding) optionsModeSelect(d *modeselectdef.Declare, ci int) {
	o := b.row.Clusters[ci].Options
	l := slices.Clone(optionList(b.entity, o))
	labels := modeLabels(l)
	modes := make([]modeselectdef.ModeOptionStruct, len(l))
	for i := range l {
		modes[i] = modeselectdef.ModeOptionStruct{Label: labels[i], Mode: uint8(i)} //nolint:gosec // len(l) <= maxModes (unmaterializable)
	}
	desc := cut(b.name(), maxLabel)
	if desc == "" {
		desc = selectNoName
	}
	var first uint8
	d.Initial.SupportedModes = &modes
	d.Initial.Description = &desc
	d.Initial.CurrentMode = &first
	d.Initial.StandardNamespace = new(spec.NullOf[modeselectdef.Namespace]())
	d.HandleChangeToMode = func(ctx context.Context, req modeselectdef.ChangeToModeRequest) (struct{}, error) {
		if int(req.NewMode) >= len(l) {
			b.note(refusal{cluster: b.row.Clusters[ci].Name, command: "ChangeToMode", status: contract.StatusInvalidCommand, kind: refusalOutOfRange})
			return struct{}{}, contract.StatusError{Status: contract.StatusInvalidCommand, Message: fmt.Sprintf("mode %d of %d", req.NewMode, len(l))}
		}
		if err := b.send(ctx, o.Method, l[req.NewMode]); err != nil {
			return struct{}{}, b.unhanded(ci, err, contract.StatusInvalidCommand, "ChangeToMode")
		}
		return struct{}{}, nil
	}
}

// modeLabels are the options' labels: each cut to maxLabel bytes, and a
// label equal to an earlier one numbered " (n)" (n = 2, 3, … until it is
// new), its base cut so the whole fits. ModeSelect does not require
// distinct labels, but a controller shows only the label; the option sent
// is the list's by index either way.
func modeLabels(l []string) []string {
	out := make([]string, len(l))
	seen := make(map[string]bool, len(l))
	next := map[string]int{}
	for i, s := range l {
		base := cut(s, maxLabel)
		if base == "" {
			// Nothing printable: the option's position names it.
			base = fmt.Sprintf("Option %d", i+1)
		}
		label := base
		for n := max(next[base], 2); seen[label]; n++ {
			suffix := fmt.Sprintf(" (%d)", n)
			label = cut(base, maxLabel-len(suffix)) + suffix
			next[base] = n + 1
		}
		seen[label] = true
		out[i] = label
	}
	return out
}

// optionsModeSelectApply sets CurrentMode to the index of the current option.
// A state that names none of the list (unknown, an option the entity does not
// state) leaves the last one: CurrentMode cannot be null, and the first option
// would be one Home Assistant never reported.
func (b *binding) optionsModeSelectApply(p *modeselectdef.Patch, st *model.State, ci int) int {
	o := b.row.Clusters[ci].Options
	cur, _ := b.optionCurrent(st, o)
	i := slices.Index(optionList(b.entity, o), cur)
	if i < 0 {
		return 0
	}
	mode := uint8(i) //nolint:gosec // an index below maxModes
	p.CurrentMode = &mode
	return 1
}

// name is the entity's name as the endpoint's label takes it: the
// source's verbatim name (Options.Name), else the description's.
func (b *binding) name() string {
	if f := b.plan.opts.Name; f != nil {
		if n, verbatim := f(b.orig); verbatim && n != "" {
			return n
		}
	}
	return b.entity.Desc().Name.Default
}
