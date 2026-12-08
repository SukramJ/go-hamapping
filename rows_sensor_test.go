// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package hamapping_test

import (
	"strings"
	"testing"

	"sukramj.dev/go-hamqtt/model"
	airqualitydef "thingfabric.dev/go-fabric/cluster/spec/airquality"
	booleanstatedef "thingfabric.dev/go-fabric/cluster/spec/booleanstate"
	co2def "thingfabric.dev/go-fabric/cluster/spec/carbondioxideconcentrationmeasurement"
	codef "thingfabric.dev/go-fabric/cluster/spec/carbonmonoxideconcentrationmeasurement"
	epmdef "thingfabric.dev/go-fabric/cluster/spec/electricalpowermeasurement"
	flowdef "thingfabric.dev/go-fabric/cluster/spec/flowmeasurement"
	no2def "thingfabric.dev/go-fabric/cluster/spec/nitrogendioxideconcentrationmeasurement"
	pm10def "thingfabric.dev/go-fabric/cluster/spec/pm10concentrationmeasurement"
	pm25def "thingfabric.dev/go-fabric/cluster/spec/pm25concentrationmeasurement"
	radondef "thingfabric.dev/go-fabric/cluster/spec/radonconcentrationmeasurement"
	soildef "thingfabric.dev/go-fabric/cluster/spec/soilmeasurement"
	tvocdef "thingfabric.dev/go-fabric/cluster/spec/totalvolatileorganiccompoundsconcentrationmeasurement"
	"thingfabric.dev/go-fabric/contract"
	"thingfabric.dev/go-fabric/datatype"
	"thingfabric.dev/go-fabric/device"

	"sukramj.dev/go-hamapping"
)

func TestSensorCarbonDioxide(t *testing.T) {
	r := serve(t, sensor("co2", "carbon_dioxide", "ppm"))
	wantType(t, r, "co2", device.AirQualitySensorType(), contract.EligibilityMappable)
	if st, _ := co2def.StateFrom(r.values("co2", co2def.ClusterID)); st.MeasuredValue != nil ||
		st.MeasurementUnit != co2def.MeasurementUnitPpm || st.MeasurementMedium != co2def.MeasurementMediumAir {
		t.Fatalf("before a state %+v", st)
	}
	r.apply("co2", value(612.0))
	st, _ := co2def.StateFrom(r.values("co2", co2def.ClusterID))
	if st.MeasuredValue == nil || *st.MeasuredValue != 612 {
		t.Fatalf("MeasuredValue %v, want 612", st.MeasuredValue)
	}
	if aq, _ := airqualitydef.StateFrom(r.values("co2", airqualitydef.ClusterID)); aq.AirQuality != airqualitydef.AirQualityGood {
		t.Fatalf("AirQuality %v, want Good", aq.AirQuality)
	}
}

