package matchview

import (
	"math"

	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/match"
	"github.com/openkakutou/game/native/internal/game"
)

// The colours of what the match draws that is not a sprite.
var (
	skyColour     = rgb(50, 70, 110)
	floorColour   = rgb(70, 60, 50)
	placeholderP1 = rgb(70, 130, 230)
	placeholderP2 = rgb(220, 60, 60)
	clsn1Colour   = rgb(255, 0, 0) // attack boxes, as Ikemen GO's debug display (system.go:3875)
	clsn2Colour   = rgb(0, 0, 255) // vulnerable boxes (system.go:3881)
)

// rgb is an opaque colour of three bytes.
func rgb(r, g, b uint8) [4]float32 {
	return [4]float32{float32(r) / 255, float32(g) / 255, float32(b) / 255, 1}
}

// projection is what a corner goes through between the match's space and the
// view: the stage's depth, the camera's zoom about a point, then the screen
// shake down. Applied here once, so no painter keeps a zoom or a shift of its
// own.
type projection struct {
	depth standing
	// zoom is the scale about zoomX, zoomY; 0 for none.
	zoom, zoomX, zoomY float32
	shiftY             float32
}

// standing is a thing drawn at its depth of the stage: where its feet and the
// fighters' ground are on the view. The zero value changes nothing.
type standing struct {
	on     bool
	depth  game.StageDepth
	feet   [2]float64
	ground float64
}

func (s standing) corner(x, y float32) (float32, float32) {
	if !s.on {
		return x, y
	}
	px, py := s.depth.Place(float64(x), float64(y), s.feet, s.ground)
	return float32(px), float32(py)
}

// zoomAbout scales what follows by scale about x, y; a scale of 1 is no zoom.
func (p *projection) zoomAbout(scale, x, y float32) {
	if scale == 1 {
		p.zoom = 0
		return
	}
	p.zoom, p.zoomX, p.zoomY = scale, x, y
}

// quad is the corners of c as the view shows them.
func (p projection) quad(c [4][2]float32) [4][2]float32 {
	for i, corner := range c {
		x, y := p.depth.corner(corner[0], corner[1])
		if p.zoom != 0 {
			x = p.zoomX + (x-p.zoomX)*p.zoom
			y = p.zoomY + (y-p.zoomY)*p.zoom
		}
		c[i] = [2]float32{x, y + p.shiftY}
	}
	return c
}

// stand puts what is drawn next at depth, feetX and feetY being where the
// thing's own anchor is on the view. The caller clears v.proj.depth once it is
// drawn.
func (v *View) stand(depth game.StageDepth, feetX, feetY float32) {
	if depth.Plain() {
		return
	}
	v.proj.depth = standing{on: true, depth: depth, feet: [2]float64{float64(feetX), float64(feetY)}, ground: float64(v.groundY)}
}

// box is the corners of the axis-aligned rectangle x0, y0 to x1, y1: top
// left, top right, bottom right, bottom left.
func box(x0, y0, x1, y1 float32) [4][2]float32 {
	return [4][2]float32{{x0, y0}, {x1, y0}, {x1, y1}, {x0, y1}}
}

// turned is corners turned deg degrees counter-clockwise on screen around px,
// py (y points down).
func turned(corners [4][2]float32, px, py, deg float32) [4][2]float32 {
	sin, cos := math.Sincos(float64(-deg) * math.Pi / 180)
	s, c := float32(sin), float32(cos)
	for i, p := range corners {
		dx, dy := p[0]-px, p[1]-py
		corners[i] = [2]float32{px + dx*c - dy*s, py + dx*s + dy*c}
	}
	return corners
}

// placedQuad is the corners of a sprite placed p about the anchor x, y, turned about its axis.
func placedQuad(p game.Placement, x, y float32) [4][2]float32 {
	quad := box(x+p.X, y+p.Y, x+p.X+p.W, y+p.Y+p.H)
	if p.Angle != 0 {
		quad = turned(quad, x+p.PivotX, y+p.PivotY, p.Angle)
	}
	return quad
}

// placed is where an animation is drawn: a world position, a facing and a
// scale.
type placed struct {
	pos    match.Position
	facing match.Facing
	scale  [2]float64
	// trans and alpha are an explod's trans type ("" for the frame's own
	// blend) and alpha.
	trans string
	alpha [2]int
	// angle is the counter-clockwise turn in degrees (an AngleDraw).
	angle float64
	// tint is the palette effect it is drawn with, remaps the palette remaps
	// that choose the palette of its sheet it is drawn with; both zero for none.
	tint   game.Tint
	remaps evaluator.PalRemaps
	// offsetFix is what the frames' AIR offsets are multiplied by when the
	// animation is another character's (game.AnimOffsetFix); the zero value is 1.
	offsetFix [2]float64
}

// fix is offsetFix, 1 by 1 when it is not set.
func (p placed) fix() [2]float64 {
	if p.offsetFix == ([2]float64{}) {
		return [2]float64{1, 1}
	}
	return p.offsetFix
}

// angleDrawn is how a fighter or helper context is drawn at pos, in the common
// space: at its size (game.DrawScale), its
// AngleDraw's scale and angle on top while it runs one (negated facing left,
// char.go:13533-13540).
func angleDrawn(pos match.Position, facing match.Facing, c *evaluator.Context) placed {
	scale, angle := game.AngleDrawn(c, facing)
	at := unscaled(pos, facing, scale)
	at.angle = angle
	return at
}

// unscaled is a placement at pos (in the common space) and facing, drawn at
// size.
func unscaled(pos match.Position, facing match.Facing, size [2]float64) placed {
	return placed{pos: pos, facing: facing, scale: size}
}

// fighterScreenY is the view row of a fighter at height y (the engine's Y
// points up) over the ground line.
func fighterScreenY(groundY, y float32) float32 { return groundY - y }

// fighterDrawing is what a fighter's body is drawn as.
type fighterDrawing int

const (
	drawSprite fighterDrawing = iota
	drawPlaceholder
	drawNothing
)

// fighterDrawn decides the body drawn: a blank frame shows nothing, a frame
// without a sprite (or no frame) a placeholder.
func fighterDrawn(blank, hasSprite bool) fighterDrawing {
	if blank {
		return drawNothing
	}
	if !hasSprite {
		return drawPlaceholder
	}
	return drawSprite
}

// look is how a sprite is mixed with what is behind it and changed: its blend
// and opacity, the palette effect it is drawn with, and, for an addalpha whose
// destination weight is not the complement of its source's, the weight of the
// backdrop kept under it.
type look struct {
	blend    game.Blend
	alpha    float32
	tint     game.Tint
	darkens  bool
	backdrop float32
}

// lookOf is the look of a sprite with the trans type and alphas given (an
// explod's, or a fighter's Trans), over the frame fr.
func lookOf(trans string, alpha [2]int, fr game.ShownFrame, tint game.Tint) look {
	if trans == "" {
		trans, alpha = fr.Trans, fr.Alpha
	}
	blend, opacity := game.SpriteBlend(trans, alpha, string(fr.Blend))
	l := look{blend: blend, alpha: opacity, tint: tint}
	weight, ok := game.AddAlphaBackdrop(trans, alpha)
	if ok {
		l.blend, l.alpha = game.BlendAdd, min(opacity, 1)
		l.darkens, l.backdrop = true, weight
	}
	return l
}
