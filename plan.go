// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 The go-hamapping Authors.

package hamapping

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"sync"

	"sukramj.dev/go-hamqtt/model"
	bdbidef "thingfabric.dev/go-fabric/cluster/spec/bridgeddevicebasicinformation"
	"thingfabric.dev/go-fabric/contract"
	"thingfabric.dev/go-fabric/device"
	"thingfabric.dev/go-fabric/schema"
	"thingfabric.dev/go-fabric/surface"
)

// ErrNotBuilt is the error of a [Patch] applied before [Plan.Build].
var ErrNotBuilt = errors.New("hamapping: plan not built")

// BuildError is [Plan.Build]'s refusal of one endpoint: go-fabric refused
// the device of entity Key (decided by Row), or its component device Part.
// Riders are the entities riding on that endpoint, which lose it too;
// Owner names the one whose declarations were refused. A consumer takes it
// with errors.As, drops Owner and maps the rest again;
// Unwrap reaches go-fabric's error.
type BuildError struct {
	// Key is the entity's key, Row the row that decided.
	Key, Row string
	// Part is the device type name of the refused component device; empty
	// for the endpoint's own device.
	Part string
	// Riders are the keys of the entities riding on the endpoint.
	Riders []string
	// Owner is the key of the entity whose declarations go-fabric
	// refused: Key or one of Riders. It is measured, not read from Err:
	// the endpoint is built again from the primary's own declarations
	// alone — refused, Owner is Key — and then with each rider's added in
	// Riders order; Owner is the first rider whose addition is refused.
	// When no rider isolates the refusal (only the endpoint as a whole,
	// or a change made to Endpoint.Declarations after Map, is refused)
	// and for a refused Part, Owner is Key.
	Owner string
	// Err is go-fabric's error.
	Err error
}

func (e *BuildError) Error() string {
	if e.Part != "" {
		return fmt.Sprintf("hamapping: entity %s (row %s): part %s: %v", quoted(e.Key), e.Row, e.Part, e.Err)
	}
	return fmt.Sprintf("hamapping: entity %s (row %s): %v", quoted(e.Key), e.Row, e.Err)
}

func (e *BuildError) Unwrap() error { return e.Err }

// rideOnPrimary is [rowSpec].Ride for a row whose clusters ride on the
// device's primary endpoint.
const rideOnPrimary = "primary"

// Verdict is the verdict on one entity: go-fabric's eligibility verdict (Mappable,
// Partial or Unmappable, with a reason an operator can read, and for a
// mapped entity its device type and clusters), the entity's key and the
// row that decided.
type Verdict struct {
	Key string
	Row string
	contract.EligibilityVerdict
}

// Endpoint is one endpoint of a [Plan]: the entity it serves, the device
// type and the declarations [Plan.Build] constructs it from.
type Endpoint struct {
	// Key is the entity's key.
	Key string
	// Row is the row that decided.
	Row string
	// Type is the device type.
	Type *device.Type
	// Options are the device's options: its stable key, name, vendor, the
	// device it is a function of and the surface policies given to Map.
	Options device.Options
	// Declarations are the cluster declarations of the row, and of the
	// rows that ride on this endpoint.
	Declarations []device.Declaration
	// Features are the entity's feature flag names (the catalog's).
	Features []string
	// Bindings are the entity's bindings.
	Bindings []model.Binding
	// Riders are the keys of the entities whose clusters ride on this
	// endpoint (a battery sensor's PowerSource).
	Riders []string
}

// Patch is one typed change [Plan.Apply] made: the <cluster>def.Patch
// set on the cluster's server, or the reachability set.
type Patch struct {
	Key     string
	Cluster string
	// Value is the typed <cluster>def.Patch; for a measurement source (a
	// riding battery's PowerSource, a Measurement row's concentration)
	// the float64 measurement, Cluster then naming the measurement kind,
	// or nil when the state holds no reading (unknown, unavailable, no
	// number); nil for a reachability change.
	Value any
	// Reachable is the reachability set; nil for a cluster patch.
	Reachable *bool
	// Events are the events emitted on the cluster, by name; nil
	// otherwise.
	Events []string
	// Err is what the Set returned, or for a reachability patch what
	// Device.SetReachable returned.
	Err error
}

