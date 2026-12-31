// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 The go-hamapping Authors.

package rowfile

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const good = `platform: switch
rows:
  - id: plug
    when: {device_class: [none, outlet]}
    type: OnOffPlugInUnit
    verdict: mappable
    cites: [x]
    clusters:
      - cluster: OnOff
        features: [Lighting, {name: X, when: {options: true}}]
        initial: [{attribute: A, const: 1}]
        start_null: [B]
        attributes: [{attribute: OnOff, from: state, enum: {"on": true}}]
        commands:
          - change: [OnOff]
            if: {field: OnOff, in: ["true"]}
            raw: {from: extra.payload_on, catalog: true}
          - handle: Off
            json: {state: {const: "OFF"}}
        events:
          - on: state
            emit: [{event: InitialPress, literal: {NewPosition: 1}}, {event: ShortRelease}]
        options: {list: desc.options, current: state, method: select_option}
        ports: host
  - id: rest
    when: {}
    verdict: "unmappable: no"
    cites: [y]
`

func TestParse(t *testing.T) {
	f, err := Parse([]byte(good))
	if err != nil {
		t.Fatal(err)
	}
	if f.Platform != "switch" || len(f.Rows) != 2 || f.Rows[0].Clusters[0].Features[1].When == nil ||
		f.Rows[0].Clusters[0].Events[0].On != "state" || len(f.Rows[0].Clusters[0].Events[0].Emit) != 2 ||
		f.Rows[0].Clusters[0].Ports != PortsHost {
		t.Fatalf("%+v", f)
	}
	// An attribute's enum may map a string to null.
	f, err = Parse([]byte(strings.Replace(good, `enum: {"on": true}`, `enum: {"on": true, "off": null}`, 1)))
	if err != nil {
		t.Fatal(err)
	}
	if v, ok := f.Rows[0].Clusters[0].Attributes[0].Enum["off"]; !ok || v != nil {
		t.Fatalf("enum off %v %v", v, ok)
	}
	// An attribute mapping may state the attribute null.
	f, err = Parse([]byte(strings.Replace(good, `{attribute: OnOff, from: state, enum: {"on": true}}`, `{attribute: OnOff, set_null: true, when: {options: true}}`, 1)))
	if err != nil {
		t.Fatal(err)
	}
	if a := f.Rows[0].Clusters[0].Attributes[0]; !a.SetNull || a.From != "" || a.When == nil {
		t.Fatalf("set_null %+v", a)
	}
	// A change may also catch writes; a method may carry a doc.
	f, err = Parse([]byte(strings.Replace(good, "          - change: [OnOff]\n", "          - change: [OnOff]\n            writes: true\n            method: m\n            doc: the m method\n", 1)))
	if err != nil {
		t.Fatal(err)
	}
	if c := f.Rows[0].Clusters[0].Commands[0]; !c.Writes || c.Doc != "the m method" {
		t.Fatalf("writes, doc %+v", c)
	}
	// An initial value from extra.<key> may name the source's default for
	// an entity that states none, in one of its units.
	f, err = Parse([]byte(strings.Replace(good, "{attribute: A, const: 1}", absentInitial, 1)))
	if err != nil {
		t.Fatal(err)
	}
	if a := f.Rows[0].Clusters[0].Initial[0].Absent; a == nil || *a.Value != 7 || a.Unit != "°C" {
		t.Fatalf("absent %+v", a)
	}
	// A handle or a write may refuse a value with a status, with or without an if.
	for _, refuse := range []string{refuseLine, "          - handle: On\n            refuse: FAILURE\n", "          - write: [A]\n            refuse: FAILURE\n"} {
		f, err = Parse([]byte(strings.Replace(good, "        events:\n", refuse+"        events:\n", 1)))
		if err != nil {
			t.Fatal(err)
		}
		if cmds := f.Rows[0].Clusters[0].Commands; cmds[len(cmds)-1].Refuse != "FAILURE" {
			t.Fatalf("refuse %+v", cmds[len(cmds)-1])
		}
	}
}

