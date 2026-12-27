package game

import (
	"strings"
	"testing"

	"github.com/openkakutou/stage"
)

func layersStage(t *testing.T, def string) *stage.Stage {
	t.Helper()
	st, err := stage.Parse(strings.NewReader(def))
	if err != nil {
		t.Fatal(err)
	}
	return &st
}

const layersHead = `[StageInfo]
localcoord = 320,240
zoffset = 200
[Camera]
boundleft = -100
boundright = 100
`

func TestStageLayersPlaceASpriteByItsAxisAndTheCamera(t *testing.T) {
	st := layersStage(t, layersHead+`
[BG fixed]
type = normal
spriteno = 0,0
start = 0,0
delta = 0,0
[BG scrolling]
type = normal
spriteno = 0,0
start = 0,0
delta = 1,1
`)
	l := NewStageLayers(st)
	l.AddSprite(stage.SpriteRef{Group: 0, Image: 0}, 40, 30, 20, 10)
	l.Step(0, 0, 0, 1)
	// The view's middle is 160: the sprite's axis (20, 10) lands on start (0, 0), so
	// its top left is (160-20, 0-10) and its size is its own.
	_, p, ok := l.Placement(0)
	if !ok || p.X != 140 || p.Y != -10 || p.Width != 40 || p.Height != 30 {
		t.Fatalf("fixed element: drawn %v, x %v y %v, %v x %v; want 140, -10, 40 x 30", ok, p.X, p.Y, p.Width, p.Height)
	}
	// A camera 10 right and 4 down moves a delta-1 element 10 left and 4 up.
	l.Step(0, 10, 4, 1)
	_, fixed, _ := l.Placement(0)
	_, moved, _ := l.Placement(1)
	if fixed.X != 140 || fixed.Y != -10 {
		t.Errorf("a delta-0 element moved with the camera: %v, %v", fixed.X, fixed.Y)
	}
	if moved.X != 130 || moved.Y != -14 {
		t.Errorf("delta-1 element at %v, %v, want 130, -14", moved.X, moved.Y)
	}
}

func TestStageLayersDrawNothingForASpriteTheSheetCannotGive(t *testing.T) {
	st := layersStage(t, layersHead+`
[BG known]
type = normal
spriteno = 0,0
start = 0,0
[BG unknown]
type = normal
spriteno = 9,9
start = 0,0
[BG blank]
type = normal
spriteno = -1,0
start = 0,0
`)
	l := NewStageLayers(st)
	l.AddSprite(stage.SpriteRef{Group: 0, Image: 0}, 40, 30, 0, 0)
	l.Step(0, 0, 0, 1)
	for i, want := range []bool{true, false, false} {
		if _, _, ok := l.Placement(i); ok != want {
			t.Errorf("element %d drawn = %v, want %v", i, ok, want)
		}
	}
}

func TestStageLayersFollowTheAnimationAndTheControllers(t *testing.T) {
	st := layersStage(t, layersHead+`
[BG flame]
type = anim
actionno = 1
start = 0,0
id = 5
[Begin Action 1]
0,0, 0,0, 5
0,1, 0,0, 5
[BGCtrlDef hide]
ctrlid = 5
looptime = 100
[BGCtrl off]
type = Visible
time = 12
value = 0
`)
	l := NewStageLayers(st)
	l.AddSprite(stage.SpriteRef{Group: 0, Image: 0}, 10, 10, 0, 0)
	l.AddSprite(stage.SpriteRef{Group: 0, Image: 1}, 30, 20, 0, 0)
	l.Step(2, 0, 0, 1)
	if ref, p, ok := l.Placement(0); !ok || ref.Image != 0 || p.Width != 10 {
		t.Errorf("tick 2: image %d width %v drawn %v, want the first frame, 10 wide", ref.Image, p.Width, ok)
	}
	l.Step(7, 0, 0, 1)
	if ref, p, ok := l.Placement(0); !ok || ref.Image != 1 || p.Width != 30 || p.Height != 20 {
		t.Errorf("tick 7: image %d, %v x %v, drawn %v, want the second frame, 30 x 20", ref.Image, p.Width, p.Height, ok)
	}
	l.Step(13, 0, 0, 1)
	if _, _, ok := l.Placement(0); ok {
		t.Error("tick 13: the visible controller did not hide the element")
	}
}

