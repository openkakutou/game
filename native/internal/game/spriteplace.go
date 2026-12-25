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

// FrameTrans is the trans type and alphas a frame's own blend stands for, read
// as Ikemen GO reads it (anim.go:110-160): S subtracts the sprite, A1 adds it
// over half the backdrop (alphas 255 and 128), AS<src>D<dst> adds it at src over
// dst of the backdrop (255 and 0 for what is not written). A plain A, a blend
// that is none of these and a frame without one give no trans type.
// shortcut: SS and SAS (a subtraction with alphas, a subtraction then an add) are
// not read; upgrade when a character needs them.
func FrameTrans(blend string) (trans string, alpha [2]int) {
	text := strings.ToLower(strings.TrimSpace(blend))
	switch {
	case text == "s":
		return "sub", [2]int{255, 255}
	case text == "a1":
		return "addalpha", [2]int{255, 128}
	case strings.HasPrefix(text, "as"):
		src, dst := alphaNumbers(text[2:])
		return "addalpha", [2]int{src, dst}
	}
	return "", [2]int{}
}

// alphaNumbers reads "<src>d<dst>": a number keeps its low 14 bits then is
// clamped to 255, a missing source is 255 and a missing destination 0 (anim.go
// parseAlphaNumbers).
func alphaNumbers(text string) (src, dst int) {
	src, dst = 255, 0
	rest, number, written := leadingNumber(text)
	if written {
		src = min(number&0x3fff, 255)
	}
	if strings.HasPrefix(rest, "d") {
		_, number, written = leadingNumber(rest[1:])
		if written {
			dst = min(number&0x3fff, 255)
		}
	}
	return src, dst
}

// leadingNumber is the decimal number text starts with, what follows it and
// whether there was one.
func leadingNumber(text string) (rest string, number int, written bool) {
	i := 0
	for i < len(text) && text[i] >= '0' && text[i] <= '9' {
		number = (number*10 + int(text[i]-'0')) & 0x3fffffff
		i++
	}
	return text[i:], number, i > 0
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
