package gfx

import (
	"time"

	"github.com/openkakutou/game/native/internal/game"
	"github.com/openkakutou/game/native/internal/ui"
)

// nowMs is the renderer's clock for the screens, in milliseconds since it was
// built, or Clock's when set.
func (r *Renderer) nowMs() int {
	if r.Clock != nil {
		return r.Clock()
	}
	return int(time.Since(r.start).Milliseconds())
}

// drawPack draws a screenpack screen over the whole window, in pixels.
func (r *Renderer) drawPack(f *game.Flow) {
	current := r.viewFor(f)
	r.layout, r.painter = current.layout, current.painter
	width, height := r.win.BeginPixels()
	r.screens.Fill(&r.list, r.layout, f, ui.View{W: width, H: height}, r.portraits, r.nowMs())
	r.painter.draw(&r.list)
	r.win.EndPixels()
}
