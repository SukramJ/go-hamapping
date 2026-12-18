// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package hamapping_test

import (
	"context"
	"math"
	"slices"
	"testing"

	hacatalog "sukramj.dev/go-ha-catalog"
	"sukramj.dev/go-hamqtt/model"
	"thingfabric.dev/go-fabric/cluster/spec"
	modeselectdef "thingfabric.dev/go-fabric/cluster/spec/modeselect"
	onoffdef "thingfabric.dev/go-fabric/cluster/spec/onoff"
	thermostatdef "thingfabric.dev/go-fabric/cluster/spec/thermostat"
	"thingfabric.dev/go-fabric/contract"
	"thingfabric.dev/go-fabric/controller/client"
	"thingfabric.dev/go-fabric/datatype"
	"thingfabric.dev/go-fabric/fabrictest"
)

// thermostats is one entity of every thermostat row, in a state that
// takes a setpoint write: the SystemModes it hands out and the setpoints
// it serves, with their limits (16 to 30 °C; the water heater 40 to 65).
var thermostats = []struct {
	name      string
	p         hacatalog.Platform
	extra     map[string]any
	state     map[string]any
	modes     []thermostatdef.SystemModeEnum
	setpoints []datatype.AttributeID
	min, max  int16
}{
	{
		"climate/air_conditioner", hacatalog.PlatformClimate,
		map[string]any{"supported_features": []string{"TARGET_TEMPERATURE", "FAN_MODE", "TURN_ON", "TURN_OFF"}, "modes": []string{"off", "heat", "cool"}, "fan_modes": []string{"low", "high"}, "min_temp": 16, "max_temp": 30},
		map[string]any{"state": "heat", "current_temperature": 20, "temperature": 21},
		[]thermostatdef.SystemModeEnum{thermostatdef.SystemModeOff, thermostatdef.SystemModeHeat, thermostatdef.SystemModeCool},
		[]datatype.AttributeID{thermostatdef.AttrOccupiedHeatingSetpoint, thermostatdef.AttrOccupiedCoolingSetpoint},
		1600, 3000,
	},
	{
		"climate/thermostat cool of heat and cool", hacatalog.PlatformClimate,
		map[string]any{"supported_features": []string{"TARGET_TEMPERATURE"}, "modes": []string{"off", "heat", "cool"}, "min_temp": 16, "max_temp": 30},
		map[string]any{"state": "cool", "current_temperature": 26, "temperature": 24},
		[]thermostatdef.SystemModeEnum{thermostatdef.SystemModeOff, thermostatdef.SystemModeHeat, thermostatdef.SystemModeCool},
		[]datatype.AttributeID{thermostatdef.AttrOccupiedHeatingSetpoint, thermostatdef.AttrOccupiedCoolingSetpoint},
		1600, 3000,
	},
	{
		"climate/thermostat heat", hacatalog.PlatformClimate,
		map[string]any{"supported_features": []string{"TARGET_TEMPERATURE"}, "modes": []string{"off", "heat"}, "min_temp": 16, "max_temp": 30},
		map[string]any{"state": "heat", "current_temperature": 20, "temperature": 21},
		[]thermostatdef.SystemModeEnum{thermostatdef.SystemModeOff, thermostatdef.SystemModeHeat},
		[]datatype.AttributeID{thermostatdef.AttrOccupiedHeatingSetpoint},
		1600, 3000,
	},
	{
		"climate/thermostat cool", hacatalog.PlatformClimate,
		map[string]any{"supported_features": []string{"TARGET_TEMPERATURE"}, "modes": []string{"off", "cool", "dry", "fan_only"}, "min_temp": 16, "max_temp": 30},
		map[string]any{"state": "off", "current_temperature": 26, "temperature": 24},
		[]thermostatdef.SystemModeEnum{thermostatdef.SystemModeOff, thermostatdef.SystemModeCool, thermostatdef.SystemModeDry, thermostatdef.SystemModeFanOnly},
		[]datatype.AttributeID{thermostatdef.AttrOccupiedCoolingSetpoint},
		1600, 3000,
	},
	{
		"climate/thermostat heat_cool", hacatalog.PlatformClimate,
		map[string]any{"supported_features": []string{"TARGET_TEMPERATURE", "TARGET_TEMPERATURE_RANGE"}, "modes": []string{"off", "heat", "cool", "heat_cool"}, "min_temp": 16, "max_temp": 30},
		map[string]any{"state": "heat_cool", "current_temperature": 20, "target_temp_low": 19, "target_temp_high": 24},
		[]thermostatdef.SystemModeEnum{thermostatdef.SystemModeOff, thermostatdef.SystemModeHeat, thermostatdef.SystemModeCool, thermostatdef.SystemModeAuto},
		[]datatype.AttributeID{thermostatdef.AttrOccupiedHeatingSetpoint, thermostatdef.AttrOccupiedCoolingSetpoint},
		1600, 3000,
	},
	{
		"water_heater/thermostat", hacatalog.PlatformWaterHeater,
		map[string]any{"min_temp": 40, "max_temp": 65},
		map[string]any{"state": "eco", "current_temperature": 50, "temperature": 55},
		[]thermostatdef.SystemModeEnum{thermostatdef.SystemModeOff, thermostatdef.SystemModeHeat},
		[]datatype.AttributeID{thermostatdef.AttrOccupiedHeatingSetpoint},
		4000, 6500,
	},
}

