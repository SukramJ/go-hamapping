// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package hamapping_test

import (
	"context"
	"testing"

	hacatalog "sukramj.dev/go-ha-catalog"
	"sukramj.dev/go-hamqtt/model"
	codef "thingfabric.dev/go-fabric/cluster/spec/carbonmonoxideconcentrationmeasurement"
	"thingfabric.dev/go-fabric/eligibility"

	"sukramj.dev/go-hamapping"
)

// TestAmbiguousUnitsBuild (decision 121, HM-P4-pre-190): an entity whose
// unit is a spelling go-ha-catalog's AmbiguousUnits rewrites is read as
// the canonical unit everywhere — conversion, a row's unit predicate, a
// value taken from the unit — so for every row and every such spelling,
// a Mappable verdict builds. The standing guard of the class: a unit read
// that bypasses the canonical form makes Map say Mappable and Build
// refuse.
func TestAmbiguousUnitsBuild(t *testing.T) {
	rel, err := hacatalog.LoadRelations()
	if err != nil {
		t.Fatal(err)
	}
	if len(rel.AmbiguousUnits) == 0 {
		t.Fatal("go-ha-catalog lists no ambiguous unit")
	}
	ctx := context.Background()
	mappable := 0
	for _, row := range hamapping.Rows() {
		classes := row.When.DeviceClass
		if len(classes) == 0 {
			classes = []string{""}
		}
		for _, class := range classes {
			for legacy, canonical := range rel.AmbiguousUnits {
				if legacy == canonical {
					continue
				}
				e := entity("e", hacatalog.Platform(row.Platform), model.Description{
					Name: model.L("e"), DeviceClass: model.DeviceClass(class), Unit: model.Unit(legacy),
					StateClass: hacatalog.StateClass("measurement"),
				})
				plan, v := hamapping.Map(testDevice, []model.Entity{e})
				if len(v) != 1 || v[0].State != eligibility.StateMappable {
					continue
				}
				mappable++
				if _, err := plan.Build(ctx); err != nil {
					t.Errorf("row %s, class %q, unit %q: Mappable but Build: %v", row.ID, class, legacy, err)
				}
				plan.Close()
			}
		}
	}
	if mappable < 5 {
		t.Fatalf("%d Mappable (row, class, legacy unit) cases, want at least 5: the guard reads nothing", mappable)
	}
}

// TestSensorLegacyMicroSignUnitValue (HM-P4-pre-190): carbon monoxide in
// "µg/m³" (U+00B5) declares the MeasurementUnit of the U+03BC spelling.
func TestSensorLegacyMicroSignUnitValue(t *testing.T) {
	r := serve(t, sensor("co", "carbon_monoxide", "µg/m³"))
	st, _ := codef.StateFrom(r.values("co", codef.ClusterID))
	if st.MeasurementUnit != codef.MeasurementUnitUgm3 {
		t.Fatalf("MeasurementUnit %v, want Ugm3", st.MeasurementUnit)
	}
}
