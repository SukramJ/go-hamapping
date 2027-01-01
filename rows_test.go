// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 The go-hamapping Authors. Portions derived from matter.js, Copyright 2022-2026 Matter.js Authors, Apache-2.0. Portions derived from connectedhomeip, Copyright 2020-2026 Project CHIP Authors, Apache-2.0. Portions derived from Home Assistant Core, Copyright The Home Assistant Authors, Apache-2.0. Portions derived from home-assistant-matter-hub (its licence file names no holder), Apache-2.0.

package hamapping_test

import (
	"context"
	"fmt"
	"math"
	"slices"
	"testing"

	hacatalog "sukramj.dev/go-ha-catalog"
	"sukramj.dev/go-hamqtt/model"
	"thingfabric.dev/go-fabric/cluster/spec"
	booleanstatedef "thingfabric.dev/go-fabric/cluster/spec/booleanstate"
	colorcontroldef "thingfabric.dev/go-fabric/cluster/spec/colorcontrol"
	doorlockdef "thingfabric.dev/go-fabric/cluster/spec/doorlock"
	eemdef "thingfabric.dev/go-fabric/cluster/spec/electricalenergymeasurement"
	epmdef "thingfabric.dev/go-fabric/cluster/spec/electricalpowermeasurement"
	fancontroldef "thingfabric.dev/go-fabric/cluster/spec/fancontrol"
	illuminancedef "thingfabric.dev/go-fabric/cluster/spec/illuminancemeasurement"
	levelcontroldef "thingfabric.dev/go-fabric/cluster/spec/levelcontrol"
	occupancydef "thingfabric.dev/go-fabric/cluster/spec/occupancysensing"
	onoffdef "thingfabric.dev/go-fabric/cluster/spec/onoff"
	powersourcedef "thingfabric.dev/go-fabric/cluster/spec/powersource"
	pressuredef "thingfabric.dev/go-fabric/cluster/spec/pressuremeasurement"
	humiditydef "thingfabric.dev/go-fabric/cluster/spec/relativehumiditymeasurement"
	smokecoalarmdef "thingfabric.dev/go-fabric/cluster/spec/smokecoalarm"
	temperaturedef "thingfabric.dev/go-fabric/cluster/spec/temperaturemeasurement"
	thermostatdef "thingfabric.dev/go-fabric/cluster/spec/thermostat"
	windowcoveringdef "thingfabric.dev/go-fabric/cluster/spec/windowcovering"
	"thingfabric.dev/go-fabric/contract"
	"thingfabric.dev/go-fabric/controller/client"
	"thingfabric.dev/go-fabric/datatype"
	"thingfabric.dev/go-fabric/device"
	"thingfabric.dev/go-fabric/fabrictest"

	"sukramj.dev/go-hamapping"
)

func on(m map[string]any) model.State { return model.State{Value: m, Available: true} }

func light(modes ...string) model.Entity {
	return entity("light", hacatalog.PlatformLight, model.Description{
		Name: model.L("Lamp"), Extra: map[string]any{"supported_color_modes": modes},
	})
}

func (r *rig) invoke(key string, cluster datatype.ClusterID, cmd datatype.CommandID, fields spec.Encodable) {
	r.t.Helper()
	if _, err := fabrictest.Invoke(r.ctx, r.pair, r.ep(key), spec.CustomRequest{Cluster: cluster, Command: cmd, Fields: fields}); err != nil {
		r.t.Fatalf("invoke 0x%04X/0x%02X: %v", cluster, cmd, err)
	}
}

// refused invokes a command and wants it answered with status, nothing handed
// out (a command the entity cannot take is refused).
func (r *rig) refused(key string, cluster datatype.ClusterID, cmd datatype.CommandID, fields spec.Encodable, status contract.Status) {
	r.t.Helper()
	_, err := fabrictest.Invoke(r.ctx, r.pair, r.ep(key), spec.CustomRequest{Cluster: cluster, Command: cmd, Fields: fields})
	if s := statusOf(err); s != status {
		r.t.Fatalf("invoke 0x%04X/0x%02X: status 0x%02X (%v), want 0x%02X", cluster, cmd, s, err, status)
	}
	r.noMore()
}

func (r *rig) invokeTimed(key string, cluster datatype.ClusterID, cmd datatype.CommandID, fields spec.Encodable) {
	r.t.Helper()
	if _, err := fabrictest.InvokeTimed(r.ctx, r.pair, r.ep(key), spec.CustomRequest{Cluster: cluster, Command: cmd, Fields: fields}); err != nil {
		r.t.Fatalf("invoke 0x%04X/0x%02X: %v", cluster, cmd, err)
	}
}

func (r *rig) write(key string, cluster datatype.ClusterID, attr datatype.AttributeID, v spec.Encodable) {
	r.t.Helper()
	if err := fabrictest.Write(r.ctx, r.pair, client.AttributeAt(r.ep(key), cluster, attr), v); err != nil {
		r.t.Fatalf("write 0x%04X/0x%04X: %v", cluster, attr, err)
	}
}

func (r *rig) verdict(key string) hamapping.Verdict {
	r.t.Helper()
	for _, v := range r.verdct {
		if v.Key == key {
			return v
		}
	}
	r.t.Fatalf("no verdict for %s", key)
	return hamapping.Verdict{}
}

func wantType(t *testing.T, r *rig, key string, typ *device.Type, state contract.EligibilityState) {
	t.Helper()
	v := r.verdict(key)
	if v.State != state || v.DeviceType != typ.ID {
		t.Fatalf("verdict %+v, want %v %s", v, state, typ.Name)
	}
	if got := r.plan.DeviceFor(key).Type(); got.ID != typ.ID {
		t.Fatalf("built %s, want %s", got.Name, typ.Name)
	}
}

func TestLightOnOff(t *testing.T) {
	r := serve(t, light("onoff"))
	wantType(t, r, "light", device.OnOffLightType(testVersion), contract.EligibilityMappable)
	r.apply("light", on(map[string]any{"state": "ON"}))
	if st, _ := onoffdef.StateFrom(r.values("light", onoffdef.ClusterID)); !st.OnOff {
		t.Fatalf("OnOff %+v", st)
	}
	r.invoke("light", onoffdef.ClusterID, onoffdef.CmdOff, nil)
	expect(t, r.command(), "", `{"state":"OFF"}`)
	r.invoke("light", onoffdef.ClusterID, onoffdef.CmdToggle, nil)
	expect(t, r.command(), "", `{"state":"ON"}`)
}

func TestLightDimmable(t *testing.T) {
	r := serve(t, light("brightness"))
	wantType(t, r, "light", device.DimmableLightType(testVersion), contract.EligibilityMappable)
	r.apply("light", on(map[string]any{"state": "ON", "brightness": 128}))
	lc, _ := levelcontroldef.StateFrom(r.values("light", levelcontroldef.ClusterID))
	if lc.CurrentLevel == nil || *lc.CurrentLevel != 127 {
		t.Fatalf("CurrentLevel %v, want 127 (128 of 255 on 1..254)", lc.CurrentLevel)
	}
	r.invoke("light", levelcontroldef.ClusterID, levelcontroldef.CmdMoveToLevel, levelcontroldef.MoveToLevelRequest{Level: 254})
	expect(t, r.command(), "", `{"state":"ON","brightness":255}`)
}

