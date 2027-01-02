// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 The go-hamapping Authors.

package hamapping

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"testing"

	hacatalog "sukramj.dev/go-ha-catalog"
	"sukramj.dev/go-hamqtt/model"
	"thingfabric.dev/go-fabric/contract"
	"thingfabric.dev/go-fabric/device"
	"thingfabric.dev/go-fabric/schema"
	"thingfabric.dev/go-fabric/surface"
)

// snLight is a light whose effect list and color modes list have n
// entries each.
func snLight(key string, n int) model.Entity {
	effects := make([]any, n)
	modes := make([]any, n)
	for i := range n {
		effects[i] = fmt.Sprintf("effect %d", i)
		modes[i] = fmt.Sprintf("mode%d", i)
	}
	modes[n-1] = "hs"
	return &model.Basic{EntityKey: key, EntityPlatform: hacatalog.PlatformLight, Description: model.Description{
		Name:  model.L("Lamp"),
		Extra: map[string]any{"supported_color_modes": modes, "effect_list": effects},
	}}
}

// snCover is a cover stating n feature flags by name: its rows test the
// flags on every Apply.
func snCover(key string, n int) model.Entity {
	flags := []any{"open", "close", "set_position"}
	for i := len(flags); i < n; i++ {
		flags = append(flags, fmt.Sprintf("flag_%d", i))
	}
	return &model.Basic{EntityKey: key, EntityPlatform: hacatalog.PlatformCover, Description: model.Description{
		Name: model.L("Shade"), DeviceClass: "shade",
		Extra: map[string]any{"supported_features": flags},
	}}
}

// TestApplyCostIsIndependentOfListLength: the description's conditions are
// decided once and its lists are copied at Map, so Apply allocates the same for
// a short and a long list.
func TestApplyCostIsIndependentOfListLength(t *testing.T) {
	bytesPerApply := func(n int) float64 {
		p, vs := mapped16(t, fzDevice, []model.Entity{snCover("l", n)})
		if len(vs) != 1 || vs[0].State == contract.EligibilityUnmappable {
			t.Fatalf("n=%d: %+v", n, vs)
		}
		if _, err := p.Build(context.Background()); err != nil {
			t.Fatal(err)
		}
		defer p.Close()
		st := model.State{Value: "open", Available: true, Extra: map[string]any{"current_position": 40}}
		p.Apply(context.Background(), "l", st)
		res := testing.Benchmark(func(b *testing.B) {
			b.Helper()
			b.ReportAllocs()
			for b.Loop() {
				p.Apply(context.Background(), "l", st)
			}
		})
		return float64(res.AllocedBytesPerOp())
	}
	// Bytes, not allocations: a copied list is one allocation whatever its
	// length. Not parallel: the measure is process-wide.
	short, long := bytesPerApply(3), bytesPerApply(maxListEntries)
	if long > short*1.1 {
		t.Fatalf("Apply allocates %v bytes for a list of %d, %v for 3", long, maxListEntries, short)
	}
}

// TestMapRefuses: a list longer than maxListEntries, a duplicate key, and
// peer text in a reason is quoted.
func TestMapRefuses(t *testing.T) {
	_, vs := mapped16(t, fzDevice, []model.Entity{snLight("long", maxListEntries+1)})
	if vs[0].State != contract.EligibilityUnmappable || !strings.Contains(vs[0].Reason, "more than 1024") {
		t.Fatalf("long list: %+v", vs[0])
	}
	big := map[string]any{}
	for i := range maxListEntries + 1 {
		big[fmt.Sprint(i)] = i
	}
	wide := snLight("wide", 2).(*model.Basic)
	wide.Description.Extra["nested"] = map[string]any{"m": big}
	_, vs = mapped16(t, fzDevice, []model.Entity{wide})
	if vs[0].State != contract.EligibilityUnmappable || !strings.Contains(vs[0].Reason, "more than 1024") {
		t.Fatalf("large map: %+v", vs[0])
	}
	_, vs = mapped16(t, fzDevice, []model.Entity{snLight("a", 2), snLight("a", 2)})
	if vs[0].State == contract.EligibilityUnmappable || vs[1].State != contract.EligibilityUnmappable || !strings.Contains(vs[1].Reason, `duplicate key "a"`) {
		t.Fatalf("duplicate key: %+v", vs)
	}
	forged := "x\nERROR forged"
	_, vs = mapped16(t, fzDevice, []model.Entity{
		&model.Basic{EntityKey: "s", EntityPlatform: hacatalog.PlatformSensor, Description: model.Description{DeviceClass: model.DeviceClass(forged)}},
		&model.Basic{EntityKey: "b", EntityPlatform: hacatalog.Platform("no\rplatform"), Description: model.Description{}},
	})
	for _, v := range vs {
		if strings.ContainsAny(v.Reason, "\n\r") {
			t.Errorf("%s: reason carries a raw control character: %q", v.Key, v.Reason)
		}
	}
}

// TestCloseDropsTheCallbacks: after Close, a command reaches no callback.
func TestCloseDropsTheCallbacks(t *testing.T) {
	p, _ := mapped16(t, fzDevice, []model.Entity{snLight("l", 2)})
	called := 0
	p.OnChange(func(context.Context, model.Command) error { called++; return nil })
	p.OnDiscard(func(context.Context, Discard) { called++ })
	p.Close()
	p.deliver(t.Context(), model.Command{})
	p.deliverDiscard(t.Context(), Discard{})
	if called != 0 {
		t.Fatalf("%d callbacks after Close", called)
	}
}

