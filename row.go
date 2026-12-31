// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 The go-hamapping Authors.

package hamapping

import (
	"context"

	"sukramj.dev/go-hamqtt/model"
	"thingfabric.dev/go-fabric/contract"
	"thingfabric.dev/go-fabric/datatype"
	"thingfabric.dev/go-fabric/device"
	"thingfabric.dev/go-fabric/schema"
)

// rowSpec is one row of the table: a Home Assistant platform entity matching
// When becomes a device of Type with the clusters the row declares. The
// rows are data (rows/<platform>.yaml); rows_gen.go is their Go form,
// written by internal/gen and held equal to the YAML by a test.
type rowSpec struct {
	// ID names the row, "<platform>/<name>".
	ID string
	// Platform is the Home Assistant platform the row reads.
	Platform string
	// When is the predicate on the entity; a platform's rows are tried in
	// order and the first that matches decides.
	When whenSpec
	// Type is the device type by Matter version; nil for an unmappable row.
	Type func(*schema.VersionProfile) *device.Type
	// State is the row's verdict: Mappable, Partial or Unmappable.
	State contract.EligibilityState
	// Reason explains a Partial or Unmappable verdict; {device_class} is
	// replaced with the entity's device class.
	Reason string
	// Caveats turn a Mappable row Partial for the entities they match.
	Caveats []caveatSpec
	// Ride names how the row's clusters ride on another endpoint of the
	// same device ("primary": on the device's first mappable endpoint
	// that does not ride itself); empty for an endpoint of its own.
	Ride string
	// UnknownUnreachable makes the entity's device unreachable while its state
	// is unknown: the row serves the state in an attribute that cannot be null,
	// which would go on reading the last known one.
	UnknownUnreachable bool
	// Cites are the sources of the row's facts: the matter.js element of
	// the device type, the catalog lines the predicate reads.
	Cites []string
	// Clusters are the clusters the row declares.
	Clusters []clusterSpec
	// RideMeasurement is how a riding row's value rides on its primary:
	// a measurement source (device.Measurement) the kit serves as the
	// cluster of its class. nil for a row that rides by its clusters.
	RideMeasurement *measurementSpec
	// Measurement serves the row's clusters on its own endpoint from a
	// measurement source (device.Measurement) of a concentration class:
	// go-fabric's servers of the class carry the value, AirQuality graded
	// from it (measure.go). nil for a row whose clusters are declared.
	Measurement *measurementSpec
	// Parts are the component devices the device type requires.
	Parts []partSpec
}

// measurementSpec is a measurement source a row declares (a riding row on
// its primary endpoint, a Measurement row on its own), and the value it
// carries.
type measurementSpec struct {
	Class contract.MeasurementClass
	Value valueSpec
	// AirQuality are the grades a concentration source selects
	// (contract.ConcentrationSelection.AirQuality): the AirQuality
	// cluster's features of a Measurement row.
	AirQuality contract.AirQualityLevels
}

// measurement is the row's measurement source, riding or its own; nil
// for a row whose clusters are declared.
func (r *rowSpec) measurement() *measurementSpec {
	if r.Measurement != nil {
		return r.Measurement
	}
	return r.RideMeasurement
}

// partSpec is a component device of a row's device: a device type and its
// declared clusters.
type partSpec struct {
	Type     func(*schema.VersionProfile) *device.Type
	Clusters []clusterSpec
}

// caveatSpec is a condition under which a Mappable row maps only in part.
type caveatSpec struct {
	When   whenSpec
	Reason string
}

// clusterSpec is one cluster of a row: its declaration, the attribute mapping
// from the entity's state and the command mapping back to the entity.
type clusterSpec struct {
	// Name is the cluster's name as go-fabric's definition states it.
	Name string
	// ID is the cluster id, from the generated <cluster>def package.
	ID datatype.ClusterID
	// Features are the feature names the row selects, with their
	// conditions.
	Features []featureSpec
	// Attributes map the entity's state onto attributes.
	Attributes []attrSpec
	// Initial are the values the declaration starts with that the entity's
	// description gives (a device class, a range).
	Initial []attrSpec
	// Commands map a controller's command or write back to the entity.
	Commands []commandSpec
	// Events emit the cluster's events when a value of the entity
	// changes.
	Events []eventSpec
	// Options is a list of the entity a materializer turns into the
	// cluster's attributes and command (options.go); nil for none.
	Options *optionListSpec
	// Ports is "host" for a cluster whose kit server runs on the
	// consumer's ports ([Options.Ports]), "row" for one whose server runs
	// on a port the row serves (the lock's actuator): the server runs the
	// controller's commands, and the row's handle commands are the actions
	// it asks for. Empty for a cluster the row drives itself.
	Ports string

	declare func(b *binding, ci int) device.Declaration
	apply   func(ctx context.Context, b *binding, ci int, st model.State) (any, error)
	watch   func(b *binding, ci int) func()
	fire    func(ctx context.Context, b *binding, ei int) error
}

// optionListSpec is a list of strings of the entity — a select's options, a
// climate's preset modes — that a cluster-specific materializer
// (options.go) turns into the cluster's attributes, the entry Current
// names into its current one, and a controller's choice into a
// model.Command of Method with the chosen string as the payload.
type optionListSpec struct {
	// List is "desc.options" (Description.Options' codes, in order) or
	// "extra.<key>" (a list of strings in Description.Extra).
	List string
	// Current is the value naming the current entry: "state",
	// "state.<key>" or "extra.<key>".
	Current string
	// Method is the entity's method a choice goes to.
	Method string
}

