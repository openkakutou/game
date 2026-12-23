package game

import (
	"testing"

	"github.com/openkakutou/character/air"
	"github.com/openkakutou/engine/v2/match"
)

// A frame's blend in the .air (Ikemen GO anim.go): A, A1 and AS…D… add the
// sprite to what is behind, so its black stays invisible.
func TestAdditiveBlend(t *testing.T) {
	for blend, want := range map[string]bool{"A": true, "a1": true, "AS256D256": true, "": false, "S": false, " A ": true} {
		if got := AdditiveBlend(blend); got != want {
			t.Errorf("AdditiveBlend(%q) = %v, want %v", blend, got, want)
		}
	}
}

func TestSpriteBlend_FollowsTheExplodsTrans(t *testing.T) {
	cases := []struct {
		trans, frame string
		blend        Blend
		alpha        float32
	}{
		{"add", "", BlendAdd, 1},
		{"addalpha", "", BlendNormal, 128.0 / 255},
		{"sub", "", BlendSub, 1},
		{"none", "A", BlendNormal, 1},
		{"", "A", BlendAdd, 1},
		{"", "", BlendNormal, 1},
	}
	for _, c := range cases {
		b, a := SpriteBlend(c.trans, [2]int{128, 128}, c.frame)
		if b != c.blend || a != c.alpha {
			t.Errorf("%q over %q: %v %v, want %v %v", c.trans, c.frame, b, a, c.blend, c.alpha)
		}
	}
}

// Only facing negates the frame offset; the frame's H only decides whether
// the sprite extends axisX or width-axisX from the axis (Ikemen GO anim.go).
func TestSpriteOffsetX_FrameFlipKeepsTheAxisAtTheFrameOffset(t *testing.T) {
	R, L := match.FacingRight, match.FacingLeft
	for _, c := range []struct {
		frameX, width, axisX int
		facing               match.Facing
		frameH               bool
		want                 float32
	}{
		{10, 60, 20, R, false, -10},
		{10, 60, 20, R, true, -30},
		{10, 60, 20, L, false, -50},
		{10, 60, 20, L, true, -30},
		{0, 40, 20, L, false, -20},
		{5, 40, 10, L, false, -35},
		{0, 0, 0, L, false, 0},
	} {
		mirror := MirrorOf(c.facing, air.Flip(map[bool]string{true: "H", false: ""}[c.frameH]))
		if got := SpriteOffsetX(float32(c.frameX), c.width, c.axisX, c.facing, mirror); got != c.want {
			t.Errorf("%+v: got %v", c, got)
		}
	}
}

// Expected values are worked out by hand: a sprite 40x60 with axis (15, 50).
func TestSpriteOffsetY(t *testing.T) {
	for _, c := range []struct {
		frameY, height, axisY int
		flip                  bool
		want                  float32
	}{
		{0, 60, 50, false, -50},
		{-4, 60, 50, false, -54},
		{0, 60, 50, true, -10},
		{-4, 60, 50, true, -14},
		{7, 60, 50, true, -3},
	} {
		if got := SpriteOffsetY(float32(c.frameY), c.height, c.axisY, Mirror{V: c.flip}); got != c.want {
			t.Errorf("%+v: got %v", c, got)
		}
	}
}

// Ikemen GO draws addalpha as the backdrop kept at the destination weight plus
// the sprite at the source weight (render.go:1136-1166, anim.go addalpha):
// Ash's gauge frame (alpha 256, 30) leaves 30/255 of the stage under it. A
// complementary pair is what SpriteBlend's one normal pass already gives.
func TestAddAlphaBackdrop_IsTheDestinationWeightWhenThePairIsNotComplementary(t *testing.T) {
	for _, c := range []struct {
		trans string
		alpha [2]int
		want  float32
		ok    bool
	}{
		{"addalpha", [2]int{256, 30}, 30.0 / 255, true},
		{"addalpha", [2]int{100, 200}, 200.0 / 255, true},
		{"addalpha", [2]int{128, 128}, 0, false},
		{"addalpha", [2]int{64, 191}, 0, false},
		{"add", [2]int{256, 30}, 0, false},
		{"", [2]int{256, 30}, 0, false},
	} {
		got, ok := AddAlphaBackdrop(c.trans, c.alpha)
		if ok != c.ok || got != c.want {
			t.Errorf("%q %v: %v %v, want %v %v", c.trans, c.alpha, got, ok, c.want, c.ok)
		}
	}
}
