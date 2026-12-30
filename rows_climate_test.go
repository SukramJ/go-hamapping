// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 The go-hamapping Authors. Portions derived from Home Assistant Core, Copyright The Home Assistant Authors, Apache-2.0. Portions derived from home-assistant-matter-hub (its licence file names no holder), Apache-2.0.

package hamapping_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"testing"

	hacatalog "sukramj.dev/go-ha-catalog"
	"sukramj.dev/go-hamqtt/model"
	"thingfabric.dev/go-fabric/cluster/spec"
	fancontroldef "thingfabric.dev/go-fabric/cluster/spec/fancontrol"
	onoffdef "thingfabric.dev/go-fabric/cluster/spec/onoff"
	humiditydef "thingfabric.dev/go-fabric/cluster/spec/relativehumiditymeasurement"
	thermostatdef "thingfabric.dev/go-fabric/cluster/spec/thermostat"
	"thingfabric.dev/go-fabric/contract"
	"thingfabric.dev/go-fabric/controller/client"
	"thingfabric.dev/go-fabric/datatype"
	"thingfabric.dev/go-fabric/device"
	"thingfabric.dev/go-fabric/fabrictest"

	"sukramj.dev/go-hamapping"
)

// TestClimatePresetsArePartial: go-fabric's Thermostat server refuses a
// preset without setpoints (go-fabric cluster/thermo/presets.go:218-233 @v0.47.0),
// and a preset mode carries none, so the presets are a caveat.
func TestClimatePresetsArePartial(t *testing.T) {
	_, v := hamapping.Map(testDevice, []model.Entity{entity("hvac", hacatalog.PlatformClimate, model.Description{Extra: map[string]any{
		"modes": []string{"heat"}, "preset_modes": []string{"none", "eco"},
	}})})
	if v[0].Row != "climate/thermostat" || v[0].State != contract.EligibilityPartial || !strings.Contains(v[0].Reason, "preset modes") {
		t.Fatalf("verdict %+v", v[0])
	}
}

func TestClimateAirConditioner(t *testing.T) {
	e := entity("ac", hacatalog.PlatformClimate, model.Description{Extra: map[string]any{
		"supported_features": []string{"TARGET_TEMPERATURE", "FAN_MODE", "TURN_ON", "TURN_OFF"},
		"modes":              []string{"off", "cool", "dry", "fan_only"}, "min_temp": 16, "max_temp": 30,
		"fan_modes": []string{"auto", "off", "low", "medium", "high"},
	}})
	r := serve(t, e)
	wantType(t, r, "ac", device.RoomAirConditionerType(), contract.EligibilityPartial)
	r.apply("ac", on(map[string]any{"state": "cool", "current_temperature": 26, "temperature": 24, "fan_mode": "medium", "current_humidity": 55}))
	if st, _ := onoffdef.StateFrom(r.values("ac", onoffdef.ClusterID)); !st.OnOff {
		t.Fatal("OnOff false while cooling")
	}
	fan, _ := fancontroldef.StateFrom(r.values("ac", fancontroldef.ClusterID))
	if fan.FanMode != fancontroldef.FanModeMedium || fan.FanModeSequence != fancontroldef.FanModeSequenceOffLowMedHighAuto {
		t.Fatalf("fan %+v", fan)
	}
	if h, _ := humiditydef.StateFrom(r.values("ac", humiditydef.ClusterID)); h.MeasuredValue == nil || *h.MeasuredValue != 5500 {
		t.Fatalf("humidity %v", h.MeasuredValue)
	}
	th, _ := thermostatdef.StateFrom(r.values("ac", thermostatdef.ClusterID))
	if th.SystemMode != thermostatdef.SystemModeCool || th.OccupiedCoolingSetpoint != 2400 {
		t.Fatalf("thermostat %v %d", th.SystemMode, th.OccupiedCoolingSetpoint)
	}
	// PercentSetting and PercentCurrent follow the fan mode; under auto
	// PercentSetting is null, so a write of the last speed reaches the veto.
	r.apply("ac", on(map[string]any{"state": "cool", "current_temperature": 26, "temperature": 24, "fan_mode": "low"}))
	fan, _ = fancontroldef.StateFrom(r.values("ac", fancontroldef.ClusterID))
	if fan.PercentSetting == nil || *fan.PercentSetting != 33 || fan.PercentCurrent != 33 {
		t.Fatalf("fan low %v %d", fan.PercentSetting, fan.PercentCurrent)
	}
	r.apply("ac", on(map[string]any{"state": "cool", "current_temperature": 26, "temperature": 24, "fan_mode": "auto"}))
	fan, _ = fancontroldef.StateFrom(r.values("ac", fancontroldef.ClusterID))
	if fan.FanMode != fancontroldef.FanModeAuto || fan.PercentSetting != nil || fan.PercentCurrent != 33 {
		t.Fatalf("fan auto %v %v %d", fan.FanMode, fan.PercentSetting, fan.PercentCurrent)
	}
	r.write("ac", fancontroldef.ClusterID, fancontroldef.AttrPercentSetting, spec.Uint8(33))
	expect(t, r.command(), hamapping.MethodFanMode, "low")
	r.invoke("ac", onoffdef.ClusterID, onoffdef.CmdOff, nil)
	expect(t, r.command(), hamapping.MethodTurnOff, "OFF")
	r.invoke("ac", onoffdef.ClusterID, onoffdef.CmdOn, nil)
	expect(t, r.command(), hamapping.MethodTurnOn, "ON")
	r.invoke("ac", onoffdef.ClusterID, onoffdef.CmdToggle, nil)
	expect(t, r.command(), hamapping.MethodToggle, "TOGGLE")
	r.write("ac", fancontroldef.ClusterID, fancontroldef.AttrFanMode, spec.Uint8(uint8(fancontroldef.FanModeHigh)))
	expect(t, r.command(), hamapping.MethodFanMode, "high")
	r.write("ac", fancontroldef.ClusterID, fancontroldef.AttrPercentSetting, spec.Uint8(20))
	expect(t, r.command(), hamapping.MethodFanMode, "low")
	r.write("ac", fancontroldef.ClusterID, fancontroldef.AttrPercentSetting, spec.Uint8(0))
	expect(t, r.command(), hamapping.MethodFanMode, "off")
	r.write("ac", thermostatdef.ClusterID, thermostatdef.AttrSystemMode, spec.Uint8(uint8(thermostatdef.SystemModeDry)))
	expect(t, r.command(), hamapping.MethodMode, "dry")
	r.apply("ac", on(map[string]any{"state": "off", "current_temperature": 26, "fan_mode": "off"}))
	if st, _ := onoffdef.StateFrom(r.values("ac", onoffdef.ClusterID)); st.OnOff {
		t.Fatal("OnOff true while off")
	}
	r.noMore()
}

