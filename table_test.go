// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 The go-hamapping Authors.

package hamapping_test

import (
	"maps"
	"slices"
	"strings"
	"testing"

	hacatalog "sukramj.dev/go-ha-catalog"
	"sukramj.dev/go-hamqtt/model"
	"thingfabric.dev/go-fabric/cluster/spec"
	"thingfabric.dev/go-fabric/contract"
	"thingfabric.dev/go-fabric/device"
	"thingfabric.dev/go-fabric/schema"

	"sukramj.dev/go-hamapping"
)

// TestRowsNameGoFabricTypes holds every row against go-fabric's device
// kit: its type is a generated device type, and every cluster is one the
// type lists, or PowerSource, which BridgedNode lists for a bridged device.
func TestRowsNameGoFabricTypes(t *testing.T) {
	for _, r := range hamapping.Rows() {
		if r.Type == nil {
			if r.State != contract.EligibilityUnmappable || len(r.Clusters) > 0 {
				t.Errorf("%s: no type but %v with %d clusters", r.ID, r.State, len(r.Clusters))
			}
			continue
		}
		for _, v := range schema.VersionProfiles() {
			rowTypesListTheClusters(t, v, &r)
		}
		if len(r.Cites) == 0 {
			t.Errorf("%s: no cites", r.ID)
		}
	}
}

// rowTypesListTheClusters fails for a device type of r, a part's included,
// that Matter version v does not have or that does not list a cluster of r.
func rowTypesListTheClusters(t *testing.T, v *schema.VersionProfile, r *hamapping.Row) {
	t.Helper()
	holds := func(typ *device.Type, cs []hamapping.Cluster) {
		if typ == nil {
			t.Errorf("%s: Matter %s does not have the device type", r.ID, v.Line())
			return
		}
		if got, ok := device.Lookup(v, typ.ID); !ok || got.ID != typ.ID || got.Name != typ.Name {
			t.Errorf("%s: type %s is not go-fabric's in Matter %s", r.ID, typ.Name, v.Line())
		}
		for i := range cs {
			_, own := typ.Server(cs[i].ID)
			br, bridged := device.BridgedNodeType(v).Server(cs[i].ID)
			if !own && (!bridged || br.Conformance != device.ConditionBridgedPowerSourceInfo) {
				t.Errorf("%s: %s does not list %s in Matter %s", r.ID, typ.Name, cs[i].Name, v.Line())
			}
		}
	}
	holds(r.Type(v), r.Clusters)
	for i := range r.Parts {
		holds(r.Parts[i].Type(v), r.Parts[i].Clusters)
	}
}

// bindsEveryCommand holds every served endpoint of the rig against the
// rule of docs/rows.md "Commands": a cluster whose commands the entity
// runs (handle, no change) binds every command the device accepts — the
// served AcceptedCommandList names only handled or discarded commands,
// so none falls to the kit's server unheard (go-ha2fabric #51: an Off on
// a scene's plug answered success and reached no one). A cluster with a
// change command, or one with a port (`ports`), is the server's and is
// not held.
func bindsEveryCommand(t *testing.T, r *rig) {
	t.Helper()
	all := hamapping.Rows()
	rows := map[string]*hamapping.Row{}
	for i := range all {
		rows[all[i].ID] = &all[i]
	}
	for i := range r.plan.Endpoints {
		ep := &r.plan.Endpoints[i]
		cs := rows[ep.Row].Clusters
		for ci := range cs {
			c := &cs[ci]
			bound, change := map[string]bool{}, false
			for k := range c.Commands {
				switch cmd := &c.Commands[k]; cmd.Kind {
				case "handle":
					for _, n := range cmd.On {
						bound[n] = true
					}
				case "change":
					change = true
				}
			}
			if len(bound) == 0 || change || c.Ports != "" {
				continue
			}
			def := spec.DefinitionsOf(testVersion).Cluster(c.ID)
			if def == nil {
				t.Fatalf("%s: %s has no registered definition", ep.Row, c.Name)
			}
			accepted, _ := r.values(ep.Key, c.ID).Value(spec.AttrAcceptedCommandList)
			for _, el := range accepted.Children {
				i := slices.IndexFunc(def.Commands, func(cm spec.Command) bool { return uint64(cm.ID) == el.El.Uint })
				name := ""
				if i >= 0 {
					name = def.Commands[i].Name
				}
				if !bound[name] {
					t.Errorf("%s: %s accepts %s (0x%02X), which no handle binds or discards — the kit's server would run it unheard", ep.Row, c.Name, name, el.El.Uint)
				}
			}
		}
	}
}

