// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package hamapping_test

import (
	"testing"

	hacatalog "sukramj.dev/go-ha-catalog"
	"sukramj.dev/go-hamqtt/model"
	"thingfabric.dev/go-fabric/cluster/spec"
	modeselectdef "thingfabric.dev/go-fabric/cluster/spec/modeselect"
	onoffdef "thingfabric.dev/go-fabric/cluster/spec/onoff"
	thermostatdef "thingfabric.dev/go-fabric/cluster/spec/thermostat"
	"thingfabric.dev/go-fabric/controller/client"
	"thingfabric.dev/go-fabric/fabrictest"
)

// TestUndeliverableWriteIsRefused: a write the row cannot hand on (a
// SystemMode Home Assistant has no mode for) is refused with
// CONSTRAINT_ERROR instead of answered with success and dropped
// (HM-P0-cmd-20, decision 95).
func TestUndeliverableWriteIsRefused(t *testing.T) {
	e := entity("ac", hacatalog.PlatformClimate, model.Description{Extra: map[string]any{
		"supported_features": []string{"TARGET_TEMPERATURE", "TURN_ON", "TURN_OFF"},
		"modes":              []string{"off", "cool", "heat"}, "min_temp": 16, "max_temp": 30,
	}})
	r := serve(t, e)
	r.apply("ac", on(map[string]any{"state": "cool", "current_temperature": 26, "temperature": 24}))
	err := fabrictest.Write(r.ctx, r.pair, client.AttributeAt(r.ep("ac"), thermostatdef.ClusterID, thermostatdef.AttrSystemMode),
		spec.Uint8(uint8(thermostatdef.SystemModeEmergencyHeat)))
	if statusOf(err) != 0x87 {
		t.Fatalf("SystemMode EmergencyHeat: %v, want CONSTRAINT_ERROR", err)
	}
	r.noMore()
}

// TestUndeliverableCommandIsRefused: a command handler whose command
// reaches no one (no OnChange) answers INVALID_COMMAND instead of success
// (HM-P0-cmd-20; the handlers' half of the write test above).
func TestUndeliverableCommandIsRefused(t *testing.T) {
	r := serve(t, player("sw", "speaker", "TURN_ON", "TURN_OFF", "VOLUME_SET"))
	r.plan.OnChange(nil)
	_, err := fabrictest.Invoke(r.ctx, r.pair, client.CommandAt(r.ep("sw"), onoffdef.ClusterID, onoffdef.CmdOn), nil)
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
	_, err := fabrictest.Invoke(r.ctx, r.pair, client.CommandAt(r.ep("sel"), modeselectdef.ClusterID, modeselectdef.CmdChangeToMode),
		modeselectdef.ChangeToModeRequest{NewMode: 1})
	if statusOf(err) != 0x85 {
		t.Fatalf("ChangeToMode without OnChange: %v, want INVALID_COMMAND", err)
	}
}

// TestClosedPlanStaysClosed: OnChange after Close sets nothing, so a
// command after Close is refused (HM-P1-conc-09).
func TestClosedPlanStaysClosed(t *testing.T) {
	r := serve(t, player("sw", "speaker", "TURN_ON", "TURN_OFF", "VOLUME_SET"))
	r.plan.Close()
	r.plan.OnChange(func(model.Command) { t.Error("a command reached OnChange after Close") })
	_, err := fabrictest.Invoke(r.ctx, r.pair, client.CommandAt(r.ep("sw"), onoffdef.ClusterID, onoffdef.CmdOn), nil)
	if statusOf(err) != 0x85 {
		t.Fatalf("On after Close: %v, want INVALID_COMMAND", err)
	}
}
