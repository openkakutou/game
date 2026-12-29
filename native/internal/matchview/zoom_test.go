package matchview

import (
	"testing"

	"github.com/openkakutou/engine/v2/evaluator"
)

// Only the picture is seen from nearer (System.draw, v1.0.0, system.go:930): the fighters twice as large, the camera and
// the edges the fighters stand within as they were.
func TestCompose_AZoomEnlargesThePictureAndLeavesTheCamera(t *testing.T) {
	v, f, _ := kfmFlow(t, 5)
	x0, y0, x1, y1 := spriteSpan(t, v, f)
	screen, camera := f.Match.Screen(), f.Match.CameraX()
	f.Match.Zoom.Start(evaluator.ControllerEvent{Type: "Zoom", Params: []evaluator.EventParam{{Name: "scale", Values: []float64{2}}}})
	f.Match.Zoom.Step()
	nearX0, nearY0, nearX1, nearY1 := spriteSpan(t, v, f)
	if !near(nearX1-nearX0, 2*(x1-x0)) || !near(nearY1-nearY0, 2*(y1-y0)) {
		t.Errorf("fighter of %v by %v, want twice %v by %v", nearX1-nearX0, nearY1-nearY0, x1-x0, y1-y0)
	}
	if f.Match.Screen() != screen || f.Match.CameraX() != camera {
		t.Errorf("screen %v and camera %v, want %v and %v as before", f.Match.Screen(), f.Match.CameraX(), screen, camera)
	}
}
