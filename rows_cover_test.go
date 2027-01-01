// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 The go-hamapping Authors. Portions derived from Home Assistant Core, Copyright The Home Assistant Authors, Apache-2.0. Portions derived from home-assistant-matter-hub (its licence file names no holder), Apache-2.0.

package hamapping_test

import (
	"context"
	"fmt"
	"maps"
	"testing"

	hacatalog "sukramj.dev/go-ha-catalog"
	"sukramj.dev/go-hamqtt/model"
	"thingfabric.dev/go-fabric/cluster/spec"
	booleanstatedef "thingfabric.dev/go-fabric/cluster/spec/booleanstate"
	windowcoveringdef "thingfabric.dev/go-fabric/cluster/spec/windowcovering"
	"thingfabric.dev/go-fabric/contract"
	"thingfabric.dev/go-fabric/datatype"
	"thingfabric.dev/go-fabric/device"
	"thingfabric.dev/go-fabric/fabrictest"

	"sukramj.dev/go-hamapping"
)

// coverClasses are Home Assistant's cover device classes and none.
var coverClasses = []string{"", "awning", "blind", "curtain", "damper", "door", "garage", "gate", "shade", "shutter", "window"}

func cover(class string, features int) model.Entity {
	return entity("cover", hacatalog.PlatformCover, model.Description{
		DeviceClass: model.DeviceClass(class), Extra: map[string]any{"supported_features": features},
	})
}

// TestCoverMappableBuilds: every cover Map calls mappable (or partial) builds
// against go-fabric, for every device class and every set of the eight feature
// flags the row reads.
func TestCoverMappableBuilds(t *testing.T) {
	bad := 0
	for _, class := range coverClasses {
		for f := range 256 {
			p, v := mapped(t, testDevice, []model.Entity{cover(class, f)})
			if v[0].State == contract.EligibilityUnmappable {
				t.Errorf("class %q features %d: unmappable: %s", class, f, v[0].Reason)
				continue
			}
			if _, err := p.Build(context.Background()); err != nil {
				bad++
				if bad <= 5 {
					t.Errorf("class %q features %d: mappable, refused: %v", class, f, err)
				}
			}
			p.Close()
		}
	}
	if bad > 0 {
		t.Errorf("%d cover shapes are mappable and do not build", bad)
	}
}

// TestCoverTypeByTilt: Type and EndProductType follow the device class and,
// with tilt, take the LF&TL members; a window is Rollershade / RollerShade with
// Lift alone, TiltBlindLift / Unknown with Tilt.
func TestCoverTypeByTilt(t *testing.T) {
	type te struct {
		typ windowcoveringdef.TypeEnum
		end windowcoveringdef.EndProductTypeEnum
	}
	unknown := te{windowcoveringdef.TypeUnknown, windowcoveringdef.EndProductTypeUnknown}
	lift := map[string]te{
		"":        {windowcoveringdef.TypeRollershade, windowcoveringdef.EndProductTypeRollerShade},
		"blind":   {windowcoveringdef.TypeRollershade, windowcoveringdef.EndProductTypeRollerShade},
		"shade":   {windowcoveringdef.TypeRollershade, windowcoveringdef.EndProductTypeRollerShade},
		"shutter": {windowcoveringdef.TypeShutter, windowcoveringdef.EndProductTypeRollerShutter},
		"curtain": {windowcoveringdef.TypeDrapery, windowcoveringdef.EndProductTypeCentralCurtain},
		"awning":  {windowcoveringdef.TypeAwning, windowcoveringdef.EndProductTypeAwningTerracePatio},
		"window":  {windowcoveringdef.TypeRollershade, windowcoveringdef.EndProductTypeRollerShade},
		"garage":  unknown, "gate": unknown, "door": unknown, "damper": unknown,
	}
	tilt := map[string]te{
		"":        {windowcoveringdef.TypeTiltBlindLift, windowcoveringdef.EndProductTypeInteriorBlind},
		"blind":   {windowcoveringdef.TypeTiltBlindLift, windowcoveringdef.EndProductTypeInteriorBlind},
		"shade":   {windowcoveringdef.TypeTiltBlindLift, windowcoveringdef.EndProductTypeSheerShade},
		"shutter": {windowcoveringdef.TypeTiltBlindLift, windowcoveringdef.EndProductTypeExteriorVenetianBlind},
		"curtain": {windowcoveringdef.TypeTiltBlindLift, windowcoveringdef.EndProductTypeVerticalBlindStripCurtain},
		"awning":  {windowcoveringdef.TypeTiltBlindLift, windowcoveringdef.EndProductTypeUnknown},
		"window":  {windowcoveringdef.TypeTiltBlindLift, windowcoveringdef.EndProductTypeUnknown},
		"garage":  unknown, "gate": unknown, "door": unknown, "damper": unknown,
	}
	// 15: lift only; 0: neither; 255: lift+tilt; 240: tilt only (SwitchBot
	// Blind Tilt); 48: binary tilt only.
	for _, f := range []int{15, 0, 255, 240, 48} {
		want := lift
		if f&(16|32|128) != 0 {
			want = tilt
		}
		for _, class := range coverClasses {
			t.Run(fmt.Sprintf("%s/%d", class, f), func(t *testing.T) {
				r := serve(t, cover(class, f))
				wantType(t, r, "cover", device.WindowCoveringType(testVersion), r.verdict("cover").State)
				st, _ := windowcoveringdef.StateFrom(r.values("cover", windowcoveringdef.ClusterID))
				if w := want[class]; st.Type != w.typ || st.EndProductType != w.end {
					t.Fatalf("Type %v EndProductType %v, want %v %v", st.Type, st.EndProductType, w.typ, w.end)
				}
			})
		}
	}
}

