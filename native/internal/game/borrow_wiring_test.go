package game

import (
	"math"
	"testing"

	"github.com/openkakutou/character/air"
	"github.com/openkakutou/engine/v2"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/engine/v2/match"
	"github.com/openkakutou/stage"
)

// borrowing makes the fighter or helper of ctx show, and have drawn, the sprites of the player number sprites (slot + 1),
// whose constants are of.
func borrowing(ctx *evaluator.Context, sprites int, of *evaluator.Constants) {
	ctx.AnimSource = evaluator.AnimSource{Sprites: sprites}
	ctx.AnimCharacter = evaluator.AnimCharacter{SpriteConsts: of}
	ctx.Drawn = evaluator.DrawnAnim{No: 0, Time: 0, Source: ctx.AnimSource, SpriteConsts: of}
}

// offsetOf gives every frame of the animation 0 of slot the AIR offset x.
func offsetOf(m *Match, slot int, x int) {
	anims := m.fighterAnims[slot]
	for i := range anims {
		if anims[i].Number != 0 {
			continue
		}
		frames := make([]air.Frame, len(anims[i].Frames))
		copy(frames, anims[i].Frames)
		for j := range frames {
			frames[j].X = x
		}
		anims[i].Frames = frames
	}
}

// twoWidths is a match of kfm twice, the second in a 640-wide space, with a stage that casts a shadow and a reflection of
// the same size. The first fighter and a helper of it borrow the sprites of the second when borrow is set.
func twoWidths(t *testing.T, borrow bool) *Match {
	t.Helper()
	a, b := kfmPair(t)
	b.Program = b.Program.WithLocalcoord(640, 480)
	fx := stage.FighterImage{Intensity: 96, XScale: 1, YScale: 1, YDelta: 1}
	m, err := NewMatch(a, b, shadowStage(fx, stage.Reflection{FighterImage: fx}), Setup{Rounds: 1})
	if err != nil {
		t.Fatal(err)
	}
	helper := engine.Helper{Serial: 1}
	helper.Context.Consts = m.FighterContext(0).Consts
	helper.Context.HeldPos = match.Position{X: 20}
	m.runtimes[0].Helpers = []engine.Helper{helper}
	if borrow {
		wide := m.FighterContext(1).Consts
		borrowing(m.FighterContext(0), 2, wide)
		borrowing(&m.runtimes[0].Helpers[0].Context, 2, wide)
	}
	return m
}

// castsOf gives the reflection and the shadow of the fighter and of the helper, when its frames are offset by offset.
func castsOf(t *testing.T, m *Match, offset int) (reflection, shadow [2]Cast) {
	t.Helper()
	offsetOf(m, 0, offset)
	seen := 0
	for _, c := range m.Casts(nil) {
		if c.Owner != 0 {
			continue
		}
		index := 0
		if c.Helper {
			index = 1
		}
		if c.Kind == CastReflection {
			reflection[index] = c
		} else {
			shadow[index] = c
		}
		seen++
	}
	if seen != 4 {
		t.Fatalf("%d casts of the first fighter and its helper, want 4", seen)
	}
	return reflection, shadow
}

func widthOf(c Cast) float64 { return math.Abs(c.Corners[1][0] - c.Corners[0][0]) }

func shiftOf(a, b Cast) float64 { return math.Abs(b.Corners[0][0] - a.Corners[0][0]) }

