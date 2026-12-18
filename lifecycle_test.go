// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package hamapping_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"sukramj.dev/go-hamqtt/model"
	"thingfabric.dev/go-fabric/cluster/spec"
	onoffdef "thingfabric.dev/go-fabric/cluster/spec/onoff"
	"thingfabric.dev/go-fabric/fabrictest"

	"sukramj.dev/go-hamapping"
)

// The plan's life cycle (phase-2 review, X3).

// HM-P2-conc-101: Close is final for Build too.
func TestBuildAfterCloseRefused(t *testing.T) {
	p, _ := hamapping.Map(testDevice, []model.Entity{light("onoff")})
	p.Close()
	if devs, err := p.Build(context.Background()); err == nil {
		t.Fatalf("Build after Close: %d devices, nil error", len(devs))
	}
}

// Apply before Build, Close twice, Apply after Close, Build after Build.
func TestPlanOrderingHolds(t *testing.T) {
	p, _ := hamapping.Map(testDevice, []model.Entity{light("onoff")})
	ps := p.Apply(context.Background(), "light", on(map[string]any{"state": "ON"}))
	if len(ps) != 1 || !errors.Is(ps[0].Err, hamapping.ErrNotBuilt) {
		t.Fatalf("Apply before Build: %+v", ps)
	}
	if _, err := p.Build(context.Background()); err != nil {
		t.Fatal(err)
	}
	p.Close()
	p.Close()
	for _, x := range p.Apply(context.Background(), "light", on(map[string]any{"state": "OFF"})) {
		if x.Err != nil {
			t.Fatalf("Apply after Close: %+v", x)
		}
	}
	if _, err := p.Build(context.Background()); err == nil {
		t.Fatal("built twice")
	}
}

// Close from inside OnChange (a controller's request re-entering) does not
// deadlock; the command in hand arrives, the next handle command is
// refused.
func TestCloseInsideOnChange(t *testing.T) {
	r := serve(t, light("onoff"))
	r.plan.OnChange(func(_ context.Context, c model.Command) { r.plan.Close(); r.cmds <- c })
	done := make(chan error, 1)
	go func() {
		_, err := fabrictest.Invoke(r.ctx, r.pair, r.ep("light"), spec.CustomRequest{Cluster: onoffdef.ClusterID, Command: onoffdef.CmdOn, Fields: nil})
		done <- err
	}()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("On: %v", err)
		}
	case <-time.After(20 * time.Second):
		t.Fatal("deadlock: Close inside OnChange")
	}
	expect(t, r.command(), "", `{"state":"ON"}`)
}

// HM-P2-cmd-53 (decision 106) documents what a change line does after
// Close: it cannot refuse, so a light's Off is answered success and
// reaches no one (Plan.Close). This guard pins that behaviour; a change
// of it is a decision.
func TestChangeLineAfterCloseReachesNoOne(t *testing.T) {
	r := serve(t, light("onoff"))
	r.apply("light", on(map[string]any{"state": "ON"}))
	r.plan.Close()
	r.plan.OnChange(func(context.Context, model.Command) { t.Error("a command reached OnChange after Close") })
	if _, err := fabrictest.Invoke(r.ctx, r.pair, r.ep("light"), spec.CustomRequest{Cluster: onoffdef.ClusterID, Command: onoffdef.CmdOff, Fields: nil}); err != nil {
		t.Fatalf("Off after Close: %v (a change line answers success)", err)
	}
}
