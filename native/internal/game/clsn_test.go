package game

import (
	"testing"

	"github.com/openkakutou/character/air"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/hitdetect"
	"github.com/openkakutou/engine/v2/match"
)

// A box is relative to the fighter's feet, Y pointing down: facing right it
// sits where it is written.
func TestClsnView_FacingRightKeepsTheBoxWhereItIsWritten(t *testing.T) {
	got := ClsnView(hitdetect.Edges{Left: -16, Top: -165, Right: 16, Bottom: 0}, match.FacingRight, 100, 200, [2]float64{1, 1})
	want := ViewRect{X: 84, Y: 35, W: 32, H: 165}
	if got != want {
		t.Errorf("ClsnView = %+v, want %+v", got, want)
	}
}

// Facing left the engine mirrors the box around the fighter: an attack box
// reaching 60 units in front lies 60 units to the left.
func TestClsnView_FacingLeftMirrorsTheBoxAroundTheFighter(t *testing.T) {
	got := ClsnView(hitdetect.Edges{Left: 10, Top: -120, Right: 60, Bottom: -100}, match.FacingLeft, 100, 200, [2]float64{1, 1})
	want := ViewRect{X: 40, Y: 80, W: 50, H: 20}
	if got != want {
		t.Errorf("ClsnView = %+v, want %+v", got, want)
	}
}

// A box written with its corners the other way round is the same rectangle.
func TestClsnView_AcceptsCornersInEitherOrder(t *testing.T) {
	got := ClsnView(hitdetect.Edges{Left: 16, Top: 0, Right: -16, Bottom: -165}, match.FacingRight, 100, 200, [2]float64{1, 1})
	want := ViewRect{X: 84, Y: 35, W: 32, H: 165}
	if got != want {
		t.Errorf("ClsnView = %+v, want %+v", got, want)
	}
}

// A box of a 640-wide character is half as large in the view: written in its
// own space, its ratio brings it to the view's.
func TestClsnView_ABoxOfAnotherLocalcoordIsScaled(t *testing.T) {
	got := ClsnView(hitdetect.Edges{Left: 20, Top: -200, Right: 120, Bottom: -100}, match.FacingLeft, 100, 200, [2]float64{0.5, 0.5})
	want := ViewRect{X: 40, Y: 100, W: 50, H: 50}
	if got != want {
		t.Errorf("ClsnView = %+v, want %+v", got, want)
	}
}

// The engine scales a box by its character's size.xscale and size.yscale, apart.
func TestClsnView_TheTwoAxesAreScaledApart(t *testing.T) {
	got := ClsnView(hitdetect.Edges{Left: -10, Top: -100, Right: 10, Bottom: 0}, match.FacingRight, 0, 0, [2]float64{0.5, 2})
	want := ViewRect{X: -5, Y: -200, W: 10, H: 200}
	if got != want {
		t.Errorf("ClsnView = %+v, want %+v", got, want)
	}
}

// The boxes a fighter is tested with are the ones drawn: a TransformClsn scales and turns them, turned around the fighter's
// place and the other way when it faces left (DebugClsn.Add and cueDebugDraw, v1.0.0, char.go:170-190, 12685).
func TestClsnBoxes_FollowATransformClsn(t *testing.T) {
	ctx := &evaluator.Context{Consts: evaluator.DefaultConstantsAt(320, 240)}
	ctx.ClsnChanges = evaluator.ClsnChanges{ScaleMul: [2]float64{2, 3}, Scaled: true, Angle: 30}
	ctx.RefreshClsnScale()
	boxes := []air.ClsnBox{{Left: -10, Top: -20, Right: 10, Bottom: 0}}
	got := ClsnBoxes(nil, ctx, boxes, 2, match.FacingRight, 100, 200)
	want := ClsnShape{Rect: ViewRect{X: 80, Y: 140, W: 40, H: 60}, Angle: 30, Centre: [2]float64{100, 200}}
	if len(got) != 1 || got[0] != want {
		t.Errorf("facing right: %+v, want %+v", got, want)
	}
	got = ClsnBoxes(nil, ctx, boxes, 2, match.FacingLeft, 100, 200)
	want.Angle = -30
	if len(got) != 1 || got[0] != want {
		t.Errorf("facing left: %+v, want %+v", got, want)
	}
}

// An OverrideClsn changes, adds or takes away the boxes of a group only.
func TestClsnBoxes_FollowAnOverrideClsn(t *testing.T) {
	ctx := &evaluator.Context{Consts: evaluator.DefaultConstantsAt(320, 240)}
	ctx.ClsnChanges.Overrides = []evaluator.ClsnOverride{{Group: 2, Index: 0, Rect: [4]float64{-5, -50, 5, 0}}, {Group: 1, Index: -1}}
	boxes := []air.ClsnBox{{Left: -10, Top: -20, Right: 10, Bottom: 0}}
	got := ClsnBoxes(nil, ctx, boxes, 2, match.FacingRight, 100, 200)
	if len(got) != 1 || got[0].Rect != (ViewRect{X: 95, Y: 150, W: 10, H: 50}) {
		t.Errorf("group 2: %+v, want the box the override wrote", got)
	}
	if got := ClsnBoxes(nil, ctx, boxes, 1, match.FacingRight, 100, 200); len(got) != 0 {
		t.Errorf("group 1: %+v, want none", got)
	}
}
