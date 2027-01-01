package matchview

import (
	"cmp"
	"image/color"
	"math"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/engine/v2/match"
	"github.com/openkakutou/game/native/internal/game"
	"github.com/openkakutou/stage"
)

const reference = "../../testdata/reference"

// kfmFlow is the reference kung fu man against himself on the reference stage
// 0, a few ticks into the round, its sprites loaded into view.
func kfmFlow(t testing.TB, ticks int) (*View, *game.Flow, map[Key][2]int) {
	t.Helper()
	st, err := game.LoadStage(os.DirFS(reference), "stages/stage0.def")
	if err != nil {
		t.Fatal(err)
	}
	return kfmFlowOn(t, ticks, st)
}

// kfmFlowOn is kfmFlow on st, a stage that uses the reference stage's sheet.
func kfmFlowOn(t testing.TB, ticks int, st *stage.Stage) (*View, *game.Flow, map[Key][2]int) {
	t.Helper()
	fsys := os.DirFS(reference)
	load := func() *game.Fighter {
		fighter, err := game.LoadFighter(fsys, "chars/kfm/kfm.def", "common")
		if err != nil {
			t.Fatal(err)
		}
		return fighter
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

// A character may give an element of the stage a sprite, or a blend and so another mask, that no element had as the
// match started: it is decoded when it is first drawn.
func TestLoad_AnElementChangedDuringTheMatchIsStillDrawn(t *testing.T) {
	for name, change := range map[string]func(*stage.BGElement){
		"nothing":        func(*stage.BGElement) {},
		"another blend":  func(e *stage.BGElement) { add := "add"; e.Trans = &add },
		"another sprite": func(e *stage.BGElement) { e.Sprite = stage.SpriteRef{Group: 0, Image: 1} },
	} {
		t.Run(name, func(t *testing.T) {
			st, err := game.LoadStage(os.DirFS(reference), "stages/stage0.def")
			if err != nil {
				t.Fatal(err)
			}
			st.Elements = st.Elements[:1]
			v, f, uploaded := kfmFlowOn(t, 3, st)
			change(&f.Match.Stage().Elements[0])
			var l List
			v.Match(&l, f)
			drawn := false
			for _, op := range l.Ops {
				if op.Kind != OpLayerTiles {
					continue
				}
				drawn = true
				if _, has := uploaded[op.Sprite]; !has {
					t.Errorf("%v is drawn without its pixels", op.Sprite)
				}
			}
			if !drawn {
				t.Error("the element is not drawn")
			}
		})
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
		if op.Kind == OpLayerTiles {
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
	meta, err := m.Fighter(0).Char.ResolveSprite(fr.Frame)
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

// A SuperPause darkens the stage, the fighters, the ghosts and the reflections, not the shadows, the one that asked for
// it nor its ghost (anim.go:859-860, 1054-1138, 1405-1410, 1781, v1.0.0).
func TestMatch_ASuperPauseDarkensAllButTheOneThatAskedForIt(t *testing.T) {
	v, f, _ := kfmFlow(t, 60)
	f.Match.Stage().Reflection.Intensity = 128
	var plain, dark List
	f.Match.State.SuperTime, f.Match.State.SuperBrightness = 10, 0.25
	f.Match.FighterContext(0).UndarkenedTime = 5
	if err := f.Match.Step([2]input.TickInput{}); err != nil {
		t.Fatal(err)
	}
	v.Match(&plain, f)
	f.Match.State.SuperDarken = true
	v.Match(&dark, f)
	if len(plain.Ops) != len(dark.Ops) {
		t.Fatalf("%d ops in the dark, want the %d of the light", len(dark.Ops), len(plain.Ops))
	}
	fighters, layers, shadows := [2]int{}, 0, 0
	for i, op := range dark.Ops {
		light := float32(0.25)
		switch {
		case op.Kind == OpLayerTiles:
			layers++
		case op.Kind == OpSprite && op.Shade == ShadeAddPass:
			shadows++
			light = 1
		case op.Kind == OpSprite && op.Sprite.Sheet == 0 && op.Colour[3] == 1:
			fighters[0]++
			light = 1
		case op.Kind == OpSprite:
			if op.Sprite.Sheet == 1 {
				fighters[1]++
			}
		default:
			light = 1
		}
		for j, was := range plain.Ops[i].Colour[:3] {
			if !near(op.Colour[j], was*light) {
				t.Errorf("op %d %+v: colour %v, want %v times %v", i, op, op.Colour, plain.Ops[i].Colour, light)
				break
			}
		}
		if op.Colour[3] != plain.Ops[i].Colour[3] {
			t.Errorf("op %d: opacity %v, want %v", i, op.Colour[3], plain.Ops[i].Colour[3])
		}
	}
	if fighters[0] == 0 || fighters[1] == 0 || layers == 0 || shadows == 0 {
		t.Errorf("drawn: fighters %v, %d layers, %d shadows, want some of each", fighters, layers, shadows)
	}
}

// Under a palette effect the darkness goes in its multiplication, which the shader applies last.
func TestDarken_APaletteEffectTakesTheLightInItsMultiplication(t *testing.T) {
	v := New()
	v.list, v.light = &List{Ops: []Op{
		{Kind: OpSprite, Shade: ShadePalFX, Tint: game.Tint{On: true, Mul: [3]float32{1, 0.5, 2}}, Colour: [4]float32{1, 1, 1, 1}},
		{Kind: OpNoClip},
		{Kind: OpSprite, Shade: ShadeGrey, Colour: [4]float32{1, 1, 1, 1}},
	}}, 0.5
	v.darken(0)
	if got := v.list.Ops[0]; got.Tint.Mul != [3]float32{0.5, 0.25, 1} || got.Colour != [4]float32{1, 1, 1, 1} {
		t.Errorf("tint %v colour %v, want 0.5, 0.25, 1 and white", got.Tint.Mul, got.Colour)
	}
	if got := v.list.Ops[2].Colour; got != [4]float32{1, 1, 1, 1} {
		t.Errorf("grey pass at %v, want it bright", got)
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
		if op.Kind == OpLayerTiles {
			t.Error("the stage's layers are drawn under an EnvColor")
		}
	}
}

// system.go:3708-3849: under an EnvColor the lifebar's layers -1 and 0 are not
// drawn (Sanji's kick whitens the whole picture, the bars with it), nor the
// shadows, under or not; its layers 1 and 2 are, and so are the sprites on top.
func TestMatch_AnEnvColorHidesTheBarsAndTheShadowsNotWhatIsOnTop(t *testing.T) {
	v, f, _ := kfmFlow(t, 60)
	f.Lifebar = &game.HUDLifebar{}
	f.Match.Env = game.EnvColor{Color: [3]int{255, 255, 255}, Time: 5}
	for _, under := range []bool{false, true} {
		f.Match.Env.Under = under
		f.Match.FighterContext(0).LayerNo = 1
		var l List
		v.Match(&l, f)
		var layers []int
		top, shadows := 0, 0
		for _, op := range l.Ops {
			switch {
			case op.Kind == OpLifebar:
				layers = append(layers, op.Layer)
			case op.Kind == OpSprite && op.Shade == ShadeAddPass:
				shadows++
			case op.Kind == OpSprite && op.Sprite == Key{}: // player 1 standing
				top++
			}
		}
		if !slices.Equal(layers, []int{1, 2}) || top != 1 || shadows != 0 {
			t.Errorf("under %v: lifebar layers %v, %d sprites on top, %d shadows; want 1 and 2, 1 and none", under, layers, top, shadows)
		}
	}
}

// The reflection of a body is drawn with its whole palette effect, its colours
// times the stage's (withStackedColor, image.go:444-461): the victim of Sanji's
// kick, greyed then coloured, reflected pink where the real program's is green.
func TestMatch_AReflectionTakesTheWholePaletteEffectOfItsBody(t *testing.T) {
	v, f, _ := kfmFlow(t, 60)
	f.Match.FighterContext(1).PalFX = evaluator.PalFX{Time: 50, Color: 0, Hue: 0.25, Mul: [3]int{256, 128, 256}, Add: [3]int{100, 0, -180}}
	f.Match.Stage().Reflection = stage.Reflection{FighterImage: stage.FighterImage{Intensity: 128, Color: stage.RGB{R: 255, G: 255, B: 51}, XScale: 1, YScale: 1, YDelta: 1}}
	var l List
	v.Match(&l, f)
	want := f.Match.FighterTint(1)
	want.Mul[2] *= 0.2
	var tints []game.Tint
	for _, op := range l.Ops {
		if op.Kind == OpSprite && op.Shade == ShadePalFX && op.Colour[3] < 1 {
			tints = append(tints, op.Tint)
		}
	}
	if len(tints) != 1 || tints[0] != want {
		t.Errorf("the reflection's tints %+v, want one %+v", tints, want)
	}
}

// The screen shake moves the whole match together, up by the shake's offset
// (Ikemen GO draws the stage at y - shakeY, stage.go:693-696): a recorded Kira
// match shows the picture at the opposite side of where the game drew it, on
// every tick of her intro's shake (ticks 187 to 204). The painter adds nothing
// of its own.
func TestMatch_TheShakeMovesEveryQuadAndClipDownTogether(t *testing.T) {
	v, f, _ := kfmFlow(t, 60)
	var still, shaken List
	v.Match(&still, f)
	f.Match.Shake.Start(evaluator.ControllerEvent{Type: "EnvShake", Params: []evaluator.EventParam{
		{Name: "time", Values: []float64{5}}, {Name: "freq", Values: []float64{90}}, {Name: "ampl", Values: []float64{4}}}})
	f.Match.Shake.Step()
	v.Match(&shaken, f)
	offset := float32(f.Match.Shake.Offset() * game.ViewW / game.FighterSpace)
	if offset != 4 {
		t.Fatalf("shake offset %v, want 4", offset)
	}
	dy := float32(-4)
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
				t.Fatalf("op %d corner %d: %v moved to %v, want %v (up)", i, c, op.Quad[c], shaken.Ops[i].Quad[c], dy)
			}
		}
		moved++
	}
	if moved == 0 {
		t.Error("no sprite to move")
	}
}

// A screen-space explod stays where it is on the screen while the match shakes
// (anim.go:1573-1579): Kira's meter, 9 pixels off in a film of her throw.
func TestMatch_TheShakeLeavesAScreenExplodInPlace(t *testing.T) {
	v, f, _ := kfmFlow(t, 60)
	explods := f.Match.Explods(0)
	if len(explods) == 0 {
		t.Fatal("the intro's explods are gone at tick 60")
	}
	for i := range explods {
		explods[i].Space = "screen"
	}
	own := func() (quads [][4][2]float32) {
		var l List
		v.Match(&l, f)
		for _, op := range sprites(&l, 0) {
			if op.Sprite.Group == 191 {
				quads = append(quads, op.Quad)
			}
		}
		return quads
	}
	still := own()
	f.Match.Shake.Start(evaluator.ControllerEvent{Type: "EnvShake", Params: []evaluator.EventParam{
		{Name: "time", Values: []float64{10}}, {Name: "ampl", Values: []float64{12}}, {Name: "phase", Values: []float64{90}},
	}})
	f.Match.Shake.Step()
	if shaken := own(); len(still) == 0 || !slices.Equal(shaken, still) {
		t.Errorf("the screen explods move from %v to %v", still, shaken)
	}
}

// An explod with vfacing = -1 is drawn upside down about its axis (Explod.cueDraw, v1.0.0, char.go:2227-2230):
// each corner as far below the explod's place as it was above.
func TestMatch_AnExplodOfVFacingMinusOneIsUpsideDown(t *testing.T) {
	v, f, _ := kfmFlow(t, 60)
	explods := f.Match.Explods(0)
	if len(explods) == 0 {
		t.Fatal("the intro's explods are gone at tick 60")
	}
	own := func() (quads [][4][2]float32) {
		var l List
		v.Match(&l, f)
		for _, op := range sprites(&l, 0) {
			if op.Sprite.Group == 191 {
				quads = append(quads, op.Quad)
			}
		}
		return quads
	}
	upright := own()
	for i := range explods {
		explods[i].VFlip = true
	}
	flipped := own()
	if len(upright) == 0 || len(flipped) != len(upright) {
		t.Fatalf("%d explods drawn, then %d", len(upright), len(flipped))
	}
	for i, quad := range upright {
		axis := (quad[0][1] + flipped[i][0][1]) / 2
		for c := range quad {
			if quad[c][0] != flipped[i][c][0] || !near(flipped[i][c][1]-axis, axis-quad[c][1]) {
				t.Errorf("explod %d, corner %d: %v upright, %v flipped, not mirrored about row %v", i, c, quad[c], flipped[i][c], axis)
			}
		}
	}
}

// An explod of angle 90 is drawn a quarter turn counter-clockwise about its axis: every side keeps its length and turns.
func TestMatch_AnExplodIsTurnedByItsAngle(t *testing.T) {
	v, f, _ := kfmFlow(t, 60)
	own := func() [4][2]float32 {
		var l List
		v.Match(&l, f)
		for _, op := range sprites(&l, 0) {
			if op.Sprite.Group == 191 {
				return op.Quad
			}
		}
		t.Fatal("the intro's explod is not drawn")
		return [4][2]float32{}
	}
	upright := own()
	explods := f.Match.Explods(0)
	for i := range explods {
		explods[i].Angle = 90
	}
	turned := own()
	for c := range upright {
		next := (c + 1) % 4
		x, y := upright[next][0]-upright[c][0], upright[next][1]-upright[c][1]
		if gotX, gotY := turned[next][0]-turned[c][0], turned[next][1]-turned[c][1]; !near(gotX, y) || !near(gotY, -x) {
			t.Errorf("side %d: %v, %v, want %v, %v", c, gotX, gotY, y, -x)
		}
	}
}

// What the stage leaves bare is black, not the program's own background: the
// edge the shake uncovers.
func TestMatch_WhatTheStageLeavesBareIsBlack(t *testing.T) {
	v, f, _ := kfmFlow(t, 60)
	var l List
	v.Match(&l, f)
	if op := l.Ops[0]; op.Kind != OpRect || op.Colour != [4]float32{0, 0, 0, 1} || op.Quad != box(0, 0, ViewWidth, ViewHeight) {
		t.Errorf("first op %+v, want the whole view in black", op)
	}
}

// A stage's own colour is there in the place of black, magenta when it asks for
// its debug one, black again while a fighter asserts nobg (system.go:3708-3727).
func TestMatch_TheStageSaysTheColourOfWhatItLeavesBare(t *testing.T) {
	v, f, _ := kfmFlow(t, 60)
	backdrop := func() [4]float32 {
		var l List
		v.Match(&l, f)
		if op := l.Ops[0]; op.Kind != OpRect || op.Quad != box(0, 0, ViewWidth, ViewHeight) {
			t.Fatalf("first op %+v, want the whole view filled", op)
		}
		return l.Ops[0].Colour
	}
	// Each channel is the low byte of its number.
	f.Stage.BGdef.ClearColor = stage.RGB{R: 255, G: 51, B: 256}
	if got := backdrop(); got != [4]float32{1, .2, 0, 1} {
		t.Errorf("bgclearcolor 255,51,256 fills with %v, want 1, 0.2, 0", got)
	}
	f.Stage.BGdef.DebugBG = true
	if got := backdrop(); got != [4]float32{1, 0, 1, 1} {
		t.Errorf("debugbg fills with %v, want magenta", got)
	}
	assertFlag(f, "nobg")
	if got := backdrop(); got != [4]float32{0, 0, 0, 1} {
		t.Errorf("nobg fills with %v, want black", got)
	}
}

func assertFlag(f *game.Flow, flag string) {
	_ = f.Match.FighterContext(0).Asserted.Set(flag, true)
}

// nobg hides the stage behind the fighters, nofg what is in front of them
// (system.go:3729, 3746, 3825).
func TestMatch_NoBGAndNoFGHideTheStage(t *testing.T) {
	st, err := game.LoadStage(os.DirFS(reference), "stages/stage0.def")
	if err != nil {
		t.Fatal(err)
	}
	inFront := st.Elements[0]
	inFront.LayerNo = 1
	st.Elements = append(st.Elements, inFront)
	v, f, _ := kfmFlowOn(t, 60, st)
	layers := func() (behind, front int) {
		var l List
		v.Match(&l, f)
		fighterSeen := false
		for _, op := range l.Ops {
			if op.Kind == OpSprite && op.Sprite.Sheet >= 0 {
				fighterSeen = true
			}
			if op.Kind != OpLayerTiles {
				continue
			}
			if fighterSeen {
				front++
			} else {
				behind++
			}
		}
		return behind, front
	}
	behind, front := layers()
	if behind == 0 || front == 0 {
		t.Fatalf("%d layers behind the fighters and %d in front, want both", behind, front)
	}
	assertFlag(f, "nofg")
	if b, front := layers(); b != behind || front != 0 {
		t.Errorf("nofg leaves %d layers behind and %d in front, want %d and 0", b, front, behind)
	}
	assertFlag(f, "nobg")
	if b, _ := layers(); b != 0 {
		t.Errorf("nobg leaves %d layers behind the fighters, want none", b)
	}
}

// depthFlow is kfmFlow on the reference stage with the lines of extra put in
// front of it, which its own sections of the same name then lose to.
func depthFlow(t *testing.T, extra string) (*View, *game.Flow) {
	t.Helper()
	def, err := os.ReadFile(reference + "/stages/stage0.def")
	if err != nil {
		t.Fatal(err)
	}
	st, err := stage.Parse(strings.NewReader(extra + string(def)))
	if err != nil {
		t.Fatal(err)
	}
	v, f, _ := kfmFlowOn(t, 60, &st)
	return v, f
}

// spriteSpan is the box of player 1's sprite.
func spriteSpan(t *testing.T, v *View, f *game.Flow) (x0, y0, x1, y1 float32) {
	t.Helper()
	var l List
	v.Match(&l, f)
	drawn := sprites(&l, f.Match.SheetOf(0))
	if len(drawn) == 0 {
		t.Fatal("player 1 is not drawn")
	}
	// Its intro shows small sprites too: the body is the tallest.
	q := slices.MaxFunc(drawn, func(a, b Op) int { return cmp.Compare(a.Quad[2][1]-a.Quad[0][1], b.Quad[2][1]-b.Quad[0][1]) }).Quad
	return q[0][0], q[0][1], q[2][0], q[2][1]
}

const noDepth = "[Info]\nname = x\nmugenversion = 1.1\n"

// An old stage's topscale draws the fighters smaller about their feet, then the
// whole field smaller about the camera's middle: Ikemen GO multiplies it in
// twice (char.go:13506-13521, camera.go:279), as pictures of the bonus stages of
// Street Fighter II in the real program show.
func TestMatch_TheStagesScalingSizesAFighterAboutItsFeet(t *testing.T) {
	v, f := depthFlow(t, noDepth)
	x0, y0, x1, y1 := spriteSpan(t, v, f)
	v, f = depthFlow(t, "[Info]\nname = x\n[Scaling]\ntopz = 0\nbotz = 50\ntopscale = .5\nbotscale = .5\n")
	hx0, hy0, hx1, hy1 := spriteSpan(t, v, f)
	sx, sy := fighterAt(f.Match, 0, v.groundY, float32(v.camX))
	half := func(p, pivot float32) float32 { return pivot + (p-pivot)/2 }
	want := [4]float32{half(half(x0, sx), ViewWidth/2), half(half(y0, sy), v.groundY), half(half(x1, sx), ViewWidth/2), half(half(y1, sy), v.groundY)}
	for i, got := range [4]float32{hx0, hy0, hx1, hy1} {
		if !near(got, want[i]) {
			t.Fatalf("sprite at %v,%v %v,%v, want %v", hx0, hy0, hx1, hy1, want)
		}
	}
}

// Between open bounds the depth also moves a fighter: down by the depth, and
// towards the camera's middle by its size.
func TestMatch_AnOpenStageDrawsAFighterAtItsDepth(t *testing.T) {
	v, f := depthFlow(t, noDepth)
	x0, y0, _, _ := spriteSpan(t, v, f)
	v, f = depthFlow(t, "[Info]\nname = x\n[PlayerInfo]\np1startx = -70\np2startx = 70\np1facing = 1\np2facing = -1\nleftbound = -1000\nrightbound = 1000\ntopbound = -40\nbotbound = 40\np1startz = -20\np2startz = -20\n[Scaling]\ntopz = 0\nbotz = 40\ntopscale = 1\nbotscale = 1.5\n")
	dx0, dy0, _, _ := spriteSpan(t, v, f)
	const size = .75
	if want := ViewWidth/2 + (x0-ViewWidth/2)*size; !near(dx0, want) {
		t.Errorf("left edge at %v, want %v", dx0, want)
	}
	if want := v.groundY + (y0-v.groundY)*size - 20; !near(dy0, want) {
		t.Errorf("top edge at %v, want %v", dy0, want)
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

// The boxes outlined are the boxes tested: a TransformClsn turns them, an OverrideClsn takes them away.
func TestMatch_TheClsnViewFollowsTransformClsnAndOverrideClsn(t *testing.T) {
	v, f, _ := kfmFlow(t, 60)
	f.ClsnDisplay = true
	blueEdges := func() (flat, slanted int) {
		var l List
		v.Match(&l, f)
		for _, op := range l.Ops {
			if op.Kind != OpRect || op.Colour != [4]float32{0, 0, 1, 1} {
				continue
			}
			if op.Quad[0][1] == op.Quad[1][1] {
				flat++
			} else {
				slanted++
			}
		}
		return flat, slanted
	}
	boxes := func(slot int) int {
		fr, _ := f.Match.AnimFrame(f.Match.Anim[slot])
		return 4 * len(fr.Clsn2)
	}
	f.Match.FighterContext(0).ClsnChanges.Angle = 30
	if flat, slanted := blueEdges(); flat != boxes(1) || slanted != boxes(0) {
		t.Errorf("turned by 30 degrees: %d flat and %d slanted edges, want %d and %d", flat, slanted, boxes(1), boxes(0))
	}
	f.Match.FighterContext(0).ClsnChanges.Angle = 0
	f.Match.FighterContext(0).ClsnChanges.Overrides = []evaluator.ClsnOverride{{Group: 2, Index: -1}}
	if flat, slanted := blueEdges(); flat != boxes(1) || slanted != 0 {
		t.Errorf("boxes taken away: %d flat and %d slanted edges, want %d and 0", flat, slanted, boxes(1))
	}
}

// With the stage's shadow on, each fighter casts a shadow drawn before any
// fighter, as two passes (what is behind darkens, the colour is subtracted)
// only when the stage asks for the second.
func TestMatch_ShadowsAreDrawnUnderTheFighters(t *testing.T) {
	v, f, _ := kfmFlow(t, 60)
	f.Match.Stage().Shadow.Intensity, f.Match.Stage().Shadow.XScale, f.Match.Stage().Shadow.YScale, f.Match.Stage().Shadow.YDelta = 96, 1, 0.3, 1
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
	f.Match.Stage().Shadow.Intensity, f.Match.Stage().Shadow.XScale, f.Match.Stage().Shadow.YScale, f.Match.Stage().Shadow.YDelta = 96, 1, 0.3, 1
	f.ClsnDisplay = true
	var l List
	v.Match(&l, f)
	if got := testing.AllocsPerRun(20, func() { v.Match(&l, f) }); got != 0 {
		t.Errorf("a frame allocates %v times, want 0", got)
	}
}

func BenchmarkMatch_ComposesAFrame(b *testing.B) {
	v, f, _ := kfmFlow(b, 200)
	f.Match.Stage().Shadow.Intensity, f.Match.Stage().Shadow.XScale, f.Match.Stage().Shadow.YScale, f.Match.Stage().Shadow.YDelta = 96, 1, 0.3, 1
	var l List
	v.Match(&l, f)
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		v.Match(&l, f)
	}
}

// lazyView is the view of f loaded lazily, with what it was handed to upload.
func lazyView(f *game.Flow, uploaded map[Key][2]int) *View {
	v := New()
	v.LoadLazy(f, func(k Key, _ []color.RGBA, w, h int) { uploaded[k] = [2]int{w, h} }, func(Key, game.Remap, []color.RGBA, int, int) {})
	return v
}

// A lazy view decodes a fighter's sprite when the match first draws it, and
// composes the very list a view that decoded everything up front composes.
func TestLoadLazy_ComposesTheSameListAsLoadAndDecodesOnlyWhatIsDrawn(t *testing.T) {
	eager, f, all := kfmFlow(t, 60)
	var want List
	eager.Match(&want, f)

	uploaded := map[Key][2]int{}
	lazy := lazyView(f, uploaded)
	for k := range uploaded {
		if k.Sheet >= 0 || k.Sheet == SheetStage || k.Sheet == SheetStageOpaque {
			t.Fatalf("sprite %+v decoded before anything is drawn", k)
		}
	}
	var got List
	lazy.Match(&got, f)
	if len(got.Ops) != len(want.Ops) {
		t.Fatalf("%d ops, want %d", len(got.Ops), len(want.Ops))
	}
	for i := range want.Ops {
		if got.Ops[i] != want.Ops[i] {
			t.Fatalf("op %d = %+v, want %+v", i, got.Ops[i], want.Ops[i])
		}
	}
	fighters := 0
	for k := range uploaded {
		if k.Sheet >= 0 {
			fighters++
		}
	}
	if fighters == 0 || fighters >= 10 || fighters >= len(all)/10 {
		t.Errorf("%d fighter sprites decoded for one frame, of %d the match has", fighters, len(all))
	}
}

// The second frame of a lazy view decodes nothing and allocates nothing.
func TestLoadLazy_AllocatesNothingOnceTheSpritesAreDecoded(t *testing.T) {
	_, f, _ := kfmFlow(t, 60)
	v := lazyView(f, map[Key][2]int{})
	var l List
	v.Match(&l, f)
	if got := testing.AllocsPerRun(20, func() { v.Match(&l, f) }); got != 0 {
		t.Errorf("a frame allocates %v times, want 0", got)
	}
}

// A remap is decoded once, the first time an op asks for it, and a view that
// is not lazy leaves it to its painter.
func TestLoadLazy_ARemapIsDecodedOnceAndAnEagerViewLeavesItAlone(t *testing.T) {
	_, f, _ := kfmFlow(t, 60)
	remaps := 0
	v := New()
	v.LoadLazy(f, func(Key, []color.RGBA, int, int) {}, func(Key, game.Remap, []color.RGBA, int, int) { remaps++ })
	var l List
	v.Match(&l, f)
	fr, _ := f.Match.AnimFrame(f.Match.Anim[0])
	k := Key{Sheet: f.Match.SheetOf(0), Group: fr.Group, Image: fr.Image}
	remap := game.Remap{On: true, Group: 1, Item: 1}
	for range 3 {
		if got := v.usableRemap(k, remap); got != remap {
			t.Fatalf("remap = %+v, want %+v", got, remap)
		}
	}
	if remaps != 1 {
		t.Errorf("remapped sprite handed over %d times, want once", remaps)
	}
	if got := New().usableRemap(k, remap); got != remap {
		t.Errorf("an eager view changed the remap: %+v", got)
	}
}

// kfm's stand animation (action 0) shows sprite 0,0 for 10 ticks, 0,1 for 7, then 0,2.
// A fighter is drawn with what the engine says it is drawn with (Context.Drawn), not
// with the animation it is at.
func TestMatch_DrawsTheElementTheEngineSays(t *testing.T) {
	v, f, _ := kfmFlow(t, 60)
	f.Match.Anim[0] = game.Anim{No: 0, Time: 30, Owner: 0}
	for _, c := range []struct{ time, image int }{{0, 0}, {9, 0}, {10, 1}, {16, 1}, {17, 2}} {
		f.Match.FighterContext(0).Drawn = evaluator.DrawnAnim{No: 0, Time: c.time}
		var l List
		v.Match(&l, f)
		got := -1
		for _, op := range sprites(&l, 0) {
			got = op.Sprite.Image
		}
		if got != c.image {
			t.Errorf("drawn at %d: sprite 0,%d drawn, want 0,%d", c.time, got, c.image)
		}
	}
}

// The ghosts of an afterimage in add1 keep half of what is behind them (alphas 255
// and 128, v1.0.0, compiler.go:6439-6441), then are added: a black pass that darkens,
// one for the sprite and one for its added colour. (The fighter and its shadow are
// drawn with a normal blend.)
func TestMatch_AGhostInAdd1DarkensWhatIsBehindItByHalf(t *testing.T) {
	v, f, _ := kfmFlow(t, 60)
	trail := &f.Match.AfterImages[0]
	trail.Start(evaluator.ControllerEvent{Type: "AfterImage", Params: []evaluator.EventParam{
		{Name: "time", Values: []float64{-1}}, {Name: "framegap", Values: []float64{1}}, {Name: "length", Values: []float64{1}}, {Name: "trans", Raw: "add1"}}}, true)
	ghost := game.Ghost{Anim: game.Anim{No: 0, Time: 0}, Scale: [2]float64{1, 1}, Facing: match.FacingRight, Priority: -2}
	trail.Record(ghost, false)
	trail.Record(ghost, false)
	var l List
	v.Match(&l, f)
	var passes []Op
	for _, op := range l.Ops {
		ghostPass := op.Blend != game.BlendNormal || (op.Shade == ShadeTexture && op.Colour[0] == 0 && op.Colour[1] == 0 && op.Colour[2] == 0)
		if op.Kind == OpSprite && op.Sprite.Sheet == 0 && op.Sprite.Group == 0 && op.Sprite.Image == 0 && ghostPass {
			passes = append(passes, op)
		}
	}
	if len(passes) != 3 {
		t.Fatalf("%d passes, want 3: %+v", len(passes), passes)
	}
	if passes[0].Blend != game.BlendNormal || passes[0].Colour != [4]float32{0, 0, 0, 127.0 / 255} {
		t.Errorf("first pass = blend %v colour %v, want black over what is behind at 127/255", passes[0].Blend, passes[0].Colour)
	}
	if passes[1].Blend != game.BlendAdd || passes[1].Colour != [4]float32{120.0 / 256, 120.0 / 256, 220.0 / 256, 1} {
		t.Errorf("second pass = %v %v, want the sprite added in palcontrast", passes[1].Blend, passes[1].Colour)
	}
	if passes[2].Blend != game.BlendAdd || passes[2].Shade != ShadeAddPass || passes[2].Colour[0] != float32(30.0)/255*(120.0/256) {
		t.Errorf("third pass = %+v, want palbright added before palcontrast multiplies (sprite.frag.glsl:120-123)", passes[2])
	}
}

// A thrown fighter plays its thrower's animation with its own sprites: the
// ops name its own sheet, whatever animation owner the frame comes from.
func TestMatch_AThrownFighterIsDrawnWithItsOwnSprites(t *testing.T) {
	v, f, _ := kfmFlow(t, 60)
	f.Match.FighterContext(1).Drawn = evaluator.DrawnAnim{No: 0, Time: 19, Source: evaluator.AnimSource{Anim: 1}}
	var l List
	v.Match(&l, f)
	own, others := 0, 0
	for _, op := range sprites(&l, 1) {
		if op.Sprite.Group == 0 && op.Quad[0][0] > 160 {
			own++
		}
	}
	for _, op := range l.Ops {
		if op.Kind == OpSprite && op.Shade == ShadeTexture && op.Sprite.Sheet == 0 && op.Sprite.Group == 0 && op.Quad[0][0] > 160 {
			others++
		}
	}
	if own == 0 || others != 0 {
		t.Errorf("%d ops of player 2's own sheet and %d of its thrower's on player 2's side, want its own only", own, others)
	}
}

// With spriteplayerno a fighter is drawn with the sprites of the player it names, its own animation: the ops on its
// side name that player's sheet.
func TestMatch_AFighterWithAnotherPlayersSpritesIsDrawnWithThem(t *testing.T) {
	v, f, _ := kfmFlow(t, 60)
	f.Match.FighterContext(1).Drawn = evaluator.DrawnAnim{No: 0, Time: 19, Source: evaluator.AnimSource{Sprites: 1}}
	var l List
	v.Match(&l, f)
	own, others := 0, 0
	for _, op := range l.Ops {
		if op.Kind != OpSprite || op.Shade != ShadeTexture || op.Sprite.Group != 0 || op.Quad[0][0] <= 160 {
			continue
		}
		if op.Sprite.Sheet == 1 {
			own++
		} else {
			others++
		}
	}
	if others == 0 || own != 0 {
		t.Errorf("%d ops of player 2's own sheet and %d of player 1's on player 2's side, want player 1's only", own, others)
	}
}

// The shadow of a fighter drawn with another player's sprites is cast from those sprites.
func TestMatch_AFighterWithAnotherPlayersSpritesCastsItsShadowFromThem(t *testing.T) {
	v, f, _ := kfmFlow(t, 60)
	f.Match.Stage().Shadow.Intensity, f.Match.Stage().Shadow.XScale, f.Match.Stage().Shadow.YScale, f.Match.Stage().Shadow.YDelta = 96, 1, 0.3, 1
	f.Match.FighterContext(1).Drawn = evaluator.DrawnAnim{No: 0, Time: 19, Source: evaluator.AnimSource{Sprites: 1}}
	var l List
	v.Match(&l, f)
	shadows := map[int]int{}
	for _, op := range l.Ops {
		if op.Kind == OpSprite && op.Shade == ShadeAddPass && op.Blend == game.BlendNormal && op.Sprite.Sheet >= 0 {
			shadows[op.Sprite.Sheet]++
		}
	}
	if shadows[0] != 2 || shadows[1] != 0 {
		t.Errorf("shadows by sheet = %v, want both from player 1's sprites", shadows)
	}
}

// The shadow of a thrown fighter is cast from its own sprites too.
func TestMatch_AThrownFightersShadowIsCastFromItsOwnSprites(t *testing.T) {
	v, f, _ := kfmFlow(t, 60)
	f.Match.Stage().Shadow.Intensity, f.Match.Stage().Shadow.XScale, f.Match.Stage().Shadow.YScale, f.Match.Stage().Shadow.YDelta = 96, 1, 0.3, 1
	f.Match.FighterContext(1).Drawn = evaluator.DrawnAnim{No: 0, Time: 19, Source: evaluator.AnimSource{Anim: 1}}
	var l List
	v.Match(&l, f)
	shadows := map[int]int{}
	for _, op := range l.Ops {
		if op.Kind == OpSprite && op.Shade == ShadeAddPass && op.Blend == game.BlendNormal && op.Sprite.Sheet >= 0 {
			shadows[op.Sprite.Sheet]++
		}
	}
	if shadows[0] != 1 || shadows[1] != 1 {
		t.Errorf("shadows by sheet = %v, want one each", shadows)
	}
}

// A sprite no animation of the fighter names, which a thrower's animation can
// ask of its own sheet, is decoded when it is first drawn, whichever way the
// view was loaded.
func TestLoad_ADecodesASpriteNoAnimationNamedWhenItIsFirstDrawn(t *testing.T) {
	v, f, _ := kfmFlow(t, 0)
	k := Key{Sheet: 0, Group: 0, Image: 0}
	delete(v.sizes, k)
	decoded := 0
	v.lazy.upload = func(Key, []color.RGBA, int, int) { decoded++ }
	if _, found := v.size(k); !found || decoded != 1 {
		t.Fatalf("found %v after %d decodings, want it found after one", found, decoded)
	}
	v.size(k)
	if decoded != 1 {
		t.Errorf("decoded %d times, want once", decoded)
	}
	_ = f
}

// A fighter under a Trans controller is drawn with its type and alpha, one
// that asserts invisible not at all: the same rule a helper follows (the
// context's, game.Drawn).
func TestMatch_ATransAndAnInvisibleFighterFollowTheirContext(t *testing.T) {
	v, f, _ := kfmFlow(t, 60)
	f.Match.FighterContext(0).Trans, f.Match.FighterContext(0).TransAlpha = "add", [2]int{255, 255}
	if err := f.Match.FighterContext(1).Asserted.Set("invisible", true); err != nil {
		t.Fatal(err)
	}
	var l List
	v.Match(&l, f)
	one := sprites(&l, 0)
	var stand *Op
	for i := range one {
		if one[i].Sprite.Group == 0 {
			stand = &one[i]
		}
	}
	if stand == nil || stand.Blend != game.BlendAdd {
		t.Fatalf("player 1's stand sprite = %+v, want drawn with an add blend", stand)
	}
	for _, op := range sprites(&l, 1) {
		if op.Sprite.Group == 0 {
			t.Errorf("player 2 asserts invisible and is drawn: %+v", op)
		}
	}
}

// A fighter under Trans add with alphas 64,100 darkens what is behind it by 155/255 where the sprite is, then adds the
// sprite at 64/255 (v1.0.0, render.go:770-940): a faint addition, not the full one an add without alphas draws. With
// 64,192, which sum to 256, the destination is 191 and it is the sprite over what is behind it at 64/255, in one pass
// (anim.go:834-870).
func TestMatch_AFighterInAddWithAlphasIsBlendedByThem(t *testing.T) {
	standPasses := func(alpha [2]int) []Op {
		v, f, _ := kfmFlow(t, 60)
		f.Match.FighterContext(0).Trans, f.Match.FighterContext(0).TransAlpha = "add", alpha
		var l List
		v.Match(&l, f)
		var stand []Op
		for _, op := range sprites(&l, 0) {
			if op.Sprite.Group == 0 && op.Shade == ShadeTexture {
				stand = append(stand, op)
			}
		}
		return stand
	}
	stand := standPasses([2]int{64, 100})
	if len(stand) != 2 {
		t.Fatalf("add 64,100: %d passes, want 2: %+v", len(stand), stand)
	}
	if stand[0].Blend != game.BlendNormal || stand[0].Colour != [4]float32{0, 0, 0, 155.0 / 255} {
		t.Errorf("first pass = blend %v colour %v, want black at 155/255", stand[0].Blend, stand[0].Colour)
	}
	if stand[1].Blend != game.BlendAdd || stand[1].Colour != [4]float32{1, 1, 1, 64.0 / 255} {
		t.Errorf("second pass = blend %v colour %v, want the sprite added at 64/255", stand[1].Blend, stand[1].Colour)
	}
	stand = standPasses([2]int{64, 192})
	if len(stand) != 1 || stand[0].Blend != game.BlendNormal || stand[0].Colour != [4]float32{1, 1, 1, 64.0 / 255} {
		t.Errorf("add 64,192: %+v, want one plain pass at 64/255", stand)
	}
}

// The copies of a layer are one op, and a copy no pixel of the view can show
// is not in it: a layer tiled across a stage 1000 units wide sends the copies of
// the screen only.
func TestMatch_ALayersCopiesAreOneRunOfTheOnesTheViewShows(t *testing.T) {
	v, f, _ := kfmFlow(t, 60)
	var l List
	v.Match(&l, f)
	for _, op := range l.Ops {
		if op.Kind != OpLayerTiles {
			continue
		}
		r := &op.Run
		for ty := r.FirstY; ty < r.FirstY+r.CountY; ty++ {
			for tx := r.FirstX; tx < r.FirstX+r.CountX; tx++ {
				s := r.Shape(tx, ty)
				if !touchesView(&s) {
					// the run is the bounds of the visible copies: only a copy at its corner may miss
					if (tx != r.FirstX && tx != r.FirstX+r.CountX-1) && (ty != r.FirstY && ty != r.FirstY+r.CountY-1) {
						t.Errorf("copy %d,%d of the run is outside the view: %v", tx, ty, s)
					}
				}
			}
		}
	}
}

func TestTouchesView(t *testing.T) {
	for _, c := range []struct {
		name  string
		shape [6]float32
		want  bool
	}{
		{"inside", [6]float32{10, 20, 10, 20, 10, 20}, true},
		{"left of the view", [6]float32{-50, 20, -50, 20, 10, 20}, false},
		{"right of the view", [6]float32{330, 20, 330, 20, 10, 20}, false},
		{"above the view", [6]float32{10, 20, 10, 20, -50, 20}, false},
		{"below the view", [6]float32{10, 20, 10, 20, 250, 20}, false},
		{"a trapezoid whose bottom edge reaches in", [6]float32{-60, 20, -10, 80, 10, 20}, true},
		{"a mirrored copy (negative width) reaching in", [6]float32{10, -30, 10, -30, 10, 20}, true},
		{"a mirrored copy (negative height) reaching in", [6]float32{10, 20, 10, 20, 20, -40}, true},
		{"just over the edge, within the pixel kept for the rows", [6]float32{320.5, 20, 320.5, 20, 10, 20}, true},
	} {
		if got := touchesView(&c.shape); got != c.want {
			t.Errorf("%s: touchesView = %v, want %v", c.name, got, c.want)
		}
	}
}

func TestTileRun_ShapeIsTheCopyAStepAwayWithTheShakeAdded(t *testing.T) {
	r := TileRun{X: 10, Y: 20, StepX: 16, StepY: 8, BottomX: 12, BottomStepX: 14, Width: 15, BottomWidth: 13, Height: 7, Shift: 3}
	want := [6]float32{10 + 2*16, 15, 12 + 2*14, 13, 20 + 3*8 + 3, 7}
	if got := r.Shape(2, 3); got != want {
		t.Errorf("Shape(2, 3) = %v, want %v", got, want)
	}
}

// A lazy view composes the stage's layers from the sizes in the sheet's
// headers and decodes their pixels afterwards, a slice at a time: the frame
// that first draws the stage does not wait for them.
func TestLoadLazy_TheStagePixelsAreDecodedInSlicesAfterTheFrame(t *testing.T) {
	_, f, _ := kfmFlow(t, 60)
	uploaded := map[Key][2]int{}
	v := lazyView(f, uploaded)
	var l List
	v.Match(&l, f)
	stageSprites := func() int {
		n := 0
		for k := range uploaded {
			if k.Sheet == SheetStage || k.Sheet == SheetStageOpaque {
				n++
			}
		}
		return n
	}
	if stageSprites() != 0 {
		t.Fatalf("%d stage sprites decoded by the frame, want none", stageSprites())
	}
	pending := v.StagePending()
	if pending < 2 {
		t.Fatalf("%d stage sprites wait for their pixels, want the sprites the layers draw (at least 2)", pending)
	}
	// A slice decodes at least one sprite, so a call always makes progress.
	if got := v.DecodeStage(0); got != pending-1 {
		t.Errorf("DecodeStage(0) left %d, want %d", got, pending-1)
	}
	for v.DecodeStage(time.Hour) > 0 {
	}
	if got := stageSprites(); got != pending {
		t.Errorf("%d stage sprites handed over, want %d", got, pending)
	}
	for k, size := range uploaded {
		if k.Sheet != SheetStage && k.Sheet != SheetStageOpaque {
			continue
		}
		if want := v.sizes[k]; size != [2]int{want.W, want.H} {
			t.Errorf("sprite %+v decoded %v, its size in the list is %dx%d", k, size, want.W, want.H)
		}
	}
	if v.StagePending() != 0 {
		t.Errorf("%d still pending after the last slice", v.StagePending())
	}
}

// The web decodes the queued stage sprites in a worker: the view hands the
// queue over, with the sheet's bytes, and a frame that draws the sprites again
// does not queue them a second time. What the worker could not do goes back.
func TestStageJobs_TheQueueIsHandedOverOnceWithTheSheetAndCanComeBack(t *testing.T) {
	_, f, _ := kfmFlow(t, 60)
	uploaded := map[Key][2]int{}
	v := lazyView(f, uploaded)
	var l List
	v.Match(&l, f)
	pending := v.StagePending()

	jobs := v.TakeStageJobs()

	if len(jobs) != pending || v.StagePending() != 0 {
		t.Fatalf("%d jobs for %d pending, %d left; want all of them taken", len(jobs), pending, v.StagePending())
	}
	if len(v.StageSheet()) == 0 {
		t.Error("no sheet to decode the jobs from")
	}
	v.Match(&l, f)
	if v.StagePending() != 0 {
		t.Errorf("%d queued again by the next frame, want none", v.StagePending())
	}
	v.RequeueStage(jobs[:1])
	if v.StagePending() != 1 || v.DecodeStage(time.Hour) != 0 {
		t.Fatalf("a job put back is decoded here: pending %d", v.StagePending())
	}
	if _, done := uploaded[jobs[0]]; !done {
		t.Errorf("job %+v put back was not decoded", jobs[0])
	}
}

// With a lifebar the list says where the lifebar's layers go among the match's
// sprites (Ikemen GO's passes, system.go:3731-3843): layers -1 and 0 under the
// fighters (the sprites of layer 0), layer 1 over them and the stage's front
// layers, layer 2 over everything. Without one nothing is added.
func TestMatch_MarksWhereTheLifebarLayersAreDrawn(t *testing.T) {
	v, f, _ := kfmFlow(t, 60)
	var l List
	v.Match(&l, f)
	for _, op := range l.Ops {
		if op.Kind == OpLifebar {
			t.Fatal("a match without a lifebar has a lifebar marker")
		}
	}
	f.Lifebar = &game.HUDLifebar{}
	v.Match(&l, f)
	at := map[int]int{}
	firstFighter, lastFighter := -1, -1
	for i, op := range l.Ops {
		switch {
		case op.Kind == OpLifebar:
			at[op.Layer] = i
		case op.Kind == OpSprite && op.Sprite.Sheet >= 0 && op.Shade == ShadeTexture:
			if firstFighter < 0 {
				firstFighter = i
			}
			lastFighter = i
		}
	}
	if len(at) != 4 {
		t.Fatalf("markers for layers %v, want -1, 0, 1 and 2", at)
	}
	if !(at[-1] < at[0] && at[0] < firstFighter && lastFighter < at[1] && at[1] < at[2]) {
		t.Errorf("markers %v with the fighters' sprites from %d to %d: want -1 and 0 before them, 1 after them, 2 last", at, firstFighter, lastFighter)
	}
	if at[2] != len(l.Ops)-1 {
		t.Errorf("the marker of layer 2 is op %d of %d, want the last", at[2], len(l.Ops))
	}
	f.HideLifebars = true
	v.Match(&l, f)
	for _, op := range l.Ops {
		if op.Kind == OpLifebar {
			t.Fatal("a match whose bars are hidden has a lifebar marker")
		}
	}
}

// A fighter being hit is drawn one unit against its facing on every other tick of its
// state (char.go:13619-13621).
func TestMatch_AFighterBeingHitIsDrawnOneUnitBackOnEveryOtherTick(t *testing.T) {
	v, f, _ := kfmFlow(t, 60)
	m := f.Match
	leftOfP1 := func() float32 {
		var l List
		v.Match(&l, f)
		fr, _ := m.AnimFrame(m.Anim[0])
		for _, op := range sprites(&l, m.SheetOf(0)) {
			if op.Sprite.Group == fr.Group && op.Sprite.Image == fr.Image {
				return op.Quad[0][0]
			}
		}
		t.Fatal("P1's sprite is not drawn")
		return 0
	}
	ctx := m.FighterContext(0)
	ctx.GetHit.HitShakeTime = 4
	ctx.Time = 2
	still := leftOfP1()
	ctx.Time = 3
	if got := leftOfP1() - still; !near(got, -1) {
		t.Errorf("a shaking fighter facing right is drawn %v further along x, want -1", got)
	}
}

// The fighters stand on the element zoffsetlink names, and move with it
// (src/stage.go:1855-1858, src/camera.go:207-213 @ v1.0.0).
func TestMatch_TheFightersFollowTheElementOfZOffsetLink(t *testing.T) {
	still, stillFlow := depthFlow(t, noDepth+"[StageInfo]\nzoffset = 190\n")
	moving, movingFlow := depthFlow(t, noDepth+"[StageInfo]\nzoffset = 190\nzoffsetlink = 77\n[BG boat]\ntype = normal\nspriteno = 0,0\nid = 77\nvelocity = 0,0.25\n")
	_, _, _, want := spriteSpan(t, still, stillFlow)
	_, _, _, got := spriteSpan(t, moving, movingFlow)
	want += 60 * 0.25 * float32(moving.stageScale)
	if !near(got, want) {
		t.Errorf("the feet are at %v, want %v", got, want)
	}
}

// Ikemen GO takes a shadow's colour at its weight twice: in the shader, then
// in the blend (src/anim.go:1139-1144, src/shaders/sprite.frag.glsl:122-129 @
// v1.0.0).
func TestMatch_AColouredShadowIsTakenAtItsWeightTwice(t *testing.T) {
	v, f, _ := kfmFlow(t, 60)
	f.Match.Stage().Shadow = stage.FighterImage{Intensity: 102, XScale: 1, YScale: 0.3, YDelta: 1, Color: stage.RGB{R: 255, G: 51}}
	var l List
	v.Match(&l, f)
	for _, op := range l.Ops {
		if op.Kind == OpSprite && op.Shade == ShadeAddPass && op.Blend == game.BlendNormal && op.Sprite.Sheet >= 0 {
			// The colour itself is whole numbers of 255, once times 255/256.
			if !near(op.Colour[0], 254.0/255*0.4) || !near(op.Colour[1], 50.0/255*0.4) || op.Colour[2] != 0 || !near(op.Colour[3], 0.4) {
				t.Errorf("colour %v, want 254, 50 and 0 of 255, times 0.4, at 0.4", op.Colour)
			}
			return
		}
	}
	t.Fatal("no shadow is drawn")
}

// The stage takes the whole of a BGPalFX, its loss of colour included: the red screen of a dizziness (sinColor and
// sinMul of dizzy.zss; stage.go:744, sprite.frag.glsl:107-123, v1.0.0).
func TestMatch_ABGPalFXTintsTheStageAlone(t *testing.T) {
	v, f, _ := kfmFlow(t, 60)
	f.Match.BGPalFX = evaluator.NewPalFX(0)
	f.Match.BGPalFX.Time, f.Match.BGPalFX.Color, f.Match.BGPalFX.Mul = 30, 0, [3]int{256, 0, 0}
	var l List
	v.Match(&l, f)
	layers := 0
	for _, op := range l.Ops {
		if op.Kind == OpLayerTiles {
			layers++
			if op.Shade != ShadePalFX || op.Tint.Gray != 1 || op.Tint.Mul != [3]float32{1, 0, 0} {
				t.Errorf("a layer is drawn with shade %v and tint %+v, want the grey of the stage times red", op.Shade, op.Tint)
			}
		} else if op.Shade == ShadePalFX {
			t.Errorf("%+v takes the stage's palette effect", op)
		}
	}
	if layers == 0 {
		t.Fatal("no layer of the stage is drawn")
	}
}

// Each copy of a turned layer turns about its own axis (src/render.go:306-345,
// 523-531 @ v1.0.0), counter-clockwise.
func TestAddTiles_ATurnedLayerIsOneSpriteACopy(t *testing.T) {
	v, l := New(), List{}
	v.list = &l
	p := stage.BGPlacement{X: 100, Y: 50, Width: 20, Height: 10, BottomX: 100, BottomWidth: 20, CountX: 2, CountY: 1, StepX: 40, BottomStepX: 40, Angle: 90, PivotX: 100, PivotY: 50}
	v.addTiles(&p, layerPaint(Key{SheetStage, 0, 0}, game.LayerPass{Weight: 1}, game.Tint{}))
	if len(l.Ops) != 2 {
		t.Fatalf("%d ops, want one a copy", len(l.Ops))
	}
	for i, op := range l.Ops {
		x := float32(100 + 40*i)
		// The top edge, which ran right from the axis, goes up; the left one, right.
		want := [4][2]float32{{x, 50}, {x, 30}, {x + 10, 30}, {x + 10, 50}}
		for c := range want {
			if op.Kind != OpSprite || !near(op.Quad[c][0], want[c][0]) || !near(op.Quad[c][1], want[c][1]) {
				t.Errorf("copy %d: %v, want %v", i, op.Quad, want)
				break
			}
		}
	}
}

// A ghost leans as the fighter did when it was recorded: it is the fighter's own sprite data
// (recAfterImg, v1.0.0, char.go:1488).
func TestMatch_AGhostLeansAsTheFighterItCopies(t *testing.T) {
	topEdge := func(angle float64) [4][2]float32 {
		v, f, _ := kfmFlow(t, 60)
		trail := &f.Match.AfterImages[0]
		trail.Start(evaluator.ControllerEvent{Type: "AfterImage", Params: []evaluator.EventParam{
			{Name: "time", Values: []float64{-1}}, {Name: "framegap", Values: []float64{1}}, {Name: "length", Values: []float64{1}}, {Name: "trans", Raw: "add1"}}}, true)
		ghost := game.Ghost{Anim: game.Anim{No: 0, Time: 0}, Scale: [2]float64{1, 1}, Angle: angle, Facing: match.FacingRight, Priority: -2}
		trail.Record(ghost, false)
		trail.Record(ghost, false)
		var l List
		v.Match(&l, f)
		for _, op := range l.Ops {
			if op.Kind == OpSprite && op.Blend == game.BlendAdd {
				return op.Quad
			}
		}
		t.Fatal("no ghost drawn")
		return [4][2]float32{}
	}
	if q := topEdge(0); q[0][1] != q[1][1] {
		t.Errorf("upright ghost = %v, want a level top edge", q)
	}
	// Turned a quarter, its top edge goes straight up the view.
	q := topEdge(90)
	if dx, dy := q[1][0]-q[0][0], q[1][1]-q[0][1]; dx > 0.01 || dx < -0.01 || dy >= 0 {
		t.Errorf("ghost turned by 90 = %v, want its top edge going up", q)
	}
}

// What fills the screen takes the AllPalFX (FillRect, v1.0.0, render.go:957): the colour of an
// EnvColor, and what the stage leaves bare.
func TestMatch_AnAllPalFXIsOnWhatFillsTheScreen(t *testing.T) {
	v, f, _ := kfmFlow(t, 60)
	f.Match.Env = game.EnvColor{Color: [3]int{51, 102, 255}, Time: 5}
	f.Match.AllPalFX = evaluator.NewPalFX(0)
	f.Match.AllPalFX.Time, f.Match.AllPalFX.Add, f.Match.AllPalFX.Mul = -1, [3]int{51, 0, 0}, [3]int{128, 128, 128}
	var l List
	v.Match(&l, f)
	for _, op := range l.Ops {
		if op.Kind == OpRect {
			if op.Colour != [4]float32{0.2, 0.2, 0.5, 1} {
				t.Errorf("fill = %v, want (51+51, 102, 255) / 2", op.Colour)
			}
			return
		}
	}
	t.Fatal("no fill")
}
