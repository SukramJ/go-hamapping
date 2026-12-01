// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package hamapping_test

import (
	"testing"

	hacatalog "sukramj.dev/go-ha-catalog"
	"sukramj.dev/go-hamqtt/model"
	"thingfabric.dev/go-fabric/cluster/spec"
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
