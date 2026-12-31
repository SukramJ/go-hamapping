// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 The go-hamapping Authors.

// Package rowfile reads the table's rows: rows/<platform>.yaml, the data
// form of go-hamapping's table. internal/gen generates the Go form from
// what it reads; docs/rows.md describes the format.
package rowfile

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"

	"gopkg.in/yaml.v3"
	hacatalog "sukramj.dev/go-ha-catalog"
)

// File is one rows/<platform>.yaml.
type File struct {
	// Name is the file's base name; Load sets it.
	Name string `yaml:"-"`
	// Portions are the notices of the projects the file has portions of, as its
	// copyright line gives them; the generated form gives them too.
	Portions []string `yaml:"-"`
	Platform string   `yaml:"platform"`
	// Cites are the sources every row of the file reads (the catalog's
	// platform schema).
	Cites []string `yaml:"cites"`
	Rows  []Row    `yaml:"rows"`
}

// Row is one row (hamapping.Row).
type Row struct {
	ID string `yaml:"id"`
	// When is the predicate on the entity.
	When When `yaml:"when"`
	// Type is the device type's name as go-fabric's device package names
	// it (device.<Type>Type); empty for an unmappable row.
	Type string `yaml:"type"`
	// Verdict is "mappable", "partial: <reason>" or "unmappable: <reason>".
	Verdict string `yaml:"verdict"`
	Ride    string `yaml:"ride"`
	// Unknown is Unreachable for a row whose entity is not reachable while
	// its state is unknown: an attribute that cannot be null serves the state.
	Unknown  string    `yaml:"unknown"`
	Caveats  []Caveat  `yaml:"caveats"`
	Cites    []string  `yaml:"cites"`
	Clusters []Cluster `yaml:"clusters"`
	// RideMeasurement is how a riding row's value rides on the primary
	// endpoint: a go-fabric measurement source (device.Measurement) of a
	// class; its clusters serve an endpoint of its own.
	RideMeasurement *RideMeasurement `yaml:"ride_measurement"`
	// Measurement serves the row's clusters on its own endpoint from a
	// go-fabric measurement source (device.Measurement) of a concentration
	// class: go-fabric's servers of the class (the concentration cluster
	// and the AirQuality cluster graded from it) carry the value. The
	// clusters name what those servers serve: AirQuality's features are
	// the grades the source selects (contract.ConcentrationSelection), the
	// concentration cluster's NumericMeasurement alone.
	Measurement *RideMeasurement `yaml:"measurement"`
	// Parts are the component devices the device type requires.
	Parts []Part `yaml:"parts"`
}

// Unreachable is Row.Unknown's one value.
const Unreachable = "unreachable"

// RideMeasurement is a measurement source a riding row declares on its
// primary.
type RideMeasurement struct {
	Class string `yaml:"class"`
	Value `yaml:",inline"`
}

// MeasurementClasses are the measurement classes a row may ride as, by
// go-fabric contract constant.
var MeasurementClasses = map[string]string{"battery": "MeasurementBattery"}

// ConcentrationClasses are the measurement classes a row's own endpoint
// may be served as (Row.Measurement), by go-fabric contract constant:
// the classes whose go-fabric servers grade AirQuality from the reading.
var ConcentrationClasses = map[string]string{"co2": "MeasurementCO2", "pm25": "MeasurementPM25", "pm10": "MeasurementPM10"}

// concentrationClusters are the concentration cluster go-fabric's
// materialiser serves beside AirQuality for each ConcentrationClasses
// class.
var concentrationClusters = map[string]string{
	"co2": "CarbonDioxideConcentrationMeasurement", "pm25": "Pm25ConcentrationMeasurement", "pm10": "Pm10ConcentrationMeasurement",
}

// AirQualityGrades are the AirQuality features a Measurement row selects,
// by go-fabric contract constant (contract.AirQualityLevels).
var AirQualityGrades = map[string]string{
	"Fair": "AirQualityFair", "Moderate": "AirQualityModerate",
	"VeryPoor": "AirQualityVeryPoor", "ExtremelyPoor": "AirQualityExtremelyPoor",
}

// Part is a component device: its type and declared clusters (features
// and constant initial values only).
type Part struct {
	Type     string    `yaml:"type"`
	Clusters []Cluster `yaml:"clusters"`
}

// Caveat turns a mappable row partial for the entities When matches.
type Caveat struct {
	When   When   `yaml:"when"`
	Reason string `yaml:"reason"`
}

// When is a predicate on an entity (hamapping.When). A device class
// "none" is an entity without one.
type When struct {
	DeviceClass []string       `yaml:"device_class"`
	Unit        []string       `yaml:"unit"`
	StateClass  []string       `yaml:"state_class"`
	Features    *Set           `yaml:"features"`
	Extra       map[string]Set `yaml:"extra"`
	Options     *bool          `yaml:"options"`
}

