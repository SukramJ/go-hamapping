// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package hamapping_test

import (
	"context"
	"strings"
	"testing"
	"time"

	hacatalog "sukramj.dev/go-ha-catalog"
	"sukramj.dev/go-hamqtt/model"
	onoffdef "thingfabric.dev/go-fabric/cluster/spec/onoff"
	windowcoveringdef "thingfabric.dev/go-fabric/cluster/spec/windowcovering"
	"thingfabric.dev/go-fabric/contract"
	"thingfabric.dev/go-fabric/diagreport"
	"thingfabric.dev/go-fabric/node"

	"sukramj.dev/go-hamapping"
)

// The entity ids and names of the diagnostic tests: none is a substring
// of a row id, a device type or a cluster name, so the public variant's
// scrubbing of them leaves the mapping's own words alone.
const (
	diagLamp   = "light.desk_lamp_42"
	diagScene  = "scene.good_night_42"
	diagText   = "text.memo_42"
	diagBlind  = "cover.study_blind_42"
	diagLabel  = "Desk lamp 42"
	diagDevice = "Test device" // testDevice's name
)

// diagRig serves a light, a scene, a tilt-only blind and an unmappable
// text entity of one
// device, with the mapping's sections registered on the node.
func diagRig(t *testing.T) (*rig, *node.Node) {
	t.Helper()
	r := serve(t,
		entity(diagLamp, hacatalog.PlatformLight, model.Description{Name: model.L(diagLabel), Extra: map[string]any{"supported_color_modes": []string{"onoff"}}}),
		entity(diagScene, hacatalog.PlatformScene, model.Description{Name: model.L("Good night")}),
		entity(diagText, hacatalog.PlatformText, model.Description{Name: model.L("Memo")}),
		// OPEN_TILT alone (16): DownOrClose is refused (TestCoverTiltOneEndAlone).
		entity(diagBlind, hacatalog.PlatformCover, model.Description{DeviceClass: "blind", Extra: map[string]any{"supported_features": 16}}),
	)
	n := r.pair.Device.Node()
	plans := func() []*hamapping.Plan { return []*hamapping.Plan{r.plan} }
	for _, k := range hamapping.DiagnosticKinds() {
		t.Cleanup(n.AddDiagnosticSection(k, hamapping.DiagnosticSection(k, plans)))
	}
	return r, n
}

// sectionsOf are rep's sections of the mapping.
func sectionsOf(rep *diagreport.Report) []diagreport.Section {
	var out []diagreport.Section
	for _, s := range rep.Sections {
		if s.Source == hamapping.SectionSource {
			out = append(out, s)
		}
	}
	return out
}

func attr(s diagreport.Section, key string) string {
	for _, a := range s.Attrs {
		if a.Key == key {
			return a.Value
		}
	}
	return ""
}

// TestDiagnosticCommandSection: a command report of the blind's endpoint
// carries the blind's mapping and the mapping's refusals — the closing end
// the cover cannot take, then an opening while no consumer is set — with
// the status each answered; the public variant hashes the entity id, the
// label and the device name and keeps the mapping's words.
func TestDiagnosticCommandSection(t *testing.T) {
	r, n := diagRig(t)
	cl := windowcoveringdef.ClusterID
	r.refused(diagBlind, cl, windowcoveringdef.CmdDownOrClose, nil, contract.StatusInvalidCommand)
	r.plan.OnChange(nil)
	r.refused(diagBlind, cl, windowcoveringdef.CmdUpOrOpen, nil, contract.StatusInvalidCommand)
	rep, err := n.DiagnoseCommand(r.ctx, r.ep(diagBlind), time.Time{})
	if err != nil {
		t.Fatal(err)
	}
	secs := sectionsOf(rep)
	if len(secs) != 1 {
		t.Fatalf("%d sections, want 1: %+v", len(secs), rep.Sections)
	}
	s := secs[0]
	for k, want := range map[string]string{
		"entity": diagBlind, "device": diagDevice, "result": "mappable", "kind": "WindowCovering", "role": "primary",
		"refusal.1.cluster": "WindowCovering", "refusal.1.command": "DownOrClose", "refusal.1.kind": "no-action",
		"refusal.1.status":  contract.StatusInvalidCommand.String(),
		"refusal.2.command": "UpOrOpen", "refusal.2.kind": "no-consumer",
	} {
		if got := attr(s, k); got != want {
			t.Errorf("%s = %q, want %q", k, got, want)
		}
	}
	if !strings.Contains(attr(s, "cluster"), "WindowCovering") || attr(s, "entry") == "" || attr(s, "label") == "" {
		t.Errorf("cluster %q, entry %q, label %q", attr(s, "cluster"), attr(s, "entry"), attr(s, "label"))
	}
	if _, err := time.ParseDuration(attr(s, "refusal.1.age")); err != nil {
		t.Errorf("refusal.1.age: %v", err)
	}
	if !strings.Contains(attr(s, "detail"), "no consumer") {
		t.Errorf("detail %q does not name the missing consumer", attr(s, "detail"))
	}
	if !strings.HasPrefix(s.Title, "Mapping of endpoint ") {
		t.Errorf("title %q", s.Title)
	}

	pub := rep.Public()
	ps := sectionsOf(pub)
	if len(ps) != 1 {
		t.Fatalf("public: %d sections", len(ps))
	}
	for _, k := range []string{"entity", "label", "device"} {
		if v := attr(ps[0], k); v == "" || v == attr(s, k) {
			t.Errorf("public %s = %q, not hashed", k, v)
		}
	}
	for _, k := range []string{"result", "kind", "entry", "cluster", "role", "refusal.1.kind", "refusal.1.status", "refusal.1.command", "refusal.1.age"} {
		if attr(ps[0], k) != attr(s, k) {
			t.Errorf("public %s = %q, want %q kept", k, attr(ps[0], k), attr(s, k))
		}
	}
	for _, v := range []diagreport.Variant{diagreport.Public} {
		b, err := rep.JSON(v)
		if err != nil {
			t.Fatal(err)
		}
		for _, secret := range []string{diagBlind, diagDevice} {
			if strings.Contains(string(b), secret) {
				t.Errorf("public JSON names %q", secret)
			}
		}
		if md := rep.Markdown(v); strings.Contains(md, diagBlind) || strings.Contains(md, diagDevice) {
			t.Error("public Markdown names the entity")
		}
	}
}

