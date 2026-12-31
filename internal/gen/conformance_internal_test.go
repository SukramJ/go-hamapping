// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 The go-hamapping Authors.

package gen

import (
	"testing"

	"sukramj.dev/go-hamapping/internal/rowfile"
)

// TestCommandPresence: the guard-skipped handler refuses exactly where
// go-fabric serves the command without a handler, read from go-fabric's
// conformance: where it is mandatory — always, or by the FeatureMap bits; never
// for an optional command, which a refusing handler would add to the cluster.
func TestCommandPresence(t *testing.T) {
	for _, c := range []struct{ cluster, cmd, want string }{
		{"WindowCovering", "StopMotion", ""}, // M
		{"WindowCovering", "GoToTiltPercentage", "slices.Contains([]uint32{0x12}, uint32(d.Features)&0x12)"}, // TL & PA_TL, [TL]: optional with TL alone
		{"WindowCovering", "GoToLiftPercentage", "slices.Contains([]uint32{0x5}, uint32(d.Features)&0x5)"},   // LF & PA_LF, [LF]
		{"RvcOperationalState", "GoHome", "false"},                                                           // O
		{"RvcOperationalState", "Pause", "false"},                                                            // Resume, O: not by features
		{"OnOff", "On", "slices.Contains([]uint32{0x0}, uint32(d.Features)&0x4)"},                            // !OFFONLY
		{"OnOff", "Off", ""},
	} {
		got, err := commandPresence(tableDefs(t)[c.cluster], c.cmd)
		if err != nil || got != c.want {
			t.Errorf("%s %s: %q, %v; want %q", c.cluster, c.cmd, got, err, c.want)
		}
	}
	if _, err := commandPresence(tableDefs(t)["OnOff"], "NoSuchCommand"); err == nil {
		t.Error("an unknown command is accepted")
	}
}

// TestUnknownIsDecided: every binary_sensor row with a device type says that the entity is
// unreachable while its state is unknown, and serves the state in an attribute
// that cannot be null; no other row says so (docs/by_design.md).
func TestUnknownIsDecided(t *testing.T) {
	files, err := rowfile.Load("../../rows")
	if err != nil {
		t.Fatal(err)
	}
	for i := range files {
		for j := range files[i].Rows {
			r := &files[i].Rows[j]
			held := ""
			for k := range r.Clusters {
				c := &r.Clusters[k]
				if c.Options != nil && c.Options.Current == "state" {
					held = c.Cluster
				}
				for l := range c.Attributes {
					a := &c.Attributes[l]
					if a.From != "state" {
						continue
					}
					pt, _, err := field(tableDefs(t)[c.Cluster], a.Attribute)
					if err != nil {
						t.Fatal(err)
					}
					if _, null := nullable(pt); !null {
						held = c.Cluster + " " + a.Attribute
					}
				}
			}
			stated := r.Unknown == rowfile.Unreachable
			if stated != (files[i].Platform == "binary_sensor" && r.Type != "") {
				t.Errorf("%s/%s: unknown %q", files[i].Platform, r.ID, r.Unknown)
			}
			if stated && held == "" {
				t.Errorf("%s/%s: unknown %q, but no attribute that cannot be null serves the state", files[i].Platform, r.ID, r.Unknown)
			}
		}
	}
}
