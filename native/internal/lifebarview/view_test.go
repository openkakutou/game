package lifebarview

import (
	"io/fs"
	"os"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/openkakutou/game/native/internal/bmfont"
	"github.com/openkakutou/game/native/internal/game"
	"github.com/openkakutou/lifebar"
)

const content = "../../testdata/content"

// fixtureHUD is lifebars/default of the test content: a 320x240 lifebar whose
// fight.sff holds 1,0 (132x12), 2,0 and 3,0 (128x8), 4,0 (100x4), 5,0 (104x8),
// all with their axis at 0,0, and whose [Files] names no font.
func fixtureHUD(t *testing.T) *game.HUDLifebar {
	t.Helper()
	fsys := os.DirFS(content)
	entries, _ := game.DiscoverLifebars(fsys)
	hud, notices := game.SelectLifebar(fsys, entries, "default")
	if hud == nil {
		t.Fatalf("fixture lifebar not loaded: %v", notices)
	}
	return hud
}

func newFixtureView(t *testing.T) *View {
	t.Helper()
	return New(fixtureHUD(t), os.DirFS(content))
}

// oneOnOneFrame is the frame of a one-on-one match: both sides single, a
// fighter of 1000 life at health each.
func oneOnOneFrame(hud *game.HUDLifebar, health [2]int) frame {
	var fr frame
	for side := range fr.sides {
		sf := &fr.sides[side]
		sf.layout = hud.TeamLayout(game.Team{})
		sf.count = 1
		sf.bars[0] = seat{health: health[side], lifeMax: 1000, sheet: side}
	}
	return fr
}

// stepTo sets the one-on-one fighters' life and life max in v's frame and
// steps its meters to tick.
func stepTo(v *View, tick int, health, lifeMax [2]int) {
	for side := range v.fr.sides {
		sf := &v.fr.sides[side]
		sf.layout = v.hud.TeamLayout(game.Team{})
		sf.count = 1
		sf.bars[0].health, sf.bars[0].lifeMax = health[side], lifeMax[side]
	}
	v.step(tick, &v.fr)
}

func sprite(group, image int, x, y, w, h float32) Op {
	return Op{Kind: OpSprite, Group: group, Image: image, X: x, Y: y, W: w, H: h}
}

func clip(x, w float32) Op { return Op{Kind: OpClip, X: x, Y: 0, W: w, H: 240} }

func builtIn(text int, x, y float32) Op { return Op{Kind: OpText, Text: text, X: x, Y: y} }

func equalOps(t *testing.T, got, want []Op) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("%d ops, want %d:\n got %+v\nwant %+v", len(got), len(want), got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("op %d = %+v, want %+v", i, got[i], want[i])
		}
	}
}

// The sample is two full life bars and two empty power bars. Hand-computed from
// fight.def at scale 1: life bar at 8,8 (bg0 132x12 there; mid and front 128x8
// at +2,+2), its range 129,2 filling leftward; power bar at 8,22 with 100 pixels
// of range. Texts are the built-in font, 6 px a letter, baseline 7 above the top.
func TestSample_DrawsTheBarsThenTheTexts(t *testing.T) {
	var l List
	newFixtureView(t).Sample(&l, 0)
	equalOps(t, l.Ops, []Op{
		sprite(1, 0, 8, 8, 132, 12), clip(10, 0), sprite(3, 0, 10, 10, 128, 8), clip(10, 128), sprite(2, 0, 10, 10, 128, 8), {Kind: OpNoClip},
		sprite(1, 0, 180, 8, 132, 12), clip(310, 0), sprite(3, 0, 182, 10, 128, 8), clip(182, 128), sprite(2, 0, 182, 10, 128, 8), {Kind: OpNoClip},
		sprite(5, 0, 8, 22, 104, 8), clip(10, 0), clip(10, 0), sprite(4, 0, 10, 24, 100, 4), {Kind: OpNoClip},
		sprite(5, 0, 208, 22, 104, 8), clip(310, 0), clip(310, 0), sprite(4, 0, 210, 24, 100, 4), {Kind: OpNoClip},
		builtIn(0, 8, 35), builtIn(1, 264, 35), builtIn(2, 154, 15),
	})
	want := []string{"Player 1", "Player 2", "99"}
	for i, s := range want {
		if l.Texts[i] != s {
			t.Errorf("text %d = %q, want %q", i, l.Texts[i], s)
		}
	}
}