func TestLightBrightnessScale(t *testing.T) {
	e := entity("light", hacatalog.PlatformLight, model.Description{Extra: map[string]any{
		"supported_color_modes": []any{"brightness"}, "brightness_scale": 100,
	}})
	r := serve(t, e)
	r.apply("light", on(map[string]any{"state": "ON", "brightness": 50}))
	lc, _ := levelcontroldef.StateFrom(r.values("light", levelcontroldef.ClusterID))
	if lc.CurrentLevel == nil || *lc.CurrentLevel != 127 {
		t.Fatalf("CurrentLevel %v, want 127 (50 of 100)", lc.CurrentLevel)
	}
	r.invoke("light", levelcontroldef.ClusterID, levelcontroldef.CmdMoveToLevel, levelcontroldef.MoveToLevelRequest{Level: 254})
	expect(t, r.command(), "", `{"state":"ON","brightness":100}`)
}

func TestLightColorTemperature(t *testing.T) {
	for _, kelvin := range []bool{false, true} {
		t.Run(fmt.Sprint("kelvin=", kelvin), func(t *testing.T) {
			e := entity("light", hacatalog.PlatformLight, model.Description{Extra: map[string]any{
				"supported_color_modes": []string{"color_temp"}, "color_temp_kelvin": kelvin,
				"min_kelvin": 2000, "max_kelvin": 6500,
			}})
			r := serve(t, e)
			wantType(t, r, "light", device.ColorTemperatureLightType(testVersion), contract.EligibilityMappable)
			temp, back := 250, `{"state":"ON","color_temp":370}`
			if kelvin {
				temp, back = 4000, `{"state":"ON","color_temp":2703}`
			}
			r.apply("light", on(map[string]any{"state": "ON", "color_temp": temp}))
			cc, _ := colorcontroldef.StateFrom(r.values("light", colorcontroldef.ClusterID))
			if cc.ColorTemperatureMireds != 250 {
				t.Fatalf("ColorTemperatureMireds %d, want 250", cc.ColorTemperatureMireds)
			}
			if cc.ColorTempPhysicalMinMireds != 154 || cc.ColorTempPhysicalMaxMireds != 500 {
				t.Fatalf("physical range %d..%d, want 154..500 (6500 K..2000 K)", cc.ColorTempPhysicalMinMireds, cc.ColorTempPhysicalMaxMireds)
			}
			r.invoke("light", colorcontroldef.ClusterID, colorcontroldef.CmdMoveToColorTemperature,
				colorcontroldef.MoveToColorTemperatureRequest{ColorTemperatureMireds: 370})
			expect(t, r.command(), "", back)
		})
	}
}

func TestLightExtendedColor(t *testing.T) {
	r := serve(t, light("color_temp", "hs", "xy"))
	wantType(t, r, "light", device.ExtendedColorLightType(testVersion), contract.EligibilityMappable)
	r.apply("light", on(map[string]any{
		"state": "ON", "color_mode": "hs",
		"color": map[string]any{"h": 180.0, "s": 50.0, "x": 0.3, "y": 0.3},
	}))
	cc, _ := colorcontroldef.StateFrom(r.values("light", colorcontroldef.ClusterID))
	if cc.CurrentHue != 127 || cc.CurrentSaturation != 127 || cc.CurrentX != 19661 || cc.CurrentY != 19661 ||
		cc.ColorMode != colorcontroldef.ColorModeCurrentHueAndCurrentSaturation {
		t.Fatalf("colour %+v", cc)
	}
	r.invoke("light", colorcontroldef.ClusterID, colorcontroldef.CmdMoveToHueAndSaturation,
		colorcontroldef.MoveToHueAndSaturationRequest{Hue: 127, Saturation: 254})
	expect(t, r.command(), "", `{"state":"ON","color":{"h":180,"s":100}}`)
	r.noMore()
	r.invoke("light", colorcontroldef.ClusterID, colorcontroldef.CmdMoveToColor,
		colorcontroldef.MoveToColorRequest{ColorX: 32768, ColorY: 21845})
	expect(t, r.command(), "", `{"state":"ON","color":{"x":0.5,"y":0.3333}}`)
	r.noMore()
}

func TestLightHSWithoutXY(t *testing.T) {
	r := serve(t, light("hs"))
	r.apply("light", on(map[string]any{"state": "ON"})) // a light that is off ignores colour commands (ExecuteIfOff unset)
	r.invoke("light", colorcontroldef.ClusterID, colorcontroldef.CmdMoveToColor,
		colorcontroldef.MoveToColorRequest{ColorX: 19661, ColorY: 19661})
	h, s := colorcontroldef.XYToHSV(19661.0/65536, 19661.0/65536)
	expect(t, r.command(), "", fmt.Sprintf(`{"state":"ON","color":{"h":%v,"s":%v}}`,
		math.Round(h*10)/10, math.Round(s*1000)/10))
}

func TestLightRGB(t *testing.T) {
	r := serve(t, light("rgb"))
	wantType(t, r, "light", device.ExtendedColorLightType(testVersion), contract.EligibilityPartial)
	if v := r.verdict("light"); v.Reason == "" {
		t.Fatal("partial without a reason")
	}
	r.apply("light", on(map[string]any{"state": "ON"}))
	r.invoke("light", colorcontroldef.ClusterID, colorcontroldef.CmdMoveToColor,
		colorcontroldef.MoveToColorRequest{ColorX: 45875, ColorY: 19661})
	red, green, blue := colorcontroldef.XYToRGB(45875.0/65536, 19661.0/65536)
	expect(t, r.command(), "", fmt.Sprintf(`{"state":"ON","color":{"r":%v,"g":%v,"b":%v}}`,
		math.Round(red*255), math.Round(green*255), math.Round(blue*255)))
}

// TestLightRGBColorTemperature: a colour temperature to an RGB light goes out
// as color_temp, which Home Assistant's light.turn_on emulates on a light
// without color_temp (core light/helper.py:253-276 at 2026.12.2), as
// home-assistant-matter-hub sends it.
func TestLightRGBColorTemperature(t *testing.T) {
	for _, c := range []struct {
		modes  []string
		kelvin bool
		back   string
	}{
		{[]string{"rgb"}, false, `{"state":"ON","color_temp":370}`},
		{[]string{"rgb"}, true, `{"state":"ON","color_temp":2703}`},
		{[]string{"rgbww"}, false, `{"state":"ON","color_temp":370}`},
		{[]string{"color_temp", "rgb"}, false, `{"state":"ON","color_temp":370}`},
	} {
		t.Run(fmt.Sprint(c.modes, " kelvin=", c.kelvin), func(t *testing.T) {
			r := serve(t, entity("light", hacatalog.PlatformLight, model.Description{Extra: map[string]any{
				"supported_color_modes": c.modes, "color_temp_kelvin": c.kelvin,
			}}))
			if v := r.verdict("light"); v.Row != "light/rgb" {
				t.Fatalf("row %s, want light/rgb", v.Row)
			}
			r.apply("light", on(map[string]any{"state": "ON", "color_mode": c.modes[len(c.modes)-1], "color": map[string]any{"x": 0.3, "y": 0.3}}))
			r.invoke("light", colorcontroldef.ClusterID, colorcontroldef.CmdMoveToColorTemperature,
				colorcontroldef.MoveToColorTemperatureRequest{ColorTemperatureMireds: 370})
			expect(t, r.command(), "", c.back)
			r.noMore()
		})
	}
}