// Plan is the mapping of one device's entities onto go-fabric's device
// kit: one endpoint per mapped entity. [Map] makes it; [Plan.Build]
// constructs the devices, [Plan.Apply] carries an entity's state onto
// them and [Plan.OnChange] hands a controller's command back as a
// model.Command.
type Plan struct {
	Device    *model.Device
	Endpoints []Endpoint

	// policies are the host's, handed to every device; version is the
	// profile of the Matter version they name.
	policies surface.Policies
	version  *schema.VersionProfile
	opts     Options
	bindings map[string]*binding
	// verdicts are Map's verdicts, as Map returned them: the diagnostic
	// sections' record of every entity's decision (diagnostics.go).
	verdicts []Verdict
	devices  map[string]*device.Device

	mu        sync.Mutex
	fn        func(context.Context, model.Command) error
	discardFn func(context.Context, Discard)
	unsub     []func()
	built     bool
	closed    bool
}

// Discard is a controller's command a row answers with the cluster's
// success and hands to no one: the entity has no action for it (an Off on
// a plug that only activates; a Toggle of a mute no service toggles). It
// is what the cluster's own server would otherwise run without the daemon
// hearing of it, made visible so the daemon can log it.
type Discard struct {
	Entity  model.Entity
	Cluster string
	Command string
}

// Options adjust [Map]. The zero value is the default.
type Options struct {
	// StableKey returns the identity of an entity that survives a change
	// of its [model.Entity.Key]: a registry id the source keeps across a
	// rename. An endpoint's stable key (device.Options.StableKey, which
	// go-fabric turns into the endpoint number) is the device's UID, "/"
	// and this identity. Nil, or an empty result, is the entity's Key.
	// Key stays the address of everything else: the verdict, the
	// endpoint's Key, [Plan.Apply] and [Plan.DeviceFor].
	//
	// The device's UID is part of the key, so it has to survive as well: an
	// entity without a device must not get one made from its Key, and an
	// entity that moves to another device gets a new endpoint number.
	//
	// go-hamqtt's model has no entity identity besides Key (model.Entity:
	// go-hamqtt model/entity.go:27-40 @v0.47.0), so the source supplies it
	// here.
	StableKey func(model.Entity) string

	// Name returns an entity's name as the source holds it. When verbatim
	// is true and name is not empty, name is the endpoint's NodeLabel as
	// given — without the device name in front, cut to go-fabric's 32-byte
	// limit the way device.ComposeNodeLabel cuts — because a name a user
	// typed in a UI is final. When verbatim is false, or name is empty, or
	// Name is nil, the label is composed as without the option: the
	// device name and the entity name (device.ComposeNodeLabel).
	Name func(model.Entity) (name string, verbatim bool)

	// Ports returns the host object whose interfaces the clusters a row
	// marks `ports: host` run on — go-fabric's port interfaces of those
	// clusters (cluster/spec/webrtctransportprovider.ProviderPort;
	// cluster/spec/cameraavstreammanagement.VideoStreamPort,
	// AudioStreamPort, SnapshotStreamPort, SnapshotCapturePort). nil, or
	// an object that lacks a port the cluster needs, skips the row for
	// that entity with a verdict ("<row>: the consumer serves no host
	// ports for <cluster>"). It is asked once per entity, during [Map],
	// with the consumer's own entity. Nothing here bounds the sessions or
	// streams the ports serve: without [WebRTCSessionBounds] on the host
	// object the WebRTC session count is go-fabric's unbounded default,
	// so a host bounds what it serves.
	Ports func(e model.Entity) any
}

