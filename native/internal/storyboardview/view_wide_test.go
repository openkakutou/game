package storyboardview

import (
	"math"
	"testing"
	"testing/fstest"

	"github.com/openkakutou/character/storyboard"
	"github.com/openkakutou/game/native/internal/game"
	"golang.org/x/image/font/gofont/goregular"
)

// A storyboard whose localcoord is wider than 4:3 is shown as Ikemen GO shows
// it at its default 1280x720 screen: fitted to the height, centered, the part
// of the view that is 16:9 wide and as high as the localcoord (Anim.SetPos and
// Draw, anim.go:2447-2463 and 2613; aspectStateForSize, system.go:654-676 @
// 54d4148a). The view is the 4:3 canvas ly*16/9 x ly*4/3 holding that picture
// centered, so the painters' uniform stretch to the 4:3 screen gives the same
// picture with black bands above and below. The numbers below are worked out by
// hand: 1280x720 gives a canvas of 1280x960 and the picture offset 0,120;
// 384x224 gives 398.222x298.667 and 7.111,37.333; 500x250 gives
// 444.444x333.333 and -27.778,41.667.

func playAt(localcoord [2]int, scenes ...storyboard.Scene) *game.StoryboardPlayer {
	sb := storyboard.Storyboard{Info: storyboard.Info{Localcoord: localcoord}, Scenes: scenes}
	return play(sb, nil)
}

func closeTo(got, want float32) bool { return math.Abs(float64(got-want)) < 1e-3 }

func assertBox(t *testing.T, op Op, x, y, w, h float32) {
	t.Helper()
	if !closeTo(op.X, x) || !closeTo(op.Y, y) || !closeTo(op.W, w) || !closeTo(op.H, h) {
		t.Errorf("op box = %v,%v %vx%v, want %v,%v %vx%v", op.X, op.Y, op.W, op.H, x, y, w, h)
	}
}

func assertClip(t *testing.T, op Op, x, y, w, h float32) {
	t.Helper()
	got := op.Clip
	if !op.HasClip || !closeTo(got[0], x) || !closeTo(got[1], y) || !closeTo(got[2], w) || !closeTo(got[3], h) {
		t.Errorf("clip = %v %v, want %v,%v %vx%v", op.HasClip, got, x, y, w, h)
	}
}

func TestSize_AWideLocalcoordIsA4By3CanvasHoldingTheSixteenByNinePicture(t *testing.T) {
	cases := []struct {
		name       string
		localcoord [2]int
		w, h       float32
	}{
		{"1280x720", [2]int{1280, 720}, 1280, 960},
		{"384x224", [2]int{384, 224}, 398.2222, 298.6667},
		{"500x250, wider than 16:9", [2]int{500, 250}, 444.4444, 333.3333},
		{"320x240", [2]int{320, 240}, 320, 240},
		{"640x480", [2]int{640, 480}, 640, 480},
		{"320x480, narrower than 4:3", [2]int{320, 480}, 320, 480},
		{"unusable height", [2]int{1280, 0}, 320, 240},
	}
	for _, c := range cases {
		w, h := New(playAt(c.localcoord, scene(5))).Size()
		if !closeTo(w, c.w) || !closeTo(h, c.h) {
			t.Errorf("%s: size = %vx%v, want %vx%v", c.name, w, h, c.w, c.h)
		}
	}
}

func TestDraw_At1280x720EveryOpIsLowerByTheBandAndCutToThePicture(t *testing.T) {
	first := scene(30, still(1, 100, 200, 2))
	first.ClearColor = [3]int{4, 5, 6}
	first.FadeIn = storyboard.Fade{Time: 4, Color: [3]int{9, 8, 7}, Anim: -1}
	ops := draw(playAt([2]int{1280, 720}, first))
	if len(ops) != 3 {
		t.Fatalf("ops = %+v, want the clear color, the sprite and the fade", ops)
	}
	// The sprite (axis 20,50) is at 80,150 in the view, 120 lower in the canvas.
	assertBox(t, ops[1], 80, 270, 40, 60)
	assertClip(t, ops[1], 0, 120, 1280, 720)
	// The clear color and the fade cover the picture, not the bands, and need no clip.
	for _, i := range []int{0, 2} {
		assertBox(t, ops[i], 0, 120, 1280, 720)
		if ops[i].Kind != OpRect || ops[i].HasClip {
			t.Errorf("op %d = %+v, want a rectangle without a clip", i, ops[i])
		}
	}
}

func TestDraw_At384x224TheViewIsCenteredInTheCanvas(t *testing.T) {
	ops := draw(playAt([2]int{384, 224}, scene(30, still(1, 100, 200, 2))))
	if len(ops) != 1 {
		t.Fatalf("ops = %+v, want one sprite", ops)
	}
	assertBox(t, ops[0], 87.1111, 187.3333, 40, 60)
	assertClip(t, ops[0], 0, 37.3333, 398.2222, 224)
}

func TestDraw_AViewWiderThanTheSixteenByNineLosesItsSidesToTheClip(t *testing.T) {
	ops := draw(playAt([2]int{500, 250}, scene(30, still(1, 100, 200, 2))))
	if len(ops) != 1 {
		t.Fatalf("ops = %+v, want one sprite", ops)
	}
	assertBox(t, ops[0], 52.2222, 191.6667, 40, 60)
	assertClip(t, ops[0], 0, 41.6667, 444.4444, 250)
}