// TestDeviceClassesHaveOneRow: every device class the catalog lists for
// sensor and binary_sensor (go-ha-catalog data/device_classes.json) has
// exactly one row, and every class a row names is the catalog's.
func TestDeviceClassesHaveOneRow(t *testing.T) {
	classes, err := hacatalog.LoadDeviceClasses()
	if err != nil {
		t.Fatal(err)
	}
	for _, platform := range []string{"sensor", "binary_sensor", "cover", "switch"} {
		count := map[string]int{}
		for _, r := range hamapping.Rows() {
			if r.Platform != platform {
				continue
			}
			for _, c := range r.When.DeviceClass {
				count[c]++
			}
		}
		for c := range count {
			if c != "" && !slices.Contains(classes[platform], c) {
				t.Errorf("%s: the rows name device_class %q, the catalog has none", platform, c)
			}
		}
		if platform != "sensor" && platform != "binary_sensor" {
			continue
		}
		for _, c := range append(slices.Clone(classes[platform]), "") {
			if count[c] != 1 {
				t.Errorf("%s: device_class %q has %d rows, want 1", platform, c, count[c])
			}
		}
	}
}

// TestSensorUnitsAreTheCatalogs: a mapped sensor row converts exactly the
// units the catalog allows its device classes (data/sensor.json
// device_class_units; its null, an entity without a unit, is the units
// key ""), so a unit the catalog adds fails here.
func TestSensorUnitsAreTheCatalogs(t *testing.T) {
	cat, err := hacatalog.LoadSensor()
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range hamapping.Rows() {
		if r.Platform != "sensor" || r.Type == nil {
			continue
		}
		var tables []map[string]hamapping.Linear
		for _, c := range r.Clusters {
			for _, a := range c.Attributes {
				if a.Value.Units != nil {
					tables = append(tables, a.Value.Units)
				}
			}
		}
		for _, m := range []*hamapping.Measurement{r.RideMeasurement, r.Measurement} {
			if m != nil && m.Value.Units != nil {
				tables = append(tables, m.Value.Units)
			}
		}
		for _, class := range r.When.DeviceClass {
			// The catalog's null (a sensor without a unit) is the key "".
			want := slices.Clone(cat.DeviceClassUnits[class])
			for i, u := range want {
				if u == "null" {
					want[i] = ""
				}
			}
			slices.Sort(want)
			if len(tables) == 0 {
				if len(want) > 1 {
					t.Errorf("%s: %s has units %v and the row converts none", r.ID, class, want)
				}
				continue
			}
			for _, units := range tables {
				got := slices.Sorted(maps.Keys(units))
				if !slices.Equal(got, want) {
					t.Errorf("%s: %s converts %v, the catalog's units are %v", r.ID, class, got, want)
				}
			}
		}
	}
}

// TestPredicatesNameTheCatalog: every feature flag and Extra key a
// predicate reads is one the catalog gives the platform.
func TestPredicatesNameTheCatalog(t *testing.T) {
	flags, err := hacatalog.LoadFeatures()
	if err != nil {
		t.Fatal(err)
	}
	mqtt, err := hacatalog.LoadMQTT()
	if err != nil {
		t.Fatal(err)
	}
	keys := func(platform string) map[string]bool {
		out := map[string]bool{"supported_features": true}
		schema := mqtt.Platforms[platform]
		for k := range schema.Keys {
			out[k] = true
		}
		for _, v := range schema.Variants {
			for k := range v.Keys {
				out[k] = true
			}
		}
		return out
	}
	check := func(id, platform string, w *hamapping.When) {
		if w == nil {
			return
		}
		if w.Features != nil {
			for _, f := range slices.Concat(w.Features.All, w.Features.Any, w.Features.None) {
				if _, ok := flags[platform][f]; !ok {
					t.Errorf("%s: feature %s is not the catalog's for %s", id, f, platform)
				}
			}
		}
		k := keys(platform)
		for key := range w.Extra {
			if !k[key] {
				t.Errorf("%s: extra key %s is not the catalog's for %s", id, key, platform)
			}
		}
	}
	for _, r := range hamapping.Rows() {
		check(r.ID, r.Platform, &r.When)
		for _, c := range r.Caveats {
			check(r.ID, r.Platform, &c.When)
		}
		for _, c := range r.Clusters {
			for _, f := range c.Features {
				check(r.ID, r.Platform, f.When)
			}
			for _, a := range slices.Concat(c.Attributes, c.Initial) {
				check(r.ID, r.Platform, a.When)
				if key, ok := strings.CutPrefix(a.Value.From, "extra."); ok && !keys(r.Platform)[key] {
					t.Errorf("%s: %s reads extra.%s, not the catalog's", r.ID, a.Name, key)
				}
			}
			for _, cmd := range c.Commands {
				check(r.ID, r.Platform, cmd.When)
			}
		}
	}
}