// Set is a membership test (hamapping.Set).
type Set struct {
	All     []string `yaml:"all"`
	Any     []string `yaml:"any"`
	None    []string `yaml:"none"`
	Present *bool    `yaml:"present"`
	True    *bool    `yaml:"true"`
}

// Cluster is one cluster of a row.
type Cluster struct {
	Cluster  string    `yaml:"cluster"`
	Features []Feature `yaml:"features"`
	Initial  []Attr    `yaml:"initial"`
	// StartNull are the attributes that start null (unknown).
	StartNull  []string  `yaml:"start_null"`
	Attributes []Attr    `yaml:"attributes"`
	Commands   []Command `yaml:"commands"`
	// Events emit the cluster's events when a value of the entity
	// changes.
	Events []Event `yaml:"events"`
	// Options materialize a list of the entity into the cluster's
	// attributes and its command (a cluster with a materializer).
	Options *Options `yaml:"options"`
	// Ports is "host" for a cluster whose kit server runs on ports the
	// consumer supplies (hamapping.Options.Ports): the row does not apply
	// to an entity whose host lacks one the cluster needs. "row" for a
	// cluster whose kit server runs on a port the row itself serves
	// (hamapping rowports.go): the server runs the controller's commands
	// and asks the row to act, and the row's handle commands are the
	// actions it emits.
	Ports string `yaml:"ports"`
}

// The values of Cluster.Ports.
const (
	PortsHost = "host"
	PortsRow  = "row"
)

// Options is a list of strings of the entity, the value that names its
// current entry and the method a controller's choice goes to.
type Options struct {
	// List is "desc.options" (Description.Options' codes) or
	// "extra.<key>" (a list of strings in Description.Extra).
	List string `yaml:"list"`
	// Current is the value whose entry in List is the current one:
	// "state", "state.<key>" or "extra.<key>".
	Current string `yaml:"current"`
	// Method is the entity's method; the payload is the chosen string.
	Method string `yaml:"method"`
}

// Event emits events of a cluster when the value On names changes from
// a known value to another; the first value (after start or after the
// entity was unavailable) only sets the baseline.
type Event struct {
	// On is the value: "state", "state.<key>" or "extra.<key>".
	On string `yaml:"on"`
	// Emit are the events, emitted in order.
	Emit []Emit `yaml:"emit"`
}

// Emit is one event and its data, by field name of the event's
// structure in the cluster's <cluster>def package.
type Emit struct {
	Event   string         `yaml:"event"`
	Literal map[string]any `yaml:"literal"`
}

// Feature is a feature selection, a name or {name, when}.
type Feature struct {
	Name string `yaml:"name"`
	When *When  `yaml:"when"`
}

// UnmarshalYAML takes a plain name as a feature without a condition. A
// mapping takes name and when only: the node's own Decode does not refuse
// an unknown key as Parse's decoder does.
func (f *Feature) UnmarshalYAML(n *yaml.Node) error {
	if n.Kind == yaml.ScalarNode {
		f.Name = n.Value
		return nil
	}
	if n.Kind == yaml.MappingNode {
		for i := 0; i+1 < len(n.Content); i += 2 {
			if k := n.Content[i].Value; k != "name" && k != "when" {
				return fmt.Errorf("line %d: feature: unknown key %q", n.Content[i].Line, k)
			}
		}
	}
	type plain Feature
	return n.Decode((*plain)(f))
}

// Attr maps a value onto an attribute ("Attribute" or
// "Attribute.Field" of a structure attribute).
type Attr struct {
	Attribute string `yaml:"attribute"`
	Value     `yaml:",inline"`
	When      *When    `yaml:"when"`
	StateIn   []string `yaml:"state_in"`
	// Literal is an initial value as it stands (a list of structures).
	Literal any `yaml:"literal"`
	// SetNull sets a nullable attribute null (an attribute mapping only):
	// the value of an entity a row states no source for, said rather than
	// left to the server's initial value, which a value the node
	// restored replaces.
	SetNull bool `yaml:"set_null"`
}

