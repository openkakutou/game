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

// LayerBlendOf is the blend of element e ticks into the round, as Ikemen GO's
// renderWithBlending draws it (render.go:1036-1162 @ 54d4148a). With A the
// sprite's alpha, C its colour, B what is behind it, s = src/255 and
// d = dst/255:
//
//	none, add  B*(1-A*(1-d)) + C*A*s  (src 255, dst 0 is the plain source-over)
//	sub        B*(1-A*(1-d)) - C*A*s
//	subadd     B - mean(C)*A*d, then + C*A*s
//
// each pass drawn only when its weight is not 0.
// shortcut: a PalFX does not tint the black and grey passes, and an
// action's "Interpolate Blend" is not read; upgrade when a stage needs them.
func LayerBlendOf(st *stage.Stage, e stage.BGElement, ticks int) LayerBlend {
	var anim stage.BGAnimation
	if e.Type == stage.BGElementAnim {
		anim = st.Animations[e.ActionNumber]
	}
	blend := stage.ResolveBGBlend(e, anim, ticks)
	src := float32(blend.Src) / 255
	dst := float32(blend.Dst) / 255
	out := LayerBlend{Masked: blend.Masked}
	if blend.Mode == stage.BGBlendSubAdd {
		if dst > 0 {
			out.add(PassGrey, BlendSub, dst)
		}
		if src > 0 {
			out.add(PassSprite, BlendAdd, src)
		}
		return out
	}
	if blend.Src == 255 && blend.Dst == 0 && blend.Mode != stage.BGBlendSub {
		out.add(PassSprite, BlendNormal, 1)
		return out
	}
	if blend.Dst < 255 {
		out.add(PassBlack, BlendNormal, float32(255-blend.Dst)/255)
	}
	colour := BlendAdd
	if blend.Mode == stage.BGBlendSub {
		colour = BlendSub
	}
	if src > 0 {
		out.add(PassSprite, colour, src)
	}
	return out
}

func (b *LayerBlend) add(shade PassShade, blend Blend, weight float32) {
	b.Passes[b.Count] = LayerPass{shade, blend, weight}
	b.Count++
}