// absentInitial is an initial value with the source's default.
const absentInitial = `{attribute: A, from: extra.min_temp, units: {"°C": {scale: 100}}, absent: {value: 7, unit: "°C"}}`

// refuseLine is a handle that refuses a value, added to good's commands.
const refuseLine = "          - handle: Off\n            if: {field: X, not_in: [\"1\"]}\n            refuse: FAILURE\n"

func TestParseRefuses(t *testing.T) {
	for name, edit := range map[string][2]string{
		"unknown key":           {"verdict: mappable", "verdict: mappable\n    colour: red"},
		"verdict":               {"verdict: mappable", "verdict: maybe"},
		"reason on mappable":    {"verdict: mappable", "verdict: \"mappable: why\""},
		"partial no reason":     {"verdict: mappable", "verdict: partial"},
		"no type":               {"type: OnOffPlugInUnit", "type: \"\""},
		"no cites":              {"cites: [x]", "cites: []"},
		"ride":                  {"cites: [x]", "cites: [x]\n    ride: sideways"},
		"id":                    {"id: plug", "id: a/b"},
		"twice":                 {"id: rest", "id: plug"},
		"two kinds":             {"handle: Off", "handle: Off\n            write: [OnOff]"},
		"switched off handle":   {"handle: Off", "handle: Off\n            unless_switched_off: true"},
		"no kind":               {"handle: Off", "method: x"},
		"raw and json":          {"json: {state: {const: \"OFF\"}}", "json: {state: {const: \"OFF\"}}\n            raw: {const: x}"},
		"func":                  {"from: state, enum", "from: state, func: sqrt, enum"},
		"units and scale":       {"from: state, enum", "from: state, scale: 2, units: {x: {}}, enum"},
		"attribute no from":     {"{attribute: OnOff, from: state,", "{attribute: OnOff,"},
		"set_null and from":     {"{attribute: OnOff, from: state,", "{attribute: OnOff, set_null: true, from: state,"},
		"set_null and state_in": {`{attribute: OnOff, from: state, enum: {"on": true}}`, `{attribute: OnOff, set_null: true, state_in: ["on"]}`},
		"initial set_null":      {"{attribute: A, const: 1}", "{attribute: A, const: 1, set_null: true}"},
		"initial two sources":   {"{attribute: A, const: 1}", "{attribute: A, const: 1, from: device_class}"},
		"initial reads state":   {"{attribute: A, const: 1}", "{attribute: A, from: state}"},
		"command two sources":   {"raw: {from: extra.payload_on, catalog: true}", "raw: {from: extra.payload_on, field: X}"},
		"enum constant":         {`enum: {"on": true}`, `enum: {"on": "a b"}`},
		"enum value":            {`enum: {"on": true}`, `enum: {"on": [1]}`},
		"command enum value":    {"            raw: {from: extra.payload_on, catalog: true}", "            raw: {from: extra.payload_on, catalog: true, enum: {\"true\": null}}"},
		"if without in":         {`if: {field: OnOff, in: ["true"]}`, `if: {field: OnOff}`},
		"if field and state":    {`if: {field: OnOff, in: ["true"]}`, `if: {field: OnOff, state: OnOff, in: ["true"]}`},
		"if state name":         {`if: {field: OnOff, in: ["true"]}`, `if: {state: "On Off", in: ["true"]}`},
		"if constant":           {`in: ["true"]`, `in: ["a-b"]`},
		"feature name":          {"[Lighting,", "[\"Light ing\","},
		"duplicate cluster":     {"      - cluster: OnOff\n", "      - cluster: OnOff\n      - cluster: OnOff\n"},
		"unmappable with type":  {"verdict: \"unmappable: no\"", "verdict: \"unmappable: no\"\n    type: X"},
		"derive":                {"json: {state: {const: \"OFF\"}}", "json: {state: {const: \"OFF\"}}\n            derive: nope"},
		"per":                   {"from: state, enum", "from: state, per: state, enum"},
		"start_null":            {"start_null: [B]", "start_null: [\"b c\"]"},
		"event on":              {"- on: state", "- on: desc.min"},
		"event on key":          {"- on: state", "- on: \"extra.\""},
		"event no emit":         {"emit: [{event: InitialPress, literal: {NewPosition: 1}}, {event: ShortRelease}]", "emit: []"},
		"event name":            {"{event: ShortRelease}", "{event: \"Short Release\"}"},
		"otherwise not handle":  {"            raw: {from: extra.payload_on, catalog: true}", "            raw: {from: extra.payload_on, catalog: true}\n            otherwise: {Status: X}"},
		"otherwise without if":  {"json: {state: {const: \"OFF\"}}", "json: {state: {const: \"OFF\"}}\n            otherwise: {Status: X}"},
		"discard with payload":  {"handle: Off", "handle: Off\n            discard: true"},
		"discard not handle":    {"            raw: {from: extra.payload_on, catalog: true}", "            discard: true"},
		"discard with doc":      {"handle: Off\n            json: {state: {const: \"OFF\"}}", "handle: Off\n            discard: true\n            doc: x"},
		"discard with writes":   {"handle: Off\n            json: {state: {const: \"OFF\"}}", "handle: Off\n            discard: true\n            writes: true"},
		"writes not change":     {"handle: Off", "handle: Off\n            writes: true"},
		"doc without method":    {"handle: Off", "handle: Off\n            doc: x"},
		"options list":          {"list: desc.options", "list: desc.min"},
		"options current":       {"current: state,", "current: device_class,"},
		"options method":        {"method: select_option", "method: \"\""},
		"event field":           {"literal: {NewPosition: 1}", "literal: {\"New Position\": 1}"},
		"feature key":           {"{name: X, when: {options: true}}", "{name: X, whne: {options: true}}"},
		"unmappable parts":      {"verdict: \"unmappable: no\"", "verdict: \"unmappable: no\"\n    parts: [{type: X}]"},
		"unmappable caveats":    {"verdict: \"unmappable: no\"", "verdict: \"unmappable: no\"\n    caveats: [{reason: r}]"},
		"unmappable no cites":   {"verdict: \"unmappable: no\"\n    cites: [y]", "verdict: \"unmappable: no\""},
		"unmappable ride_m":     {"verdict: \"unmappable: no\"", "verdict: \"unmappable: no\"\n    ride_measurement: {class: battery, from: state}"},
		"initial state_in":      {"{attribute: A, const: 1}", "{attribute: A, const: 1, state_in: [on]}"},
		"literal when":          {"{attribute: A, const: 1}", "{attribute: A, literal: [X], when: {options: true}}"},
		"offset NaN":            {"from: state, enum", "from: state, offset: .nan, enum"},
		"scale Inf":             {"from: state, enum", "from: state, scale: .inf, enum"},
		"add -Inf":              {"from: state, enum", "from: state, add: -.inf, enum"},
		"min NaN":               {"from: state, enum", "from: state, min: .nan, enum"},
		"max Inf":               {"from: state, enum", "from: state, max: .inf, enum"},
		"units offset NaN":      {"from: state, enum", "from: state, units: {x: {offset: .nan}}, enum"},
		"units scale Inf":       {"from: state, enum", "from: state, units: {x: {scale: .inf}}, enum"},
		"units add Inf":         {"from: state, enum", "from: state, units: {x: {add: .inf}}, enum"},
		"const NaN":             {"{attribute: A, const: 1}", "{attribute: A, const: .nan}"},
		"per empty key":         {"from: state, enum", "from: state, per: \"extra.\", enum"},
		"times empty key":       {"from: state, enum", "from: state, times: \"extra.\", enum"},
		"platform":              {"platform: switch", "platform: \"switch|x\""},
		"method case":           {"method: select_option", "method: Select_Option"},
		"command method":        {"handle: Off", "handle: Off\n            method: \"m + x\""},
		"command method words":  {"handle: Off", "handle: Off\n            method: set__mode"},
		"unknown":               {"    verdict: mappable", "    verdict: mappable\n    unknown: null_it"},
		"unknown of a rider":    {"    verdict: mappable", "    verdict: mappable\n    ride: primary\n    unknown: unreachable"},
		"ports on a part":       {"    clusters:\n      - cluster: OnOff", "    parts: [{type: X, clusters: [{cluster: OnOff, ports: host}]}]\n    clusters:\n      - cluster: OnOff"},
	} {
		t.Run(name, func(t *testing.T) {
			src := strings.Replace(good, edit[0], edit[1], 1)
			if src == good {
				t.Fatalf("edit %q does not apply", edit[0])
			}
			if _, err := Parse([]byte(src)); err == nil {
				t.Fatal("parsed")
			}
		})
	}
	for name, edit := range map[string][2]string{
		"refuse status":       {"refuse: FAILURE", "refuse: NOPE"},
		"refuse with payload": {"refuse: FAILURE", "refuse: FAILURE\n            raw: {const: x}"},
		"refuse with method":  {"refuse: FAILURE", "refuse: FAILURE\n            method: m"},
		"refuse with discard": {"refuse: FAILURE", "refuse: FAILURE\n            discard: true"},
		"refuse otherwise":    {"refuse: FAILURE", "refuse: FAILURE\n            otherwise: {Status: X}"},
		"refuse not handle":   {"handle: Off\n            if", "change: [Off]\n            if"},
		"refuse attribute":    {"handle: Off\n            if", "write: [a-b]\n            if"},
		"refuse if":           {`not_in: ["1"]`, `not_in: ["1"], in: ["2"]`},
		"refuse if constant":  {`not_in: ["1"]`, `not_in: ["a-b"]`},
		"refuse if given":     {`not_in: ["1"]`, `not_in: ["1"], given: true`},
		"refuse if default":   {`not_in: ["1"]`, `not_in: ["1"], default: A`},
		"refuse default name": {`not_in: ["1"]`, `given: true, default: a-b`},
		"refuse default of":   {`field: X, not_in: ["1"]`, `state: X, given: true, default: A`},
		"refuse with writes":  {"refuse: FAILURE", "refuse: FAILURE\n            writes: true"},
		"refuse with doc":     {"refuse: FAILURE", "refuse: FAILURE\n            doc: x"},
	} {
		t.Run(name, func(t *testing.T) {
			withRefuse := strings.Replace(good, "        events:\n", refuseLine+"        events:\n", 1)
			src := strings.Replace(withRefuse, edit[0], edit[1], 1)
			if src == withRefuse {
				t.Fatalf("edit %q does not apply", edit[0])
			}
			if _, err := Parse([]byte(src)); err == nil {
				t.Fatal("parsed")
			}
		})
	}
	for name, edit := range map[string][2]string{
		"absent unit":     {`unit: "°C"}}`, `unit: "°F"}}`},
		"absent no value": {`value: 7, `, ``},
		"absent NaN":      {`value: 7,`, `value: .nan,`},
		"absent Inf":      {`value: 7,`, `value: -.inf,`},
		"absent catalog":  {`absent:`, `catalog: true, absent:`},
		"absent desc":     {`from: extra.min_temp`, `from: desc.min`},
	} {
		t.Run(name, func(t *testing.T) {
			withAbsent := strings.Replace(good, "{attribute: A, const: 1}", absentInitial, 1)
			src := strings.Replace(withAbsent, edit[0], edit[1], 1)
			if src == withAbsent {
				t.Fatalf("edit %q does not apply", edit[0])
			}
			if _, err := Parse([]byte(src)); err == nil {
				t.Fatal("parsed")
			}
		})
	}
	// A ports value other than host names the row and the cluster.
	if _, err := Parse([]byte(strings.Replace(good, "ports: host", "ports: other", 1))); err == nil ||
		!strings.Contains(err.Error(), "row plug") || !strings.Contains(err.Error(), "cluster OnOff") || !strings.Contains(err.Error(), `ports "other"`) {
		t.Errorf("ports: other: %v", err)
	}
	for _, src := range []string{"", "rows: []", "platform: x", "platform: x\nrows: [{}]", good + "---\n" + good, good + "---\nnonsense: [", good + "---\n"} {
		if _, err := Parse([]byte(src)); err == nil {
			t.Errorf("%q parsed", src)
		}
	}
}

