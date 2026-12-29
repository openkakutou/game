package game

import (
	"testing"

	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/stage"
)

func zoomEvent(params ...evaluator.EventParam) evaluator.ControllerEvent {
	return evaluator.ControllerEvent{Type: "Zoom", Params: params}
}

// zoomCamera is the camera of a stage the camera moves 100 units each way on.
func zoomCamera() StageCamera {
	st := &stage.Stage{}
	st.CameraBounds.Left, st.CameraBounds.Right = -100, 100
	return NewStageCamera(st, 50, 1, 320)
}

func nearly(a, b float64) bool { return a-b < 1e-9 && b-a < 1e-9 }

// ZoomEffect.update (v1.0.0, system.go:6785): with no lag the zoom is there at once, and gone at once.
func TestZoom_WithoutLagLastsItsTime(t *testing.T) {
	var z Zoom
	z.Start(zoomEvent(val("scale", 2), val("time", 2)))
	at := CameraState{Scale: 1}
	var got []float64
	for range 4 {
		z.Step()
		got = append(got, z.drawn(zoomCamera(), at).Scale)
	}
	for i, want := range []float64{2, 2, 1, 1} {
		if !nearly(got[i], want) {
			t.Fatalf("scales %v, want 2, 2, 1, 1", got)
		}
	}
}

func TestZoom_LagNearsItsTargetByAShareEachTick(t *testing.T) {
	var z Zoom
	z.Start(zoomEvent(val("scale", 2), val("lag", 0.75), val("time", 10), val("stagebound", 0)))
	z.Step()
	z.Step()
	if got := z.drawn(zoomCamera(), CameraState{Scale: 1}).Scale; !nearly(got, 1.4375) {
		t.Errorf("scale %v, want 1.4375", got)
	}
}

// A second Zoom goes on from where the first one is.
func TestZoom_ASecondOneGoesOnFromTheFirst(t *testing.T) {
	var z Zoom
	z.Start(zoomEvent(val("scale", 2), val("time", 5)))
	z.Step()
	z.Start(zoomEvent(val("scale", 1), val("lag", 0.5), val("time", 5)))
	z.Step()
	if got := z.drawn(zoomCamera(), CameraState{Scale: 1}).Scale; !nearly(got, 1.5) {
		t.Errorf("scale %v, want 1.5", got)
	}
}

// ZoomEffect.apply (v1.0.0, system.go:6845): the picture stays within what the camera shows, then within
// the stage, unless told otherwise.
func TestZoom_KeepsThePictureInBounds(t *testing.T) {
	cases := map[string]struct {
		params []evaluator.EventParam
		wantX  float64
	}{
		"within the camera's view": {nil, 170},
		"within the stage":         {[]evaluator.EventParam{val("camerabound", 0)}, 180},
		"free":                     {[]evaluator.EventParam{val("stagebound", 0)}, 590},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			var z Zoom
			z.Start(zoomEvent(append(c.params, val("scale", 2), evaluator.EventParam{Name: "pos", Values: []float64{500, -30}})...))
			z.Step()
			got := z.drawn(zoomCamera(), CameraState{X: 90, Y: -5, Scale: 1})
			if !nearly(got.X, c.wantX) || !nearly(got.Y, -35) {
				t.Errorf("camera at %v, %v, want %v, -35", got.X, got.Y, c.wantX)
			}
		})
	}
}

// A stage that does not zoom out is never drawn from farther, unless the effect is free of the stage.
func TestZoom_OutStopsAtTheStage(t *testing.T) {
	var z Zoom
	z.Start(zoomEvent(val("scale", 0.5)))
	z.Step()
	if got := z.drawn(zoomCamera(), CameraState{Scale: 1}).Scale; got != 1 {
		t.Errorf("scale %v, want 1", got)
	}
}

// runIntroSkip clears what the controllers do to the screen (resetGblEffect, v1.0.0, system.go:2722). The button
// closes the shutter, and the skip comes 15 ticks later.
func TestMatch_SkippingTheIntrosEndsTheScreenEffects(t *testing.T) {
	p1, p2 := kfmPair(t)
	m, err := NewMatch(p1, p2, wideStage(), Setup{Rounds: 3, TimeLimitSeconds: 99, Seed: 1})
	if err != nil {
		t.Fatal(err)
	}
	long := []evaluator.EventParam{val("time", 500), val("scale", 2)}
	for tick := 1; tick <= 200; tick++ {
		m.startEvents(0, []evaluator.ControllerEvent{zoomEvent(long...), shakeEvent(val("time", 500))})
		var in [2]input.TickInput
		if tick == 40 {
			in[0] = tapA(0)
		}
		if err := m.Step(in); err != nil {
			t.Fatal(err)
		}
		camera := CameraState{Scale: 1}
		zoomed := m.Zoom.drawn(zoomCamera(), camera) != camera
		if skipped := m.introsSkipped(); skipped {
			if zoomed || m.Shake.Time != 0 {
				t.Errorf("tick %d, the skip: zoomed %v, shake of %d ticks; want neither", tick, zoomed, m.Shake.Time)
			}
			return
		}
		if !zoomed {
			t.Fatalf("tick %d: no zoom before the skip", tick)
		}
	}
	t.Fatal("the intros were not skipped")
}
