package storyboardview

import (
	"testing"
	"testing/fstest"

	"github.com/openkakutou/character"
	"github.com/openkakutou/character/air"
	"github.com/openkakutou/character/storyboard"
	"github.com/openkakutou/game/native/internal/game"
	"github.com/openkakutou/sff"
)

// The expected ops below are worked out by hand from the sprite sizes and
// axes of the sheet, not by running the placement.

// sheet is the storyboard's sprite sheet: sprite (1,0) is 40x60 with its axis
// at 20,50, (2,0) is 30x30 with its axis at 10,30, (15,0) is 100x50 with its
// axis at the top left corner.
func sheet() []sff.SpriteGroup {
	return []sff.SpriteGroup{
		{Index: 1, Sprites: []sff.Sprite{{Group: 1, Width: 40, Height: 60, AxisX: 20, AxisY: 50}}},
		{Index: 2, Sprites: []sff.Sprite{{Group: 2, Width: 30, Height: 30, AxisX: 10, AxisY: 30}}},
		{Index: 15, Sprites: []sff.Sprite{{Group: 15, Width: 100, Height: 50}}},
	}
}

func still(group int, x, y float32, layerNo int) storyboard.Layer {
	return storyboard.Layer{Anim: -1, Spr: [2]int{group, 0}, Offset: [2]float32{x, y}, Facing: 1, Scale: [2]float32{1, 1}, LayerNo: layerNo}
}

func scene(endTime int, layers ...storyboard.Layer) storyboard.Scene {
	return storyboard.Scene{
		EndTime: endTime, Layers: layers, ClearColor: [3]int{-1, 0, 0},
		FadeIn: storyboard.Fade{Anim: -1}, FadeOut: storyboard.Fade{Anim: -1},
	}
}

func play(sb storyboard.Storyboard, fsys fstest.MapFS) *game.StoryboardPlayer {
	file := &character.StoryboardFile{File: "intro.def", Dir: ".", Storyboard: sb}
	files := character.StoryboardFiles{Sprites: sheet()}
	return game.NewStoryboardPlayer(file, files, fsys, func(int) int { return 0 })
}

func draw(p *game.StoryboardPlayer) []Op {
	v := New(p)
	var l List
	p.Tick()
	v.Draw(&l)
	return l.Ops
}

func TestDraw_NothingBeforeTheFirstTick(t *testing.T) {
	p := play(storyboard.Storyboard{Scenes: []storyboard.Scene{scene(5, still(1, 0, 0, 2))}}, nil)
	var l List
	New(p).Draw(&l)
	if len(l.Ops) != 0 {
		t.Errorf("ops before the first tick = %+v, want none", l.Ops)
	}
}

func TestDraw_ClearColorThenLayersByLayerNumberThenNothingWithoutAFade(t *testing.T) {
	back := still(1, 100, 200, 2)
	back.Scale = [2]float32{2, 2}
	front := storyboard.Layer{Anim: 5, Offset: [2]float32{50, 100}, Facing: -1, Scale: [2]float32{1, 1}, LayerNo: 0}
	first := scene(5, back, front) // layer 0 of the scene has layerno 2, layer 1 has 0
	first.ClearColor = [3]int{10, 20, 30}
	anims := []air.Animation{{Number: 5, Frames: []air.Frame{{Group: 2, Image: 0, Time: -1, Flip: "H", Blend: "A"}}}}
	ops := draw(play(storyboard.Storyboard{Scenes: []storyboard.Scene{first}, Animations: anims}, nil))

	want := []Op{
		{Kind: OpRect, X: 0, Y: 0, W: 320, H: 240, R: 10, G: 20, B: 30, Alpha: 1},
		// Layerno 0 draws first. Facing -1 and the frame's H cancel out: not
		// mirrored, so the sprite starts axisX = 10 left of 50; it adds.
		{Kind: OpSprite, X: 40, Y: 70, W: 30, H: 30, Group: 2, Blend: game.BlendAdd, Alpha: 1},
		// Scale 2: 40x60 becomes 80x120, its axis 20,50 becomes 40,100.
		{Kind: OpSprite, X: 60, Y: 100, W: 80, H: 120, Group: 1, Alpha: 1},
	}
	assertOps(t, ops, want)
}

func TestDraw_FacingLeftMirrorsASpriteAroundItsAxis(t *testing.T) {
	left := still(2, 50, 100, 2)
	left.Facing = -1
	ops := draw(play(storyboard.Storyboard{Scenes: []storyboard.Scene{scene(5, left)}}, nil))
	// Mirrored, the sprite extends width-axisX = 20 left of x = 50.
	assertOps(t, ops, []Op{{Kind: OpSprite, X: 30, Y: 70, W: 30, H: 30, FlipX: true, Group: 2, Alpha: 1}})
}

