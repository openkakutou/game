package gfx

import (
	"github.com/openkakutou/engine/v2/match"
	"github.com/openkakutou/game/native/internal/game"
)

var (
	clsn1Color = Rgb(255, 0, 0) // attack boxes, as Ikemen GO's debug display (system.go:3875)
	clsn2Color = Rgb(0, 0, 255) // vulnerable boxes (system.go:3881)
)

// clsnLine is the thickness of a box's outline, in view pixels.
const clsnLine = 1

// drawClsn outlines the Clsn1 and Clsn2 boxes of the frame every fighter on
// the field shows, at the place its body is drawn.
func (r *Renderer) drawClsn(m *game.Match, groundY, camX float32) {
	for i := range match.MaxPlayers {
		if !m.OnField(i) {
			continue
		}
		fr, ok := m.AnimFrame(m.Anim[i])
		if !ok {
			continue
		}
		facing := m.FighterState(i).Facing
		x, y := fighterAt(m, i, groundY, camX)
		// Boxes are written in the space of the animation's character and
		// scaled by its size.xscale and size.yscale (ClsnScale).
		ratio, xscale, yscale := m.FighterContext(i).ClsnScale()
		scale := [2]float64{ratio * xscale, ratio * yscale}
		for _, b := range fr.Clsn2 {
			r.outline(game.ClsnView(b, facing, float64(x), float64(y), scale), clsn2Color)
		}
		for _, b := range fr.Clsn1 {
			r.outline(game.ClsnView(b, facing, float64(x), float64(y), scale), clsn1Color)
		}
	}
}

// outline draws the border of rect, inside it.
func (r *Renderer) outline(rect game.ViewRect, c Color) {
	x, y, wd, ht := float32(rect.X), float32(rect.Y), float32(rect.W), float32(rect.H)
	r.win.Rect(x, y, wd, clsnLine, c)
	r.win.Rect(x, y+ht-clsnLine, wd, clsnLine, c)
	r.win.Rect(x, y+clsnLine, clsnLine, ht-2*clsnLine, c)
	r.win.Rect(x+wd-clsnLine, y+clsnLine, clsnLine, ht-2*clsnLine, c)
}