// eventSpec emits events of a cluster, in order, through the cluster's typed
// server (<cluster>def.Server.Record<Event>) when the value On names
// changes from a known value to another non-empty one. The first value —
// after the plan is built, or after the entity was unavailable or its
// value unknown — only sets the baseline: a value that was there before
// is no event. Where the value and the baseline are both RFC 3339
// timestamps (an event entity's state), a value that is not later than
// the baseline — the same instant in another spelling, or an older one
// replayed — is no event either, and the later baseline stays.
type eventSpec struct {
	// On is the value: "state", "state.<key>" or "extra.<key>".
	On string
	// Emit names the events, as the cluster's definition does.
	Emit []string
}

// featureSpec is one feature a cluster declaration selects, when When holds
// (nil: always).
type featureSpec struct {
	Name string
	When *whenSpec
}

// attrSpec maps a value of the entity onto one attribute (or one field of a
// structure attribute, "Attribute.Field").
type attrSpec struct {
	Name  string
	Value valueSpec
	// Null sets the attribute null: the row states no source for it.
	Null bool
	// When restricts the mapping to entities it matches (nil: every one).
	When *whenSpec
	// StateIn restricts the mapping to states whose primary value is one
	// of these (a climate's hvac mode); empty for every state.
	StateIn []string
}

// commandSpec maps a controller's command or write onto a model.Command.
type commandSpec struct {
	// Kind is how the command is caught: "handle" (the cluster's command
	// handler), "write" (the write veto) or "change" (a change the
	// cluster's server made running a command).
	Kind string
	// On names the command (handle) or the attributes (write, change).
	On []string
	// Method is the entity's named action; empty for its command binding.
	Method string
	// Raw is the payload as one value; JSON a payload object, by dotted
	// key.
	Raw  *valueSpec
	JSON []fieldSpec
	// When restricts the command to entities it matches.
	When *whenSpec
	// Derive adds the payload keys a conversion of several fields
	// computes: "rgb_from_xy", "rgb_from_hs" (color.r, color.g, color.b),
	// "hs_from_xy" (color.h, color.s).
	Derive string
	// Discard marks a handled command the entity has no action for: it is
	// answered with the cluster's success and reaches [Plan.OnDiscard]
	// instead of [Plan.OnChange].
	Discard bool
	// Refuse is the Interaction Model status a handled command is
	// answered with when the command's if holds; nothing is handed out.
	// 0 (contract.StatusSuccess) is no refusal.
	Refuse contract.Status
}

// fieldSpec is one key of a JSON payload.
type fieldSpec struct {
	Key   string
	Value valueSpec
}

// valueSpec is where a value comes from and how it converts. The pipeline is
// y = Func(x + Offset) * Scale + Add, clamped to [Min, Max]; Units
// replaces Offset, Scale and Add by the entity's unit.
type valueSpec struct {
	// From is the entity's value: "state" (the primary state value),
	// "state.<key>" (a key of a map state, else of State.Extra),
	// "extra.<key>" (a key of Description.Extra, else the catalog's
	// default for the platform), "device_class", "unit", "desc.min",
	// "desc.max", "desc.step".
	From string
	// Field is the command's field or the cluster's state field a command
	// value reads.
	Field string
	// Const is a constant value; HasConst marks it set.
	Const    any
	HasConst bool
	// Units are the linear conversions by unit; DefaultUnit is the unit of
	// an entity that states none.
	Units       map[string]linearSpec
	DefaultUnit string
	// Linear is the conversion of a value without Units.
	Linear linearSpec
	// Func is "" (identity), "log10", "pow10", "reciprocal", or a cover's
	// tilt: "tilt_closed" (a Home Assistant tilt position to the closed
	// share) and "tilt_position" (a closed share to the position).
	Func     string
	Min, Max *float64
	// Digits is the number of decimals a numeric payload value keeps.
	Digits int
	// Per divides the input by a value of the entity (extra.<key>);
	// Times multiplies the output by one.
	Per, Times string
	// Enum maps a command field's value (an enum constant or a bool, by
	// its integer) to the entity's string.
	Enum map[int64]string
	// Catalog marks an extra.<key> whose absence reads the catalog's
	// default for the key.
	Catalog bool
	// Absent is the value an attribute mapping reads when the entity
	// states no extra.<key>: the source's own default, converted from the
	// unit it is stated in rather than the entity's.
	Absent *quantitySpec
}

// quantitySpec is a number in a unit (a key of [valueSpec.Units]).
type quantitySpec struct {
	Value float64
	Unit  string
}

// linearSpec is the linear part of a conversion.
type linearSpec struct {
	Offset, Scale, Add float64
}

// whenSpec is a predicate on an entity. Every field set must hold.
type whenSpec struct {
	// DeviceClass lists device classes; "" is an entity without one.
	DeviceClass []string
	Unit        []string
	StateClass  []string
	// Features tests the platform's feature flags (the catalog's
	// features.json names) the entity states in Extra["supported_features"].
	Features *setSpec
	// Extra tests keys of Description.Extra (list membership, presence,
	// truth), by the catalog's key names.
	Extra map[string]setSpec
	// Options tests whether the entity carries options.
	Options *bool
}

// setSpec tests a list (or a single value) for membership.
type setSpec struct {
	All, Any, None []string
	// Present requires the entity to state the key (true) or not to
	// (false); a catalog default does not count. The lists and True read
	// the catalog's default for a key the entity leaves out.
	Present *bool
	// True requires a true value (a boolean key such as color_temp_kelvin).
	True *bool
}
