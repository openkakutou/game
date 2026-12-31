package game

import (
	"testing"

	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/stage"
)

func change(m *Match, name string, values []float64) {
	m.changeStage([]evaluator.StageChange{{Name: name, Values: values}})
}

// A character changes its match's stage, never the one the next match is made from.
func TestChangeStage_IsReadAtOnceAndLeavesTheStageOfTheContent(t *testing.T) {
	st := wideStage()
	left, shadow := st.StageBoundaries.Left, st.Shadow
	p1, p2 := kfmPair(t)
	m, err := NewMatch(p1, p2, st, Setup{Rounds: 3})
	if err != nil {
		t.Fatal(err)
	}
	change(m, "playerinfo.leftbound", []float64{-77})
	change(m, "shadow.color", []float64{300, 20})
	change(m, "camera.boundleft", []float64{-33})
	if got := m.stageInfo.Numbers["playerinfo.leftbound"]; got != -77 || m.Bounds.Left >= 0 {
		t.Errorf("read %v with bounds %+v, want -77", got, m.Bounds)
	}
	if m.stageInfo.Numbers["shadow.color.r"] != 255 || m.stageInfo.Numbers["camera.boundleft"] != -33 {
		t.Errorf("%v", m.stageInfo.Numbers)
	}
	if st.StageBoundaries.Left != left || st.Shadow != shadow {
		t.Error("the stage of the content has changed")
	}
}

// Every setting ModifyStageVar can write is one StageVar reads back.
func TestChangeStage_EverySettingIsReadBack(t *testing.T) {
	for _, name := range []string{
		"camera.autocenter", "camera.boundleft", "camera.boundright", "camera.boundhigh", "camera.boundlow", "camera.verticalfollow",
		"camera.floortension", "camera.lowestcap", "camera.ytension.enable", "camera.tensionhigh", "camera.tensionlow", "camera.tension", "camera.tensionvel", "camera.cuthigh",
		"camera.cutlow", "camera.startzoom", "camera.zoomout", "camera.zoomin", "camera.zoomindelay", "camera.zoominspeed",
		"camera.zoomoutspeed", "camera.yscrollspeed", "playerinfo.leftbound", "playerinfo.rightbound", "playerinfo.topbound",
		"playerinfo.botbound", "playerinfo.p1startx", "playerinfo.p1starty", "playerinfo.p2startx", "playerinfo.p2starty",
		"playerinfo.p1startz", "playerinfo.p2startz", "playerinfo.p1facing", "playerinfo.p2facing", "scaling.topz", "scaling.botz",
		"scaling.topscale", "scaling.botscale", "bound.screenleft", "bound.screenright", "stageinfo.autoturn", "stageinfo.resetbg",
		"stageinfo.xscale", "stageinfo.yscale", "stageinfo.zoffset", "stageinfo.zoffsetlink", "shadow.intensity", "shadow.yscale",
		"shadow.ydelta", "shadow.xshear", "reflection.intensity", "reflection.yscale", "reflection.xshear",
	} {
		p1, p2 := kfmPair(t)
		m, err := NewMatch(p1, p2, wideStage(), Setup{Rounds: 3})
		if err != nil {
			t.Fatal(err)
		}
		was := m.stageInfo.Numbers[name]
		want := 1.0
		if was == 1 {
			want = 0
		}
		change(m, name, []float64{want})
		if got := m.stageInfo.Numbers[name]; got != want {
			t.Errorf("%s reads %v after %v was written", name, got, want)
		}
	}
}

func changedMatch(t *testing.T, set func(*stage.Stage)) *Match {
	t.Helper()
	st := wideStage()
	set(st)
	p1, p2 := kfmPair(t)
	m, err := NewMatch(p1, p2, st, Setup{Rounds: 3})
	if err != nil {
		t.Fatal(err)
	}
	return m
}

