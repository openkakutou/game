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
// shortcut: add1's halved backdrop and addalpha's destination weight are not
// applied.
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

// SpriteOffsetX is how far right of the fighter a sprite of width, axis
// axisX and frame offset frameX starts. Only facing negates the frame offset
// (the frame's own H cancels out, as in Ikemen GO); the mirror decides which
// side of the axis the sprite extends further.
func SpriteOffsetX(frameX, width, axisX int, facing match.Facing, mirror Mirror) float32 {
	x := float32(frameX)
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
func SpriteOffsetY(frameY, height, axisY int, mirror Mirror) float32 {
	if mirror.V {
		return float32(frameY - (height - axisY))
	}
	return float32(frameY - axisY)
}
