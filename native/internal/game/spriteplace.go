package game

import (
	"strings"

	"github.com/openkakutou/character/air"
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
func AdditiveBlend(blend string) bool {
	b := strings.TrimSpace(blend)
	return b != "" && (b[0] == 'A' || b[0] == 'a')
}

// SpritePasses is how a fighter, helper, explod, projectile or afterimage sprite is drawn, the passes of BlendPasses:
// with the trans type and alphas of its Trans controller, explod or afterimage (paramTrans, compiler.go:6391-6505), or,
// without one, or with default, with the frame's own blend (anim.go:1418-1425).
func SpritePasses(trans string, alpha [2]int, fr ShownFrame) LayerBlend {
	if OwnBlend(trans) {
		trans, alpha = fr.Trans, fr.Alpha
	}
	mode := transModeOf(trans)
	passes := BlendPasses(mode, alpha[0], alpha[1])
	if mode == TransSub || mode == TransSubAdd || passes.Count != 2 || passes.Passes[0].Shade != PassBlack {
		return passes
	}
	// A black pass that keeps what the sprite's weight leaves, then the sprite added at that weight, is the sprite over
	// what is behind it at that weight: one drawing, the same result.
	if passes.Passes[0].Weight != passes.Passes[1].Weight {
		return passes
	}
	var plain LayerBlend
	plain.add(PassSprite, BlendNormal, passes.Passes[1].Weight)
	return plain
}

// OwnBlend reports a trans type that leaves a sprite to its frame's own blend: none written, or default (v1.0.0,
// anim.go:1418-1425, 1575-1577, 1825-1838). none is not it: it draws plainly.
func OwnBlend(trans string) bool { return trans == "" || trans == "default" }

// transModeOf is the family of a trans type: add1 and addalpha add; none, default and a type not known draw plainly.
func transModeOf(trans string) TransMode {
	switch trans {
	case "add", "add1", "addalpha":
		return TransAdd
	case "sub":
		return TransSub
	case "subadd":
		return TransSubAdd
	}
	return TransNone
}

// FrameTrans is the trans type and alphas a frame's own blend stands for, read as Ikemen GO reads it (anim.go:110-160):
// the alphas are the character library's (air.Frame.Alphas), the type is A, S, SA... as they read it. A blend that is none
// of these and a frame without one give no trans type, and 255 and 0.
func FrameTrans(blend string) (trans string, alpha [2]int) {
	src, dst, blended := air.Frame{Blend: air.BlendMode(blend)}.Alphas()
	if !blended {
		return "", [2]int{255, 0}
	}
	return frameTransType(blend), [2]int{src, dst}
}

// frameTransType is the type a blended frame's text stands for, tried in Ikemen GO's order: A1, SAS and SA, AS, SS, A, S.
func frameTransType(blend string) string {
	text := strings.TrimSpace(blend)
	if first := strings.IndexAny(text, "ASas"); first >= 0 {
		text = text[first:]
	}
	switch {
	case strings.EqualFold(text, "a1"), hasPrefixFold(text, "as"):
		return "addalpha"
	case hasPrefixFold(text, "sa"):
		return "subadd"
	case hasPrefixFold(text, "ss"):
		return "sub"
	case hasPrefixFold(text, "a"):
		return "add"
	}
	return "sub"
}

// hasPrefixFold is strings.HasPrefix without telling capitals from small letters, and without allocating: a frame's
// blend is read every tick.
func hasPrefixFold(text, prefix string) bool {
	return len(text) >= len(prefix) && strings.EqualFold(text[:len(prefix)], prefix)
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
