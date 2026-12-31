// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 The go-hamapping Authors. Portions derived from matter.js, Copyright 2022-2026 Matter.js Authors, Apache-2.0. Portions derived from Home Assistant Core, Copyright The Home Assistant Authors, Apache-2.0. Portions derived from home-assistant-matter-hub (its licence file names no holder), Apache-2.0.

package hamapping_test

import (
	"testing"

	"sukramj.dev/go-hamqtt/model"
	"thingfabric.dev/go-fabric/cluster/spec"
	keypaddef "thingfabric.dev/go-fabric/cluster/spec/keypadinput"
	levelcontroldef "thingfabric.dev/go-fabric/cluster/spec/levelcontrol"
	playbackdef "thingfabric.dev/go-fabric/cluster/spec/mediaplayback"
	onoffdef "thingfabric.dev/go-fabric/cluster/spec/onoff"
	"thingfabric.dev/go-fabric/contract"
	"thingfabric.dev/go-fabric/controller/client"
	"thingfabric.dev/go-fabric/datatype"
	"thingfabric.dev/go-fabric/device"
	"thingfabric.dev/go-fabric/fabrictest"

	"sukramj.dev/go-hamapping"
)

func player(key, class string, features ...string) model.Entity {
	return entity(key, "media_player", model.Description{
		DeviceClass: model.DeviceClass(class), Extra: map[string]any{"supported_features": features},
	})
}

func TestMediaPlayerSpeaker(t *testing.T) {
	r := serve(t, player("spk", "speaker", "TURN_ON", "TURN_OFF", "VOLUME_SET"))
	wantType(t, r, "spk", device.SpeakerType(testVersion), contract.EligibilityMappable)
	r.apply("spk", on(map[string]any{"state": "playing", "volume_level": 0.5}))
	if st, _ := onoffdef.StateFrom(r.values("spk", onoffdef.ClusterID)); !st.OnOff {
		t.Fatal("OnOff false while playing")
	}
	if st, _ := levelcontroldef.StateFrom(r.values("spk", levelcontroldef.ClusterID)); st.CurrentLevel == nil || *st.CurrentLevel != 127 {
		t.Fatalf("CurrentLevel %v, want 127", st.CurrentLevel)
	}
	r.invoke("spk", onoffdef.ClusterID, onoffdef.CmdOff, nil)
	expect(t, r.command(), hamapping.MethodTurnOff, "OFF")
	r.invoke("spk", onoffdef.ClusterID, onoffdef.CmdToggle, nil)
	expect(t, r.command(), hamapping.MethodToggle, "TOGGLE")
	r.invoke("spk", levelcontroldef.ClusterID, levelcontroldef.CmdMoveToLevel, levelcontroldef.MoveToLevelRequest{Level: 200})
	expect(t, r.command(), hamapping.MethodVolumeLevel, "200")
	r.apply("spk", on(map[string]any{"state": "standby", "volume_level": 0.5}))
	if st, _ := onoffdef.StateFrom(r.values("spk", onoffdef.ClusterID)); st.OnOff {
		t.Fatal("OnOff true in standby")
	}
	r.noMore()
}

func TestMediaPlayerMute(t *testing.T) {
	r := serve(t, player("spk", "", "VOLUME_MUTE", "VOLUME_SET"))
	wantType(t, r, "spk", device.SpeakerType(testVersion), contract.EligibilityMappable)
	r.apply("spk", on(map[string]any{"state": "playing", "is_volume_muted": true, "volume_level": 0.2}))
	if st, _ := onoffdef.StateFrom(r.values("spk", onoffdef.ClusterID)); st.OnOff {
		t.Fatal("OnOff true while muted")
	}
	r.invoke("spk", onoffdef.ClusterID, onoffdef.CmdOn, nil)
	expect(t, r.command(), hamapping.MethodVolumeMute, "false")
	r.invoke("spk", onoffdef.ClusterID, onoffdef.CmdOff, nil)
	expect(t, r.command(), hamapping.MethodVolumeMute, "true")
	// No service toggles mute: Toggle branches on the plug's OnOff ("not
	// muted") and calls volume_mute with the inverse (if: {state: OnOff}).
	r.invoke("spk", onoffdef.ClusterID, onoffdef.CmdToggle, nil)
	expect(t, r.command(), hamapping.MethodVolumeMute, "false")
	r.apply("spk", on(map[string]any{"state": "playing", "is_volume_muted": false, "volume_level": 0.2}))
	if st, _ := onoffdef.StateFrom(r.values("spk", onoffdef.ClusterID)); !st.OnOff {
		t.Fatal("OnOff false while unmuted")
	}
	r.invoke("spk", onoffdef.ClusterID, onoffdef.CmdToggle, nil)
	expect(t, r.command(), hamapping.MethodVolumeMute, "true")
	r.noMore()
}