// Map plans dev's entities: every entity gets a verdict (a nil entity, or
// one without a description, is skipped: it has no key), every mapped one
// an endpoint — but a row that rides ([rideOnPrimary]) puts its clusters
// on the device's primary endpoint when there is one. The order of
// entities does not matter: the verdicts follow it, but the endpoints are
// ordered by their stable key ([StableKey], compared byte-wise; the Key
// breaks a tie), so the primary endpoint, Endpoints[0], is the mapped
// entity with the smallest stable key among those whose row does not
// ride, and a primary's Riders are in the same order. opts is at most one
// [Options]; a later one's non-nil fields override an earlier one's.
//
// policies are the surface policies of the node that serves the plan, the
// same value as its node.Config.Surface: they name the Matter version the
// device types are read and every device is built at, and [Plan.Build] hands
// them to each device (device.Options.Surface). The mapping chooses no version
// of its own. Policies go-fabric does not accept (surface.Policies.Validate)
// are the only error, go-fabric's own: errors.Is finds surface.ErrNoVersion
// for policies without a version, surface.ErrUnsupportedVersion for a version
// go-fabric does not serve and surface.ErrLevelAboveVersion for a level of a
// later version.
func Map(policies surface.Policies, dev *model.Device, entities []model.Entity, opts ...Options) (*Plan, []Verdict, error) {
	p, err := newPlan(policies, dev, mergeOptions(opts))
	if err != nil {
		return nil, nil, err
	}
	verdicts := make([]Verdict, 0, len(entities))
	type pending struct {
		b *binding
		v int
	}
	var riders []pending
	seen, identities := map[string]bool{}, map[string]string{}
	for _, orig := range entities {
		if orig == nil || orig.Desc() == nil {
			continue
		}
		e, tooLong := snap(orig)
		row := find(e)
		v := verdict(p.version, e, row)
		switch {
		case seen[e.Key()]:
			v = Verdict{Key: e.Key(), Row: v.Row}
			v.State, v.Reason = contract.EligibilityUnmappable, fmt.Sprintf("duplicate key %s: an earlier entity has it", quoted(e.Key()))
		case tooLong != "" && v.State != contract.EligibilityUnmappable:
			v = Verdict{Key: e.Key(), Row: v.Row}
			v.State, v.Reason = contract.EligibilityUnmappable, tooLong
		}
		seen[e.Key()] = true
		stable := stableKey(dev, e, p.opts)
		if v.State != contract.EligibilityUnmappable {
			// go-fabric would refuse the second endpoint of one stable key only
			// when the host adds it, after a verdict that called it mappable.
			if first, taken := identities[stable]; taken {
				v = Verdict{Key: e.Key(), Row: v.Row}
				v.State, v.Reason = contract.EligibilityUnmappable, fmt.Sprintf("the identity of %s: Options.StableKey returns the same for both", quoted(first))
			} else {
				identities[stable] = e.Key()
			}
		}
		verdicts = append(verdicts, v)
		if v.State == contract.EligibilityUnmappable {
			continue
		}
		b := &binding{plan: p, row: row, entity: e, orig: orig, key: e.Key(), stable: stable}
		b.verbatim, b.ownStable = p.verbatim(orig), p.ownStable(orig)
		if row.Ride == rideOnPrimary {
			p.bindings[b.key] = b
			riders = append(riders, pending{b, len(verdicts) - 1})
			continue
		}
		ep := p.endpoint(b)
		if b.noPorts != "" {
			verdicts[len(verdicts)-1] = unservedVerdict(b)
			continue
		}
		p.bindings[b.key] = b
		p.Endpoints = append(p.Endpoints, ep)
	}
	byStable := func(x, y *binding) int {
		return cmp.Or(strings.Compare(x.stable, y.stable), strings.Compare(x.key, y.key))
	}
	slices.SortStableFunc(p.Endpoints, func(x, y Endpoint) int { return byStable(p.bindings[x.Key], p.bindings[y.Key]) })
	slices.SortStableFunc(riders, func(x, y pending) int { return byStable(x.b, y.b) })
	primaries := len(p.Endpoints)
	for _, r := range riders {
		if primaries == 0 {
			ep := p.endpoint(r.b)
			if r.b.noPorts != "" {
				delete(p.bindings, r.b.key)
				verdicts[r.v] = unservedVerdict(r.b)
				continue
			}
			p.Endpoints = append(p.Endpoints, ep)
			continue
		}
		primary := &p.Endpoints[0]
		if m := r.b.row.RideMeasurement; m != nil {
			r.b.measure = &measure{class: m.Class, grades: m.AirQuality}
			r.b.decls = []device.Declaration{device.Measurement(r.b.measure)}
			primary.Declarations = append(primary.Declarations, r.b.decls...)
		} else {
			decls := declarations(r.b)
			if r.b.noPorts != "" {
				delete(p.bindings, r.b.key)
				verdicts[r.v] = unservedVerdict(r.b)
				continue
			}
			r.b.decls = decls
			primary.Declarations = append(primary.Declarations, decls...)
		}
		primary.Riders = append(primary.Riders, r.b.key)
		verdicts[r.v].DeviceType = primary.Type.ID
	}
	p.verdicts = slices.Clone(verdicts)
	return p, verdicts, nil
}

// newPlan is a plan of dev without entities, at the Matter version policies
// name.
func newPlan(policies surface.Policies, dev *model.Device, opts Options) (*Plan, error) {
	if err := policies.Validate(); err != nil {
		return nil, fmt.Errorf("hamapping: surface policies: %w", err)
	}
	version, err := policies.Version.Profile()
	if err != nil {
		return nil, fmt.Errorf("hamapping: surface policies: %w", err)
	}
	return &Plan{
		Device: dev, policies: policies, version: version, opts: opts,
		bindings: map[string]*binding{}, devices: map[string]*device.Device{},
	}, nil
}

