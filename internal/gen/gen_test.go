// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 The go-hamapping Authors.

package gen

import (
	"strings"
	"testing"

	"sukramj.dev/go-hamapping/internal/rowfile"
)

const base = `platform: lock
rows:
  - id: l
    when: {}
    type: DoorLock
    verdict: mappable
    cites: [x]
    clusters:
      - cluster: DoorLock
        features: [PinCredential]
        initial: [{attribute: ActuatorEnabled, const: true}]
        start_null: [LockState]
        attributes:
          - {attribute: LockState, from: state, enum: {locked: LockStateLocked}}
        commands:
          - handle: LockDoor
            raw: {const: LOCK}

          - write: [ActuatorEnabled]
            if: {field: ActuatorEnabled, in: ["true"]}
            raw: {field: LockState, enum: {LockStateLocked: locked}}
          - change: [LockState]
            if: {field: LockState, not_in: [LockStateLocked]}
            method: m
            json: {a.b: {field: ActuatorEnabled, enum: {"true": "on"}}}
        events:
          - on: state
            emit: [{event: DoorLockAlarm, literal: {AlarmCode: AlarmCodeLockJammed}}]
`

func generate(t *testing.T, src string) error {
	t.Helper()
	f, err := rowfile.Parse([]byte(src))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	f.Name = "x.yaml"
	_, err = GenerateFiles([]rowfile.File{f})
	return err
}

func TestGenerateRefuses(t *testing.T) {
	for name, edit := range map[string][2]string{
		"device type":            {"type: DoorLock", "type: Toaster"},
		"cluster not typed":      {"cluster: DoorLock", "cluster: OnOff"},
		"cluster unknown":        {"cluster: DoorLock", "cluster: Toaster"},
		"attribute":              {"attribute: LockState, from", "attribute: Lockstate, from"},
		"initial":                {"attribute: ActuatorEnabled", "attribute: Nope"},
		"initial type":           {"ActuatorEnabled, const: true", "ActuatorEnabled, const: 3"},
		"start_null":             {"start_null: [LockState]", "start_null: [Nope]"},
		"handler":                {"handle: LockDoor", "handle: Explode"},
		"if field":               {"field: ActuatorEnabled, in", "field: Nope, in"},
		"if bool constant":       {`in: ["true"]`, `in: ["LockStateLocked"]`},
		"set_null not nullable":  {"attribute: LockState, from: state, enum: {locked: LockStateLocked}", "attribute: ActuatorEnabled, set_null: true"},
		"enum null not nullable": {"attribute: LockState, from: state, enum: {locked: LockStateLocked}", "attribute: ActuatorEnabled, from: state, enum: {locked: null}"},
		"number to string":       {"attribute: LockState, from: state, enum: {locked: LockStateLocked}", "attribute: Language, from: state"},
		"command field":          {"raw: {const: LOCK}", "raw: {field: Nope}"},
		"write veto field":       {"write: [ActuatorEnabled]", "write: [Nope]"},
		"change attribute":       {"change: [LockState]", "change: [Nope]"},
		"event":                  {"event: DoorLockAlarm", "event: Explosion"},
		"event field":            {"literal: {AlarmCode: AlarmCodeLockJammed}", "literal: {Nope: 1}"},
		"no materializer":        {"        events:\n", "        options: {list: desc.options, current: state, method: m}\n        events:\n"},
		"no port materializer":   {"        events:\n", "        ports: host\n        events:\n"},
		"const name":             {"{attribute: ActuatorEnabled, const: true}", "{attribute: OperatingMode, const: \"OperatingModeNormal + 0*X\"}"},
		"event literal name":     {"literal: {AlarmCode: AlarmCodeLockJammed}", "literal: {AlarmCode: \"AlarmCodeLockJammed + 0\"}"},
		"part type":              {"    clusters:\n      - cluster: DoorLock", "    parts: [{type: Toaster}]\n    clusters:\n      - cluster: DoorLock"},
	} {
		t.Run(name, func(t *testing.T) {
			src := strings.Replace(base, edit[0], edit[1], 1)
			if src == base {
				t.Fatalf("edit %q does not apply", edit[0])
			}
			if err := generate(t, src); err == nil {
				t.Fatal("generated")
			}
		})
	}
	if err := generate(t, base); err != nil {
		t.Fatalf("the base: %v", err)
	}
	// The constant the const case breaks is itself one.
	if err := generate(t, strings.Replace(base, "{attribute: ActuatorEnabled, const: true}", "{attribute: OperatingMode, const: OperatingModeNormal}", 1)); err != nil {
		t.Fatalf("const OperatingModeNormal: %v", err)
	}
}

