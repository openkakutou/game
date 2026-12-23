package matchview

import (
	"image/color"
	"math"
	"os"
	"testing"

	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/game/native/internal/game"
)

const reference = "../../testdata/reference"

// kfmFlow is the reference kung fu man against himself on the reference stage
// 0, a few ticks into the round, its sprites loaded into view.
func kfmFlow(t testing.TB, ticks int) (*View, *game.Flow, map[Key][2]int) {
	t.Helper()
	fsys := os.DirFS(reference)
	load := func() *game.Fighter {
		fighter, err := game.LoadFighter(fsys, "chars/kfm/kfm.def", "common")
		if err != nil {
			t.Fatal(err)
		}
		return fighter
	}
	st, err := game.LoadStage(fsys, "stages/stage0.def")
	if err != nil {
		t.Fatal(err)
	}
	m, err := game.NewMatch(load(), load(), st, game.Setup{Rounds: 1})
	if err != nil {
		t.Fatal(err)
	}
	for range ticks {
		if err := m.Step([2]input.TickInput{}); err != nil {
			t.Fatal(err)
		}
	}
	f := &game.Flow{Match: m, FS: fsys, Stage: st, StageDefPath: "stages/stage0.def"}
	v := New()
	uploaded := map[Key][2]int{}
	v.Load(f, func(k Key, _ []color.RGBA, w, h int) { uploaded[k] = [2]int{w, h} })
	return v, f, uploaded
}

func sprites(l *List, sheet int) []Op {
	var out []Op
	for _, op := range l.Ops {
		if op.Kind == OpSprite && op.Sprite.Sheet == sheet && op.Shade == ShadeTexture {
			out = append(out, op)
		}
	}
	return out
}

func near(a, b float32) bool { return math.Abs(float64(a-b)) < 1e-3 }

// The match is loaded once: its sprites are handed over for upload, each
// fighter's by its sheet, the stage's by the stage's.
func TestLoad_HandsOverTheFightersAndTheStageSprites(t *testing.T) {
	v, f, uploaded := kfmFlow(t, 0)
	if !v.LoadedFor(f.Match) {
		t.Error("the view does not know the match it was loaded for")
	}
	if v.LoadedFor(nil) {
		t.Error("the view claims to be loaded for no match")
	}
	var fighters, stageSprites int
	for k := range uploaded {
		switch k.Sheet {
		case 0, 1:
			fighters++
		case SheetStage, SheetStageOpaque:
			stageSprites++
		}
	}
	if fighters == 0 || stageSprites == 0 {
		t.Errorf("uploaded %d fighter and %d stage sprites, want both", fighters, stageSprites)
	}
}

// The stage is drawn first, then the fighters, the second player's under the
// first's (Ikemen GO draws the one added first on top).
func TestMatch_DrawsTheStageThenTheFightersInDrawOrder(t *testing.T) {
	v, f, _ := kfmFlow(t, 60)
	var l List
	v.Match(&l, f)
	firstFighter, lastLayer := -1, -1
	for i, op := range l.Ops {
		if op.Kind == OpLayerTile {
			lastLayer = i
		}
		if op.Kind == OpSprite && op.Sprite.Sheet >= 0 && firstFighter < 0 {
			firstFighter = i
		}
	}
	if lastLayer < 0 || firstFighter < 0 {
		t.Fatalf("%d ops, layers up to %d, first fighter at %d: want both drawn", len(l.Ops), lastLayer, firstFighter)
	}
	p1, p2 := sprites(&l, f.Match.SheetOf(0)), sprites(&l, f.Match.SheetOf(1))
	if len(p1) == 0 || len(p2) == 0 {
		t.Fatalf("fighter sprites: %d for player 1, %d for player 2", len(p1), len(p2))
	}
	index := func(op Op) int {
		for i, o := range l.Ops {
			if o == op {
				return i
			}
		}
		return -1
	}
	if index(p2[0]) > index(p1[0]) {
		t.Error("player 2's fighter is drawn over player 1's")
	}
}