func TestClimateFanModesWithoutPower(t *testing.T) {
	_, v := hamapping.Map(testDevice, []model.Entity{entity("hvac", hacatalog.PlatformClimate, model.Description{Extra: map[string]any{
		"supported_features": []string{"FAN_MODE"}, "modes": []string{"heat"}, "fan_modes": []string{"low", "high"},
	}})})
	if v[0].Row != "climate/thermostat" || v[0].State != contract.EligibilityPartial {
		t.Fatalf("verdict %+v", v[0])
	}
}

// TestClimateFanModeNotListed: a fan setting whose fan mode the entity does not
// list is refused and handed to no one; a listed one is handed out. An entity
// that states no fan modes has the catalog's default ones.
func TestClimateFanModeNotListed(t *testing.T) {
	modes := []struct {
		name    string
		mode    fancontroldef.FanModeEnum
		percent uint8
	}{
		{"off", fancontroldef.FanModeOff, 0},
		{"low", fancontroldef.FanModeLow, 33},
		{"medium", fancontroldef.FanModeMedium, 50},
		{"high", fancontroldef.FanModeHigh, 100},
	}
	for name, c := range map[string]struct{ stated, listed []string }{
		"other names":  {[]string{"quiet", "turbo"}, nil},
		"two of them":  {[]string{"low", "high"}, []string{"low", "high"}},
		"all of them":  {[]string{"off", "low", "medium", "high"}, []string{"off", "low", "medium", "high"}},
		"none stated":  {nil, []string{"low", "medium", "high"}},
		"off and more": {[]string{"off", "quiet"}, []string{"off"}},
	} {
		t.Run(name, func(t *testing.T) {
			x := map[string]any{"supported_features": []string{"TARGET_TEMPERATURE", "FAN_MODE", "TURN_ON", "TURN_OFF"}, "modes": []string{"off", "cool"}}
			if c.stated != nil {
				x["fan_modes"] = c.stated
			}
			r := serve(t, entity("ac", hacatalog.PlatformClimate, model.Description{Extra: x}))
			for i, m := range modes {
				for attr, v := range map[datatype.AttributeID]uint8{fancontroldef.AttrFanMode: uint8(m.mode), fancontroldef.AttrPercentSetting: m.percent} {
					// Another mode first: a write of the value served is none.
					before := modes[(i+1)%len(modes)].name
					r.apply("ac", on(map[string]any{"state": "cool", "current_temperature": 26, "temperature": 24, "fan_mode": before}))
					if !slices.Contains(c.listed, m.name) {
						r.refusedWrite("ac", fancontroldef.ClusterID, attr, spec.Uint8(v), contract.StatusConstraintError)
						continue
					}
					r.write("ac", fancontroldef.ClusterID, attr, spec.Uint8(v))
					expect(t, r.command(), hamapping.MethodFanMode, m.name)
				}
			}
			r.noMore()
		})
	}
}