// TestDiagnosticCommandSectionDiscard: a discarded command — the scene's
// Off, answered success and handed to no one — is in the scene's section,
// and a window that starts after it leaves it out.
func TestDiagnosticCommandSectionDiscard(t *testing.T) {
	r, n := diagRig(t)
	r.invoke(diagScene, onoffdef.ClusterID, onoffdef.CmdOff, nil)
	expectDiscard(t, r.discard(), diagScene, "OnOff", "Off")
	rep, err := n.DiagnoseCommand(r.ctx, r.ep(diagScene), time.Time{})
	if err != nil {
		t.Fatal(err)
	}
	secs := sectionsOf(rep)
	if len(secs) != 1 || attr(secs[0], "refusal.1.kind") != "discarded" || attr(secs[0], "refusal.1.status") != contract.StatusSuccess.String() {
		t.Fatalf("sections %+v", secs)
	}
	if attr(secs[0], "refusal.1.age") == "" {
		t.Error("no refusal.1.age")
	}
	later, err := n.DiagnoseCommand(r.ctx, r.ep(diagScene), time.Now().Add(time.Second))
	if err != nil {
		t.Fatal(err)
	}
	if s := sectionsOf(later); len(s) != 1 || attr(s[0], "refusal.1.kind") != "" {
		t.Fatalf("a window after the discard: %+v", s)
	}
}

// TestDiagnosticCompositionSection: a composition report carries a
// summary and one section per entity the plan decided on — the text
// entity without an endpoint, with its verdict and reason.
func TestDiagnosticCompositionSection(t *testing.T) {
	r, n := diagRig(t)
	rep, err := n.DiagnoseComposition(r.ctx)
	if err != nil {
		t.Fatal(err)
	}
	secs := sectionsOf(rep)
	if len(secs) != 5 {
		t.Fatalf("%d sections, want the summary and 3: %+v", len(secs), secs)
	}
	sum := secs[0]
	if sum.Title != "Mapping summary" || attr(sum, "devices") != "1" || attr(sum, "endpoints") != "3" ||
		attr(sum, "mapped") != "3" || attr(sum, "unmapped") != "1" || attr(sum, "dropped") != "0" {
		t.Fatalf("summary %+v", sum)
	}
	// The unmappable entity comes first (not fully mapped), then the
	// served ones by endpoint number.
	if attr(secs[1], "entity") != diagText || attr(secs[1], "result") != "unmappable" || attr(secs[1], "reason") == "" ||
		secs[1].Title != "Mapping of an entity without endpoint" {
		t.Errorf("unmapped section %+v", secs[1])
	}
	for _, s := range secs[2:] {
		if !strings.HasPrefix(s.Title, "Mapping of endpoint ") || attr(s, "result") != "mappable" {
			t.Errorf("mapped section %+v", s)
		}
	}
	pub, err := rep.JSON(diagreport.Public)
	if err != nil {
		t.Fatal(err)
	}
	for _, secret := range []string{diagLamp, diagScene, diagText, diagBlind, diagLabel, diagDevice} {
		if strings.Contains(string(pub), secret) {
			t.Errorf("public JSON names %q", secret)
		}
	}
}

// TestDiagnosticSectionKinds: the mapping has a source for command and
// composition only, and none without plans.
func TestDiagnosticSectionKinds(t *testing.T) {
	plans := func() []*hamapping.Plan { return nil }
	for _, k := range []diagreport.Kind{diagreport.KindPairing, diagreport.KindReachability, diagreport.KindOTA, diagreport.KindCamera, diagreport.KindStartup} {
		if hamapping.DiagnosticSection(k, plans) != nil {
			t.Errorf("%s has a source", k)
		}
	}
	for _, k := range hamapping.DiagnosticKinds() {
		if hamapping.DiagnosticSection(k, plans) == nil {
			t.Errorf("%s has no source", k)
		}
		if hamapping.DiagnosticSection(k, nil) != nil {
			t.Errorf("%s has a source without plans", k)
		}
		src := hamapping.DiagnosticSection(k, plans)
		if got := src(context.Background(), &diagreport.Report{Kind: k}); got != nil {
			t.Errorf("%s: sections %+v without plans", k, got)
		}
	}
}