// A life bar at half life clips its front fill to half the range and, still at
// full, its trailing fill to the other half (the bar draining leftward keeps its
// left half, the one filling rightward its right half). A power of 2500 over
// 5000 fills 50 of the 100 pixels. Per bar the trailing clip comes first.
func TestPaint_ClipsTheFillsToLifeAndPower(t *testing.T) {
	var l List
	half := lifebar.Meter{Top: 0.5, Mid: 1}
	power := PowerLevel{Value: 2500, Max: 5000}
	v := newFixtureView(t)
	fr := oneOnOneFrame(v.hud, [2]int{})
	fr.meters[0], fr.meters[1] = half, half
	fr.sides[0].bars[0].power, fr.sides[1].bars[0].power = power, power
	v.paint(&l, 0, &fr, "50")
	var got []Op
	for _, op := range l.Ops {
		if op.Kind == OpClip {
			got = append(got, op)
		}
	}
	equalOps(t, got, []Op{
		clip(10, 64), clip(74, 64),
		clip(246, 64), clip(182, 64),
		clip(60, 0), clip(10, 50),
		clip(260, 0), clip(260, 50),
	})
}

// With a font loaded for the lifebar's font number, texts are glyph ops placed
// by the font: 9x13 glyphs of num1.fnt, 1 pixel of spacing, the top 12 above the
// baseline; the right-aligned name ends at its position, the timer is centered.
func TestPaint_PlacesTextsInTheLifebarFont(t *testing.T) {
	font, err := bmfont.Load(os.DirFS("../../testdata/reference/fonts"), "num1.fnt")
	if err != nil {
		t.Fatal(err)
	}
	hud := fixtureHUD(t)
	hud.Fonts = map[int]*bmfont.Font{1: font}
	var l List
	v := New(hud, os.DirFS(content))
	fr := oneOnOneFrame(hud, [2]int{})
	fr.sides[0].bars[0].name, fr.sides[1].bars[0].name = "10", "10"
	v.paint(&l, 0, &fr, "10")
	var got []Op
	for _, op := range l.Ops {
		if op.Kind == OpGlyph {
			got = append(got, op)
		}
	}
	glyph := func(r rune, x, y float32) Op {
		return Op{Kind: OpGlyph, Font: 1, Bank: 0, Rune: r, X: x, Y: y, W: 9, H: 13}
	}
	equalOps(t, got, []Op{
		glyph('1', 8, 30), glyph('0', 18, 30),
		glyph('1', 293, 30), glyph('0', 303, 30),
		glyph('1', 150.5, 10), glyph('0', 160.5, 10),
	})
	if len(l.Texts) != 0 {
		t.Errorf("a lifebar font draws no built-in text, got %v", l.Texts)
	}
}

// A sprite the sheet does not hold draws nothing; the rest of the bar stays.
func TestSample_SkipsASpriteMissingFromTheSheet(t *testing.T) {
	hud := fixtureHUD(t)
	hud.Life[0].Bar.Bg0.Sprite.Group = 9
	var l List
	New(hud, os.DirFS(content)).Sample(&l, 0)
	for _, op := range l.Ops {
		if op.Kind == OpSprite && op.Group == 9 {
			t.Errorf("drew the missing sprite: %+v", op)
		}
	}
	if got := countKind(l.Ops, OpSprite); got != 9 {
		t.Errorf("%d sprites, want 10 minus the missing one", got)
	}
}

// A sheet that is missing or is not an sff leaves no sprite op; the clips and
// texts stay and nothing panics.
func TestSample_WithoutAReadableSheetDrawsNoSprite(t *testing.T) {
	for name, fsys := range map[string]fstest.MapFS{
		"missing": {},
		"garbage": {"lifebars/default/fight.sff": {Data: []byte("not an sff")}},
	} {
		t.Run(name, func(t *testing.T) {
			hud := fixtureHUD(t)
			var l List
			New(hud, fsys).Sample(&l, 0)
			if got := countKind(l.Ops, OpSprite); got != 0 {
				t.Errorf("%d sprite ops, want 0", got)
			}
			if got := countKind(l.Ops, OpText); got != 3 {
				t.Errorf("%d built-in texts, want 3", got)
			}
		})
	}
}