// TestPredicates holds which row decides for entities across the
// platforms.
func TestPredicates(t *testing.T) {
	modes := func(m ...string) model.Description {
		return model.Description{Extra: map[string]any{"supported_color_modes": m}}
	}
	for _, c := range []struct {
		name     string
		platform hacatalog.Platform
		desc     model.Description
		row      string
		state    contract.EligibilityState
	}{
		{"light without modes", "light", model.Description{}, "light/onoff", contract.EligibilityMappable},
		{"onoff", "light", modes("onoff"), "light/onoff", contract.EligibilityMappable},
		{"brightness", "light", modes("brightness"), "light/dimmable", contract.EligibilityMappable},
		{"white", "light", modes("white"), "light/dimmable", contract.EligibilityMappable},
		{"color_temp", "light", modes("color_temp"), "light/color_temperature", contract.EligibilityMappable},
		{"hs", "light", modes("hs"), "light/extended_color", contract.EligibilityMappable},
		{"xy and ct", "light", modes("xy", "color_temp"), "light/extended_color", contract.EligibilityMappable},
		{"rgbw", "light", modes("rgbw"), "light/rgb", contract.EligibilityPartial},
		{"switch", "switch", model.Description{}, "switch/plug", contract.EligibilityMappable},
		{"outlet", "switch", model.Description{DeviceClass: "outlet"}, "switch/plug", contract.EligibilityMappable},
		{"sensor without class", "sensor", model.Description{}, "sensor/no_device_class", contract.EligibilityUnmappable},
		{"co2", "sensor", model.Description{DeviceClass: "carbon_dioxide", Unit: "ppm"}, "sensor/carbon_dioxide", contract.EligibilityMappable},
		{"aqi", "sensor", model.Description{DeviceClass: "aqi"}, "sensor/no_device_type", contract.EligibilityUnmappable},
		{"temperature in a unit no row converts", "sensor", model.Description{DeviceClass: "temperature", Unit: "°R"}, "sensor/temperature", contract.EligibilityUnmappable},
		{"window", "binary_sensor", model.Description{DeviceClass: "window"}, "binary_sensor/contact", contract.EligibilityMappable},
		{"presence", "binary_sensor", model.Description{DeviceClass: "presence"}, "binary_sensor/occupancy", contract.EligibilityMappable},
		{"tamper", "binary_sensor", model.Description{DeviceClass: "tamper"}, "binary_sensor/no_device_type", contract.EligibilityUnmappable},
		{"garage door", "cover", model.Description{DeviceClass: "garage"}, "cover/window_covering", contract.EligibilityPartial},
		{"blind", "cover", model.Description{DeviceClass: "blind"}, "cover/window_covering", contract.EligibilityMappable},
		{"climate with the catalog's modes", "climate", model.Description{}, "climate/thermostat", contract.EligibilityPartial},
		{"heat only", "climate", model.Description{Extra: map[string]any{"modes": []any{"off", "heat"}}}, "climate/thermostat", contract.EligibilityMappable},
		{"presets", "climate", model.Description{Extra: map[string]any{"modes": []string{"heat"}, "preset_modes": []string{"eco"}}}, "climate/thermostat", contract.EligibilityPartial},
		{"lock", "lock", model.Description{}, "lock/door_lock", contract.EligibilityMappable},
		{"fan", "fan", model.Description{}, "fan/fan", contract.EligibilityMappable},
		{"vacuum without start", "vacuum", model.Description{}, "vacuum/unmapped", contract.EligibilityUnmappable},
		{"vacuum", "vacuum", model.Description{Extra: map[string]any{"supported_features": 8192}}, "vacuum/robotic_vacuum_cleaner", contract.EligibilityPartial},
	} {
		t.Run(c.name, func(t *testing.T) {
			_, v := mapped(t, testDevice, []model.Entity{entity("e", c.platform, c.desc)})
			if v[0].Row != c.row || v[0].State != c.state {
				t.Fatalf("row %q %v (%s), want %q %v", v[0].Row, v[0].State, v[0].Reason, c.row, c.state)
			}
			if c.state != contract.EligibilityMappable && v[0].Reason == "" {
				t.Fatal("no reason")
			}
			if c.state == contract.EligibilityUnmappable && (v[0].DeviceType != 0 || len(v[0].Clusters) != 0) {
				t.Fatalf("unmappable with %+v", v[0])
			}
		})
	}
}
