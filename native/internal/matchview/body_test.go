package matchview

import (
	"bytes"
	"image/color"
	"math"
	"os"
	"slices"
	"testing"

	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/engine/v2/match"
	"github.com/openkakutou/game/native/internal/game"
	"github.com/openkakutou/stage"
)

const mannequinDir = "../../testdata/model3d/mannequin"

// mannequinFlow is a match of two 3D characters, no tick played.
func mannequinFlow(t testing.TB) (*View, *game.Flow) {
	t.Helper()
	return mannequinFlowOfSize(t, "1")
}

// mannequinFlowOfSize is mannequinFlow with scale for the characters' [Size] xscale and yscale.
func mannequinFlowOfSize(t testing.TB, scale string) (*View, *game.Flow) {
	t.Helper()
	fsys := os.DirFS(reference)
	st, err := game.LoadStage(fsys, "stages/stage0.def")
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	if err := os.CopyFS(root+"/chars/mannequin", os.DirFS(mannequinDir)); err != nil {
		t.Fatal(err)
	}
	if err := os.CopyFS(root+"/common", os.DirFS("../../../common")); err != nil {
		t.Fatal(err)
	}
	constants := root + "/chars/mannequin/mannequin.cns"
	text, err := os.ReadFile(constants)
	if err != nil {
		t.Fatal(err)
	}
	text = bytes.ReplaceAll(text, []byte("scale = 1"), []byte("scale = "+scale))
	if err := os.WriteFile(constants, text, 0o644); err != nil {
		t.Fatal(err)
	}
	load := func() *game.Fighter {
		fighter, err := game.LoadFighter(os.DirFS(root), "chars/mannequin/mannequin.def", "common")
		if err != nil {
			t.Fatal(err)
		}
		return fighter
	}
	m, err := game.NewMatch(load(), load(), st, game.Setup{Rounds: 1})
	if err != nil {
		t.Fatal(err)
	}
	for slot := range 2 {
		m.FighterContext(slot).Drawn.No = 0
	}
	f := &game.Flow{Match: m, FS: fsys, Stage: st, StageDefPath: "stages/stage0.def"}
	v := New()
	v.Load(f, func(Key, []color.RGBA, int, int) {})
	return v, f
}

// bodyOps are the ops that draw the picture of the 3D body of sheet as shade does.
func bodyOps(l *List, sheet int, shade Shade) []Op {
	var out []Op
	for _, op := range sprites(l, SheetBody) {
		if l.Bodies[op.Sprite.Image].Sheet == sheet {
			out = append(out, op)
		}
	}
	if shade == ShadeTexture {
		return out
	}
	out = out[:0]
	for _, op := range l.Ops {
		if op.Kind == OpSprite && op.Sprite.Sheet == SheetBody && op.Shade == shade && l.Bodies[op.Sprite.Image].Sheet == sheet {
			out = append(out, op)
		}
	}
	return out
}

func width(op Op) float32 { return op.Quad[1][0] - op.Quad[0][0] }

// A 3D body is one sprite, the picture of its model in the pose, and its shadow is another of the same picture.
func TestMatch_AThreeDBodyIsASpriteOfItsPictureAndSoIsItsShadow(t *testing.T) {
	v, f := mannequinFlow(t)
	var l List
	v.Match(&l, f)
	if len(l.Bodies) != 2 {
		t.Fatalf("%d pictures, want one for each body", len(l.Bodies))
	}
	for sheet := range 2 {
		drawn, shadows := bodyOps(&l, sheet, ShadeTexture), bodyOps(&l, sheet, ShadeAddPass)
		if len(drawn) != 1 || len(shadows) == 0 {
			t.Fatalf("sheet %d: %d sprites and %d shadows, want 1 and some", sheet, len(drawn), len(shadows))
		}
		if shadows[0].Sprite != drawn[0].Sprite {
			t.Errorf("sheet %d: the shadow is of %v, the body of %v", sheet, shadows[0].Sprite, drawn[0].Sprite)
		}
	}
	left, right := bodyOps(&l, 0, ShadeTexture)[0], bodyOps(&l, 1, ShadeTexture)[0]
	if left.Mirror.H || !right.Mirror.H {
		t.Errorf("mirrored: %v facing right, %v facing left, want the second only", left.Mirror.H, right.Mirror.H)
	}
}

// [Size] xscale and yscale are a sprite's and a 3D body's alike (docs/3d-character-extension.md of the character repository).
func TestMatch_AThreeDBodyIsDrawnAtTheScaleOfItsSprites(t *testing.T) {
	v, f := mannequinFlow(t)
	var l List
	v.Match(&l, f)
	drawn, picture := width(bodyOps(&l, 0, ShadeTexture)[0]), f.Match.Fighter(0).Model.Picture()
	want := float32(float64(picture.W) * f.Match.FighterContext(0).DrawScale()[0])
	if !near(l.Bodies[0].Width, want) || !near(drawn, want) {
		t.Errorf("the picture is %v wide and drawn %v wide, want %v", l.Bodies[0].Width, drawn, want)
	}
	v, f = mannequinFlowOfSize(t, "0.5")
	v.Match(&l, f)
	if got := width(bodyOps(&l, 0, ShadeTexture)[0]); !near(got, drawn/2) {
		t.Errorf("at half the size: %v wide, want half of %v", got, drawn)
	}
}