// TestSetpointBoundsMappableBuilds: a climate or water_heater entity Map calls
// mappable builds for every pair of min_temp and max_temp, a missing bound read
// as Home Assistant's default for it; one whose min_temp is above its max_temp
// is unmappable with a reason, not swapped. A heat_cool one with any span
// builds: its MinSetpointDeadBand is 0.
func TestSetpointBoundsMappableBuilds(t *testing.T) {
	bounds := map[string][][2]any{
		"": {
			{nil, nil},
			{7, 30},
			{30, 7},
			{20, 20},
			{20, 21},
			{20, 22},
			{20, 23},
			{20.5, 20},
			{40, 65},
			{65, 40},
			{nil, 25},
			{15, nil},
			{-10, -20},
			{50, nil},
			{nil, 5},
			{34, nil},
			{nil, 8},
		},
		"°F": {{nil, nil}, {45, 86}, {86, 45}, {68, 68}, {60, 80}, {68.5, 68}, {110, 140}, {140, 110}, {50, nil}, {122, nil}, {nil, 40}},
	}
	shapes := []struct {
		p     hacatalog.Platform
		extra map[string]any
	}{
		{"water_heater", map[string]any{}},
		{hacatalog.PlatformClimate, map[string]any{"modes": []string{"heat"}}},
		{hacatalog.PlatformClimate, map[string]any{"modes": []string{"cool"}}},
		{hacatalog.PlatformClimate, map[string]any{"modes": []string{"off", "heat", "cool", "heat_cool", "auto"}}},
		{hacatalog.PlatformClimate, map[string]any{
			"modes": []string{"off", "cool"}, "supported_features": []string{"TARGET_TEMPERATURE", "TURN_ON", "TURN_OFF"},
		}},
	}
	for _, s := range shapes {
		for _, unit := range []string{"", "°F"} {
			for _, b := range bounds[unit] {
				x := map[string]any{}
				for k, v := range s.extra {
					x[k] = v
				}
				if b[0] != nil {
					x["min_temp"] = b[0]
				}
				if b[1] != nil {
					x["max_temp"] = b[1]
				}
				e := entity("e", s.p, model.Description{Unit: model.Unit(unit), Extra: x})
				p, v := hamapping.Map(testDevice, []model.Entity{e})
				_, err := p.Build(context.Background())
				p.Close()
				inverted := b[0] != nil && b[1] != nil && toF(b[0]) > toF(b[1])
				switch {
				case inverted && (v[0].State != contract.EligibilityUnmappable || !strings.Contains(v[0].Reason, "min_temp")):
					t.Errorf("%s %v %s %v: %+v, want unmappable naming min_temp", s.p, s.extra, unit, b, v[0])
				case v[0].State != contract.EligibilityUnmappable && err != nil:
					t.Errorf("%s %v %s %v: %s, refused: %v", s.p, s.extra, unit, b, v[0].State, err)
				}
			}
		}
	}
}

func toF(v any) float64 {
	switch x := v.(type) {
	case int:
		return float64(x)
	case float64:
		return x
	}
	return 0
}

// TestSetpointBoundsRefused: the shapes go-fabric cannot build are
// unmappable with a reason naming the bounds — a missing bound read as
// Home Assistant's default (climate 7 / 35 °C, water_heater 110 / 140 °F),
// compared as the int16 go-fabric is given — and a heat_cool span of any
// width is mappable (MinSetpointDeadBand 0).
func TestSetpointBoundsRefused(t *testing.T) {
	heatCool := map[string]any{"modes": []string{"off", "heat", "cool", "heat_cool"}}
	for _, c := range []struct {
		p        hacatalog.Platform
		unit     string
		extra    map[string]any
		min, max any
		reason   string // "" for mappable
	}{
		{hacatalog.PlatformClimate, "", map[string]any{"modes": []string{"heat"}}, 50, nil, "min_temp 50 is above max_temp 35 °C (Home Assistant's default)"},
		{hacatalog.PlatformClimate, "", map[string]any{"modes": []string{"cool"}}, nil, 5, "min_temp 7 °C (Home Assistant's default) is above max_temp 5"},
		{hacatalog.PlatformClimate, "", map[string]any{"modes": []string{"heat"}}, 15, nil, ""},
		{"water_heater", "", map[string]any{}, nil, 25, "min_temp 110 °F (Home Assistant's default) is above max_temp 25"},
		{"water_heater", "°F", map[string]any{}, nil, 120, ""},
		{hacatalog.PlatformClimate, "", heatCool, 20, 20, ""},
		{hacatalog.PlatformClimate, "", heatCool, 20, 21.99, ""},
		{hacatalog.PlatformClimate, "", heatCool, 34, nil, ""},
		{hacatalog.PlatformClimate, "", heatCool, 21, 20, "min_temp 21 is above max_temp 20"},
		{hacatalog.PlatformClimate, "", heatCool, json.Number("21"), "20", `min_temp "21" is above max_temp "20"`},
		{hacatalog.PlatformClimate, "", heatCool, json.Number("30." + strings.Repeat("0", 1<<20)), 20, `min_temp "30.` + strings.Repeat("0", 125) + `"… is above max_temp 20`},
		{hacatalog.PlatformClimate, "", map[string]any{"modes": []string{"heat", "cool"}}, 20, 20, ""}, // no heat_cool, no AutoMode
	} {
		x := map[string]any{}
		for k, v := range c.extra {
			x[k] = v
		}
		if c.min != nil {
			x["min_temp"] = c.min
		}
		if c.max != nil {
			x["max_temp"] = c.max
		}
		p, v := hamapping.Map(testDevice, []model.Entity{entity("e", c.p, model.Description{Unit: model.Unit(c.unit), Extra: x})})
		if c.reason != "" {
			if v[0].State != contract.EligibilityUnmappable || v[0].Reason != c.reason || len(p.Endpoints) != 0 {
				t.Errorf("%s %v %v..%v: %+v, want unmappable %q", c.p, c.extra, c.min, c.max, v[0], c.reason)
			}
			continue
		}
		if v[0].State == contract.EligibilityUnmappable {
			t.Errorf("%s %v %v..%v: unmappable: %s", c.p, c.extra, c.min, c.max, v[0].Reason)
			continue
		}
		if _, err := p.Build(context.Background()); err != nil {
			t.Errorf("%s %v %v..%v: refused: %v", c.p, c.extra, c.min, c.max, err)
		}
		p.Close()
	}
}