func (r *rig) cover(cmd datatype.CommandID, fields ...any) {
	r.t.Helper()
	switch cmd {
	case windowcoveringdef.CmdGoToLiftPercentage:
		r.invoke("cover", windowcoveringdef.ClusterID, cmd, windowcoveringdef.GoToLiftPercentageRequest{LiftPercent100thsValue: fields[0].(uint16)})
	case windowcoveringdef.CmdGoToTiltPercentage:
		r.invoke("cover", windowcoveringdef.ClusterID, cmd, windowcoveringdef.GoToTiltPercentageRequest{TiltPercent100thsValue: fields[0].(uint16)})
	default:
		r.invoke("cover", windowcoveringdef.ClusterID, cmd, nil)
	}
}

// TestCoverTiltOnlyPositional: a tilt-only cover with SET_TILT_POSITION
// (SwitchBot Blind Tilt, features 240) has no open_cover, close_cover or
// set_cover_position; its lift commands go to the tilt axis, as
// home-assistant-matter-hub does. Fully open and fully closed go to
// open_cover_tilt and close_cover_tilt, which it has; a position between to
// set_cover_tilt_position.
func TestCoverTiltOnlyPositional(t *testing.T) {
	r := serve(t, cover("blind", 240))
	r.cover(windowcoveringdef.CmdUpOrOpen)
	expect(t, r.command(), hamapping.MethodOpenTilt, "OPEN")
	r.cover(windowcoveringdef.CmdDownOrClose)
	expect(t, r.command(), hamapping.MethodCloseTilt, "CLOSE")
	r.cover(windowcoveringdef.CmdGoToLiftPercentage, uint16(2500))
	expect(t, r.command(), hamapping.MethodTilt, "75")
	r.cover(windowcoveringdef.CmdGoToLiftPercentage, uint16(0))
	expect(t, r.command(), hamapping.MethodOpenTilt, "OPEN")
	r.cover(windowcoveringdef.CmdGoToTiltPercentage, uint16(2500))
	expect(t, r.command(), hamapping.MethodTilt, "75")
	r.cover(windowcoveringdef.CmdGoToTiltPercentage, uint16(0))
	expect(t, r.command(), hamapping.MethodOpenTilt, "OPEN")
	r.cover(windowcoveringdef.CmdGoToTiltPercentage, uint16(10000))
	expect(t, r.command(), hamapping.MethodCloseTilt, "CLOSE")
	r.noMore()
}

// TestCoverTiltRefusedEnds: an open_tilt_position Home Assistant refuses
// (a string, a fraction; cover/entity.py:244 at 2026.12.2) converts
// nothing: the tilt position is not set and a command is answered
// InvalidCommand, handing out nothing.
func TestCoverTiltRefusedEnds(t *testing.T) {
	for _, open := range []any{"50", 50.5} {
		t.Run(fmt.Sprint(open), func(t *testing.T) {
			r := serve(t, tiltCover(0, nil, map[string]any{"open_tilt_position": open}))
			r.apply("cover", on(map[string]any{"state": "open", "current_tilt_position": 25}))
			st, _ := windowcoveringdef.StateFrom(r.values("cover", windowcoveringdef.ClusterID))
			if st.CurrentPositionTiltPercent100ths != nil {
				t.Errorf("tilt position %v, want none", *st.CurrentPositionTiltPercent100ths)
			}
			r.refused("cover", windowcoveringdef.ClusterID, windowcoveringdef.CmdGoToTiltPercentage, windowcoveringdef.GoToTiltPercentageRequest{TiltPercent100thsValue: 2500}, contract.StatusInvalidCommand)
			r.noMore()
		})
	}
}

// TestCoverTiltOneEnd: a tilt-only cover with SET_TILT_POSITION and only
// one of OPEN_TILT (144) and CLOSE_TILT (160) calls that method for its
// end and set_cover_tilt_position for the other.
func TestCoverTiltOneEnd(t *testing.T) {
	r := serve(t, cover("blind", 144))
	r.cover(windowcoveringdef.CmdUpOrOpen)
	expect(t, r.command(), hamapping.MethodOpenTilt, "OPEN")
	r.cover(windowcoveringdef.CmdDownOrClose)
	expect(t, r.command(), hamapping.MethodTilt, "0")
	for _, cmd := range []datatype.CommandID{windowcoveringdef.CmdGoToLiftPercentage, windowcoveringdef.CmdGoToTiltPercentage} {
		r.cover(cmd, uint16(0))
		expect(t, r.command(), hamapping.MethodOpenTilt, "OPEN")
		r.cover(cmd, uint16(10000))
		expect(t, r.command(), hamapping.MethodTilt, "0")
	}
	r.noMore()

	r = serve(t, cover("blind", 160))
	r.cover(windowcoveringdef.CmdUpOrOpen)
	expect(t, r.command(), hamapping.MethodTilt, "100")
	r.cover(windowcoveringdef.CmdDownOrClose)
	expect(t, r.command(), hamapping.MethodCloseTilt, "CLOSE")
	for _, cmd := range []datatype.CommandID{windowcoveringdef.CmdGoToLiftPercentage, windowcoveringdef.CmdGoToTiltPercentage} {
		r.cover(cmd, uint16(0))
		expect(t, r.command(), hamapping.MethodTilt, "100")
		r.cover(cmd, uint16(10000))
		expect(t, r.command(), hamapping.MethodCloseTilt, "CLOSE")
	}
	r.noMore()
}