func TestGenerateOptions(t *testing.T) {
	src := `platform: select
rows:
  - id: s
    when: {}
    type: ModeSelect
    verdict: mappable
    cites: [x]
    clusters:
      - cluster: ModeSelect
        options: {list: desc.options, current: state, method: select_option}
`
	f, err := rowfile.Parse([]byte(src))
	if err != nil {
		t.Fatal(err)
	}
	out, err := GenerateFiles([]rowfile.File{f})
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"b.optionsModeSelect(&d, ci)", "n += b.optionsModeSelectApply(&p, &st, ci)", "MethodSelectOption"} {
		if !strings.Contains(string(out), want) {
			t.Errorf("no %q", want)
		}
	}
	if !strings.Contains(Table([]rowfile.File{f}), "[options desc.options at state to select_option]") {
		t.Error("the table names no options")
	}
}

func TestGeneratePorts(t *testing.T) {
	src := `platform: camera
rows:
  - id: c
    when: {}
    type: Camera
    verdict: mappable
    cites: [x]
    clusters:
      - cluster: CameraAvStreamManagement
        features: [Video, Audio, Snapshot]
        ports: host
      - cluster: WebRtcTransportProvider
        ports: host
`
	f, err := rowfile.Parse([]byte(src))
	if err != nil {
		t.Fatal(err)
	}
	out, err := GenerateFiles([]rowfile.File{f})
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"if !b.portsAvStream(&d) {", "if !b.portsWebRTCProvider(&d) {", "b.unserved(ci)"} {
		if !strings.Contains(string(out), want) {
			t.Errorf("no %q", want)
		}
	}
	if !strings.Contains(Table([]rowfile.File{f}), "WebRtcTransportProvider [ports: host]") {
		t.Error("the table names no ports")
	}
	// A cluster without a port materializer is refused by name.
	err = generate(t, strings.Replace(base, "        events:\n", "        ports: host\n        events:\n", 1))
	if err == nil || !strings.Contains(err.Error(), "DoorLock has no port materializer") {
		t.Errorf("ports on DoorLock: %v", err)
	}
}

const vacuum = `platform: vacuum
rows:
  - id: v
    when: {}
    type: RoboticVacuumCleaner
    verdict: mappable
    cites: [x]
    clusters:
      - cluster: RvcRunMode
        commands:
          - handle: ChangeToMode
            if: {field: NewMode, in: ["0", "1"]}
            method: run_mode
            raw: {field: NewMode}
            otherwise: {Status: ModeChangeStatusUnsupportedMode}
`

func TestGenerateOtherwise(t *testing.T) {
	out, err := GenerateFiles([]rowfile.File{parse(t, vacuum)})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(out), "resp = rvcrunmodedef.ChangeToModeResponse{Status: rvcrunmodedef.ModeChangeStatusUnsupportedMode}") {
		t.Fatalf("no otherwise response:\n%s", out)
	}
	for name, edit := range map[string][2]string{
		"field": {"{Status: ModeChangeStatusUnsupportedMode}", "{Nope: 1}"},
		"twice": {"            otherwise: {Status: ModeChangeStatusUnsupportedMode}\n", "            otherwise: {Status: ModeChangeStatusUnsupportedMode}\n          - handle: ChangeToMode\n            if: {field: NewMode, in: [\"2\"]}\n            raw: {const: x}\n            otherwise: {Status: ModeChangeStatusUnsupportedMode}\n"},
	} {
		if _, err := GenerateFiles([]rowfile.File{parse(t, strings.Replace(vacuum, edit[0], edit[1], 1))}); err == nil {
			t.Errorf("%s: generated", name)
		}
	}
	noFields := strings.Replace(base, "          - handle: LockDoor\n            raw: {const: LOCK}",
		"          - handle: LockDoor\n            if: {field: PinCode, in: [\"1\"]}\n            raw: {const: LOCK}\n            otherwise: {Status: X}", 1)
	if err := generate(t, noFields); err == nil {
		t.Error("an otherwise on a status-only command generated")
	}
}