// heatCoolClimate is a climate with TARGET_TEMPERATURE_RANGE in heat_cool
// at 20..25 °C with the default limits 7..35 °C.
func heatCoolClimate(t *testing.T) *rig {
	t.Helper()
	r := serve(t, entity("hc", hacatalog.PlatformClimate, model.Description{Extra: map[string]any{
		"supported_features": []string{"TARGET_TEMPERATURE", "TARGET_TEMPERATURE_RANGE"},
		"modes":              []string{"off", "heat", "cool", "heat_cool"},
	}}))
	r.apply("hc", on(map[string]any{"state": "heat_cool", "current_temperature": 22, "target_temp_low": 20, "target_temp_high": 25}))
	th, _ := thermostatdef.StateFrom(r.values("hc", thermostatdef.ClusterID))
	if th.SystemMode != thermostatdef.SystemModeAuto || th.OccupiedHeatingSetpoint != 2000 || th.OccupiedCoolingSetpoint != 2500 {
		t.Fatalf("thermostat %v %d %d", th.SystemMode, th.OccupiedHeatingSetpoint, th.OccupiedCoolingSetpoint)
	}
	return r
}

func expectRange(t *testing.T, got model.Command, low, high string) {
	t.Helper()
	expect(t, got, hamapping.MethodTemperatureRange, `{"target_temp_low": `+low+`, "target_temp_high": `+high+`}`)
}

// TestClimateRangeOnWrite: in heat_cool a controller's write of one setpoint is
// one temperature_range with both setpoints the thermostat holds, the deadband
// adjustment included.
func TestClimateRangeOnWrite(t *testing.T) {
	r := heatCoolClimate(t)
	r.write("hc", thermostatdef.ClusterID, thermostatdef.AttrOccupiedCoolingSetpoint, spec.Int16(2600))
	expectRange(t, r.command(), "20", "26")
	r.noMore()
	// Heat 25 with cool 26: no deadband, cool stays.
	r.write("hc", thermostatdef.ClusterID, thermostatdef.AttrOccupiedHeatingSetpoint, spec.Int16(2500))
	expectRange(t, r.command(), "25", "26")
	r.noMore()
	// Heat 27 above cool 26: the server moves cool up to heat.
	r.write("hc", thermostatdef.ClusterID, thermostatdef.AttrOccupiedHeatingSetpoint, spec.Int16(2700))
	expectRange(t, r.command(), "27", "27")
	r.noMore()
}

// TestClimateRangeOnRaiseLower: SetpointRaiseLower Both in heat_cool is one
// temperature_range with both moved setpoints.
func TestClimateRangeOnRaiseLower(t *testing.T) {
	r := heatCoolClimate(t)
	r.invoke("hc", thermostatdef.ClusterID, thermostatdef.CmdSetpointRaiseLower,
		thermostatdef.SetpointRaiseLowerRequest{Mode: thermostatdef.SetpointRaiseLowerModeBoth, Amount: 10})
	expectRange(t, r.command(), "21", "26")
	r.noMore()
}

// TestClimateRangeOnWriteOfBoth: a write request with both setpoints is a
// temperature_range per admitted setpoint, each a consistent pair (low not
// above high), the last carrying both written values: go-fabric has no
// hook per write request.
func TestClimateRangeOnWriteOfBoth(t *testing.T) {
	r := heatCoolClimate(t)
	n, err := r.pair.Node()
	if err != nil {
		t.Fatal(err)
	}
	ep := r.ep("hc")
	// One write request, run on the site's clock as fabrictest's own
	// single-attribute Write is.
	err = r.site.Run(r.ctx, func(ctx context.Context) error {
		res, err := n.Write(ctx, []client.WriteRequest{
			{Path: client.AttributeAt(ep, thermostatdef.ClusterID, thermostatdef.AttrOccupiedHeatingSetpoint), Value: spec.Int16(2400)},
			{Path: client.AttributeAt(ep, thermostatdef.ClusterID, thermostatdef.AttrOccupiedCoolingSetpoint), Value: spec.Int16(2900)},
		}, client.WriteOptions{})
		if err != nil {
			return err
		}
		return res.Err()
	})
	if err != nil {
		t.Fatal(err)
	}
	var last model.Command
	for range 2 {
		last = r.command()
		var pair struct {
			Low  float64 `json:"target_temp_low"`
			High float64 `json:"target_temp_high"`
		}
		if last.Method != hamapping.MethodTemperatureRange || json.Unmarshal(last.Payload, &pair) != nil || pair.Low > pair.High {
			t.Fatalf("command %s %s, want a consistent temperature_range", last.Method, last.Payload)
		}
	}
	expectRange(t, last, "24", "29")
	r.noMore()
}