// The model shown is the animation owner's, so it is drawn at that owner's ratio, not at the one of the fighter that
// shows it or of the sprites' owner (OpenKakutou only: Ikemen GO has no 3D body, so no reference).
func TestMatch_AThreeDBodyIsDrawnAtTheRatioOfTheOwnerOfItsModel(t *testing.T) {
	v, f := mannequinFlow(t)
	var l List
	v.Match(&l, f)
	own := width(bodyOps(&l, 0, ShadeTexture)[0])
	// Fighter 1 shows the model of fighter 0 while its last picture came from a 640-wide character.
	f.Match.FighterContext(1).Drawn = evaluator.DrawnAnim{No: 0, Source: evaluator.AnimSource{Anim: 1}, SpriteConsts: evaluator.DefaultConstantsAt(640, 480)}
	v.Match(&l, f)
	ops := bodyOps(&l, 0, ShadeTexture)
	if len(ops) != 2 || len(l.Bodies) != 2 {
		t.Fatalf("%d bodies drawn of %d pictures, want 2 of 2 (one for each side)", len(ops), len(l.Bodies))
	}
	for i, op := range ops {
		if !near(width(op), own) || !near(l.Bodies[i].Width, own) {
			t.Errorf("body %d is %v wide, its picture %v, want %v (the ratio of the model's owner)", i, width(op), l.Bodies[i].Width, own)
		}
	}
	shadows := bodyOps(&l, 0, ShadeAddPass)
	// One faces left: its corners are swapped, its width is the same.
	if len(shadows) != 2 || !near(float32(math.Abs(float64(width(shadows[0])))), float32(math.Abs(float64(width(shadows[1]))))) {
		t.Errorf("%d shadows of widths %v and %v, want two of the same size, the one of the fighter that shows the model of the other included", len(shadows), width(shadows[0]), width(shadows[1]))
	}
}

// What shows the same pose from the same side shares one picture; a turned body needs its own.
func TestMatch_AThreeDBodyIsPicturedOnceForAPoseAndASide(t *testing.T) {
	v, f := mannequinFlow(t)
	f.Match.FighterContext(1).Drawn.Source = evaluator.AnimSource{Anim: 1}
	f.Match.State.Fighters[1].Facing = match.FacingRight
	var l List
	v.Match(&l, f)
	if len(l.Bodies) != 1 {
		t.Errorf("%d pictures of the same pose, want 1", len(l.Bodies))
	}
	f.Match.State.Fighters[1].Facing = match.FacingLeft
	v.Match(&l, f)
	if len(l.Bodies) != 2 || l.Bodies[0].Matrix == l.Bodies[1].Matrix {
		t.Errorf("%d pictures of the two sides, want 2 that differ", len(l.Bodies))
	}
}

func TestMatch_AThreeDBodyIsDarkenedAsASprite(t *testing.T) {
	v, f := mannequinFlow(t)
	var plain, dark List
	f.Match.State.SuperTime, f.Match.State.SuperBrightness = 10, 0.25
	if err := f.Match.Step([2]input.TickInput{}); err != nil {
		t.Fatal(err)
	}
	v.Match(&plain, f)
	f.Match.State.SuperDarken = true
	v.Match(&dark, f)
	colours := func(l *List) []float32 {
		return []float32{bodyOps(l, 0, ShadeTexture)[0].Colour[0], bodyOps(l, 1, ShadeTexture)[0].Colour[0]}
	}
	if got := colours(&dark); !slices.Equal(got, []float32{0.25, 0.25}) || !slices.Equal(colours(&plain), []float32{1, 1}) {
		t.Errorf("the bodies are at %v in the light and %v in the dark, want 1 and 0.25", colours(&plain), got)
	}
}

// A ghost shows the pose its fighter had, in the look of the trail.
func TestMatch_AThreeDBodyLeavesATrailOfItsPoses(t *testing.T) {
	v, f := mannequinFlow(t)
	trail := &f.Match.AfterImages[0]
	trail.Start(evaluator.ControllerEvent{Type: "AfterImage", Params: []evaluator.EventParam{
		{Name: "time", Values: []float64{-1}}, {Name: "framegap", Values: []float64{1}}, {Name: "length", Values: []float64{1}}, {Name: "trans", Raw: "add"}}}, true)
	ghost := game.Ghost{Anim: game.Anim{No: 0, Time: 20}, Scale: [2]float64{1, 1}, Facing: match.FacingRight, Priority: -2}
	trail.Record(ghost, false)
	trail.Record(ghost, false)
	var l List
	v.Match(&l, f)
	var ghosts []Op
	for _, op := range bodyOps(&l, 0, ShadeTexture) {
		if op.Blend == game.BlendAdd {
			ghosts = append(ghosts, op)
		}
	}
	if len(ghosts) != 1 {
		t.Fatalf("%d ghosts, want 1", len(ghosts))
	}
	body := bodyOps(&l, 0, ShadeTexture)
	if last := body[len(body)-1]; ghosts[0].Sprite == last.Sprite {
		t.Error("the ghost has the picture of its fighter, want that of the pose it had")
	}
}

func TestMatch_AThreeDBodyIsReflectedWithItsPaletteEffect(t *testing.T) {
	v, f := mannequinFlow(t)
	f.Match.FighterContext(1).PalFX = evaluator.PalFX{Time: 50, Mul: [3]int{256, 128, 256}, Add: [3]int{100, 0, -180}}
	f.Match.Stage().Reflection = stage.Reflection{FighterImage: stage.FighterImage{Intensity: 128, Color: stage.RGB{R: 255, G: 255, B: 255}, XScale: 1, YScale: 1, YDelta: 1}}
	var l List
	v.Match(&l, f)
	drawn := bodyOps(&l, 1, ShadePalFX)
	if len(drawn) != 2 {
		t.Fatalf("%d ops with the effect, want the reflection and the body", len(drawn))
	}
	if drawn[0].Sprite != drawn[1].Sprite || drawn[0].Tint != drawn[1].Tint {
		t.Errorf("the reflection is %+v, the body %+v: want one picture and one effect", drawn[0], drawn[1])
	}
}