func TestGenerateRowPort(t *testing.T) {
	lock := "          - handle: LockDoor\n            raw: {const: LOCK}"
	rowPort := strings.Replace(base, "      - cluster: DoorLock\n", "      - cluster: DoorLock\n        ports: row\n", 1)
	out, err := GenerateFiles([]rowfile.File{parse(t, rowPort)})
	if err != nil {
		t.Fatal(err)
	}
	s := string(out)
	for _, want := range []string{"b.rowPortsDoorLock(&d, ci)", "b.rowPortsDoorLockApply(ctx, ci, p)", "return b.rowPortsDoorLockNone(ctx, ci, &st)", `Ports: "row"`} {
		if !strings.Contains(strings.Join(strings.Fields(s), " "), want) { // gofmt aligns the literal's values
			t.Errorf("no %s:\n%s", want, s)
		}
	}
	if strings.Contains(s, "d.HandleLockDoor") {
		t.Error("a handler registered on a row-port cluster")
	}
	withIf := strings.Replace(rowPort, lock, "          - handle: LockDoor\n            if: {field: PinCode, in: [\"1\"]}\n            raw: {const: LOCK}", 1)
	if err := generate(t, withIf); err == nil {
		t.Error("a handle with an if under ports: row generated")
	}
	if _, err := GenerateFiles([]rowfile.File{parse(t, strings.Replace(vacuum, "      - cluster: RvcRunMode\n", "      - cluster: RvcRunMode\n        ports: row\n", 1))}); err == nil {
		t.Error("ports: row on a cluster without a row port generated")
	}
}

const fanRow = `platform: fan
rows:
  - id: f
    when: {}
    type: Fan
    verdict: mappable
    cites: [x]
    clusters:
      - cluster: FanControl
        ports: row
        features:
          - {name: Rocking, when: {features: {any: [OSCILLATE]}}}
        initial:
          - {attribute: FanMode, const: FanModeOff}
          - {attribute: FanModeSequence, const: FanModeSequenceOffLowMedHigh}
          - {attribute: PercentCurrent, const: 0}
          - {attribute: RockSupport, const: RockRockLeftRight, when: {features: {any: [OSCILLATE]}}}
          - {attribute: RockSetting, const: 0, when: {features: {any: [OSCILLATE]}}}
        start_null: [PercentSetting]
        attributes:
          - {attribute: PercentSetting, from: state.percentage, min: 0, max: 100}
        commands:
          - write: [PercentSetting]
            method: percentage
            raw: {field: PercentSetting}
`