// TestCoverTiltOneEndAlone: a cover with one of OPEN_TILT and CLOSE_TILT
// and no SET_TILT_POSITION has no Home Assistant service for the other
// end (open_cover_tilt requires OPEN_TILT, close_cover_tilt CLOSE_TILT,
// cover/services.py:58-70 at 2026.12.2, and helpers/service.py:780-790
// at 2026.12.2 refuses the call), so that end is refused with InvalidCommand and handed out to
// no one: UpOrOpen / DownOrClose of a tilt-only cover, GoToLiftPercentage
// of a tilt-only cover and GoToTiltPercentage of any. Its own end calls
// its method; a tilt between is refused with FAILURE as before.
func TestCoverTiltOneEndAlone(t *testing.T) {
	const invalid = contract.StatusInvalidCommand
	lift := func(pct uint16) spec.Encodable {
		return windowcoveringdef.GoToLiftPercentageRequest{LiftPercent100thsValue: pct}
	}
	tilt := func(pct uint16) spec.Encodable {
		return windowcoveringdef.GoToTiltPercentageRequest{TiltPercent100thsValue: pct}
	}
	cl := windowcoveringdef.ClusterID

	// OPEN_TILT alone (16): open opens, closed is refused.
	r := serve(t, cover("blind", 16))
	r.cover(windowcoveringdef.CmdUpOrOpen)
	expect(t, r.command(), hamapping.MethodOpenTilt, "OPEN")
	r.refused("cover", cl, windowcoveringdef.CmdDownOrClose, nil, invalid)
	r.cover(windowcoveringdef.CmdGoToLiftPercentage, uint16(0))
	expect(t, r.command(), hamapping.MethodOpenTilt, "OPEN")
	r.refused("cover", cl, windowcoveringdef.CmdGoToLiftPercentage, lift(10000), invalid)
	r.cover(windowcoveringdef.CmdGoToTiltPercentage, uint16(0))
	expect(t, r.command(), hamapping.MethodOpenTilt, "OPEN")
	r.refused("cover", cl, windowcoveringdef.CmdGoToTiltPercentage, tilt(10000), invalid)
	r.refusedLift(5000)
	r.refusedTilt(5000)
	r.noMore()

	// CLOSE_TILT alone (32): closed closes, open is refused.
	r = serve(t, cover("blind", 32))
	r.refused("cover", cl, windowcoveringdef.CmdUpOrOpen, nil, invalid)
	r.cover(windowcoveringdef.CmdDownOrClose)
	expect(t, r.command(), hamapping.MethodCloseTilt, "CLOSE")
	r.refused("cover", cl, windowcoveringdef.CmdGoToLiftPercentage, lift(0), invalid)
	r.cover(windowcoveringdef.CmdGoToLiftPercentage, uint16(10000))
	expect(t, r.command(), hamapping.MethodCloseTilt, "CLOSE")
	r.refused("cover", cl, windowcoveringdef.CmdGoToTiltPercentage, tilt(0), invalid)
	r.cover(windowcoveringdef.CmdGoToTiltPercentage, uint16(10000))
	expect(t, r.command(), hamapping.MethodCloseTilt, "CLOSE")
	r.refusedLift(5000)
	r.refusedTilt(5000)
	r.noMore()

	// With a lift (OPEN|CLOSE): the lift commands stay the lift's, the
	// tilt end without its feature is refused.
	r = serve(t, cover("shutter", 19)) // OPEN|CLOSE|OPEN_TILT
	r.cover(windowcoveringdef.CmdDownOrClose)
	expect(t, r.command(), "", "CLOSE")
	r.cover(windowcoveringdef.CmdGoToTiltPercentage, uint16(0))
	expect(t, r.command(), hamapping.MethodOpenTilt, "OPEN")
	r.refused("cover", cl, windowcoveringdef.CmdGoToTiltPercentage, tilt(10000), invalid)

	r = serve(t, cover("shutter", 35)) // OPEN|CLOSE|CLOSE_TILT
	r.cover(windowcoveringdef.CmdUpOrOpen)
	expect(t, r.command(), "", "OPEN")
	r.refused("cover", cl, windowcoveringdef.CmdGoToTiltPercentage, tilt(0), invalid)
	r.cover(windowcoveringdef.CmdGoToTiltPercentage, uint16(10000))
	expect(t, r.command(), hamapping.MethodCloseTilt, "CLOSE")
	r.noMore()
}

