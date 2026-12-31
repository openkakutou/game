package game

import (
	"testing"

	"github.com/openkakutou/character/air"
)

// Each expectation is worked out from renderWithBlending (v1.0.0, render.go:770-940) and alphaToBlend (anim.go:834-870):
// with A the sprite's alpha, s = src/255 and d = dst/255, add, add1, addalpha and none give B*(1-A*(1-d)) + C*A*s, sub
// gives B*(1-A*(1-d)) - C*A*s, subadd gives B - mean(C)*A*d then + C*A*s; none has d = 0 and a pair that sums to 256 has
// d = 255-src. An add whose pair sums to 255 has 1-d = s: the sprite over what is behind it at s, drawn in one pass.
func TestSpritePasses_AreTheOnesOfRenderWithBlending(t *testing.T) {
	plain := []LayerPass{{PassSprite, BlendNormal, 1}}
	cases := []struct {
		name  string
		trans string
		alpha [2]int
		want  []LayerPass
	}{
		{"add 255,255 is one full addition", "add", [2]int{255, 255}, []LayerPass{{PassSprite, BlendAdd, 1}}},
		{"add 0,255 draws nothing", "add", [2]int{0, 255}, nil},
		{"add 0,0 only darkens", "add", [2]int{0, 0}, []LayerPass{{PassBlack, BlendNormal, 1}}},
		{"add1 keeps half of what is behind", "add1", [2]int{255, 128}, []LayerPass{{PassBlack, BlendNormal, 127.0 / 255}, {PassSprite, BlendAdd, 1}}},
		{"addalpha 255,0 is the plain sprite", "addalpha", [2]int{255, 0}, plain},
		{"addalpha 100,200 darkens by 55/255 then adds at 100/255", "addalpha", [2]int{100, 200}, []LayerPass{{PassBlack, BlendNormal, 55.0 / 255}, {PassSprite, BlendAdd, 100.0 / 255}}},
		{"addalpha 64,192 sums to 256: the destination is 191, a faint plain sprite", "addalpha", [2]int{64, 192}, []LayerPass{{PassSprite, BlendNormal, 64.0 / 255}}},
		{"add 64,100 darkens by 155/255 then adds at 64/255", "add", [2]int{64, 100}, []LayerPass{{PassBlack, BlendNormal, 155.0 / 255}, {PassSprite, BlendAdd, 64.0 / 255}}},
		{"add 200,55 sums to 255: one plain pass at 200/255", "add", [2]int{200, 55}, []LayerPass{{PassSprite, BlendNormal, 200.0 / 255}}},
		{"addalpha 256,30 is cut to 255,30", "addalpha", [2]int{256, 30}, []LayerPass{{PassBlack, BlendNormal, 225.0 / 255}, {PassSprite, BlendAdd, 1}}},
		{"alphas are cut to 0..255", "addalpha", [2]int{300, -5}, plain},
		{"sub 255,255 is one full subtraction", "sub", [2]int{255, 255}, []LayerPass{{PassSprite, BlendSub, 1}}},
		{"sub 0,255 draws nothing", "sub", [2]int{0, 255}, nil},
		{"sub 128,0 darkens fully then subtracts at 128/255", "sub", [2]int{128, 0}, []LayerPass{{PassBlack, BlendNormal, 1}, {PassSprite, BlendSub, 128.0 / 255}}},
		{"sub 255,0 still subtracts", "sub", [2]int{255, 0}, []LayerPass{{PassBlack, BlendNormal, 1}, {PassSprite, BlendSub, 1}}},
		{"subadd 255,255 subtracts the grey then adds", "subadd", [2]int{255, 255}, []LayerPass{{PassGrey, BlendSub, 1}, {PassSprite, BlendAdd, 1}}},
		{"subadd 100,50 subtracts at 50/255 then adds at 100/255", "subadd", [2]int{100, 50}, []LayerPass{{PassGrey, BlendSub, 50.0 / 255}, {PassSprite, BlendAdd, 100.0 / 255}}},
		{"subadd 0,255 only subtracts", "subadd", [2]int{0, 255}, []LayerPass{{PassGrey, BlendSub, 1}}},
		{"subadd 255,0 only adds", "subadd", [2]int{255, 0}, []LayerPass{{PassSprite, BlendAdd, 1}}},
		{"none 255,0 is the plain sprite", "none", [2]int{255, 0}, plain},
		{"none keeps no destination", "none", [2]int{255, 255}, plain},
		{"none 128,200 darkens fully then adds at 128/255", "none", [2]int{128, 200}, []LayerPass{{PassBlack, BlendNormal, 1}, {PassSprite, BlendAdd, 128.0 / 255}}},
	}
	for _, c := range cases {
		got := SpritePasses(c.trans, c.alpha, ShownFrame{})
		if !samePasses(layerPassesOf(got), c.want) {
			t.Errorf("%s: %v, want %v", c.name, layerPassesOf(got), c.want)
		}
	}
}

func samePasses(a, b []LayerPass) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// Without a trans type, or with default, the frame's own blend decides (anim.go:1418, alphaToBlend); none and the other
// types ignore it.
func TestSpritePasses_FollowTheFramesOwnBlendUnlessAskedOtherwise(t *testing.T) {
	frame := func(blend string) ShownFrame { return stillFrame(air.Frame{Blend: air.BlendMode(blend)}) }
	cases := []struct {
		name  string
		trans string
		blend string
		want  []LayerPass
	}{
		{"no blend, no trans", "", "", []LayerPass{{PassSprite, BlendNormal, 1}}},
		{"A adds", "", "A", []LayerPass{{PassSprite, BlendAdd, 1}}},
		{"A1", "", "A1", []LayerPass{{PassBlack, BlendNormal, 127.0 / 255}, {PassSprite, BlendAdd, 1}}},
		{"AS64D192", "", "AS64D192", []LayerPass{{PassSprite, BlendNormal, 64.0 / 255}}},
		{"AS64D100", "", "AS64D100", []LayerPass{{PassBlack, BlendNormal, 155.0 / 255}, {PassSprite, BlendAdd, 64.0 / 255}}},
		{"AS56D256 keeps the backdrop whole", "", "AS56D256", []LayerPass{{PassSprite, BlendAdd, 56.0 / 255}}},
		{"S subtracts", "", "S", []LayerPass{{PassSprite, BlendSub, 1}}},
		{"SS100D50", "", "SS100D50", []LayerPass{{PassBlack, BlendNormal, 205.0 / 255}, {PassSprite, BlendSub, 100.0 / 255}}},
		{"SA", "", "SA", []LayerPass{{PassGrey, BlendSub, 1}, {PassSprite, BlendAdd, 1}}},
		{"SAS100D50", "", "SAS100D50", []LayerPass{{PassGrey, BlendSub, 50.0 / 255}, {PassSprite, BlendAdd, 100.0 / 255}}},
		{"default follows the frame", "default", "A", []LayerPass{{PassSprite, BlendAdd, 1}}},
		{"none ignores the frame", "none", "A", []LayerPass{{PassSprite, BlendNormal, 1}}},
		{"a type ignores the frame", "sub", "A", []LayerPass{{PassSprite, BlendSub, 1}}},
	}
	for _, c := range cases {
		fr := frame(c.blend)
		got := SpritePasses(c.trans, [2]int{255, 255}, fr)
		if !samePasses(layerPassesOf(got), c.want) {
			t.Errorf("%s: %v, want %v", c.name, layerPassesOf(got), c.want)
		}
	}
}