// TestSensorAirQualityGraded (decision 117): the carbon_dioxide, pm25 and
// pm10 rows serve the AirQuality go-fabric grades from the concentration
// on its pollutant bands (CO2 in ppm: Good to 1000, Poor to 2000,
// VeryPoor above; PM2.5 and PM10 in µg/m³ on the WHO 2021 24-hour
// guideline and interim targets), in the grades the row selects: a
// reading in each band reads its grade, a band edge the lower grade, and
// a state without a reading Unknown with a null MeasuredValue.
func TestSensorAirQualityGraded(t *testing.T) {
	type band struct {
		v    float64
		want airqualitydef.AirQualityEnum
	}
	for _, c := range []struct {
		key, class, unit string
		cluster          datatype.ClusterID
		features         airqualitydef.Feature
		bands            []band
	}{
		{"co2", "carbon_dioxide", "ppm", co2def.ClusterID, airqualitydef.FeatureVeryPoor, []band{
			{0, airqualitydef.AirQualityGood},
			{1000, airqualitydef.AirQualityGood},
			{1001, airqualitydef.AirQualityPoor},
			{2000, airqualitydef.AirQualityPoor},
			{2500, airqualitydef.AirQualityVeryPoor},
		}},
		{"pm25", "pm25", "μg/m³", pm25def.ClusterID, allGrades, []band{
			{8, airqualitydef.AirQualityGood},
			{15, airqualitydef.AirQualityGood},
			{20, airqualitydef.AirQualityFair},
			{30, airqualitydef.AirQualityModerate},
			{45, airqualitydef.AirQualityPoor},
			{60, airqualitydef.AirQualityVeryPoor},
			{75, airqualitydef.AirQualityVeryPoor},
			{80, airqualitydef.AirQualityExtremelyPoor},
		}},
		{"pm10", "pm10", "μg/m³", pm10def.ClusterID, allGrades, []band{
			{30, airqualitydef.AirQualityGood},
			{45, airqualitydef.AirQualityGood},
			{48, airqualitydef.AirQualityFair},
			{60, airqualitydef.AirQualityModerate},
			{90, airqualitydef.AirQualityPoor},
			{120, airqualitydef.AirQualityVeryPoor},
			{200, airqualitydef.AirQualityExtremelyPoor},
		}},
	} {
		t.Run(c.key, func(t *testing.T) {
			r := serve(t, sensor(c.key, c.class, c.unit))
			wantType(t, r, c.key, device.AirQualitySensorType(), contract.EligibilityMappable)
			if got := airqualitydef.Feature(r.values(c.key, airqualitydef.ClusterID)[0xFFFC].El.Uint); got != c.features {
				t.Fatalf("AirQuality FeatureMap %#x, want %#x", got, c.features)
			}
			readAQ := func() airqualitydef.AirQualityEnum {
				aq, _ := airqualitydef.StateFrom(r.values(c.key, airqualitydef.ClusterID))
				return aq.AirQuality
			}
			if got := readAQ(); got != airqualitydef.AirQualityUnknown {
				t.Fatalf("before a state: AirQuality %v, want Unknown", got)
			}
			for _, b := range c.bands {
				r.apply(c.key, value(b.v))
				if got := readAQ(); got != b.want {
					t.Errorf("%v %s: AirQuality %v, want %v", b.v, c.unit, got, b.want)
				}
				if mv := measuredValue(t, r, c.key, c.cluster); mv == nil || float64(*mv) != b.v {
					t.Errorf("%v %s: MeasuredValue %v", b.v, c.unit, mv)
				}
			}
			r.apply(c.key, model.State{Available: false})
			if r.reachable(c.key) {
				t.Fatal("reachable while unavailable")
			}
			r.apply(c.key, value("unknown"))
			if got := readAQ(); got != airqualitydef.AirQualityUnknown {
				t.Fatalf("unknown state: AirQuality %v, want Unknown", got)
			}
			if mv := measuredValue(t, r, c.key, c.cluster); mv != nil {
				t.Fatalf("unknown state: MeasuredValue %v, want null", *mv)
			}
		})
	}
}

// allGrades are the four optional AirQuality grades.
const allGrades = airqualitydef.FeatureFair | airqualitydef.FeatureModerate | airqualitydef.FeatureVeryPoor | airqualitydef.FeatureExtremelyPoor

// measuredValue is the MeasuredValue of a concentration cluster; the ten
// share the base cluster's layout.
func measuredValue(t *testing.T, r *rig, key string, cluster datatype.ClusterID) *float32 {
	t.Helper()
	st, _ := co2def.StateFrom(r.values(key, cluster))
	return st.MeasuredValue
}

// TestSensorAirQualityUnknown (decision 117): the seven further
// concentration kinds have no guideline in go-fabric's bands, so their
// AirQuality reads Unknown whatever the reading.
func TestSensorAirQualityUnknown(t *testing.T) {
	sensors := map[string][2]string{
		"co": {"carbon_monoxide", "ppm"}, "pm1": {"pm1", "μg/m³"}, "voc": {"volatile_organic_compounds", "μg/m³"},
		"vocp": {"volatile_organic_compounds_parts", "ppm"}, "no2": {"nitrogen_dioxide", "ppm"},
		"o3": {"ozone", "μg/m³"}, "radon": {"radon", "Bq/m³"},
	}
	es := make([]model.Entity, 0, len(sensors))
	for k, s := range sensors {
		es = append(es, sensor(k, s[0], s[1]))
	}
	r := serve(t, es...)
	for k := range sensors {
		r.apply(k, value(5000.0))
		if aq, _ := airqualitydef.StateFrom(r.values(k, airqualitydef.ClusterID)); aq.AirQuality != airqualitydef.AirQualityUnknown {
			t.Errorf("%s: AirQuality %v, want Unknown", k, aq.AirQuality)
		}
	}
}

// TestSensorAirQualityUnit: a graded row takes the unit go-fabric's bands
// are in; another unit of the class is not converted and not mapped.
func TestSensorAirQualityUnit(t *testing.T) {
	_, v := hamapping.Map(testDevice, []model.Entity{sensor("co2", "carbon_dioxide", "ppb")})
	if len(v) != 1 || v[0].State != contract.EligibilityUnmappable || v[0].Reason != `unit "ppb" of device_class "carbon_dioxide" has no conversion in row sensor/carbon_dioxide` {
		t.Fatalf("verdicts %+v", v)
	}
}