// mergeOptions is the [Options] Map and [StableKey] take from opts: a
// later one's non-nil fields override an earlier one's.
func mergeOptions(opts []Options) Options {
	var m Options
	for _, o := range opts {
		if o.StableKey != nil {
			m.StableKey = o.StableKey
		}
		if o.Name != nil {
			m.Name = o.Name
		}
		if o.Ports != nil {
			m.Ports = o.Ports
		}
	}
	return m
}

// StableKey is the stable key [Map] gives the endpoint of entity e of
// dev (its Endpoint.Options.StableKey), with the same opts: dev's UID,
// "/" and the entity's identity — [Options].StableKey's result, or the
// entity's Key when the option is nil or returns "". Without a device, or
// with a device without a UID, it is the identity alone. A consumer keys
// what it keeps about an endpoint by it before or without a [Plan]. e is
// not nil.
func StableKey(dev *model.Device, e model.Entity, opts ...Options) device.StringKey {
	return device.StringKey(stableKey(dev, e, mergeOptions(opts)))
}

// stableKey is [StableKey] with merged options.
func stableKey(dev *model.Device, e model.Entity, o Options) string {
	stable := e.Key()
	if o.StableKey != nil {
		if id := o.StableKey(outer(e)); id != "" {
			stable = id
		}
	}
	if uid := dev.UID(); uid != "" { // UID is "" for a nil device
		return uid + "/" + stable
	}
	return stable
}

// find returns the first row of the entity's platform that matches it,
// or nil.
func find(e model.Entity) *rowSpec {
	platform := string(e.Platform())
	for i := range rows {
		if rows[i].Platform == platform && matches(e, &rows[i].When) {
			return &rows[i]
		}
	}
	return nil
}

// verdict is the verdict of row on e at Matter version p.
func verdict(p *schema.VersionProfile, e model.Entity, row *rowSpec) Verdict {
	v := Verdict{Key: e.Key()}
	if row == nil {
		v.State = contract.EligibilityUnmappable
		v.Reason = fmt.Sprintf("no row for platform %s", quoted(string(e.Platform())))
		if dc := e.Desc().DeviceClass; dc != "" {
			v.Reason += fmt.Sprintf(" with device_class %s", quoted(string(dc)))
		}
		return v
	}
	v.Row = row.ID
	reason := strings.ReplaceAll(row.Reason, "{device_class}", quoted(string(e.Desc().DeviceClass)))
	if row.Type == nil || row.State == contract.EligibilityUnmappable {
		v.State, v.Reason = contract.EligibilityUnmappable, reason
		return v
	}
	typ := row.Type(p)
	if typ == nil || slices.ContainsFunc(row.Parts, func(part partSpec) bool { return part.Type(p) == nil }) {
		v.State = contract.EligibilityUnmappable
		v.Reason = fmt.Sprintf("Matter %s has no device type for row %s", p.Line(), row.ID)
		return v
	}
	if missing := unconvertible(e, row); missing != "" {
		v.State, v.Reason = contract.EligibilityUnmappable, missing
		return v
	}
	if why := unmaterializable(e, row); why != "" {
		v.State, v.Reason = contract.EligibilityUnmappable, why
		return v
	}
	v.State, v.Reason = row.State, reason
	var caveats []string
	if reason != "" {
		caveats = append(caveats, reason)
	}
	for i := range row.Caveats {
		if matches(e, &row.Caveats[i].When) {
			caveats = append(caveats, strings.ReplaceAll(row.Caveats[i].Reason, "{device_class}", quoted(string(e.Desc().DeviceClass))))
		}
	}
	if len(caveats) > 0 {
		v.State, v.Reason = contract.EligibilityPartial, strings.Join(caveats, "; ")
	}
	v.DeviceType = typ.ID
	for i := range row.Clusters {
		v.Clusters = append(v.Clusters, row.Clusters[i].ID)
	}
	return v
}

// unconvertible names a unit the row cannot convert for the entity, or
// returns "".
func unconvertible(e model.Entity, row *rowSpec) string {
	if m := row.Measurement; m != nil && m.Value.Units != nil {
		u := unitOf(e, &m.Value)
		if _, ok := m.Value.Units[u]; !ok {
			return fmt.Sprintf("unit %s of device_class %s has no conversion in row %s", quoted(u), quoted(string(e.Desc().DeviceClass)), row.ID)
		}
	}
	for i := range row.Clusters {
		for j := range row.Clusters[i].Attributes {
			a := &row.Clusters[i].Attributes[j]
			if a.Value.Units == nil || (a.When != nil && !matches(e, a.When)) {
				continue
			}
			u := unitOf(e, &a.Value)
			if _, ok := a.Value.Units[u]; !ok {
				return fmt.Sprintf("unit %s of device_class %s has no conversion in row %s", quoted(u), quoted(string(e.Desc().DeviceClass)), row.ID)
			}
		}
	}
	return ""
}