// TestClimateHeatCoolUnchanged: outside heat_cool a setpoint write is the
// one temperature of the mode, and nothing else.
func TestClimateHeatCoolUnchanged(t *testing.T) {
	r := heatCoolClimate(t)
	r.apply("hc", on(map[string]any{"state": "heat", "current_temperature": 22, "temperature": 21}))
	r.write("hc", thermostatdef.ClusterID, thermostatdef.AttrOccupiedHeatingSetpoint, spec.Int16(2200))
	expect(t, r.command(), hamapping.MethodTemperature, "22")
	r.noMore()
	r.apply("hc", on(map[string]any{"state": "cool", "current_temperature": 22, "temperature": 26}))
	r.write("hc", thermostatdef.ClusterID, thermostatdef.AttrOccupiedCoolingSetpoint, spec.Int16(2500))
	expect(t, r.command(), hamapping.MethodTemperature, "25")
	r.noMore()
}

// TestClimateDeadbandZero: a thermostat with AutoMode declares
// MinSetpointDeadBand 0, as home-assistant-matter-hub does
// (thermostat-server.ts:87-91 at 664575a), so Home Assistant's setpoints are
// served as they are — no companion moved apart, no limit cut — and go-fabric
// logs no initial adjustment.
func TestClimateDeadbandZero(t *testing.T) {
	var logs bytes.Buffer
	prev := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&logs, &slog.HandlerOptions{Level: slog.LevelWarn})))
	t.Cleanup(func() { slog.SetDefault(prev) })
	r := serve(t, entity("hc", hacatalog.PlatformClimate, model.Description{Extra: map[string]any{
		"supported_features": []string{"TARGET_TEMPERATURE", "TARGET_TEMPERATURE_RANGE"},
		"modes":              []string{"off", "heat", "cool", "heat_cool"},
	}}))
	if th, _ := thermostatdef.StateFrom(r.values("hc", thermostatdef.ClusterID)); th.MinSetpointDeadBand != 0 {
		t.Errorf("MinSetpointDeadBand %d, want 0", th.MinSetpointDeadBand)
	}
	for _, c := range []struct {
		st         map[string]any
		heat, cool int16 // 0: not checked
	}{
		{map[string]any{"state": "heat_cool", "target_temp_low": 21, "target_temp_high": 22}, 2100, 2200},
		{map[string]any{"state": "heat_cool", "target_temp_low": 21, "target_temp_high": 22.5}, 2100, 2250},
		{map[string]any{"state": "heat_cool", "target_temp_low": 21, "target_temp_high": 21}, 2100, 2100},
		{map[string]any{"state": "heat", "temperature": 34}, 3400, 0},
		{map[string]any{"state": "cool", "temperature": 8}, 0, 800},
	} {
		r.apply("hc", on(c.st))
		th, _ := thermostatdef.StateFrom(r.values("hc", thermostatdef.ClusterID))
		if (c.heat != 0 && th.OccupiedHeatingSetpoint != c.heat) || (c.cool != 0 && th.OccupiedCoolingSetpoint != c.cool) {
			t.Errorf("%v: heating %d cooling %d, want %d %d", c.st, th.OccupiedHeatingSetpoint, th.OccupiedCoolingSetpoint, c.heat, c.cool)
		}
	}
	r.noMore()
	if strings.Contains(logs.String(), "matter.thermostat.initial_setpoints_adjusted") {
		t.Errorf("go-fabric adjusted the initial setpoints:\n%s", logs.String())
	}
}

// heatCoolNoRange is a climate in heat_cool without
// TARGET_TEMPERATURE_RANGE: one temperature in every mode (core
// climate/entity.py:219-239 at 2026.12.2 states target_temp_low and
// target_temp_high only with the feature).
func heatCoolNoRange(t *testing.T) *rig {
	t.Helper()
	r := serve(t, entity("ac", hacatalog.PlatformClimate, model.Description{Extra: map[string]any{
		"supported_features": []string{"TARGET_TEMPERATURE", "TURN_ON", "TURN_OFF"},
		"modes":              []string{"off", "heat", "cool", "heat_cool"},
	}}))
	r.apply("ac", on(map[string]any{"state": "heat_cool", "current_temperature": 21, "temperature": 22}))
	r.wantSetpoints("ac", 2200, 2200)
	return r
}

func (r *rig) wantSetpoints(key string, heat, cool int16) {
	r.t.Helper()
	th, _ := thermostatdef.StateFrom(r.values(key, thermostatdef.ClusterID))
	if th.OccupiedHeatingSetpoint != heat || th.OccupiedCoolingSetpoint != cool {
		r.t.Fatalf("heating %d cooling %d, want %d %d", th.OccupiedHeatingSetpoint, th.OccupiedCoolingSetpoint, heat, cool)
	}
}

