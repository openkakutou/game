package gfx

import "github.com/openkakutou/game/native/internal/touch"

// Touch layout colors: translucent so the game shows through, brighter while a
// finger holds the control.
var (
	touchIdle    = Color{1, 1, 1, 0.25}
	touchPressed = Color{1, 1, 1, 0.6}
	touchLabel   = Color{1, 1, 1, 0.9}
)

// DrawTouch draws the touch layout over everything, in window pixels, when it
// is shown. Call it after the frame's other drawing.
func (w *Window) DrawTouch(fingers *touch.Pad) {
	// The size is kept up to date while hidden too: the first finger is placed
	// by it.
	fingers.Resize(float32(w.W), float32(w.H))
	if !fingers.Visible() {
		return
	}
	w.BeginPixels()
	w.touchShapes = fingers.Shapes(w.touchShapes)
	for _, s := range w.touchShapes {
		color := touchIdle
		if s.Pressed {
			color = touchPressed
		}
		w.RoundRect(s.X-s.R, s.Y-s.R, 2*s.R, 2*s.R, s.R, color)
		if s.Label == "" {
			continue
		}
		columns := float32(TextWidth(s.Label) - 1)
		scale := min(s.R/10, 1.6*s.R/columns)
		textWidth := columns * scale
		w.Text(s.X-textWidth/2, s.Y-3.5*scale, scale, touchLabel, s.Label)
	}
	w.EndPixels()
}
