package gfx

import "testing"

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