// endpoint is the endpoint of b's entity on its own device.
func (p *Plan) endpoint(b *binding) Endpoint {
	e := b.entity
	// Clipped: a rider's declarations appended to the endpoint's list
	// leave the binding's own untouched.
	b.decls = slices.Clip(append(declarations(b), p.bridgedInfo()...))
	return Endpoint{
		Key: b.key, Row: b.row.ID, Type: b.row.Type(p.version),
		Options:      p.options(e),
		Declarations: b.decls,
		Features:     features(e),
		Bindings:     slices.Clone(e.Bindings()),
	}
}

// declarations are the cluster declarations of b's row; a Measurement
// row's are its measurement source, whose go-fabric servers serve its
// clusters.
func declarations(b *binding) []device.Declaration {
	if m := b.row.Measurement; m != nil {
		b.measure = &measure{class: m.Class, grades: m.AirQuality}
		return []device.Declaration{device.Measurement(b.measure)}
	}
	out := make([]device.Declaration, 0, len(b.row.Clusters))
	for ci := range b.row.Clusters {
		if d := b.row.Clusters[ci].declare; d != nil {
			out = append(out, d(b, ci))
		}
	}
	return out
}

// maxVendor is the bound of Options.Vendor in bytes: go-fabric serves it
// as BridgedDeviceBasicInformation VendorName, "max 32" UTF-8 bytes, and
// refuses a longer one since v0.23.0 instead of cutting it
// (go-fabric cluster/spec/bridgeddevicebasicinformation/definition_gen.go:306-312 @v0.52.0,
// go-fabric device/bridged_basic_information.go:97-106 @v0.52.0,
// go-fabric endpoint/spec.go:59-63 @v0.52.0).
const maxVendor = 32

// maxSerial is the bound of BridgedDeviceBasicInformation SerialNumber in
// bytes, "max 32"
// (go-fabric cluster/spec/bridgeddevicebasicinformation/definition_gen.go:418-424 @v0.52.0),
// counted in UTF-8 bytes (go-fabric cluster/specserver/write.go:311 and
// cluster/spec/bounds.go:49-51 @v0.52.0);
// go-fabric refuses a longer stated value instead of cutting it
// (go-fabric device/bridged_basic_information.go:70-95 @v0.52.0).
const maxSerial = 32

// maxProductName is the bound of BridgedDeviceBasicInformation
// ProductName in bytes, "max 32"
// (go-fabric cluster/spec/bridgeddevicebasicinformation/definition_gen.go:321-327 @v0.52.0),
// counted as SerialNumber is; go-fabric refuses a longer stated value
// instead of cutting it, as it refuses a SerialNumber.
const maxProductName = 32

// bridgedInfo states what the Home Assistant device says of itself as the
// bridged endpoint's BridgedDeviceBasicInformation: go-fabric serves
// VendorName, VendorID, ProductName, ProductID, ProductLabel and
// SerialNumber only when the host states them, and derives none
// (go-fabric endpoint/spec.go:64-79 @v0.52.0).
//
//   - SerialNumber is the device's serial_number, cut to 32 bytes between
//     two characters (issue #37). Every endpoint of the device states the
//     same serial — it is the physical device's (docs/by_design.md,
//     "Every endpoint of a device carries its serial number").
//   - ProductName is the device's model, else its model_id, cut to 32
//     bytes between two characters (issue #71; docs/by_design.md, "A
//     bridged endpoint's ProductName is the device's model").
//
// The vendor is Options.Vendor ([Plan.options]); VendorID and ProductID
// are not stated, Home Assistant knows no CSA vendor or product id. A
// blank value states nothing; a device stating neither declares nothing.
// It is added in endpoint, once per endpoint: a rider's declarations go
// to the primary's list, and a cluster declared twice is refused.
func (p *Plan) bridgedInfo() []device.Declaration {
	if p.Device == nil {
		return nil
	}
	var patch bdbidef.Patch
	if sn := strings.TrimSpace(p.Device.SerialNumber); sn != "" {
		sn = cut(sn, maxSerial)
		patch.SerialNumber = &sn
	}
	product := strings.TrimSpace(p.Device.Model)
	if product == "" {
		product = strings.TrimSpace(p.Device.ModelID)
	}
	if product != "" {
		product = cut(product, maxProductName)
		patch.ProductName = &product
	}
	if patch.SerialNumber == nil && patch.ProductName == nil {
		return nil
	}
	return []device.Declaration{bdbidef.Declare{Initial: patch}}
}

