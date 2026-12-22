package game

import (
	"testing"

	"github.com/openkakutou/character/air"
	"github.com/openkakutou/engine/v2/match"
)

// A box is relative to the fighter's feet, Y pointing down: facing right it
// sits where it is written.
func TestClsnView_FacingRightKeepsTheBoxWhereItIsWritten(t *testing.T) {
	got := ClsnView(air.ClsnBox{Left: -16, Top: -165, Right: 16, Bottom: 0}, match.FacingRight, 100, 200, [2]float64{1, 1})
	want := ViewRect{X: 84, Y: 35, W: 32, H: 165}
	if got != want {
		t.Errorf("ClsnView = %+v, want %+v", got, want)
	}
}

// Facing left the engine mirrors the box around the fighter: an attack box
// reaching 60 units in front lies 60 units to the left.
func TestClsnView_FacingLeftMirrorsTheBoxAroundTheFighter(t *testing.T) {
	got := ClsnView(air.ClsnBox{Left: 10, Top: -120, Right: 60, Bottom: -100}, match.FacingLeft, 100, 200, [2]float64{1, 1})
	want := ViewRect{X: 40, Y: 80, W: 50, H: 20}
	if got != want {
		t.Errorf("ClsnView = %+v, want %+v", got, want)
	}
}

// A box written with its corners the other way round is the same rectangle.
func TestClsnView_AcceptsCornersInEitherOrder(t *testing.T) {
	got := ClsnView(air.ClsnBox{Left: 16, Top: 0, Right: -16, Bottom: -165}, match.FacingRight, 100, 200, [2]float64{1, 1})
	want := ViewRect{X: 84, Y: 35, W: 32, H: 165}
	if got != want {
		t.Errorf("ClsnView = %+v, want %+v", got, want)
	}
}

// A box of a 640-wide character is half as large in the view: written in its
// own space, its ratio brings it to the view's.
func TestClsnView_ABoxOfAnotherLocalcoordIsScaled(t *testing.T) {
	got := ClsnView(air.ClsnBox{Left: 20, Top: -200, Right: 120, Bottom: -100}, match.FacingLeft, 100, 200, [2]float64{0.5, 0.5})
	want := ViewRect{X: 40, Y: 100, W: 50, H: 50}
	if got != want {
		t.Errorf("ClsnView = %+v, want %+v", got, want)
	}
}

// The engine scales a box by its character's size.xscale and size.yscale, apart.
func TestClsnView_TheTwoAxesAreScaledApart(t *testing.T) {
	got := ClsnView(air.ClsnBox{Left: -10, Top: -100, Right: 10, Bottom: 0}, match.FacingRight, 0, 0, [2]float64{0.5, 2})
	want := ViewRect{X: -5, Y: -200, W: 10, H: 200}
	if got != want {
		t.Errorf("ClsnView = %+v, want %+v", got, want)
	}
}
