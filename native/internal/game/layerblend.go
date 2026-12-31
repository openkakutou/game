package game

import "github.com/openkakutou/stage"

// PassShade is which colours of a layer's sprite one drawing pass paints.
type PassShade int

const (
	// PassSprite paints the sprite's own colours.
	PassSprite PassShade = iota
	// PassBlack paints the sprite's shape in black: it darkens what is behind it
	// where the sprite is.
	PassBlack
	// PassGrey paints the sprite's shape in the mean of its three channels.
	PassGrey
)

// LayerPass is one drawing of a layer's sprite: its colours, how it mixes with
// what is behind, and the weight (0 to 1) it multiplies the sprite's alpha by.
type LayerPass struct {
	Shade  PassShade
	Blend  Blend
	Weight float32
}

// LayerBlend is how a stage layer is drawn at a tick: up to two passes in
// order, and whether palette index 0 is transparent.
type LayerBlend struct {
	Passes [2]LayerPass
	Count  int
	Masked bool
}

// TransMode is the family of a transparency: none and add share one drawing.
type TransMode int

const (
	TransNone TransMode = iota
	TransAdd
	TransSub
	TransSubAdd
)

// BlendPasses is how a sprite, a stage layer or a lifebar sprite is drawn with a transparency of mode and the alphas src
// and dst, as Ikemen GO's renderWithBlending draws it (render.go:770-940 @ v1.0.0, 1036-1162 @ 54d4148a). With A the
// sprite's alpha, C its colour, B what is behind it, s = src/255 and d = dst/255:
//
//	none, add  B*(1-A*(1-d)) + C*A*s  (src 255, dst 0 is the plain source-over)
//	sub        B*(1-A*(1-d)) - C*A*s
//	subadd     B - mean(C)*A*d, then + C*A*s
//
// each pass drawn only when its weight is not 0. As alphaToBlend does (anim.go:834-870), a pair that sums to 256 has
// dst = 255-src, and both are cut to 0..255; none has dst 0 (render.go:796). The sprite's pass is the one a palette
// effect tints.
// shortcut: a PalFX does not tint the black and grey passes; upgrade when a sprite needs it.
func BlendPasses(mode TransMode, src, dst int) LayerBlend {
	if src+dst == 256 {
		dst = 255 - src
	}
	src = min(max(src, 0), 255)
	dst = min(max(dst, 0), 255)
	if mode == TransNone {
		dst = 0
	}
	var out LayerBlend
	if mode == TransSubAdd {
		if dst > 0 {
			out.add(PassGrey, BlendSub, float32(dst)/255)
		}
		if src > 0 {
			out.add(PassSprite, BlendAdd, float32(src)/255)
		}
		return out
	}
	if src == 255 && dst == 0 && mode != TransSub {
		out.add(PassSprite, BlendNormal, 1)
		return out
	}
	if dst < 255 {
		out.add(PassBlack, BlendNormal, float32(255-dst)/255)
	}
	colour := BlendAdd
	if mode == TransSub {
		colour = BlendSub
	}
	if src > 0 {
		out.add(PassSprite, colour, float32(src)/255)
	}
	return out
}

// LayerBlendOf is the blend of element e, elapsed ticks into the action anim
// it plays (the zero action for an element that shows one sprite): the passes
// of the mode and alphas the stage library resolves.
func LayerBlendOf(e stage.BGElement, anim stage.BGAnimation, elapsed int) LayerBlend {
	blend := stage.ResolveBGBlend(e, anim, elapsed)
	mode := TransNone
	switch blend.Mode {
	case stage.BGBlendAdd:
		mode = TransAdd
	case stage.BGBlendSub:
		mode = TransSub
	case stage.BGBlendSubAdd:
		mode = TransSubAdd
	}
	out := BlendPasses(mode, blend.Src, blend.Dst)
	out.Masked = blend.Masked
	return out
}

func (b *LayerBlend) add(shade PassShade, blend Blend, weight float32) {
	b.Passes[b.Count] = LayerPass{shade, blend, weight}
	b.Count++
}