func TestMediaPlayerPredicates(t *testing.T) {
	for _, c := range []struct {
		features []string
		row      string
		state    contract.EligibilityState
	}{
		{[]string{"VOLUME_SET"}, "media_player/speaker_volume", contract.EligibilityPartial},
		{[]string{"TURN_ON", "TURN_OFF"}, "media_player/speaker_fixed_volume", contract.EligibilityMappable},
		{[]string{"TURN_ON", "TURN_OFF", "VOLUME_SET"}, "media_player/speaker", contract.EligibilityMappable},
		{[]string{"VOLUME_MUTE"}, "media_player/speaker_mute_fixed_volume", contract.EligibilityMappable},
		{[]string{"VOLUME_MUTE", "VOLUME_SET"}, "media_player/speaker_mute", contract.EligibilityMappable},
		{[]string{"PLAY", "PAUSE"}, "media_player/unmapped", contract.EligibilityUnmappable},
	} {
		_, v := mapped(t, testDevice, []model.Entity{player("p", "receiver", c.features...)})
		if v[0].Row != c.row || v[0].State != c.state {
			t.Errorf("%v: %+v", c.features, v[0])
		}
	}
}

func TestMediaPlayerTV(t *testing.T) {
	r := serve(t, player("tv", "tv", "TURN_ON", "TURN_OFF", "PLAY", "PAUSE", "STOP", "VOLUME_STEP", "VOLUME_MUTE"))
	wantType(t, r, "tv", device.BasicVideoPlayerType(testVersion), contract.EligibilityPartial)
	r.apply("tv", on(map[string]any{"state": "paused"}))
	if st, _ := playbackdef.StateFrom(r.values("tv", playbackdef.ClusterID)); st.CurrentState != playbackdef.PlaybackStatePaused {
		t.Fatalf("CurrentState %v", st.CurrentState)
	}
	r.invoke("tv", playbackdef.ClusterID, playbackdef.CmdPlay, nil)
	expect(t, r.command(), hamapping.MethodMediaPlay, "PLAY")
	r.invoke("tv", playbackdef.ClusterID, playbackdef.CmdStop, nil)
	expect(t, r.command(), hamapping.MethodMediaStop, "STOP")
	r.invoke("tv", onoffdef.ClusterID, onoffdef.CmdOn, nil)
	expect(t, r.command(), hamapping.MethodTurnOn, "ON")
	r.invoke("tv", onoffdef.ClusterID, onoffdef.CmdToggle, nil)
	expect(t, r.command(), hamapping.MethodToggle, "TOGGLE")
	res, err := fabrictest.Invoke(r.ctx, r.pair, r.ep("tv"), spec.CustomRequest{Cluster: keypaddef.ClusterID, Command: keypaddef.CmdSendKey, Fields: keypaddef.SendKeyRequest{KeyCode: keypaddef.CecKeyCodeVolumeUp}})
	if err != nil {
		t.Fatal(err)
	}
	expect(t, r.command(), hamapping.MethodKey, "65")
	if got := sendKeyStatus(t, res); got != keypaddef.StatusSuccess {
		t.Fatalf("VolumeUp: %v", got)
	}
	res, err = fabrictest.Invoke(r.ctx, r.pair, r.ep("tv"), spec.CustomRequest{Cluster: keypaddef.ClusterID, Command: keypaddef.CmdSendKey, Fields: keypaddef.SendKeyRequest{KeyCode: keypaddef.CecKeyCodeSelect}})
	if err != nil {
		t.Fatal(err)
	}
	if got := sendKeyStatus(t, res); got != keypaddef.StatusUnsupportedKey {
		t.Fatalf("Select: %v, want UnsupportedKey", got)
	}
	r.noMore()
}

func sendKeyStatus(t *testing.T, res client.Result) keypaddef.StatusEnum {
	t.Helper()
	var resp keypaddef.SendKeyResponse
	if err := resp.DecodeTLV(res.Fields); err != nil {
		t.Fatal(err)
	}
	return resp.Status
}

