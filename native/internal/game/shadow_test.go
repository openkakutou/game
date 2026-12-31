package game

import (
	"math"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/openkakutou/character/air"
	"github.com/openkakutou/engine/v2"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/match"
	"github.com/openkakutou/stage"
)

// A 40 by 80 sprite with its axis at the feet, standing at x 100 on the ground.
func TestSpriteCorners_AFighterStandingOnTheGround(t *testing.T) {
	c := SpriteCorners(stillFrame(air.Frame{}), SpriteSize{W: 40, H: 80, MirrorW: 40, AxisX: 20, AxisY: 80}, match.FacingRight, [2]float64{1, 1}, 0, 100, 0, [2]float64{1, 1})
	want := [4][2]float64{{80, -80}, {120, -80}, {120, 0}, {80, 0}}
	if c != want {
		t.Errorf("corners = %v, want %v", c, want)
	}
}

func TestSpriteCorners_FacingLeftSwapsTheTextureCornersAndScaleAndAngleTurnAboutTheAnchor(t *testing.T) {
	c := SpriteCorners(stillFrame(air.Frame{}), SpriteSize{W: 40, H: 80, MirrorW: 40, AxisX: 10, AxisY: 80}, match.FacingLeft, [2]float64{2, 1}, 0, 100, 0, [2]float64{1, 1})
	// Facing left the axis is 30 from the sprite's right edge: the sprite spans x 40..120 at scale 2... from 100-60 to 100+20.
	want := [4][2]float64{{120, -80}, {40, -80}, {40, 0}, {120, 0}}
	if c != want {
		t.Errorf("left corners = %v, want %v", c, want)
	}
	r := SpriteCorners(stillFrame(air.Frame{}), SpriteSize{W: 40, H: 80, MirrorW: 40, AxisX: 20, AxisY: 80}, match.FacingRight, [2]float64{1, 1}, 90, 100, 0, [2]float64{1, 1})
	// A quarter turn counter-clockwise: the sprite's top (80 above the anchor) is now to the left.
	if !near(r[0][0], 20) || !near(r[0][1], 20) || !near(r[2][0], 100) || !near(r[2][1], -20) {
		t.Errorf("turned corners = %v", r)
	}
}

func TestImageSpot_ShadowIsTheSpriteUpsideDownBelowTheFeetAtTheStagesScale(t *testing.T) {
	body := SpriteCorners(stillFrame(air.Frame{}), SpriteSize{W: 40, H: 80, MirrorW: 40, AxisX: 20, AxisY: 80}, match.FacingRight, [2]float64{1, 1}, 0, 100, 0, [2]float64{1, 1})
	// The default shadow (y scale 0.4) of a fighter on the ground.
	got := imageSpot{ax: 100, ay: 0, xscale: 1, yscale: 0.4}.laid(body, 100, 0)
	want := [4][2]float64{{80, 32}, {120, 32}, {120, 0}, {80, 0}}
	for i := range want {
		if !near(got[i][0], want[i][0]) || !near(got[i][1], want[i][1]) {
			t.Fatalf("corners = %v, want %v", got, want)
		}
	}
}

// The stage's xshear slants the image from the ground up, whatever its y scale
// (src/anim.go:1620-1689 @ v1.0.0): a row 80 above the feet goes 0.5 * 80 to
// the left, and a body in the air is slanted from the ground, not from its feet.
func TestImageSpot_AStagesXShearSlantsTheShadowFromTheGround(t *testing.T) {
	body := SpriteCorners(stillFrame(air.Frame{}), SpriteSize{W: 40, H: 80, MirrorW: 40, AxisX: 20, AxisY: 80}, match.FacingRight, [2]float64{1, 1}, 0, 100, -10, [2]float64{1, 1})
	for _, yscale := range []float64{0.4, -0.4} {
		got := imageSpot{ax: 100, ay: 4, xscale: 1, yscale: yscale, shear: 0.5, slantScale: 1, above: 10}.laid(body, 100, -10)
		for i, want := range []float64{80 - 45, 120 - 45, 120 - 5, 80 - 5} {
			if !near(got[i][0], want) {
				t.Errorf("y scale %v: corner %d at x %v, want %v", yscale, i, got[i][0], want)
			}
		}
	}
}

