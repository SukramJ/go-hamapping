// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 The go-hamapping Authors.

package hamapping_test

import (
	"testing"
	"time"

	hacatalog "sukramj.dev/go-ha-catalog"
	"sukramj.dev/go-hamqtt/model"
	"thingfabric.dev/go-fabric/cluster/spec"
	valvedef "thingfabric.dev/go-fabric/cluster/spec/valveconfigurationandcontrol"
	"thingfabric.dev/go-fabric/contract"

	"sukramj.dev/go-hamapping"
)

// TestValveOpenDuration: Home Assistant's open_valve takes no duration, so an
// Open that is to end by itself — by its OpenDuration, or without one by
// DefaultOpenDuration — is refused with FAILURE and opens nothing; an Open
// without a limit opens.
func TestValveOpenDuration(t *testing.T) {
	r := serve(t, entity("valve", hacatalog.PlatformValve, model.Description{Extra: map[string]any{"supported_features": 3}}))
	const cl, open = valvedef.ClusterID, valvedef.CmdOpen
	opens := func(req valvedef.OpenRequest) {
		t.Helper()
		r.invoke("valve", cl, open, req)
		expect(t, r.command(), hamapping.MethodOpenValve, "OPEN")
		r.noMore()
	}
	limited := valvedef.OpenRequest{OpenDuration: new(spec.ValueOf(uint32(60)))}
	unlimited := valvedef.OpenRequest{OpenDuration: new(spec.NullOf[uint32]())}

	r.refused("valve", cl, open, limited, contract.StatusFailure)
	if err := r.site.Advance(r.ctx, 2*time.Minute); err != nil {
		t.Fatal(err)
	}
	r.noMore()
	opens(valvedef.OpenRequest{})
	opens(unlimited)

	// The default is the duration of an Open that carries none.
	r.write("valve", cl, valvedef.AttrDefaultOpenDuration, spec.Uint(uint32(60)))
	r.refused("valve", cl, open, valvedef.OpenRequest{}, contract.StatusFailure)
	r.refused("valve", cl, open, limited, contract.StatusFailure)
	opens(unlimited)
}

// TestValveOpenTargetLevel: the row serves no Level feature, so an Open that
// carries a TargetLevel is refused and does not open the valve fully.
func TestValveOpenTargetLevel(t *testing.T) {
	r := serve(t, entity("valve", hacatalog.PlatformValve, model.Description{Extra: map[string]any{"supported_features": 7}}))
	r.refused("valve", valvedef.ClusterID, valvedef.CmdOpen, valvedef.OpenRequest{TargetLevel: new(uint8(30))}, contract.StatusConstraintError)
}