func TestDraw_FrameVerticalFlipHangsTheSpriteBelowItsAxis(t *testing.T) {
	flipped := storyboard.Layer{Anim: 5, Offset: [2]float32{50, 100}, Facing: 1, Scale: [2]float32{1, 1}, LayerNo: 2}
	anims := []air.Animation{{Number: 5, Frames: []air.Frame{{Group: 2, Image: 0, Time: -1, Flip: "V"}}}}
	ops := draw(play(storyboard.Storyboard{Scenes: []storyboard.Scene{scene(5, flipped)}, Animations: anims}, nil))
	// Flipped, the sprite extends height-axisY = 0 below y = 100.
	assertOps(t, ops, []Op{{Kind: OpSprite, X: 40, Y: 100, W: 30, H: 30, FlipY: true, Group: 2, Alpha: 1}})
}

func TestDraw_ASpriteMissingFromTheSheetDrawsNothing(t *testing.T) {
	ops := draw(play(storyboard.Storyboard{Scenes: []storyboard.Scene{scene(5, still(9, 0, 0, 2), still(1, 100, 200, 2))}}, nil))
	assertOps(t, ops, []Op{{Kind: OpSprite, X: 80, Y: 150, W: 40, H: 60, Group: 1, Alpha: 1}})
}

func TestDraw_FadeIsTheLastRectangleOverTheWholeView(t *testing.T) {
	in := scene(30, still(1, 100, 200, 2))
	in.FadeIn = storyboard.Fade{Time: 4, Color: [3]int{9, 8, 7}, Anim: -1}
	ops := draw(play(storyboard.Storyboard{Scenes: []storyboard.Scene{in}}, nil))
	// The first tick of a fade-in is fully opaque.
	want := []Op{
		{Kind: OpSprite, X: 80, Y: 150, W: 40, H: 60, Group: 1, Alpha: 1},
		{Kind: OpRect, X: 0, Y: 0, W: 320, H: 240, R: 9, G: 8, B: 7, Alpha: 1},
	}
	assertOps(t, ops, want)
}

func TestDraw_ViewSizeIsTheStoryboardsLocalcoord(t *testing.T) {
	sb := storyboard.Storyboard{Info: storyboard.Info{Localcoord: [2]int{640, 480}}, Scenes: []storyboard.Scene{scene(5)}}
	sb.Scenes[0].ClearColor = [3]int{1, 2, 3}
	p := play(sb, nil)
	v := New(p)
	if w, h := v.Size(); w != 640 || h != 480 {
		t.Errorf("size = %dx%d, want 640x480", w, h)
	}
	var l List
	p.Tick()
	v.Draw(&l)
	if len(l.Ops) != 1 || l.Ops[0].W != 640 || l.Ops[0].H != 480 {
		t.Errorf("clear rectangle = %+v, want one over 640x480", l.Ops)
	}
	if w, h := New(play(storyboard.Storyboard{}, nil)).Size(); w != 320 || h != 240 {
		t.Errorf("default size = %dx%d, want 320x240", w, h)
	}
}

// The background of the scene, in the stage format as the corpus writes it
// (Marvel/Thor/intro.def): one element at the sheet's left edge that a
// controller hides from its third tick on.
const backgroundDef = `[bg1def]
[bg1]
type = normal
spriteno = 15,0
start = -160,10
layerno = 0

[bg1ctrldef]
[bg1ctrl]
type = visible
time = 2
value = 0
`

func TestDraw_BackgroundDrawsAfterTheClearColorAndBeforeTheLayers(t *testing.T) {
	first := scene(10, still(1, 100, 200, 2))
	first.ClearColor = [3]int{4, 5, 6}
	first.BackgroundName = "bg1"
	p := play(storyboard.Storyboard{Scenes: []storyboard.Scene{first}}, fstest.MapFS{"intro.def": {Data: []byte(backgroundDef)}})
	v := New(p)
	var l List
	p.Tick()
	v.Draw(&l)
	// Element start -160,10 puts its sprite axis (the top left corner) at the
	// left edge of a 320 wide view: 160 + -160 = 0.
	want := []Op{
		{Kind: OpRect, X: 0, Y: 0, W: 320, H: 240, R: 4, G: 5, B: 6, Alpha: 1},
		{Kind: OpSprite, X: 0, Y: 10, W: 100, H: 50, Group: 15, Alpha: 1},
		{Kind: OpSprite, X: 80, Y: 150, W: 40, H: 60, Group: 1, Alpha: 1},
	}
	assertOps(t, l.Ops, want)

	// Controller time 2 is reached on the third tick (the scene's ticks
	// counted from 0), not on the second: the element goes then.
	p.Tick()
	v.Draw(&l)
	assertOps(t, l.Ops, want)
	p.Tick()
	v.Draw(&l)
	assertOps(t, l.Ops, []Op{want[0], want[2]})
}

func assertOps(t *testing.T, got, want []Op) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("%d ops %+v, want %d %+v", len(got), got, len(want), want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("op %d = %+v, want %+v", i, got[i], want[i])
		}
	}
}