// TestGenerateRowPortInitialSplit: on a ports: row FanControl only the
// configuration the kit's fan server takes from Declare.Initial stays there;
// every other initial value, a null too, is the port's starting state, and a
// declaration that leaves one in Declare.Initial is a generator error.
func TestGenerateRowPortInitialSplit(t *testing.T) {
	out, err := GenerateFiles([]rowfile.File{parse(t, fanRow)})
	if err != nil {
		t.Fatal(err)
	}
	s := strings.Join(strings.Fields(string(out)), " ")
	for _, want := range []string{
		"d.Initial.FanModeSequence = new(fancontroldef.FanModeSequenceOffLowMedHigh)",
		"d.Initial.RockSupport = new(fancontroldef.RockRockLeftRight)",
		"var start fancontroldef.Patch",
		"start.FanMode = new(fancontroldef.FanModeOff)",
		"start.PercentCurrent = new(uint8(0))",
		"start.RockSetting = new(fancontroldef.RockBitmap(0))",
		"start.PercentSetting = new(spec.NullOf[uint8]())",
		"b.rowPortsFanControl(&d, ci, start)",
		"b.rowPortsFanControlApply(ctx, ci, p)",
	} {
		if !strings.Contains(s, want) {
			t.Errorf("no %s:\n%s", want, out)
		}
	}
	for _, bad := range []string{"d.Initial.FanMode =", "d.Initial.PercentCurrent", "d.Initial.RockSetting", "d.Initial.PercentSetting"} {
		if strings.Contains(s, bad) {
			t.Errorf("%s left in Declare.Initial", bad)
		}
	}
	// Without ports: row the generated server takes the whole Initial.
	held, err := GenerateFiles([]rowfile.File{parse(t, strings.Replace(fanRow, "        ports: row\n", "", 1))})
	if err != nil {
		t.Fatal(err)
	}
	if h := string(held); !strings.Contains(h, "d.Initial.FanMode = ") || strings.Contains(h, "var start") {
		t.Errorf("the generated server's Initial split:\n%s", h)
	}
	config := rowPortConfig["FanControl"]
	for name, body := range map[string]string{
		"value": "d.Initial.FanModeSequence = x\nd.Initial.FanMode = new(fancontroldef.FanModeOff)\n",
		"null":  "d.Initial.PercentSetting = new(spec.NullOf[uint8]())\n",
	} {
		if err := heldInitial(body, "fancontroldef", config); err == nil {
			t.Errorf("%s: a source attribute in Declare.Initial passed", name)
		}
	}
	if err := heldInitial("d.Initial.FanModeSequence = x\nd.Initial.SpeedMax = y\nstart.FanMode = z\n", "fancontroldef", config); err != nil {
		t.Errorf("the configuration refused: %v", err)
	}
}

func TestGenerateStateIf(t *testing.T) {
	lock := "          - handle: LockDoor\n            raw: {const: LOCK}"
	src := strings.Replace(base, lock, "          - handle: LockDoor\n            if: {state: ActuatorEnabled, in: [\"true\"]}\n            raw: {const: LOCK}", 1)
	out, err := GenerateFiles([]rowfile.File{parse(t, src)})
	if err != nil {
		t.Fatal(err)
	}
	s := string(out)
	for _, want := range []string{"var st doorlockdef.State", "device.ServerOf[doorlockdef.Server](b.target); err == nil {", "st = s.Get(ctx)", "st.ActuatorEnabled"} {
		if !strings.Contains(s, want) {
			t.Errorf("no %s:\n%s", want, s)
		}
	}
	if err := generate(t, strings.Replace(src, "state: ActuatorEnabled", "state: Nope", 1)); err == nil {
		t.Error("an if on an unknown state attribute generated")
	}
}

// TestGenerateUnlessSwitchedOff: the change line asks whether a level command
// switched the device off before it hands the change out.
func TestGenerateUnlessSwitchedOff(t *testing.T) {
	src := strings.Replace(base, "          - change: [LockState]\n", "          - change: [LockState]\n            unless_switched_off: true\n", 1)
	if src == base {
		t.Fatal("the base row has no change line")
	}
	out, err := GenerateFiles([]rowfile.File{parse(t, src)})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(out), "&& !b.switchedOff(ctx) {") {
		t.Errorf("no test of switchedOff:\n%s", out)
	}
}

func TestGenerateEnumNull(t *testing.T) {
	src := strings.Replace(base, "enum: {locked: LockStateLocked}}", "enum: {locked: LockStateLocked, jammed: null}}", 1)
	out, err := GenerateFiles([]rowfile.File{parse(t, src)})
	if err != nil {
		t.Fatal(err)
	}
	s := string(out)
	for _, want := range []string{
		"case \"jammed\":", "p.LockState = new(spec.NullOf[doorlockdef.LockStateEnum]())",
		"p.LockState = new(spec.ValueOf(doorlockdef.LockStateLocked))",
	} {
		if !strings.Contains(s, want) {
			t.Errorf("no %s:\n%s", want, s)
		}
	}
}

