// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package hamapping_test

import (
	"context"
	"fmt"
	"strings"
	"testing"

	hacatalog "sukramj.dev/go-ha-catalog"
	"sukramj.dev/go-hamqtt/model"
	bdbidef "thingfabric.dev/go-fabric/cluster/spec/bridgeddevicebasicinformation"
	colorcontroldef "thingfabric.dev/go-fabric/cluster/spec/colorcontrol"
	modeselectdef "thingfabric.dev/go-fabric/cluster/spec/modeselect"
	thermostatdef "thingfabric.dev/go-fabric/cluster/spec/thermostat"
	"thingfabric.dev/go-fabric/contract"

	"sukramj.dev/go-hamapping"
)

// Hostile Home Assistant data (phase-2 review, X1): what an entity
// description or state may carry that core's contract does not promise.

// HM-P2-state-02: a setpoint limit stated but not a number reads as Home
// Assistant's default, in the Map check and in the device alike.
func TestLimitNotANumberBuilds(t *testing.T) {
	for _, tc := range []struct {
		name string
		p    hacatalog.Platform
		ex   map[string]any
	}{
		{"climate", hacatalog.PlatformClimate, map[string]any{
			"supported_features": []string{"TARGET_TEMPERATURE"}, "modes": []string{"off", "heat"},
			"min_temp": 31, "max_temp": "warm",
		}},
		{"climate list", hacatalog.PlatformClimate, map[string]any{
			"supported_features": []string{"TARGET_TEMPERATURE"}, "modes": []string{"off", "heat"},
			"min_temp": []any{1}, "max_temp": 30,
		}},
		{"water_heater", hacatalog.PlatformWaterHeater, map[string]any{"max_temp": "hot"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			plan, v := hamapping.Map(testDevice, []model.Entity{entity("x", tc.p, model.Description{Extra: tc.ex})})
			if v[0].State == contract.EligibilityUnmappable {
				// min_temp 31 above the default maximum 35 °C is fine;
				// a refusal must name the default, never the text.
				if strings.Contains(v[0].Reason, "warm") || strings.Contains(v[0].Reason, "hot") {
					t.Fatalf("reason quotes the non-number: %s", v[0].Reason)
				}
				return
			}
			if _, err := plan.Build(context.Background()); err != nil {
				t.Fatalf("verdict %s (%s), Build: %v", v[0].State, v[0].Row, err)
			}
		})
	}
}

// HM-P2-bound-01 (decision 107): crossed colour-temperature limits are
// ordered at Map; every state is served.
func TestCrossedColorTemperatureLimits(t *testing.T) {
	for _, tc := range []struct {
		name string
		ex   map[string]any
		ct   int
	}{
		{"mireds", map[string]any{"supported_color_modes": []string{"color_temp"}, "min_mireds": 500, "max_mireds": 153}, 300},
		{"kelvin", map[string]any{"supported_color_modes": []string{"color_temp"}, "color_temp_kelvin": true, "min_kelvin": 6500, "max_kelvin": 2000}, 4000},
		// one stated limit beyond the other's default (2000 K, 6535 K)
		{"min_kelvin above default", map[string]any{"supported_color_modes": []string{"color_temp"}, "color_temp_kelvin": true, "min_kelvin": 7000}, 4000},
		{"max_kelvin below default", map[string]any{"supported_color_modes": []string{"color_temp"}, "color_temp_kelvin": true, "max_kelvin": 1500}, 4000},
		{"min_mireds above default", map[string]any{"supported_color_modes": []string{"color_temp"}, "min_mireds": 600}, 300},
		// crossed with a high of 0: Min's constraint starts at 1
		{"max_mireds 0", map[string]any{"supported_color_modes": []string{"color_temp"}, "min_mireds": 500, "max_mireds": 0}, 300},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := serve(t, entity("l", hacatalog.PlatformLight, model.Description{Extra: tc.ex}))
			for _, p := range r.plan.Apply(r.ctx, "l", on(map[string]any{"state": "on", "brightness": 100, "color_mode": "color_temp", "color_temp": tc.ct})) {
				if p.Err != nil {
					t.Errorf("Apply %s: %v", p.Cluster, p.Err)
				}
			}
			cc, _ := colorcontroldef.StateFrom(r.values("l", colorcontroldef.ClusterID))
			if cc.ColorTempPhysicalMinMireds > cc.ColorTempPhysicalMaxMireds {
				t.Errorf("physical range %d..%d crossed", cc.ColorTempPhysicalMinMireds, cc.ColorTempPhysicalMaxMireds)
			}
			if want := uint16(300); tc.name == "mireds" && cc.ColorTemperatureMireds != want {
				t.Errorf("ColorTemperatureMireds %d, want %d", cc.ColorTemperatureMireds, want)
			}
			if want := uint16(250); tc.name == "kelvin" && cc.ColorTemperatureMireds != want {
				t.Errorf("ColorTemperatureMireds %d, want %d", cc.ColorTemperatureMireds, want)
			}
			if tc.name == "max_mireds 0" && (cc.ColorTempPhysicalMinMireds != 1 || cc.ColorTempPhysicalMaxMireds != 500) {
				t.Errorf("physical range %d..%d, want 1..500", cc.ColorTempPhysicalMinMireds, cc.ColorTempPhysicalMaxMireds)
			}
		})
	}
}