// The three settings of the tensions are apart: only a file's tensionlow switches the camera by its presence
// (bytecode.go:14267-14305, stage.go:1272 @ v1.0.0).
func TestChangeStage_ATensionDoesNotSwitchTheCamera(t *testing.T) {
	m := changedMatch(t, func(*stage.Stage) {})
	change(m, "camera.tensionlow", []float64{30})
	if m.cam.tensionFollow {
		t.Error("tensionlow alone switches the camera")
	}
	change(m, "camera.ytension.enable", []float64{1})
	if !m.cam.tensionFollow || m.cam.tensionLowRaw != 30 {
		t.Errorf("follows by tension %v, low %v, want true and 30", m.cam.tensionFollow, m.cam.tensionLowRaw)
	}
}

// What the file's version or its autozoom decide is decided once, as it is read (stage.go:1165, 1255-1268 @ v1.0.0).
func TestChangeStage_TheRulesOfTheFileNoLongerHold(t *testing.T) {
	m := changedMatch(t, func(st *stage.Stage) {
		st.MugenVersion = "1.0"
		st.BGdef.AutoZoom, st.BGdef.ZoomIn, st.BGdef.ZoomOut = true, 1, 1
	})
	if m.stageInfo.Numbers["camera.zoomout"] == 1 {
		t.Fatal("autozoom has not changed the zoomout of 1")
	}
	change(m, "camera.zoomout", []float64{1})
	change(m, "scaling.topscale", []float64{.5})
	if got := m.stageInfo.Numbers["camera.zoomout"]; got != 1 {
		t.Errorf("zoomout %v, want the 1 written", got)
	}
	if got := m.stageInfo.Numbers["scaling.topscale"]; got != .5 {
		t.Errorf("topscale %v, want the .5 written", got)
	}
}

func TestChangeStage_AClosedArenaIsClosed(t *testing.T) {
	m := changedMatch(t, func(*stage.Stage) {})
	change(m, "playerinfo.leftbound", []float64{50})
	change(m, "playerinfo.rightbound", []float64{50})
	if m.Bounds.Left != m.Bounds.Right {
		t.Errorf("bounds %v to %v, want them closed", m.Bounds.Left, m.Bounds.Right)
	}
}

func TestChangeStage_AGroundOfZeroIsTheTop(t *testing.T) {
	m := changedMatch(t, func(st *stage.Stage) { st.BGdef.ZOffset, st.BGdef.ResolvedZOffset = 200, 200 })
	before := m.GroundLine(1, 0)
	change(m, "stageinfo.zoffset", []float64{0})
	if got := m.GroundLine(1, 0); before != 200 || got != 0 || m.cam.ground != m.cam.shift {
		t.Errorf("ground from %v to %v, the camera's %v, want 200, 0 and its shift %v", before, got, m.cam.ground, m.cam.shift)
	}
}

// char.go:7460 @ v1.0.0: the start in depth is read as a round starts.
func TestChangeStage_AStartInDepthWaitsForTheNextRound(t *testing.T) {
	m := changedMatch(t, func(st *stage.Stage) {
		st.StageBoundaries.TopBound, st.StageBoundaries.BottomBound = -50, 50
		st.Scaling.DepthToScreen = 1
	})
	before := m.DepthOf(0).Drop
	change(m, "playerinfo.p1startz", []float64{40})
	during := m.DepthOf(0).Drop
	m.startRound()
	if after := m.DepthOf(0).Drop; during != before || after == before {
		t.Errorf("drop %v, then %v, then %v at the next round", before, during, after)
	}
}

// The camera reads topscale when it is reset only, and once every setting of the controller is written
// (bytecode.go:14457-14462 @ v1.0.0).
func TestChangeStage_TheCameraTakesTopscaleWhenItIsReset(t *testing.T) {
	m := changedMatch(t, func(*stage.Stage) {})
	change(m, "scaling.topscale", []float64{.5})
	change(m, "shadow.intensity", []float64{100})
	if m.cam.field != 1 || m.DepthOf(0).Field != 1 {
		t.Errorf("field %v and %v, want 1 before a reset", m.cam.field, m.DepthOf(0).Field)
	}
	m.changeStage([]evaluator.StageChange{{Name: "camera.tension", Values: []float64{60}}, {Name: "scaling.topscale", Values: []float64{.25}}})
	if m.cam.field != .25 || m.DepthOf(0).Field != .25 {
		t.Errorf("field %v and %v, want the .25 of the controller", m.cam.field, m.DepthOf(0).Field)
	}
}
