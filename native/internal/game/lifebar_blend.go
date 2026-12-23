package game

import "github.com/openkakutou/lifebar"

// LifebarBlendPasses is how a lifebar sprite with blend b is drawn, as Ikemen
// GO's renderWithBlending does (render.go:1036-1162 @ 54d4148a): the passes
// LayerBlendOf gives a stage layer, for the library's blend. With A the
// sprite's alpha, C its colour, B what is behind it, s = src/255 and
// d = dst/255:
//
//	none, add  B*(1-A*(1-d)) + C*A*s  (src 255, dst 0 is the plain source-over)
//	sub        B*(1-A*(1-d)) - C*A*s
//	subadd     B - mean(C)*A*d, then + C*A*s
//
// each pass drawn only when its weight is not 0.
func LifebarBlendPasses(b lifebar.Blend) LayerBlend {
	src := float32(b.Src) / 255
	dst := float32(b.Dst) / 255
	var out LayerBlend
	if b.Trans == lifebar.TransSubAdd {
		if b.Dst > 0 {
			out.add(PassGrey, BlendSub, dst)
		}
		if b.Src > 0 {
			out.add(PassSprite, BlendAdd, src)
		}
		return out
	}
	if b.Src == 255 && b.Dst == 0 && b.Trans != lifebar.TransSub {
		out.add(PassSprite, BlendNormal, 1)
		return out
	}
	if b.Dst < 255 {
		out.add(PassBlack, BlendNormal, float32(255-b.Dst)/255)
	}
	colour := BlendAdd
	if b.Trans == lifebar.TransSub {
		colour = BlendSub
	}
	if b.Src > 0 {
		out.add(PassSprite, colour, src)
	}
	return out
}