// HM-P2-data-04: format characters and line separators never reach a
// label, the description or the NodeLabel.
func TestFormatCharactersCut(t *testing.T) {
	const bad = "\u202e\u200b\u2066\u2069\ufeff\u2028\u2029"
	r := serve(t, entity("sel", hacatalog.PlatformSelect, model.Description{
		Name:    model.L("Kitchen\u202egnp\u2028x"),
		Options: &model.Enum{Codes: []string{"eco\u202etxt.exe", "a\u2029b", "\u200b\u2066x\u2069", "\ufeff"}},
	}))
	st, _ := modeselectdef.StateFrom(r.values("sel", modeselectdef.ClusterID))
	for i, m := range st.SupportedModes {
		if strings.ContainsAny(m.Label, bad) || m.Label == "" {
			t.Errorf("label %d %q", i, m.Label)
		}
	}
	if strings.ContainsAny(st.Description, bad) {
		t.Errorf("description %q", st.Description)
	}
	b, _ := bdbidef.StateFrom(r.values("sel", bdbidef.ClusterID))
	if strings.ContainsAny(b.NodeLabel, bad) {
		t.Errorf("NodeLabel %q", b.NodeLabel)
	}
}

// HM-P2-pre-162: the format characters text and emoji need survive
// byte-identical — a zero width joiner sequence, a zero width non-joiner
// word and a subdivision flag of TAG characters.
func TestFormatCharactersKept(t *testing.T) {
	kept := []string{
		"\U0001F469\u200d\U0001F4BB",                                             // woman technologist (ZWJ)
		"\u0645\u06cc\u200c\u062e\u0648\u0627\u0647\u0645",                       // a Persian word with ZWNJ
		"\U0001F3F4\U000E0067\U000E0062\U000E0073\U000E0063\U000E0074\U000E007F", // the flag of Scotland (TAG)
	}
	r := serve(t, entity("sel", hacatalog.PlatformSelect, model.Description{
		Name:    model.L(kept[0]),
		Options: &model.Enum{Codes: kept},
	}))
	st, _ := modeselectdef.StateFrom(r.values("sel", modeselectdef.ClusterID))
	if len(st.SupportedModes) != len(kept) {
		t.Fatalf("%d modes, want %d", len(st.SupportedModes), len(kept))
	}
	for i, m := range st.SupportedModes {
		if m.Label != kept[i] {
			t.Errorf("label %d %q, want %q", i, m.Label, kept[i])
		}
	}
	b, _ := bdbidef.StateFrom(r.values("sel", bdbidef.ClusterID))
	if !strings.Contains(b.NodeLabel, kept[0]) {
		t.Errorf("NodeLabel %q, want it to carry %q", b.NodeLabel, kept[0])
	}
}

// HM-P2-conc-05: a replayed older event timestamp is no press.
func TestEventReplayIsNoPress(t *testing.T) {
	r := serve(t, entity("ev", hacatalog.PlatformEvent, model.Description{Name: model.L("Doorbell")}))
	r.apply("ev", value("2026-10-31T10:00:01.000+00:00"))
	r.apply("ev", value("2026-10-31T10:00:02.000+00:00"))
	n := len(r.switchEvents("ev"))
	r.apply("ev", value("2026-10-31T10:00:01.000+00:00")) // the older state again
	r.apply("ev", value("2026-10-31T10:00:02.000+00:00")) // and the newer
	if got := len(r.switchEvents("ev")); got != n {
		t.Fatalf("%d events after replaying two known timestamps, want %d", got, n)
	}
	// The baseline instant again in another RFC 3339 spelling: the same
	// instant, not later, so no press (events.go notLater compares times,
	// not text).
	for _, same := range []string{"2026-10-31T10:00:02Z", "2026-10-31T12:00:02+02:00", "2026-10-31T10:00:02.000000Z"} {
		r.apply("ev", value(same))
		if got := len(r.switchEvents("ev")); got != n {
			t.Fatalf("%d events after %q, the baseline instant respelled, want %d", got, same, n)
		}
	}
	r.apply("ev", value("2026-10-31T10:00:03.000+00:00"))
	if got := len(r.switchEvents("ev")); got <= n {
		t.Fatalf("a later timestamp fired nothing (%d events)", got)
	}
}

