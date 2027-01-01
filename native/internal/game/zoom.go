package game

import (
	"math"

	"github.com/openkakutou/engine/v2/evaluator"
)

// zoomEpsilon is how near its target the effect counts as arrived.
const zoomEpsilon = 0.001

// Zoom is the effect of the Zoom controller (ZoomEffect, Ikemen GO v1.0.0, system.go:6758-6882): for
// Time ticks the match is drawn at Scale, its camera moved by Pos, then it comes back. Only the picture
// changes: the fighters, their screen edges and their triggers but ZoomVar keep the match's own camera.
type Zoom struct {
	Time            int
	Lag, EndLag     float64
	Pos             [2]float64
	Scale           float64
	pos             [2]float64
	scale           float64
	active          bool
	freeOfView      bool
	freeOfTheBounds bool
}

// Start begins the effect a Zoom event asks for: pos (0, 0), scale (1), lag and endlag (0), time (1). It
// goes on from where the one before it is, and keeps its camerabound and stagebound when not written.
func (z *Zoom) Start(e evaluator.ControllerEvent) {
	v := func(name string, i int, def float64) float64 {
		if vs := e.Param(name).Values; i < len(vs) {
			return vs[i]
		}
		return def
	}
	if !z.active {
		z.scale = 1
	}
	z.Pos = [2]float64{v("pos", 0, 0), v("pos", 1, 0)}
	z.Scale, z.Lag, z.EndLag = v("scale", 0, 1), v("lag", 0, 0), v("endlag", 0, 0)
	z.Time = int(v("time", 0, 1))
	if vs := e.Param("camerabound").Values; len(vs) > 0 {
		z.freeOfView = vs[0] == 0
	}
	if vs := e.Param("stagebound").Values; len(vs) > 0 {
		z.freeOfTheBounds = vs[0] == 0
	}
	z.active = true
}

// state is what ZoomVar reads of the effect, which a Zoom controller changes at once.
func (z *Zoom) state() *evaluator.ZoomState {
	if !z.active {
		return &evaluator.ZoomState{Scale: 1}
	}
	return &evaluator.ZoomState{Scale: z.scale, Lag: z.Lag, Pos: z.pos, Time: z.Time}
}

// Step moves the effect a tick toward its target, or back once its time is over (ZoomEffect.update).
func (z *Zoom) Step() {
	if !z.active {
		return
	}
	pos, scale, lag := z.Pos, z.Scale, z.Lag
	if z.Time <= 0 {
		pos, scale, lag = [2]float64{}, 1, z.EndLag
	}
	if z.Time > 0 {
		z.Time--
	}
	for i := range z.pos {
		z.pos[i] = nearer(z.pos[i], pos[i], lag)
	}
	z.scale = nearer(z.scale, scale, lag)
	if z.Time <= 0 && math.Abs(z.pos[0]) < zoomEpsilon && math.Abs(z.pos[1]) < zoomEpsilon && math.Abs(z.scale-1) < zoomEpsilon {
		*z = Zoom{}
	}
}

// nearer is value after a tick toward target: at once with no lag, never with one of 1.
func nearer(value, target, lag float64) float64 {
	if lag == 0 {
		return target
	}
	if lag >= 1 {
		return value
	}
	if math.Abs(value-target) < zoomEpsilon {
		return target
	}
	return value + (target-value)*(1-lag)
}

// within is Ikemen GO's Clamp (common.go:86), whose limits may be crossed: a view wider than the stage.
func within(value, low, high float64) float64 {
	if value < low {
		return low
	}
	return min(value, high)
}

// drawn is camera s as the effect has it drawn on the stage of c (ZoomEffect.apply).
func (z *Zoom) drawn(c StageCamera, state CameraState) CameraView {
	s := CameraView{X: float64(state.X), Y: float64(state.Y), Scale: float64(c.zoom(state))}
	if !z.active {
		return s
	}
	half := float64(c.halfWidth)
	x := s.X + z.pos[0]/s.Scale
	scale := z.scale * s.Scale
	if !z.freeOfView && !z.freeOfTheBounds {
		room := half/s.Scale - half/scale
		x = within(x, s.X-room, s.X+room)
	}
	s.Y += z.pos[1] / s.Scale
	s.Scale = scale / c.field
	if !z.freeOfTheBounds {
		s.Scale = max(float64(c.minScale), s.Scale)
		x = c.boundX(s.Scale, x)
	}
	s.X = x
	return s
}