// refusedWrite writes an attribute and wants the write answered with
// status, nothing handed out.
func (r *rig) refusedWrite(key string, cluster datatype.ClusterID, attr datatype.AttributeID, v spec.Encodable, status contract.Status) {
	r.t.Helper()
	err := fabrictest.Write(r.ctx, r.pair, client.AttributeAt(r.ep(key), cluster, attr), v)
	if s := statusOf(err); s != status {
		r.t.Fatalf("write 0x%04X/0x%04X %v: status 0x%02X (%v), want 0x%02X", cluster, attr, v, s, err, status)
	}
	r.noMore()
}

// TestUndeliverableWriteIsRefused: a write the row cannot hand on (a
// SystemMode Home Assistant has no mode for, or one the entity does not
// list) is refused with CONSTRAINT_ERROR instead of answered with success
// and dropped, on every thermostat row (HM-P0-cmd-20, decision 95;
// HM-P2-cmd-54, the water heater).
func TestUndeliverableWriteIsRefused(t *testing.T) {
	for _, c := range thermostats {
		t.Run(c.name, func(t *testing.T) {
			r := serve(t, entity("th", c.p, model.Description{Extra: c.extra}))
			r.apply("th", on(c.state))
			for m := thermostatdef.SystemModeOff; m <= thermostatdef.SystemModeSleep; m++ {
				if m == 2 || slices.Contains(c.modes, m) {
					continue
				}
				r.refusedWrite("th", thermostatdef.ClusterID, thermostatdef.AttrSystemMode, spec.Uint8(uint8(m)), 0x87)
			}
		})
	}
}

// TestRefusedSetpointWriteIsNotDelivered: a setpoint write outside the
// limits is refused by the server and hands nothing out — the setpoint
// lines are change lines that writes reach, after the server's limit
// check (HM-P2-cmd-51, decision 106).
func TestRefusedSetpointWriteIsNotDelivered(t *testing.T) {
	for _, c := range thermostats {
		t.Run(c.name, func(t *testing.T) {
			r := serve(t, entity("th", c.p, model.Description{Extra: c.extra}))
			r.apply("th", on(c.state))
			for _, attr := range c.setpoints {
				for _, v := range []int16{math.MinInt16, c.min - 1, c.max + 1, math.MaxInt16} {
					r.refusedWrite("th", thermostatdef.ClusterID, attr, spec.Int16(v), 0x87)
				}
			}
		})
	}
}

// TestUndeliverableCommandIsRefused: a command handler whose command
// reaches no one (no OnChange) answers INVALID_COMMAND instead of success
// (HM-P0-cmd-20; the handlers' half of the write test above).
func TestUndeliverableCommandIsRefused(t *testing.T) {
	r := serve(t, player("sw", "speaker", "TURN_ON", "TURN_OFF", "VOLUME_SET"))
	r.plan.OnChange(nil)
	_, err := fabrictest.Invoke(r.ctx, r.pair, r.ep("sw"), spec.CustomRequest{Cluster: onoffdef.ClusterID, Command: onoffdef.CmdOn, Fields: nil})
	if statusOf(err) != 0x85 {
		t.Fatalf("On without OnChange: %v, want INVALID_COMMAND", err)
	}
}

// TestUndeliverableModeChangeIsRefused: the select's ChangeToMode (a
// hand-written handler) refuses a choice that reaches no one, as the
// generated handlers do (HM-P1-cmd-02).
func TestUndeliverableModeChangeIsRefused(t *testing.T) {
	r := serve(t, entity("sel", hacatalog.PlatformSelect, model.Description{
		Name: model.L("Program"), Options: &model.Enum{Codes: []string{"eco", "normal"}},
	}))
	r.plan.OnChange(nil)
	_, err := fabrictest.Invoke(r.ctx, r.pair, r.ep("sel"), spec.CustomRequest{Cluster: modeselectdef.ClusterID, Command: modeselectdef.CmdChangeToMode, Fields: modeselectdef.ChangeToModeRequest{NewMode: 1}})
	if statusOf(err) != 0x85 {
		t.Fatalf("ChangeToMode without OnChange: %v, want INVALID_COMMAND", err)
	}
}

// TestClosedPlanStaysClosed: OnChange after Close sets nothing, so a
// command after Close is refused (HM-P1-conc-09).
func TestClosedPlanStaysClosed(t *testing.T) {
	r := serve(t, player("sw", "speaker", "TURN_ON", "TURN_OFF", "VOLUME_SET"))
	r.plan.Close()
	r.plan.OnChange(func(context.Context, model.Command) { t.Error("a command reached OnChange after Close") })
	_, err := fabrictest.Invoke(r.ctx, r.pair, r.ep("sw"), spec.CustomRequest{Cluster: onoffdef.ClusterID, Command: onoffdef.CmdOn, Fields: nil})
	if statusOf(err) != 0x85 {
		t.Fatalf("On after Close: %v, want INVALID_COMMAND", err)
	}
}
