package lifebarview

import (
	"os"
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
	newFixtureView(t).paint(&l, 0, [2]lifebar.Meter{half, half}, [2]PowerLevel{power, power}, [2]string{"A", "B"}, "50")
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
	New(hud, os.DirFS(content)).paint(&l, 0, [2]lifebar.Meter{}, [2]PowerLevel{}, [2]string{"10", "10"}, "10")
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

func TestStep_FollowsLifeAndTrailsAFall(t *testing.T) {
	v := newFixtureView(t)
	full := [2]int{1000, 1000}
	v.step(0, full, full)
	v.step(1, [2]int{500, 1000}, full)
	if v.meters[0].Top != 0.75 || v.meters[1].Top != 1 {
		t.Errorf("tops after a drop to half = %v, %v; want 0.75, 1", v.meters[0].Top, v.meters[1].Top)
	}
}

func TestStep_IgnoresTheSameTick(t *testing.T) {
	v := newFixtureView(t)
	full := [2]int{1000, 1000}
	v.step(5, full, full)
	v.step(5, [2]int{0, 0}, full)
	if v.meters[0].Top != 1 {
		t.Errorf("top = %v, a second step on the same tick must change nothing", v.meters[0].Top)
	}
}

func TestStep_ResetsWhenTheTickGoesBack(t *testing.T) {
	v := newFixtureView(t)
	full := [2]int{1000, 1000}
	v.step(10, full, full)
	v.step(11, [2]int{0, 0}, full)
	v.step(0, full, full)
	if v.meters[0].Top != 1 || v.meters[0].Mid != 1 {
		t.Errorf("meter after a new round = top %v mid %v, want full", v.meters[0].Top, v.meters[0].Mid)
	}
}

func TestStep_ZeroLifeMaxIsAnEmptyBar(t *testing.T) {
	v := newFixtureView(t)
	v.step(0, [2]int{500, 500}, [2]int{0, 0})
	if v.meters[0].Top != 0 {
		t.Errorf("top = %v, want 0 for a life max of 0", v.meters[0].Top)
	}
}
