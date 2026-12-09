package game

import (
	"testing"

	"github.com/openkakutou/character/air"
	"github.com/openkakutou/engine/v2/match"
)

// A box is relative to the fighter's feet, Y pointing down: facing right it
// sits where it is written.
func TestClsnView_FacingRightKeepsTheBoxWhereItIsWritten(t *testing.T) {
	got := ClsnView(air.ClsnBox{Left: -16, Top: -165, Right: 16, Bottom: 0}, match.FacingRight, 100, 200)
	want := ViewRect{X: 84, Y: 35, W: 32, H: 165}
	if got != want {
		t.Errorf("ClsnView = %+v, want %+v", got, want)
	}
}

// Facing left the engine mirrors the box around the fighter: an attack box
// reaching 60 units in front lies 60 units to the left.
func TestClsnView_FacingLeftMirrorsTheBoxAroundTheFighter(t *testing.T) {
	got := ClsnView(air.ClsnBox{Left: 10, Top: -120, Right: 60, Bottom: -100}, match.FacingLeft, 100, 200)
	want := ViewRect{X: 40, Y: 80, W: 50, H: 20}
	if got != want {
		t.Errorf("ClsnView = %+v, want %+v", got, want)
	}
}

// A box written with its corners the other way round is the same rectangle.
func TestClsnView_AcceptsCornersInEitherOrder(t *testing.T) {
	got := ClsnView(air.ClsnBox{Left: 16, Top: 0, Right: -16, Bottom: -165}, match.FacingRight, 100, 200)
	want := ViewRect{X: 84, Y: 35, W: 32, H: 165}
	if got != want {
		t.Errorf("ClsnView = %+v, want %+v", got, want)
	}
}