// TestCoverLiftEnds: every lift cover (any of OPEN 1, CLOSE 2, SET_POSITION 4),
// with no tilt and with the tilt sets 16, 32, 48, 128, 240, opens with
// open_cover where it has OPEN, else with set_cover_position 100 where it has
// SET_POSITION, and refuses the open end with InvalidCommand where it has
// neither (open_cover requires OPEN, set_cover_position SET_POSITION,
// cover/services.py:21-45 at 2026.12.2; helpers/service.py:780-790 at 2026.12.2
// refuses the call); the closed end symmetrically with CLOSE. UpOrOpen and
// GoToLiftPercentage 0 are the open end, DownOrClose and GoToLiftPercentage
// 10000 the closed end; GoToLiftPercentage with SET_POSITION stays
// set_cover_position at every percentage, and a position between without it is
// refused with FAILURE.
func TestCoverLiftEnds(t *testing.T) {
	const invalid = contract.StatusInvalidCommand
	cl := windowcoveringdef.ClusterID
	lift := func(pct uint16) spec.Encodable {
		return windowcoveringdef.GoToLiftPercentageRequest{LiftPercent100thsValue: pct}
	}
	const open, closeF, setPos = 1, 2, 4
	for liftF := 1; liftF <= 7; liftF++ {
		for _, tiltF := range []int{0, 16, 32, 48, 128, 240} {
			t.Run(fmt.Sprintf("%d", liftF|tiltF), func(t *testing.T) {
				r := serve(t, cover("blind", liftF|tiltF))
				// The open end.
				switch {
				case liftF&setPos != 0:
					r.cover(windowcoveringdef.CmdGoToLiftPercentage, uint16(0))
					expect(t, r.command(), hamapping.MethodSetPosition, "100")
				case liftF&open != 0:
					r.cover(windowcoveringdef.CmdGoToLiftPercentage, uint16(0))
					expect(t, r.command(), "", "OPEN")
				default:
					r.refused("cover", cl, windowcoveringdef.CmdGoToLiftPercentage, lift(0), invalid)
				}
				switch {
				case liftF&open != 0:
					r.cover(windowcoveringdef.CmdUpOrOpen)
					expect(t, r.command(), "", "OPEN")
				case liftF&setPos != 0:
					r.cover(windowcoveringdef.CmdUpOrOpen)
					expect(t, r.command(), hamapping.MethodSetPosition, "100")
				default:
					r.refused("cover", cl, windowcoveringdef.CmdUpOrOpen, nil, invalid)
				}
				// The closed end.
				switch {
				case liftF&setPos != 0:
					r.cover(windowcoveringdef.CmdGoToLiftPercentage, uint16(10000))
					expect(t, r.command(), hamapping.MethodSetPosition, "0")
				case liftF&closeF != 0:
					r.cover(windowcoveringdef.CmdGoToLiftPercentage, uint16(10000))
					expect(t, r.command(), "", "CLOSE")
				default:
					r.refused("cover", cl, windowcoveringdef.CmdGoToLiftPercentage, lift(10000), invalid)
				}
				switch {
				case liftF&closeF != 0:
					r.cover(windowcoveringdef.CmdDownOrClose)
					expect(t, r.command(), "", "CLOSE")
				case liftF&setPos != 0:
					r.cover(windowcoveringdef.CmdDownOrClose)
					expect(t, r.command(), hamapping.MethodSetPosition, "0")
				default:
					r.refused("cover", cl, windowcoveringdef.CmdDownOrClose, nil, invalid)
				}
				// A position between.
				if liftF&setPos != 0 {
					r.cover(windowcoveringdef.CmdGoToLiftPercentage, uint16(2500))
					expect(t, r.command(), hamapping.MethodSetPosition, "75")
				} else {
					r.refusedLift(2500)
				}
				r.noMore()
			})
		}
	}
}

