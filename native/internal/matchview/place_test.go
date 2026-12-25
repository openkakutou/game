package matchview

import (
	"math"
	"testing"

	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/match"
	"github.com/openkakutou/game/native/internal/game"
)

// A zoom scales a point about its pivot, then the shake moves it down: the
// quad's corners are the ones the painter draws, nothing is left for it to do.
func TestProjection_ZoomsAboutThePivotThenShifts(t *testing.T) {
	p := projection{zoom: 2, zoomX: 160, zoomY: 100, shiftY: 3}
	got := p.quad(box(0, 0, 10, 10))
	want := [4][2]float32{{-160, -97}, {-140, -97}, {-140, -77}, {-160, -77}}
	if got != want {
		t.Errorf("quad = %v, want %v", got, want)
	}
}

func TestProjection_WithoutZoomOnlyShifts(t *testing.T) {
	p := projection{shiftY: -2.5}
	got := p.quad(box(10, 20, 30, 40))
	want := [4][2]float32{{10, 17.5}, {30, 17.5}, {30, 37.5}, {10, 37.5}}
	if got != want {
		t.Errorf("quad = %v, want %v", got, want)
	}
}

// A zoom of 1 is no zoom, however far the pivot is.
func TestProjection_AZoomOfOneLeavesThePointsAlone(t *testing.T) {
	p := projection{}
	p.zoomAbout(1, 160, 200)
	if got := p.quad(box(1, 2, 3, 4)); got != box(1, 2, 3, 4) {
		t.Errorf("quad = %v, want it unchanged", got)
	}
}

func TestTurned_TurnsCounterClockwiseOnScreen(t *testing.T) {
	got := turned(box(0, 0, 10, 0), 0, 0, 90)
	// The right-hand corner (10, 0) goes up (y points down): (0, -10).
	if math.Abs(float64(got[1][0])) > 1e-4 || math.Abs(float64(got[1][1])+10) > 1e-4 {
		t.Errorf("corner (10, 0) turned 90 degrees = %v, want (0, -10)", got[1])
	}
}

// char.go:13533-13540: an AngleDraw turns and scales the drawing, its angle
// negated facing left; without one the context draws at its own size.
func TestAngleDrawn(t *testing.T) {
	c := evaluator.Context{AngleDraw: true, Angle: 30, AngleDrawScale: [2]float64{2, 1}}
	if at := angleDrawn(match.Position{}, match.FacingRight, &c); at.angle != 30 || at.scale != [2]float64{2, 1} {
		t.Errorf("facing right: %+v", at)
	}
	if at := angleDrawn(match.Position{}, match.FacingLeft, &c); at.angle != -30 {
		t.Errorf("facing left: angle %v, want -30", at.angle)
	}
	c.AngleDraw = false
	if at := angleDrawn(match.Position{}, match.FacingRight, &c); at.angle != 0 || at.scale != [2]float64{1, 1} {
		t.Errorf("no AngleDraw: %+v", at)
	}
}

// engine docs/localcoord.md: a helper of a 640-wide character stands at its
// position times 0.5 and is drawn with its animation's ratio, 0.5; a
// projectile's own ratio places and sizes it alike.
func TestAngleDrawn_PlacesAHelperInTheCommonSpaceAtItsCharactersSize(t *testing.T) {
	ctx := &evaluator.Context{Consts: evaluator.DefaultConstantsAt(640, 480)}
	got := angleDrawn(match.Position{X: 100, Y: 40}, match.FacingRight, ctx)
	want := placed{pos: match.Position{X: 50, Y: 20}, facing: match.FacingRight, scale: [2]float64{0.5, 0.5}}
	if got.pos != want.pos || got.facing != want.facing || got.scale != want.scale || got.angle != want.angle {
		t.Errorf("placed = %+v, want %+v", got, want)
	}
}

func TestAngleDrawn_AnAngleDrawScalesAndTurnsOnTopOfTheCharactersSize(t *testing.T) {
	ctx := &evaluator.Context{Consts: evaluator.DefaultConstantsAt(640, 480), AngleDraw: true, AngleDrawScale: [2]float64{2, 3}, Angle: 30}
	got := angleDrawn(match.Position{}, match.FacingLeft, ctx)
	if got.scale != [2]float64{1, 1.5} || got.angle != -30 {
		t.Errorf("scale %v angle %v, want 1,1.5 and -30 (facing left)", got.scale, got.angle)
	}
}