// Drawing again into the same list replaces its content instead of adding.
func TestSample_ReplacesTheListContent(t *testing.T) {
	var l List
	v := newFixtureView(t)
	v.Sample(&l, 0)
	ops, texts := len(l.Ops), len(l.Texts)
	v.Sample(&l, 0)
	if len(l.Ops) != ops || len(l.Texts) != texts {
		t.Errorf("second sample: %d ops %d texts, first had %d and %d", len(l.Ops), len(l.Texts), ops, texts)
	}
}

func countKind(ops []Op, k Kind) int {
	n := 0
	for _, op := range ops {
		if op.Kind == k {
			n++
		}
	}
	return n
}

// The drop in life is a hit: the front fill falls at once, halfway to the new
// life each tick (1 -> 0.75), while the trailing fill stays at the life before
// the hit for mid.delay (30) ticks, then catches up. Without a drop it never
// freezes and follows the life from the first tick.
func TestStep_FollowsLifeAndTrailsAFall(t *testing.T) {
	v := newFixtureView(t)
	full := [2]int{1000, 1000}
	stepTo(v, 0, full, full)
	stepTo(v, 1, [2]int{500, 1000}, full)
	if v.fr.meters[0].Top != 0.75 || v.fr.meters[1].Top != 1 {
		t.Errorf("tops after a drop to half = %v, %v; want 0.75, 1", v.fr.meters[0].Top, v.fr.meters[1].Top)
	}
	if v.fr.meters[0].Mid != 1 || v.fr.meters[1].Mid != 1 {
		t.Errorf("mids right after the drop = %v, %v; want 1, 1 (trailing)", v.fr.meters[0].Mid, v.fr.meters[1].Mid)
	}
	for tick := 2; tick <= 20; tick++ {
		stepTo(v, tick, [2]int{500, 1000}, full)
	}
	if v.fr.meters[0].Mid != 1 {
		t.Errorf("mid 20 ticks after the drop = %v, want 1 still frozen", v.fr.meters[0].Mid)
	}
	for tick := 21; tick <= 80; tick++ {
		stepTo(v, tick, [2]int{500, 1000}, full)
	}
	if v.fr.meters[0].Mid >= 0.75 || v.fr.meters[0].Mid < v.fr.meters[0].Top {
		t.Errorf("mid 80 ticks after the drop = %v, want it caught up below 0.75 and not under top %v", v.fr.meters[0].Mid, v.fr.meters[0].Top)
	}
	if v.fr.meters[1].Mid != 1 {
		t.Errorf("mid of the untouched fighter = %v, want 1", v.fr.meters[1].Mid)
	}
}

// Without a drop there is no hit to freeze on: from the first tick at half life
// the trailing fill heads down at once, where after a hit it would still be 1.
func TestStep_TrailingFillFollowsWithoutAHit(t *testing.T) {
	v := newFixtureView(t)
	stepTo(v, 0, [2]int{500, 500}, [2]int{1000, 1000})
	if v.fr.meters[0].Top != 0.5 {
		t.Errorf("top = %v, want 0.5 (a first tick sets the front fill)", v.fr.meters[0].Top)
	}
	if v.fr.meters[0].Mid >= 1 {
		t.Errorf("mid = %v, want it below 1 (not frozen)", v.fr.meters[0].Mid)
	}
}

// A call that jumps several ticks drains the meters as that many single-tick
// calls do. The expected meter is stepped by hand with the lifebar's own
// parameters.
func TestStep_AdvancesOncePerTickOfAJump(t *testing.T) {
	v := newFixtureView(t)
	life := v.hud.Life[0]
	full := [2]int{1000, 1000}
	stepTo(v, 0, full, full)
	stepTo(v, 3, [2]int{500, 1000}, full)

	want := lifebar.NewMeter()
	hasMid := life.Mid.HasAnim || life.Mid.HasSprite
	want.Step(life, lifebar.LifeTick{Life: 1, HasMid: hasMid})
	want.Step(life, lifebar.LifeTick{Life: 0.5, GetHit: true, HasMid: hasMid})
	want.Step(life, lifebar.LifeTick{Life: 0.5, HasMid: hasMid})
	want.Step(life, lifebar.LifeTick{Life: 0.5, HasMid: hasMid})
	if v.fr.meters[0] != want {
		t.Errorf("meter after a 3-tick jump = %+v, want %+v", v.fr.meters[0], want)
	}
	if want.Top != 0.5+0.5/8 {
		t.Errorf("hand meter top = %v: the fixture changed under the test", want.Top)
	}
}