// TestLightRGBReadsColorTemperature: a [color_temp, rgb] light lands on the rgb
// row and serves its colour temperature. Home Assistant states the limits of a
// light with color_temp.
func TestLightRGBReadsColorTemperature(t *testing.T) {
	r := serve(t, entity("light", hacatalog.PlatformLight, model.Description{Extra: map[string]any{
		"supported_color_modes": []string{"color_temp", "rgb"}, "min_mireds": 153, "max_mireds": 500,
	}}))
	r.apply("light", on(map[string]any{"state": "ON", "color_mode": "rgb", "color": map[string]any{"x": 0.3, "y": 0.3}}))
	r.apply("light", on(map[string]any{"state": "ON", "color_mode": "color_temp", "color_temp": 300}))
	cc, _ := colorcontroldef.StateFrom(r.values("light", colorcontroldef.ClusterID))
	if cc.ColorMode != colorcontroldef.ColorModeColorTemperatureMireds ||
		cc.EnhancedColorMode != colorcontroldef.EnhancedColorModeColorTemperatureMireds || cc.ColorTemperatureMireds != 300 {
		t.Fatalf("ColorMode %v, EnhancedColorMode %v, mireds %d (%d..%d); want colour temperature, 300",
			cc.ColorMode, cc.EnhancedColorMode, cc.ColorTemperatureMireds, cc.ColorTempPhysicalMinMireds, cc.ColorTempPhysicalMaxMireds)
	}
}

func sensor(key, class, unit string) model.Entity {
	return entity(key, hacatalog.PlatformSensor, model.Description{
		Name: model.L(key), DeviceClass: model.DeviceClass(class), Unit: model.Unit(unit),
		StateClass: hacatalog.StateClass("measurement"),
	})
}

func value(v any) model.State { return model.State{Value: v, Available: true} }

func TestSensorTemperature(t *testing.T) {
	r := serve(t, sensor("t", "temperature", "°F"))
	wantType(t, r, "t", device.TemperatureSensorType(testVersion), contract.EligibilityMappable)
	r.apply("t", value(68.0))
	st, _ := temperaturedef.StateFrom(r.values("t", temperaturedef.ClusterID))
	if st.MeasuredValue == nil || *st.MeasuredValue != 2000 {
		t.Fatalf("MeasuredValue %v, want 2000 (68 °F)", st.MeasuredValue)
	}
	r.apply("t", value("unknown"))
	if st, _ := temperaturedef.StateFrom(r.values("t", temperaturedef.ClusterID)); st.MeasuredValue != nil {
		t.Fatalf("MeasuredValue %v after unknown, want null", *st.MeasuredValue)
	}
}

func TestSensorHumidity(t *testing.T) {
	r := serve(t, sensor("h", "humidity", "%"))
	wantType(t, r, "h", device.HumiditySensorType(testVersion), contract.EligibilityMappable)
	r.apply("h", value("45.5"))
	st, _ := humiditydef.StateFrom(r.values("h", humiditydef.ClusterID))
	if st.MeasuredValue == nil || *st.MeasuredValue != 4550 {
		t.Fatalf("MeasuredValue %v, want 4550", st.MeasuredValue)
	}
}

func TestSensorPressure(t *testing.T) {
	r := serve(t, sensor("p", "atmospheric_pressure", "kPa"))
	wantType(t, r, "p", device.PressureSensorType(testVersion), contract.EligibilityMappable)
	r.apply("p", value(101.3))
	st, _ := pressuredef.StateFrom(r.values("p", pressuredef.ClusterID))
	if st.MeasuredValue == nil || *st.MeasuredValue != 1013 {
		t.Fatalf("MeasuredValue %v, want 1013", st.MeasuredValue)
	}
}

// TestSensorPressureUnits: every pressure unit of the catalog (go-ha-catalog
// data/sensor.json:579-592 at v0.6.3) is served as MeasuredValue in 0.1 kPa (=
// 1 hPa; matter.js pressure-measurement.resource.ts:24-27 at 862ad75f) by Home
// Assistant's own factors: Pa per unit, the inverse of PressureConverter's
// _UNIT_CONVERSION (core homeassistant/util/unit_conversion.py:40,44,82-84,
// 586-603 at 2026.12.2). One hPa of slack for the rows' rounded constants.
func TestSensorPressureUnits(t *testing.T) {
	const (
		standardGravity = 9.80665 // _STANDARD_GRAVITY
		mercuryDensity  = 13.5951 // _MERCURY_DENSITY
		inH2OToPa       = 249.0889083333348
	)
	paPer := map[string]float64{
		"atm":   101325,
		"bar":   100000,
		"cbar":  1000,
		"hPa":   100,
		"inHg":  0.0254 * 1000 * standardGravity * mercuryDensity,
		"inH₂O": inH2OToPa,
		"kPa":   1000,
		"mbar":  100,
		"mmHg":  0.001 * 1000 * standardGravity * mercuryDensity,
		"mPa":   1.0 / 1000,
		"Pa":    1,
		"psi":   6894.757,
	}
	reading := map[string]float64{
		"atm": 1, "bar": 1.5, "cbar": 150, "hPa": 1013, "inHg": 29.92, "inH₂O": 100,
		"kPa": 101.3, "mbar": 1013, "mmHg": 760, "mPa": 1e8, "Pa": 101325, "psi": 14.7,
	}
	entities := make([]model.Entity, 0, len(paPer))
	for unit := range paPer {
		entities = append(entities, sensor(unit, "pressure", unit))
	}
	r := serve(t, entities...)
	for unit, pa := range paPer {
		x := reading[unit]
		r.apply(unit, value(x))
		want := math.Round(x * pa / 100)
		st, _ := pressuredef.StateFrom(r.values(unit, pressuredef.ClusterID))
		if st.MeasuredValue == nil {
			t.Errorf("%v %s: MeasuredValue null, want %v hPa", x, unit, want)
		} else if math.Abs(float64(*st.MeasuredValue)-want) > 1 {
			t.Errorf("%v %s: MeasuredValue %d, want %v hPa", x, unit, *st.MeasuredValue, want)
		}
	}
}

func TestSensorIlluminance(t *testing.T) {
	r := serve(t, sensor("l", "illuminance", "lx"))
	wantType(t, r, "l", device.LightSensorType(testVersion), contract.EligibilityMappable)
	for lux, want := range map[float64]uint16{1000: 30001, 1: 1, 0: 0} {
		r.apply("l", value(lux))
		st, _ := illuminancedef.StateFrom(r.values("l", illuminancedef.ClusterID))
		if st.MeasuredValue == nil || *st.MeasuredValue != want {
			t.Fatalf("%v lx: MeasuredValue %v, want %d", lux, st.MeasuredValue, want)
		}
	}
}

func TestSensorElectrical(t *testing.T) {
	r := serve(t, sensor("w", "power", "kW"), sensor("v", "voltage", "V"), sensor("a", "current", "mA"),
		sensor("e", "energy", "kWh"))
	for _, k := range []string{"w", "v", "a", "e"} {
		wantType(t, r, k, device.ElectricalSensorType(testVersion), contract.EligibilityMappable)
	}
	r.apply("w", value(-0.6))
	r.apply("v", value(230.1))
	r.apply("a", value(1500))
	r.apply("e", value(1.25))
	if st, _ := epmdef.StateFrom(r.values("w", epmdef.ClusterID)); st.ActivePower == nil || *st.ActivePower != -600000 {
		t.Fatalf("ActivePower %v, want -600000", st.ActivePower)
	}
	if st, _ := epmdef.StateFrom(r.values("v", epmdef.ClusterID)); st.Voltage == nil || *st.Voltage != 230100 {
		t.Fatalf("Voltage %v, want 230100", st.Voltage)
	}
	if st, _ := epmdef.StateFrom(r.values("a", epmdef.ClusterID)); st.ActiveCurrent == nil || *st.ActiveCurrent != 1500 {
		t.Fatalf("ActiveCurrent %v, want 1500", st.ActiveCurrent)
	}
	st, _ := eemdef.StateFrom(r.values("e", eemdef.ClusterID))
	if st.CumulativeEnergyImported == nil || st.CumulativeEnergyImported.Energy != 1250000 {
		t.Fatalf("CumulativeEnergyImported %+v, want 1250000 mWh", st.CumulativeEnergyImported)
	}
}

