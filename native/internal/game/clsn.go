package game

import (
	"github.com/openkakutou/character/air"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/hitdetect"
	"github.com/openkakutou/engine/v2/match"
)

// ViewRect is a rectangle in view pixels, Y pointing down.
type ViewRect struct{ X, Y, W, H float64 }

// ClsnShape is a box as it is drawn: Rect turned Angle degrees counter-clockwise around Centre, the fighter's place. An
// angle of 0 leaves Rect as it is.
type ClsnShape struct {
	Rect   ViewRect
	Angle  float64
	Centre [2]float64
}

// ClsnView is the view rectangle of a Clsn box of a fighter whose feet are at
// (x, y), the box written in a space whose ratio to the view's is scale (x, y): a fighter facing left has its boxes mirrored around it, as the
// engine does (Ikemen GO DebugClsn.Add, char.go:198-200). Corners may be
// given in either order.
func ClsnView(b hitdetect.Edges, facing match.Facing, x, y float64, scale [2]float64) ViewRect {
	left, right := scale[0]*min(b.Left, b.Right), scale[0]*max(b.Left, b.Right)
	top, bottom := scale[1]*min(b.Top, b.Bottom), scale[1]*max(b.Top, b.Bottom)
	if facing == match.FacingLeft {
		left, right = -right, -left
	}
	return ViewRect{X: x + left, Y: y + top, W: right - left, H: bottom - top}
}

// ClsnBoxes adds to dst the boxes of group (1 Clsn1, 2 Clsn2) the fighter of ctx is tested with, as they are drawn for a
// fighter whose feet are at (x, y): the boxes of its frame, boxes, with what its OverrideClsn and TransformClsn made of them
// (DebugClsn.Add, cueDebugDraw, v1.0.0, char.go:170-190, 12680-12690).
func ClsnBoxes(dst []ClsnShape, ctx *evaluator.Context, boxes []air.ClsnBox, group int, facing match.Facing, x, y float64) []ClsnShape {
	space := ctx.ClsnSpace()
	scale := [2]float64{space.Anim * space.XScale, space.Anim * space.YScale}
	angle := space.Angle
	if facing == match.FacingLeft {
		angle = -angle
	}
	if ctx.HasClsnOverrides() {
		for _, e := range ctx.ClsnEdges(boxes, group) {
			dst = append(dst, ClsnShape{Rect: ClsnView(e, facing, x, y, scale), Angle: angle, Centre: [2]float64{x, y}})
		}
		return dst
	}
	for _, b := range boxes {
		e := hitdetect.Edges{Left: float64(b.Left), Top: float64(b.Top), Right: float64(b.Right), Bottom: float64(b.Bottom)}
		dst = append(dst, ClsnShape{Rect: ClsnView(e, facing, x, y, scale), Angle: angle, Centre: [2]float64{x, y}})
	}
	return dst
}
