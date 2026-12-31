package game

import (
	"testing"
	"testing/fstest"

	"github.com/openkakutou/stage"
)

// The rest is compared with Ikemen GO on every key by the match probe-stage.
func TestStageInfoOf_AStageThatWritesLittle_HasTheDefaults(t *testing.T) {
	st := wideStage()
	st.Name = "Room"
	info := stageInfoOf(st)
	if info.DisplayName != "Room" {
		t.Errorf("display name = %q, want the name", info.DisplayName)
	}
	for name, want := range map[string]float64{
		"stageinfo.resetbg": 1, "stageinfo.autoturn": 1, "stageinfo.zoffsetlink": -1, "stageinfo.xscale": 1,
		"camera.tensionvel": 1, "camera.yscrollspeed": 1, "camera.startzoom": 1, "camera.ytension.enable": 0,
	} {
		if got := info.Numbers[name]; got != want {
			t.Errorf("%s = %v, want %v", name, got, want)
		}
	}
}

// resetbg 0 (v1.0.0, system.go:2503-2505).
func TestStartRound_AStageOfResetBG0_KeepsItsClock(t *testing.T) {
	for _, resets := range []bool{true, false} {
		st := wideStage()
		st.BGdef.ResetBG = &resets
		p1, p2 := kfmPair(t)
		m, err := NewMatch(p1, p2, st, Setup{Rounds: 3, TimeLimitSeconds: 99, Seed: 1})
		if err != nil {
			t.Fatal(err)
		}
		for range 5 {
			if err := m.Step(scriptedInput(1)); err != nil {
				t.Fatal(err)
			}
		}
		if err := m.reset(2); err != nil {
			t.Fatal(err)
		}
		want := 5
		if resets {
			want = 0
		}
		if got := m.StageTicks(); got != want {
			t.Errorf("resetbg %v: the stage's clock starts round 2 at %d, want %d", resets, got, want)
		}
	}
}

// v1.0.0, stage.go:1308-1334 and 1394-1397.
func TestReadStageFiles_TheSheetMakesAMugen11Stage(t *testing.T) {
	files := fstest.MapFS{
		"b/b.def": {Data: []byte("[Info]\nmugenversion = 1.0\n[Shadow]\ncolor = 10,20,30\n[BGdef]\nspr = b.sff\n")},
		"b/b.sff": {Data: append([]byte("ElecbyteSpr\x00"), 0, 1, 0, 2)},
	}
	st, err := LoadStage(files, "b/b.def")
	if err != nil {
		t.Fatal(err)
	}
	p1, p2 := kfmPair(t)
	m, err := NewMatch(p1, p2, st, Setup{Rounds: 3})
	if err != nil {
		t.Fatal(err)
	}
	m.ReadStageFiles(files, "b/b.def")
	if minor := m.stageInfo.Numbers["info.mugenversion.minor"]; minor != 1 {
		t.Errorf("mugen version 1.%v, want 1.1", minor)
	}
	if red := m.stageInfo.Numbers["shadow.color.r"]; red != 0 || m.Stage().Shadow.Color != (stage.RGB{}) {
		t.Errorf("shadow red = %v, drawn %v, want black", red, m.Stage().Shadow.Color)
	}
}

// The time played starts again with the places, whatever the stage's clock does (v1.0.0, system.go:2488).
func TestTraining_OnAStageOfResetBG0_CountsItsTimeFromTheStart(t *testing.T) {
	st, keeps := wideStage(), false
	st.BGdef.ResetBG = &keeps
	p1, p2 := kfmPair(t)
	m, err := NewMatch(p1, p2, st, Setup{Rounds: 1, Training: true})
	if err != nil {
		t.Fatal(err)
	}
	stepN(t, m, 5)
	if err := m.reset(1); err != nil {
		t.Fatal(err)
	}
	stepN(t, m, 1)
	if m.trainingTicks != 1 || m.StageTicks() != 6 {
		t.Errorf("training %d ticks, stage %d, want 1 and 6", m.trainingTicks, m.StageTicks())
	}
}