func TestDraw_ALayerWindowIsCutToThePictureToo(t *testing.T) {
	cases := []struct {
		name   string
		window [4]int
		x, y   float32
		w, h   float32
	}{
		{"inside the picture", [4]int{10, 20, 110, 70}, 10, 140, 100, 50},
		{"above the picture", [4]int{10, -30, 110, 70}, 10, 120, 100, 70},
		{"left of the picture", [4]int{-40, 20, 60, 70}, 0, 140, 60, 50},
		{"wholly in the band", [4]int{10, -50, 110, -10}, 10, 120, 100, 0},
	}
	for _, c := range cases {
		layer := still(1, 100, 200, 2)
		layer.Window = c.window
		ops := draw(playAt([2]int{1280, 720}, scene(30, layer)))
		if len(ops) != 1 {
			t.Fatalf("%s: ops = %+v, want one sprite", c.name, ops)
		}
		assertClip(t, ops[0], c.x, c.y, c.w, c.h)
	}
}

func TestDraw_ATurnedSpriteHasItsQuadMovedBelowTheBand(t *testing.T) {
	layer := still(2, 100, 100, 2)
	layer.Angle = 90
	ops := draw(playAt([2]int{1280, 720}, scene(30, layer)))
	// The 4:3 corners of this turn are 70,110 70,80 100,80 100,110
	// (TestDraw_AnAngleTurnsTheSpriteAroundItsAxis), each 120 lower here.
	want := [8]float32{70, 230, 70, 200, 100, 200, 100, 230}
	if len(ops) != 1 || !ops[0].HasQuad || !near(ops[0].Quad, want) {
		t.Errorf("ops = %+v, want one quad %v", ops, want)
	}
}

func TestDraw_AGlyphOfAWideStoryboardIsCutToThePicture(t *testing.T) {
	fsys := fstest.MapFS{"Font.def": {Data: []byte(viewFontDef)}, "Font.ttf": {Data: goregular.TTF}}
	sb := storyboard.Storyboard{
		Info:     storyboard.Info{Localcoord: [2]int{1280, 720}},
		SceneDef: storyboard.SceneDef{Fonts: []storyboard.Font{{Number: 0, File: "Font.def", Height: -1}}},
		Scenes:   []storyboard.Scene{scene(100, textLayer("A", 2))},
	}
	ops := draw(play(sb, fsys))
	if len(ops) == 0 {
		t.Fatal("no glyph op")
	}
	for _, op := range ops {
		if op.Kind != OpGlyph {
			continue
		}
		assertClip(t, op, 0, 120, 1280, 720)
	}
}

func TestDraw_AFourByThreeStoryboardKeepsItsOpsWithoutAnyClip(t *testing.T) {
	for _, localcoord := range [][2]int{{320, 240}, {640, 480}, {320, 480}} {
		ops := draw(playAt(localcoord, scene(30, still(1, 100, 200, 2))))
		if len(ops) != 1 || ops[0].HasClip || ops[0].X != 80 || ops[0].Y != 150 {
			t.Errorf("%v: ops = %+v, want one sprite at 80,150 with no clip", localcoord, ops)
		}
	}
}

// The element starts 95 from the left of the 384 view (the view's center 192
// plus start -97), 100 wide, tiled across: copies at -5, 95, 195 and 295, and
// one more at -105 for the 7.111 of the picture left of the view.
const tiledDef = `[bg1def]
[bg1]
type = normal
spriteno = 15,0
start = -97,10
tile = 1,0
layerno = 0
`

func TestDraw_ABackgroundTilesCoverThePictureBeyondTheView(t *testing.T) {
	first := scene(30)
	first.BackgroundName = "bg1"
	sb := storyboard.Storyboard{Info: storyboard.Info{Localcoord: [2]int{384, 224}}, Scenes: []storyboard.Scene{first}}
	ops := draw(play(sb, fstest.MapFS{"intro.def": {Data: []byte(tiledDef)}}))
	// Each copy is 7.111 to the right in the canvas, 37.333 lower.
	xs := []float32{-97.8889, 2.1111, 102.1111, 202.1111, 302.1111}
	if len(ops) != len(xs) {
		t.Fatalf("%d ops %+v, want %d tiles", len(ops), ops, len(xs))
	}
	for i, x := range xs {
		assertBox(t, ops[i], x, 47.3333, 100, 50)
	}
}

func TestDraw_AWideStoryboardAllocatesNothing(t *testing.T) {
	moving := still(2, 100, 100, 2)
	moving.Velocity, moving.Friction = [2]float32{1, 1}, [2]float32{1, 1}
	moving.Window = [4]int{0, 0, 200, 200}
	first := scene(5000, moving)
	first.ClearColor = [3]int{1, 2, 3}
	p := playAt([2]int{1280, 720}, first)
	v := New(p)
	var l List
	p.Tick()
	v.Draw(&l)
	if n := testing.AllocsPerRun(100, func() { p.Tick(); v.Draw(&l) }); n != 0 {
		t.Errorf("allocations per tick and draw = %v, want 0", n)
	}
}
