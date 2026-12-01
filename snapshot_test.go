// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package hamapping_test

import (
	"testing"

	hacatalog "sukramj.dev/go-ha-catalog"
	"sukramj.dev/go-hamqtt/model"
	modeselectdef "thingfabric.dev/go-fabric/cluster/spec/modeselect"

	"sukramj.dev/go-hamapping"
)

// TestDescriptionIsReadAtMap: Map takes a snapshot of each description;
// a mutation afterwards changes neither Apply nor a command
// (HM-P0-state-21: the options were read live by Apply but copied by the
// build, so a reorder reported the wrong CurrentMode). The command
// carries the consumer's own entity.
func TestDescriptionIsReadAtMap(t *testing.T) {
	e := entity("sel", hacatalog.PlatformSelect, model.Description{
		Name: model.L("Program"), Options: &model.Enum{Codes: []string{"eco", "normal", "intensive"}},
	})
	r := serve(t, e)
	e.Desc().Options.Codes[0], e.Desc().Options.Codes[1] = "normal", "eco"
	e.Desc().Options.Codes = append(e.Desc().Options.Codes, "turbo")
	r.apply("sel", value("normal"))
	if st, _ := modeselectdef.StateFrom(r.values("sel", modeselectdef.ClusterID)); st.CurrentMode != 1 {
		t.Fatalf("CurrentMode %d after a mutation, want 1 (the snapshot's index)", st.CurrentMode)
	}
	r.invoke("sel", modeselectdef.ClusterID, modeselectdef.CmdChangeToMode, modeselectdef.ChangeToModeRequest{NewMode: 2})
	c := r.command()
	expect(t, c, hamapping.MethodSelectOption, "intensive")
	if c.Entity != e {
		t.Fatalf("command entity %T %p, want the consumer's %p", c.Entity, c.Entity, e)
	}
	r.noMore()
}