// A fighter's sprite lands where its position, the frame's offset and the
// sprite's axis put it, at the sprite's size, in the camera's view.
func TestMatch_PlacesAFightersSpriteAtItsPositionLessItsAxis(t *testing.T) {
	v, f, uploaded := kfmFlow(t, 60)
	m := f.Match
	var l List
	v.Match(&l, f)
	fr, ok := m.AnimFrame(m.Anim[0])
	if !ok {
		t.Fatal("no frame")
	}
	meta, err := m.Fighter(0).Char.ResolveSprite(fr)
	if err != nil {
		t.Fatal(err)
	}
	size := uploaded[Key{Sheet: m.SheetOf(0), Group: fr.Group, Image: fr.Image}]
	if m.FighterContext(0).Scl() != 1 {
		t.Fatalf("kfm's ratio is %v, the test reads a 1:1 character", m.FighterContext(0).Scl())
	}
	pos := m.FighterState(0).Position
	camX := float32(game.ViewCamX(m))
	// Facing right, the frame's offset is added and the axis taken off.
	left := 160 + float32(pos.X) - camX + float32(fr.X-meta.AxisX)
	var got *Op
	for _, op := range sprites(&l, m.SheetOf(0)) {
		if op.Sprite.Group == fr.Group && op.Sprite.Image == fr.Image {
			got = &op
			break
		}
	}
	if got == nil {
		t.Fatalf("no op draws the sprite %d,%d of player 1", fr.Group, fr.Image)
	}
	if !near(got.Quad[0][0], left) || !near(got.Quad[1][0]-got.Quad[0][0], float32(size[0])) {
		t.Errorf("left %v width %v, want %v and %d", got.Quad[0][0], got.Quad[1][0]-got.Quad[0][0], left, size[0])
	}
	if !near(got.Quad[3][1]-got.Quad[0][1], float32(size[1])) {
		t.Errorf("height %v, want %d", got.Quad[3][1]-got.Quad[0][1], size[1])
	}
	if got.Mirror.H {
		t.Error("a fighter facing right is drawn mirrored")
	}
}

// A darkening SuperPause draws a half-black fill over the stage's back
// layers and under the fighters.
func TestMatch_ASuperPauseDarkensTheStageUnderTheFighters(t *testing.T) {
	v, f, _ := kfmFlow(t, 60)
	f.Match.State.SuperTime, f.Match.State.SuperDarken = 10, true
	var l List
	v.Match(&l, f)
	dark, firstFighter, lastLayer := -1, -1, -1
	for i, op := range l.Ops {
		switch {
		case op.Kind == OpRect && op.Colour == [4]float32{0, 0, 0, 0.5}:
			dark = i
		case op.Kind == OpLayerTile && dark < 0:
			lastLayer = i
		case op.Kind == OpSprite && op.Sprite.Sheet >= 0 && firstFighter < 0:
			firstFighter = i
		}
	}
	if dark < 0 || lastLayer > dark || dark > firstFighter {
		t.Errorf("layers end at %d, darkness at %d, fighters start at %d: want that order", lastLayer, dark, firstFighter)
	}
	if got := l.Ops[dark].Quad; got != box(0, 0, 320, 240) {
		t.Errorf("darkness covers %v, want the whole view", got)
	}
}

// An EnvColor fills the view instead of the stage, and the fighters only
// show over it when under.
func TestMatch_AnEnvColorFillsTheViewAndHidesTheFightersUnlessUnder(t *testing.T) {
	v, f, _ := kfmFlow(t, 60)
	f.Match.Env = game.EnvColor{Color: [3]int{51, 102, 255}, Time: 5}
	var l List
	v.Match(&l, f)
	if len(l.Ops) != 1 || l.Ops[0].Kind != OpRect || l.Ops[0].Colour != [4]float32{0.2, 0.4, 1, 1} {
		t.Fatalf("ops = %+v, want one opaque fill of 51,102,255", l.Ops)
	}
	f.Match.Env.Under = true
	v.Match(&l, f)
	if l.Ops[0].Kind != OpRect || len(sprites(&l, 0)) == 0 {
		t.Errorf("under: %d ops, first %v, want the fill then the fighters", len(l.Ops), l.Ops[0].Kind)
	}
	for _, op := range l.Ops {
		if op.Kind == OpLayerTile {
			t.Error("the stage's layers are drawn under an EnvColor")
		}
	}
}

// The screen shake moves the whole match down together; the painter adds
// nothing of its own.
func TestMatch_TheShakeMovesEveryQuadAndClipDownTogether(t *testing.T) {
	v, f, _ := kfmFlow(t, 60)
	var still, shaken List
	v.Match(&still, f)
	f.Match.Shake.Start(evaluator.ControllerEvent{Type: "EnvShake", Params: []evaluator.EventParam{
		{Name: "time", Values: []float64{5}}, {Name: "freq", Values: []float64{90}}, {Name: "ampl", Values: []float64{4}}}})
	f.Match.Shake.Step()
	v.Match(&shaken, f)
	dy := float32(f.Match.Shake.Offset() * game.ViewW / game.FighterSpace)
	if dy != 4 {
		t.Fatalf("shake offset %v, want 4", dy)
	}
	if len(still.Ops) != len(shaken.Ops) {
		t.Fatalf("%d ops still, %d shaken", len(still.Ops), len(shaken.Ops))
	}
	moved := 0
	for i, op := range still.Ops {
		if op.Kind != OpSprite {
			continue
		}
		for c := range op.Quad {
			if !near(shaken.Ops[i].Quad[c][1]-op.Quad[c][1], dy) || shaken.Ops[i].Quad[c][0] != op.Quad[c][0] {
				t.Fatalf("op %d corner %d: %v moved to %v, want %v down", i, c, op.Quad[c], shaken.Ops[i].Quad[c], dy)
			}
		}
		moved++
	}
	if moved == 0 {
		t.Error("no sprite to move")
	}
}

