// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package hamapping_test

import (
	"testing"

	hacatalog "sukramj.dev/go-ha-catalog"
	"sukramj.dev/go-hamqtt/model"
	"thingfabric.dev/go-fabric/cluster/spec"
	colorcontroldef "thingfabric.dev/go-fabric/cluster/spec/colorcontrol"
	fancontroldef "thingfabric.dev/go-fabric/cluster/spec/fancontrol"
	keypaddef "thingfabric.dev/go-fabric/cluster/spec/keypadinput"
	levelcontroldef "thingfabric.dev/go-fabric/cluster/spec/levelcontrol"
	occupancydef "thingfabric.dev/go-fabric/cluster/spec/occupancysensing"
	onoffdef "thingfabric.dev/go-fabric/cluster/spec/onoff"
	thermostatdef "thingfabric.dev/go-fabric/cluster/spec/thermostat"
	windowcoveringdef "thingfabric.dev/go-fabric/cluster/spec/windowcovering"
	"thingfabric.dev/go-fabric/contract"
	"thingfabric.dev/go-fabric/device"

	"sukramj.dev/go-hamapping"
)

// The round trips below complete the table's: with the other row tests
// every row with an Apply line is patched and every delivering command
// line reaches OnChange in some test (TestEveryLineIsExercised, run by
// TestMain in trace_test.go). Each names the row and the lines it adds.

// binary_sensor/occupancy: the Occupancy attribute from the state.
func TestLinesOccupancy(t *testing.T) {
	r := serve(t, entity("occ", hacatalog.PlatformBinarySensor, model.Description{DeviceClass: "occupancy"}))
	wantType(t, r, "occ", device.OccupancySensorType(), contract.EligibilityMappable)
	r.apply("occ", value("on"))
	if st, _ := occupancydef.StateFrom(r.values("occ", occupancydef.ClusterID)); st.Occupancy != occupancydef.OccupancyOccupied {
		t.Fatalf("Occupancy %v, want occupied", st.Occupancy)
	}
	r.apply("occ", value("off"))
	if st, _ := occupancydef.StateFrom(r.values("occ", occupancydef.ClusterID)); st.Occupancy != 0 {
		t.Fatalf("Occupancy %v, want none", st.Occupancy)
	}
}

// switch/plug OnOff line 0: On is the payload_on.
func TestLinesPlugOn(t *testing.T) {
	r := serve(t, entity("plug", hacatalog.PlatformSwitch, model.Description{Name: model.L("Plug")}))
	r.apply("plug", value("off"))
	r.invoke("plug", onoffdef.ClusterID, onoffdef.CmdOn, nil)
	expect(t, r.command(), "", "ON")
	r.noMore()
}

// The change lines of the colour lights: OnOff line 0 (On), LevelControl
// line 0 (a level), and the colour lines a test of its own does not reach.
func TestLinesColorLights(t *testing.T) {
	for _, c := range []struct {
		name  string
		e     model.Entity
		color func(r *rig)
	}{
		{"light/color_temperature", light("color_temp"), nil},
		{"light/extended_color", light("color_temp", "hs", "xy"), func(r *rig) {
			r.invoke("light", colorcontroldef.ClusterID, colorcontroldef.CmdMoveToColorTemperature,
				colorcontroldef.MoveToColorTemperatureRequest{ColorTemperatureMireds: 370})
			expect(r.t, r.command(), "", `{"state":"ON","color_temp":370}`)
		}},
		{"light/extended_color kelvin", entity("light", hacatalog.PlatformLight, model.Description{Extra: map[string]any{
			"supported_color_modes": []string{"color_temp", "hs", "xy"}, "color_temp_kelvin": true,
		}}), func(r *rig) {
			r.invoke("light", colorcontroldef.ClusterID, colorcontroldef.CmdMoveToColorTemperature,
				colorcontroldef.MoveToColorTemperatureRequest{ColorTemperatureMireds: 370})
			expect(r.t, r.command(), "", `{"state":"ON","color_temp":2703}`)
		}},
		{"light/rgb", light("rgb"), func(r *rig) {
			r.invoke("light", colorcontroldef.ClusterID, colorcontroldef.CmdMoveToHueAndSaturation,
				colorcontroldef.MoveToHueAndSaturationRequest{Hue: 0, Saturation: 254})
			expect(r.t, r.command(), "", `{"state":"ON","color":{"r":255,"g":0,"b":0}}`)
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			r := serve(t, c.e)
			r.apply("light", on(map[string]any{"state": "OFF"}))
			r.invoke("light", onoffdef.ClusterID, onoffdef.CmdOn, nil)
			expect(t, r.command(), "", `{"state":"ON"}`)
			r.apply("light", on(map[string]any{"state": "ON", "brightness": 128}))
			r.invoke("light", levelcontroldef.ClusterID, levelcontroldef.CmdMoveToLevel, levelcontroldef.MoveToLevelRequest{Level: 254})
			expect(t, r.command(), "", `{"state":"ON","brightness":255}`)
			if c.color != nil {
				c.color(r)
			}
			r.noMore()
		})
	}
}