// TestClimateHeatCoolWithoutRange: AutoMode stays; both setpoints follow
// temperature, and a setpoint write or a SetpointRaiseLower in Auto is
// temperature with the setpoint that moved — never temperature_range, which
// Home Assistant refuses without the feature (core climate/services.py:99-107
// at 2026.12.2).
func TestClimateHeatCoolWithoutRange(t *testing.T) {
	r := heatCoolNoRange(t)
	th, _ := thermostatdef.StateFrom(r.values("ac", thermostatdef.ClusterID))
	if th.SystemMode != thermostatdef.SystemModeAuto {
		t.Fatalf("SystemMode %v, want Auto", th.SystemMode)
	}
	// Heating up pushes cooling along: one temperature, the written value.
	r.write("ac", thermostatdef.ClusterID, thermostatdef.AttrOccupiedHeatingSetpoint, spec.Int16(2300))
	expect(t, r.command(), hamapping.MethodTemperature, "23")
	r.noMore()
	// Heating down moves heating only.
	r.write("ac", thermostatdef.ClusterID, thermostatdef.AttrOccupiedHeatingSetpoint, spec.Int16(2100))
	expect(t, r.command(), hamapping.MethodTemperature, "21")
	r.noMore()
	r.apply("ac", on(map[string]any{"state": "heat_cool", "current_temperature": 21, "temperature": 21}))
	r.wantSetpoints("ac", 2100, 2100)
	r.write("ac", thermostatdef.ClusterID, thermostatdef.AttrOccupiedCoolingSetpoint, spec.Int16(2050))
	expect(t, r.command(), hamapping.MethodTemperature, "20.5")
	r.noMore()
	r.apply("ac", on(map[string]any{"state": "heat_cool", "current_temperature": 21, "temperature": 22}))
	r.invoke("ac", thermostatdef.ClusterID, thermostatdef.CmdSetpointRaiseLower,
		thermostatdef.SetpointRaiseLowerRequest{Mode: thermostatdef.SetpointRaiseLowerModeHeat, Amount: 10})
	expect(t, r.command(), hamapping.MethodTemperature, "23")
	r.noMore()
	r.apply("ac", on(map[string]any{"state": "heat_cool", "current_temperature": 21, "temperature": 23}))
	r.invoke("ac", thermostatdef.ClusterID, thermostatdef.CmdSetpointRaiseLower,
		thermostatdef.SetpointRaiseLowerRequest{Mode: thermostatdef.SetpointRaiseLowerModeBoth, Amount: -10})
	expect(t, r.command(), hamapping.MethodTemperature, "22")
	r.noMore()
}

// TestClimateRangeOnlyInHeatCool: an entity with both features states
// target_temp_low and target_temp_high in every mode (core
// climate/entity.py:219-239 at 2026.12.2); outside heat_cool the setpoint is
// temperature.
func TestClimateRangeOnlyInHeatCool(t *testing.T) {
	r := heatCoolClimate(t)
	r.apply("hc", on(map[string]any{"state": "heat", "temperature": 21, "target_temp_low": 18, "target_temp_high": 25}))
	th, _ := thermostatdef.StateFrom(r.values("hc", thermostatdef.ClusterID))
	if th.OccupiedHeatingSetpoint != 2100 {
		t.Errorf("heat: heating %d, want 2100", th.OccupiedHeatingSetpoint)
	}
	r.apply("hc", on(map[string]any{"state": "cool", "temperature": 24, "target_temp_low": 18, "target_temp_high": 25}))
	th, _ = thermostatdef.StateFrom(r.values("hc", thermostatdef.ClusterID))
	if th.OccupiedCoolingSetpoint != 2400 {
		t.Errorf("cool: cooling %d, want 2400", th.OccupiedCoolingSetpoint)
	}
	r.apply("hc", on(map[string]any{"state": "heat_cool", "temperature": 24, "target_temp_low": 18, "target_temp_high": 25}))
	r.wantSetpoints("hc", 1800, 2500)
}

// TestClimateWriteOfTheOtherMode: a write of the setpoint of the mode the
// entity is not in is held by the server and hands out nothing — Home
// Assistant's temperature is the current mode's target (core
// climate/services.py:87-180 at 2026.12.2).
func TestClimateWriteOfTheOtherMode(t *testing.T) {
	r := heatCoolNoRange(t)
	r.apply("ac", on(map[string]any{"state": "cool", "current_temperature": 26, "temperature": 24}))
	r.write("ac", thermostatdef.ClusterID, thermostatdef.AttrOccupiedHeatingSetpoint, spec.Int16(1800))
	r.noMore()
	r.write("ac", thermostatdef.ClusterID, thermostatdef.AttrOccupiedCoolingSetpoint, spec.Int16(2300))
	expect(t, r.command(), hamapping.MethodTemperature, "23")
	r.noMore()
	r.apply("ac", on(map[string]any{"state": "heat", "current_temperature": 18, "temperature": 20}))
	r.write("ac", thermostatdef.ClusterID, thermostatdef.AttrOccupiedCoolingSetpoint, spec.Int16(2700))
	r.noMore()
	r.write("ac", thermostatdef.ClusterID, thermostatdef.AttrOccupiedHeatingSetpoint, spec.Int16(2100))
	expect(t, r.command(), hamapping.MethodTemperature, "21")
	r.noMore()
}

