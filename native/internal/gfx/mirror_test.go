package gfx

import (
	"testing"

	"github.com/openkakutou/game/native/internal/game"
)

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
		if got := spriteOffsetY(c.frameY, c.height, c.axisY, game.Mirror{V: c.flip}); got != c.want {
			t.Errorf("%+v: got %v", c, got)
		}
	}
}

func TestFighterDrawing(t *testing.T) {
	for _, c := range []struct {
		blank, hasSprite bool
		want             fighterDrawing
	}{
		{false, true, drawSprite},
		{true, true, drawNothing},
		{true, false, drawNothing},
		{false, false, drawPlaceholder},
	} {
		if got := fighterDrawn(c.blank, c.hasSprite); got != c.want {
			t.Errorf("%+v: got %v", c, got)
		}
	}
}
