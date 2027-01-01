// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 The go-hamapping Authors.

package hamapping_test

import (
	"context"
	"flag"
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"

	"thingfabric.dev/go-fabric/cluster/spec"
	"thingfabric.dev/go-fabric/contract"
	"thingfabric.dev/go-fabric/device"

	hacatalog "sukramj.dev/go-ha-catalog"

	"sukramj.dev/go-hamqtt/model"

	"sukramj.dev/go-hamapping"
)

var updateShape = flag.Bool("update-shape", false, "rewrite testdata/shape.txt")

// shapeEntities are entities written out here, not derived from the rows: one
// made from a row's own condition would move along with it. At least one
// reaches every row that maps, and those whose features choose between rows or
// clusters have several.
func shapeEntities() []model.Entity {
	var out []model.Entity
	add := func(name string, p hacatalog.Platform, class, unit string, extra map[string]any) {
		d := model.Description{Name: model.L("Shape"), DeviceClass: model.DeviceClass(class), Unit: model.Unit(unit), Extra: extra}
		if p == hacatalog.PlatformSelect {
			d.Options = &model.Enum{Codes: []string{"eco", "normal"}}
		}
		out = append(out, entity(string(p)+"."+name, p, d))
	}
	x := func(kv ...any) map[string]any {
		m := map[string]any{}
		for i := 0; i < len(kv); i += 2 {
			m[kv[i].(string)] = kv[i+1]
		}
		return m
	}
	features := func(names ...string) map[string]any { return x("supported_features", names) }

	for _, p := range []hacatalog.Platform{
		"automation", hacatalog.PlatformButton, hacatalog.PlatformEvent, hacatalog.PlatformScene,
		"script", hacatalog.PlatformSelect, hacatalog.PlatformValve, hacatalog.PlatformWaterHeater,
	} {
		add("plain", p, "", "", nil)
	}
	for _, class := range []string{
		"door", "window", "opening", "garage_door", "motion", "occupancy", "presence", "moisture", "cold", "smoke",
		"carbon_monoxide", "",
	} {
		add("class_"+class, hacatalog.PlatformBinarySensor, class, "", nil)
	}
	for _, s := range [][2]string{
		{"temperature", "°C"},
		{"humidity", "%"},
		{"pressure", "hPa"},
		{"atmospheric_pressure", "hPa"},
		{"illuminance", "lx"},
		{"carbon_dioxide", "ppm"},
		{"carbon_monoxide", "ppm"},
		{"pm1", "μg/m³"},
		{"pm25", "μg/m³"},
		{"pm10", "μg/m³"},
		{"volatile_organic_compounds", "μg/m³"},
		{"volatile_organic_compounds_parts", "ppb"},
		{"nitrogen_dioxide", "μg/m³"},
		{"ozone", "μg/m³"},
		{"radon", "Bq/m³"},
		{"power", "W"},
		{"voltage", "V"},
		{"current", "A"},
		{"apparent_power", "VA"},
		{"reactive_power", "var"},
		{"frequency", "Hz"},
		{"power_factor", "%"},
		{"energy", "kWh"},
		{"volume_flow_rate", "m³/h"},
		{"moisture", "%"},
		{"battery", "%"},
	} {
		add(s[0], hacatalog.PlatformSensor, s[0], s[1], nil)
	}
	add("switch", hacatalog.PlatformSwitch, "", "", nil)
	add("outlet", hacatalog.PlatformSwitch, "outlet", "", nil)
	add("stream", hacatalog.PlatformCamera, "", "", features("STREAM"))
	add("stream_onoff", hacatalog.PlatformCamera, "", "", features("STREAM", "ON_OFF"))
	add("plain", hacatalog.PlatformLock, "", "", nil)
	add("open", hacatalog.PlatformLock, "", "", features("OPEN"))
	add("position", hacatalog.PlatformValve, "", "", features("OPEN", "CLOSE", "SET_POSITION"))
	for _, modes := range []string{"onoff", "brightness", "white", "color_temp", "hs", "xy", "rgb", "rgbw", "rgbww", "color_temp,hs", "color_temp,rgb"} {
		add(modes, hacatalog.PlatformLight, "", "", x("supported_color_modes", strings.Split(modes, ",")))
	}
	for _, c := range []struct{ name, class, features string }{
		{"lift", "shutter", "OPEN,CLOSE,STOP,SET_POSITION"},
		{"lift_open_close", "shade", "OPEN,CLOSE,STOP"},
		{"lift_tilt", "blind", "OPEN,CLOSE,STOP,SET_POSITION,OPEN_TILT,CLOSE_TILT,STOP_TILT,SET_TILT_POSITION"},
		{"tilt", "blind", "OPEN_TILT,CLOSE_TILT,STOP_TILT,SET_TILT_POSITION"},
		{"garage", "garage", "OPEN,CLOSE,STOP"},
		{"unclassed", "", "OPEN,CLOSE"},
	} {
		add(c.name, hacatalog.PlatformCover, c.class, "", features(strings.Split(c.features, ",")...))
	}
	add("onoff", hacatalog.PlatformFan, "", "", nil)
	add("speed", hacatalog.PlatformFan, "", "", features("SET_SPEED"))
	add("full", hacatalog.PlatformFan, "", "", x("supported_features", []string{"SET_SPEED", "OSCILLATE", "DIRECTION", "PRESET_MODE"}, "preset_modes", []string{"auto", "low"}))
	add("heat", hacatalog.PlatformClimate, "", "", x("modes", []string{"off", "heat"}, "supported_features", []string{"TARGET_TEMPERATURE"}))
	add("cool", hacatalog.PlatformClimate, "", "", x("modes", []string{"off", "cool"}, "supported_features", []string{"TARGET_TEMPERATURE"}))
	add("auto", hacatalog.PlatformClimate, "", "", x("modes", []string{"off", "heat", "cool", "heat_cool"}, "supported_features", []string{"TARGET_TEMPERATURE", "TARGET_TEMPERATURE_RANGE"}))
	add("air_conditioner", hacatalog.PlatformClimate, "", "", x("modes", []string{"off", "cool", "dry", "fan_only"}, "fan_modes", []string{"auto", "low", "high"},
		"supported_features", []string{"TARGET_TEMPERATURE", "FAN_MODE", "TURN_ON", "TURN_OFF"}))
	add("tv", "media_player", "tv", "", features("TURN_ON", "TURN_OFF", "PLAY", "PAUSE", "STOP", "VOLUME_SET", "VOLUME_MUTE"))
	for _, f := range []string{"TURN_ON,TURN_OFF,VOLUME_SET", "TURN_ON,TURN_OFF", "VOLUME_MUTE,VOLUME_SET", "VOLUME_MUTE", "VOLUME_SET"} {
		add(f, "media_player", "speaker", "", features(strings.Split(f, ",")...))
	}
	add("start", hacatalog.PlatformVacuum, "", "", features("START"))
	add("full", hacatalog.PlatformVacuum, "", "", features("START", "PAUSE", "RETURN_HOME"))
	return out
}