// TestGenerateSetNull: set_null sets the attribute's *spec.Nullable field
// null, and a value line of the same attribute sets it again: the later
// line wins.
func TestGenerateSetNull(t *testing.T) {
	src := strings.Replace(base, "          - {attribute: LockState, from: state, enum: {locked: LockStateLocked}}\n",
		"          - {attribute: LockState, from: state, enum: {locked: LockStateLocked}}\n          - {attribute: LockState, set_null: true, when: {options: true}}\n", 1)
	if src == base {
		t.Fatal("edit does not apply")
	}
	out, err := GenerateFiles([]rowfile.File{parse(t, src)})
	if err != nil {
		t.Fatal(err)
	}
	s := string(out)
	for _, want := range []string{
		"Null: true, When:", "p.LockState = new(spec.NullOf[doorlockdef.LockStateEnum]())",
		"p.LockState = new(spec.ValueOf(doorlockdef.LockStateLocked))",
	} {
		if !strings.Contains(s, want) {
			t.Errorf("no %s:\n%s", want, s)
		}
	}
}

func TestGenerateDiscard(t *testing.T) {
	lock := "          - handle: LockDoor\n            raw: {const: LOCK}"
	out, err := GenerateFiles([]rowfile.File{parse(t, strings.Replace(base, lock, "          - handle: LockDoor\n            discard: true", 1))})
	if err != nil {
		t.Fatal(err)
	}
	if s := string(out); !strings.Contains(s, "b.discard(ctx, ci, ") || !strings.Contains(s, "Discard: true") {
		t.Fatalf("no discard handler:\n%s", s)
	}
	twice := strings.Replace(base, lock, lock+"\n          - handle: LockDoor\n            discard: true", 1)
	if err := generate(t, twice); err == nil {
		t.Error("a discard beside another command of the handler generated")
	}
}

func TestGenerateRefuse(t *testing.T) {
	lock := "          - handle: LockDoor\n            raw: {const: LOCK}"
	refuse := lock + "\n          - handle: LockDoor\n            if: {state: LockState, in: [LockStateLocked]}\n            refuse: FAILURE"
	out, err := GenerateFiles([]rowfile.File{parse(t, strings.Replace(base, lock, refuse, 1))})
	if err != nil {
		t.Fatal(err)
	}
	s := string(out)
	for _, want := range []string{"b.refuse(ci, 1)", "Refuse: contract.StatusFailure", "\"thingfabric.dev/go-fabric/contract\""} {
		if !strings.Contains(s, want) {
			t.Errorf("no %s:\n%s", want, s)
		}
	}
	// A handler of refusals alone reads no field for a payload.
	only := strings.Replace(base, lock, "          - handle: LockDoor\n            refuse: FAILURE", 1)
	out, err = GenerateFiles([]rowfile.File{parse(t, only)})
	if err != nil {
		t.Fatal(err)
	}
	s = string(out)
	_, body, ok := strings.Cut(s, "d.HandleLockDoor = func(")
	body, _, _ = strings.Cut(body, "return resp, err")
	if !ok || !strings.Contains(body, "b.refuse(ci, 0)") || strings.Contains(body, "f := ") {
		t.Fatalf("refusal-only handler:\n%s", s)
	}
}

