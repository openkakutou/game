package game

import (
	"testing"

	"github.com/openkakutou/lifebar"
)

func TestLifebarBlendPasses_DrawEachBlendTypeAsItsFormulaSays(t *testing.T) {
	for _, c := range []struct {
		name  string
		blend lifebar.Blend
		want  []LayerPass
	}{
		{"plain", lifebar.Blend{Trans: lifebar.TransNone, Src: 255, Dst: 0}, []LayerPass{{PassSprite, BlendNormal, 1}}},
		{"add of full source", lifebar.Blend{Trans: lifebar.TransAdd, Src: 255, Dst: 0}, []LayerPass{{PassSprite, BlendNormal, 1}}},
		// B*(1-A*(1-0)) first (the backdrop fully darkened where the sprite is), then + C*A*128/255.
		{"add at half", lifebar.Blend{Trans: lifebar.TransAdd, Src: 128, Dst: 0}, []LayerPass{
			{PassBlack, BlendNormal, 1}, {PassSprite, BlendAdd, 128.0 / 255},
		}},
		// With a destination of 255 the backdrop is untouched: only the added pass.
		{"add keeping the backdrop", lifebar.Blend{Trans: lifebar.TransAdd, Src: 255, Dst: 255}, []LayerPass{{PassSprite, BlendAdd, 1}}},
		{"sub", lifebar.Blend{Trans: lifebar.TransSub, Src: 255, Dst: 255}, []LayerPass{{PassSprite, BlendSub, 1}}},
		{"sub of the plain pair still subtracts", lifebar.Blend{Trans: lifebar.TransSub, Src: 255, Dst: 0}, []LayerPass{
			{PassBlack, BlendNormal, 1}, {PassSprite, BlendSub, 1},
		}},
		{"subadd", lifebar.Blend{Trans: lifebar.TransSubAdd, Src: 51, Dst: 102}, []LayerPass{
			{PassGrey, BlendSub, 102.0 / 255}, {PassSprite, BlendAdd, 51.0 / 255},
		}},
		{"subadd without destination", lifebar.Blend{Trans: lifebar.TransSubAdd, Src: 255, Dst: 0}, []LayerPass{{PassSprite, BlendAdd, 1}}},
	} {
		got := LifebarBlendPasses(c.blend)
		if got.Count != len(c.want) {
			t.Errorf("%s: %d passes, want %d (%+v)", c.name, got.Count, len(c.want), got.Passes)
			continue
		}
		for i, want := range c.want {
			if got.Passes[i] != want {
				t.Errorf("%s: pass %d = %+v, want %+v", c.name, i, got.Passes[i], want)
			}
		}
	}
}