// Value is a value source and its conversion (hamapping.Value).
type Value struct {
	From        string            `yaml:"from"`
	Field       string            `yaml:"field"`
	Const       any               `yaml:"const"`
	Units       map[string]Linear `yaml:"units"`
	DefaultUnit string            `yaml:"default_unit"`
	Offset      *float64          `yaml:"offset"`
	Scale       *float64          `yaml:"scale"`
	Add         *float64          `yaml:"add"`
	Func        string            `yaml:"func"`
	Min         *float64          `yaml:"min"`
	Max         *float64          `yaml:"max"`
	Digits      int               `yaml:"digits"`
	// Per divides the input by a value of the entity (extra.<key>, the
	// catalog's default when absent); Times multiplies the output by one.
	Per   string `yaml:"per"`
	Times string `yaml:"times"`
	// Enum maps the entity's string to a constant name (or a bool) for an
	// attribute, a constant name (or "true"/"false") to the entity's string
	// for a command value.
	Enum    map[string]any `yaml:"enum"`
	Catalog bool           `yaml:"catalog"`
	// Absent is the value an attribute mapping reads when the entity
	// states no extra.<key>: the source's own default, in the unit the
	// source states it in (a key of Units), cited by the row.
	Absent *Quantity `yaml:"absent"`
}

// Quantity is a number in a unit.
type Quantity struct {
	Value *float64 `yaml:"value"`
	Unit  string   `yaml:"unit"`
}

// Linear is a linear conversion.
type Linear struct {
	Offset float64  `yaml:"offset"`
	Scale  *float64 `yaml:"scale"`
	Add    float64  `yaml:"add"`
}

// Command maps a controller's command or write onto the entity.
type Command struct {
	// Exactly one of Handle (a command name), Write (attribute names)
	// and Change (attribute names a command changes).
	Handle string   `yaml:"handle"`
	Write  []string `yaml:"write"`
	Change []string `yaml:"change"`
	// Unless skips a change that also touches one of these attributes.
	Unless []string `yaml:"unless"`
	// UnlessSwitchedOff skips a change of a device that a level command has
	// switched off: its OnOff is false and its CurrentLevel at the minimum.
	UnlessSwitchedOff bool `yaml:"unless_switched_off"`
	// Writes makes a change also catch a controller's write of these
	// attributes the server admitted, besides a command's change.
	Writes bool `yaml:"writes"`
	// If restricts the command to a field value.
	If     *Cond  `yaml:"if"`
	When   *When  `yaml:"when"`
	Method string `yaml:"method"`
	// Doc documents the method: the comment of its generated constant (a
	// method's commands state at most one).
	Doc  string           `yaml:"doc"`
	Raw  *Value           `yaml:"raw"`
	JSON map[string]Value `yaml:"json"`
	// Derive adds keys a conversion of several fields computes (Derives).
	Derive string `yaml:"derive"`
	// Otherwise is a handler's response, by field name of its response
	// structure, when the if of none of the handler's commands holds: the
	// command is refused with a status of the cluster's own (a handle
	// with an if only).
	Otherwise map[string]any `yaml:"otherwise"`
	// Discard answers the handled command with the cluster's success and
	// hands it to no one but Plan.OnDiscard: the entity has no action for
	// it (a handle alone).
	Discard bool `yaml:"discard"`
	// Refuse answers the handled command or the write with this
	// Interaction Model status (a key of Refusals) when its if holds, and
	// hands out nothing: the entity has no action for the value (a
	// handle's or a write's, with neither a payload nor a method).
	Refuse string `yaml:"refuse"`
}

// Refusals are the statuses a refuse may name, each with the go-fabric contract
// constant the generated row carries: FAILURE, the answer to a command the
// device accepts but cannot carry out for the value it was given;
// INVALID_COMMAND, the answer to a command the entity cannot take at all;
// CONSTRAINT_ERROR, the answer to a field the cluster as the row serves it
// does not take (a feature the row does not select).
var Refusals = map[string]string{
	"FAILURE":          "StatusFailure",
	"INVALID_COMMAND":  "StatusInvalidCommand",
	"CONSTRAINT_ERROR": "StatusConstraintError",
}

// Derives are the derived payloads a command may add, with the fields
// each reads.
var Derives = map[string][]string{
	"rgb_from_xy": {"CurrentX", "CurrentY"},
	"rgb_from_hs": {"CurrentHue", "CurrentSaturation"},
	"hs_from_xy":  {"CurrentX", "CurrentY"},
}

// Cond tests a command field against constant names, or whether it is given.
type Cond struct {
	// Field is a field of the handled request (handle) or of the
	// cluster's state (write, change); State is an attribute of the
	// cluster's current state, read when the command arrives. One of them.
	Field string   `yaml:"field"`
	State string   `yaml:"state"`
	In    []string `yaml:"in"`
	NotIn []string `yaml:"not_in"`
	// Given tests, in place of In and NotIn, whether the field has a value:
	// true holds for a field that is there and not null, false for one the
	// request leaves out or sends null.
	Given *bool `yaml:"given"`
	// Default is the attribute of the cluster's current state that stands
	// in for a request's Field the request leaves out (not for one it sends
	// null), with Given.
	Default string `yaml:"default"`
}

// Name is the field or state attribute the condition reads.
func (c *Cond) Name() string {
	if c.State != "" {
		return c.State
	}
	return c.Field
}