func TestSensorBatteryRidesOnPrimary(t *testing.T) {
	r := serve(t, sensor("bat", "battery", "%"), sensor("t", "temperature", "°C"))
	if len(r.devs) != 1 {
		t.Fatalf("%d devices, want one: the battery rides on the temperature sensor", len(r.devs))
	}
	if r.plan.DeviceFor("bat") != r.plan.DeviceFor("t") {
		t.Fatal("the battery is not on the primary's device")
	}
	if v := r.verdict("bat"); v.State != contract.EligibilityPartial || v.DeviceType != device.TemperatureSensorID {
		t.Fatalf("battery verdict %+v", v)
	}
	r.apply("t", value(21.0))
	r.apply("bat", value(80))
	ps, _ := powersourcedef.StateFrom(r.values("t", powersourcedef.ClusterID))
	if ps.BatPercentRemaining == nil || *ps.BatPercentRemaining != 160 {
		t.Fatalf("BatPercentRemaining %v, want 160", ps.BatPercentRemaining)
	}
	// The rider's availability leaves the primary's reachability alone.
	r.apply("bat", model.State{})
	if !r.reachable("t") {
		t.Fatal("unreachable after the battery's state")
	}
}

func TestSensorBatteryAlone(t *testing.T) {
	r := serve(t, sensor("bat", "battery", "%"))
	wantType(t, r, "bat", device.PowerSourceType(testVersion), contract.EligibilityPartial)
	r.apply("bat", value(50))
	ps, _ := powersourcedef.StateFrom(r.values("bat", powersourcedef.ClusterID))
	if ps.BatPercentRemaining == nil || *ps.BatPercentRemaining != 100 {
		t.Fatalf("BatPercentRemaining %v, want 100", ps.BatPercentRemaining)
	}
}

func binary(key, class string) model.Entity {
	return entity(key, hacatalog.PlatformBinarySensor, model.Description{DeviceClass: model.DeviceClass(class)})
}

func TestBinarySensors(t *testing.T) {
	r := serve(t, binary("door", "door"), binary("motion", "motion"), binary("leak", "moisture"),
		binary("smoke", "smoke"), binary("co", "carbon_monoxide"), binary("plain", ""))
	wantType(t, r, "door", device.ContactSensorType(testVersion), contract.EligibilityMappable)
	wantType(t, r, "motion", device.OccupancySensorType(testVersion), contract.EligibilityMappable)
	wantType(t, r, "leak", device.WaterLeakDetectorType(testVersion), contract.EligibilityMappable)
	wantType(t, r, "smoke", device.SmokeCoAlarmType(testVersion), contract.EligibilityMappable)
	wantType(t, r, "co", device.SmokeCoAlarmType(testVersion), contract.EligibilityMappable)
	wantType(t, r, "plain", device.ContactSensorType(testVersion), contract.EligibilityMappable)
	for _, k := range []string{"door", "motion", "leak", "smoke", "co", "plain"} {
		r.apply(k, value(true))
	}
	if st, _ := booleanstatedef.StateFrom(r.values("door", booleanstatedef.ClusterID)); st.StateValue {
		t.Fatal("door open: StateValue true, want false (no contact)")
	}
	r.apply("door", value("OFF"))
	if st, _ := booleanstatedef.StateFrom(r.values("door", booleanstatedef.ClusterID)); !st.StateValue {
		t.Fatal("door closed: StateValue false, want true (contact)")
	}
	if st, _ := occupancydef.StateFrom(r.values("motion", occupancydef.ClusterID)); st.Occupancy != occupancydef.OccupancyOccupied {
		t.Fatalf("Occupancy %v", st.Occupancy)
	}
	if st, _ := booleanstatedef.StateFrom(r.values("leak", booleanstatedef.ClusterID)); !st.StateValue {
		t.Fatal("leak: StateValue false")
	}
	if st, _ := smokecoalarmdef.StateFrom(r.values("smoke", smokecoalarmdef.ClusterID)); st.SmokeState != smokecoalarmdef.AlarmStateCritical ||
		st.ExpressedState != smokecoalarmdef.ExpressedStateSmokeAlarm {
		t.Fatalf("smoke %+v", st)
	}
	if st, _ := smokecoalarmdef.StateFrom(r.values("co", smokecoalarmdef.ClusterID)); st.CoState != smokecoalarmdef.AlarmStateCritical ||
		st.ExpressedState != smokecoalarmdef.ExpressedStateCoAlarm {
		t.Fatalf("co %+v", st)
	}
	if st, _ := booleanstatedef.StateFrom(r.values("plain", booleanstatedef.ClusterID)); st.StateValue {
		t.Fatal("generic on: StateValue true, want false (as opening)")
	}
}

func TestCover(t *testing.T) {
	e := entity("cover", hacatalog.PlatformCover, model.Description{
		DeviceClass: "shutter",
		Extra:       map[string]any{"supported_features": 15}, // OPEN|CLOSE|SET_POSITION|STOP
	})
	r := serve(t, e)
	wantType(t, r, "cover", device.WindowCoveringType(testVersion), contract.EligibilityMappable)
	r.apply("cover", on(map[string]any{"state": "open", "current_position": 30}))
	st, _ := windowcoveringdef.StateFrom(r.values("cover", windowcoveringdef.ClusterID))
	if st.CurrentPositionLiftPercent100ths == nil || *st.CurrentPositionLiftPercent100ths != 7000 {
		t.Fatalf("CurrentPositionLiftPercent100ths %v, want 7000 (30 %% open)", st.CurrentPositionLiftPercent100ths)
	}
	if st.Type != windowcoveringdef.TypeShutter {
		t.Fatalf("Type %v, want Shutter", st.Type)
	}
	r.invoke("cover", windowcoveringdef.ClusterID, windowcoveringdef.CmdUpOrOpen, nil)
	expect(t, r.command(), "", "OPEN")
	r.invoke("cover", windowcoveringdef.ClusterID, windowcoveringdef.CmdStopMotion, nil)
	expect(t, r.command(), "", "STOP")
	r.invoke("cover", windowcoveringdef.ClusterID, windowcoveringdef.CmdGoToLiftPercentage,
		windowcoveringdef.GoToLiftPercentageRequest{LiftPercent100thsValue: 2500})
	expect(t, r.command(), "set_position", "75")
	r.noMore()
}