// The media player rows whose commands no other test delivers.
func TestLinesMediaPlayers(t *testing.T) {
	t.Run("media_player/speaker On", func(t *testing.T) {
		r := serve(t, player("spk", "speaker", "TURN_ON", "TURN_OFF", "VOLUME_SET"))
		r.invoke("spk", onoffdef.ClusterID, onoffdef.CmdOn, nil)
		expect(t, r.command(), hamapping.MethodTurnOn, "ON")
		r.noMore()
	})
	t.Run("media_player/speaker_fixed_volume", func(t *testing.T) {
		r := serve(t, player("spk", "speaker", "TURN_ON", "TURN_OFF"))
		wantType(t, r, "spk", device.SpeakerType(), contract.EligibilityMappable)
		r.invoke("spk", onoffdef.ClusterID, onoffdef.CmdOn, nil)
		expect(t, r.command(), hamapping.MethodTurnOn, "ON")
		r.invoke("spk", onoffdef.ClusterID, onoffdef.CmdOff, nil)
		expect(t, r.command(), hamapping.MethodTurnOff, "OFF")
		r.invoke("spk", onoffdef.ClusterID, onoffdef.CmdToggle, nil)
		expect(t, r.command(), hamapping.MethodToggle, "TOGGLE")
		r.noMore()
	})
	for _, c := range []struct {
		row      string
		features []string
	}{
		{"media_player/speaker_mute", []string{"VOLUME_MUTE", "VOLUME_SET"}},
		{"media_player/speaker_volume", []string{"VOLUME_SET"}},
	} {
		t.Run(c.row+" level", func(t *testing.T) {
			r := serve(t, player("spk", "speaker", c.features...))
			if v := r.verdict("spk"); v.Row != c.row {
				t.Fatalf("row %s, want %s", v.Row, c.row)
			}
			r.apply("spk", on(map[string]any{"state": "playing", "volume_level": 0.5}))
			r.invoke("spk", levelcontroldef.ClusterID, levelcontroldef.CmdMoveToLevel, levelcontroldef.MoveToLevelRequest{Level: 200})
			expect(t, r.command(), hamapping.MethodVolumeLevel, "200")
			r.noMore()
		})
	}
	t.Run("media_player/speaker_mute_fixed_volume", func(t *testing.T) {
		r := serve(t, player("spk", "", "VOLUME_MUTE"))
		if v := r.verdict("spk"); v.Row != "media_player/speaker_mute_fixed_volume" {
			t.Fatalf("row %s", v.Row)
		}
		r.apply("spk", on(map[string]any{"state": "playing", "is_volume_muted": true}))
		r.invoke("spk", onoffdef.ClusterID, onoffdef.CmdOn, nil)
		expect(t, r.command(), hamapping.MethodVolumeMute, "false")
		r.invoke("spk", onoffdef.ClusterID, onoffdef.CmdOff, nil)
		expect(t, r.command(), hamapping.MethodVolumeMute, "true")
		r.invoke("spk", onoffdef.ClusterID, onoffdef.CmdToggle, nil) // muted: unmute
		expect(t, r.command(), hamapping.MethodVolumeMute, "false")
		r.apply("spk", on(map[string]any{"state": "playing", "is_volume_muted": false}))
		r.invoke("spk", onoffdef.ClusterID, onoffdef.CmdToggle, nil) // not muted: mute
		expect(t, r.command(), hamapping.MethodVolumeMute, "true")
		r.noMore()
	})
	t.Run("media_player/video_player Power", func(t *testing.T) {
		r := serve(t, player("tv", "tv", "TURN_ON", "TURN_OFF", "PLAY", "PAUSE"))
		r.invoke("tv", keypaddef.ClusterID, keypaddef.CmdSendKey, keypaddef.SendKeyRequest{KeyCode: keypaddef.CecKeyCodePower})
		expect(t, r.command(), hamapping.MethodKey, "64")
		r.noMore()
	})
}

// cover/window_covering lines 1 and 5: a cover stating no feature opens
// and closes through its command binding.
func TestLinesCoverWithoutFeatures(t *testing.T) {
	r := serve(t, cover("", 0))
	r.invoke("cover", windowcoveringdef.ClusterID, windowcoveringdef.CmdUpOrOpen, nil)
	expect(t, r.command(), "", "OPEN")
	r.invoke("cover", windowcoveringdef.ClusterID, windowcoveringdef.CmdDownOrClose, nil)
	expect(t, r.command(), "", "CLOSE")
	r.noMore()
}

// fan/fan line 0: a PercentSetting of 0 is the payload_off.
func TestLinesFanOff(t *testing.T) {
	r := serve(t, entity("fan", hacatalog.PlatformFan, model.Description{Extra: map[string]any{"supported_features": []string{"SET_SPEED"}}}))
	r.apply("fan", on(map[string]any{"state": "on", "percentage": 50}))
	r.write("fan", fancontroldef.ClusterID, fancontroldef.AttrPercentSetting, spec.Uint8(0))
	expect(t, r.command(), "", "OFF")
	r.noMore()
}