// Verdicts.
const (
	Mappable   = "mappable"
	Partial    = "partial"
	Unmappable = "unmappable"
)

// Funcs are the conversion functions a value may name.
var Funcs = []string{"", "log10", "pow10", "reciprocal", "tilt_closed", "tilt_position"}

// Load reads every rows/*.yaml of dir, by name. A *.yml file in dir is
// an error: it would otherwise be skipped without a word.
func Load(dir string) ([]File, error) {
	yml, err := filepath.Glob(filepath.Join(dir, "*.yml"))
	if err != nil {
		return nil, err
	}
	if len(yml) > 0 {
		slices.Sort(yml)
		return nil, fmt.Errorf("rowfile: %s: a row file ends in .yaml", filepath.Base(yml[0]))
	}
	names, err := filepath.Glob(filepath.Join(dir, "*.yaml"))
	if err != nil {
		return nil, err
	}
	slices.Sort(names)
	var out []File
	for _, name := range names {
		data, err := os.ReadFile(name) //nolint:gosec // the repository's row files
		if err != nil {
			return nil, err
		}
		f, err := Parse(data)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", filepath.Base(name), err)
		}
		f.Name = filepath.Base(name)
		if want := strings.TrimSuffix(f.Name, ".yaml"); f.Platform != want {
			return nil, fmt.Errorf("%s: platform %q: the file's name is the platform, %s", f.Name, f.Platform, want)
		}
		out = append(out, f)
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("rowfile: no rows in %s", dir)
	}
	if err := unique(out); err != nil {
		return nil, err
	}
	return out, nil
}

// Parse reads one row file and checks its form; an unknown key and a
// second YAML document are errors.
func Parse(data []byte) (File, error) {
	var f File
	data = bytes.ReplaceAll(data, []byte("\r\n"), []byte("\n"))
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	if err := dec.Decode(&f); err != nil {
		if errors.Is(err, io.EOF) {
			return File{}, errors.New("rowfile: empty file")
		}
		return File{}, fmt.Errorf("rowfile: %w", err)
	}
	var rest yaml.Node
	if err := dec.Decode(&rest); !errors.Is(err, io.EOF) {
		return File{}, errors.New("rowfile: a second YAML document")
	}
	if err := f.Check(); err != nil {
		return File{}, err
	}
	f.Portions = portions(string(data))
	return f, nil
}

// portionsOf opens each notice of a copyright line after the project's own.
const portionsOf = " Portions derived from "

// portions are the notices of the head's copyright line, the second line of the
// file; nil without one.
func portions(data string) []string {
	lines := strings.SplitN(data, "\n", 3)
	if len(lines) < 3 || !strings.HasPrefix(lines[1], "# Copyright ") {
		return nil
	}
	var out []string
	for _, n := range strings.Split(lines[1], portionsOf)[1:] {
		out = append(out, strings.TrimSuffix(n, "."))
	}
	return out
}

// Check reports the first defect of the file's form.
func (f *File) Check() error {
	if f.Platform == "" {
		return errors.New("rowfile: no platform")
	}
	if !catalogPlatform(f.Platform) {
		return fmt.Errorf("rowfile: platform %q: not a platform of the catalog", f.Platform)
	}
	if len(f.Rows) == 0 {
		return errors.New("rowfile: no rows")
	}
	seen := map[string]bool{}
	for i := range f.Rows {
		r := &f.Rows[i]
		if r.ID == "" || strings.ContainsAny(r.ID, "/ \t\n\"\\`") {
			return fmt.Errorf("rowfile: row %d: id %q", i, r.ID)
		}
		if seen[r.ID] {
			return fmt.Errorf("rowfile: row %s twice", r.ID)
		}
		seen[r.ID] = true
		if err := r.check(); err != nil {
			return fmt.Errorf("rowfile: row %s: %w", r.ID, err)
		}
	}
	return nil
}

// ParseVerdict splits a verdict into its state and reason.
func ParseVerdict(v string) (state, reason string, err error) {
	state, reason, _ = strings.Cut(v, ":")
	state, reason = strings.TrimSpace(state), strings.TrimSpace(reason)
	switch state {
	case Mappable:
		if reason != "" {
			return "", "", fmt.Errorf("verdict %q: a mappable row states no reason", v)
		}
	case Partial, Unmappable:
		if reason == "" {
			return "", "", fmt.Errorf("verdict %q: no reason", v)
		}
	default:
		return "", "", fmt.Errorf("verdict %q", v)
	}
	return state, reason, nil
}