func TestUnscaled_DrawsWithTheRatioItIsGiven(t *testing.T) {
	got := unscaled(match.Position{X: 1}, match.FacingLeft, [2]float64{0.375, 0.5})
	if got.scale != [2]float64{0.375, 0.5} || got.pos.X != 1 {
		t.Errorf("placed = %+v, want size 0.375 by 0.5", got)
	}
}

// The stage is drawn half dark during a darkening SuperPause (Ikemen GO's
// superbrightness 0.5), else not at all.
func TestSuperDarkness(t *testing.T) {
	cases := []struct {
		s    match.MatchState
		want float32
	}{
		{match.MatchState{SuperTime: 10, SuperDarken: true}, 0.5},
		{match.MatchState{SuperTime: 10}, 0},
		{match.MatchState{SuperDarken: true}, 0},
	}
	for _, c := range cases {
		if got := superDarkness(c.s); got != c.want {
			t.Errorf("%+v: %v, want %v", c.s, got, c.want)
		}
	}
}

func TestFighterDrawn(t *testing.T) {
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

// The engine's Y points up: a fighter 30 units in the air is drawn 30 view
// pixels above the ground line.
func TestFighterScreenY_AirborneIsAboveTheGround(t *testing.T) {
	if got := fighterScreenY(180, 30); got != 150 {
		t.Errorf("y 30 over ground 180 = %v, want 150", got)
	}
	if got := fighterScreenY(180, 0); got != 180 {
		t.Errorf("on the ground = %v, want 180", got)
	}
}

// An additive frame adds; an addalpha whose two weights are not each other's
// complement first darkens what is behind by the destination weight.
func TestLookOf(t *testing.T) {
	if l := lookOf("", [2]int{}, "A", game.Tint{}); l.blend != game.BlendAdd || l.alpha != 1 || l.darkens {
		t.Errorf("additive frame: %+v", l)
	}
	l := lookOf("addalpha", [2]int{256, 30}, "", game.Tint{})
	if !l.darkens || l.backdrop != float32(30)/255 || l.blend != game.BlendAdd {
		t.Errorf("addalpha 256,30: %+v, want a backdrop pass of 30/255 then an add", l)
	}
	if l := lookOf("addalpha", [2]int{128, 128}, "", game.Tint{}); l.darkens {
		t.Errorf("complementary addalpha is one pass: %+v", l)
	}
}

// A frame's own blend is read as Ikemen GO reads it (anim.go:96-160): a plain S
// subtracts the sprite, AS56D256 adds it at 56/255 over a backdrop kept whole,
// AS128D128 at its source alpha over what is behind, A1 adds it over half the
// backdrop.
func TestLookOf_ReadsTheSourceAndDestinationOfTheFramesBlend(t *testing.T) {
	if l := lookOf("", [2]int{}, "S", game.Tint{}); l.blend != game.BlendSub || l.alpha != 1 || l.darkens {
		t.Errorf("S: %+v, want a subtraction at full weight", l)
	}
	l := lookOf("", [2]int{}, "AS56D256", game.Tint{})
	if l.blend != game.BlendAdd || l.alpha != float32(56)/255 || !l.darkens || l.backdrop != 1 {
		t.Errorf("AS56D256: %+v, want an add at 56/255 over the whole backdrop", l)
	}
	if l := lookOf("", [2]int{}, "AS128D127", game.Tint{}); l.blend != game.BlendNormal || l.alpha != float32(128)/255 || l.darkens {
		t.Errorf("AS128D127: %+v, want one pass at 128/255", l)
	}
	l = lookOf("", [2]int{}, "A1", game.Tint{})
	if l.blend != game.BlendAdd || l.alpha != 1 || !l.darkens || l.backdrop != float32(128)/255 {
		t.Errorf("A1: %+v, want an add over half the backdrop", l)
	}
	if l := lookOf("", [2]int{}, "A", game.Tint{}); l.blend != game.BlendAdd || l.darkens {
		t.Errorf("A: %+v, want a plain add", l)
	}
}
