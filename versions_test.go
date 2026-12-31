// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 The go-hamapping Authors.

package hamapping_test

import (
	"context"
	"errors"
	"testing"

	"sukramj.dev/go-hamqtt/model"
	"thingfabric.dev/go-fabric/contract"
	"thingfabric.dev/go-fabric/schema"
	"thingfabric.dev/go-fabric/surface"

	"sukramj.dev/go-hamapping"
)

// testPolicies are the surface policies the tests map and serve under.
var testPolicies = surface.Policies{Version: surface.Matter16}

// testVersion is the profile of testPolicies' version.
var testVersion = func() *schema.VersionProfile {
	p, err := testPolicies.Version.Profile()
	if err != nil {
		panic(err)
	}
	return p
}()

// mapped is [hamapping.Map] under testPolicies.
func mapped(tb testing.TB, dev *model.Device, entities []model.Entity, opts ...hamapping.Options) (*hamapping.Plan, []hamapping.Verdict) {
	tb.Helper()
	p, v, err := hamapping.Map(testPolicies, dev, entities, opts...)
	if err != nil {
		tb.Fatal(err)
	}
	return p, v
}

// TestMapRefusesPolicies: a host that names no Matter version, one go-fabric
// does not serve or a level above its version gets go-fabric's error from Map
// and no plan.
func TestMapRefusesPolicies(t *testing.T) {
	for _, c := range []struct {
		name     string
		policies surface.Policies
		want     error
	}{
		{"no version", surface.Policies{}, surface.ErrNoVersion},
		{"a version go-fabric does not serve", surface.Policies{Version: "1.3"}, surface.ErrUnsupportedVersion},
		{"a level of the next version", surface.Policies{Version: surface.Matter16, Level: "1.7"}, surface.ErrLevelAboveVersion},
	} {
		t.Run(c.name, func(t *testing.T) {
			p, v, err := hamapping.Map(c.policies, testDevice, []model.Entity{light("onoff")})
			if !errors.Is(err, c.want) || p != nil || v != nil {
				t.Fatalf("plan %v, verdicts %v, error %v, want %v", p, v, err, c.want)
			}
		})
	}
}

// TestDevicesAreOfTheHostsVersion: the endpoints and the devices, a part
// included, are of the version the host names, whichever go-fabric serves.
func TestDevicesAreOfTheHostsVersion(t *testing.T) {
	for _, info := range surface.Versions() {
		t.Run(string(info.Version), func(t *testing.T) {
			profile, err := info.Version.Profile()
			if err != nil {
				t.Fatal(err)
			}
			p, _, err := hamapping.Map(surface.Policies{Version: info.Version}, testDevice, []model.Entity{
				light("onoff"), entity("smoke", "binary_sensor", model.Description{DeviceClass: "smoke"}),
			})
			if err != nil {
				t.Fatal(err)
			}
			for _, ep := range p.Endpoints {
				if ep.Type.Version != profile || ep.Options.Surface.Version != info.Version {
					t.Errorf("%s: type of Matter %s, policies of %q", ep.Key, ep.Type.Version.Line(), ep.Options.Surface.Version)
				}
			}
			devs, err := p.Build(context.Background())
			if err != nil {
				t.Fatal(err)
			}
			parts := 0
			for _, d := range devs {
				if got := d.Type().Version; got != profile {
					t.Errorf("a device of Matter %s", got.Line())
				}
				for _, part := range d.Parts() {
					parts++
					if got := part.Type().Version; got != profile {
						t.Errorf("a part of Matter %s", got.Line())
					}
				}
			}
			if parts == 0 {
				t.Error("no part built")
			}
		})
	}
}

// TestLevelWithholdsADevice: a level the host sets reaches the devices; one
// whose type it does not know is refused with go-fabric's ErrWithheld and
// names its entity, so the host leaves it out and maps the rest again.
func TestLevelWithholdsADevice(t *testing.T) {
	policies := surface.Policies{Version: surface.Matter16, Level: "1.4"}
	soil := entity("soil", "sensor", model.Description{DeviceClass: "moisture", Unit: "%"})
	p, v, err := hamapping.Map(policies, testDevice, []model.Entity{soil, light("onoff")})
	if err != nil {
		t.Fatal(err)
	}
	if v[0].State == contract.EligibilityUnmappable {
		t.Fatalf("verdict %+v", v[0])
	}
	_, err = p.Build(context.Background())
	var be *hamapping.BuildError
	if !errors.Is(err, surface.ErrWithheld) || !errors.As(err, &be) || be.Owner != "soil" {
		t.Fatalf("error %v, want ErrWithheld of soil", err)
	}
}