// TestGenerateWriteRefuse: a refusal of a write is decided before the lines that
// hand one out, wherever it stands, and a veto that only refuses has none of them.
func TestGenerateWriteRefuse(t *testing.T) {
	const valve = `platform: valve
rows:
  - id: v
    when: {}
    type: WaterValve
    verdict: mappable
    cites: [x]
    clusters:
      - cluster: ValveConfigurationAndControl
        commands:
          - write: [DefaultOpenDuration]
            if: {field: DefaultOpenDuration, given: false}
            raw: {const: NONE}
          - write: [DefaultOpenDuration]
            if: {field: DefaultOpenDuration, given: true}
            refuse: FAILURE
`
	gen := func(y string) string {
		out, err := GenerateFiles([]rowfile.File{parse(t, y)})
		if err != nil {
			t.Fatal(err)
		}
		return string(out)
	}
	s := gen(valve)
	if refused, sent := strings.Index(s, "b.refuse(ci, 1)"), strings.Index(s, "b.emit(ctx, ci, 0, f)"); refused < 0 || sent < refused {
		t.Errorf("the refusal at %d, the command at %d:\n%s", refused, sent, s)
	}
	i, j := strings.Index(valve, "          - write"), strings.LastIndex(valve, "          - write")
	if s = gen(valve[:i] + valve[j:]); !strings.Contains(s, "b.refuse(ci, 0)") || strings.Contains(s, "undelivered") {
		t.Errorf("refusal-only veto:\n%s", s)
	}
}

// TestGenerateGiven: an if's given tests an optional field, a nullable one
// with the state's default, and a refusal is decided before the lines that
// hand the command out, wherever it stands.
func TestGenerateGiven(t *testing.T) {
	const valve = `platform: valve
rows:
  - id: v
    when: {}
    type: WaterValve
    verdict: mappable
    cites: [x]
    clusters:
      - cluster: ValveConfigurationAndControl
        commands:
          - handle: Open
            raw: {const: OPEN}
          - handle: Open
            if: {field: OpenDuration, default: DefaultOpenDuration, given: true}
            refuse: FAILURE
          - handle: Open
            if: {field: TargetLevel, given: true}
            refuse: CONSTRAINT_ERROR
          - handle: Close
            if: {state: CurrentState, given: false}
            raw: {const: CLOSE}
`
	out, err := GenerateFiles([]rowfile.File{parse(t, valve)})
	if err != nil {
		t.Fatal(err)
	}
	s := string(out)
	for _, want := range []string{
		"if given(req.OpenDuration, st.DefaultOpenDuration) {", "if req.TargetLevel != nil {", "if !(st.CurrentState != nil) {",
		"Refuse: contract.StatusConstraintError",
	} {
		if !strings.Contains(s, want) {
			t.Errorf("no %q:\n%s", want, s)
		}
	}
	if refused, sent := strings.Index(s, "b.refuse(ci, 2)"), strings.Index(s, "b.emit(ctx, ci, 0, f)"); refused < 0 || sent < refused {
		t.Errorf("the refusal at %d, the command at %d", refused, sent)
	}
	for name, edit := range map[string][2]string{
		"default unknown":     {"default: DefaultOpenDuration", "default: Nope"},
		"default of a type":   {"default: DefaultOpenDuration", "default: CurrentState"},
		"default of no null":  {"field: TargetLevel, given", "field: TargetLevel, default: CurrentLevel, given"},
		"always there":        {"state: CurrentState", "state: LevelStep"},
		"given field unknown": {"field: TargetLevel", "field: Nope"},
	} {
		if src := strings.Replace(valve, edit[0], edit[1], 1); src == valve || generate(t, src) == nil {
			t.Errorf("%s: generated", name)
		}
	}
}

func TestGenerateWritesAndDoc(t *testing.T) {
	change := "          - change: [LockState]\n"
	src := strings.Replace(base, change, change+"            writes: true\n            doc: \"locks or unlocks the door, from a command or a write\"\n", 1)
	out, err := GenerateFiles([]rowfile.File{parse(t, src)})
	if err != nil {
		t.Fatal(err)
	}
	s := string(out)
	for _, want := range []string{"if changedOrWritten(c, doorlockdef.AttrLockState)", "// MethodM locks or unlocks the door, from a command or a write\n"} {
		if !strings.Contains(s, want) {
			t.Errorf("no %q:\n%s", want, s)
		}
	}
	twice := strings.Replace(src, "          - handle: LockDoor\n            raw: {const: LOCK}", "          - handle: LockDoor\n            method: m\n            doc: other\n            raw: {const: LOCK}", 1)
	if err := generate(t, twice); err == nil || !strings.Contains(err.Error(), "two docs") {
		t.Errorf("two docs for one method: %v", err)
	}
}

