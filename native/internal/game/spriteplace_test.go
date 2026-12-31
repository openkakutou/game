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

// A frame's own blend is read as Ikemen GO reads it (anim.go:91-155): a source alpha is what the digits after the letters
// say, 0 when there are none; a destination keeps its default (0 for AS, 255 for SS and SAS) unless digits follow a D.
func TestFrameTrans(t *testing.T) {
	for _, c := range []struct {
		blend string
		trans string
		alpha [2]int
	}{
		{"", "", [2]int{255, 0}},
		{"H", "", [2]int{255, 0}},
		{"A", "add", [2]int{255, 255}},
		{"A1", "addalpha", [2]int{255, 128}},
		{"A1x", "add", [2]int{255, 255}},
		{"AS", "addalpha", [2]int{0, 0}},
		{"ASD128", "addalpha", [2]int{0, 128}},
		{"AS64", "addalpha", [2]int{64, 0}},
		{"as64d192", "addalpha", [2]int{64, 192}},
		{"AS64D", "addalpha", [2]int{64, 0}},
		{"S", "sub", [2]int{255, 255}},
		{"SS", "sub", [2]int{0, 255}},
		{"SS100D50", "sub", [2]int{100, 50}},
		{"SA", "subadd", [2]int{255, 255}},
		{"SAS", "subadd", [2]int{0, 255}},
		{"SAS100D50", "subadd", [2]int{100, 50}},
		{"HA", "add", [2]int{255, 255}},
		{"AS999D999", "addalpha", [2]int{255, 255}},
	} {
		trans, alpha := FrameTrans(c.blend)
		if trans != c.trans || alpha != c.alpha {
			t.Errorf("%q = %q %v, want %q %v", c.blend, trans, alpha, c.trans, c.alpha)
		}
	}
}

func TestOwnBlend(t *testing.T) {
	for trans, want := range map[string]bool{"": true, "default": true, "none": false, "add": false, "sub": false} {
		if got := OwnBlend(trans); got != want {
			t.Errorf("OwnBlend(%q) = %v, want %v", trans, got, want)
		}
	}
}
