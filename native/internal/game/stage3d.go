package game

import (
	"io/fs"
	"math"

	"github.com/openkakutou/game/native/internal/model3d"
	"github.com/openkakutou/stage"
)

// StageModelPath is the name in fsys of the stage's 3D model: beside its .def
// first, then from the content root, like the sprite sheet. It is "" when the
// stage names none or the reference is rejected.
func StageModelPath(fsys fs.FS, defPath string, st *stage.Stage) string {
	if st.BGdef.ModelFile == "" {
		return ""
	}
	return joinResolved(fsys, stageBases(defPath), st.BGdef.ModelFile)
}

// StageView3D is what the stage's definition gives the camera of its model
// (see model3d.StageView). The ground line is the stage library's resolved
// zoffset, which Ikemen GO works out from the model's place.
func StageView3D(st *stage.Stage) model3d.StageView {
	b := st.BGdef
	view := model3d.StageView{
		LocalW:           float32(b.LocalCoordWidth),
		LocalH:           float32(b.LocalCoordHeight),
		FOV:              float32(b.FOV * math.Pi / 180),
		Near:             float32(b.Near),
		Far:              float32(b.Far),
		YShift:           float32(b.YShift),
		ZOffset:          float32(b.ResolvedZOffset),
		OverdrawLow:      float32(b.OverdrawLow),
		CutHigh:          float32(b.CutHigh),
		ZoomAnchorBottom: stage.ResolveCameraZoom(b).AnchorBottom,
		Offset:           [3]float32{float32(st.Model.OffsetX), float32(st.Model.OffsetY), float32(st.Model.OffsetZ)},
		Scale:            [3]float32{float32(st.Model.ScaleX), float32(st.Model.ScaleY), float32(st.Model.ScaleZ)},
	}
	if b.CutLow != nil {
		cutLow := float32(*b.CutLow)
		view.CutLow = &cutLow
	}
	return view
}