// The collision boxes view outlines each Clsn2 box in blue and each Clsn1 box
// in red, four edges a box, only while it is asked for.
func TestMatch_TheClsnViewOutlinesEveryBoxWhenAskedFor(t *testing.T) {
	v, f, _ := kfmFlow(t, 60)
	count := func(l *List, c [4]float32) int {
		n := 0
		for _, op := range l.Ops {
			if op.Kind == OpRect && op.Colour == c {
				n++
			}
		}
		return n
	}
	red, blue := [4]float32{1, 0, 0, 1}, [4]float32{0, 0, 1, 1}
	var l List
	v.Match(&l, f)
	if count(&l, red)+count(&l, blue) != 0 {
		t.Fatal("boxes are outlined without being asked for")
	}
	f.ClsnDisplay = true
	v.Match(&l, f)
	var clsn1, clsn2 int
	for slot := range 2 {
		fr, _ := f.Match.AnimFrame(f.Match.Anim[slot])
		clsn1 += len(fr.Clsn1)
		clsn2 += len(fr.Clsn2)
	}
	if clsn2 == 0 {
		t.Fatal("the fixture frame has no vulnerable box")
	}
	if got := count(&l, blue); got != 4*clsn2 {
		t.Errorf("blue edges = %d, want %d (4 for each of %d boxes)", got, 4*clsn2, clsn2)
	}
	if got := count(&l, red); got != 4*clsn1 {
		t.Errorf("red edges = %d, want %d (4 for each of %d boxes)", got, 4*clsn1, clsn1)
	}
}

// With the stage's shadow on, each fighter casts a shadow drawn before any
// fighter, as two passes (what is behind darkens, the colour is subtracted)
// only when the stage asks for the second.
func TestMatch_ShadowsAreDrawnUnderTheFighters(t *testing.T) {
	v, f, _ := kfmFlow(t, 60)
	f.Stage.Shadow.Intensity, f.Stage.Shadow.XScale, f.Stage.Shadow.YScale, f.Stage.Shadow.YDelta = 96, 1, 0.3, 1
	var l List
	v.Match(&l, f)
	shadows, firstShadow, firstFighter := 0, -1, -1
	for i, op := range l.Ops {
		if op.Kind != OpSprite {
			continue
		}
		if op.Shade == ShadeAddPass && op.Blend == game.BlendNormal && op.Sprite.Sheet >= 0 {
			shadows++
			if firstShadow < 0 {
				firstShadow = i
			}
		}
		if op.Shade == ShadeTexture && op.Sprite.Sheet >= 0 && firstFighter < 0 {
			firstFighter = i
		}
	}
	if shadows != 2 || firstShadow > firstFighter {
		t.Errorf("%d shadows from op %d, fighters from op %d: want one a fighter, before them", shadows, firstShadow, firstFighter)
	}
}

// A frame costs nothing in memory once warm: the list and the buffers behind
// it are reused.
func TestMatch_AllocatesNothingOnceWarm(t *testing.T) {
	v, f, _ := kfmFlow(t, 60)
	f.Stage.Shadow.Intensity, f.Stage.Shadow.XScale, f.Stage.Shadow.YScale, f.Stage.Shadow.YDelta = 96, 1, 0.3, 1
	f.ClsnDisplay = true
	var l List
	v.Match(&l, f)
	if got := testing.AllocsPerRun(20, func() { v.Match(&l, f) }); got != 0 {
		t.Errorf("a frame allocates %v times, want 0", got)
	}
}

func BenchmarkMatch_ComposesAFrame(b *testing.B) {
	v, f, _ := kfmFlow(b, 200)
	f.Stage.Shadow.Intensity, f.Stage.Shadow.XScale, f.Stage.Shadow.YScale, f.Stage.Shadow.YDelta = 96, 1, 0.3, 1
	var l List
	v.Match(&l, f)
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		v.Match(&l, f)
	}
}