// TestCoverNoLiftEnds: a cover with none of OPEN 1, CLOSE 2 and
// SET_POSITION 4 has neither open_cover, close_cover nor
// set_cover_position (cover/services.py:21-45 at 2026.12.2;
// helpers/service.py:780-790 at 2026.12.2 refuses the call). Without tilt
// (features 0, and 8 with STOP alone) UpOrOpen, DownOrClose and
// GoToLiftPercentage 0 and 10000 are refused with InvalidCommand and a
// position between with FAILURE, all handed out to no one. With a tilt
// (16, 32, 48, 128, 240, each also with STOP) the lift commands stay the
// tilt's: an end goes to open_tilt / close_tilt where the cover has
// OPEN_TILT / CLOSE_TILT, else to tilt where it has SET_TILT_POSITION,
// else it is refused with InvalidCommand.
func TestCoverNoLiftEnds(t *testing.T) {
	const invalid = contract.StatusInvalidCommand
	cl := windowcoveringdef.ClusterID
	lift := func(pct uint16) spec.Encodable {
		return windowcoveringdef.GoToLiftPercentageRequest{LiftPercent100thsValue: pct}
	}
	const openTilt, closeTilt, setTilt = 16, 32, 128
	for _, tiltF := range []int{0, 16, 32, 48, 128, 240} {
		for _, stop := range []int{0, 8} {
			f := tiltF | stop
			t.Run(fmt.Sprint(f), func(t *testing.T) {
				r := serve(t, cover("blind", f))
				end := func(cmd datatype.CommandID, req spec.Encodable, feature int, method, value, pos string) {
					t.Helper()
					switch {
					case tiltF&feature != 0:
						r.invoke("cover", cl, cmd, req)
						expect(t, r.command(), method, value)
					case tiltF&setTilt != 0:
						r.invoke("cover", cl, cmd, req)
						expect(t, r.command(), hamapping.MethodTilt, pos)
					default:
						r.refused("cover", cl, cmd, req, invalid)
					}
				}
				end(windowcoveringdef.CmdUpOrOpen, nil, openTilt, hamapping.MethodOpenTilt, "OPEN", "100")
				end(windowcoveringdef.CmdGoToLiftPercentage, lift(0), openTilt, hamapping.MethodOpenTilt, "OPEN", "100")
				end(windowcoveringdef.CmdDownOrClose, nil, closeTilt, hamapping.MethodCloseTilt, "CLOSE", "0")
				end(windowcoveringdef.CmdGoToLiftPercentage, lift(10000), closeTilt, hamapping.MethodCloseTilt, "CLOSE", "0")
				if tiltF&setTilt != 0 {
					r.cover(windowcoveringdef.CmdGoToLiftPercentage, uint16(2500))
					expect(t, r.command(), hamapping.MethodTilt, "75")
				} else {
					r.refusedLift(2500)
				}
				r.noMore()
			})
		}
	}
}

// tiltCover is a tilt-only cover with SET_TILT_POSITION alone (128) whose
// slats are open at open and closed at closed; extra holds further keys.
func tiltCover(open int, closed []any, extra map[string]any) model.Entity {
	x := map[string]any{"supported_features": 128}
	if closed != nil {
		x["open_tilt_position"] = open
		x["closed_tilt_positions"] = closed
	}
	maps.Copy(x, extra)
	return entity("cover", hacatalog.PlatformCover, model.Description{DeviceClass: "blind", Extra: x})
}

// TestCoverTiltFolds: the tilt position folds onto Matter's one axis by
// open_tilt_position and closed_tilt_positions (docs/by_design.md, "A
// two-sided tilt folds onto one axis"): the state is the distance from
// open towards the closed end on the position's side, at most 10000; a
// command goes from open towards the first closed end; UpOrOpen and
// DownOrClose of a cover without OPEN_TILT and CLOSE_TILT go to open and
// the first closed end.
func TestCoverTiltFolds(t *testing.T) {
	for _, c := range []struct {
		name   string
		open   int
		closed []any
		extra  map[string]any
		state  map[int]uint16 // Home Assistant position -> closed share
		cmd    map[uint16]string
		up     string
		down   string
	}{
		{name: "default", closed: nil, state: map[int]uint16{25: 7500, 0: 10000, 100: 0}, cmd: map[uint16]string{2500: "75"}, up: "100", down: "0"},
		{name: "100/[0]", open: 100, closed: []any{0}, state: map[int]uint16{25: 7500}, cmd: map[uint16]string{2500: "75"}, up: "100", down: "0"},
		{name: "0/[100]", open: 0, closed: []any{100}, state: map[int]uint16{25: 2500}, cmd: map[uint16]string{2500: "25"}, up: "0", down: "100"},
		{name: "50/[0,100]", open: 50, closed: []any{100, 0}, state: map[int]uint16{0: 10000, 25: 5000, 50: 0, 75: 5000, 100: 10000}, cmd: map[uint16]string{2000: "40"}, up: "50", down: "0"},
		{name: "30/[0,100]", open: 30, closed: []any{0, 100}, state: map[int]uint16{15: 5000, 65: 5000}, up: "30", down: "0"},
		{name: "60/[0]", open: 60, closed: []any{0}, state: map[int]uint16{30: 5000, 100: 6667}, cmd: map[uint16]string{5000: "30"}, up: "60", down: "0"},
		{name: "40/[0] beyond open", open: 40, closed: []any{0}, state: map[int]uint16{100: 10000, 20: 5000}},
		// Angles without open_tilt_position: open at the level slat
		// (round(90*100/180) = 50), closed at both ends.
		{name: "angles", closed: nil, extra: map[string]any{"tilt_start_angle": -90, "tilt_end_angle": 90}, state: map[int]uint16{25: 5000, 75: 5000}, up: "50", down: "0"},
		// Half to even: -start*100/(end-start) = 62.5 rounds to 62.
		{name: "angles half to even", closed: nil, extra: map[string]any{"tilt_start_angle": -50, "tilt_end_angle": 30}, up: "62"},
		// A whole float64 (a host's JSON decoding) and an []int are taken.
		{name: "float and []int", closed: nil, extra: map[string]any{"open_tilt_position": 50.0, "closed_tilt_positions": []int{100, 0}}, state: map[int]uint16{25: 5000, 75: 5000}, up: "50", down: "0"},
	} {
		t.Run(c.name, func(t *testing.T) {
			r := serve(t, tiltCover(c.open, c.closed, c.extra))
			for p, want := range c.state {
				r.apply("cover", on(map[string]any{"state": "open", "current_tilt_position": p}))
				st, _ := windowcoveringdef.StateFrom(r.values("cover", windowcoveringdef.ClusterID))
				if deref(st.CurrentPositionTiltPercent100ths) != any(want) || deref(st.TargetPositionTiltPercent100ths) != any(want) {
					t.Errorf("position %d: current %v target %v, want %d", p, deref(st.CurrentPositionTiltPercent100ths), deref(st.TargetPositionTiltPercent100ths), want)
				}
			}
			for x, want := range c.cmd {
				r.cover(windowcoveringdef.CmdGoToTiltPercentage, x)
				expect(t, r.command(), hamapping.MethodTilt, want)
				r.cover(windowcoveringdef.CmdGoToLiftPercentage, x)
				expect(t, r.command(), hamapping.MethodTilt, want)
			}
			if c.up != "" {
				r.cover(windowcoveringdef.CmdUpOrOpen)
				expect(t, r.command(), hamapping.MethodTilt, c.up)
			}
			if c.down != "" {
				r.cover(windowcoveringdef.CmdDownOrClose)
				expect(t, r.command(), hamapping.MethodTilt, c.down)
			}
			r.noMore()
		})
	}
}

