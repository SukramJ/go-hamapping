// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 The go-hamapping Authors.

package hamapping

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"thingfabric.dev/go-fabric/contract"
	"thingfabric.dev/go-fabric/datatype"
	"thingfabric.dev/go-fabric/diagreport"
)

// SectionSource is the source name of every section the mapping adds to a
// diagnostic report ([diagreport.Section].Source).
const SectionSource = "go-hamapping"

// DiagnosticKinds are the kinds of go-fabric's diagnostic reports the
// mapping has a section for ([DiagnosticSection]):
//
//   - command: a controller's command on an endpoint reaches the
//     mapping's row, and the row decides whether it becomes a Home
//     Assistant command, is refused or is discarded. The report names
//     the endpoint; the section names the entities on it, the row and
//     the mapping's own refusals and discards — the "why" behind a
//     host-refused entry, whose text the public variant drops.
//   - composition: which entity became which endpoint, device type and
//     clusters, and why an entity did not, is the mapping's decision; the
//     report shows the endpoints, the section the decision behind each.
//
// Reachability, OTA, camera, pairing and startup reports concern the
// node's network, sessions and the controller: the mapping decides
// nothing there, so it has no section for them.
func DiagnosticKinds() []diagreport.Kind {
	return []diagreport.Kind{diagreport.KindCommand, diagreport.KindComposition}
}

// DiagnosticSection is the source of the mapping's sections of go-fabric's
// diagnostic reports of kind, nil for a kind the mapping has no section for: a
// host registers it for each of [DiagnosticKinds] on its node
// (node.Node.AddDiagnosticSection, which ignores a nil source). plans returns
// the plans whose devices the node serves now — every built plan the host has
// not closed; nil adds no section. The source finds an endpoint's entities by
// the endpoint numbers of the plans' own devices, so it needs nothing else of
// the node. It runs on go-fabric's recorder, bounded by the context go-fabric
// gives it; plans must not block.
//
// A section is structured and free of secrets: the entity id sits in the
// attribute "entity", the entity's name in "name", the endpoint's label in
// "label" and the device's name in "device", whose values go-fabric hashes in the public variant
// (and then scrubs from every text of the report); the row, the device
// type, the clusters, the verdict and the refusals sit in attributes the
// public variant keeps ("entry", "kind", "cluster", "result", "reason",
// "role", "detail", "status", "command") or in numbers and durations,
// and carry no identifier of their own — a verdict's reason that quotes
// the entity id is scrubbed with it.
func DiagnosticSection(kind diagreport.Kind, plans func() []*Plan) diagreport.SectionSource {
	if plans == nil {
		return nil
	}
	switch kind {
	case diagreport.KindCommand:
		return func(ctx context.Context, r *diagreport.Report) []diagreport.Section {
			return commandSections(ctx, r, plans)
		}
	case diagreport.KindComposition:
		return func(ctx context.Context, r *diagreport.Report) []diagreport.Section {
			return compositionSections(ctx, r, plans)
		}
	case diagreport.KindPairing, diagreport.KindReachability, diagreport.KindOTA, diagreport.KindCamera, diagreport.KindStartup:
	}
	return nil
}

// maxCompositionEntities bounds the entities a composition report's
// sections name, so a large home stays well inside go-fabric's report
// cap (diagreport.MaxBytes), which drops the host's sections as a whole.
// The entities of endpoints the report's changes touch come first, then
// the entities not fully mapped; the summary names how many were left
// out.
const maxCompositionEntities = 256

// maxRefusals is how many refusals and discards a binding keeps.
const maxRefusals = 8

// The refusal kinds of a [refusal].
const (
	// refusalNoAction: the row refuses the value: the entity has no
	// action for it (a row's refuse line).
	refusalNoAction = "no-action"
	// refusalNotDelivered: the row could not hand the command on: the
	// entity's state does not take it, or the value has no payload.
	refusalNotDelivered = "not-delivered"
	// refusalNoConsumer: no consumer function was set (Plan.OnChange).
	refusalNoConsumer = "no-consumer"
	// refusalByConsumer: the consumer's function refused it (Plan.OnChange).
	// For a change the server had made already the command is the attributes
	// and the status SUCCESS, which the controller heard.
	refusalByConsumer = "consumer-refused"
	// refusalOutOfRange: a ChangeToMode named a mode the select does not
	// list.
	refusalOutOfRange = "out-of-range"
	// refusalDiscarded: answered with the cluster's success and handed to
	// no one ([Discard]).
	refusalDiscarded = "discarded"
)