// TestMediaPlayerSpeakerFixedVolume: without VOLUME_SET (core
// media_player/services.py:168-182 at 2026.12.2) the Speaker's mandatory
// LevelControl (matter.js speaker.element.ts:18-19 at 862ad75f) shows the
// volume and refuses every command: none moves the level silently.
func TestMediaPlayerSpeakerFixedVolume(t *testing.T) {
	for _, features := range [][]string{{"TURN_ON", "TURN_OFF"}, {"VOLUME_MUTE"}} {
		r := serve(t, player("spk", "speaker", features...))
		r.apply("spk", on(map[string]any{"state": "playing", "volume_level": 0.5, "is_volume_muted": false}))
		for _, c := range []struct {
			cmd    datatype.CommandID
			fields spec.Encodable
		}{
			{levelcontroldef.CmdMoveToLevel, levelcontroldef.MoveToLevelRequest{Level: 200}},
			{levelcontroldef.CmdMoveToLevelWithOnOff, levelcontroldef.MoveToLevelWithOnOffRequest{Level: 200}},
			{levelcontroldef.CmdStep, levelcontroldef.StepRequest{StepMode: levelcontroldef.StepModeUp, StepSize: 50}},
			{levelcontroldef.CmdMove, levelcontroldef.MoveRequest{MoveMode: levelcontroldef.MoveModeUp, Rate: spec.ValueOf(uint8(50))}},
		} {
			_, err := fabrictest.Invoke(r.ctx, r.pair, r.ep("spk"), spec.CustomRequest{Cluster: levelcontroldef.ClusterID, Command: c.cmd, Fields: c.fields})
			if statusOf(err) != 0x85 {
				t.Errorf("%v: LevelControl 0x%02X: %v, want INVALID_COMMAND", features, c.cmd, err)
			}
		}
		if st, _ := levelcontroldef.StateFrom(r.values("spk", levelcontroldef.ClusterID)); st.CurrentLevel == nil || *st.CurrentLevel != 127 {
			t.Errorf("%v: CurrentLevel %v, want 127", features, st.CurrentLevel)
		}
		r.noMore()
	}
}

// TestMediaPlayerTVWithoutFeatures: a tv's Play, Pause, Stop and keys go to the
// entity only with the feature their service needs (core
// media_player/services.py:108-149,183-197 at 2026.12.2); without it the
// command is refused with INVALID_COMMAND, never a silent success.
func TestMediaPlayerTVWithoutFeatures(t *testing.T) {
	r := serve(t, player("tv", "tv", "PLAY"))
	r.invoke("tv", playbackdef.ClusterID, playbackdef.CmdPlay, nil)
	expect(t, r.command(), hamapping.MethodMediaPlay, "PLAY")
	for _, cmd := range []datatype.CommandID{playbackdef.CmdPause, playbackdef.CmdStop} {
		if _, err := fabrictest.Invoke(r.ctx, r.pair, r.ep("tv"), spec.CustomRequest{Cluster: playbackdef.ClusterID, Command: cmd, Fields: nil}); statusOf(err) != 0x85 {
			t.Errorf("MediaPlayback 0x%02X without its feature: %v, want INVALID_COMMAND", cmd, err)
		}
	}
	for _, key := range []keypaddef.CecKeyCodeEnum{keypaddef.CecKeyCodePower, keypaddef.CecKeyCodeVolumeUp, keypaddef.CecKeyCodeVolumeDown, keypaddef.CecKeyCodeMute} {
		_, err := fabrictest.Invoke(r.ctx, r.pair, r.ep("tv"), spec.CustomRequest{Cluster: keypaddef.ClusterID, Command: keypaddef.CmdSendKey, Fields: keypaddef.SendKeyRequest{KeyCode: key}})
		if statusOf(err) != 0x85 {
			t.Errorf("SendKey %v without its feature: %v, want INVALID_COMMAND", key, err)
		}
	}
	r.noMore()
	// With the volume and mute features and one of the two power ones:
	// the volume keys go out, Power does not, another key is unsupported.
	r = serve(t, player("tv", "tv", "TURN_ON", "VOLUME_STEP", "VOLUME_MUTE"))
	for _, key := range []keypaddef.CecKeyCodeEnum{keypaddef.CecKeyCodeVolumeDown, keypaddef.CecKeyCodeMute} {
		res, err := fabrictest.Invoke(r.ctx, r.pair, r.ep("tv"), spec.CustomRequest{Cluster: keypaddef.ClusterID, Command: keypaddef.CmdSendKey, Fields: keypaddef.SendKeyRequest{KeyCode: key}})
		if err != nil || sendKeyStatus(t, res) != keypaddef.StatusSuccess {
			t.Fatalf("SendKey %v: %v", key, err)
		}
		r.command()
	}
	if _, err := fabrictest.Invoke(r.ctx, r.pair, r.ep("tv"), spec.CustomRequest{Cluster: keypaddef.ClusterID, Command: keypaddef.CmdSendKey, Fields: keypaddef.SendKeyRequest{KeyCode: keypaddef.CecKeyCodePower}}); statusOf(err) != 0x85 {
		t.Errorf("SendKey Power without TURN_OFF: %v, want INVALID_COMMAND", err)
	}
	res, err := fabrictest.Invoke(r.ctx, r.pair, r.ep("tv"), spec.CustomRequest{Cluster: keypaddef.ClusterID, Command: keypaddef.CmdSendKey, Fields: keypaddef.SendKeyRequest{KeyCode: keypaddef.CecKeyCodeSelect}})
	if err != nil || sendKeyStatus(t, res) != keypaddef.StatusUnsupportedKey {
		t.Errorf("SendKey Select: %v, want UnsupportedKey", err)
	}
	r.noMore()
}

