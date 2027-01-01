package game

import (
	"math"
	"strings"
	"testing"

	"github.com/openkakutou/engine/v2"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/match"
)

// Ikemen GO draws the element an animation showed at the start of the tick:
// Animation.Action sets the draw index and then advances the element
// (anim.go:923-932), and the engine's counters are those of the tick's end
// (engine decision 054). So an animation 5 ticks old is drawn at its 4th tick,
// one that has not stepped yet at its first.
func TestShownTime_IsTheTickBeforeTheStep(t *testing.T) {
	for _, c := range []struct{ elapsed, want int }{{0, 0}, {1, 0}, {2, 1}, {17, 16}, {-3, 0}} {
		if got := ShownTime(c.elapsed); got != c.want {
			t.Errorf("ShownTime(%d) = %d, want %d", c.elapsed, got, c.want)
		}
	}
}

// Each kind is drawn at the time Ikemen GO draws it: a fighter and a helper with
// what the engine says they are drawn with (Context.Drawn) and a projectile (UpdateSprite, then Action, in
// cueDraw, char.go:3250-3275) at the tick before their step; an explod after its
// own update has stepped it (UpdateSprite in cueDraw after Explod.update,
// char.go:2260-2329), so at the time it has.
func TestDrawOrder_EachKindCarriesTheElementTimeIkemenGODrawsIt(t *testing.T) {
	m := drawnMatch(t)
	m.runtimes[0].Context.Drawn = evaluator.DrawnAnim{No: 0, Time: 16}
	helper := engine.Helper{}
	helper.Context.Drawn = evaluator.DrawnAnim{No: 7, Time: 4}
	m.runtimes[0].Helpers = []engine.Helper{helper}
	m.runtimes[1].Projectiles = []engine.Projectile{{Anim: 9, AnimTime: 2}}
	m.runtimes[1].Explods = []engine.Explod{{Anim: 11, AnimTime: 6}}
	got := map[DrawKind]Drawn{}
	for _, d := range m.DrawOrder(nil) {
		if d.Kind == DrawFighter && d.Slot != 0 {
			continue
		}
		got[d.Kind] = d
	}
	for _, c := range []struct {
		kind       DrawKind
		anim, time int
	}{{DrawFighter, 0, 16}, {DrawHelper, 7, 4}, {DrawProjectile, 9, 1}, {DrawExplod, 11, 6}} {
		if d := got[c.kind]; d.Anim != c.anim || d.AnimTime != c.time {
			t.Errorf("kind %d: animation %d at %d, want %d at %d", c.kind, d.Anim, d.AnimTime, c.anim, c.time)
		}
	}
}

// A thrown fighter (ChangeAnim2) plays its thrower's animation with its own
// sprites: they are drawn at its own size, the frame offsets at the thrower's
// (airOffsetFix, char.go:12941-12953).
func TestAnimOffsetFix_AnotherCharactersAnimationWithOwnSprites(t *testing.T) {
	own := sizeScales(t, "xscale = 0.5\nyscale = 0.6\n")
	other := sizeScales(t, "xscale = 2\nyscale = 3\n")
	ctx := &evaluator.Context{Consts: own, AnimSource: evaluator.AnimSource{Anim: 2}, AnimCharacter: evaluator.AnimCharacter{Consts: other, SpriteConsts: other}}
	if got := ctx.DrawScale(); !near2(got, [2]float64{0.5, 0.6}) {
		t.Errorf("DrawScale = %v, want its own 0.5 by 0.6", got)
	}
	// The offsets are scaled by the thrower's size over its own: 2 / 0.5 and 3 / 0.6.
	if got := AnimOffsetFix(ctx); !near2(got, [2]float64{4, 5}) {
		t.Errorf("AnimOffsetFix = %v, want 4 by 5", got)
	}
	ctx.AnimSource = evaluator.AnimSource{}
	if got := AnimOffsetFix(ctx); got != [2]float64{1, 1} {
		t.Errorf("AnimOffsetFix of its own animation = %v, want 1 by 1", got)
	}
}