// TestCoverTiltOnlyBinary: a tilt-only cover without SET_TILT_POSITION
// (OPEN_TILT|CLOSE_TILT) opens and closes its tilt: a lift fully open
// opens, fully closed closes, a position between is refused, and so does
// its own tilt percentage.
func TestCoverTiltOnlyBinary(t *testing.T) {
	r := serve(t, cover("blind", 48))
	r.cover(windowcoveringdef.CmdUpOrOpen)
	expect(t, r.command(), hamapping.MethodOpenTilt, "OPEN")
	r.cover(windowcoveringdef.CmdDownOrClose)
	expect(t, r.command(), hamapping.MethodCloseTilt, "CLOSE")
	r.cover(windowcoveringdef.CmdGoToLiftPercentage, uint16(0))
	expect(t, r.command(), hamapping.MethodOpenTilt, "OPEN")
	r.cover(windowcoveringdef.CmdGoToLiftPercentage, uint16(10000))
	expect(t, r.command(), hamapping.MethodCloseTilt, "CLOSE")
	r.refusedLift(5000)
	r.cover(windowcoveringdef.CmdGoToTiltPercentage, uint16(0))
	expect(t, r.command(), hamapping.MethodOpenTilt, "OPEN")
	r.cover(windowcoveringdef.CmdGoToTiltPercentage, uint16(10000))
	expect(t, r.command(), hamapping.MethodCloseTilt, "CLOSE")
	r.refusedTilt(5000)
	r.noMore()
}

// TestCoverLiftBinaryTilt: lift with OPEN_TILT|CLOSE_TILT but no
// SET_TILT_POSITION keeps its lift and opens or closes the tilt;
// set_cover_tilt_position would be refused.
func TestCoverLiftBinaryTilt(t *testing.T) {
	r := serve(t, cover("shutter", 51)) // OPEN|CLOSE|OPEN_TILT|CLOSE_TILT
	r.cover(windowcoveringdef.CmdUpOrOpen)
	expect(t, r.command(), "", "OPEN")
	r.cover(windowcoveringdef.CmdGoToLiftPercentage, uint16(10000))
	expect(t, r.command(), "", "CLOSE")
	r.cover(windowcoveringdef.CmdGoToTiltPercentage, uint16(0))
	expect(t, r.command(), hamapping.MethodOpenTilt, "OPEN")
	r.cover(windowcoveringdef.CmdGoToTiltPercentage, uint16(10000))
	expect(t, r.command(), hamapping.MethodCloseTilt, "CLOSE")
	r.refusedTilt(2500)
	r.noMore()
}

// TestCoverLiftTilt: lift and tilt with positions keep both axes as they
// were.
func TestCoverLiftTilt(t *testing.T) {
	r := serve(t, cover("blind", 255))
	r.cover(windowcoveringdef.CmdUpOrOpen)
	expect(t, r.command(), "", "OPEN")
	r.cover(windowcoveringdef.CmdDownOrClose)
	expect(t, r.command(), "", "CLOSE")
	r.cover(windowcoveringdef.CmdStopMotion)
	expect(t, r.command(), "", "STOP")
	r.cover(windowcoveringdef.CmdGoToLiftPercentage, uint16(2500))
	expect(t, r.command(), hamapping.MethodSetPosition, "75")
	r.cover(windowcoveringdef.CmdGoToTiltPercentage, uint16(2500))
	expect(t, r.command(), hamapping.MethodTilt, "75")
	r.noMore()
}

// TestCoverStopTilt: StopMotion of a cover with STOP_TILT and no STOP is
// stop_cover_tilt (MethodStopTilt); with STOP and STOP_TILT it stays
// stop_cover (the command binding's payload_stop).
func TestCoverStopTilt(t *testing.T) {
	// 112: tilt open, close and stop; 67: lift open and close, tilt stop.
	for _, f := range []int{112, 67} {
		t.Run(fmt.Sprint(f), func(t *testing.T) {
			r := serve(t, cover("blind", f))
			r.cover(windowcoveringdef.CmdStopMotion)
			expect(t, r.command(), hamapping.MethodStopTilt, "STOP")
			r.noMore()
		})
	}
	r := serve(t, cover("blind", 1|2|8|64)) // STOP and STOP_TILT
	r.cover(windowcoveringdef.CmdStopMotion)
	expect(t, r.command(), "", "STOP")
	r.noMore()
}