// A fighter and a helper that borrow the sprites of a character of another width cast them at the size of that character,
// the body's offsets and the reflection's with it, and the shadow's at their own (v1.0.0, anim.go:1066-1068: ShadowDraw
// cancels what Draw keeps of the sprites' start_scale): here 640 wide over 320, the body and the reflection are half of
// what it would be if not borrowed, and so are their offsets, the shadow's offsets are not.
func TestCasts_BorrowedSpritesAreCastAtTheirOwnersSizeWithTheBodysOffsetsAndTheShadowsOwn(t *testing.T) {
	ownReflection, ownShadow := castsOf(t, twoWidths(t, false), 0)
	movedReflection, movedShadow := castsOf(t, twoWidths(t, false), 40)
	m := twoWidths(t, true)
	reflection, shadow := castsOf(t, m, 0)
	borrowedReflection, borrowedShadow := castsOf(t, m, 40)
	for i, who := range []string{"fighter", "helper"} {
		baseShift := shiftOf(ownReflection[i], movedReflection[i])
		if baseShift == 0 || !near(shiftOf(ownShadow[i], movedShadow[i]), baseShift) {
			t.Fatalf("%s: offsets move the reflection by %v and the shadow by %v when not borrowing, want the same, not 0", who, baseShift, shiftOf(ownShadow[i], movedShadow[i]))
		}
		for kind, c := range map[string][2]Cast{"reflection": reflection, "shadow": shadow} {
			base := ownReflection[i]
			if kind == "shadow" {
				base = ownShadow[i]
			}
			if !near(widthOf(c[i]), widthOf(base)/2) {
				t.Errorf("%s %s: %v wide, want half of the %v it is not borrowing", who, kind, widthOf(c[i]), widthOf(base))
			}
		}
		if got := shiftOf(reflection[i], borrowedReflection[i]); !near(got, baseShift/2) {
			t.Errorf("%s reflection: offsets move it by %v, want half of %v (at the sprites' 0.5)", who, got, baseShift)
		}
		if got := shiftOf(shadow[i], borrowedShadow[i]); !near(got, baseShift) {
			t.Errorf("%s shadow: offsets move it by %v, want %v (at the fighter's own 1)", who, got, baseShift)
		}
	}
}

// The draw order carries what the drawing needs of a fighter and a helper that show another character's animation or
// sprites: the helper its size, both the fix of their frames' offsets. 640-wide animation on 320-wide own sprites: the
// sprites at 1 and the offsets at 0.5; 640-wide sprites and own animation: the sprites at 0.5, the body's offsets with them.
func TestDrawOrder_CarriesTheSizeAndTheOffsetFixOfWhatIsBorrowed(t *testing.T) {
	for _, c := range []struct {
		name              string
		source            evaluator.AnimSource
		animFrom, spriteF bool
		scale, fix        [2]float64
	}{
		{"its own sprites", evaluator.AnimSource{Anim: 2}, true, false, [2]float64{1, 1}, [2]float64{0.5, 0.5}},
		{"its own animation", evaluator.AnimSource{Sprites: 2}, false, true, [2]float64{0.5, 0.5}, [2]float64{1, 1}},
	} {
		m := twoWidths(t, false)
		wide := m.FighterContext(1).Consts
		for _, ctx := range []*evaluator.Context{m.FighterContext(0), &m.runtimes[0].Helpers[0].Context} {
			ctx.AnimSource = c.source
			ctx.AnimCharacter = evaluator.AnimCharacter{}
			ctx.Drawn = evaluator.DrawnAnim{Source: c.source}
			if c.animFrom {
				ctx.AnimCharacter.Consts = wide
			}
			if c.spriteF {
				ctx.AnimCharacter.SpriteConsts, ctx.Drawn.SpriteConsts = wide, wide
			}
		}
		for _, d := range m.DrawOrder(nil) {
			if d.Slot != 0 || (d.Kind != DrawFighter && d.Kind != DrawHelper) {
				continue
			}
			if !near2(d.OffsetFix, c.fix) {
				t.Errorf("%s, kind %d: offsets fixed by %v, want %v", c.name, d.Kind, d.OffsetFix, c.fix)
			}
			if d.Kind == DrawHelper && !near2(d.Scale, c.scale) {
				t.Errorf("%s, helper: drawn at %v, want %v", c.name, d.Scale, c.scale)
			}
		}
		if _, _, scale := m.FighterSpot(0); !near2(scale, c.scale) {
			t.Errorf("%s, fighter: drawn at %v, want %v", c.name, scale, c.scale)
		}
	}
}