// shapeOf is what a controller learns about a device's function: its type and,
// for each cluster, the features and the accepted commands; then its parts.
func shapeOf(t *testing.T, d *device.Device, indent string) []string {
	t.Helper()
	servers := d.Servers()
	clusters := make([]string, 0, len(servers))
	for _, s := range servers {
		c := s.MatterDescribe()
		features, _ := s.MatterRead(t.Context(), spec.AttrFeatureMap)
		line := fmt.Sprintf("%s  0x%04X", indent, c.ID)
		if f, ok := features.(uint32); ok && f != 0 {
			line += fmt.Sprintf(" features 0x%X", f)
		}
		var commands []string
		for _, cmd := range c.AcceptedCommands {
			commands = append(commands, fmt.Sprintf("%02X", cmd))
		}
		slices.Sort(commands)
		if len(commands) > 0 {
			line += " commands " + strings.Join(commands, " ")
		}
		clusters = append(clusters, line)
	}
	slices.Sort(clusters)
	out := append([]string{fmt.Sprintf("%stype 0x%04X", indent, d.MatterDeviceType())}, clusters...)
	for _, p := range d.Parts() {
		out = append(out, shapeOf(t, p, indent+"  ")...)
	}
	return out
}

// TestServedShapeIsReviewed holds what fixed entities become against
// testdata/shape.txt. An endpoint keeps its number over an update, so another
// device type, cluster or feature there reaches a paired controller, which may
// show the device anew or lose a function: it is a reviewed change, and belongs
// in the changelog under "What a host must do". After a deliberate change:
// go test -run TestServedShapeIsReviewed -update-shape .
func TestServedShapeIsReviewed(t *testing.T) {
	ports := hamapping.Options{Ports: func(model.Entity) any { return cameraHost{} }}
	reached := map[string]bool{}
	var got []string
	for _, e := range shapeEntities() {
		plan, v := mapped(t, testDevice, []model.Entity{e}, ports)
		if v[0].State == contract.EligibilityUnmappable {
			t.Errorf("%s: %s", e.Key(), v[0].Reason)
			continue
		}
		reached[v[0].Row] = true
		devices, err := plan.Build(context.Background())
		if err != nil {
			t.Fatalf("%s: %v", e.Key(), err)
		}
		t.Cleanup(plan.Close)
		got = append(got, fmt.Sprintf("%s: row %s, key %v", e.Key(), v[0].Row, plan.Endpoints[0].Options.StableKey))
		got = append(got, shapeOf(t, devices[0], "  ")...)
	}
	for _, r := range hamapping.Rows() {
		if r.Type != nil && r.State != contract.EligibilityUnmappable && !reached[r.ID] {
			t.Errorf("no entity of shapeEntities reaches row %s", r.ID)
		}
	}
	const file = "testdata/shape.txt"
	if *updateShape {
		if err := os.WriteFile(file, []byte(strings.Join(got, "\n")+"\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	b, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	// Compared entity by entity, so a failure names the ones that changed.
	entities := func(lines []string) map[string]string {
		m, key := map[string]string{}, ""
		for _, l := range lines {
			if !strings.HasPrefix(l, " ") {
				key, _, _ = strings.Cut(l, ":")
			}
			m[key] += l + "\n"
		}
		return m
	}
	want, have := entities(strings.Split(strings.TrimSuffix(string(b), "\n"), "\n")), entities(got)
	for key, shape := range want {
		if have[key] != shape {
			t.Errorf("%s has changed from\n%sto\n%s", key, shape, have[key])
		}
	}
	for key := range have {
		if _, ok := want[key]; !ok {
			t.Errorf("%s is not in %s", key, file)
		}
	}
}