// Entity keys and device fields at the edges build (X1-07, holds).
func TestEdgeKeysBuild(t *testing.T) {
	for _, key := range []string{"switch.\xff\xfe", "switch." + strings.Repeat("ä", 300), "switch.a\x00b", "switch.\u202ex"} {
		dev := *testDevice
		dev.SerialNumber = "\xff" + strings.Repeat("s", 40)
		dev.Manufacturer = strings.Repeat("\u202e", 20)
		dev.Name = model.L(strings.Repeat("n\x00", 200))
		plan, v := hamapping.Map(&dev, []model.Entity{entity(key, hacatalog.PlatformSwitch, model.Description{Name: model.L(strings.Repeat("\xc3", 100))})})
		if v[0].State == contract.EligibilityUnmappable {
			continue
		}
		if _, err := plan.Build(context.Background()); err != nil {
			t.Errorf("%q: %s, Build: %v", key, v[0].State, err)
		}
	}
}

// A description changed after Map changes nothing (X1-08, holds).
func TestDescriptionMutatedAfterMap(t *testing.T) {
	e := entity("ac", hacatalog.PlatformClimate, model.Description{Unit: "°C", Extra: map[string]any{
		"supported_features": []string{"TARGET_TEMPERATURE"}, "modes": []string{"off", "heat"}, "min_temp": 10, "max_temp": 30,
	}})
	r := serve(t, e)
	b := e.(*model.Basic)
	b.Description.Unit = "°F"
	b.Description.Extra["max_temp"] = 20
	b.Description.Extra["modes"] = []string{"cool"}
	r.apply("ac", on(map[string]any{"state": "heat", "current_temperature": 21, "temperature": 29}))
	th, _ := thermostatdef.StateFrom(r.values("ac", thermostatdef.ClusterID))
	if th.OccupiedHeatingSetpoint != 2900 || th.LocalTemperature == nil || *th.LocalTemperature != 2100 {
		t.Fatalf("heating %d local %v", th.OccupiedHeatingSetpoint, th.LocalTemperature)
	}
}

// A colour-temperature light that states no limits gets Home Assistant's
// defaults, 2000 K and 6535 K (phase-2 second read B1); before, it served
// 0..0 and every reading was held at 0.
func TestColorTemperatureLimitsAbsent(t *testing.T) {
	for _, modes := range [][]string{{"color_temp"}, {"rgb"}, {"color_temp", "rgb"}, {"color_temp", "hs"}} {
		r := serve(t, entity("l", hacatalog.PlatformLight, model.Description{Extra: map[string]any{"supported_color_modes": modes}}))
		r.apply("l", on(map[string]any{"state": "on", "brightness": 100, "color_mode": "color_temp", "color_temp": 300}))
		cc, _ := colorcontroldef.StateFrom(r.values("l", colorcontroldef.ClusterID))
		if cc.ColorTempPhysicalMinMireds != 153 || cc.ColorTempPhysicalMaxMireds != 500 {
			t.Errorf("%v: physical %d..%d, want 153..500", modes, cc.ColorTempPhysicalMinMireds, cc.ColorTempPhysicalMaxMireds)
		}
		if cc.ColorTemperatureMireds != 300 {
			t.Errorf("%v: ColorTemperatureMireds %d, want 300", modes, cc.ColorTemperatureMireds)
		}
	}
}

// A repeated battery reading is no change: the second Apply of the same
// value returns no measurement patch.
func TestRepeatedBatteryIsNoPatch(t *testing.T) {
	r := serve(t, sensor("t", "temperature", "°C"), sensor("bat", "battery", "%"))
	measured := func() int {
		n := 0
		for _, p := range r.plan.Apply(r.ctx, "bat", value(80)) {
			if p.Err != nil {
				t.Fatalf("apply bat %s: %v", p.Cluster, p.Err)
			}
			if p.Value != nil {
				n++
			}
		}
		return n
	}
	if n := measured(); n != 1 {
		t.Fatalf("first battery reading: %d measurement patches, want 1", n)
	}
	if n := measured(); n != 0 {
		t.Fatalf("repeated battery reading: %d measurement patches, want 0", n)
	}
}

// An entity stating exactly maxListEntries (1 024) options is within the
// snapshot's bound and maps: a switch, whose row reads no options, so
// only the bound could refuse it.
func TestOptionsAtTheBound(t *testing.T) {
	codes := make([]string, 0, 1025)
	for i := range 1025 {
		codes = append(codes, fmt.Sprintf("o%d", i))
	}
	plug := func(n int) model.Entity {
		return entity("switch.plug", hacatalog.PlatformSwitch, model.Description{
			Name: model.L("Plug"), Options: &model.Enum{Codes: codes[:n]},
		})
	}
	if _, vs := hamapping.Map(testDevice, []model.Entity{plug(1024)}); vs[0].State != contract.EligibilityMappable {
		t.Fatalf("1 024 options: %+v; want mappable", vs[0])
	}
	if _, vs := hamapping.Map(testDevice, []model.Entity{plug(1025)}); vs[0].State != contract.EligibilityUnmappable || !strings.Contains(vs[0].Reason, "more than 1024") {
		t.Fatalf("1 025 options: %+v; want unmappable for the length", vs[0])
	}
}
