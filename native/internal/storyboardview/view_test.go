package storyboardview

import (
	"math"
	"os"
	"testing"
	"testing/fstest"

	"github.com/openkakutou/character"
	"github.com/openkakutou/character/air"
	"github.com/openkakutou/character/storyboard"
	"github.com/openkakutou/game/native/internal/game"
	"github.com/openkakutou/sff"
	"golang.org/x/image/font/gofont/goregular"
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
		ClearTrans: "default", ClearAlpha: [2]int{255, 0},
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

func TestDraw_AFadeAnimationDrawsOverTheLayersWithoutARectangle(t *testing.T) {
	out := scene(30, still(1, 100, 200, 2))
	out.FadeIn = storyboard.Fade{Time: 4, Color: [3]int{9, 8, 7}, Anim: 6}
	anims := []air.Animation{{Number: 6, Frames: []air.Frame{{Group: 2, Image: 0, X: 15, Y: 25, Time: 10}}}}
	ops := draw(play(storyboard.Storyboard{Scenes: []storyboard.Scene{out}, Animations: anims}, nil))
	// The animation replaces the color fade; it is drawn at the frame's
	// offset 15,25 from the origin, its axis 10,30 inside the 30x30 sprite.
	want := []Op{
		{Kind: OpSprite, X: 80, Y: 150, W: 40, H: 60, Group: 1, Alpha: 1},
		{Kind: OpSprite, X: 5, Y: -5, W: 30, H: 30, Group: 2, Alpha: 1},
	}
	assertOps(t, ops, want)
}

func TestDraw_AFadeAnimationAllocatesNothing(t *testing.T) {
	out := scene(5000, still(1, 100, 200, 2))
	out.FadeIn = storyboard.Fade{Anim: 6}
	anims := []air.Animation{{Number: 6, Frames: []air.Frame{{Group: 2, Image: 0, Time: 4000}}}}
	p := play(storyboard.Storyboard{Scenes: []storyboard.Scene{out}, Animations: anims}, nil)
	v := New(p)
	var l List
	p.Tick()
	v.Draw(&l)
	if n := testing.AllocsPerRun(100, func() { p.Tick(); v.Draw(&l) }); n != 0 {
		t.Errorf("allocations per tick and draw = %v, want 0", n)
	}
}

func TestDraw_ViewSizeIsTheLocalcoordOfA4by3OrNarrowerStoryboard(t *testing.T) {
	sb := storyboard.Storyboard{Info: storyboard.Info{Localcoord: [2]int{640, 480}}, Scenes: []storyboard.Scene{scene(5)}}
	sb.Scenes[0].ClearColor = [3]int{1, 2, 3}
	p := play(sb, nil)
	v := New(p)
	if w, h := v.Size(); w != 640 || h != 480 {
		t.Errorf("size = %vx%v, want 640x480", w, h)
	}
	var l List
	p.Tick()
	v.Draw(&l)
	if len(l.Ops) != 1 || l.Ops[0].W != 640 || l.Ops[0].H != 480 {
		t.Errorf("clear rectangle = %+v, want one over 640x480", l.Ops)
	}
	if w, h := New(play(storyboard.Storyboard{}, nil)).Size(); w != 320 || h != 240 {
		t.Errorf("default size = %vx%v, want 320x240", w, h)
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

// near is whether two quads (four corners, x then y) agree to a thousandth of a pixel.
func near(got, want [8]float32) bool {
	for i := range want {
		if math.Abs(float64(got[i]-want[i])) > 1e-3 {
			return false
		}
	}
	return true
}

// transformed is the one sprite op a layer of sprite (group, 0) at 100,100
// gives after one tick, the layer being changed by edit.
func transformed(t *testing.T, group int, edit func(*storyboard.Layer)) Op {
	t.Helper()
	layer := still(group, 100, 100, 2)
	edit(&layer)
	ops := draw(play(storyboard.Storyboard{Scenes: []storyboard.Scene{scene(5, layer)}}, nil))
	if len(ops) != 1 {
		t.Fatalf("ops = %+v, want one sprite", ops)
	}
	return ops[0]
}

// A layer's window is the clip x, y, width, height of its op: Anim.SetWindow
// and drawWindow (anim.go:2478-2507 @ 54d4148a), (x2-x1) wide.
func TestDraw_ALayerWindowIsTheClipOfItsSprite(t *testing.T) {
	op := transformed(t, 1, func(l *storyboard.Layer) { l.Window = [4]int{10, 20, 60, 50} })
	if !op.HasClip || op.Clip != [4]float32{10, 20, 50, 30} {
		t.Errorf("clip = %v %v, want 10,20 50x30", op.HasClip, op.Clip)
	}
}

func TestDraw_AnInvertedWindowIsClippedLikeTheOneInOrder(t *testing.T) {
	op := transformed(t, 1, func(l *storyboard.Layer) { l.Window = [4]int{60, 50, 10, 20} })
	if !op.HasClip || op.Clip != [4]float32{10, 20, 50, 30} {
		t.Errorf("clip = %v %v, want 10,20 50x30", op.HasClip, op.Clip)
	}
}

// A window of no width cuts everything: a clip of width 0, not no clip.
func TestDraw_AnEmptyWindowClipsEverything(t *testing.T) {
	op := transformed(t, 1, func(l *storyboard.Layer) { l.Window = [4]int{10, 20, 10, 50} })
	if !op.HasClip || op.Clip != [4]float32{10, 20, 0, 30} {
		t.Errorf("clip = %v %v, want 10,20 0x30", op.HasClip, op.Clip)
	}
}

func TestDraw_ALayerWithoutAWindowHasNoClipAndNoQuad(t *testing.T) {
	op := transformed(t, 1, func(*storyboard.Layer) {})
	if op.HasClip || op.HasQuad {
		t.Errorf("op = %+v, want neither clip nor quad", op)
	}
}

// Rotated by 90 degrees counter-clockwise around its axis (100,100), the 30x30
// sprite (2,0) with axis 10,30 has its corners, from the texture's top left:
// the Rotation of rot.angle (render.go:404-434 @ 54d4148a) turns a point
// (x, y up) from the axis to (-y, x).
func TestDraw_AnAngleTurnsTheSpriteAroundItsAxis(t *testing.T) {
	op := transformed(t, 2, func(l *storyboard.Layer) { l.Angle = 90 })
	want := [8]float32{70, 110, 70, 80, 100, 80, 100, 110}
	if !op.HasQuad || !near(op.Quad, want) {
		t.Errorf("quad = %v %v, want %v", op.HasQuad, op.Quad, want)
	}
}

// A sprite flipped by facing -1 is turned around the same axis, its texture
// corners in the order top left, top right, bottom right, bottom left: the
// mirrored sprite has its top left at the right (xs < 0, render.go:896).
func TestDraw_AMirroredSpriteKeepsItsTextureCornersWhenTurned(t *testing.T) {
	op := transformed(t, 2, func(l *storyboard.Layer) { l.Angle = 90; l.Facing = -1 })
	// Mirrored, x = -(u-10) for u in 0, 30: 10, -20; y up = 30, 0. Turned 90:
	// (-y, x) = (-30,10), (-30,-20), (0,-20), (0,10).
	want := [8]float32{70, 90, 70, 120, 100, 120, 100, 90}
	if !op.HasQuad || !near(op.Quad, want) {
		t.Errorf("quad = %v %v, want %v", op.HasQuad, op.Quad, want)
	}
}

// Without rotation a shear moves the bottom edge by rxadd*ys*height with
// rxadd = -xshear (render.go:856-859, anim.go:2596-2612), the axis row staying
// where it is: the pivot moves by -xshear*axisY*yscale.
func TestDraw_AShearMovesTheBottomEdgeAndKeepsTheAxisRow(t *testing.T) {
	op := transformed(t, 2, func(l *storyboard.Layer) { l.XShear = 0.5 })
	want := [8]float32{105, 70, 135, 70, 120, 100, 90, 100}
	if !op.HasQuad || !near(op.Quad, want) {
		t.Errorf("quad = %v %v, want %v", op.HasQuad, op.Quad, want)
	}
}

// A Y angle of 60 degrees in perspective with focal length 100 and the axis
// at the view's center (160,120): the sprite (15,0), 100x50 with its axis at
// the top left, has its right edge at depth +86.6, so x = 160 + 100*50/(100
// +86.6) = 186.79, y = 120 (top) and 146.79 (bottom); the left edge stays
// (applyProjection mode 1, render.go:437-460, with a rotation about Y).
func TestDraw_APerspectiveYAngleShrinksTheFarEdge(t *testing.T) {
	layer := still(15, 160, 120, 2)
	layer.YAngle, layer.Projection, layer.FocalLength = 60, "perspective", 100
	ops := draw(play(storyboard.Storyboard{Scenes: []storyboard.Scene{scene(5, layer)}}, nil))
	want := [8]float32{160, 120, 186.7949, 120, 186.7949, 146.7949, 160, 170}
	if len(ops) != 1 || !ops[0].HasQuad || !near(ops[0].Quad, want) {
		t.Errorf("ops = %+v, want one quad %v", ops, want)
	}
}

// A corner behind the eye cannot be projected: the sprite is not drawn.
func TestDraw_ASpriteWithACornerBehindTheEyeIsNotDrawn(t *testing.T) {
	layer := still(15, 160, 120, 2)
	layer.YAngle, layer.Projection, layer.FocalLength = -90, "perspective", 10
	ops := draw(play(storyboard.Storyboard{Scenes: []storyboard.Scene{scene(5, layer)}}, nil))
	if len(ops) != 0 {
		t.Errorf("ops = %+v, want none", ops)
	}
}

// The angles apply in the order Z, then Y, then X (rotMatrix, render.go:408-411):
// turned 90 degrees first, the sprite's right edge points up and the Y angle
// of 60 does not reach it; the other way round it would shrink to half.
func TestDraw_TheAngleTurnsBeforeTheYAngleDoes(t *testing.T) {
	layer := still(15, 160, 120, 2)
	layer.Angle, layer.YAngle = 90, 60
	ops := draw(play(storyboard.Storyboard{Scenes: []storyboard.Scene{scene(5, layer)}}, nil))
	want := [8]float32{160, 120, 160, 20, 185, 20, 185, 120}
	if len(ops) != 1 || !ops[0].HasQuad || !near(ops[0].Quad, want) {
		t.Errorf("ops = %+v, want one quad %v", ops, want)
	}
}

// A moving layer's draw list keeps its allocation-free loop: a scene of
// moving, rotated, sheared, and windowed layers, ticked and drawn.
func TestDraw_MovingTurnedWindowedLayersAllocateNothing(t *testing.T) {
	moving := still(2, 100, 100, 2)
	moving.Velocity, moving.Friction = [2]float32{1, 1}, [2]float32{1, 1}
	moving.Angle, moving.XShear, moving.Window = 30, 0.2, [4]int{0, 0, 200, 200}
	deep := still(15, 160, 120, 1)
	deep.YAngle, deep.Projection, deep.FocalLength, deep.Friction = 40, "perspective2", 500, [2]float32{1, 1}
	p := play(storyboard.Storyboard{Scenes: []storyboard.Scene{scene(5000, moving, deep)}}, nil)
	v := New(p)
	var l List
	p.Tick()
	v.Draw(&l)
	if n := testing.AllocsPerRun(100, func() { p.Tick(); v.Draw(&l) }); n != 0 {
		t.Errorf("allocations per tick and draw = %v, want 0", n)
	}
}

// How the scene's clear color mixes: cleartrans picks the equation and
// clearalpha its source and destination weights (SetRect, iniutils.go:
// 2526-2556 and Rect.Draw, rect.go:289-298; FillRectTrans and
// renderWithBlending, render.go:1174-1230, 1080-1110, 1040-1066 @ 54d4148a).
func clearOps(t *testing.T, trans string, alpha [2]int) []Op {
	t.Helper()
	s := scene(5)
	s.ClearColor, s.ClearTrans, s.ClearAlpha = [3]int{10, 20, 60}, trans, alpha
	return draw(play(storyboard.Storyboard{Scenes: []storyboard.Scene{s}}, nil))
}

func clearRect(blend game.Blend, alpha, dst float32, color [3]uint8) Op {
	return Op{Kind: OpRect, W: 320, H: 240, R: color[0], G: color[1], B: color[2], Blend: blend, Alpha: alpha, Dst: dst}
}

func TestDraw_TheDefaultClearIsOpaque(t *testing.T) {
	for _, trans := range []string{"default", "", "add", "none", "addalpha", "ADD1"} {
		assertOps(t, clearOps(t, trans, [2]int{255, 0}), []Op{clearRect(game.BlendNormal, 1, 0, [3]uint8{10, 20, 60})})
	}
	// None is opaque whatever clearalpha says (Rect.Draw, rect.go:292-295).
	assertOps(t, clearOps(t, "none", [2]int{10, 200}), []Op{clearRect(game.BlendNormal, 1, 0, [3]uint8{10, 20, 60})})
}

// An adding clear is color*src + back*dst; the alpha is clamped to 0..255.
func TestDraw_AnAddingClearWeighsItsColorAndWhatIsBehind(t *testing.T) {
	assertOps(t, clearOps(t, "add", [2]int{255, 255}), []Op{clearRect(game.BlendAdd, 1, 1, [3]uint8{10, 20, 60})})
	assertOps(t, clearOps(t, "default", [2]int{51, 153}), []Op{clearRect(game.BlendAdd, 0.2, 0.6, [3]uint8{10, 20, 60})})
	assertOps(t, clearOps(t, "add", [2]int{300, -5}), []Op{clearRect(game.BlendNormal, 1, 0, [3]uint8{10, 20, 60})})
	// src 0 and dst 255 draws nothing new: back*1 + color*0.
	assertOps(t, clearOps(t, "add", [2]int{0, 255}), []Op{clearRect(game.BlendAdd, 0, 1, [3]uint8{10, 20, 60})})
}

// A subtracting clear is back*dst - color*src.
func TestDraw_ASubtractingClearTakesItsColorOffWhatIsBehind(t *testing.T) {
	assertOps(t, clearOps(t, "sub", [2]int{255, 255}), []Op{clearRect(game.BlendSub, 1, 1, [3]uint8{10, 20, 60})})
	assertOps(t, clearOps(t, "sub", [2]int{255, 0}), []Op{clearRect(game.BlendSub, 1, 0, [3]uint8{10, 20, 60})})
}

// subadd subtracts the color's mean with the destination weight, then adds
// the color with the source weight (render.go:1068-1105 @ 54d4148a).
func TestDraw_ASubAddClearSubtractsItsMeanThenAddsItsColor(t *testing.T) {
	assertOps(t, clearOps(t, "subadd", [2]int{255, 51}), []Op{
		clearRect(game.BlendSub, 0.2, 1, [3]uint8{30, 30, 30}),
		clearRect(game.BlendAdd, 1, 1, [3]uint8{10, 20, 60}),
	})
	assertOps(t, clearOps(t, "subadd", [2]int{0, 51}), []Op{clearRect(game.BlendSub, 0.2, 1, [3]uint8{30, 30, 30})})
	assertOps(t, clearOps(t, "subadd", [2]int{255, 0}), []Op{clearRect(game.BlendAdd, 1, 1, [3]uint8{10, 20, 60})})
}

// A trans name Ikemen GO does not know is the default (transBlend,
// anim.go:2415-2439: logged, then TT_default).
func TestDraw_AnUnknownClearTransIsTheDefault(t *testing.T) {
	assertOps(t, clearOps(t, "bogus", [2]int{51, 153}), []Op{clearRect(game.BlendAdd, 0.2, 0.6, [3]uint8{10, 20, 60})})
}

const viewFontDef = "[Def]\nType = truetype\nSize = 20,20\nFile = Font.ttf\n"

func textScene(fsys fstest.MapFS, layers ...storyboard.Layer) []Op {
	sb := storyboard.Storyboard{
		SceneDef: storyboard.SceneDef{Fonts: []storyboard.Font{{Number: 0, File: "Font.def", Height: -1}}},
		Scenes:   []storyboard.Scene{scene(100, layers...)},
	}
	return draw(play(sb, fsys))
}

func textLayer(text string, layerNo int) storyboard.Layer {
	l := still(-1, 10, 20, layerNo)
	l.Key, l.Text, l.TextWrap = "layer0", text, "w"
	l.Font = [8]int{0, 0, 1, 200, 100, 50, 255, -1}
	return l
}

// A text layer is one glyph op for each glyph, in the font's colors, over the
// sprite of its own layer and under the layer of a higher number
// (LayerProperties.draw, storyboard.go:1112-1195, in the pass of its layerno).
func TestDraw_ATextIsGlyphOpsAfterItsLayersSpriteAndBeforeALaterLayerOfItsPass(t *testing.T) {
	fsys := fstest.MapFS{"Font.def": {Data: []byte(viewFontDef)}, "Font.ttf": {Data: goregular.TTF}}
	low, high := still(1, 0, 0, 1), still(2, 0, 0, 2)
	text := textLayer("AB", 2)
	ops := textScene(fsys, low, text, high)
	var kinds []Kind
	for _, op := range ops {
		kinds = append(kinds, op.Kind)
	}
	want := []Kind{OpSprite, OpGlyph, OpGlyph, OpSprite}
	if len(kinds) != len(want) || kinds[0] != want[0] || kinds[1] != want[1] || kinds[3] != want[3] {
		t.Fatalf("kinds = %v, want %v", kinds, want)
	}
	g := ops[1]
	if g.Rune != 'A' || g.Font != 0 || g.Variant != 20 || g.R != 200 || g.G != 100 || g.B != 50 || g.Alpha != 1 || g.W <= 0 || g.HasClip || !g.Smooth {
		t.Errorf("glyph op = %+v", g)
	}
	if ops[2].Rune != 'B' || ops[2].X <= g.X {
		t.Errorf("second glyph %+v is not B to the right of %+v", ops[2], g)
	}
}

func TestDraw_ATextWindowClipsItsGlyphs(t *testing.T) {
	fsys := fstest.MapFS{"Font.def": {Data: []byte(viewFontDef)}, "Font.ttf": {Data: goregular.TTF}}
	l := textLayer("A", 2)
	l.TextWindow = [4]int{5, 6, 50, 80}
	ops := textScene(fsys, l)
	if len(ops) != 1 || !ops[0].HasClip || ops[0].Clip != [4]float32{5, 6, 45, 74} {
		t.Errorf("ops = %+v, want one glyph clipped to 5,6,45,74", ops)
	}
}

func TestDraw_ATextWhoseFontIsMissingDrawsNothing(t *testing.T) {
	if ops := textScene(fstest.MapFS{}, textLayer("A", 2)); len(ops) != 0 {
		t.Errorf("ops = %+v, want none", ops)
	}
}

func glyphOpOf(t *testing.T, l storyboard.Layer) Op {
	t.Helper()
	fsys := fstest.MapFS{"Font.def": {Data: []byte(viewFontDef)}, "Font.ttf": {Data: goregular.TTF}}
	ops := textScene(fsys, l)
	if len(ops) != 1 {
		t.Fatalf("ops = %+v, want the one glyph", ops)
	}
	return ops[0]
}

// Without a shear and an angle a text has no quad.
func TestDraw_AnUntransformedTextHasNoQuad(t *testing.T) {
	l := textLayer("A", 2)
	l.TextDelay = 0
	if op := glyphOpOf(t, l); op.HasQuad {
		t.Errorf("op = %+v", op)
	}
}

// Without an angle, transformTextQuad shifts the bottom edge by rxadd times the
// quad's height, rxadd being the opposite of xshear (render.go:566-570 and
// font.go:1549): xshear 0.5 moves the bottom corners left by half the height.
func TestDraw_AShearMovesTheBottomOfAGlyphAndKeepsItsTop(t *testing.T) {
	l := textLayer("A", 2)
	l.TextDelay, l.XShear = 0, 0.5
	op := glyphOpOf(t, l)
	x, y, w, h := op.X, op.Y, op.W, op.H
	want := [8]float32{x, y, x + w, y, x + w - 0.5*h, y + h, x - 0.5*h, y + h}
	if !op.HasQuad || op.Quad != want {
		t.Errorf("quad = %v (%v), want %v", op.Quad, op.HasQuad, want)
	}
}

// A turned text turns about the start of its line: the glyph corner dx to the
// right and dy below it goes to (dy, -dx) from it for 90 degrees, a
// counter-clockwise turn on screen (applyRotation and transformTextQuad,
// render.go:408-411 and 542-551).
func TestDraw_AnAngleTurnsAGlyphAboutTheStartOfItsLine(t *testing.T) {
	l := textLayer("A", 2)
	l.TextDelay, l.Angle = 0, 90
	op := glyphOpOf(t, l)
	// The line starts at the layer's offset, 10,20.
	corners := [4][2]float32{{op.X, op.Y}, {op.X + op.W, op.Y}, {op.X + op.W, op.Y + op.H}, {op.X, op.Y + op.H}}
	var want [8]float32
	for i, c := range corners {
		dx, dy := c[0]-10, c[1]-20
		want[2*i], want[2*i+1] = 10+dy, 20-dx
	}
	if !op.HasQuad {
		t.Fatal("no quad")
	}
	for i := range want {
		if d := op.Quad[i] - want[i]; d > 0.001 || d < -0.001 {
			t.Fatalf("quad = %v, want %v", op.Quad, want)
		}
	}
}

// A shear after the turn: with 90 degrees, a point dx right of and dy below the
// pivot is at (dy, -dx) from it, and the shear adds rxadd*(height + that y)
// to its x (applyShear, render.go:474-486).
func TestDraw_ASheared90DegreeTextShearsAfterItTurns(t *testing.T) {
	l := textLayer("A", 2)
	l.TextDelay, l.Angle, l.XShear = 0, 90, 0.5
	op := glyphOpOf(t, l)
	corners := [4][2]float32{{op.X, op.Y}, {op.X + op.W, op.Y}, {op.X + op.W, op.Y + op.H}, {op.X, op.Y + op.H}}
	var want [8]float32
	for i, c := range corners {
		dx, dy := c[0]-10, c[1]-20
		rx, ry := dy, dx // x to the right and y up after the turn
		want[2*i], want[2*i+1] = 10+rx-0.5*(op.H+ry), 20-ry
	}
	for i := range want {
		if d := op.Quad[i] - want[i]; d > 0.001 || d < -0.001 {
			t.Fatalf("quad = %v, want %v", op.Quad, want)
		}
	}
}

// A moving, turned, sheared, windowed text, ticked and drawn, allocates
// nothing once its glyphs were rasterized and its buffers have grown.
func TestDraw_AMovingTurnedTextAllocatesNothing(t *testing.T) {
	l := textLayer("Some turned text", 2)
	l.TextDelay, l.Angle, l.XShear, l.YAngle, l.Projection = 1, 20, 0.2, 10, "perspective"
	l.Velocity, l.Friction, l.TextWindow = [2]float32{1, 0}, [2]float32{1, 1}, [4]int{0, 0, 300, 200}
	fsys := fstest.MapFS{"Font.def": {Data: []byte(viewFontDef)}, "Font.ttf": {Data: goregular.TTF}}
	sb := storyboard.Storyboard{
		SceneDef: storyboard.SceneDef{Fonts: []storyboard.Font{{Number: 0, File: "Font.def", Height: -1}}},
		Scenes:   []storyboard.Scene{scene(5000, l)},
	}
	p := play(sb, fsys)
	v := New(p)
	var list List
	for range 100 {
		p.Tick()
		v.Draw(&list)
	}
	if n := testing.AllocsPerRun(100, func() { p.Tick(); v.Draw(&list) }); n != 0 {
		t.Errorf("allocations per tick and draw = %v, want 0", n)
	}
}

// bitmapOps plays a scene of the text layer l in num1.fnt (size 9,13, spacing
// 1,1, no offset; '1' and '0' 9x13 with their axis at the top left corner) and
// returns the ops of its first tick. The layer is at 10,20, so a line starts at
// x 10 and its pivot is y 20+(0-13+1) = 8 (DrawText, font.go:692-693).
func bitmapOps(t *testing.T, l storyboard.Layer) []Op {
	t.Helper()
	data, err := os.ReadFile("../../testdata/reference/fonts/num1.fnt")
	if err != nil {
		t.Fatal(err)
	}
	sb := storyboard.Storyboard{
		SceneDef: storyboard.SceneDef{Fonts: []storyboard.Font{{Number: 0, File: "num1.fnt", Height: -1}}},
		Scenes:   []storyboard.Scene{scene(100, l)},
	}
	return draw(play(sb, fstest.MapFS{"num1.fnt": {Data: data}}))
}

func bitmapLayer(text string) storyboard.Layer {
	l := textLayer(text, 2)
	l.TextDelay = 0
	return l
}

func wantQuad(t *testing.T, op Op, want [8]float32) {
	t.Helper()
	if !op.HasQuad {
		t.Fatalf("glyph %c has no quad", op.Rune)
	}
	for i := range want {
		if d := op.Quad[i] - want[i]; d > 0.001 || d < -0.001 {
			t.Fatalf("glyph %c quad = %v, want %v", op.Rune, op.Quad, want)
		}
	}
}

// DrawText turns a bitmap text about the start of its line (rcx, rcy), each
// glyph a RenderSprite whose x and y are from it (font.go:692-693 and 761-762
// @ 54d4148a). The pivot is 10,8 and glyph '1' is 9x13 at 0,0 from it: with 90
// degrees a point dx right of and dy below the pivot goes to (dy, -dx), so the
// corners are 10,8  10,-1  23,-1  23,8. '0' follows by the advance 9+1.
func TestDraw_ABitmapTextTurnsAboutTheStartOfItsLine(t *testing.T) {
	l := bitmapLayer("10")
	l.Angle = 90
	ops := bitmapOps(t, l)
	if len(ops) != 2 {
		t.Fatalf("ops = %+v, want two glyphs", ops)
	}
	wantQuad(t, ops[0], [8]float32{10, 8, 10, -1, 23, -1, 23, 8})
	wantQuad(t, ops[1], [8]float32{10, -2, 10, -11, 23, -11, 23, -2})
}

// The shear is rxadd = -xshear = -0.5 added after the turn to the x of a point
// by (height + its y up) (applyShear, render.go:474-486): '1' turned has
// (rx, ry) = (0,0) (0,9) (13,9) (13,0), and 13 is its height.
func TestDraw_AShearedTurnedBitmapTextShearsAfterTheTurn(t *testing.T) {
	l := bitmapLayer("1")
	l.Angle, l.XShear = 90, 0.5
	ops := bitmapOps(t, l)
	if len(ops) != 1 {
		t.Fatalf("ops = %+v", ops)
	}
	wantQuad(t, ops[0], [8]float32{3.5, 8, -1, -1, 12, -1, 16.5, 8})
}

// A perspective (projection 1, focal length 100) of a text turned 45 degrees
// about the y axis: '1' has rx = c*x and depth 100+s*x for x 0 and 9, c = s =
// sqrt(.5), and x' = 160 + 100*(10+rx-160)/depth (applyProjection, render.go:
// 454-460, with the eye at the center of the 320x240 view).
func TestDraw_AProjectedBitmapTextShrinksWithItsDepth(t *testing.T) {
	l := bitmapLayer("1")
	l.YAngle, l.Projection, l.FocalLength = 45, "perspective", 100
	ops := bitmapOps(t, l)
	if len(ops) != 1 {
		t.Fatalf("ops = %+v", ops)
	}
	wantQuad(t, ops[0], [8]float32{10, 8, 24.958, 14.701, 24.958, 26.923, 10, 21})
}

// A turned text is aligned by the text's width times xscl before the glyphs
// are placed from the pivot: "10" is 19 wide, so the center is 9.5 and the right
// 19 to the left of it (font.go:696-700). A right aligned text starts a pixel
// further right, the phantom pixel (font.go:1531-1534), which moves the pivot.
func TestDraw_ATurnedBitmapTextAlignsFromItsPivot(t *testing.T) {
	cases := []struct {
		align int
		want  [8]float32
	}{
		{0, [8]float32{10, 17.5, 10, 8.5, 23, 8.5, 23, 17.5}},
		{-1, [8]float32{11, 27, 11, 18, 24, 18, 24, 27}},
	}
	for _, c := range cases {
		l := bitmapLayer("10")
		l.Angle, l.Font[2] = 90, c.align
		ops := bitmapOps(t, l)
		if len(ops) != 2 {
			t.Fatalf("align %d: ops = %+v", c.align, ops)
		}
		wantQuad(t, ops[0], c.want)
	}
}

// A negative xscale mirrors a turned text: the image's left edge is at the
// pivot minus its x and it extends to the left by xts, negative (RenderSprite
// initRenderSpriteQuad, render.go:896-899): '1' at xscale -1 has its corners
// 0,0  -9,0  -9,13  0,13 from the pivot, which 90 degrees takes to
// 10,8  10,17  23,17  23,8.
func TestDraw_ATurnedBitmapTextWithANegativeScaleIsMirrored(t *testing.T) {
	l := bitmapLayer("1")
	l.Angle, l.Scale = 90, [2]float32{-1, 1}
	ops := bitmapOps(t, l)
	if len(ops) != 1 {
		t.Fatalf("ops = %+v", ops)
	}
	wantQuad(t, ops[0], [8]float32{10, 8, 10, 17, 23, 17, 23, 8})
}

// A character the font lacks is a space that advances by the font's width
// (DrawText, font.go:670-675 and drawChar, 581-583): "1z0" draws '1' and '0',
// '0' 20 along from the pivot, which 90 degrees takes up to y 8-20.
func TestDraw_ATurnedBitmapTextSkipsACharacterTheFontLacks(t *testing.T) {
	l := bitmapLayer("1z0")
	l.Angle = 90
	ops := bitmapOps(t, l)
	if len(ops) != 2 || ops[1].Rune != '0' {
		t.Fatalf("ops = %+v, want '1' and '0'", ops)
	}
	wantQuad(t, ops[1], [8]float32{10, -12, 10, -21, 23, -21, 23, -12})
}

// Without an angle a shear only moves the bottom edge, by rxadd times the
// height (render.go:856-859): the glyph stays where it was placed, 10,8.
func TestDraw_AShearedBitmapTextShiftsItsBottomEdge(t *testing.T) {
	l := bitmapLayer("1")
	l.XShear = 0.5
	ops := bitmapOps(t, l)
	if len(ops) != 1 {
		t.Fatalf("ops = %+v", ops)
	}
	wantQuad(t, ops[0], [8]float32{10, 8, 19, 8, 12.5, 21, 3.5, 21})
}

// An unturned, unsheared bitmap text keeps its placement and has no quad.
func TestDraw_AnUntransformedBitmapTextIsAPlainGlyphBox(t *testing.T) {
	ops := bitmapOps(t, bitmapLayer("10"))
	if len(ops) != 2 || ops[0].HasQuad || ops[1].HasQuad {
		t.Fatalf("ops = %+v, want two glyphs without a quad", ops)
	}
	if a, b := ops[0], ops[1]; a.X != 10 || a.Y != 8 || a.W != 9 || a.H != 13 || b.X != 20 || b.Y != 8 {
		t.Errorf("glyphs %+v and %+v, want 9x13 at 10,8 and 20,8", a, b)
	}
}

// A moving, turned, sheared, projected bitmap text allocates nothing per tick
// and draw.
func TestDraw_AMovingTurnedBitmapTextAllocatesNothing(t *testing.T) {
	data, err := os.ReadFile("../../testdata/reference/fonts/num1.fnt")
	if err != nil {
		t.Fatal(err)
	}
	l := bitmapLayer("1010 1010")
	l.TextDelay, l.Angle, l.XShear, l.YAngle, l.Projection = 1, 20, 0.2, 10, "perspective"
	l.Velocity, l.Friction = [2]float32{1, 0}, [2]float32{1, 1}
	sb := storyboard.Storyboard{
		SceneDef: storyboard.SceneDef{Fonts: []storyboard.Font{{Number: 0, File: "num1.fnt", Height: -1}}},
		Scenes:   []storyboard.Scene{scene(5000, l)},
	}
	p := play(sb, fstest.MapFS{"num1.fnt": {Data: data}})
	v := New(p)
	var list List
	for range 100 {
		p.Tick()
		v.Draw(&list)
	}
	if n := testing.AllocsPerRun(100, func() { p.Tick(); v.Draw(&list) }); n != 0 {
		t.Errorf("allocations per tick and draw = %v, want 0", n)
	}
}

// A video background element and a 3D scene model are left out (ADR 050):
// Ikemen GO plays the video through FFmpeg and draws the model in a 3D
// background (storyboard.go:105 and 576-595, bgdef.go:386-395 @ 54d4148a); here
// the storyboard plays on with the rest of its background and draws nothing
// for either.
const videoDef = `[bg1def]
[bg1 video]
type = video
spriteno = 15,0
start = -160,60

[bg1 plain]
type = normal
spriteno = 15,0
start = -160,10
`

func TestDraw_AVideoElementAndASceneModelDrawNothingAndTheRestStillPlays(t *testing.T) {
	first := scene(10, still(1, 100, 200, 2))
	first.BackgroundName = "bg1"
	sb := storyboard.Storyboard{SceneDef: storyboard.SceneDef{Model: "intro.glb"}, Scenes: []storyboard.Scene{first}}
	p := play(sb, fstest.MapFS{"intro.def": {Data: []byte(videoDef)}})
	ops := draw(p)
	want := []Op{
		{Kind: OpSprite, X: 0, Y: 10, W: 100, H: 50, Group: 15, Alpha: 1},
		{Kind: OpSprite, X: 80, Y: 150, W: 40, H: 60, Group: 1, Alpha: 1},
	}
	assertOps(t, ops, want)
	for range 20 {
		p.Tick()
	}
	if p.Active() {
		t.Error("the storyboard did not end after its scene's 10 ticks")
	}
}