// refusal is one command the mapping did not hand to the consumer.
type refusal struct {
	at      time.Time
	cluster string
	command string
	status  contract.Status
	kind    string
}

// now is the clock of the refusal record; a test replaces it.
var now = time.Now

// note records r as b's newest refusal, keeping the last [maxRefusals].
func (b *binding) note(r refusal) {
	r.at = now()
	b.mu.Lock()
	defer b.mu.Unlock()
	if len(b.refusals) == maxRefusals {
		b.refusals = slices.Delete(b.refusals, 0, 1)
	}
	b.refusals = append(b.refusals, r)
}

// refused is a copy of b's refusals.
func (b *binding) refused() []refusal {
	b.mu.Lock()
	defer b.mu.Unlock()
	return slices.Clone(b.refusals)
}

// commandSections are the sections of a command report: one per entity on
// the report's endpoint (the primary and its riders), each with the
// mapping and the refusals within the report's window.
func commandSections(ctx context.Context, r *diagreport.Report, plans func() []*Plan) []diagreport.Section {
	if r == nil || r.Command == nil {
		return nil
	}
	ep := strconv.Itoa(int(r.Command.Endpoint))
	for _, p := range plans() {
		if ctx.Err() != nil {
			return nil
		}
		e, part := p.endpointOf(datatype.EndpointNumber(r.Command.Endpoint))
		if e == nil {
			continue
		}
		var out []diagreport.Section
		for i, k := range append([]string{e.Key}, e.Riders...) {
			title := "Mapping of endpoint " + ep
			if i > 0 {
				title += " (riding entity)"
			}
			s := p.section(title, k, e, i > 0)
			if part != "" {
				s.Attrs = append(s.Attrs, diagreport.Attr{Key: "part", Value: part})
			}
			s.Attrs = append(s.Attrs, refusalAttrs(p.bindingOf(k), window(r))...)
			out = append(out, s)
		}
		return out
	}
	return nil
}