// ownDevice is the device key of an endpoint without a Home Assistant
// device: its stable key, typed apart from a device UID.
type ownDevice string

// verbatim reports whether the source names entity e verbatim
// (Options.Name), as [Plan.options] takes the name.
func (p *Plan) verbatim(e model.Entity) bool {
	if p.opts.Name == nil {
		return false
	}
	n, v := p.opts.Name(outer(e))
	return v && n != ""
}

// ownStable reports whether the source gives entity e an identity of its
// own (Options.StableKey), as [stableKey] takes it.
func (p *Plan) ownStable(e model.Entity) bool {
	return p.opts.StableKey != nil && p.opts.StableKey(outer(e)) != ""
}

// options are the device options of an entity's endpoint.
func (p *Plan) options(e model.Entity) device.Options {
	var devName, vendor, uid string
	if p.Device != nil {
		devName, vendor, uid = p.Device.Name.Default, p.Device.Manufacturer, p.Device.UID()
	}
	key := e.Key()
	stable := stableKey(p.Device, e, p.opts)
	name := e.Desc().Name.Default
	verbatim := false
	if p.opts.Name != nil {
		if n, v := p.opts.Name(outer(e)); v && n != "" {
			name, verbatim = n, true
		}
	}
	switch {
	case verbatim: // final as given; only the 32-byte cut below applies
	case name == "" && devName == "":
		name = key
	case name == "":
		name = devName
	case devName != "" && !strings.HasPrefix(name, devName):
		name = device.ComposeNodeLabel(p.version, devName, name)
	}
	// The device key groups the endpoints (and their parts) of one Home
	// Assistant device; it never reaches the wire. Without a device the
	// endpoint and its parts are a device of their own, keyed by a type
	// of their own so that no device UID can equal it.
	devKey := device.KeyOf(uid)
	if uid == "" {
		devKey = device.KeyOf(ownDevice(stable))
	}
	return device.Options{
		StableKey: device.StringKey(stable), Name: device.ComposeNodeLabel(p.version, clean(name), ""),
		Vendor: cut(vendor, maxVendor), DeviceKey: devKey,
		Surface: p.policies,
	}
}

// Build constructs the plan's devices, in endpoint order, and installs
// the command mapping on them. A plan builds once, also when the build
// fails: an endpoint go-fabric refuses ends the build with a
// [*BuildError], and the refused plan serves nothing ([Plan.DeviceFor]
// answers nil) — map again.
//
// The devices hold initial values until [Plan.Apply], and report themselves
// reachable. Apply the states already known before a node serves the devices,
// above all when they replace those of an older plan: otherwise a controller
// reads a closed window as open until the first state.
func (p *Plan) Build(ctx context.Context) ([]*device.Device, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.built {
		return nil, errors.New("hamapping: plan built twice")
	}
	if p.closed {
		return nil, errors.New("hamapping: plan closed") // Close is final
	}
	out := make([]*device.Device, 0, len(p.Endpoints))
	for i := range p.Endpoints {
		ep := &p.Endpoints[i]
		d, err := device.New(ctx, ep.Type, ep.Options, ep.Declarations...)
		if err != nil {
			err = &BuildError{Key: ep.Key, Row: ep.Row, Riders: slices.Clone(ep.Riders), Owner: p.owner(ctx, ep), Err: err}
			p.refused()
			return nil, err
		}
		if err := p.parts(ctx, d, ep); err != nil {
			p.refused()
			return nil, err
		}
		out = append(out, d)
		p.devices[ep.Key] = d
		for _, key := range append([]string{ep.Key}, ep.Riders...) {
			p.bindings[key].target = d
		}
	}
	for _, key := range p.order() {
		b := p.bindings[key]
		for ci := range b.row.Clusters {
			if w := b.row.Clusters[ci].watch; w != nil {
				p.unsub = append(p.unsub, w(b, ci))
			}
		}
	}
	p.built = true
	return out, nil
}

// refused leaves a failed Build's plan built and serving nothing: the
// devices of the endpoints built before the refusal are dropped. p.mu is
// held.
func (p *Plan) refused() {
	clear(p.devices)
	for _, b := range p.bindings {
		b.target = nil
	}
	p.built = true
}

// owner is BuildError.Owner of the refused endpoint ep. The probe builds
// are safe to discard: device.New starts no goroutine — the device's
// queue starts when a node runs it — and subscribes only the host ports
// a declared CommodityTariff TimeSource holds, which no row declares
// (go-fabric device/device.go:186-225,254-345 @v0.52.0;
// go-fabric device/lifecycle.go:143-157 @v0.52.0;
// go-fabric device/defaults_declared.go:349 @v0.52.0).
func (p *Plan) owner(ctx context.Context, ep *Endpoint) string {
	if len(ep.Riders) == 0 {
		return ep.Key
	}
	decls := slices.Clone(p.bindings[ep.Key].decls)
	if !builds(ctx, ep, decls) {
		return ep.Key
	}
	for _, key := range ep.Riders {
		decls = append(decls, p.bindings[key].decls...)
		if !builds(ctx, ep, decls) {
			return key
		}
	}
	return ep.Key
}

