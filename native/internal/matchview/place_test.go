package matchview

import (
	"math"
	"testing"

	"github.com/openkakutou/character/air"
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

// The scale Ikemen GO's camera drifts to on a stage that does not zoom (0.9999995) does not shift a sprite.
func TestProjection_TheCamerasRoundingOfOneLeavesThePointsAlone(t *testing.T) {
	p := projection{}
	p.zoomAbout(float32(0.9999995231628418), 160, 200)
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
	if at := angleDrawn(match.Position{}, match.FacingRight, &c, c.DrawScale()); at.angle != 30 || at.scale != [2]float64{2, 1} {
		t.Errorf("facing right: %+v", at)
	}
	if at := angleDrawn(match.Position{}, match.FacingLeft, &c, c.DrawScale()); at.angle != -30 {
		t.Errorf("facing left: angle %v, want -30", at.angle)
	}
	c.AngleDraw = false
	if at := angleDrawn(match.Position{}, match.FacingRight, &c, c.DrawScale()); at.angle != 0 || at.scale != [2]float64{1, 1} {
		t.Errorf("no AngleDraw: %+v", at)
	}
}

// engine docs/localcoord.md: a helper of a 640-wide character stands at its
// position times 0.5 and is drawn with its animation's ratio, 0.5; a
// projectile's own ratio places and sizes it alike.
func TestAngleDrawn_PlacesAHelperInTheCommonSpaceAtItsCharactersSize(t *testing.T) {
	ctx := &evaluator.Context{Consts: evaluator.DefaultConstantsAt(640, 480)}
	got := angleDrawn(match.Position{X: 50, Y: 20}, match.FacingRight, ctx, ctx.DrawScale())
	want := placed{pos: match.Position{X: 50, Y: 20}, facing: match.FacingRight, scale: [2]float64{0.5, 0.5}}
	if got.pos != want.pos || got.facing != want.facing || got.scale != want.scale || got.angle != want.angle {
		t.Errorf("placed = %+v, want %+v", got, want)
	}
}

func TestAngleDrawn_AnAngleDrawScalesAndTurnsOnTopOfTheCharactersSize(t *testing.T) {
	ctx := &evaluator.Context{Consts: evaluator.DefaultConstantsAt(640, 480), AngleDraw: true, AngleDrawScale: [2]float64{2, 3}, Angle: 30}
	got := angleDrawn(match.Position{}, match.FacingLeft, ctx, ctx.DrawScale())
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

// withBlend is a frame with nothing but a blend, as it is drawn.
func withBlend(blend string) game.ShownFrame {
	fr, _ := game.ShownFrameOf([]air.Animation{{Frames: []air.Frame{{Time: -1, Blend: air.BlendMode(blend)}}}}, 0, 0)
	return fr
}

// A look has the passes of game.SpritePasses: a frame's own blend when no type is given, the type's alphas otherwise,
// the palette effect kept for the sprite's own pass.
func TestLookOf(t *testing.T) {
	tint := game.Tint{On: true}
	l := lookOf("", [2]int{}, withBlend("A1"), tint)
	if l.passes.Count != 2 || l.passes.Passes[0].Shade != game.PassBlack || l.passes.Passes[1].Blend != game.BlendAdd || !l.tint.On {
		t.Errorf("A1: %+v, want a black pass then an add, tinted", l)
	}
	l = lookOf("addalpha", [2]int{64, 100}, withBlend("A"), game.Tint{})
	want := game.LayerPass{Shade: game.PassSprite, Blend: game.BlendAdd, Weight: 64.0 / 255}
	if l.passes.Count != 2 || l.passes.Passes[1] != want {
		t.Errorf("addalpha 64,100 over an A frame: %+v, want an add at 64/255 (the frame's blend is ignored)", l)
	}
	l = lookOf("", [2]int{}, withBlend(""), game.Tint{})
	if l.passes.Count != 1 || l.passes.Passes[0] != (game.LayerPass{Shade: game.PassSprite, Blend: game.BlendNormal, Weight: 1}) {
		t.Errorf("plain frame: %+v, want one plain pass", l)
	}
}