// A reflection slants by its height on the screen (anim.go:1909 @ v1.0.0): at a y scale of 0.5 the same row goes half as
// far, the height of the feet over the ground counting whole.
func TestImageSpot_AReflectionSlantsByItsScaledHeight(t *testing.T) {
	body := SpriteCorners(stillFrame(air.Frame{}), SpriteSize{W: 40, H: 80, MirrorW: 40, AxisX: 20, AxisY: 80}, match.FacingRight, [2]float64{1, 1}, 0, 100, -10, [2]float64{1, 1})
	got := imageSpot{ax: 100, ay: 4, xscale: 1, yscale: 0.5, shear: 0.5, slantScale: 0.5, above: 10}.laid(body, 100, -10)
	for i, want := range []float64{80 - 25, 120 - 25, 120 - 5, 80 - 5} {
		if !near(got[i][0], want) {
			t.Errorf("corner %d at x %v, want %v", i, got[i][0], want)
		}
	}
}

func TestFadeFactor_FadesBetweenTheRangeAndHidesBeyondIt(t *testing.T) {
	img := stage.FighterImage{FadeEnd: -300, FadeBegin: -40} // Training's range
	for _, c := range []struct{ above, want float64 }{{0, 0}, {40, 0}, {100, 60.0 / 260}, {300, 1}, {500, 1}} {
		if got := fadeFactor(img, 1, c.above); !near(got, c.want) {
			t.Errorf("fade at %v above = %v, want %v", c.above, got, c.want)
		}
	}
	if got := fadeFactor(stage.FighterImage{}, 1, 400); got != 0 {
		t.Errorf("fade with no range = %v, want 0", got)
	}
	if got := fadeFactor(img, 0.5, 100); !near(got, 80.0/130) {
		t.Errorf("fade in a 640 wide stage = %v, want %v", got, 80.0/130)
	}
}

func TestShadowPasses_IntensityDarkensAndAColourIsSubtracted(t *testing.T) {
	img := stage.FighterImage{Intensity: 128}
	w, c, sub := shadowPasses(img, false, 255)
	if !near(w, 128.0/255) || c != [3]float64{} || sub {
		t.Errorf("black = %v %v %v", w, c, sub)
	}
	// A faded shadow (alpha 196) loses intensity: 60 * 196 >> 8 = 45.
	w, _, _ = shadowPasses(stage.FighterImage{Intensity: 60}, false, 196)
	if !near(w, 45.0/255) {
		t.Errorf("faded weight = %v, want %v", w, 45.0/255)
	}
	// Church Beach asks for white: each channel is 255 * 255 >> 8 = 254.
	w, c, sub = shadowPasses(stage.FighterImage{Intensity: 155, Color: stage.RGB{R: 255, G: 255, B: 255}}, false, 255)
	if !near(w, 155.0/255) || !near(c[0], 254.0/255) || !sub {
		t.Errorf("white = %v %v %v", w, c, sub)
	}
	// ... but black on a MUGEN 1.1 stage.
	_, c, sub = shadowPasses(stage.FighterImage{Intensity: 155, Color: stage.RGB{R: 255, G: 255, B: 255}}, true, 255)
	if c != [3]float64{} || sub {
		t.Errorf("mugen 1.1 colour = %v %v, want black", c, sub)
	}
}

func TestOrderCasts_ReflectionsFirstThenHigherPrioritiesLastAndTiesBackwards(t *testing.T) {
	in := []Cast{
		{Kind: CastShadow, Owner: 0, priority: 0}, {Kind: CastReflection, Owner: 0, priority: 0},
		{Kind: CastShadow, Owner: 1, priority: 0}, {Kind: CastReflection, Owner: 1, priority: 0},
		{Kind: CastShadow, Owner: 2, priority: 5},
	}
	var got []int
	for _, c := range orderCasts(in) {
		got = append(got, int(c.Kind)*10+c.Owner)
	}
	// reflections: owner 1 then 0 (a tie draws the later body first); shadows: 1, 0, then the priority 5 one.
	want := []int{11, 10, 1, 0, 2}
	if !slices.Equal(got, want) {
		t.Errorf("order = %v, want %v", got, want)
	}
}