// TestSensorConcentrationUnits: a class with ratio and mass units keeps
// its unit's family on the wire — no molar mass is assumed.
func TestSensorConcentrationUnits(t *testing.T) {
	r := serve(t, sensor("co_ppb", "carbon_monoxide", "ppb"), sensor("co_mg", "carbon_monoxide", "mg/m³"),
		sensor("no2", "nitrogen_dioxide", "ppm"), sensor("tvoc", "volatile_organic_compounds", "mg/m³"),
		sensor("radon", "radon", "pCi/L"))
	r.apply("co_ppb", value(1500.0))
	r.apply("co_mg", value(2.5))
	r.apply("no2", value(0.04))
	r.apply("tvoc", value(0.3))
	r.apply("radon", value(2.0))
	ppb, _ := codef.StateFrom(r.values("co_ppb", codef.ClusterID))
	mg, _ := codef.StateFrom(r.values("co_mg", codef.ClusterID))
	no2, _ := no2def.StateFrom(r.values("no2", no2def.ClusterID))
	tvoc, _ := tvocdef.StateFrom(r.values("tvoc", tvocdef.ClusterID))
	radon, _ := radondef.StateFrom(r.values("radon", radondef.ClusterID))
	for _, c := range []struct {
		name       string
		got, want  float32
		unit, wunt uint8
	}{
		{"CO ppb", *ppb.MeasuredValue, 1.5, uint8(ppb.MeasurementUnit), uint8(codef.MeasurementUnitPpm)},
		{"CO mg/m³", *mg.MeasuredValue, 2500, uint8(mg.MeasurementUnit), uint8(codef.MeasurementUnitUgm3)},
		{"NO2 ppm", *no2.MeasuredValue, 40, uint8(no2.MeasurementUnit), uint8(no2def.MeasurementUnitPpb)},
		{"TVOC mg/m³", *tvoc.MeasuredValue, 300, uint8(tvoc.MeasurementUnit), uint8(tvocdef.MeasurementUnitUgm3)},
		{"radon pCi/L", *radon.MeasuredValue, 74, uint8(radon.MeasurementUnit), uint8(radondef.MeasurementUnitBqm3)},
	} {
		if c.got < c.want*0.999 || c.got > c.want*1.001 || c.unit != c.wunt {
			t.Errorf("%s: %v unit %d, want %v unit %d", c.name, c.got, c.unit, c.want, c.wunt)
		}
	}
}

func TestSensorAirQualityPredicates(t *testing.T) {
	for class, unit := range map[string]string{
		"pm1": "μg/m³", "pm25": "μg/m³", "pm10": "μg/m³", "ozone": "μg/m³",
		"volatile_organic_compounds_parts": "ppb",
	} {
		_, v := hamapping.Map(testDevice, []model.Entity{sensor("s", class, unit)})
		if v[0].Row != "sensor/"+class || v[0].State != contract.EligibilityMappable ||
			v[0].DeviceType != device.AirQualitySensorType().ID {
			t.Errorf("%s: %+v", class, v[0])
		}
	}
}

func TestSensorElectricalQuantities(t *testing.T) {
	r := serve(t, sensor("va", "apparent_power", "kVA"), sensor("var", "reactive_power", "var"),
		sensor("hz", "frequency", "Hz"), sensor("pf", "power_factor", "%"), sensor("ratio", "power_factor", ""))
	for _, k := range []string{"va", "var", "hz", "pf", "ratio"} {
		wantType(t, r, k, device.ElectricalSensorType(), contract.EligibilityMappable)
	}
	r.apply("va", value(1.5))
	r.apply("var", value(230.0))
	r.apply("hz", value(50.02))
	r.apply("pf", value(-95.5))
	r.apply("ratio", value(0.87))
	read := func(k string) epmdef.State {
		st, _ := epmdef.StateFrom(r.values(k, epmdef.ClusterID))
		return st
	}
	for _, c := range []struct {
		name string
		got  *int64
		want int64
	}{
		{"ApparentPower", read("va").ApparentPower, 1500000},
		{"ReactivePower", read("var").ReactivePower, 230000},
		{"Frequency", read("hz").Frequency, 50020},
		{"PowerFactor %", read("pf").PowerFactor, -9550},
		{"PowerFactor ratio", read("ratio").PowerFactor, 8700},
	} {
		if c.got == nil || *c.got != c.want {
			t.Errorf("%s %v, want %d", c.name, c.got, c.want)
		}
	}
	if a := read("hz").Accuracy; len(a) != 1 || a[0].MeasurementType != epmdef.MeasurementTypeFrequency {
		t.Errorf("Accuracy %+v", a)
	}
}