// TestCoverOpenCloseOnly: a cover without SET_POSITION and STOP opens on a
// GoToLiftPercentage of 0 and closes on one of 10000 (a position between is
// refused, TestCoverGoToLiftWithoutSetPosition), and it refuses StopMotion with
// INVALID_COMMAND: Home Assistant refuses set_cover_position and stop_cover for
// it (rows/cover.yaml cites), and a command the entity cannot take is refused.
func TestCoverOpenCloseOnly(t *testing.T) {
	e := entity("cover", hacatalog.PlatformCover, model.Description{
		DeviceClass: "shutter",
		Extra:       map[string]any{"supported_features": 3}, // OPEN|CLOSE
	})
	r := serve(t, e)
	wantType(t, r, "cover", device.WindowCoveringType(testVersion), contract.EligibilityMappable)
	r.invoke("cover", windowcoveringdef.ClusterID, windowcoveringdef.CmdGoToLiftPercentage,
		windowcoveringdef.GoToLiftPercentageRequest{LiftPercent100thsValue: 0})
	expect(t, r.command(), "", "OPEN")
	r.invoke("cover", windowcoveringdef.ClusterID, windowcoveringdef.CmdGoToLiftPercentage,
		windowcoveringdef.GoToLiftPercentageRequest{LiftPercent100thsValue: 10000})
	expect(t, r.command(), "", "CLOSE")
	r.refused("cover", windowcoveringdef.ClusterID, windowcoveringdef.CmdStopMotion, nil, contract.StatusInvalidCommand)
	r.invoke("cover", windowcoveringdef.ClusterID, windowcoveringdef.CmdUpOrOpen, nil)
	expect(t, r.command(), "", "OPEN")
	r.invoke("cover", windowcoveringdef.ClusterID, windowcoveringdef.CmdDownOrClose, nil)
	expect(t, r.command(), "", "CLOSE")
	r.noMore()
}

// TestCoverPositionNoStop: SET_POSITION without STOP keeps set_position and
// refuses StopMotion.
func TestCoverPositionNoStop(t *testing.T) {
	e := entity("cover", hacatalog.PlatformCover, model.Description{
		DeviceClass: "shutter",
		Extra:       map[string]any{"supported_features": 7}, // OPEN|CLOSE|SET_POSITION
	})
	r := serve(t, e)
	r.invoke("cover", windowcoveringdef.ClusterID, windowcoveringdef.CmdGoToLiftPercentage,
		windowcoveringdef.GoToLiftPercentageRequest{LiftPercent100thsValue: 2500})
	expect(t, r.command(), "set_position", "75")
	r.refused("cover", windowcoveringdef.ClusterID, windowcoveringdef.CmdStopMotion, nil, contract.StatusInvalidCommand)
}

func TestClimate(t *testing.T) {
	e := entity("hvac", hacatalog.PlatformClimate, model.Description{Extra: map[string]any{
		"modes": []string{"off", "heat", "cool", "heat_cool"}, "min_temp": 7, "max_temp": 30,
	}})
	r := serve(t, e)
	wantType(t, r, "hvac", device.ThermostatType(testVersion), contract.EligibilityMappable)
	r.apply("hvac", on(map[string]any{"state": "heat", "current_temperature": 21.5, "temperature": 22}))
	st, _ := thermostatdef.StateFrom(r.values("hvac", thermostatdef.ClusterID))
	if st.LocalTemperature == nil || *st.LocalTemperature != 2150 || st.OccupiedHeatingSetpoint != 2200 ||
		st.SystemMode != thermostatdef.SystemModeHeat {
		t.Fatalf("thermostat %v %d %v", st.LocalTemperature, st.OccupiedHeatingSetpoint, st.SystemMode)
	}
	if st.AbsMinHeatSetpointLimit != 700 || st.AbsMaxCoolSetpointLimit != 3000 {
		t.Fatalf("limits %d %d", st.AbsMinHeatSetpointLimit, st.AbsMaxCoolSetpointLimit)
	}
	r.write("hvac", thermostatdef.ClusterID, thermostatdef.AttrOccupiedHeatingSetpoint, spec.Int16(2350))
	expect(t, r.command(), "temperature", "23.5")
	r.write("hvac", thermostatdef.ClusterID, thermostatdef.AttrSystemMode, spec.Uint8(uint8(thermostatdef.SystemModeCool)))
	expect(t, r.command(), "mode", "cool")
	r.noMore()
}

func TestClimateWithoutHeatingOrCooling(t *testing.T) {
	_, v := mapped(t, testDevice, []model.Entity{entity("fan_only", hacatalog.PlatformClimate,
		model.Description{Extra: map[string]any{"modes": []string{"off", "fan_only"}}})})
	if v[0].State != contract.EligibilityUnmappable || v[0].Reason == "" {
		t.Fatalf("verdict %+v", v[0])
	}
}

// TestLock: the row is the DoorLock server's actuator (ports: row). LockState
// is the entity's state through the row port — null until known, NotFullyLocked
// for jammed — and a command changes it only once Home Assistant says so; the
// server runs the commands and asks the row to lock or unlock, and
// UnlockWithTimeout relocks through the row when the timeout is up.
func TestLock(t *testing.T) {
	r := serve(t, entity("lock", hacatalog.PlatformLock, model.Description{}))
	wantType(t, r, "lock", device.DoorLockType(testVersion), contract.EligibilityMappable)
	r.wantLockState("lock", nil)
	r.apply("lock", value("LOCKED"))
	r.wantLockState("lock", new(doorlockdef.LockStateLocked))
	r.apply("lock", value("JAMMED"))
	r.wantLockState("lock", new(doorlockdef.LockStateNotFullyLocked))
	r.apply("lock", value("LOCKED"))

	r.invokeTimed("lock", doorlockdef.ClusterID, doorlockdef.CmdUnlockDoor, doorlockdef.UnlockDoorRequest{})
	expect(t, r.command(), "", "UNLOCK")
	// Home Assistant's state is the truth: still locked until it says otherwise.
	r.wantLockState("lock", new(doorlockdef.LockStateLocked))
	r.apply("lock", value("UNLOCKED"))
	r.wantLockState("lock", new(doorlockdef.LockStateUnlocked))
	r.invokeTimed("lock", doorlockdef.ClusterID, doorlockdef.CmdLockDoor, doorlockdef.LockDoorRequest{})
	expect(t, r.command(), "", "LOCK")
	r.apply("lock", value("LOCKED"))

	// UnlockWithTimeout: the unlock now; the relock through the row when
	// the timeout is up (the site's fake clock, which the rig's wait
	// advances) — once the lock is unlocked, as matter.js's
	// (DoorLockServer.ts:971 at 862ad75f: a relock of a locked lock is
	// skipped).
	r.invokeTimed("lock", doorlockdef.ClusterID, doorlockdef.CmdUnlockWithTimeout, doorlockdef.UnlockWithTimeoutRequest{Timeout: 1})
	expect(t, r.command(), "", "UNLOCK")
	r.apply("lock", value("UNLOCKED"))
	expect(t, r.command(), "", "LOCK")
	r.noMore()
}

// wantLockState reads LockState through the controller and compares.
func (r *rig) wantLockState(key string, want *doorlockdef.LockStateEnum) {
	r.t.Helper()
	st, _ := doorlockdef.StateFrom(r.values(key, doorlockdef.ClusterID))
	switch {
	case want == nil && st.LockState != nil:
		r.t.Fatalf("LockState %v, want null", *st.LockState)
	case want != nil && (st.LockState == nil || *st.LockState != *want):
		r.t.Fatalf("LockState %v, want %v", st.LockState, *want)
	}
}