// refusedLift invokes GoToLiftPercentage and wants it refused with FAILURE.
func (r *rig) refusedLift(pct uint16) {
	r.t.Helper()
	_, err := fabrictest.Invoke(r.ctx, r.pair, r.ep("cover"), spec.CustomRequest{Cluster: windowcoveringdef.ClusterID, Command: windowcoveringdef.CmdGoToLiftPercentage, Fields: windowcoveringdef.GoToLiftPercentageRequest{LiftPercent100thsValue: pct}})
	if s := statusOf(err); s != 0x01 {
		r.t.Fatalf("GoToLiftPercentage %d: status 0x%02X (%v), want FAILURE", pct, s, err)
	}
}

// TestCoverPositionAwareLiftAlways: every cover serves PositionAwareLift, with
// or without SET_POSITION.
func TestCoverPositionAwareLiftAlways(t *testing.T) {
	for _, f := range []int{0, 3, 4, 15, 48, 240, 255} {
		p, _ := mapped(t, testDevice, []model.Entity{cover("shutter", f)})
		found := false
		for _, d := range p.Endpoints[0].Declarations {
			if wd, ok := d.(windowcoveringdef.Declare); ok {
				found = true
				if wd.Features&windowcoveringdef.FeaturePositionAwareLift == 0 {
					t.Errorf("features %d: Features 0x%X without PositionAwareLift", f, uint32(wd.Features))
				}
			}
		}
		if !found {
			t.Fatalf("features %d: no WindowCovering declaration", f)
		}
	}
}

// TestCoverLiftPositionFromState: without SET_POSITION the lift position
// is the state's — closed 10000, open 0, moving null — unless the state
// carries current_position, which wins.
func TestCoverLiftPositionFromState(t *testing.T) {
	r := serve(t, cover("shutter", 3)) // OPEN|CLOSE
	lift := func() (*uint16, *uint16) {
		st, _ := windowcoveringdef.StateFrom(r.values("cover", windowcoveringdef.ClusterID))
		return st.CurrentPositionLiftPercent100ths, st.TargetPositionLiftPercent100ths
	}
	for _, c := range []struct {
		state map[string]any
		want  *uint16
	}{
		{map[string]any{"state": "closed"}, new(uint16(10000))},
		{map[string]any{"state": "opening"}, nil},
		{map[string]any{"state": "open"}, new(uint16(0))},
		{map[string]any{"state": "closing"}, nil},
		{map[string]any{"state": "open", "current_position": 30}, new(uint16(7000))},
	} {
		r.apply("cover", on(c.state))
		cur, tgt := lift()
		if !equalPtr(cur, c.want) || !equalPtr(tgt, c.want) {
			t.Errorf("state %v: current %v target %v, want %v", c.state, deref(cur), deref(tgt), deref(c.want))
		}
	}
}

func equalPtr(a, b *uint16) bool { return a == nil && b == nil || a != nil && b != nil && *a == *b }

func deref(p *uint16) any {
	if p == nil {
		return nil
	}
	return *p
}

// TestCoverGoToLiftWithoutSetPosition: without SET_POSITION a
// GoToLiftPercentage of 0 opens, of 10000 closes, and any position between
// is refused with FAILURE and hands out nothing — no threshold turns 40 %
// into "close fully" (docs/by_design.md). With SET_TILT_POSITION a
// tilt-only cover's lift percentage stays exact.
func TestCoverGoToLiftWithoutSetPosition(t *testing.T) {
	r := serve(t, cover("shutter", 3)) // OPEN|CLOSE; neither axis: TestCoverNoLiftEnds
	r.cover(windowcoveringdef.CmdGoToLiftPercentage, uint16(0))
	expect(t, r.command(), "", "OPEN")
	r.cover(windowcoveringdef.CmdGoToLiftPercentage, uint16(10000))
	expect(t, r.command(), "", "CLOSE")
	for _, pct := range []uint16{1, 4000, 5000, 9999} {
		r.refusedLift(pct)
	}
	r.noMore()
	r = serve(t, cover("blind", 240))
	r.cover(windowcoveringdef.CmdGoToLiftPercentage, uint16(4000))
	expect(t, r.command(), hamapping.MethodTilt, "60")
	r.noMore()
}

// refusedTilt invokes GoToTiltPercentage and wants it refused with FAILURE.
func (r *rig) refusedTilt(pct uint16) {
	r.t.Helper()
	_, err := fabrictest.Invoke(r.ctx, r.pair, r.ep("cover"), spec.CustomRequest{Cluster: windowcoveringdef.ClusterID, Command: windowcoveringdef.CmdGoToTiltPercentage, Fields: windowcoveringdef.GoToTiltPercentageRequest{TiltPercent100thsValue: pct}})
	if s := statusOf(err); s != 0x01 {
		r.t.Fatalf("GoToTiltPercentage %d: status 0x%02X (%v), want FAILURE", pct, s, err)
	}
}