// A 640-wide character's animation on a 320-wide one, with its own sprites: they
// are drawn at the 320-wide one's ratio, the frame offsets at the 640-wide one's.
func TestAnimOffsetFix_WideAnimationWithNarrowOwnSprites(t *testing.T) {
	wide := evaluator.DefaultConstantsAt(640, 480)
	narrow := evaluator.DefaultConstantsAt(320, 240)
	ctx := &evaluator.Context{Consts: narrow, AnimSource: evaluator.AnimSource{Anim: 2}, AnimCharacter: evaluator.AnimCharacter{Consts: wide}}
	if got := AnimOffsetFix(ctx); !near2(got, [2]float64{0.5, 0.5}) {
		t.Errorf("AnimOffsetFix = %v, want 0.5 (the 640-wide animation's ratio)", got)
	}
}

// A 640-wide character's sprites on a 320-wide fighter's own animation (ChangeAnim
// spriteplayerno): the sprites are drawn at the 640-wide ratio, 0.5 (v1.0.0). Draw
// keeps one start_scale in the offsets, so the body's offsets are at 0.5 too, fix 1;
// ShadowDraw cancels it, so the shadow's are at the fighter's own 1, fix 2.
func TestAnimOffsetFix_BorrowedSpritesWithOwnAnimation(t *testing.T) {
	wide := evaluator.DefaultConstantsAt(640, 480)
	narrow := evaluator.DefaultConstantsAt(320, 240)
	ctx := &evaluator.Context{Consts: narrow, AnimSource: evaluator.AnimSource{Sprites: 2}, AnimCharacter: evaluator.AnimCharacter{SpriteConsts: wide}}
	if got := ctx.DrawScale(); !near2(got, [2]float64{0.5, 0.5}) {
		t.Errorf("DrawScale = %v, want the sprites owner's 0.5", got)
	}
	if got := AnimOffsetFix(ctx); !near2(got, [2]float64{1, 1}) {
		t.Errorf("AnimOffsetFix = %v, want 1 (body offsets at the sprites' 0.5)", got)
	}
	if got := AnimShadowOffsetFix(ctx); !near2(got, [2]float64{2, 2}) {
		t.Errorf("AnimShadowOffsetFix = %v, want 2 (shadow offsets at 1 over the sprites' 0.5)", got)
	}
}

// Both borrowed, from two characters: the sprites at their owner's ratio, the
// offsets at the animation owner's (with the start_scale of the body's).
func TestAnimOffsetFix_BorrowedAnimationAndSprites(t *testing.T) {
	wide := evaluator.DefaultConstantsAt(640, 480)
	narrow := evaluator.DefaultConstantsAt(320, 240)
	ctx := &evaluator.Context{Consts: narrow, AnimSource: evaluator.AnimSource{Anim: 2, Sprites: 3}, AnimCharacter: evaluator.AnimCharacter{Consts: narrow, SpriteConsts: wide}}
	if got := AnimOffsetFix(ctx); !near2(got, [2]float64{1, 1}) {
		t.Errorf("AnimOffsetFix = %v, want 1", got)
	}
	if got := AnimShadowOffsetFix(ctx); !near2(got, [2]float64{2, 2}) {
		t.Errorf("AnimShadowOffsetFix = %v, want 2", got)
	}
	ctx.AnimCharacter.Consts = wide
	if got := AnimOffsetFix(ctx); !near2(got, [2]float64{0.5, 0.5}) {
		t.Errorf("AnimOffsetFix = %v, want 0.5", got)
	}
	if got := AnimShadowOffsetFix(ctx); !near2(got, [2]float64{1, 1}) {
		t.Errorf("AnimShadowOffsetFix = %v, want 1", got)
	}
}

// In a hit pause the fighter asks for its own animation and sprites again but still
// shows the picture it drew: a 640-wide character's. Its sprites are at 0.5, the body's
// offsets with them (fix 1), the shadow's at its own 1 (fix 2). The guard on what it asked
// for (v1.0.0 filmed: the shadow nearer the feet than ours) gave 1 by 1.
func TestAnimOffsetFix_FollowsThePictureStillDrawnNotTheOneAskedFor(t *testing.T) {
	wide := evaluator.DefaultConstantsAt(640, 480)
	narrow := evaluator.DefaultConstantsAt(320, 240)
	ctx := &evaluator.Context{Consts: narrow, Drawn: evaluator.DrawnAnim{SpriteConsts: wide}}
	if got := AnimOffsetFix(ctx); !near2(got, [2]float64{1, 1}) {
		t.Errorf("AnimOffsetFix = %v, want 1", got)
	}
	if got := AnimShadowOffsetFix(ctx); !near2(got, [2]float64{2, 2}) {
		t.Errorf("AnimShadowOffsetFix = %v, want 2 (shadow offsets at 1 over the picture's 0.5)", got)
	}
}