// builds reports whether go-fabric builds ep's device from decls.
func builds(ctx context.Context, ep *Endpoint, decls []device.Declaration) bool {
	_, err := device.New(ctx, ep.Type, ep.Options, decls...)
	return err == nil
}

// parts builds the component devices the endpoint's row requires and
// adds them to d.
func (p *Plan) parts(ctx context.Context, d *device.Device, ep *Endpoint) error {
	b := p.bindings[ep.Key]
	for i := range b.row.Parts {
		part := &b.row.Parts[i]
		decls := make([]device.Declaration, 0, len(part.Clusters))
		for ci := range part.Clusters {
			decls = append(decls, part.Clusters[ci].declare(b, ci))
		}
		opts := ep.Options
		opts.StableKey = device.StringKey(fmt.Sprintf("%v#%d", ep.Options.StableKey, i+1))
		typ := part.Type(p.version)
		pd, err := device.New(ctx, typ, opts, decls...)
		if err == nil {
			err = d.AddPart(pd)
		}
		if err != nil {
			return &BuildError{Key: ep.Key, Row: ep.Row, Part: typ.Name, Riders: slices.Clone(ep.Riders), Owner: ep.Key, Err: err}
		}
	}
	return nil
}

// order is the keys of the bindings in endpoint order, riders after their
// primary.
func (p *Plan) order() []string {
	var out []string
	for i := range p.Endpoints {
		ep := &p.Endpoints[i]
		out = append(out, ep.Key)
		out = append(out, ep.Riders...)
	}
	return out
}

// DeviceFor returns the built device serving the entity key (its primary's
// for a riding entity), or nil.
func (p *Plan) DeviceFor(key string) *device.Device {
	p.mu.Lock()
	defer p.mu.Unlock()
	if b, ok := p.bindings[key]; ok {
		return b.target
	}
	return nil
}

// Apply carries the entity's state onto its device: the typed Set of
// every cluster the row maps (value, unit and scale per row) and the
// device's reachability: State.Available, and for a row that serves the state
// in an attribute that cannot be null, whether the state is known (`unknown:
// unreachable`, docs/rows.md). It returns what it set; an
// unknown key sets nothing. Apply is safe for concurrent use; the calls
// for one key are ordered by the caller, the last one's state is what the
// device serves. A riding entity's availability does not move
// its primary's reachability.
//
// Apply needs a built plan, not a served one. A host applies the states it
// knows before it gives the devices to its node, and once more after: the node
// restores the nonvolatile values it stored (a level, a position) over the
// first ones.
func (p *Plan) Apply(ctx context.Context, key string, st model.State) []Patch {
	p.mu.Lock()
	b, ok := p.bindings[key]
	built := p.built
	p.mu.Unlock()
	if !ok {
		return nil
	}
	if !built || b.target == nil {
		return []Patch{{Key: key, Err: ErrNotBuilt}}
	}
	var out []Patch
	if b.row.Ride == "" || b.target == p.devices[key] {
		reachable := st.Available && (!b.row.UnknownUnreachable || !stateNotKnown(st))
		err := b.target.SetReachable(ctx, reachable)
		out = append(out, Patch{Key: key, Reachable: &reachable, Err: err})
		if !st.Available {
			b.forget()
			return out
		}
	}
	if b.measure != nil {
		m := b.row.measurement()
		v, ok := b.number(&st, -1, -1)
		changed := b.measure.set(ctx, v, ok)
		if changed && traceLine != nil {
			traceLine(b.row.ID, -1, -1)
		}
		if changed {
			kind, _ := contract.MeasurementKindFor(m.Class)
			var value any // nil: the state holds no reading
			if ok {
				value = v
			}
			out = append(out, Patch{Key: key, Cluster: kind.Name, Value: value})
		}
		return out
	}
	for ci := range b.row.Clusters {
		c := &b.row.Clusters[ci]
		if c.apply == nil {
			continue
		}
		v, err := c.apply(ctx, b, ci, st)
		if v == nil && err == nil {
			continue
		}
		if traceLine != nil && err == nil {
			traceLine(b.row.ID, ci, -1)
		}
		out = append(out, Patch{Key: key, Cluster: c.Name, Value: v, Err: err})
	}
	for ci := range b.row.Clusters {
		c := &b.row.Clusters[ci]
		for ei := range c.Events {
			if names, err := b.event(ctx, ci, ei, &st); names != nil || err != nil {
				out = append(out, Patch{Key: key, Cluster: c.Name, Events: names, Err: err})
			}
		}
	}
	return out
}