// TestMediaPlayerMuteAfterReplanIsStated: a speaker that loses TURN_ON and
// TURN_OFF is re-planned at the same endpoint key from the power row
// (speaker: OnOff is power) to the mute row (speaker_mute: OnOff is "not
// muted"), where go-fabric restores the nonvolatile OnOff the node stored
// for it (cluster/spec/onoff/definition_gen.go:317-321, node/nonvolatile.go:
// 581-586 @v0.52.0). Home Assistant drops is_volume_muted while the player
// is off (core media_player/entity.py:734-739 at 2026.12.2), so the mute
// row states OnOff without it as home-assistant-matter-hub does (not muted,
// media-player-on-off-server.ts:8-10 at 664575a) and the stored power state
// is not served as the mute state (go-hamapping #75).
func TestMediaPlayerMuteAfterReplanIsStated(t *testing.T) {
	r := serve(t, player("spk", "speaker", "TURN_ON", "TURN_OFF", "VOLUME_MUTE", "VOLUME_SET"))
	r.apply("spk", on(map[string]any{"state": "off"}))
	if st, _ := onoffdef.StateFrom(r.values("spk", onoffdef.ClusterID)); st.OnOff {
		t.Fatal("OnOff true while off")
	}
	before := r.ep("spk")

	plan, _ := mapped(t, testDevice, []model.Entity{player("spk", "speaker", "VOLUME_MUTE", "VOLUME_SET")})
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
	if after := r.ep("spk"); after != before {
		t.Fatalf("endpoint %d after the re-plan, %d before", after, before)
	}
	r.apply("spk", on(map[string]any{"state": "off"}))
	if st, _ := onoffdef.StateFrom(r.values("spk", onoffdef.ClusterID)); !st.OnOff {
		t.Fatal("OnOff false after the re-plan without is_volume_muted, want true (not muted)")
	}
	r.apply("spk", on(map[string]any{"state": "playing", "is_volume_muted": true}))
	if st, _ := onoffdef.StateFrom(r.values("spk", onoffdef.ClusterID)); st.OnOff {
		t.Fatal("OnOff true while muted")
	}
}

// TestMediaPlayerMuteFreshOffIsStated: a fresh mute endpoint whose player
// is off carries no is_volume_muted (core media_player/entity.py:734-739 at
// 2026.12.2); the row states "not muted" instead of serving the server's
// initial OnOff false as "muted" (go-hamapping #75).
func TestMediaPlayerMuteFreshOffIsStated(t *testing.T) {
	r := serve(t, player("spk", "speaker", "VOLUME_MUTE", "VOLUME_SET"))
	r.apply("spk", on(map[string]any{"state": "off"}))
	if st, _ := onoffdef.StateFrom(r.values("spk", onoffdef.ClusterID)); !st.OnOff {
		t.Fatal("OnOff false on a fresh mute endpoint while off, want true (not muted)")
	}
}
