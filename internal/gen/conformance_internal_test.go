// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package gen

import "testing"

// TestCommandPresence: the guard-skipped handler refuses exactly where
// go-fabric serves the command without a handler (decision 100), read from
// go-fabric's conformance: where it is mandatory — always, or by the
// FeatureMap bits; never for an optional command, which a refusing handler
// would add to the cluster (HM-P1-pre-150).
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
		got, err := commandPresence(defs[c.cluster], c.cmd)
		if err != nil || got != c.want {
			t.Errorf("%s %s: %q, %v; want %q", c.cluster, c.cmd, got, err, c.want)
		}
	}
	if _, err := commandPresence(defs["OnOff"], "NoSuchCommand"); err == nil {
		t.Error("an unknown command is accepted")
	}
}