// TestLockStateNotKnown: a state that is no lock state — unknown and the
// transitions locking, unlocking, opening (core lock/const.py:27-36 at
// 2026.12.2) — makes LockState null, not the last state: the row port's
// IsLocked is observed false (go-fabric cluster/lock/doorlock_server.go:714-735
// @v0.52.0).
func TestLockStateNotKnown(t *testing.T) {
	r := serve(t, entity("lock", hacatalog.PlatformLock, model.Description{}))
	for _, s := range []string{"unknown", "locking", "unlocking", "opening"} {
		r.apply("lock", value("locked"))
		r.wantLockState("lock", new(doorlockdef.LockStateLocked))
		r.apply("lock", value(s))
		r.wantLockState("lock", nil)
	}
	// So does a value Home Assistant's lock has no name for, or none; a state
	// that does not carry the value leaves it.
	for _, v := range []any{"", "none", nil, 1, "secured", "unavailable"} {
		r.apply("lock", value("locked"))
		for _, p := range r.plan.Apply(r.ctx, "lock", value(v)) {
			if patch, ok := p.Value.(doorlockdef.Patch); ok && (patch.LockState == nil || !patch.LockState.Null) {
				t.Errorf("%v: the patch does not state LockState null", v)
			}
		}
		r.wantLockState("lock", nil)
	}
	r.apply("lock", value("locked"))
	r.apply("lock", on(map[string]any{"other": 1}))
	r.wantLockState("lock", new(doorlockdef.LockStateLocked))
	r.apply("lock", value("unlocked"))
	r.wantLockState("lock", new(doorlockdef.LockStateUnlocked))
	r.noMore()
}

func TestLockOpenIsPartial(t *testing.T) {
	_, v := mapped(t, testDevice, []model.Entity{entity("lock", hacatalog.PlatformLock,
		model.Description{Extra: map[string]any{"supported_features": 1}})})
	if v[0].State != contract.EligibilityPartial {
		t.Fatalf("verdict %+v", v[0])
	}
}

// TestFanModeBands: a running fan's FanMode follows its percentage in
// the row's three bands, 1-33 Low, 34-66 Medium, 67-100 High, every
// percentage once.
func TestFanModeBands(t *testing.T) {
	e := entity("fan", hacatalog.PlatformFan, model.Description{Extra: map[string]any{
		"supported_features": []string{"SET_SPEED"},
	}})
	r := serve(t, e)
	for pct := 1; pct <= 100; pct++ {
		want := fancontroldef.FanModeHigh
		switch {
		case pct <= 33:
			want = fancontroldef.FanModeLow
		case pct <= 66:
			want = fancontroldef.FanModeMedium
		}
		r.apply("fan", on(map[string]any{"state": "on", "percentage": pct}))
		st, _ := fancontroldef.StateFrom(r.values("fan", fancontroldef.ClusterID))
		if st.FanMode != want || st.PercentCurrent != uint8(pct) {
			t.Fatalf("percentage %d: FanMode %v, PercentCurrent %d; want %v, %d", pct, st.FanMode, st.PercentCurrent, want, pct)
		}
	}
	r.noMore()
}

func TestFan(t *testing.T) {
	e := entity("fan", hacatalog.PlatformFan, model.Description{Extra: map[string]any{
		"supported_features": []string{"SET_SPEED", "OSCILLATE", "DIRECTION", "PRESET_MODE"},
		"preset_modes":       []string{"low", "medium", "high", "auto"},
	}})
	r := serve(t, e)
	wantType(t, r, "fan", device.FanType(testVersion), contract.EligibilityPartial)
	r.apply("fan", on(map[string]any{"state": "on", "percentage": 50, "oscillating": true, "direction": "reverse"}))
	st, _ := fancontroldef.StateFrom(r.values("fan", fancontroldef.ClusterID))
	if st.PercentCurrent != 50 || st.RockSetting != fancontroldef.RockRockLeftRight ||
		st.AirflowDirection != fancontroldef.AirflowDirectionReverse {
		t.Fatalf("fan %+v", st)
	}
	r.write("fan", fancontroldef.ClusterID, fancontroldef.AttrPercentSetting, spec.Uint8(75))
	expect(t, r.command(), "percentage", "75")
	r.write("fan", fancontroldef.ClusterID, fancontroldef.AttrFanMode, spec.Uint8(uint8(fancontroldef.FanModeOff)))
	expect(t, r.command(), "", "OFF")
	r.write("fan", fancontroldef.ClusterID, fancontroldef.AttrFanMode, spec.Uint8(uint8(fancontroldef.FanModeHigh)))
	expect(t, r.command(), "preset_mode", "high")
	r.write("fan", fancontroldef.ClusterID, fancontroldef.AttrRockSetting, spec.Uint8(0))
	expect(t, r.command(), "oscillation", "oscillate_off")
	r.write("fan", fancontroldef.ClusterID, fancontroldef.AttrAirflowDirection, spec.Uint8(uint8(fancontroldef.AirflowDirectionForward)))
	expect(t, r.command(), "direction", "forward")
	// The preset auto sets PercentSetting null; off, a later line, sets 0.
	r.apply("fan", on(map[string]any{"state": "on", "percentage": 50, "preset_mode": "auto"}))
	st, _ = fancontroldef.StateFrom(r.values("fan", fancontroldef.ClusterID))
	if st.FanMode != fancontroldef.FanModeAuto || st.PercentSetting != nil || st.PercentCurrent != 50 {
		t.Fatalf("preset auto %v %v %d", st.FanMode, st.PercentSetting, st.PercentCurrent)
	}
	r.apply("fan", on(map[string]any{"state": "off", "percentage": 50, "preset_mode": "auto"}))
	st, _ = fancontroldef.StateFrom(r.values("fan", fancontroldef.ClusterID))
	if st.FanMode != fancontroldef.FanModeOff || st.PercentSetting == nil || *st.PercentSetting != 0 {
		t.Fatalf("off under preset auto %v %v", st.FanMode, st.PercentSetting)
	}
	r.noMore()
}

func TestUnmappablePlatforms(t *testing.T) {
	for _, p := range []hacatalog.Platform{
		hacatalog.PlatformNumber, hacatalog.PlatformSelect, hacatalog.PlatformText,
	} {
		_, v := mapped(t, testDevice, []model.Entity{entity("x", p, model.Description{})})
		if v[0].State != contract.EligibilityUnmappable || v[0].Reason == "" {
			t.Errorf("%s: verdict %+v", p, v[0])
		}
	}
}

