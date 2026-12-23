package game

import (
	"strings"

	"github.com/openkakutou/engine/v2/match"
)

// Blend is how a sprite mixes with what is behind it.
type Blend int

const (
	BlendNormal Blend = iota
	BlendAdd
	BlendSub
	// BlendDarken keeps (1 - the sprite's weight) of what is behind it and adds
	// nothing: the first pass of an addalpha.
	BlendDarken
)

// AdditiveBlend reports whether an .air frame's blend adds the sprite (A,
// A1, AS…D…).
// shortcut: the source/destination weights of AS…D… and the S
// (subtractive) blend are not applied.
func AdditiveBlend(blend string) bool {
	b := strings.TrimSpace(blend)
	return b != "" && (b[0] == 'A' || b[0] == 'a')
}

// SpriteBlend is how a trans type (an explod's, or a fighter's Trans) mixes
// a sprite (paramTrans): add and
// add1 add it, addalpha draws it at its source alpha, sub subtracts it, none
// draws it plainly; without one, the frame's own blend applies.
// shortcut: add1's halved backdrop is not applied, nor addalpha's destination
// weight (AddAlphaBackdrop) unless the caller asks for it.
func SpriteBlend(trans string, alpha [2]int, frameBlend string) (Blend, float32) {
	switch trans {
	case "add", "add1":
		return BlendAdd, 1
	case "addalpha":
		return BlendNormal, float32(alpha[0]) / 255
	case "sub", "subadd":
		return BlendSub, 1
	case "none", "default":
		return BlendNormal, 1
	}
	if AdditiveBlend(frameBlend) {
		return BlendAdd, 1
	}
	return BlendNormal, 1
}

// AddAlphaBackdrop is the weight of what is behind a sprite drawn with
// addalpha when the pair of alphas is not complementary: Ikemen GO keeps that
// much of the backdrop under the sprite, then adds the sprite at its source
// weight (render.go:1136-1166), where SpriteBlend's one pass keeps 1 minus the
// source weight, which is the same for a pair that sums to 256.
func AddAlphaBackdrop(trans string, alpha [2]int) (weight float32, ok bool) {
	if trans != "addalpha" {
		return 0, false
	}
	src := min(max(float32(alpha[0])/255, 0), 1)
	dst := min(max(float32(alpha[1])/255, 0), 1)
	if diff := src + dst - 1; diff < 3.0/255 && diff > -3.0/255 {
		return 0, false
	}
	return dst, true
}

// SpriteOffsetX is how far right of the fighter a sprite of width, axis
// axisX and frame offset frameX starts. Only facing negates the frame offset
// (the frame's own H cancels out, as in Ikemen GO); the mirror decides which
// side of the axis the sprite extends further.
func SpriteOffsetX(frameX float32, width, axisX int, facing match.Facing, mirror Mirror) float32 {
	x := frameX
	if facing == match.FacingLeft {
		x = -x
	}
	if mirror.H {
		return x - float32(width-axisX)
	}
	return x - float32(axisX)
}

// SpriteOffsetY is SpriteOffsetX's twin down the view: the frame offset is
// never negated; mirrored vertically the sprite hangs below the axis row.
func SpriteOffsetY(frameY float32, height, axisY int, mirror Mirror) float32 {
	if mirror.V {
		return frameY - float32(height-axisY)
	}
	return frameY - float32(axisY)
}