func shadowStage(img stage.FighterImage, refl stage.Reflection) *stage.Stage {
	st := wideStage()
	st.Shadow, st.Reflection = img, refl
	return st
}

func castMatch(t *testing.T, st *stage.Stage) *Match {
	t.Helper()
	a, b := kfmPair(t)
	m, err := NewMatch(a, b, st, Setup{Rounds: 1})
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func TestCasts_EveryFighterOnTheFieldCastsOneShadowAndOneReflectionTheStageAsksFor(t *testing.T) {
	m := castMatch(t, shadowStage(
		stage.FighterImage{Intensity: 96, XScale: 1, YScale: 0.3, YDelta: 1},
		stage.Reflection{FighterImage: stage.FighterImage{Intensity: 100, Color: stage.RGB{R: 255, G: 255, B: 255}, XScale: 1, YScale: 1, YDelta: 1}}))
	casts := m.Casts(nil)
	if len(casts) != 4 || casts[0].Kind != CastReflection || casts[1].Kind != CastReflection || casts[2].Kind != CastShadow {
		t.Fatalf("casts = %d %+v, want two reflections then two shadows", len(casts), casts)
	}
	s := casts[3] // the shadow of the first fighter, drawn last
	if s.Owner != 0 || !near(s.Weight, 96.0/255) || s.Subtracts || s.Helper {
		t.Errorf("shadow = %+v", s)
	}
	// Its head is the lowest point, 0.3 of kfm's 105 pixels below the ground; the feet stay on it (kfm's sprite reaches a pixel under its axis).
	feet, head := s.Corners[2][1], s.Corners[0][1]
	if math.Abs(feet) > 1 || head < 30 {
		t.Errorf("shadow corners %v: want the feet on the ground and the head below", s.Corners)
	}
	r := casts[1]
	if !near(r.Weight, 100.0/255) || r.Additive {
		t.Errorf("reflection = %+v", r)
	}
	// A reflection is as tall as the sprite (y scale 1), the shadow 0.3 of it.
	if !near((s.Corners[0][1]-s.Corners[3][1])/(r.Corners[0][1]-r.Corners[3][1]), 0.3) {
		t.Errorf("reflection %v and shadow %v heights do not differ by the y scale", r.Corners, s.Corners)
	}
}

func TestCasts_AnUnparsedStageCastsNothing(t *testing.T) {
	if got := castMatch(t, wideStage()).Casts(nil); len(got) != 0 {
		t.Errorf("casts of a stage with no shadow = %+v, want none", got)
	}
}

func TestCasts_NoShadowInvisibleAndGlobalNoShadowTurnThemOff(t *testing.T) {
	st := shadowStage(stage.FighterImage{Intensity: 96, XScale: 1, YScale: 0.3, YDelta: 1}, stage.Reflection{})
	m := castMatch(t, st)
	m.runtimes[0].Context.Asserted.Set("noshadow", true)
	got := m.Casts(nil)
	if len(got) != 1 || got[0].Owner != 1 {
		t.Errorf("with noshadow on P1: %+v, want only P2's", got)
	}
	m.runtimes[0].Context.Asserted = evaluator.AssertFlags{}
	m.runtimes[1].Context.Asserted.Set("invisible", true)
	if got := m.Casts(nil); len(got) != 1 || got[0].Owner != 0 {
		t.Errorf("with P2 invisible: %+v, want only P1's", got)
	}
	m.runtimes[1].Context.Asserted = evaluator.AssertFlags{}
	m.runtimes[1].Helpers = []engine.Helper{{}}
	m.runtimes[1].Helpers[0].Context.Asserted.Set("globalnoshadow", true)
	if got := m.Casts(nil); len(got) != 0 {
		t.Errorf("with a helper asserting globalnoshadow: %+v, want none", got)
	}
}

func TestCasts_AFighterHighAboveTheGroundLosesItsShadowAtTheFadeEnd(t *testing.T) {
	img := stage.FighterImage{Intensity: 60, XScale: 1, YScale: -0.2, YDelta: 1, FadeEnd: -300, FadeBegin: -40}
	m := castMatch(t, shadowStage(img, stage.Reflection{}))
	pos := func(y float64) { m.FighterContext(0).HeldPos.Y = y }
	pos(100)
	var weight float64
	for _, c := range m.Casts(nil) {
		if c.Owner == 0 {
			weight = c.Weight
		}
	}
	if !near(weight, 45.0/255) {
		t.Errorf("weight at 100 above = %v, want 45/255 (alpha 196)", weight)
	}
	pos(300)
	for _, c := range m.Casts(nil) {
		if c.Owner == 0 {
			t.Errorf("a shadow at the fade end: %+v", c)
		}
	}
}

func TestMugen11Stage_ReadsTheVersionsAndTheSheetsVersion(t *testing.T) {
	sheet21 := append([]byte("ElecbyteSpr\x00"), 0, 1, 0, 2)
	sheet10 := append([]byte("ElecbyteSpr\x00"), 0, 0, 0, 1)
	files := fstest.MapFS{
		"a/a.def": {Data: []byte("[Info]\nmugenversion = 1.1 ; x\n[BGdef]\nspr = a.sff\n")},
		"a/a.sff": {Data: sheet10},
		"b/b.def": {Data: []byte("[Info]\nmugenversion = 1.0\n[BGdef]\nspr = b.sff\n")},
		"b/b.sff": {Data: sheet21},
		"c/c.def": {Data: []byte("[Info]\nmugenversion = 1.0\n[BGdef]\nspr = c.sff\n")},
		"c/c.sff": {Data: sheet10},
		"d/d.def": {Data: []byte("[Info]\nmugenversion = 1.1\nikemenversion = 0.98\n[BGdef]\nspr = d.sff\n")},
		"d/d.sff": {Data: sheet10},
	}
	for name, want := range map[string]bool{"a": true, "b": true, "c": false, "d": false} {
		st, err := LoadStage(files, name+"/"+name+".def")
		if err != nil {
			t.Fatal(err)
		}
		if got := Mugen11Stage(files, name+"/"+name+".def", st); got != want {
			t.Errorf("stage %s: %v, want %v", name, got, want)
		}
	}
	model, err := LoadStage(files, "a/a.def")
	if err != nil {
		t.Fatal(err)
	}
	model.BGdef.ModelFile = "a.glb"
	if Mugen11Stage(files, "a/a.def", model) {
		t.Error("a stage with a 3D model is not a MUGEN 1.1 one")
	}
}

// A stage that writes no [Shadow] has Ikemen GO's default one: the flow's match
// of the test content shows both fighters' shadows at intensity 128.
func TestFlow_AMatchOnAStageWithNoShadowSectionCastsTheDefaultShadows(t *testing.T) {
	f := toMatch(t)
	casts := f.Match.Casts(nil)
	if len(casts) != 2 || casts[0].Kind != CastShadow || !near(casts[0].Weight, 128.0/255) {
		t.Errorf("casts = %+v, want the two default shadows", casts)
	}
}

func TestCasts_AHelperCastsItsOwnShadowAtItsPlaceAndNoshadowDropsOnlyIt(t *testing.T) {
	m := castMatch(t, shadowStage(stage.FighterImage{Intensity: 96, XScale: 1, YScale: 0.3, YDelta: 1}, stage.Reflection{}))
	helper := engine.Helper{}
	helper.Context.Position = match.Position{X: 40}
	helper.Context.Facing = match.FacingRight
	m.runtimes[1].Helpers = []engine.Helper{helper}
	var helpers []Cast
	for _, c := range m.Casts(nil) {
		if c.Helper {
			helpers = append(helpers, c)
		}
	}
	if len(helpers) != 1 || helpers[0].Owner != 1 {
		t.Fatalf("helper casts = %+v, want one from slot 1's sheet", helpers)
	}
	// Its sprite (the character's animation 0 frame) is anchored at x 40: the feet corner is within the sprite's width of it.
	if x := helpers[0].Corners[2][0]; x < 40-100 || x > 40+100 {
		t.Errorf("helper shadow corner x = %v, want near 40", x)
	}
	m.runtimes[1].Helpers[0].Context.Asserted.Set("noshadow", true)
	for _, c := range m.Casts(nil) {
		if c.Helper {
			t.Errorf("a helper asserting noshadow still casts: %+v", c)
		}
	}
	if got := m.Casts(nil); len(got) != 2 {
		t.Errorf("casts = %d, want the two fighters' shadows", len(got))
	}
}

func TestCasts_AFrameAllocatesNothingOnceItsBuffersAreWarm(t *testing.T) {
	m := castMatch(t, shadowStage(
		stage.FighterImage{Intensity: 96, XScale: 1, YScale: 0.3, YDelta: 1},
		stage.Reflection{FighterImage: stage.FighterImage{Intensity: 100, Color: stage.RGB{R: 255, G: 255, B: 255}, XScale: 1, YScale: 1, YDelta: 1}}))
	buf := m.Casts(nil)
	if got := testing.AllocsPerRun(20, func() { buf = m.Casts(buf) }); got != 0 {
		t.Errorf("allocations per frame = %v, want 0", got)
	}
}

// A frame drawn with a blend (an AIR "AS128D128") lets the stage through
// 128 of 255 in its shadow, as it lets the background through the sprite
// (anim.go:1726-1730): the shadow's weight follows the frame, not only a
// Trans controller.
func TestCasts_AShadowUnderABlendedFrameIsAsFaintAsTheFramesDestinationAlphaLeavesIt(t *testing.T) {
	m := castMatch(t, shadowStage(stage.FighterImage{Intensity: 96, XScale: 1, YScale: 0.3, YDelta: 1}, stage.Reflection{}))
	ctx := &m.runtimes[0].Context
	frames := ctx.ShownAnims()[ctx.Anim].Frames
	frames[0].Blend = "AS128D128"
	var got float64
	for _, c := range m.Casts(nil) {
		if c.Owner == 0 {
			got = c.Weight
		}
	}
	// alpha 255 - 128 = 127; intensity 96 * 127 >> 8 = 47.
	if want := 47.0 / 255; !near(got, want) {
		t.Errorf("weight of a shadow under an AS128D128 frame = %v, want %v", got, want)
	}
}

// A fighter being hit is drawn one unit against its facing on every other
// tick of its state, its shadow and reflection with it (char.go:13619-13621).
func TestFighterSpot_AFighterBeingHitIsDrawnOneUnitBackOnEveryOtherTick(t *testing.T) {
	m := castMatch(t, shadowStage(stage.FighterImage{Intensity: 96, XScale: 1, YScale: 0.3, YDelta: 1}, stage.Reflection{}))
	ctx := &m.runtimes[0].Context
	ctx.GetHit.HitShakeTime = 5
	ctx.Time = 2
	_, still, _ := m.FighterSpot(0)
	shadowOf := func() Cast {
		for _, c := range m.Casts(nil) {
			if c.Owner == 0 {
				return c
			}
		}
		t.Fatal("no shadow of P1")
		return Cast{}
	}
	steady := shadowOf()
	ctx.Time = 3
	_, shaken, _ := m.FighterSpot(0)
	want := -1.0 // P1 faces right
	if shaken[0]-still[0] != want {
		t.Errorf("draw offset x shaken %v, still %v: want a unit %v further", shaken[0], still[0], want)
	}
	if got := shadowOf().Corners[0][0] - steady.Corners[0][0]; got != want {
		t.Errorf("the shadow moved %v with the shake, want %v", got, want)
	}
}

// castsNear are the casts of kind that slot 1 draws with its sprites (not its fighter,
// which stands far away) within 150 of x.
func castsNear(m *Match, kind CastKind, x float64) []Cast {
	var got []Cast
	for _, c := range m.Casts(nil) {
		if c.Kind == kind && c.Corners[2][0] > x-150 && c.Corners[2][0] < x+150 && c.Owner == 1 && !c.Helper {
			got = append(got, c)
		}
	}
	return got
}

func TestCasts_AnExplodWithAShadowCastsItAtItsPlaceAndOneWithoutCastsNone(t *testing.T) {
	m := castMatch(t, shadowStage(stage.FighterImage{Intensity: 96, XScale: 1, YScale: 0.3, YDelta: 1}, stage.Reflection{}))
	m.FighterContext(1).HeldPos.X = 900 // far from the explod
	explod := engine.Explod{Moved: match.Position{X: 40}, Space: "stage", Scale: [2]float64{1, 1}, Facing: match.FacingRight, BaseFacing: match.FacingRight, Reflection: -1}
	m.runtimes[1].Explods = []engine.Explod{explod}
	if got := castsNear(m, CastShadow, 40); len(got) != 0 {
		t.Fatalf("an explod with shadow 0 0 0 casts %+v", got)
	}
	explod.Shadow = [3]int{-1, 0, 0}
	m.runtimes[1].Explods = []engine.Explod{explod}
	got := castsNear(m, CastShadow, 40)
	if len(got) != 1 || !near(got[0].Weight, 96.0/255) {
		t.Fatalf("an explod with shadow -1 0 0: casts %+v, want one shadow at the stage's intensity", got)
	}
	feet := got[0].Corners[2][1]
	if math.Abs(feet) > 1 {
		t.Errorf("the explod's shadow feet at %v, want on the ground", feet)
	}
}

func TestCasts_AnExplodWithItsOwnShadowColourKeepsTheStagesIntensityAtEveryAlpha(t *testing.T) {
	m := castMatch(t, shadowStage(stage.FighterImage{Intensity: 96, XScale: 1, YScale: 0.3, YDelta: 1}, stage.Reflection{}))
	m.FighterContext(1).HeldPos.X = 900
	explod := engine.Explod{Moved: match.Position{X: 40}, Space: "stage", Scale: [2]float64{1, 1}, Facing: match.FacingRight, BaseFacing: match.FacingRight,
		Shadow: [3]int{255, 0, 0}, Trans: "add", Alpha: [2]int{255, 127}}
	m.runtimes[1].Explods = []engine.Explod{explod}
	got := castsNear(m, CastShadow, 40)
	if len(got) != 1 {
		t.Fatalf("casts = %+v", got)
	}
	// 255 less 127 is 128: the red channel is 255*128>>8 = 127; the intensity is the stage's, not thinned.
	if !near(got[0].Weight, 96.0/255) || !near(got[0].Colour[0], 127.0/255) || got[0].Colour[1] != 0 || !got[0].Subtracts {
		t.Errorf("shadow = %+v, want weight 96/255 and red 127/255 subtracted", got[0])
	}
}

func TestCasts_AReflectionFollowsTheShadowOfAnExplodOrAProjectileUnlessTold(t *testing.T) {
	refl := stage.Reflection{FighterImage: stage.FighterImage{Intensity: 100, Color: stage.RGB{R: 255, G: 255, B: 255}, XScale: 1, YScale: 1, YDelta: 1}}
	m := castMatch(t, shadowStage(stage.FighterImage{Intensity: 96, XScale: 1, YScale: 0.3, YDelta: 1}, refl))
	m.FighterContext(1).HeldPos.X = 900
	base := engine.Explod{Moved: match.Position{X: 40}, Space: "stage", Scale: [2]float64{1, 1}, Facing: match.FacingRight, BaseFacing: match.FacingRight}
	cases := []struct {
		name       string
		shadow     [3]int
		reflection int
		want       int
	}{
		{"shadow, reflection by default", [3]int{-1, 0, 0}, -1, 1},
		{"shadow, reflection 0", [3]int{-1, 0, 0}, 0, 0},
		{"no shadow, reflection by default", [3]int{}, -1, 0},
		{"no shadow, reflection 1", [3]int{}, 1, 1},
	}
	for _, tc := range cases {
		e := base
		e.Shadow, e.Reflection = tc.shadow, tc.reflection
		m.runtimes[1].Explods = []engine.Explod{e}
		if got := len(castsNear(m, CastReflection, 40)); got != tc.want {
			t.Errorf("explod, %s: %d reflections, want %d", tc.name, got, tc.want)
		}
	}
	m.runtimes[1].Explods = nil
	proj := engine.Projectile{Position: match.Position{X: 40}, Facing: match.FacingRight, Shadow: [3]int{-1, 0, 0}, Reflection: -1}
	m.runtimes[1].Projectiles = []engine.Projectile{proj}
	if got := len(castsNear(m, CastReflection, 40)); got != 1 {
		t.Errorf("projectile with projshadow: %d reflections, want 1", got)
	}
	if got := len(castsNear(m, CastShadow, 40)); got != 1 {
		t.Errorf("projectile with projshadow: %d shadows, want 1", got)
	}
}

func TestCasts_AModifyShadowGivesTheFightersShadowItsOwnIntensityOffsetAndScale(t *testing.T) {
	m := castMatch(t, shadowStage(stage.FighterImage{Intensity: 96, XScale: 1, YScale: 0.3, YDelta: 1}, stage.Reflection{}))
	shadowOf := func() Cast {
		for _, c := range m.Casts(nil) {
			if c.Owner == 0 && c.Kind == CastShadow {
				return c
			}
		}
		t.Fatal("no shadow of P1")
		return Cast{}
	}
	plain := shadowOf()
	m.runtimes[0].Context.Shadow = evaluator.ShadowModifiers{HasIntensity: true, Intensity: 200, Offset: [2]float64{5, 0}, YScale: 0.6}
	got := shadowOf()
	if !near(got.Weight, 200.0/255) {
		t.Errorf("weight = %v, want 200/255", got.Weight)
	}
	if shift := got.Corners[2][0] - plain.Corners[2][0]; !near(shift, 5) {
		t.Errorf("the shadow moved %v along x, want 5", shift)
	}
	if ratio := (got.Corners[0][1] - got.Corners[3][1]) / (plain.Corners[0][1] - plain.Corners[3][1]); !near(ratio, 2) {
		t.Errorf("the shadow is %v times as tall, want 2 (y scale 0.6 for 0.3)", ratio)
	}
}

// A helper made with its own size.shadowoffset drops its shadow by that, not by
// its player's (char.go:13647-13650).
func TestCasts_AHelperDropsItsShadowByItsOwnShadowOffset(t *testing.T) {
	m := castMatch(t, shadowStage(stage.FighterImage{Intensity: 96, XScale: 1, YScale: 0.3, YDelta: 1}, stage.Reflection{}))
	helper := engine.Helper{}
	helper.Context.Position = match.Position{X: 40}
	helper.Context.Facing = match.FacingRight
	m.runtimes[1].Helpers = []engine.Helper{helper}
	feetOfHelper := func() float64 {
		for _, c := range m.Casts(nil) {
			if c.Helper {
				return c.Corners[2][1]
			}
		}
		t.Fatal("no shadow of the helper")
		return 0
	}
	plain := feetOfHelper()
	consts, err := evaluator.ParseConstants(strings.NewReader("[Size]\nshadowoffset = 12\n"))
	if err != nil {
		t.Fatal(err)
	}
	m.runtimes[1].Helpers[0].Context.Consts = consts
	if got := feetOfHelper() - plain; !near(got, 12-m.program(1).Constants.Lookup("size.shadowoffset").Float()) {
		t.Errorf("the helper's shadow moved %v, want to its own shadowoffset 12 (its player's is %v)", got, m.program(1).Constants.Lookup("size.shadowoffset").Float())
	}
}

// A fighter's shadow takes the destination alpha of its Trans type; default is the frame's own blend (v1.0.0, anim.go:1575-1577),
// so its alphas are not read, where add's are.
func TestCasts_ADefaultTransLeavesTheShadowToTheFrame(t *testing.T) {
	shadowOf := func(trans string) float64 {
		m := castMatch(t, shadowStage(stage.FighterImage{Intensity: 96, XScale: 1, YScale: 0.3, YDelta: 1}, stage.Reflection{}))
		m.runtimes[0].Context.Trans, m.runtimes[0].Context.TransAlpha = trans, [2]int{255, 155}
		for _, c := range m.Casts(nil) {
			if c.Kind == CastShadow && c.Owner == 0 {
				return c.Weight
			}
		}
		t.Fatalf("no shadow for %q", trans)
		return 0
	}
	plain, def, add := shadowOf(""), shadowOf("default"), shadowOf("add")
	if def != plain || add >= plain {
		t.Errorf("shadow weights: no trans %v, default %v, add 255,155 %v; want default as no trans and add lighter", plain, def, add)
	}
}