func (r *Row) check() error {
	state, _, err := ParseVerdict(r.Verdict)
	if err != nil {
		return err
	}
	// Every row cites its own lines, an unmappable one too: the reason it states,
	// for "no counterpart" the list searched.
	if len(r.Cites) == 0 {
		return errors.New("no cites")
	}
	if state == Unmappable {
		if r.Type != "" || len(r.Clusters) > 0 || r.Ride != "" || len(r.Parts) > 0 || len(r.Caveats) > 0 || r.RideMeasurement != nil || r.Measurement != nil || r.Unknown != "" {
			return errors.New("an unmappable row names no type, clusters, parts, caveats, ride, unknown, ride_measurement or measurement")
		}
		return nil
	}
	if r.Type == "" {
		return errors.New("no type")
	}
	// A riding row's entity does not decide its primary's reachability, and a
	// measurement can be null.
	if r.Unknown != "" && (r.Unknown != Unreachable || r.Ride != "" || r.Measurement != nil) {
		return fmt.Errorf("unknown %q: %s, on a row that neither rides nor is a measurement", r.Unknown, Unreachable)
	}
	if r.Ride != "" && r.Ride != "primary" {
		return fmt.Errorf("ride %q", r.Ride)
	}
	for i := range r.Caveats {
		if r.Caveats[i].Reason == "" {
			return fmt.Errorf("caveat %d: no reason", i)
		}
	}
	if m := r.RideMeasurement; m != nil {
		if r.Ride == "" {
			return errors.New("ride_measurement without ride")
		}
		if _, ok := MeasurementClasses[m.Class]; !ok {
			return fmt.Errorf("ride_measurement class %q", m.Class)
		}
		if err := m.check(false); err != nil {
			return fmt.Errorf("ride_measurement: %w", err)
		}
	}
	if err := r.checkMeasurement(); err != nil {
		return err
	}
	for i, p := range r.Parts {
		if p.Type == "" {
			return fmt.Errorf("part %d: no type", i)
		}
		for j := range p.Clusters {
			c := &p.Clusters[j]
			if len(c.Attributes) > 0 || len(c.Commands) > 0 || len(c.Events) > 0 || c.Options != nil || c.Ports != "" {
				return fmt.Errorf("part %s: cluster %s: a part declares no attributes, commands, events, options or ports", p.Type, c.Cluster)
			}
			for k := range c.Initial {
				if a := &c.Initial[k]; a.From != "" {
					return fmt.Errorf("part %s: initial %s: a part's initial values are constants", p.Type, a.Attribute)
				}
			}
			if err := c.check(); err != nil {
				return fmt.Errorf("part %s: cluster %s: %w", p.Type, c.Cluster, err)
			}
		}
	}
	names := map[string]bool{}
	for i := range r.Clusters {
		c := &r.Clusters[i]
		if c.Cluster == "" || names[c.Cluster] {
			return fmt.Errorf("cluster %d: name %q", i, c.Cluster)
		}
		names[c.Cluster] = true
		if err := c.check(); err != nil {
			return fmt.Errorf("cluster %s: %w", c.Cluster, err)
		}
	}
	return nil
}

// checkMeasurement checks a Measurement row: on its own endpoint, of a
// concentration class, its clusters names and features only — AirQuality's
// the grades, any other's NumericMeasurement alone (go-fabric's
// concentration server serves that feature and no other without a
// selection of it).
func (r *Row) checkMeasurement() error {
	m := r.Measurement
	if m == nil {
		return nil
	}
	if r.Ride != "" || r.RideMeasurement != nil || len(r.Parts) > 0 {
		return errors.New("measurement on a row with ride, ride_measurement or parts")
	}
	if _, ok := ConcentrationClasses[m.Class]; !ok {
		return fmt.Errorf("measurement class %q", m.Class)
	}
	if m.From == "" {
		return errors.New("measurement: no from")
	}
	if err := m.check(false); err != nil {
		return fmt.Errorf("measurement: %w", err)
	}
	// go-fabric's materialiser serves exactly AirQuality and the class's
	// concentration cluster, the latter with NumericMeasurement.
	conc := concentrationClusters[m.Class]
	if len(r.Clusters) != 2 || !slices.ContainsFunc(r.Clusters, func(c Cluster) bool { return c.Cluster == "AirQuality" }) ||
		!slices.ContainsFunc(r.Clusters, func(c Cluster) bool { return c.Cluster == conc && len(c.Features) == 1 }) {
		return fmt.Errorf("measurement: class %s serves exactly AirQuality and %s with features [NumericMeasurement]", m.Class, conc)
	}
	for i := range r.Clusters {
		c := &r.Clusters[i]
		if len(c.Initial) > 0 || len(c.StartNull) > 0 || len(c.Attributes) > 0 || len(c.Commands) > 0 ||
			len(c.Events) > 0 || c.Options != nil || c.Ports != "" {
			return fmt.Errorf("measurement: cluster %s: names its features only; go-fabric's server serves it", c.Cluster)
		}
		for _, f := range c.Features {
			ok := f.When == nil
			if c.Cluster == "AirQuality" {
				_, grade := AirQualityGrades[f.Name]
				ok = ok && grade
			} else {
				ok = ok && f.Name == "NumericMeasurement"
			}
			if !ok {
				return fmt.Errorf("measurement: cluster %s: feature %q is not one go-fabric's server selects", c.Cluster, f.Name)
			}
		}
	}
	return nil
}