// Nothing borrowed: the offsets are drawn at the sprites' size, and the division gives exactly 1,
// not 1 within a rounding, whatever the size and the width. A size of 0 draws nothing: fix 0.
func TestAnimOffsetFix_IsExactlyOneWhenNothingIsBorrowed(t *testing.T) {
	for _, width := range []int{320, 427, 640, 1280} {
		for _, size := range []string{"", "xscale = 0.3\nyscale = 0.7\n", "xscale = 1.1\nyscale = 0.9\n"} {
			consts, err := evaluator.ParseConstantFilesAt(width, width*3/4, strings.NewReader("[Size]\n"+size))
			if err != nil {
				t.Fatal(err)
			}
			ctx := &evaluator.Context{Consts: consts}
			if got := AnimOffsetFix(ctx); got != [2]float64{1, 1} {
				t.Errorf("width %d size %q: AnimOffsetFix = %v, want exactly 1 by 1", width, size, got)
			}
			if got := AnimShadowOffsetFix(ctx); got != [2]float64{1, 1} {
				t.Errorf("width %d size %q: AnimShadowOffsetFix = %v, want exactly 1 by 1", width, size, got)
			}
		}
	}
	ctx := &evaluator.Context{Consts: sizeScales(t, "xscale = 0\n")}
	if got := AnimOffsetFix(ctx); got[0] != 0 {
		t.Errorf("AnimOffsetFix with size.xscale 0 = %v, want 0 along x (nothing drawn)", got)
	}
}

// A hit spark made with the attacker's own sprites is sized by the attacker's own
// character even while the attacker shows another's sprites (explod, v1.0.0,
// char.go:11516-11535, 2226-2230). Only the player's context is passed.
func TestSparkSourceOf_TheAttackersOwnRatioWhateverItShows(t *testing.T) {
	wide := evaluator.DefaultConstantsAt(640, 480)
	narrow := evaluator.DefaultConstantsAt(320, 240)
	ctx := &evaluator.Context{Consts: narrow, AnimSource: evaluator.AnimSource{Sprites: 2}, AnimCharacter: evaluator.AnimCharacter{SpriteConsts: wide}}
	if got := sparkSourceOf(ctx).DrawScl; got != 1 {
		t.Errorf("DrawScl = %v, want the attacker's own 1 (not the sprites' 0.5)", got)
	}
}

func near2(a, b [2]float64) bool {
	return math.Abs(a[0]-b[0]) < 1e-5 && math.Abs(a[1]-b[1]) < 1e-5
}

var _ = match.FacingRight

// A helper is drawn as a player is: with the type and alpha of its Trans
// controller (a `trans = addalpha` feather is added, its black pixels not
// shown), and not at all while it asserts invisible. Both read one rule, a
// context's: Ikemen GO draws them with the same Char.cueDraw (char.go:13489-13650).
func TestDrawOrder_AFighterAndAHelperCarryTheirTransAndInvisibility(t *testing.T) {
	m := drawnMatch(t)
	m.runtimes[0].Context.Trans, m.runtimes[0].Context.TransAlpha = "add", [2]int{255, 128}
	helper := engine.Helper{}
	helper.Context.Trans, helper.Context.TransAlpha = "addalpha", [2]int{256, 256}
	hidden := engine.Helper{}
	if err := hidden.Context.Asserted.Set("invisible", true); err != nil {
		t.Fatal(err)
	}
	m.runtimes[0].Helpers = []engine.Helper{helper, hidden}
	var fighter Drawn
	helpers := make([]Drawn, 2)
	for _, d := range m.DrawOrder(nil) {
		switch {
		case d.Kind == DrawFighter && d.Slot == 0:
			fighter = d
		case d.Kind == DrawHelper:
			helpers[d.Index] = d
		}
	}
	if fighter.Trans != "add" || fighter.TransAlpha != [2]int{255, 128} || fighter.Hidden {
		t.Errorf("fighter = trans %q %v hidden %v, want add 255,128 shown", fighter.Trans, fighter.TransAlpha, fighter.Hidden)
	}
	if helpers[0].Trans != "addalpha" || helpers[0].TransAlpha != [2]int{256, 256} || helpers[0].Hidden {
		t.Fatalf("helpers = %+v, want an addalpha one", helpers)
	}
	if !helpers[1].Hidden {
		t.Error("a helper asserting invisible is drawn")
	}
}