// A hit spark of the attacker's own sprites is the attacker's own character's, at its own ratio, even in the tick it
// shows the sprites of a 640-wide character (v1.0.0, char.go:11516-11535, 2226-2230). The attacker here is 320 wide.
func TestMatch_ASparkOfTheAttackersOwnSpritesIsAtItsOwnRatioWhileItBorrows(t *testing.T) {
	const borrows = `
[Statedef -2]
[State -2, borrows the sprites of player 1 when the blow starts]
type = ChangeAnim
trigger1 = StateNo >= 200 && StateNo < 1000 && Time = 1
value = Anim
spriteplayerno = 1
ignorehitpause = 1
`
	a, b := kfmWith(t, "", ""), kfmWith(t, "", borrows)
	a.Program = a.Program.WithLocalcoord(640, 480)
	m, err := NewMatch(a, b, wideStage(), Setup{Rounds: 1})
	if err != nil {
		t.Fatal(err)
	}
	untilFight(t, m)
	// 40 apart in the common space: the first at -20, in its own 640-wide space -40; the second at 20.
	for slot, x := range []float64{-40, 20} {
		m.State.Fighters[slot].Position.X = x
		m.runtimes[slot].Context.Position.X = x
	}
	for i := range 60 {
		in := [2]input.TickInput{}
		if i == 0 {
			in[1] = input.TickInput{Buttons: map[string]bool{"a": true}}
		}
		if err := m.Step(in); err != nil {
			t.Fatal(err)
		}
		if len(m.Sparks.Live) == 0 {
			continue
		}
		if got := m.FighterContext(1).DrawScl(); got != 0.5 {
			t.Fatalf("the attacker is drawn at %v when it hits, want the 640-wide sprites' 0.5", got)
		}
		if got := m.Sparks.Live[0]; got.Slot != 1 || got.DrawScl != 1 || got.Scl != 1 {
			t.Errorf("spark %+v, want the attacker's own ratio 1 and 1", got)
		}
		return
	}
	t.Fatal("the attacker never showed a spark")
}

// A ghost of a fighter that shows the 3D model of a 640-wide character is recorded at that model's ratio, 0.5, and not at
// the 1 of the fighter's own sprites: the body, its picture and its casts take the same size (DrawnSize).
func TestAfterImage_AGhostOfAThreeDBodyIsAtTheRatioOfItsModelsOwner(t *testing.T) {
	m, _ := modelMatch(t)
	untilFight(t, m)
	m.runtimes[0].Context.Consts = evaluator.DefaultConstantsAt(640, 480)
	m.runtimes[1].Context.AnimSource = evaluator.AnimSource{Anim: 1}
	m.AfterImages[1].Start(aiEvent("AfterImage", map[string][]float64{"time": {-1}, "length": {8}, "framegap": {1}}), true)
	for range 3 {
		if err := m.Step([2]input.TickInput{}); err != nil {
			t.Fatal(err)
		}
	}
	if anim := m.DrawnAnim(1); anim.Owner != 0 {
		t.Fatalf("the second fighter shows the animation of slot %d, want the mannequin's, 0", anim.Owner)
	}
	ghosts := m.Ghosts(1, nil)
	if len(ghosts) == 0 {
		t.Fatal("no ghost")
	}
	if got := ghosts[0].Scale; !near2(got, [2]float64{0.5, 0.5}) {
		t.Errorf("ghost drawn at %v, want 0.5 by 0.5 (the model's owner's ratio)", got)
	}
}

// A helper that shows the 3D model of a 640-wide character is drawn at that model's ratio, 0.5 (the size the view draws it
// at is Drawn.Scale), as its cast is, and not at the 1 of the sprites it is drawn with; a 2D frame keeps its own size.
func TestDrawOrder_AThreeDHelperIsAtTheRatioOfItsModelsOwner(t *testing.T) {
	m, _ := modelMatch(t)
	m.runtimes[0].Context.Consts = evaluator.DefaultConstantsAt(640, 480)
	helper := engine.Helper{Serial: 1}
	helper.Context.Consts = m.FighterContext(1).Consts
	helper.Context.Drawn = evaluator.DrawnAnim{No: 0, Source: evaluator.AnimSource{Anim: 1}}
	m.runtimes[1].Helpers = []engine.Helper{helper}
	scale := func() [2]float64 {
		for _, d := range m.DrawOrder(nil) {
			if d.Kind == DrawHelper {
				return d.Scale
			}
		}
		t.Fatal("no helper drawn")
		return [2]float64{}
	}
	if got := scale(); !near2(got, [2]float64{0.5, 0.5}) {
		t.Errorf("a helper showing the mannequin's model is drawn at %v, want 0.5 by 0.5", got)
	}
	m.runtimes[1].Helpers[0].Context.Drawn = evaluator.DrawnAnim{No: 0}
	if got := scale(); !near2(got, [2]float64{1, 1}) {
		t.Errorf("a helper showing its own 2D animation is drawn at %v, want 1 by 1", got)
	}
}