func (c *Cluster) check() error {
	for _, f := range c.Features {
		if !ident(f.Name) {
			return fmt.Errorf("feature %q", f.Name)
		}
	}
	for i := range c.Initial {
		a := &c.Initial[i]
		if !attrName(a.Attribute) {
			return fmt.Errorf("initial %q", a.Attribute)
		}
		sources := 0
		if a.Literal != nil {
			sources++
		}
		if a.From != "" {
			sources++
		}
		if a.Const != nil {
			sources++
		}
		if sources != 1 {
			return fmt.Errorf("initial %s: one of literal, from and const", a.Attribute)
		}
		if strings.HasPrefix(a.From, "state") || a.Field != "" || a.StateIn != nil {
			return fmt.Errorf("initial %s: reads no state or field, and takes no state_in", a.Attribute)
		}
		if a.Literal != nil && a.When != nil {
			return fmt.Errorf("initial %s: a literal takes no when", a.Attribute)
		}
		if a.SetNull {
			return fmt.Errorf("initial %s: set_null is start_null's", a.Attribute)
		}
		if err := a.check(false); err != nil {
			return fmt.Errorf("initial %s: %w", a.Attribute, err)
		}
	}
	for _, n := range c.StartNull {
		if !ident(n) {
			return fmt.Errorf("null %q", n)
		}
	}
	for i := range c.Attributes {
		a := &c.Attributes[i]
		if !attrName(a.Attribute) || a.Literal != nil || a.Field != "" {
			return fmt.Errorf("attribute %q", a.Attribute)
		}
		if a.SetNull {
			if !a.unset() || a.StateIn != nil {
				return fmt.Errorf("attribute %s: set_null takes no value and no state_in", a.Attribute)
			}
			continue
		}
		if a.From == "" && a.Const == nil {
			return fmt.Errorf("attribute %s: no from", a.Attribute)
		}
		if err := a.check(false); err != nil {
			return fmt.Errorf("attribute %s: %w", a.Attribute, err)
		}
	}
	for i := range c.Commands {
		if err := c.Commands[i].check(); err != nil {
			return fmt.Errorf("command %d: %w", i, err)
		}
	}
	for i := range c.Events {
		if err := c.Events[i].check(); err != nil {
			return fmt.Errorf("event %d: %w", i, err)
		}
	}
	if o := c.Options; o != nil {
		if k, ok := strings.CutPrefix(o.List, "extra."); o.List != "desc.options" && (!ok || !valueFrom(o.List) || k == "") {
			return fmt.Errorf("options: list %q: desc.options or extra.<key>", o.List)
		}
		if !valueFrom(o.Current) {
			return fmt.Errorf("options: current %q: state, state.<key> or extra.<key>", o.Current)
		}
		if !method(o.Method) {
			return fmt.Errorf("options: method %q", o.Method)
		}
	}
	if c.Ports != "" && c.Ports != PortsHost && c.Ports != PortsRow {
		return fmt.Errorf("ports %q: the values are %s and %s", c.Ports, PortsHost, PortsRow)
	}
	return nil
}

func (e *Event) check() error {
	if !valueFrom(e.On) {
		return fmt.Errorf("on %q: state, state.<key> or extra.<key>", e.On)
	}
	if len(e.Emit) == 0 {
		return errors.New("no emit")
	}
	for _, x := range e.Emit {
		if !ident(x.Event) {
			return fmt.Errorf("event %q", x.Event)
		}
		for k := range x.Literal {
			if !ident(k) {
				return fmt.Errorf("event %s: field %q", x.Event, k)
			}
		}
	}
	return nil
}

// valueFrom reports whether s names a value of the entity a change can
// be seen on: "state", "state.<key>" or "extra.<key>".
func valueFrom(s string) bool {
	if s == "state" {
		return true
	}
	for _, p := range []string{"state.", "extra."} {
		if k, ok := strings.CutPrefix(s, p); ok {
			return k != "" && !strings.Contains(k, "..")
		}
	}
	return false
}