// TestLockPortReportsAnUndeliveredCommand: the lock port's commands answer an
// error when the command reaches no one, instead of success; each of LockDoor
// and UnlockDoor emits the row's handle command.
func TestLockPortReportsAnUndeliveredCommand(t *testing.T) {
	p, vs := mapped16(t, fzDevice, []model.Entity{&model.Basic{EntityKey: "lk", EntityPlatform: hacatalog.PlatformLock, Description: model.Description{Name: model.L("Door")}}})
	if vs[0].State == contract.EligibilityUnmappable {
		t.Fatalf("lock: %+v", vs[0])
	}
	b := p.bindings["lk"]
	ci := slices.IndexFunc(b.row.Clusters, func(c clusterSpec) bool { return c.Name == "DoorLock" })
	s := &lockSource{b: b, ci: ci}
	if err := s.LockDoor(context.Background()); err == nil {
		t.Fatal("LockDoor without OnChange: nil, want an error")
	}
	var got []string
	p.OnChange(func(_ context.Context, c model.Command) error { got = append(got, c.Method); return nil })
	if err := s.LockDoor(context.Background()); err != nil || len(got) != 1 {
		t.Fatalf("LockDoor: %v, %v", err, got)
	}
	if err := s.UnlockDoor(context.Background()); err != nil || len(got) != 2 {
		t.Fatalf("UnlockDoor: %v, %v", err, got)
	}
}

// TestAboveInt64: a uint64 above MaxInt64 is above every bound, not below.
func TestAboveInt64(t *testing.T) {
	if !aboveInt64(uint64(1<<63)) || aboveInt64(uint64(1<<63-1)) || aboveInt64(int64(-1)) || aboveInt64(int8(5)) {
		t.Fatal("aboveInt64")
	}
	b := &binding{}
	lo, hi := int64(10), int64(20)
	if got := atLeast(b, uint64(1<<63), 0, 0, &lo); got != 1<<63 {
		t.Errorf("atLeast(2^63, 10) = %d, want 2^63", got)
	}
	if got := atMost(b, uint64(1<<63), 0, 0, &hi); got != 20 {
		t.Errorf("atMost(2^63, 20) = %d, want 20", got)
	}
}

// TestCallbacksReceiveTheContext: OnChange and OnDiscard receive the
// context of the call that delivered the command (go-fabric issue 811),
// so a host's values reach the daemon's work: the lock port's LockDoor
// and a discarded command each hand on the context they were given.
func TestCallbacksReceiveTheContext(t *testing.T) {
	type key struct{}
	ctx := context.WithValue(t.Context(), key{}, "request")
	p, vs := mapped16(t, fzDevice, []model.Entity{&model.Basic{EntityKey: "lk", EntityPlatform: hacatalog.PlatformLock, Description: model.Description{Name: model.L("Door")}}})
	if vs[0].State == contract.EligibilityUnmappable {
		t.Fatalf("lock: %+v", vs[0])
	}
	b := p.bindings["lk"]
	ci := slices.IndexFunc(b.row.Clusters, func(c clusterSpec) bool { return c.Name == "DoorLock" })
	var got []any
	p.OnChange(func(ctx context.Context, _ model.Command) error { got = append(got, ctx.Value(key{})); return nil })
	p.OnDiscard(func(ctx context.Context, _ Discard) { got = append(got, ctx.Value(key{})) })
	if err := (&lockSource{b: b, ci: ci}).LockDoor(ctx); err != nil {
		t.Fatal(err)
	}
	p.deliverDiscard(ctx, Discard{})
	if len(got) != 2 || got[0] != "request" || got[1] != "request" {
		t.Fatalf("the callbacks' context values: %v, want [request request]", got)
	}
}

// mapped16 is [Map] under a plain Matter 1.6.
func mapped16(tb testing.TB, dev *model.Device, entities []model.Entity, opts ...Options) (*Plan, []Verdict) {
	tb.Helper()
	p, v, err := Map(surface.Policies{Version: surface.Matter16}, dev, entities, opts...)
	if err != nil {
		tb.Fatal(err)
	}
	return p, v
}

// TestRowWithoutATypeAtTheVersion: a row whose device type, or a part's, the
// host's Matter version does not have is no mapping, and the verdict names the
// version.
func TestRowWithoutATypeAtTheVersion(t *testing.T) {
	p, err := newPlan(surface.Policies{Version: surface.Matter16}, fzDevice, Options{})
	if err != nil {
		t.Fatal(err)
	}
	none := func(*schema.VersionProfile) *device.Type { return nil }
	for _, r := range []rowSpec{
		{ID: "light/none", Type: none, State: contract.EligibilityMappable},
		{ID: "light/none", Type: device.OnOffLightType, Parts: []partSpec{{Type: none}}, State: contract.EligibilityMappable},
	} {
		v := verdict(p.version, snLight("l", 1), &r)
		if v.State != contract.EligibilityUnmappable || v.DeviceType != 0 || v.Reason != "Matter 1.6 has no device type for row light/none" {
			t.Errorf("verdict %+v", v)
		}
	}
}