// TestParseWideIntegers: a const or enum value beyond 32 bits loads on
// every architecture (yaml.v3 decodes it as int64 on a 32-bit host, as
// uint64 above MaxInt64); CI's 386 step runs it there.
func TestParseWideIntegers(t *testing.T) {
	for _, edit := range [][2]string{
		{"{attribute: A, const: 1}", "{attribute: A, const: 5000000000}"},
		{"{attribute: A, const: 1}", "{attribute: A, const: 18446744073709551615}"},
		{`enum: {"on": true}`, `enum: {"on": 5000000000}`},
		{`enum: {"on": true}`, `enum: {"on": 18446744073709551615}`},
		{"raw: {from: extra.payload_on, catalog: true}", `raw: {from: extra.payload_on, catalog: true, enum: {"true": 5000000000}}`},
		{"raw: {from: extra.payload_on, catalog: true}", `raw: {from: extra.payload_on, catalog: true, enum: {"true": 18446744073709551615}}`},
	} {
		src := strings.Replace(good, edit[0], edit[1], 1)
		if src == good {
			t.Fatalf("edit %q does not apply", edit[0])
		}
		if _, err := Parse([]byte(src)); err != nil {
			t.Errorf("%s: %v", edit[1], err)
		}
	}
}

func TestLoad(t *testing.T) {
	files, err := Load("../../rows")
	if err != nil {
		t.Fatal(err)
	}
	if len(files) < 13 || files[0].Name != "automation.yaml" {
		t.Fatalf("%d files, first %s", len(files), files[0].Name)
	}
	if _, err := Load(t.TempDir()); err == nil {
		t.Fatal("an empty directory loaded")
	}
	// A .yml file beside the rows is refused by name, not skipped.
	dir := t.TempDir()
	for name, src := range map[string]string{"switch.yaml": good, "light.yml": good} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(src), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := Load(dir); err == nil || !strings.Contains(err.Error(), "light.yml") {
		t.Fatalf("a .yml file: %v", err)
	}
	// A file's platform is its name.
	dir = t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "light.yaml"), []byte(good), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(dir); err == nil || !strings.Contains(err.Error(), `platform "switch"`) {
		t.Fatalf("switch in light.yaml: %v", err)
	}
	// A platform of the catalog without an MQTT platform loads.
	if _, err := Parse([]byte(strings.Replace(good, "platform: switch", "platform: media_player", 1))); err != nil {
		t.Fatalf("media_player: %v", err)
	}
	if err := unique([]File{{Platform: "a", Name: "1"}, {Platform: "a", Name: "2"}}); err == nil {
		t.Fatal("a platform twice")
	}
}