func TestStageLayersSplitBehindAndInFrontOfTheFighters(t *testing.T) {
	st := layersStage(t, layersHead+`
[BG a]
type = normal
spriteno = 0,0
layerno = 1
[BG b]
type = normal
spriteno = 0,0
layerno = 0
[BG c]
type = normal
spriteno = 0,0
layerno = -1
`)
	l := NewStageLayers(st)
	if got := l.Behind(); len(got) != 2 || got[0] != 2 || got[1] != 1 {
		t.Errorf("behind = %v, want [2 1] (layer -1 then 0)", got)
	}
	if got := l.Front(); len(got) != 1 || got[0] != 0 {
		t.Errorf("front = %v, want [0]", got)
	}
	if got := l.Below(); len(got) != 1 || got[0] != 2 {
		t.Errorf("below = %v, want [2] (the element of layer -1, drawn before the sprites of layer -1)", got)
	}
}

func TestStageLayersShowTheActionAnAnimControllerGivesAnyElement(t *testing.T) {
	// A plain sprite element: an anim controller gives it the stage's action 2 from tick 3
	// (Ikemen GO changeAnim, stage.go:536-550); an action the stage does not declare is ignored.
	st := layersStage(t, layersHead+`
[BG plain]
type = normal
spriteno = 0,0
start = 0,0
id = 7
[BG other]
type = normal
spriteno = 0,0
start = 0,0
id = 8
[Begin Action 2]
0,1, 0,0, 4
[BGCtrlDef swap]
ctrlid = 7
looptime = 100
[BGCtrl a]
type = Anim
time = 3
value = 2
[BGCtrlDef missing]
ctrlid = 8
looptime = 100
[BGCtrl b]
type = Anim
time = 3
value = 9
`)
	l := NewStageLayers(st)
	l.AddSprite(stage.SpriteRef{Group: 0, Image: 0}, 10, 10, 0, 0)
	l.AddSprite(stage.SpriteRef{Group: 0, Image: 1}, 30, 20, 0, 0)
	l.Step(1, 0, 0, 1)
	if ref, _, _ := l.Placement(0); ref.Image != 0 {
		t.Errorf("tick 1: image %d, want its own sprite 0", ref.Image)
	}
	l.Step(5, 0, 0, 1)
	if ref, p, ok := l.Placement(0); !ok || ref.Image != 1 || p.Width != 30 {
		t.Errorf("tick 5: image %d, width %v, drawn %v, want the action's sprite 1, 30 wide", ref.Image, p.Width, ok)
	}
	if ref, _, ok := l.Placement(1); !ok || ref.Image != 0 {
		t.Errorf("an undeclared action: image %d drawn %v, want its own sprite 0", ref.Image, ok)
	}
}

func TestStageLayersBlendWithTheActionAnAnimControllerGivesAnElement(t *testing.T) {
	// Element 0 is a plain sprite, opaque; an anim controller gives it action 2 from
	// tick 3, whose frame is drawn AS128D64 with palette index 0 transparent.
	// Element 1 is an animated element on action 1 (plain), moved to action 2 at tick 3.
	// Element 2 keeps its own "trans = sub": a trans word decides the blend, the action's
	// frame transparency is ignored (Ikemen GO anim.go:971-990).
	st := layersStage(t, layersHead+`
[BG plain]
type = normal
spriteno = 0,0
id = 7
[BG flame]
type = anim
actionno = 1
id = 7
[BG sub]
type = normal
spriteno = 0,0
trans = sub
id = 7
[Begin Action 1]
0,0, 0,0, 4
[Begin Action 2]
0,1, 0,0, 4, , AS128D64
[BGCtrlDef swap]
ctrlid = 7
looptime = 100
[BGCtrl a]
type = Anim
time = 3
value = 2
`)
	l := NewStageLayers(st)
	l.AddSprite(stage.SpriteRef{Group: 0, Image: 0}, 10, 10, 0, 0)
	l.AddSprite(stage.SpriteRef{Group: 0, Image: 1}, 10, 10, 0, 0)
	own := LayerBlend{Count: 1, Passes: [2]LayerPass{{PassSprite, BlendNormal, 1}}}
	action := LayerBlend{
		Count:  2,
		Passes: [2]LayerPass{{PassBlack, BlendNormal, 191.0 / 255}, {PassSprite, BlendAdd, 128.0 / 255}},
		Masked: true,
	}
	subtract := LayerBlend{Count: 1, Passes: [2]LayerPass{{PassSprite, BlendSub, 1}}, Masked: true}

	l.Step(1, 0, 0, 1)
	if got := l.Blend(0); got != own {
		t.Errorf("tick 1, plain element: %+v, want its own %+v", got, own)
	}
	if got := l.Blend(1); got != (LayerBlend{Count: 1, Passes: own.Passes, Masked: true}) {
		t.Errorf("tick 1, animated element: %+v, want its action 1's plain frame", got)
	}
	l.Step(5, 0, 0, 1)
	if got := l.Blend(0); got != action {
		t.Errorf("tick 5, plain element given action 2: %+v, want the action's %+v", got, action)
	}
	if got := l.Blend(1); got != action {
		t.Errorf("tick 5, animated element moved to action 2: %+v, want the action's %+v", got, action)
	}
	if got := l.Blend(2); got != subtract {
		t.Errorf("tick 5, element with trans = sub: %+v, want its own %+v", got, subtract)
	}
}