// TestClimateSystemModeOfTheEntity: a SystemMode write goes to mode only for an
// hvac mode the entity lists; Home Assistant refuses another (core
// climate/entity.py:448-466,500-503 at 2026.12.2, _valid_mode_or_raise), so the
// write is refused with CONSTRAINT_ERROR.
func TestClimateSystemModeOfTheEntity(t *testing.T) {
	r := serve(t, entity("ac", hacatalog.PlatformClimate, model.Description{Extra: map[string]any{
		"supported_features": []string{"TARGET_TEMPERATURE"},
		"modes":              []string{"heat", "cool"},
	}}))
	r.apply("ac", on(map[string]any{"state": "cool", "current_temperature": 26, "temperature": 24}))
	for _, m := range []thermostatdef.SystemModeEnum{
		thermostatdef.SystemModeOff, thermostatdef.SystemModeAuto, thermostatdef.SystemModeDry,
		thermostatdef.SystemModeFanOnly, thermostatdef.SystemModeEmergencyHeat,
	} {
		err := fabrictest.Write(r.ctx, r.pair, client.AttributeAt(r.ep("ac"), thermostatdef.ClusterID, thermostatdef.AttrSystemMode), spec.Uint8(uint8(m)))
		if statusOf(err) != 0x87 {
			t.Errorf("SystemMode %v: %v, want CONSTRAINT_ERROR", m, err)
		}
	}
	r.noMore()
	r.write("ac", thermostatdef.ClusterID, thermostatdef.AttrSystemMode, spec.Uint8(uint8(thermostatdef.SystemModeHeat)))
	expect(t, r.command(), hamapping.MethodMode, "heat")
	r.noMore()
}

// TestClimateModeOutsideTheEntitysModes: a mode the entity does not list has no
// SystemMode on a Thermostat without that mode's feature, so the last one
// stays, and the reading and the setpoint of the same state still arrive.
func TestClimateModeOutsideTheEntitysModes(t *testing.T) {
	for _, tc := range []struct {
		modes []string
		known string
		want  thermostatdef.SystemModeEnum
		other []string
	}{
		{[]string{"off", "heat"}, "heat", thermostatdef.SystemModeHeat, []string{"cool", "heat_cool"}},
		{[]string{"off", "cool"}, "cool", thermostatdef.SystemModeCool, []string{"heat", "heat_cool"}},
		{[]string{"off", "heat", "cool"}, "heat", thermostatdef.SystemModeHeat, []string{"heat_cool"}},
	} {
		r := serve(t, entity("ac", hacatalog.PlatformClimate, model.Description{Extra: map[string]any{
			"supported_features": []string{"TARGET_TEMPERATURE"},
			"modes":              tc.modes,
		}}))
		r.apply("ac", on(map[string]any{"state": tc.known, "current_temperature": 20, "temperature": 22}))
		for i, other := range tc.other {
			r.apply("ac", on(map[string]any{"state": other, "current_temperature": 21 + i, "temperature": 22}))
			th, _ := thermostatdef.StateFrom(r.values("ac", thermostatdef.ClusterID))
			if th.SystemMode != tc.want {
				t.Errorf("modes %v, state %s: SystemMode %v, want %v", tc.modes, other, th.SystemMode, tc.want)
			}
			if v := th.LocalTemperature; v == nil || int(*v) != 2100+100*i {
				t.Errorf("modes %v, state %s: LocalTemperature %v, want %d", tc.modes, other, v, 2100+100*i)
			}
		}
	}
}

// TestClimateCoolOnlySetpointInEveryMode: a thermostat without heat or
// heat_cool has only the cooling setpoint; a write of it in Off, Dry or FanOnly
// goes to temperature, not held silently by the server.
func TestClimateCoolOnlySetpointInEveryMode(t *testing.T) {
	for _, st := range []string{"off", "dry", "fan_only"} {
		e := entity("ac", hacatalog.PlatformClimate, model.Description{Extra: map[string]any{
			"supported_features": []string{"TARGET_TEMPERATURE", "TURN_ON", "TURN_OFF"},
			"modes":              []string{"off", "cool", "dry", "fan_only"}, "min_temp": 16, "max_temp": 30,
		}})
		r := serve(t, e)
		r.apply("ac", on(map[string]any{"state": st, "current_temperature": 26, "temperature": 24}))
		r.write("ac", thermostatdef.ClusterID, thermostatdef.AttrOccupiedCoolingSetpoint, spec.Int16(2200))
		expect(t, r.command(), "temperature", "22")
		r.noMore()
	}
}

// TestClimateDualOtherSetpointHeld: a heat+cool thermostat's cooling setpoint
// written in Off or Dry is accepted and held, not refused: the cool-only line
// must not veto it.
func TestClimateDualOtherSetpointHeld(t *testing.T) {
	for _, st := range []string{"off", "dry"} {
		e := entity("ac", hacatalog.PlatformClimate, model.Description{Extra: map[string]any{
			"supported_features": []string{"TARGET_TEMPERATURE", "TURN_ON", "TURN_OFF"},
			"modes":              []string{"off", "heat", "cool", "dry"}, "min_temp": 16, "max_temp": 30,
		}})
		r := serve(t, e)
		r.apply("ac", on(map[string]any{"state": st, "current_temperature": 26, "temperature": 24}))
		r.write("ac", thermostatdef.ClusterID, thermostatdef.AttrOccupiedCoolingSetpoint, spec.Int16(2200))
		r.noMore()
	}
}

