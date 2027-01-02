// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 The go-hamapping Authors.

package hamapping_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"sukramj.dev/go-hamqtt/model"
	"thingfabric.dev/go-fabric/cluster/spec"
	levelcontroldef "thingfabric.dev/go-fabric/cluster/spec/levelcontrol"
	onoffdef "thingfabric.dev/go-fabric/cluster/spec/onoff"
	"thingfabric.dev/go-fabric/fabrictest"

	"sukramj.dev/go-hamapping"
)

// The plan's life cycle.

// Close is final for Build too.
func TestBuildAfterCloseRefused(t *testing.T) {
	p, _ := mapped(t, testDevice, []model.Entity{light("onoff")})
	p.Close()
	if devs, err := p.Build(context.Background()); err == nil {
		t.Fatalf("Build after Close: %d devices, nil error", len(devs))
	}
}

// Apply before Build, Close twice, Apply after Close, Build after Build.
func TestPlanOrderingHolds(t *testing.T) {
	p, _ := mapped(t, testDevice, []model.Entity{light("onoff")})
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
	r.plan.OnChange(func(_ context.Context, c model.Command) error { r.plan.Close(); r.cmds <- c; return nil })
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

// A change line after Close cannot refuse, so a light's level is answered success
// and reaches no one (Plan.Close); its Off is refused (TestOnOffUndelivered).
func TestChangeLineAfterCloseReachesNoOne(t *testing.T) {
	r := serve(t, light("brightness"))
	r.apply("light", on(map[string]any{"state": "ON", "brightness": 128}))
	r.plan.Close()
	r.plan.OnChange(func(context.Context, model.Command) error {
		t.Error("a command reached OnChange after Close")
		return nil
	})
	if _, err := fabrictest.Invoke(r.ctx, r.pair, r.ep("light"), spec.CustomRequest{Cluster: levelcontroldef.ClusterID, Command: levelcontroldef.CmdMoveToLevel, Fields: levelcontroldef.MoveToLevelRequest{Level: 254}}); err != nil {
		t.Fatalf("MoveToLevel after Close: %v (a change line answers success)", err)
	}
}