// TestFanModeEveryValueAnswered: every FanMode the fan row's FanModeSequence
// declares, for every combination of SET_SPEED and preset_modes, is a command
// or a refusal — never a silent success. Low, Medium and High go to a preset of
// the same name where there is one (core fan/entity.py:126-136 at 2026.12.2
// refuses another), else with SET_SPEED to the percentage 33, 66 or 100
// (connectedhomeip
// src/app/clusters/fan-control-server/FanControlCluster.cpp:84-110 @6170af84).
func TestFanModeEveryValueAnswered(t *testing.T) {
	type want struct{ method, payload string } // method "!": refused
	refused := want{"!", ""}
	for _, c := range []struct {
		name     string
		features []string
		presets  []string
		modes    map[fancontroldef.FanModeEnum]want
	}{
		{"speed", []string{"SET_SPEED"}, nil, map[fancontroldef.FanModeEnum]want{
			fancontroldef.FanModeLow: {"percentage", "33"}, fancontroldef.FanModeMedium: {"percentage", "66"}, fancontroldef.FanModeHigh: {"percentage", "100"},
		}},
		{"speed, presets auto sleep", []string{"SET_SPEED", "PRESET_MODE"}, []string{"auto", "sleep"}, map[fancontroldef.FanModeEnum]want{
			fancontroldef.FanModeLow: {"percentage", "33"}, fancontroldef.FanModeMedium: {"percentage", "66"}, fancontroldef.FanModeHigh: {"percentage", "100"},
			fancontroldef.FanModeAuto: {"preset_mode", "auto"},
		}},
		{"speed, presets low medium high", []string{"SET_SPEED", "PRESET_MODE"}, []string{"low", "medium", "high"}, map[fancontroldef.FanModeEnum]want{
			fancontroldef.FanModeLow: {"preset_mode", "low"}, fancontroldef.FanModeMedium: {"preset_mode", "medium"}, fancontroldef.FanModeHigh: {"preset_mode", "high"},
		}},
		{"on/off", nil, nil, map[fancontroldef.FanModeEnum]want{ // OffHigh
			fancontroldef.FanModeHigh: {"", "ON"},
		}},
		{"presets auto sleep", []string{"PRESET_MODE"}, []string{"auto", "sleep"}, map[fancontroldef.FanModeEnum]want{ // OffHighAuto
			fancontroldef.FanModeHigh: {"", "ON"}, fancontroldef.FanModeAuto: {"preset_mode", "auto"},
		}},
		{"preset low only", []string{"PRESET_MODE"}, []string{"low"}, map[fancontroldef.FanModeEnum]want{
			fancontroldef.FanModeLow: {"preset_mode", "low"}, fancontroldef.FanModeMedium: refused, fancontroldef.FanModeHigh: refused,
		}},
		{"presets low medium high", []string{"PRESET_MODE"}, []string{"low", "medium", "high"}, map[fancontroldef.FanModeEnum]want{
			fancontroldef.FanModeLow: {"preset_mode", "low"}, fancontroldef.FanModeMedium: {"preset_mode", "medium"}, fancontroldef.FanModeHigh: {"preset_mode", "high"},
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			x := map[string]any{"supported_features": c.features}
			if c.presets != nil {
				x["preset_modes"] = c.presets
			}
			r := serve(t, entity("fan", hacatalog.PlatformFan, model.Description{Extra: x}))
			st, _ := fancontroldef.StateFrom(r.values("fan", fancontroldef.ClusterID))
			three := []fancontroldef.FanModeEnum{fancontroldef.FanModeOff, fancontroldef.FanModeLow, fancontroldef.FanModeMedium, fancontroldef.FanModeHigh}
			one := []fancontroldef.FanModeEnum{fancontroldef.FanModeOff, fancontroldef.FanModeHigh}
			var seq []fancontroldef.FanModeEnum
			switch st.FanModeSequence {
			case fancontroldef.FanModeSequenceOffLowMedHigh:
				seq = three
			case fancontroldef.FanModeSequenceOffLowMedHighAuto:
				seq = slices.Concat(three, []fancontroldef.FanModeEnum{fancontroldef.FanModeAuto})
			case fancontroldef.FanModeSequenceOffHigh:
				seq = one
			case fancontroldef.FanModeSequenceOffHighAuto:
				seq = slices.Concat(one, []fancontroldef.FanModeEnum{fancontroldef.FanModeAuto})
			default:
				t.Fatalf("FanModeSequence %v", st.FanModeSequence)
			}
			if len(seq) != len(c.modes)+1 {
				t.Fatalf("FanModeSequence %v serves %v; the case expects %d modes besides Off", st.FanModeSequence, seq, len(c.modes))
			}
			c.modes[fancontroldef.FanModeOff] = want{"", "OFF"}
			// The deprecated On is High, Smart Auto where the sequence offers it,
			// else High, as go-fabric's fan server resolves them.
			high, ok := c.modes[fancontroldef.FanModeHigh]
			if !ok {
				high = refused
			}
			c.modes[fancontroldef.FanModeOn], c.modes[fancontroldef.FanModeSmart] = high, high
			if auto, ok := c.modes[fancontroldef.FanModeAuto]; ok {
				c.modes[fancontroldef.FanModeSmart] = auto
			}
			for _, m := range slices.Concat(seq, []fancontroldef.FanModeEnum{fancontroldef.FanModeOn, fancontroldef.FanModeSmart}) {
				w, ok := c.modes[m]
				if !ok {
					t.Fatalf("FanMode %v of the sequence has no expectation", m)
				}
				// A write of the value the server holds reaches no veto:
				// move the held FanMode off the target first.
				if m == fancontroldef.FanModeOff {
					r.apply("fan", on(map[string]any{"state": "on", "percentage": 50}))
				} else {
					r.apply("fan", on(map[string]any{"state": "off"}))
				}
				err := fabrictest.Write(r.ctx, r.pair, client.AttributeAt(r.ep("fan"), fancontroldef.ClusterID, fancontroldef.AttrFanMode), spec.Uint8(uint8(m)))
				switch {
				case w.method == "!":
					if statusOf(err) != 0x87 {
						t.Errorf("FanMode %v: %v, want CONSTRAINT_ERROR", m, err)
					}
				case err != nil:
					t.Errorf("FanMode %v: %v, want %s %s", m, err, w.method, w.payload)
				default:
					select {
					case got := <-r.cmds:
						expect(t, got, w.method, w.payload)
					default:
						t.Errorf("FanMode %v: success and no command, want %s %s", m, w.method, w.payload)
					}
				}
				r.noMore()
			}
		})
	}
}

// TestFanRockOutsideSupport: RockSupport is LeftRight; another RockSetting is
// refused, as go-fabric's fan server refuses a bit outside RockSupport.
func TestFanRockOutsideSupport(t *testing.T) {
	r := serve(t, entity("fan", hacatalog.PlatformFan, model.Description{Extra: map[string]any{
		"supported_features": []string{"SET_SPEED", "OSCILLATE"},
	}}))
	r.apply("fan", on(map[string]any{"state": "on", "percentage": 50, "oscillating": false}))
	for _, rock := range []fancontroldef.RockBitmap{fancontroldef.RockRockUpDown, fancontroldef.RockRockRound, fancontroldef.RockRockLeftRight | fancontroldef.RockRockRound} {
		r.refusedWrite("fan", fancontroldef.ClusterID, fancontroldef.AttrRockSetting, spec.Uint8(uint8(rock)), 0x87)
	}
	r.write("fan", fancontroldef.ClusterID, fancontroldef.AttrRockSetting, spec.Uint8(uint8(fancontroldef.RockRockLeftRight)))
	expect(t, r.command(), "oscillation", "oscillate_on")
	r.noMore()
}

// TestFanModeOfFractionalPercentage: FanMode follows the percentage as
// PercentSetting does, rounded.
func TestFanModeOfFractionalPercentage(t *testing.T) {
	r := serve(t, entity("fan", hacatalog.PlatformFan, model.Description{Extra: map[string]any{
		"supported_features": []string{"SET_SPEED", "TURN_ON", "TURN_OFF"},
	}}))
	r.apply("fan", on(map[string]any{"state": "on", "percentage": 90}))
	r.apply("fan", on(map[string]any{"state": "on", "percentage": 12.5}))
	st, _ := fancontroldef.StateFrom(r.values("fan", fancontroldef.ClusterID))
	if st.FanMode != fancontroldef.FanModeLow || st.PercentSetting == nil || *st.PercentSetting != 13 {
		t.Fatalf("percentage 12.5: FanMode %v, PercentSetting %v; want Low, 13", st.FanMode, st.PercentSetting)
	}
}