// TestClimateOneFamilySetpointOutsideMode: a heat-only or cool-only thermostat
// has one setpoint, and Home Assistant states temperature in every mode (core
// climate/entity.py:219-239 at 2026.12.2), so the setpoint follows it outside
// the thermostat's own mode too.
func TestClimateOneFamilySetpointOutsideMode(t *testing.T) {
	for _, c := range []struct {
		family string
		modes  []string
	}{
		{"cool", []string{"off", "cool", "dry", "fan_only"}},
		{"heat", []string{"off", "heat"}},
	} {
		t.Run(c.family, func(t *testing.T) {
			r := serve(t, entity("ac", hacatalog.PlatformClimate, model.Description{Extra: map[string]any{
				"supported_features": []string{"TARGET_TEMPERATURE", "TURN_ON", "TURN_OFF"},
				"modes":              c.modes, "min_temp": 16, "max_temp": 30,
			}}))
			r.apply("ac", on(map[string]any{"state": c.family, "current_temperature": 26, "temperature": 24}))
			r.apply("ac", on(map[string]any{"state": "off", "current_temperature": 26, "temperature": 20}))
			th, _ := thermostatdef.StateFrom(r.values("ac", thermostatdef.ClusterID))
			got := th.OccupiedCoolingSetpoint
			if c.family == "heat" {
				got = th.OccupiedHeatingSetpoint
			}
			if got != 2000 {
				t.Fatalf("off, temperature 20: %s setpoint %d, want 2000", c.family, got)
			}
		})
	}
}

// A thermostat with both families in off (dry, fan_only): a heating write goes
// to temperature, and the heating setpoint reads it back; the cooling setpoint
// is held.
func TestClimateBothFamiliesHeatingSetpointOutsideMode(t *testing.T) {
	for _, mode := range []string{"off", "dry", "fan_only"} {
		t.Run(mode, func(t *testing.T) {
			r := serve(t, entity("ac", hacatalog.PlatformClimate, model.Description{Extra: map[string]any{
				"supported_features": []string{"TARGET_TEMPERATURE", "TURN_ON", "TURN_OFF"},
				"modes":              []string{"off", "heat", "cool", "dry", "fan_only"}, "min_temp": 16, "max_temp": 30,
			}}))
			r.apply("ac", on(map[string]any{"state": "cool", "current_temperature": 26, "temperature": 24}))
			r.apply("ac", on(map[string]any{"state": "heat", "current_temperature": 26, "temperature": 21}))
			r.apply("ac", on(map[string]any{"state": mode, "current_temperature": 26, "temperature": 19}))
			th, _ := thermostatdef.StateFrom(r.values("ac", thermostatdef.ClusterID))
			if th.OccupiedHeatingSetpoint != 1900 || th.OccupiedCoolingSetpoint != 2400 {
				t.Fatalf("%s, temperature 19: heating %d cooling %d, want 1900 and 2400 held", mode, th.OccupiedHeatingSetpoint, th.OccupiedCoolingSetpoint)
			}
		})
	}
}

// TestClimateFanModeOnSmart: the air conditioner's FanControl answers the
// deprecated FanMode On and Smart as the fan row does — On High, Smart Auto
// where fan_modes offer auto, else High — with the command, and reads back the
// resolved mode until Home Assistant's next state.
func TestClimateFanModeOnSmart(t *testing.T) {
	for _, c := range []struct {
		name     string
		fanModes []string
		smart    fancontroldef.FanModeEnum
		smartCmd string
	}{
		{"with auto", []string{"auto", "low", "medium", "high"}, fancontroldef.FanModeAuto, "auto"},
		{"without auto", []string{"low", "medium", "high"}, fancontroldef.FanModeHigh, "high"},
	} {
		t.Run(c.name, func(t *testing.T) {
			r := serve(t, entity("ac", hacatalog.PlatformClimate, model.Description{Extra: map[string]any{
				"supported_features": []string{"TARGET_TEMPERATURE", "FAN_MODE", "TURN_ON", "TURN_OFF"},
				"modes":              []string{"off", "cool"}, "fan_modes": c.fanModes,
			}}))
			for _, w := range []struct {
				mode, want fancontroldef.FanModeEnum
				cmd        string
			}{{fancontroldef.FanModeOn, fancontroldef.FanModeHigh, "high"}, {fancontroldef.FanModeSmart, c.smart, c.smartCmd}} {
				r.apply("ac", on(map[string]any{"state": "cool", "current_temperature": 26, "temperature": 24, "fan_mode": "low"}))
				r.write("ac", fancontroldef.ClusterID, fancontroldef.AttrFanMode, spec.Uint8(uint8(w.mode)))
				r.commandNow(fmt.Sprintf("FanMode %v", w.mode), hamapping.MethodFanMode, w.cmd)
				if st, _ := fancontroldef.StateFrom(r.values("ac", fancontroldef.ClusterID)); st.FanMode != w.want {
					t.Errorf("FanMode %v reads back %v, want %v", w.mode, st.FanMode, w.want)
				}
			}
			r.noMore()
		})
	}
}