// climate/thermostat lines 0, 3, 4, 5: the SystemMode writes of the hvac
// modes off, heat_cool, dry and fan_only.
func TestLinesThermostatModes(t *testing.T) {
	r := serve(t, entity("th", hacatalog.PlatformClimate, model.Description{Extra: map[string]any{
		"supported_features": []string{"TARGET_TEMPERATURE"},
		"modes":              []string{"off", "heat", "cool", "heat_cool", "dry", "fan_only"},
	}}))
	if v := r.verdict("th"); v.Row != "climate/thermostat" {
		t.Fatalf("row %s", v.Row)
	}
	r.apply("th", on(map[string]any{"state": "heat", "current_temperature": 20, "temperature": 21}))
	for _, c := range []struct {
		mode thermostatdef.SystemModeEnum
		want string
	}{
		{thermostatdef.SystemModeOff, "off"},
		{thermostatdef.SystemModeAuto, "heat_cool"},
		{thermostatdef.SystemModeDry, "dry"},
		{thermostatdef.SystemModeFanOnly, "fan_only"},
	} {
		r.write("th", thermostatdef.ClusterID, thermostatdef.AttrSystemMode, spec.Uint8(uint8(c.mode)))
		expect(t, r.command(), hamapping.MethodMode, c.want)
	}
	r.noMore()
}

// airConditioner is a climate/air_conditioner with the given hvac modes.
func airConditioner(t *testing.T, modes ...string) *rig {
	t.Helper()
	r := serve(t, entity("ac", hacatalog.PlatformClimate, model.Description{Extra: map[string]any{
		"supported_features": []string{"TARGET_TEMPERATURE", "FAN_MODE", "TURN_ON", "TURN_OFF"},
		"modes":              modes, "fan_modes": []string{"low", "high"},
	}}))
	if v := r.verdict("ac"); v.Row != "climate/air_conditioner" {
		t.Fatalf("row %s", v.Row)
	}
	return r
}

// climate/air_conditioner lines 0, 1, 2, 3, 5 (the SystemMode writes) and
// 7 to 11 (the setpoint changes outside and in Auto without a range).
func TestLinesAirConditioner(t *testing.T) {
	r := airConditioner(t, "off", "heat", "cool", "heat_cool", "fan_only")
	r.apply("ac", on(map[string]any{"state": "heat", "current_temperature": 20, "temperature": 21}))
	for _, c := range []struct {
		mode thermostatdef.SystemModeEnum
		want string
	}{
		{thermostatdef.SystemModeOff, "off"},
		{thermostatdef.SystemModeHeat, "heat"},
		{thermostatdef.SystemModeCool, "cool"},
		{thermostatdef.SystemModeAuto, "heat_cool"},
		{thermostatdef.SystemModeFanOnly, "fan_only"},
	} {
		r.write("ac", thermostatdef.ClusterID, thermostatdef.AttrSystemMode, spec.Uint8(uint8(c.mode)))
		expect(t, r.command(), hamapping.MethodMode, c.want)
	}
	// Line 7: the heating setpoint in Heat.
	r.apply("ac", on(map[string]any{"state": "heat", "current_temperature": 20, "temperature": 21}))
	r.write("ac", thermostatdef.ClusterID, thermostatdef.AttrOccupiedHeatingSetpoint, spec.Int16(2200))
	expect(t, r.command(), hamapping.MethodTemperature, "22")
	// Line 8: the cooling setpoint in Cool.
	r.apply("ac", on(map[string]any{"state": "cool", "current_temperature": 26, "temperature": 24}))
	r.write("ac", thermostatdef.ClusterID, thermostatdef.AttrOccupiedCoolingSetpoint, spec.Int16(2500))
	expect(t, r.command(), hamapping.MethodTemperature, "25")
	// Lines 10 and 11: in Auto without TARGET_TEMPERATURE_RANGE, the
	// setpoint that moved.
	r.apply("ac", on(map[string]any{"state": "heat_cool", "current_temperature": 21, "temperature": 22}))
	r.write("ac", thermostatdef.ClusterID, thermostatdef.AttrOccupiedHeatingSetpoint, spec.Int16(2100))
	expect(t, r.command(), hamapping.MethodTemperature, "21")
	r.write("ac", thermostatdef.ClusterID, thermostatdef.AttrOccupiedCoolingSetpoint, spec.Int16(2400))
	expect(t, r.command(), hamapping.MethodTemperature, "24")
	r.noMore()

	// Line 9: an air conditioner without heat or heat_cool has no heating
	// setpoint; its cooling setpoint is temperature in every mode.
	r = airConditioner(t, "off", "cool", "fan_only")
	r.apply("ac", on(map[string]any{"state": "fan_only", "current_temperature": 26, "temperature": 24}))
	r.write("ac", thermostatdef.ClusterID, thermostatdef.AttrOccupiedCoolingSetpoint, spec.Int16(2500))
	expect(t, r.command(), hamapping.MethodTemperature, "25")
	r.noMore()
}