func TestStep_IgnoresTheSameTick(t *testing.T) {
	v := newFixtureView(t)
	full := [2]int{1000, 1000}
	stepTo(v, 5, full, full)
	stepTo(v, 5, [2]int{0, 0}, full)
	if v.fr.meters[0].Top != 1 {
		t.Errorf("top = %v, a second step on the same tick must change nothing", v.fr.meters[0].Top)
	}
}

func TestStep_ResetsWhenTheTickGoesBack(t *testing.T) {
	v := newFixtureView(t)
	full := [2]int{1000, 1000}
	stepTo(v, 10, full, full)
	stepTo(v, 11, [2]int{0, 0}, full)
	stepTo(v, 0, full, full)
	if v.fr.meters[0].Top != 1 || v.fr.meters[0].Mid != 1 {
		t.Errorf("meter after a new round = top %v mid %v, want full", v.fr.meters[0].Top, v.fr.meters[0].Mid)
	}
}

func TestStep_ZeroLifeMaxIsAnEmptyBar(t *testing.T) {
	v := newFixtureView(t)
	stepTo(v, 0, [2]int{500, 500}, [2]int{0, 0})
	if v.fr.meters[0].Top != 0 {
		t.Errorf("top = %v, want 0 for a life max of 0", v.fr.meters[0].Top)
	}
}

// A text whose scale is 0 prints nothing; the other texts still draw.
func TestPaint_ATextAtScaleZeroDrawsNoGlyph(t *testing.T) {
	font, err := bmfont.Load(os.DirFS("../../testdata/reference/fonts"), "num1.fnt")
	if err != nil {
		t.Fatal(err)
	}
	hud := fixtureHUD(t)
	hud.Fonts = map[int]*bmfont.Font{1: font}
	hud.Name[0].Name.Layout.Scale = [2]float32{0, 0}
	var l List
	fr := oneOnOneFrame(hud, [2]int{})
	fr.sides[0].bars[0].name, fr.sides[1].bars[0].name = "10", "10"
	New(hud, os.DirFS(content)).paint(&l, 0, &fr, "10")
	if got := countKind(l.Ops, OpGlyph); got != 4 {
		t.Errorf("%d glyph ops, want 4 (the second name and the timer)", got)
	}
}

// A lifebar text in a sprite group its bitmap font lacks draws no glyph, where
// bank 0 draws it (DrawText turns each character into a space, font.go:662-676
// @ 54d4148a). The font is num1's sprites read as sprite banks: group 0 only.
func TestPaint_ATextInAMissingSpriteBankDrawsNoGlyph(t *testing.T) {
	fonts := os.DirFS("../../testdata/reference/fonts")
	def, err := fs.ReadFile(fonts, "num1.def")
	if err != nil {
		t.Fatal(err)
	}
	sheet, err := fs.ReadFile(fonts, "num1.sff")
	if err != nil {
		t.Fatal(err)
	}
	spriteDef := strings.Replace(string(def), "BankType = palette", "BankType = sprite", 1)
	font, err := bmfont.Load(fstest.MapFS{"num1.def": {Data: []byte(spriteDef)}, "num1.sff": {Data: sheet}}, "num1.def")
	if err != nil {
		t.Fatal(err)
	}
	glyphs := func(bank int) int {
		hud := fixtureHUD(t)
		hud.Fonts = map[int]*bmfont.Font{1: font}
		hud.Name[0].Name.Font.Bank = bank
		var l List
		fr := oneOnOneFrame(hud, [2]int{})
		fr.sides[0].bars[0].name = "10"
		New(hud, os.DirFS(content)).paint(&l, 0, &fr, "10")
		return countKind(l.Ops, OpGlyph)
	}
	if got := glyphs(0); got != 4 {
		t.Fatalf("bank 0 draws %d glyphs, want 4 (the name and the timer, 2 digits each)", got)
	}
	if got := glyphs(3); got != 2 {
		t.Errorf("a missing bank draws %d glyphs, want 2 (the timer only)", got)
	}
}