func TestSensorFlowAndSoil(t *testing.T) {
	r := serve(t, sensor("flow", "volume_flow_rate", "L/min"), sensor("soil", "moisture", "%"))
	wantType(t, r, "flow", device.FlowSensorType(), contract.EligibilityMappable)
	wantType(t, r, "soil", device.SoilSensorType(), contract.EligibilityMappable)
	r.apply("flow", value(12.5)) // 0.75 m³/h
	r.apply("soil", value(41.6))
	if st, _ := flowdef.StateFrom(r.values("flow", flowdef.ClusterID)); st.MeasuredValue == nil || *st.MeasuredValue != 8 {
		t.Fatalf("flow MeasuredValue %v, want 8 (0.75 m³/h in 0.1 m³/h)", st.MeasuredValue)
	}
	st, _ := soildef.StateFrom(r.values("soil", soildef.ClusterID))
	if st.SoilMoistureMeasuredValue == nil || *st.SoilMoistureMeasuredValue != 42 ||
		st.SoilMoistureMeasurementLimits.MeasurementType != soildef.MeasurementTypeSoilMoisture ||
		st.SoilMoistureMeasurementLimits.MaxMeasuredValue != 100 {
		t.Fatalf("soil %+v", st)
	}
}

func TestBinarySensorCold(t *testing.T) {
	r := serve(t, binary("cold", "cold"))
	wantType(t, r, "cold", device.WaterFreezeDetectorType(), contract.EligibilityMappable)
	r.apply("cold", value("on"))
	if st, _ := booleanstatedef.StateFrom(r.values("cold", booleanstatedef.ClusterID)); !st.StateValue {
		t.Fatal("cold on: StateValue false, want true")
	}
}

// TestSensorMeasurementPatchValue (decision 119, HM-P4-api-102): the
// patch of a measurement row carries the reading as a float64, and nil
// when the state holds none — an unknown state is not a reading of 0.
func TestSensorMeasurementPatchValue(t *testing.T) {
	r := serve(t, sensor("co2", "carbon_dioxide", "ppm"))
	for _, c := range []struct {
		state any
		want  any
	}{
		{0.0, 0.0},
		{"unknown", nil},
		{612.0, 612.0},
		{nil, nil},
		{"0", 0.0},
	} {
		var got []hamapping.Patch
		for _, p := range r.plan.Apply(r.ctx, "co2", value(c.state)) {
			if p.Reachable == nil {
				got = append(got, p)
			}
		}
		if len(got) != 1 || got[0].Err != nil || got[0].Cluster != "Carbon Dioxide" || got[0].Value != c.want {
			t.Fatalf("state %v: patches %+v, want one Carbon Dioxide patch with Value %v", c.state, got, c.want)
		}
	}
}

// TestSensorLongUnitReason (HM-P4-data-103): a reason quotes peer text
// cut to a bound, so a megabyte unit cannot make a megabyte reason.
func TestSensorLongUnitReason(t *testing.T) {
	unit := strings.Repeat("\xff", 1<<20)
	_, v := hamapping.Map(testDevice, []model.Entity{sensor("co2", strings.Repeat("carbon_dioxide", 1<<14), unit), sensor("co2b", "carbon_dioxide", unit)})
	for _, v := range v {
		if v.State != contract.EligibilityUnmappable || len(v.Reason) > 2048 {
			t.Errorf("%s: %v, reason of %d bytes, want Unmappable within 2048", v.Key, v.State, len(v.Reason))
		}
	}
}

// TestSensorLegacyMicroSign (decision 121, HM-P4-row-105): a pm unit
// spelled with the legacy micro sign U+00B5 maps and grades as the
// U+03BC spelling Home Assistant rewrites it to.
func TestSensorLegacyMicroSign(t *testing.T) {
	for _, c := range []struct {
		key, class string
		cluster    datatype.ClusterID
	}{{"pm25", "pm25", pm25def.ClusterID}, {"pm10", "pm10", pm10def.ClusterID}} {
		r := serve(t, sensor(c.key, c.class, "µg/m³"))
		wantType(t, r, c.key, device.AirQualitySensorType(), contract.EligibilityMappable)
		r.apply(c.key, value(200.0))
		if mv := measuredValue(t, r, c.key, c.cluster); mv == nil || *mv != 200 {
			t.Errorf("%s: MeasuredValue %v, want 200", c.key, mv)
		}
		if aq, _ := airqualitydef.StateFrom(r.values(c.key, airqualitydef.ClusterID)); aq.AirQuality != airqualitydef.AirQualityExtremelyPoor {
			t.Errorf("%s: AirQuality %v, want ExtremelyPoor", c.key, aq.AirQuality)
		}
	}
}