// FuzzParse: the row loader refuses or accepts any bytes without a panic,
// and what it accepts checks again.
func FuzzParse(f *testing.F) {
	f.Add([]byte(good))
	f.Add([]byte("platform: x\nrows:\n  - id: a\n    verdict: \"unmappable: b\"\n    cites: [c]\n"))
	f.Add([]byte("{"))
	f.Add([]byte(good + "---\n" + good))
	f.Add([]byte(good + "---\nnonsense: ["))
	f.Add([]byte(strings.Replace(good, `enum: {"on": true}`, `enum: {"on": true, "off": null}`, 1)))
	f.Add([]byte(strings.Replace(good, "{attribute: A, const: 1}", absentInitial, 1)))
	f.Add([]byte(strings.Replace(good, "{attribute: A, const: 1}", strings.Replace(absentInitial, "value: 7", "value: .nan", 1), 1)))
	f.Add([]byte(strings.Replace(good, "        events:\n", refuseLine+"        events:\n", 1)))
	f.Fuzz(func(t *testing.T, data []byte) {
		file, err := Parse(data)
		if err != nil {
			return
		}
		if err := file.Check(); err != nil {
			t.Fatalf("accepted, then refused: %v", err)
		}
	})
}

// measured is a Measurement row: go-fabric's servers of the class serve
// its clusters, which name their features only.
const measured = `platform: sensor
rows:
  - id: co2
    when: {device_class: [carbon_dioxide]}
    type: AirQualitySensor
    verdict: mappable
    measurement: {class: co2, from: state, units: {"ppm": {scale: 1}}}
    cites: [x]
    clusters:
      - cluster: AirQuality
        features: [VeryPoor]
      - cluster: CarbonDioxideConcentrationMeasurement
        features: [NumericMeasurement]
`

