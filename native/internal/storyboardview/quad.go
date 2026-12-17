package storyboardview

import (
	"math"

	"github.com/openkakutou/game/native/internal/game"
)

// spriteQuad is where the four corners of a layer's sprite image go on the
// view when the layer turns or shears it, as Ikemen GO's sprite render does
// (Anim.Draw anim.go:2594-2617, Animation.Draw anim.go:1056-1196, renderSpriteQuad
// render.go:781-877 @ 54d4148a), in the order of Op.Quad. It is false when a
// corner is behind the eye of a perspective: the sprite is not drawn.
//
// shortcut: the quad is drawn with the texture interpolated affinely between
// its corners, where Ikemen GO's GL interpolates with perspective, so a strong
// xangle or yangle bends the image differently; upgrade by drawing the quad
// as triangles with a perspective-correct texture coordinate.
func (v *View) spriteQuad(layer *game.StoryboardLayer, box spriteBox, mirror game.Mirror) (quad [8]float32, ok bool) {
	xs := math.Abs(float64(layer.Scale[0]))
	if mirror.H {
		xs = -xs
	}
	ys := float64(layer.Scale[1])
	if mirror.V {
		ys = -ys
	}
	// The shear is rxadd, the opposite of the layer's xshear (anim.go:2599),
	// and keeps the axis row where it is: the sprite moves by what the shear
	// gives the axis row (anim.go:2597-2601).
	rxadd := -float64(layer.XShear)
	px := float64(layer.X) - rxadd*float64(box.axisY)*float64(layer.Scale[1])
	py := float64(layer.Y)
	turned := layer.Angle != 0 || layer.XAngle != 0 || layer.YAngle != 0
	corners := [4][2]float64{{0, 0}, {float64(box.width), 0}, {float64(box.width), float64(box.height)}, {0, float64(box.height)}}
	for i, c := range corners {
		// The corner from the axis: x to the right, y down.
		x, y := xs*(c[0]-float64(box.axisX)), ys*(c[1]-float64(box.axisY))
		var cx, cy float64
		if turned {
			cx, cy, ok = v.turnedCorner(layer, ys*float64(box.height), x, y, px, py)
		} else {
			// Not turned, the shear moves the bottom edge only (render.go:856-859).
			cx, cy, ok = px+x+rxadd*ys*c[1], py+y, true
		}
		if !ok {
			return quad, false
		}
		quad[2*i], quad[2*i+1] = float32(cx), float32(cy)
	}
	return quad, true
}

// turnedCorner is the view position of the corner at x, y (down) from the
// pivot px, py of a sprite turned by the layer's angles, sheared and in the
// layer's projection. height is the sprite's height at its scale, signed.
func (v *View) turnedCorner(layer *game.StoryboardLayer, height, x, y, px, py float64) (cx, cy float64, ok bool) {
	// Rotation about the pivot, in a space with y up: Rx(-xangle) Ry(yangle)
	// Rz(angle) applied to (x, -y) (applyRotation, render.go:408-411), with
	// mathgl v1.0.0 Rotate3DX, Rotate3DY and Rotate3DZ (transform.go:24-55),
	// the standard right-handed matrices.
	rx, ry, rz := x, -y, 0.0
	rx, ry = rotate(rx, ry, float64(layer.Angle))
	rz, rx = rotate(rz, rx, float64(layer.YAngle))
	ry, rz = rotate(ry, rz, float64(-layer.XAngle))
	// The shear after the rotation (applyShear, render.go:474-486).
	rxadd := -float64(layer.XShear)
	rx += rxadd * (height + ry)

	w, h := float64(v.width), float64(v.height)
	focal := float64(layer.FocalLength)
	switch layer.Projection {
	case 1:
		// applyProjection mode 1 (render.go:454-460): the product of its
		// matrices with mathgl's Frustum (project.go:34-39) and Translate3D
		// (transform.go:73-75), worked out for a point at z = rz: the eye at
		// the view's center, the pivot where it is.
		depth := focal - rz
		if depth <= 0 {
			return 0, 0, false
		}
		ex, ey := px+rx-w/2, -py+ry+h/2
		return w/2 + focal*ex/depth, h/2 - focal*ey/depth, true
	case 2:
		// applyProjection mode 2 (render.go:462-468), worked out the same way:
		// the eye at the pivot, the frame's own offset kept out of the
		// projection.
		depth := focal - rz
		if depth <= 0 {
			return 0, 0, false
		}
		fx, fy := float64(layer.Frame[0]), float64(layer.Frame[1])
		return px - fx + focal*(rx+fx)/depth, py - fy - focal*(ry-fy)/depth, true
	}
	// Orthographic, and any other number: the rotation alone.
	return px + rx, py - ry, true
}

// rotate turns the point a, b by deg degrees counter-clockwise from the a axis
// to the b axis.
func rotate(a, b, deg float64) (float64, float64) {
	sin, cos := math.Sincos(deg * math.Pi / 180)
	return a*cos - b*sin, a*sin + b*cos
}

// glyphQuad is where the four corners of a TrueType glyph's image go when its
// text is turned or sheared, in the order of Op.Quad, as Ikemen GO's
// transformTextQuad does (render.go:489-575 @ 54d4148a). A turned glyph
// turns about the start of its line, as a sprite does about its axis; a
// sheared one only has its bottom edge moved by the opposite of the shear
// times the glyph's height. It is false when a corner is behind the eye of a
// perspective: the glyph is not drawn.
//
// shortcut: the glyph is drawn with its texture interpolated affinely between
// the corners, as spriteQuad's are; upgrade with it.
func (v *View) glyphQuad(text *game.StoryboardText, g game.StoryboardGlyph) (quad [8]float32, ok bool) {
	x, y, w, h := float64(g.X), float64(g.Y), float64(g.W), float64(g.H)
	corners := [4][2]float64{{x, y}, {x + w, y}, {x + w, y + h}, {x, y + h}}
	turned := text.Angle != 0 || text.XAngle != 0 || text.YAngle != 0
	// The eye, the focal length and the shear are those of a layer that is
	// turned the same way.
	layer := &game.StoryboardLayer{
		Angle: text.Angle, XAngle: text.XAngle, YAngle: text.YAngle, XShear: text.XShear,
		FocalLength: text.FocalLength, Projection: text.Projection,
	}
	rxadd := -float64(text.XShear)
	for i, c := range corners {
		cx, cy := c[0], c[1]
		switch {
		case turned:
			cx, cy, ok = v.turnedCorner(layer, h, c[0]-float64(g.Pivot[0]), c[1]-float64(g.Pivot[1]), float64(g.Pivot[0]), float64(g.Pivot[1]))
			if !ok {
				return quad, false
			}
		case i >= 2:
			// Not turned, the shear moves the bottom edge only (render.go:566-570).
			cx += rxadd * h
		}
		quad[2*i], quad[2*i+1] = float32(cx), float32(cy)
	}
	return quad, true
}