// check validates a command's if; nil holds.
func (c *Cond) check() error {
	if c == nil {
		return nil
	}
	tests := 0
	for _, set := range []bool{len(c.In) > 0, len(c.NotIn) > 0, c.Given != nil} {
		if set {
			tests++
		}
	}
	if (c.Field == "") == (c.State == "") || !ident(c.Name()) || tests != 1 {
		return errors.New("if: one of field and state, and one of in, not_in and given")
	}
	if c.Default != "" && (c.Given == nil || c.Field == "" || !ident(c.Default)) {
		return fmt.Errorf("if: default %q: an attribute, with field and given", c.Default)
	}
	for _, n := range slices.Concat(c.In, c.NotIn) {
		if !ident(n) && !number(n) {
			return fmt.Errorf("if: constant %q", n)
		}
	}
	return nil
}

func (cmd *Command) check() error {
	kinds := 0
	if cmd.Handle != "" {
		kinds++
		if !ident(cmd.Handle) {
			return fmt.Errorf("handle %q", cmd.Handle)
		}
	}
	if len(cmd.Write) > 0 {
		kinds++
	}
	if len(cmd.Change) > 0 {
		kinds++
	}
	if kinds != 1 {
		return errors.New("one of handle, write and change")
	}
	if cmd.Discard {
		if cmd.Handle == "" || cmd.Method != "" || cmd.Raw != nil || len(cmd.JSON) > 0 || cmd.Derive != "" ||
			cmd.If != nil || cmd.When != nil || cmd.Otherwise != nil || cmd.Refuse != "" || cmd.Writes || cmd.UnlessSwitchedOff || cmd.Doc != "" {
			return errors.New("discard: a handle's alone")
		}
		return nil
	}
	if cmd.Refuse != "" {
		if _, ok := Refusals[cmd.Refuse]; !ok {
			return fmt.Errorf("refuse %q", cmd.Refuse)
		}
		if len(cmd.Change) > 0 || cmd.Method != "" || cmd.Raw != nil || len(cmd.JSON) > 0 || cmd.Derive != "" || cmd.Otherwise != nil ||
			cmd.Writes || cmd.UnlessSwitchedOff || cmd.Doc != "" {
			return errors.New("refuse: a handle's or a write's, without method, payload, otherwise, writes or doc")
		}
		for _, n := range cmd.Write {
			if !ident(n) {
				return fmt.Errorf("attribute %q", n)
			}
		}
		return cmd.If.check()
	}
	if len(cmd.Unless) > 0 && len(cmd.Change) == 0 {
		return errors.New("unless is a change's")
	}
	if cmd.UnlessSwitchedOff && len(cmd.Change) == 0 {
		return errors.New("unless_switched_off is a change's")
	}
	if cmd.Writes && len(cmd.Change) == 0 {
		return errors.New("writes is a change's")
	}
	if cmd.Doc != "" && cmd.Method == "" {
		return errors.New("doc documents a method")
	}
	if cmd.Method != "" && !method(cmd.Method) {
		return fmt.Errorf("method %q: lower snake case", cmd.Method)
	}
	for _, n := range slices.Concat(cmd.Write, cmd.Change, cmd.Unless) {
		if !ident(n) {
			return fmt.Errorf("attribute %q", n)
		}
	}
	if err := cmd.If.check(); err != nil {
		return err
	}
	if cmd.Otherwise != nil {
		if cmd.Handle == "" || cmd.If == nil {
			return errors.New("otherwise: a handle's with an if")
		}
		for k := range cmd.Otherwise {
			if !ident(k) {
				return fmt.Errorf("otherwise: field %q", k)
			}
		}
	}
	if cmd.Derive != "" {
		if _, ok := Derives[cmd.Derive]; !ok || cmd.Raw != nil {
			return fmt.Errorf("derive %q: a json payload's", cmd.Derive)
		}
	}
	if (cmd.Raw == nil) == (len(cmd.JSON) == 0 && cmd.Derive == "") {
		return errors.New("one of raw and json")
	}
	if cmd.Raw != nil {
		return cmd.Raw.check(true)
	}
	for k := range cmd.JSON {
		if k == "" || strings.Contains(k, "..") {
			return fmt.Errorf("json key %q", k)
		}
		v := cmd.JSON[k]
		if err := v.check(true); err != nil {
			return fmt.Errorf("json %s: %w", k, err)
		}
	}
	return nil
}

// unset reports a value that names no source and no conversion.
func (v *Value) unset() bool {
	return reflect.ValueOf(*v).IsZero()
}