// TestCoverPositionAwareTiltWithTilt: a cover with any tilt feature serves
// PositionAwareTilt; without SET_TILT_POSITION its tilt position stays
// unknown (null), GoToTiltPercentage 0 opens, 10000 closes, a tilt between
// is refused with FAILURE and hands out nothing.
func TestCoverPositionAwareTiltWithTilt(t *testing.T) {
	for f, want := range map[int]bool{0: false, 15: false, 16: true, 32: true, 48: true, 51: true, 128: true, 240: true, 255: true} {
		p, _ := mapped(t, testDevice, []model.Entity{cover("blind", f)})
		for _, d := range p.Endpoints[0].Declarations {
			if wd, ok := d.(windowcoveringdef.Declare); ok && (wd.Features&windowcoveringdef.FeaturePositionAwareTilt != 0) != want {
				t.Errorf("features %d: Features 0x%X, PositionAwareTilt want %v", f, uint32(wd.Features), want)
			}
		}
	}
	r := serve(t, cover("blind", 51)) // OPEN|CLOSE|OPEN_TILT|CLOSE_TILT
	r.apply("cover", on(map[string]any{"state": "open", "current_position": 100}))
	st, _ := windowcoveringdef.StateFrom(r.values("cover", windowcoveringdef.ClusterID))
	if st.CurrentPositionTiltPercent100ths != nil || st.TargetPositionTiltPercent100ths != nil {
		t.Fatalf("tilt position %v %v, want unknown", deref(st.CurrentPositionTiltPercent100ths), deref(st.TargetPositionTiltPercent100ths))
	}
	for _, pct := range []uint16{1, 4000, 9999} {
		r.refusedTilt(pct)
	}
	r.noMore()
}

// TestCoverTiltLostIsUnknownAfterReplan: a cover that loses
// SET_TILT_POSITION (240 → 112) is re-planned at the same endpoint key,
// where go-fabric restores the nonvolatile CurrentPositionTiltPercent100ths
// the node stored for it (node/nonvolatile.go:581-586 @v0.52.0). The row
// states the tilt position null without SET_TILT_POSITION, so the stored
// 2000 is not served (go-hamapping #44 against v0.13.0).
func TestCoverTiltLostIsUnknownAfterReplan(t *testing.T) {
	r := serve(t, cover("blind", 240))
	r.apply("cover", on(map[string]any{"state": "open", "current_tilt_position": 80}))
	st, _ := windowcoveringdef.StateFrom(r.values("cover", windowcoveringdef.ClusterID))
	if deref(st.CurrentPositionTiltPercent100ths) != any(uint16(2000)) {
		t.Fatalf("tilt position %v, want 2000", deref(st.CurrentPositionTiltPercent100ths))
	}
	before := r.ep("cover")

	plan, _ := mapped(t, testDevice, []model.Entity{cover("blind", 112)})
	t.Cleanup(plan.Close)
	devs, err := plan.Build(r.ctx)
	if err != nil {
		t.Fatal(err)
	}
	if err := r.pair.Device.Node().Aggregator().Replace(r.ctx, plan.Endpoints[0].Options.StableKey, devs[0]); err != nil {
		t.Fatal(err)
	}
	r.plan.Close()
	r.plan = plan
	if after := r.ep("cover"); after != before {
		t.Fatalf("endpoint %d after the re-plan, %d before", after, before)
	}
	r.apply("cover", on(map[string]any{"state": "open"}))
	st, _ = windowcoveringdef.StateFrom(r.values("cover", windowcoveringdef.ClusterID))
	if st.CurrentPositionTiltPercent100ths != nil || st.TargetPositionTiltPercent100ths != nil {
		t.Fatalf("tilt position %v %v after losing SET_TILT_POSITION, want unknown",
			deref(st.CurrentPositionTiltPercent100ths), deref(st.TargetPositionTiltPercent100ths))
	}
}

// TestReplacedDeviceServesItsStateAtOnce: states applied between Build and
// Replace are what a controller reads, without a gap of initial values (a closed
// contact read as open).
func TestReplacedDeviceServesItsStateAtOnce(t *testing.T) {
	closed := func(r *rig) bool {
		st, _ := booleanstatedef.StateFrom(r.values("door", booleanstatedef.ClusterID))
		return st.StateValue
	}
	r := serve(t, binary("door", "door"))
	r.apply("door", value("off"))
	if !closed(r) {
		t.Fatal("the contact is not closed")
	}
	plan, _ := mapped(t, testDevice, []model.Entity{binary("door", "door")})
	t.Cleanup(plan.Close)
	devs, err := plan.Build(r.ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range plan.Apply(r.ctx, "door", value("off")) {
		if p.Err != nil {
			t.Errorf("Apply before the device is served: %v", p.Err)
		}
	}
	if err := r.pair.Device.Node().Aggregator().Replace(r.ctx, plan.Endpoints[0].Options.StableKey, devs[0]); err != nil {
		t.Fatal(err)
	}
	r.plan.Close()
	r.plan = plan
	if !closed(r) || !r.reachable("door") {
		t.Error("the replaced contact does not serve the state applied before")
	}
}