// OnChange sets the function a controller's command or write reaches the
// daemon through, as the model.Command its Commander takes: the entity,
// the command role and slot (or the named method) and the payload in the
// entity's command form. fn runs inline, in the controller's request (the
// command handler, the write veto, the change a command made), so it must
// not block: hand the command to the daemon's own queue, and return nil for
// one it took. ctx is the
// context go-fabric handed that callback (go-fabric issue 811), so the
// host's values and a span reach the daemon's work through it. After
// [Plan.Close] it sets nothing.
//
// An error refuses the command: the controller hears the status of the
// [contract.StatusError] it carries, FAILURE without one, nothing more of the
// request is handed out, and the device keeps its state. That is the answer for
// a command the daemon knows it cannot carry out, as while its entity's source
// is away. A door lock answers FAILURE to any error and emits
// LockOperationError, as for a bolt that does not move.
//
// While no function is set (before OnChange, after OnChange(nil) or after
// Close), a command or write a row handles (a handle or write line) is
// refused with an error status, never answered success. A command a row
// delivers through a change line (a light's level and colour, a
// thermostat's setpoints) cannot be refused, by fn neither — the server has
// already run it — so it is answered success, reaches no one, and the device
// keeps the controller's value until the next Apply. Set it before the devices
// are served (before the node adds them).
//
// A change line hands out the value the server holds when it reports the
// change: an Apply of the same attribute between the command and that report
// replaces the value handed out, so a slow fn widens the time in which it can.
// A command to the value the server holds already is no change and hands out
// nothing. On and Off are the command's own (docs/by_design.md).
func (p *Plan) OnChange(fn func(ctx context.Context, c model.Command) error) {
	p.mu.Lock()
	if !p.closed {
		p.fn = fn
	}
	p.mu.Unlock()
}

// deliver hands c to the OnChange function and returns its error;
// errUndelivered when none is set.
func (p *Plan) deliver(ctx context.Context, c model.Command) error {
	p.mu.Lock()
	fn := p.fn
	p.mu.Unlock()
	if fn == nil {
		return errUndelivered
	}
	return fn(ctx, c)
}

// OnDiscard sets the function a discarded command ([Discard]) reaches the
// daemon through, with the context of the controller's request as
// [Plan.OnChange] has it. fn runs inline, in that request, so it must
// not block. nil drops the discards. After [Plan.Close] it sets nothing.
func (p *Plan) OnDiscard(fn func(ctx context.Context, d Discard)) {
	p.mu.Lock()
	if !p.closed {
		p.discardFn = fn
	}
	p.mu.Unlock()
}

func (p *Plan) deliverDiscard(ctx context.Context, d Discard) {
	p.mu.Lock()
	fn := p.discardFn
	p.mu.Unlock()
	if fn != nil {
		fn(ctx, d)
	}
}

// Close removes the change hooks Build installed and the functions set by
// [Plan.OnChange] and [Plan.OnDiscard] for good: a command after Close
// reaches no one, and a later OnChange, OnDiscard or Build sets nothing
// (Build returns an error). A command a row handles (a handle or write
// line) is refused after Close; one a row delivers through a change line
// cannot be refused — the server has already run it — so it is answered
// success and the device keeps the controller's value.
//
// Close does not wait for a callback: one already running, or one whose
// request began before Close, may run once after Close returns, so the
// consumer keeps its callback safe to call after Close. A
// waiting Close would deadlock the Close a callback makes itself.
func (p *Plan) Close() {
	p.mu.Lock()
	unsub := p.unsub
	p.unsub = nil
	p.fn, p.discardFn = nil, nil
	p.closed = true
	p.mu.Unlock()
	for _, u := range unsub {
		u()
	}
}

// maxQuoted is how many bytes of peer text a reason or an error quotes.
const maxQuoted = 128

// quoted is peer text as a reason or an error carries it: cut to
// [maxQuoted] bytes between two characters, "…" after the closing quote
// when it was cut, so a peer's megabyte cannot make a megabyte reason;
// Go-quoted, so a control character or a line break in it cannot forge
// a line of its own.
func quoted(s string) string {
	if len(s) <= maxQuoted {
		return strconv.Quote(s)
	}
	return strconv.Quote(clip(s, maxQuoted)) + "…"
}
