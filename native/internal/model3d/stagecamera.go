package model3d

import (
	"math"
)

// StageView is what a stage definition gives the camera of its 3D model: the
// [StageInfo] localcoord, the [Camera] keys and the [Model] offset and scale.
type StageView struct {
	LocalW, LocalH float32
	// FOV is the vertical field of view in radians.
	FOV       float32
	Near, Far float32
	YShift    float32
	// ZOffset is the stage's ground line in localcoord pixels, as the stage
	// library resolves it (BGdef.ResolvedZOffset), not worked out again.
	ZOffset          float32
	OverdrawLow      float32
	CutHigh          float32
	CutLow           *float32 // nil: derived from the ground line
	ZoomAnchorBottom bool
	Offset           [3]float32
	Scale            [3]float32
}

// StageCamera is the game's camera state for one frame.
type StageCamera struct {
	// X and Y are the camera position in the 320x240 game coordinates (the
	// match's CameraX and the camera height before the zoom scales it).
	X, Y float32
	Zoom float32
	// Shake is the vertical shake offset, in the 240-pixel view.
	Shake float32
}

const (
	gameWidth  = 320.0
	gameHeight = 240.0
)

// Matrix returns the column-major matrix that takes a model vertex (the model's
// own coordinates, after its node matrices) to clip space of the 320x240 view:
// view px = 160 + 160 * ndc.x, 120 - 120 * ndc.y after the divide by w. The
// formulas are those of Ikemen GO's model.go:2350-2404 as written in item 135;
// they are computed in float64 and rounded once.
func (v StageView) Matrix(cam StageCamera) [16]float32 {
	w, h := float64(v.LocalW), float64(v.LocalH)
	l := gameWidth / w
	zoom := float64(cam.Zoom)
	tan := math.Tan(float64(v.FOV) / 2)
	posMul := tan * -float64(v.Offset[2]) / (h / 2)
	zoffset := float64(v.ZOffset)
	aspect := v.aspectCorrection(h, l, zoffset)
	anchor := 0.0
	if v.ZoomAnchorBottom {
		z := zoffset * l
		anchor = z - (gameHeight + aspect - (gameHeight-z+aspect)*zoom)
	}
	sc := h * l / gameHeight
	cx, cy := float64(cam.X)/l, float64(cam.Y)/l
	syo := -(zoffset - h/2) * (1 - zoom) / zoom
	t := (anchor+float64(cam.Shake))/gameHeight*2 - (zoffset-h/2)*(1-sc)/h*2 + (zoffset/h-(zoffset*l-aspect)/gameHeight)*2
	ox := -cx*posMul + float64(v.Offset[0])/zoom
	oy := (cy/zoom+syo)*posMul + float64(v.Offset[1])
	oz := float64(v.Offset[2]) / zoom
	near, far := float64(v.Near), float64(v.Far)
	c := 1 / tan
	// clip = T * S * Shift * Persp * Translate(o) * Scale(s), as the prototype.
	// Rows of the projection: x = c*3/4*sc * X, y = sc*(c*Y + yshift*zoom*(-Z)) + t*(-Z), z, w = -Z.
	sx, sy, sz := float64(v.Scale[0]), float64(v.Scale[1]), float64(v.Scale[2])
	// view = Translate(o) * Scale(s): X = sx*x + ox, Y = sy*y + oy, Z = sz*z + oz.
	// persp: px = c*3/4*X, py = c*Y, pz = (n+f)/(n-f)*Z + 2fn/(n-f), pw = -Z.
	// Then Shift adds yshift*zoom*pw to py, S scales x and y by sc, T adds t*pw to y.
	yshift := float64(v.YShift) * zoom
	var m [16]float64
	// column for x, y, z, translation
	scales := [3]float64{sx, sy, sz}
	for col := 0; col < 3; col++ {
		s := scales[col]
		var px, py, pz, pw float64
		switch col {
		case 0:
			px = c * 0.75 * s
		case 1:
			py = c * s
		case 2:
			pz = (near + far) / (near - far) * s
			pw = -s
		}
		m[4*col+0] = sc * px
		m[4*col+1] = sc*(py+yshift*pw) + t*pw
		m[4*col+2] = pz
		m[4*col+3] = pw
	}
	px := c * 0.75 * ox
	py := c * oy
	pz := (near+far)/(near-far)*oz + 2*far*near/(near-far)
	pw := -oz
	m[12] = sc * px
	m[13] = sc*(py+yshift*pw) + t*pw
	m[14] = pz
	m[15] = pw
	var out [16]float32
	for i := range m {
		out[i] = float32(m[i])
	}
	return out
}

// aspectCorrection is the vertical correction the camera applies when the
// stage's localcoord is not 4:3 (stage.go:1500-1530).
func (v StageView) aspectCorrection(h, l, zoffset float64) float64 {
	diff := h*l - gameHeight
	cutLow := math.Trunc((h - zoffset) - h*0.05)
	if v.CutLow != nil {
		cutLow = float64(*v.CutLow)
	}
	cutHigh := float64(v.CutHigh)
	if diff < 0 {
		return math.Min(0, diff+math.Min(-diff/2, float64(v.OverdrawLow)*l))
	}
	if diff == 0 {
		return 0
	}
	if cutHigh+cutLow <= 0 {
		return math.Ceil(h*l) - gameHeight
	}
	gap := math.Ceil(h*l) - gameHeight
	part := math.Ceil(cutHigh*l) * gap / (math.Ceil(cutHigh*l) + math.Ceil(cutLow*l))
	if gap-part <= cutLow {
		return part
	}
	return gap - math.Ceil(cutLow*l)
}