func parse(t *testing.T, src string) rowfile.File {
	t.Helper()
	f, err := rowfile.Parse([]byte(src))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	return f
}

func TestGenerateRepository(t *testing.T) {
	src, err := Generate("../../rows")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(src), "DO NOT EDIT") || !strings.Contains(string(src), "var rows = []rowSpec{") {
		t.Fatal("no table")
	}
	files, err := rowfile.Load("../../rows")
	if err != nil {
		t.Fatal(err)
	}
	head := strings.SplitN(string(src), "\n", 3)[1]
	for _, f := range files {
		for _, n := range f.Portions {
			if strings.Count(head, " Portions derived from "+n+".") != 1 {
				t.Errorf("%s: the generated copyright line does not give %q once: %s", f.Name, n, head)
			}
		}
	}
	if len(portions(files)) == 0 {
		t.Error("no row file gives a notice")
	}
	if _, err := Generate(t.TempDir()); err == nil {
		t.Fatal("generated from nothing")
	}
}

func TestTableAndSplice(t *testing.T) {
	files, err := rowfile.Load("../../rows")
	if err != nil {
		t.Fatal(err)
	}
	table := Table(files)
	if !strings.Contains(table, "`light/extended_color`") || !strings.Contains(table, "rides as the battery measurement") {
		t.Fatalf("table:\n%s", table)
	}
	// A when's options and a caveat are described; the id cell is escaped.
	yes := true
	one := Table([]rowfile.File{{Platform: "a|b", Rows: []rowfile.Row{{
		ID: "r", When: rowfile.When{Options: &yes}, Verdict: "mappable",
		Caveats: []rowfile.Caveat{{When: rowfile.When{DeviceClass: []string{"x"}}, Reason: "why"}},
	}}}})
	for _, want := range []string{"| `a\\|b/r` | options true |", "| mappable; partial where device_class x: why |"} {
		if !strings.Contains(one, want) {
			t.Errorf("no %q in\n%s", want, one)
		}
	}
	page := []byte("a\n" + TableBegin + "\nold\n" + TableEnd + "\nb\n")
	out, err := Splice(page, "new\n")
	if err != nil || !strings.Contains(string(out), "new") || strings.Contains(string(out), "old") {
		t.Fatalf("%s %v", out, err)
	}
	if _, err := Splice([]byte("no markers"), table); err == nil {
		t.Fatal("spliced without markers")
	}
}

func TestMethodConst(t *testing.T) {
	for in, want := range map[string]string{"tilt": "MethodTilt", "preset_mode": "MethodPresetMode", "temperature_high": "MethodTemperatureHigh", "a__b": "MethodAB"} {
		if got := MethodConst(in); got != want {
			t.Errorf("MethodConst(%q) = %q; want %q", in, got, want)
		}
	}
	if methodsSource(nil, nil) != "" {
		t.Error("no rows: want no constant block")
	}
	if _, err := SpliceBetween([]byte("no markers"), KeysBegin, KeysEnd, ""); err == nil {
		t.Error("a page without the key markers spliced")
	}
}

