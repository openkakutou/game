package game

import (
	"github.com/openkakutou/character/air"
	"github.com/openkakutou/engine/v2/match"
)

// ViewRect is a rectangle in view pixels, Y pointing down.
type ViewRect struct{ X, Y, W, H float64 }

// ClsnView is the view rectangle of a Clsn box of a fighter whose feet are at
// (x, y): a fighter facing left has its boxes mirrored around it, as the
// engine does (Ikemen GO DebugClsn.Add, char.go:198-200). Corners may be
// given in either order.
func ClsnView(b air.ClsnBox, facing match.Facing, x, y float64) ViewRect {
	left, right := float64(min(b.Left, b.Right)), float64(max(b.Left, b.Right))
	top, bottom := float64(min(b.Top, b.Bottom)), float64(max(b.Top, b.Bottom))
	if facing == match.FacingLeft {
		left, right = -right, -left
	}
	return ViewRect{X: x + left, Y: y + top, W: right - left, H: bottom - top}
}
