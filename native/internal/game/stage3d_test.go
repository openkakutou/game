package game

import (
	"math"
	"testing"
	"testing/fstest"

	"github.com/openkakutou/stage"
)

func TestStageView3DTakesTheStageLibrarysResolvedGroundLine(t *testing.T) {
	var st stage.Stage
	st.BGdef.LocalCoordWidth, st.BGdef.LocalCoordHeight = 640, 480
	st.BGdef.FOV, st.BGdef.Near, st.BGdef.Far, st.BGdef.YShift = 60, 0.5, 900, -0.25
	st.BGdef.ZOffset, st.BGdef.ResolvedZOffset = 100, 641
	st.BGdef.OverdrawLow, st.BGdef.CutHigh = 12, 7
	st.Model.OffsetX, st.Model.OffsetY, st.Model.OffsetZ = 1, -2, -3
	st.Model.ScaleX, st.Model.ScaleY, st.Model.ScaleZ = 0.5, 0.25, 0.125
	view := StageView3D(&st)
	if view.ZOffset != 641 {
		t.Errorf("ZOffset = %v, want the resolved 641, not the written 100", view.ZOffset)
	}
	if math.Abs(float64(view.FOV)-math.Pi/3) > 1e-6 {
		t.Errorf("FOV = %v, want pi/3 (60 degrees)", view.FOV)
	}
	if view.LocalW != 640 || view.LocalH != 480 || view.Near != 0.5 || view.Far != 900 || view.YShift != -0.25 {
		t.Errorf("view = %+v", view)
	}
	if view.OverdrawLow != 12 || view.CutHigh != 7 || view.CutLow != nil {
		t.Errorf("overdraw %v cuthigh %v cutlow %v, want 12, 7, none", view.OverdrawLow, view.CutHigh, view.CutLow)
	}
	if view.Offset != [3]float32{1, -2, -3} || view.Scale != [3]float32{0.5, 0.25, 0.125} {
		t.Errorf("offset %v scale %v", view.Offset, view.Scale)
	}
	low := 30
	st.BGdef.CutLow = &low
	if got := StageView3D(&st).CutLow; got == nil || *got != 30 {
		t.Errorf("CutLow = %v, want 30", got)
	}
}

func TestStageModelPathLooksBesideTheDefThenFromTheRoot(t *testing.T) {
	fsys := fstest.MapFS{
		"stages/hall/hall.def": {},
		"stages/hall/hall.glb": {},
		"stages/other.glb":     {},
	}
	var st stage.Stage
	st.BGdef.ModelFile = "hall.glb"
	if got := StageModelPath(fsys, "stages/hall/hall.def", &st); got != "stages/hall/hall.glb" {
		t.Errorf("beside the def: %q", got)
	}
	st.BGdef.ModelFile = "stages/other.glb"
	if got := StageModelPath(fsys, "stages/hall/hall.def", &st); got != "stages/other.glb" {
		t.Errorf("from the root: %q", got)
	}
	st.BGdef.ModelFile = ""
	if got := StageModelPath(fsys, "stages/hall/hall.def", &st); got != "" {
		t.Errorf("no model: %q", got)
	}
	st.BGdef.ModelFile = "../../secret.glb"
	if got := StageModelPath(fsys, "stages/hall/hall.def", &st); got != "" {
		t.Errorf("an escaping path: %q", got)
	}
}