// compositionSections are the sections of a composition report: a
// summary, then one per entity the plans decided on — the entities of the
// endpoints the report's changes touch first, then those not fully
// mapped, then the rest — at most [maxCompositionEntities].
func compositionSections(ctx context.Context, r *diagreport.Report, plans func() []*Plan) []diagreport.Section {
	if r == nil {
		return nil
	}
	touched := map[uint16]bool{}
	if c := r.Composition; c != nil {
		for i := range c.Changes {
			ch := &c.Changes[i]
			for _, l := range [][]uint16{ch.Added, ch.Changed} {
				for _, n := range l {
					touched[n] = true
				}
			}
		}
	}
	type entry struct {
		p       *Plan
		v       Verdict
		ep      *Endpoint
		rider   bool
		number  uint16
		hasNum  bool
		touched bool
	}
	// An entity can be in two plans: a host keeps an earlier plan live
	// while the node still serves its device (go-ha2fabric's stale groups
	// after a refused Replace). It is listed and counted once: from the
	// plan whose device the node serves, else from the first plan.
	var entries []entry
	at := map[string]int{}
	for _, p := range plans() {
		if ctx.Err() != nil {
			return nil
		}
		for _, v := range p.verdicts {
			en := entry{p: p, v: v}
			if ep, rider := p.endpointFor(v.Key); ep != nil {
				en.ep, en.rider = ep, rider
				if n, ok := p.numberOf(ep.Key); ok {
					en.number, en.hasNum = uint16(n), true
				}
				en.touched = en.hasNum && touched[en.number]
			}
			if i, dup := at[v.Key]; dup {
				if en.hasNum && !entries[i].hasNum {
					entries[i] = en
				}
				continue
			}
			at[v.Key] = len(entries)
			entries = append(entries, en)
		}
	}
	if len(entries) == 0 {
		return nil
	}
	counts := map[contract.EligibilityState]int{}
	endpoints := 0
	devices := map[any]bool{}
	for _, e := range entries {
		counts[e.v.State]++
		if e.ep != nil && !e.rider {
			endpoints++
		}
		if d := e.p.Device; d != nil && d.UID() != "" {
			devices[d.UID()] = true
		} else {
			devices[e.p] = true
		}
	}
	rank := func(e entry) int {
		switch {
		case e.touched:
			return 0
		case e.v.State != contract.EligibilityMappable:
			return 1
		}
		return 2
	}
	slices.SortStableFunc(entries, func(a, b entry) int {
		return cmp.Or(cmp.Compare(rank(a), rank(b)), cmp.Compare(a.number, b.number), strings.Compare(a.v.Key, b.v.Key))
	})
	dropped := max(0, len(entries)-maxCompositionEntities)
	entries = entries[:len(entries)-dropped]
	out := []diagreport.Section{{
		Source: SectionSource,
		Title:  "Mapping summary",
		Attrs: []diagreport.Attr{
			{Key: "devices", Value: strconv.Itoa(len(devices))},
			{Key: "endpoints", Value: strconv.Itoa(endpoints)},
			{Key: "mapped", Value: strconv.Itoa(counts[contract.EligibilityMappable])},
			{Key: "partial", Value: strconv.Itoa(counts[contract.EligibilityPartial])},
			{Key: "unmapped", Value: strconv.Itoa(counts[contract.EligibilityUnmappable])},
			{Key: "dropped", Value: strconv.Itoa(dropped)},
		},
		Text: "Each section below is one Home Assistant entity the mapping decided on: its row (entry), device type (kind), clusters and verdict. " +
			"Entities the host did not hand to the mapping are not listed here.",
	}}
	for _, e := range entries {
		var title string
		switch {
		case e.ep == nil:
			title = "Mapping of an entity without endpoint"
		case e.hasNum:
			title = "Mapping of endpoint " + strconv.Itoa(int(e.number))
		default:
			title = "Mapping of an endpoint the node does not serve"
		}
		if e.rider {
			title += " (riding entity)"
		}
		if e.touched {
			title += ", changed"
		}
		out = append(out, e.p.section(title, e.v.Key, e.ep, e.rider))
	}
	return out
}

// endpointOf is the endpoint whose built device, or one of whose parts,
// the node serves as endpoint number n; part names the part ("1", "2",
// …), "" for the endpoint's own device.
func (p *Plan) endpointOf(n datatype.EndpointNumber) (ep *Endpoint, part string) {
	for i := range p.Endpoints {
		e := &p.Endpoints[i]
		d := p.DeviceFor(e.Key)
		if d == nil {
			continue
		}
		if m, ok := d.EndpointNumber(); ok && m == n {
			return e, ""
		}
		for j, part := range d.Parts() {
			if m, ok := part.EndpointNumber(); ok && m == n {
				return e, strconv.Itoa(j + 1)
			}
		}
	}
	return nil, ""
}

// numberOf is the endpoint number the node serves entity key's device as,
// false when no node serves it.
func (p *Plan) numberOf(key string) (datatype.EndpointNumber, bool) {
	if d := p.DeviceFor(key); d != nil {
		return d.EndpointNumber()
	}
	return 0, false
}

// endpointFor is the endpoint entity key is on, and whether it rides
// there; nil for an entity without an endpoint.
func (p *Plan) endpointFor(key string) (*Endpoint, bool) {
	for i := range p.Endpoints {
		e := &p.Endpoints[i]
		if e.Key == key {
			return e, false
		}
		if slices.Contains(e.Riders, key) {
			return e, true
		}
	}
	return nil, false
}

// bindingOf is entity key's binding, nil for an unmapped entity.
func (p *Plan) bindingOf(key string) *binding {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.bindings[key]
}

// verdictOf is entity key's verdict.
func (p *Plan) verdictOf(key string) (Verdict, bool) {
	for _, v := range p.verdicts {
		if v.Key == key {
			return v, true
		}
	}
	return Verdict{}, false
}

