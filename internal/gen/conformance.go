// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 The go-hamapping Authors.

package gen

import (
	"fmt"
	"reflect"
	"slices"
	"strings"
)

// applicabilityMandatory is go-fabric's schema.ApplicabilityMandatory
// (go-fabric schema/conformance.go:76-90 @v0.46.0: None, Optional,
// Conditional, Mandatory), read by value: the generator imports neither
// schema nor a cluster/spec package beyond the <cluster>def ones.
const applicabilityMandatory = 3

// featureSet is the schema.FeatureContext the generator judges a command's
// conformance by: the cluster's feature names are defined, the ones in on
// are supported.
type featureSet struct {
	defined []string
	on      []string
}

func (s featureSet) Defined(name string) bool   { return slices.Contains(s.defined, name) }
func (s featureSet) Supported(name string) bool { return slices.Contains(s.on, name) }

// commandPresence says, as Go source on d.Features, when request command
// name of d's cluster is on the cluster's server whether or not a handler
// is installed: where its conformance makes it mandatory. "" when it is
// mandatory whatever the features, "false" when it never is (optional,
// disallowed, or decided by more than the features: a handler would add
// an optional command to the cluster, go-fabric answers one without a
// handler as unsupported), else a test of the FeatureMap bits it names. It reads
// go-fabric's definition by reflection: the generator imports no
// cluster/spec package beyond the <cluster>def ones (internal/arch).
func commandPresence(d def, name string) (string, error) {
	if !d.definition.IsValid() {
		return "", nil
	}
	cl := d.definition.Elem()
	cmds := cl.FieldByName("Commands")
	var conf reflect.Value
	for i := range cmds.Len() {
		if c := cmds.Index(i); c.FieldByName("Name").String() == name && c.FieldByName("Response").String() != "" {
			conf = c.FieldByName("Conformance")
			break
		}
	}
	if !conf.IsValid() {
		return "", fmt.Errorf("%s: no request command %s in go-fabric's definition", d.name, name)
	}
	feats := cl.FieldByName("Features")
	bits := map[string]uint{}
	var defined []string
	for i := range feats.Len() {
		f := feats.Index(i)
		n := f.FieldByName("Name").String()
		bits[n] = uint(f.FieldByName("Bit").Uint())
		defined = append(defined, n)
	}
	names, ok := conf.MethodByName("Names").Call(nil)[0].Interface().([]string)
	if !ok {
		return "", fmt.Errorf("%s %s: conformance names are not a []string", d.name, name)
	}
	var named []string
	for _, n := range names {
		if _, ok := bits[n]; !ok {
			return "false", nil // an attribute or a condition decides: not by features
		}
		if !slices.Contains(named, n) {
			named = append(named, n)
		}
	}
	slices.Sort(named)
	applicability := conf.MethodByName("Applicability")
	var mask uint32
	for _, n := range named {
		mask |= 1 << bits[n]
	}
	var allowed []string
	for sub := range 1 << len(named) {
		s := featureSet{defined: defined}
		var m uint32
		for i, n := range named {
			if sub&(1<<i) != 0 {
				s.on = append(s.on, n)
				m |= 1 << bits[n]
			}
		}
		if applicability.Call([]reflect.Value{reflect.ValueOf(s)})[0].Uint() == applicabilityMandatory {
			allowed = append(allowed, fmt.Sprintf("%#x", m))
		}
	}
	switch len(allowed) {
	case 1 << len(named):
		return "", nil
	case 0:
		return "false", nil
	}
	g := "slices.Contains([]uint32{" + strings.Join(allowed, ", ") + "}, uint32(d.Features)&" + fmt.Sprintf("%#x", mask) + ")"
	return g, nil
}