func (v *Value) check(command bool) error {
	if !slices.Contains(Funcs, v.Func) {
		return fmt.Errorf("func %q", v.Func)
	}
	if command {
		sources := 0
		for _, set := range []bool{v.From != "", v.Field != "", v.Const != nil} {
			if set {
				sources++
			}
		}
		if sources != 1 {
			return errors.New("one of from, field and const")
		}
		if v.Field != "" && !ident(v.Field) {
			return fmt.Errorf("field %q", v.Field)
		}
		for k, x := range v.Enum {
			if k != "true" && k != "false" && !ident(k) {
				return fmt.Errorf("enum key %q", k)
			}
			switch x.(type) {
			case string, bool, int, int64, uint64:
			default:
				return fmt.Errorf("enum value %v of %s", x, k)
			}
		}
	} else {
		for _, x := range v.Enum {
			switch t := x.(type) {
			case nil, bool, int, int64, uint64: // nil: the attribute is set null
			case string:
				if !ident(t) {
					return fmt.Errorf("enum constant %q", t)
				}
			default:
				return fmt.Errorf("enum value %v", x)
			}
		}
	}
	if v.Func != "" && v.Const != nil {
		switch v.Const.(type) {
		case int, int64, uint64, float64:
			if !command {
				return errors.New("const with a func: a command value's")
			}
		default:
			return fmt.Errorf("const %v with a func: a number", v.Const)
		}
	}
	switch c := v.Const.(type) {
	case nil, string, bool, int, int64, uint64:
	case float64:
		if !finite(c) {
			return fmt.Errorf("const %v: a finite number", c)
		}
	default:
		return fmt.Errorf("const %v (%T)", c, c)
	}
	if v.Units != nil && (v.Offset != nil || v.Scale != nil || v.Add != nil) {
		return errors.New("units replace offset, scale and add")
	}
	for _, src := range []string{v.Per, v.Times} {
		if k, ok := strings.CutPrefix(src, "extra."); src != "" && (!ok || k == "") {
			return fmt.Errorf("per/times %q: an extra.<key>", src)
		}
	}
	for _, x := range []*float64{v.Offset, v.Scale, v.Add, v.Min, v.Max} {
		if x != nil && !finite(*x) {
			return fmt.Errorf("a number %v: offset, scale, add, min and max are finite", *x)
		}
	}
	for u, l := range v.Units {
		if !finite(l.Offset) || !finite(l.Add) || l.Scale != nil && !finite(*l.Scale) {
			return fmt.Errorf("units %s: offset, scale and add are finite", u)
		}
	}
	if v.Digits < 0 || v.Digits > 9 {
		return fmt.Errorf("digits %d", v.Digits)
	}
	if a := v.Absent; a != nil {
		if command || !strings.HasPrefix(v.From, "extra.") || v.Catalog {
			return errors.New("absent: an attribute mapping's from extra.<key>, without catalog")
		}
		if _, ok := v.Units[a.Unit]; !ok || a.Value == nil || !finite(*a.Value) {
			return fmt.Errorf("absent: a value in one of the units, not %q", a.Unit)
		}
	}
	return nil
}

func finite(x float64) bool { return !math.IsNaN(x) && !math.IsInf(x, 0) }

// catalogPlatform reports whether p is a platform the catalog knows: an
// MQTT platform (go-ha-catalog gen_vocab.go:11-46,54 @v0.6.2, Platform.Valid), or a Home
// Assistant domain of its icon table (hacatalog.go:319-325 @v0.6.2,
// LoadIcons, keyed by domain; data/icons.json:32 automation, :542
// media_player, :787 script @v0.6.2 — domains without an MQTT platform).
func catalogPlatform(p string) bool {
	if hacatalog.Platform(p).Valid() {
		return true
	}
	icons, err := hacatalog.LoadIcons()
	if err != nil {
		return false
	}
	_, ok := icons[p]
	return ok
}

// ident reports whether s is a Go identifier the generator may emit.
func ident(s string) bool {
	if s == "" {
		return false
	}
	for i, r := range s {
		switch {
		case r == '_', r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z':
		case i > 0 && r >= '0' && r <= '9':
		default:
			return false
		}
	}
	return true
}

// method reports whether s is a method name in lower snake case, the form
// the generator's MethodConst turns into a constant name.
func method(s string) bool {
	for w := range strings.SplitSeq(s, "_") {
		if w == "" || w[0] < 'a' || w[0] > 'z' {
			return false
		}
		for _, r := range w {
			if (r < 'a' || r > 'z') && (r < '0' || r > '9') {
				return false
			}
		}
	}
	return true
}

func number(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

func attrName(s string) bool {
	a, b, dotted := strings.Cut(s, ".")
	return ident(a) && (!dotted || ident(b))
}

// unique refuses a platform that occurs twice (Check refuses a row id
// twice within a file; ids are platform-scoped).
func unique(files []File) error {
	platforms := map[string]string{}
	for _, f := range files {
		if prev, dup := platforms[f.Platform]; dup {
			return fmt.Errorf("rowfile: platform %s in %s and %s", f.Platform, prev, f.Name)
		}
		platforms[f.Platform] = f.Name
	}
	return nil
}