// TestFanOneSpeedPercentTurnsOn: a PercentSetting above 0 on a fan without
// SET_SPEED turns it on, never a percentage Home Assistant refuses.
func TestFanOneSpeedPercentTurnsOn(t *testing.T) {
	r := serve(t, entity("fan", hacatalog.PlatformFan, model.Description{Extra: map[string]any{"supported_features": []string{}}}))
	r.apply("fan", on(map[string]any{"state": "off"}))
	r.write("fan", fancontroldef.ClusterID, fancontroldef.AttrPercentSetting, spec.Uint8(50))
	expect(t, r.command(), "", "ON")
	r.noMore()
}

// commandNow wants the command a write has just handed out: the veto runs
// inside the write, so the command is there when the write returns.
func (r *rig) commandNow(what, method, payload string) {
	r.t.Helper()
	select {
	case got := <-r.cmds:
		expect(r.t, got, method, payload)
	default:
		r.t.Errorf("%s: success and no command, want %s %s", what, method, payload)
	}
}

// TestFanModeResolvedHeld: a written FanMode On or Smart reads back as the mode
// it resolves to — On High, Smart Auto where the sequence offers it, else High
// — and an accepted write is held until Home Assistant's next state, which then
// wins.
func TestFanModeResolvedHeld(t *testing.T) {
	for _, c := range []struct {
		name            string
		features        []string
		presets         []string
		on, smart       fancontroldef.FanModeEnum
		onCmd, smartCmd [2]string
	}{
		{
			"speed",
			[]string{"SET_SPEED"},
			nil,
			fancontroldef.FanModeHigh, fancontroldef.FanModeHigh,
			[2]string{"percentage", "100"},
			[2]string{"percentage", "100"},
		},
		{
			"speed, presets auto sleep",
			[]string{"SET_SPEED", "PRESET_MODE"},
			[]string{"auto", "sleep"},
			fancontroldef.FanModeHigh, fancontroldef.FanModeAuto,
			[2]string{"percentage", "100"},
			[2]string{"preset_mode", "auto"},
		},
		{
			"presets auto sleep",
			[]string{"PRESET_MODE"},
			[]string{"auto", "sleep"},
			fancontroldef.FanModeHigh, fancontroldef.FanModeAuto,
			[2]string{"", "ON"},
			[2]string{"preset_mode", "auto"},
		},
	} {
		t.Run(c.name, func(t *testing.T) {
			x := map[string]any{"supported_features": c.features}
			if c.presets != nil {
				x["preset_modes"] = c.presets
			}
			r := serve(t, entity("fan", hacatalog.PlatformFan, model.Description{Extra: x}))
			for _, w := range []struct {
				mode, want fancontroldef.FanModeEnum
				cmd        [2]string
			}{{fancontroldef.FanModeOn, c.on, c.onCmd}, {fancontroldef.FanModeSmart, c.smart, c.smartCmd}} {
				r.apply("fan", on(map[string]any{"state": "off"}))
				r.write("fan", fancontroldef.ClusterID, fancontroldef.AttrFanMode, spec.Uint8(uint8(w.mode)))
				r.commandNow(fmt.Sprintf("FanMode %v", w.mode), w.cmd[0], w.cmd[1])
				st, _ := fancontroldef.StateFrom(r.values("fan", fancontroldef.ClusterID))
				if st.FanMode != w.want {
					t.Errorf("FanMode %v reads back %v, want %v", w.mode, st.FanMode, w.want)
				}
				if w.want == fancontroldef.FanModeAuto && st.PercentSetting != nil {
					t.Errorf("FanMode %v: PercentSetting %v, want null under Auto", w.mode, *st.PercentSetting)
				}
				r.apply("fan", on(map[string]any{"state": "off"}))
				if st, _ := fancontroldef.StateFrom(r.values("fan", fancontroldef.ClusterID)); st.FanMode != fancontroldef.FanModeOff {
					t.Errorf("after the next state FanMode %v, want Off", st.FanMode)
				}
			}
			r.noMore()
		})
	}
}

// TestFanPercentHeld: an accepted PercentSetting write reads back until Home
// Assistant's next state, which then wins.
func TestFanPercentHeld(t *testing.T) {
	r := serve(t, entity("fan", hacatalog.PlatformFan, model.Description{Extra: map[string]any{
		"supported_features": []string{"SET_SPEED"},
	}}))
	r.apply("fan", on(map[string]any{"state": "on", "percentage": 50}))
	r.write("fan", fancontroldef.ClusterID, fancontroldef.AttrPercentSetting, spec.Uint8(75))
	r.commandNow("PercentSetting 75", "percentage", "75")
	if st, _ := fancontroldef.StateFrom(r.values("fan", fancontroldef.ClusterID)); st.PercentSetting == nil || *st.PercentSetting != 75 {
		t.Fatalf("PercentSetting reads back %v, want 75", st.PercentSetting)
	}
	r.apply("fan", on(map[string]any{"state": "on", "percentage": 20}))
	if st, _ := fancontroldef.StateFrom(r.values("fan", fancontroldef.ClusterID)); st.PercentSetting == nil || *st.PercentSetting != 20 ||
		st.FanMode != fancontroldef.FanModeLow {
		t.Fatalf("after the next state PercentSetting %v, FanMode %v; want 20, Low", st.PercentSetting, st.FanMode)
	}
	r.noMore()
}

// TestFanPortNotifies: on the row port an applied state that moves FanControl
// reaches a subscriber of the server and moves its data version — the
// attributes are read from the port, so no Set reports them — and a state that
// moves nothing reaches none.
func TestFanPortNotifies(t *testing.T) {
	r := serve(t, entity("fan", hacatalog.PlatformFan, model.Description{Extra: map[string]any{
		"supported_features": []string{"SET_SPEED"},
	}}))
	srv := r.plan.DeviceFor("fan").Server(fancontroldef.ClusterID)
	n, ok := srv.(contract.ChangeNotifier)
	dv, dvOK := srv.(contract.ClusterDataVersion)
	if !ok || !dvOK {
		t.Fatalf("FanControl's server %T is no ChangeNotifier with a data version", srv)
	}
	got := 0
	unsubscribe := n.OnMatterValueChanged(func(context.Context) { got++ })
	defer unsubscribe()
	v0 := dv.MatterDataVersion()
	r.apply("fan", on(map[string]any{"state": "on", "percentage": 50}))
	if got != 1 || dv.MatterDataVersion() == v0 {
		t.Fatalf("a moving state: %d notifications, data version %d from %d; want 1 and a new one", got, dv.MatterDataVersion(), v0)
	}
	v1 := dv.MatterDataVersion()
	r.apply("fan", on(map[string]any{"state": "on", "percentage": 50}))
	if got != 1 || dv.MatterDataVersion() != v1 {
		t.Fatalf("the same state again: %d notifications, data version %d from %d; want 1 and the same", got, dv.MatterDataVersion(), v1)
	}
	if st, _ := fancontroldef.StateFrom(r.values("fan", fancontroldef.ClusterID)); st.PercentSetting == nil || *st.PercentSetting != 50 ||
		st.FanMode != fancontroldef.FanModeMedium {
		t.Fatalf("PercentSetting %v, FanMode %v; want 50, Medium", st.PercentSetting, st.FanMode)
	}
	r.noMore()
}
