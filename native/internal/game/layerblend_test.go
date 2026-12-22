package game

import (
	"testing"

	"github.com/openkakutou/stage"
)

func word(s string) *string { return &s }
func intp(n int) *int       { return &n }

// layerPassesOf lists the passes of a layer in the order they are drawn.
func layerPassesOf(b LayerBlend) []LayerPass { return b.Passes[:b.Count] }

// Each expectation is worked out from Ikemen GO's renderWithBlending
// (render.go:1036-1162 @ 54d4148a): with A the sprite's alpha, s = src/255 and
// d = dst/255, add and none give B*(1-A*(1-d)) + C*A*s, sub gives
// B*(1-A*(1-d)) - C*A*s, subadd gives B - mean(C)*A*d then + C*A*s.
func TestLayerBlendOf_GivesTheDrawingPassesOfEachBlend(t *testing.T) {
	cases := []struct {
		name   string
		el     stage.BGElement
		anim   stage.BGAnimation
		masked bool
		want   []LayerPass
	}{
		{
			name: "a layer with no trans is drawn plainly, opaque palette index 0",
			el:   stage.BGElement{Type: stage.BGElementNormal},
			want: []LayerPass{{PassSprite, BlendNormal, 1}},
		},
		{
			name:   "mask 1 on a layer with no trans masks index 0",
			el:     stage.BGElement{Type: stage.BGElementNormal, Mask: intp(1)},
			masked: true,
			want:   []LayerPass{{PassSprite, BlendNormal, 1}},
		},
		{
			name:   "add adds the sprite and leaves what is behind untouched",
			el:     stage.BGElement{Type: stage.BGElementNormal, Trans: word("add")},
			masked: true,
			want:   []LayerPass{{PassSprite, BlendAdd, 1}},
		},
		{
			name:   "add1 first darkens what is behind by 127/255 of the sprite's alpha",
			el:     stage.BGElement{Type: stage.BGElementNormal, Trans: word("add1")},
			masked: true,
			want:   []LayerPass{{PassBlack, BlendNormal, 127.0 / 255}, {PassSprite, BlendAdd, 1}},
		},
		{
			name:   "addalpha at its defaults 255,0 is the plain source-over",
			el:     stage.BGElement{Type: stage.BGElementNormal, Trans: word("addalpha")},
			masked: true,
			want:   []LayerPass{{PassSprite, BlendNormal, 1}},
		},
		{
			name:   "an alpha of 200,100 darkens by 155/255 then adds at 200/255",
			el:     stage.BGElement{Type: stage.BGElementNormal, Trans: word("add"), Alpha: &[2]int{200, 100}},
			masked: true,
			want:   []LayerPass{{PassBlack, BlendNormal, 155.0 / 255}, {PassSprite, BlendAdd, 200.0 / 255}},
		},
		{
			name:   "sub subtracts the sprite from what is behind",
			el:     stage.BGElement{Type: stage.BGElementNormal, Trans: word("sub")},
			masked: true,
			want:   []LayerPass{{PassSprite, BlendSub, 1}},
		},
		{
			name:   "an alpha of 128,128 on sub makes the destination 127 (the sum is 256)",
			el:     stage.BGElement{Type: stage.BGElementNormal, Trans: word("sub"), Alpha: &[2]int{128, 128}},
			masked: true,
			want:   []LayerPass{{PassBlack, BlendNormal, 128.0 / 255}, {PassSprite, BlendSub, 128.0 / 255}},
		},
		{
			name:   "subadd takes the grey of the sprite off, then adds the sprite",
			el:     stage.BGElement{Type: stage.BGElementNormal, Trans: word("subadd")},
			masked: true,
			want:   []LayerPass{{PassGrey, BlendSub, 1}, {PassSprite, BlendAdd, 1}},
		},
		{
			name: "an animated layer with no trans draws its frame's AS128D64",
			el:   stage.BGElement{Type: stage.BGElementAnim, ActionNumber: 7},
			anim: stage.BGAnimation{Frames: []stage.BGAnimFrame{{Time: 10, Blend: "AS128D64"}}},
			// 255-64 = 191
			masked: true,
			want:   []LayerPass{{PassBlack, BlendNormal, 191.0 / 255}, {PassSprite, BlendAdd, 128.0 / 255}},
		},
		{
			name:   "a frame that adds nothing and keeps everything behind draws nothing",
			el:     stage.BGElement{Type: stage.BGElementAnim, ActionNumber: 7},
			anim:   stage.BGAnimation{Frames: []stage.BGAnimFrame{{Time: 10, Blend: "AS0D255"}}},
			masked: true,
			want:   []LayerPass{},
		},
	}
	for _, c := range cases {
		st := &stage.Stage{Animations: map[int]stage.BGAnimation{7: c.anim}}
		got := LayerBlendOf(st, c.el, 0)
		if got.Masked != c.masked {
			t.Errorf("%s: masked = %v, want %v", c.name, got.Masked, c.masked)
		}
		passes := layerPassesOf(got)
		if len(passes) != len(c.want) {
			t.Errorf("%s: passes = %v, want %v", c.name, passes, c.want)
			continue
		}
		for i := range passes {
			if passes[i] != c.want[i] {
				t.Errorf("%s: pass %d = %v, want %v", c.name, i, passes[i], c.want[i])
			}
		}
	}
}

func TestLayerBlendOf_FollowsTheFrameShownAtTheTick(t *testing.T) {
	st := &stage.Stage{Animations: map[int]stage.BGAnimation{7: {Frames: []stage.BGAnimFrame{
		{Time: 10, Blend: ""},
		{Time: 10, Blend: "S"},
	}}}}
	el := stage.BGElement{Type: stage.BGElementAnim, ActionNumber: 7}
	if got := layerPassesOf(LayerBlendOf(st, el, 5)); len(got) != 1 || got[0] != (LayerPass{PassSprite, BlendNormal, 1}) {
		t.Errorf("tick 5 = %v, want one plain pass", got)
	}
	if got := layerPassesOf(LayerBlendOf(st, el, 12)); len(got) != 1 || got[0] != (LayerPass{PassSprite, BlendSub, 1}) {
		t.Errorf("tick 12 = %v, want one subtracting pass", got)
	}
}
