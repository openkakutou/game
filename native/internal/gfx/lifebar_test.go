package gfx

import (
	"testing"

	"github.com/openkakutou/lifebar/view"
)

func TestLifebarCorners(t *testing.T) {
	box := view.Op{Kind: view.OpSprite, X: 10, Y: 20, W: 30, H: 40}
	slanted := box
	slanted.ShearTop, slanted.ShearBottom = 2, -3
	turned := slanted
	// x,y goes to 100-y, x+50: a quarter turn, then a move.
	turned.Turn = [6]float32{0, 1, -1, 0, 100, 50}
	tests := map[string]struct {
		op   view.Op
		want [4][2]float32
	}{
		"upright": {box, [4][2]float32{{10, 20}, {40, 20}, {40, 60}, {10, 60}}},
		"slanted": {slanted, [4][2]float32{{12, 20}, {42, 20}, {37, 60}, {7, 60}}},
		"turned":  {turned, [4][2]float32{{80, 62}, {80, 92}, {40, 87}, {40, 57}}},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			if got := lifebarCorners(&tt.op); got != tt.want {
				t.Errorf("corners %v, want %v", got, tt.want)
			}
		})
	}
}