// TestMeasurementRow: the loader takes a Measurement row and refuses one
// that rides, names a class without graded servers, states a value of a
// cluster go-fabric's server serves, or selects a feature that server
// does not select.
func TestMeasurementRow(t *testing.T) {
	f, err := Parse([]byte(measured))
	if err != nil {
		t.Fatal(err)
	}
	if m := f.Rows[0].Measurement; m == nil || m.Class != "co2" || m.From != "state" {
		t.Fatalf("measurement %+v", m)
	}
	for name, edit := range map[string][2]string{
		"ride":              {"    cites: [x]", "    ride: primary\n    cites: [x]"},
		"ride_measurement":  {"    cites: [x]", "    ride_measurement: {class: battery, from: state}\n    cites: [x]"},
		"parts":             {"    cites: [x]", "    parts: [{type: X}]\n    cites: [x]"},
		"battery class":     {"class: co2", "class: battery"},
		"ungraded class":    {"class: co2", "class: pm1"},
		"no from":           {"class: co2, from: state,", "class: co2,"},
		"initial":           {"features: [VeryPoor]", "features: [VeryPoor]\n        initial: [{attribute: AirQuality, const: AirQualityUnknown}]"},
		"start_null":        {"features: [NumericMeasurement]", "features: [NumericMeasurement]\n        start_null: [MeasuredValue]"},
		"attributes":        {"features: [NumericMeasurement]", "features: [NumericMeasurement]\n        attributes: [{attribute: MeasuredValue, from: state}]"},
		"ports":             {"features: [VeryPoor]", "features: [VeryPoor]\n        ports: host"},
		"grade not one":     {"features: [VeryPoor]", "features: [Poor]"},
		"grade with when":   {"features: [VeryPoor]", "features: [{name: VeryPoor, when: {options: true}}]"},
		"concentration LEV": {"features: [NumericMeasurement]", "features: [NumericMeasurement, LevelIndication]"},
		"unmappable":        {"verdict: mappable", "verdict: \"unmappable: no\""},
		"wrong cluster":     {"cluster: CarbonDioxideConcentrationMeasurement", "cluster: Pm25ConcentrationMeasurement"},
		"missing cluster":   {"      - cluster: AirQuality\n        features: [VeryPoor]\n", ""},
		"extra cluster":     {"        features: [NumericMeasurement]\n", "        features: [NumericMeasurement]\n      - cluster: OnOff\n"},
		"no features":       {"        features: [NumericMeasurement]\n", ""},
	} {
		t.Run(name, func(t *testing.T) {
			src := strings.Replace(measured, edit[0], edit[1], 1)
			if src == measured {
				t.Fatalf("edit %q does not apply", edit[0])
			}
			if _, err := Parse([]byte(src)); err == nil {
				t.Fatal("parsed")
			}
		})
	}
}
