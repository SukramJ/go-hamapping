// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 The go-hamapping Authors.

package hamapping_test

import (
	"testing"

	hacatalog "sukramj.dev/go-ha-catalog"
	"sukramj.dev/go-hamqtt/model"
	"thingfabric.dev/go-fabric/cluster/spec"
	onoffdef "thingfabric.dev/go-fabric/cluster/spec/onoff"
	"thingfabric.dev/go-fabric/fabrictest"
)

func TestSwitchRoundTrip(t *testing.T) {
	r := serve(t, entity("plug", hacatalog.PlatformSwitch, model.Description{Name: model.L("Plug"), DeviceClass: "outlet"}))
	r.apply("plug", model.State{Value: "ON", Available: true})
	if st, _ := onoffdef.StateFrom(r.values("plug", onoffdef.ClusterID)); !st.OnOff {
		t.Fatalf("OnOff %+v after ON", st)
	}
	if _, err := fabrictest.Invoke(r.ctx, r.pair, r.ep("plug"), spec.CustomRequest{Cluster: onoffdef.ClusterID, Command: onoffdef.CmdOff, Fields: nil}); err != nil {
		t.Fatal(err)
	}
	expect(t, r.command(), "", "OFF")
	r.apply("plug", model.State{Available: false})
	if r.reachable("plug") {
		t.Fatal("reachable after Available false")
	}
}