// TestGeneratePartConstant: the generator refuses a part's cluster that
// maps the entity, also in a File the loader did not check.
func TestGeneratePartConstant(t *testing.T) {
	src := strings.Replace(base, "    clusters:\n      - cluster: DoorLock",
		"    parts: [{type: PowerSource, clusters: [{cluster: PowerSource, features: [Battery], initial: [{attribute: Order, const: 0}]}]}]\n    clusters:\n      - cluster: DoorLock", 1)
	if err := generate(t, src); err != nil {
		t.Fatalf("a constant part: %v", err)
	}
	for name, edit := range map[string]func(c *rowfile.Cluster){
		"initial from": func(c *rowfile.Cluster) {
			c.Initial[0] = rowfile.Attr{Attribute: "Order", Value: rowfile.Value{From: "extra.order"}}
		},
		"attribute": func(c *rowfile.Cluster) {
			c.Attributes = []rowfile.Attr{{Attribute: "Order", Value: rowfile.Value{From: "state"}}}
		},
		"command": func(c *rowfile.Cluster) { c.Commands = []rowfile.Command{{Write: []string{"Order"}}} },
	} {
		f := parse(t, src)
		edit(&f.Rows[0].Parts[0].Clusters[0])
		if _, err := GenerateFiles([]rowfile.File{f}); err == nil || !strings.Contains(err.Error(), "part PowerSource") {
			t.Errorf("%s: %v", name, err)
		}
	}
}

// TestGenerateUnheldBound: a mapped attribute whose constraint the generated
// code does not hold is refused unless the row states min and max for it; a
// bound whose peer the row never gives a value holds vacuously.
func TestGenerateUnheldBound(t *testing.T) {
	const src = `platform: sensor
rows:
  - id: co2
    when: {}
    type: AirQualitySensor
    verdict: mappable
    cites: [x]
    clusters:
      - cluster: AirQuality
      - cluster: CarbonDioxideConcentrationMeasurement
        features: [NumericMeasurement]
        initial: [{attribute: MinMeasuredValue, const: 0}]
        attributes:
          - {attribute: MeasuredValue, from: state}
`
	if err := generate(t, strings.Replace(src, "        initial: [{attribute: MinMeasuredValue, const: 0}]\n", "", 1)); err != nil {
		t.Errorf("no peer given: %v", err)
	}
	mapped := strings.Replace(src, "        initial: [{attribute: MinMeasuredValue, const: 0}]\n", "", 1) +
		"          - {attribute: MaxMeasuredValue, from: extra.max, min: 0, max: 1000}\n"
	if err := generate(t, mapped); err == nil {
		t.Error("a peer mapped: generated")
	}
	if err := generate(t, src); err == nil || !strings.Contains(err.Error(), "minMeasuredValue to maxMeasuredValue") {
		t.Errorf("no min and max: %v", err)
	}
	// MinMeasuredValue is given: the lower side needs min, the upper
	// (MaxMeasuredValue unset) holds.
	if err := generate(t, strings.Replace(src, "from: state}", "from: state, max: 1000}", 1)); err == nil {
		t.Error("max only: generated")
	}
	if err := generate(t, strings.Replace(src, "from: state}", "from: state, min: 0}", 1)); err != nil {
		t.Errorf("min only: %v", err)
	}
	if err := generate(t, strings.Replace(src, "from: state}", "from: state, min: 0, max: 1000000}", 1)); err != nil {
		t.Errorf("min and max: %v", err)
	}
	if err := generate(t, strings.Replace(src, "from: state}", "const: 400}", 1)); err != nil {
		t.Errorf("a const: %v", err)
	}
}

// TestGenerateHoldsAfterPatch: a reference hold reads a peer the same patch
// sets after the value.
func TestGenerateHoldsAfterPatch(t *testing.T) {
	const src = `platform: light
rows:
  - id: dim
    when: {}
    type: DimmableLight
    verdict: mappable
    cites: [x]
    clusters:
      - cluster: OnOff
        features: [Lighting]
      - cluster: LevelControl
        features: [OnOff, Lighting]
        attributes:
          - {attribute: CurrentLevel, from: state.brightness, min: 1, max: 254}
          - {attribute: MinLevel, from: extra.min_level, min: 1, max: 254}
`
	f := parse(t, src)
	f.Name = "light.yaml"
	out, err := GenerateFiles([]rowfile.File{f})
	if err != nil {
		t.Fatal(err)
	}
	s := string(out)
	set, held := strings.Index(s, "p.MinLevel = "), strings.Index(s, "atLeast(b, p.CurrentLevel.Value")
	if set < 0 || held < set {
		t.Errorf("the hold at %d, MinLevel set at %d", held, set)
	}
}