// A layer with positionlink is placed from the start of the layer before it
// and scrolls with it (stage.go:1654-1664, 1749-1756).
func TestStageLayers_ALinkedLayerStartsFromTheOneBeforeIt(t *testing.T) {
	l := NewStageLayers(layersStage(t, layersHead+`
[BG wall]
type = normal
spriteno = 0,0
start = 10,120
delta = .5,.5
[BG door]
type = normal
spriteno = 0,0
start = 30,-20
positionlink = 1
`))
	l.AddSprite(stage.SpriteRef{Group: 0, Image: 0}, 40, 30, 0, 0)
	l.Step(0, 20, 8, 1)
	_, door, ok := l.Placement(1)
	if !ok || door.X != 160+10+30-10 || door.Y != 120-20-4 {
		t.Errorf("linked layer: drawn %v at %v, %v, want 190, 96", ok, door.X, door.Y)
	}
}

// maskwindow clips a layer, x counted from the view's middle and the far
// corner left out (stage.go:699-746).
func TestStageLayers_AMaskWindowClipsItsLayer(t *testing.T) {
	l := NewStageLayers(layersStage(t, layersHead+`
[BG water]
type = normal
spriteno = 0,0
start = 0,0
delta = 0,0
maskwindow = -60,50,60,90
`))
	l.AddSprite(stage.SpriteRef{Group: 0, Image: 0}, 320, 240, 160, 0)
	l.Step(0, 0, 0, 1)
	_, p, ok := l.Placement(0)
	if !ok || p.ClipX != 100 || p.ClipY != 50 || p.ClipW != 120 || p.ClipH != 40 {
		t.Errorf("clip: drawn %v, %v, %v, %v x %v; want 100, 50, 120 x 40", ok, p.ClipX, p.ClipY, p.ClipW, p.ClipH)
	}
}

// A frame's own scale and angle, and what the Interpolate lines add at the
// tick, reach the placement and the blend (src/anim.go:717-783, 933-952 @
// v1.0.0).
func TestStageLayersDrawAFrameOnItsWayToTheNext(t *testing.T) {
	st := layersStage(t, layersHead+`
[BG glow]
type = anim
actionno = 1
start = 0,0
[Begin Action 1]
0,0, 0,0, 10, , AS255D255
Interpolate Blend
Interpolate Scale
Interpolate Angle
0,0, 0,0, 10, , AS155D255, 3, 1, 90
`)
	l := NewStageLayers(st)
	l.AddSprite(stage.SpriteRef{Group: 0, Image: 0}, 10, 10, 5, 5)
	l.Step(5, 0, 0, 1)
	_, p, ok := l.Placement(0)
	if !ok || p.Width != 20 || p.Height != 10 || p.Angle != 45 || p.PivotX != 160 || p.X != 150 {
		t.Errorf("half way: drawn %v, %+v, want 20 x 10 from x 150, turned 45 about x 160", ok, p)
	}
	blend := l.Blend(0)
	if blend.Count != 1 || blend.Passes[0].Weight != 205.0/255 {
		t.Errorf("half way the blend is %+v, want one pass at 205/255", blend)
	}
}

// The element zoffsetlink names carries the ground, in the stage's units
// (src/stage.go:1855-1858, src/camera.go:207-213 @ v1.0.0).
func TestStageLayersGroundOffset_FollowsTheLinkedElement(t *testing.T) {
	st := layersStage(t, `[StageInfo]
localcoord = 640,480
zoffset = 400
zoffsetlink = 3
[BG boat]
type = normal
spriteno = 0,0
id = 3
velocity = 0,2
`)
	l := NewStageLayers(st)
	l.Step(4, 0, 0, 1)
	// Five ticks at 2 units of a stage twice the view.
	if got := l.GroundOffset(); got != 5 {
		t.Errorf("ground moved by %v, want 5", got)
	}
}