// section is the mapping of entity key, on endpoint ep (nil when it has
// none) as its primary or riding on it.
func (p *Plan) section(title, key string, ep *Endpoint, rider bool) diagreport.Section {
	s := diagreport.Section{Source: SectionSource, Title: title}
	add := func(k, v string) {
		if v != "" {
			s.Attrs = append(s.Attrs, diagreport.Attr{Key: k, Value: v})
		}
	}
	add("entity", key)
	if b := p.bindingOf(key); b != nil && b.entity.Desc() != nil {
		add("name", b.entity.Desc().Name.Default)
	}
	if p.Device != nil {
		add("device", p.Device.Name.Default)
	}
	v, _ := p.verdictOf(key)
	add("entry", v.Row)
	add("result", v.State.String())
	add("reason", v.Reason)
	if name, ok := p.version.DeviceTypeName(v.DeviceType); ok && v.DeviceType != 0 {
		add("kind", name)
	} else if ep != nil && ep.Type != nil && !rider {
		add("kind", ep.Type.Name)
	}
	names := make([]string, 0, len(v.Clusters))
	for _, id := range v.Clusters {
		if n, ok := p.version.ClusterName(id); ok {
			names = append(names, n)
		} else {
			names = append(names, fmt.Sprintf("0x%04x", uint32(id)))
		}
	}
	add("cluster", strings.Join(names, ", "))
	if ep == nil {
		return s
	}
	if rider {
		add("role", "rider")
	} else {
		add("role", "primary")
		add("label", ep.Options.Name)
	}
	b := p.bindingOf(key)
	if b == nil {
		return s
	}
	var detail []string
	if f := features(b.entity); len(f) > 0 {
		detail = append(detail, "features: "+strings.Join(f, ", "))
	}
	if !rider {
		if b.verbatim {
			detail = append(detail, "name: the host's, kept as given")
		} else {
			detail = append(detail, "name: composed from the device's and the entity's")
		}
	}
	if b.ownStable {
		detail = append(detail, "stable key: the host's identity of the entity")
	} else {
		detail = append(detail, "stable key: the entity id")
	}
	p.mu.Lock()
	consumer := p.fn != nil
	p.mu.Unlock()
	if !consumer {
		detail = append(detail, "no consumer: a command is refused")
	}
	add("detail", strings.Join(detail, "; "))
	return s
}

// window is how far back a command report's window reaches, measured on
// the report's own clock: from the window's start (Command.Since) to the
// report's cut (End); 0 for the whole record. The refusals are stamped on
// the mapping's clock, which need not be the node's, so a refusal is
// compared by its age against this span, never by its time against
// Since.
func window(r *diagreport.Report) time.Duration {
	if r.Command.Since.IsZero() || r.End.IsZero() {
		return 0
	}
	return max(r.End.Sub(r.Command.Since), time.Nanosecond)
}

// refusalAttrs are b's refusals no older than within (0: all), oldest
// first, each as "refusal.N.…" attributes: the cluster and the command,
// the kind, the status answered and its age — how long before the
// section was made, which is when go-fabric cut the report. The age is
// measured on the mapping's own clock, the one that stamped the refusal.
func refusalAttrs(b *binding, within time.Duration) []diagreport.Attr {
	if b == nil {
		return nil
	}
	var out []diagreport.Attr
	n := 0
	at := now()
	for _, r := range b.refused() {
		if within > 0 && at.Sub(r.at) > within {
			continue
		}
		n++
		pre := "refusal." + strconv.Itoa(n) + "."
		out = append(out,
			diagreport.Attr{Key: pre + "cluster", Value: r.cluster},
			diagreport.Attr{Key: pre + "command", Value: r.command},
			diagreport.Attr{Key: pre + "kind", Value: r.kind},
			diagreport.Attr{Key: pre + "status", Value: r.status.String()},
			diagreport.Attr{Key: pre + "age", Value: at.Sub(r.at).Round(time.Millisecond).String()},
		)
	}
	return out
}
