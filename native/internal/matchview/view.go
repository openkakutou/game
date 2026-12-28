// Package matchview composes the match into a flat list of drawing
// operations: the stage's layers, the shadows and reflections, the fighters,
// helpers, projectiles, explods, hit sparks and afterimages in Ikemen GO's
// order, the screen shake, the camera's zoom, the darkness of a super pause,
// the EnvColor fill and the collision boxes view. It draws nothing itself and
// has no graphics dependency, so the native painter and the web build run
// the same placement, order and effects (ADR 059).
//
// Every operation is plain data in pixels of the 320x240 view, all placement
// done: the camera, the zoom, the shake, a sprite's size, axis, turn and
// mirror are in the four corners it lands on, so a painter draws what it is
// given and computes no position. A sprite is named by its sheet, group and
// image (Key), a palette remap and, for an effect, the tint; a 3D model by
// what List.Bodies and List.Stage say. The lifebar and the other screens keep
// their own lists.
package matchview

import (
	"github.com/openkakutou/game/native/internal/game"
	"github.com/openkakutou/game/native/internal/model3d"
	"github.com/openkakutou/stage"
)

// The view the match lands in.
const (
	ViewWidth  = game.ViewW
	ViewHeight = game.ViewH
)

// Kind says which fields of an Op are used. Its values are the op codes of the
// web frame's match ops, so they must not be reordered.
type Kind uint8

const (
	// OpRect fills Quad with Colour, over what is behind it.
	OpRect Kind = iota
	// OpSprite draws the sprite Sprite (with Remap's palette when it is on) into
	// Quad, whose corners are the picture's top left, top right, bottom right
	// and bottom left as laid on the view; Mirror reads it back to front (its
	// horizontal flips the texture left to right, its vertical top to bottom),
	// the corners untouched. Shade says how the texture makes the colour,
	// Blend how it mixes with what is behind, Colour what it is multiplied by
	// (its alpha is the opacity) and Tint the palette effect of ShadePalFX.
	OpSprite
	// OpLayerTiles draws the copies of the sprite Sprite of a stage layer that
	// Run says, each a trapezoid (see TileRun.Shape) whose rows show the
	// texture's whole width between its edges, as a floor in perspective. Shade,
	// Blend and Colour are an OpSprite's. Only the copies that touch the view are
	// in it.
	OpLayerTiles
	// OpClip limits the ops that follow to Clip, x, y, width and height, until
	// the next OpClip or OpNoClip.
	OpClip
	// OpNoClip lifts the clip.
	OpNoClip
	// OpStageModel draws the 3D stage's model as List.Stage says: the groups
	// behind the fighters, or with Front the ones in front of them.
	OpStageModel
	// OpBody draws the 3D body List.Bodies[Body].
	OpBody
	// OpLifebar is where the lifebar's runs of layer Layer (-1 to 2) are drawn
	// among the match's ops, as Ikemen GO's passes over the fight screen
	// (system.go:3731-3843). The lifebar is not in this list: its own list's
	// runs (view.List.Layers) are painted at these places. A match whose
	// lifebar is not shown has none.
	OpLifebar
)

// Shade is how a sprite's texture makes the colour of its pixels. Its values
// are the shade codes of the web frame's match ops, so they must not be
// reordered.
type Shade uint8

const (
	// ShadeTexture is the texture multiplied by Colour.
	ShadeTexture Shade = iota
	// ShadeAddPass is the colour Colour alone through the texture's opacity:
	// the sprite's shape painted in a flat colour (a shadow, a PalFX's add, a
	// layer's black).
	ShadeAddPass
	// ShadeGrey is the mean of the texture's three channels times Colour.
	ShadeGrey
	// ShadePalFX is the texture changed as Tint says (hue, inversion,
	// desaturation, then added to and multiplied), its opacity times Colour's
	// alpha.
	ShadePalFX
)

// Op is one thing to draw, in pixels of the 320x240 view.
type Op struct {
	Kind   Kind
	Sprite Key
	Remap  game.Remap
	Quad   [4][2]float32
	Run    TileRun
	Mirror game.Mirror
	Shade  Shade
	Blend  game.Blend
	Colour [4]float32
	Tint   game.Tint
	Clip   [4]float32
	// Front is an OpStageModel's: the groups in front of the fighters.
	Front bool
	// Body is an OpBody's index in List.Bodies.
	Body int
	// Layer is an OpLifebar's layer.
	Layer int
}

// TileRun is a run of copies of a stage layer's sprite: the stage library's
// placement (stage.BGPlacement) cut to the copies the view shows. Copy (tx, ty),
// FirstX <= tx < FirstX+CountX and FirstY <= ty < FirstY+CountY, row by row, is
// Shape(tx, ty).
type TileRun struct {
	// X, Y and BottomX are the first copy's left edge, top row and bottom left
	// edge; StepX, StepY and BottomStepX how far each next copy moves them.
	X, Y, StepX, StepY, BottomX, BottomStepX float64
	FirstX, CountX, FirstY, CountY           int
	// Width, BottomWidth and Height are a copy's top width, bottom width and
	// height: a negative width or height mirrors the sprite. Shift is the
	// screen shake added to its y.
	Width, BottomWidth, Height, Shift float32
}

// Shape is copy (tx, ty): x, width, bottomX, bottomWidth, y and height, the top
// edge from x to x+width at y and the bottom edge from bottomX to
// bottomX+bottomWidth at y+height, in the view's pixels.
func (r *TileRun) Shape(tx, ty int) [6]float32 {
	x := r.X + float64(tx)*r.StepX
	y := r.Y + float64(ty)*r.StepY
	bottomX := r.BottomX + float64(tx)*r.BottomStepX
	return [6]float32{float32(x), r.Width, float32(bottomX), r.BottomWidth, float32(y) + r.Shift, r.Height}
}

// Body is a fighter's 3D model drawn at a place: Sheet names the fighter whose
// model it is (the sheet of game.Match.SheetOf), Placement the matrix that puts
// it on the view (the shake and the zoom in it), Skin and SkinLen the joint
// matrices in List.Skin it is posed with.
type Body struct {
	Sheet         int
	Placement     [16]float32
	Skin, SkinLen int
	// Light multiplies its colours, 1 but in the darkening of a SuperPause.
	Light float32
}

// StageDraw is what the 3D stage's model is drawn with, the same for the
// groups behind the fighters and the ones in front: the camera, the PalFX's
// multiplication and addition, and the stage's own clock in ticks.
type StageDraw struct {
	Camera   model3d.StageCamera
	Mul, Add [3]float32
	Ticks    int
}

// List is a frame's ops in paint order, later on top. Composing into a List
// empties it first and keeps its capacity, so a list reused every frame stops
// allocating.
type List struct {
	Ops    []Op
	Bodies []Body
	Skin   []float32
	Stage  StageDraw
}

func (l *List) reset() {
	l.Ops = l.Ops[:0]
	l.Bodies = l.Bodies[:0]
	l.Skin = l.Skin[:0]
	l.Stage = StageDraw{}
}

// View composes the match of one flow into a List, tick after tick. It holds
// what stays the same through a match (the sprites' sizes and axes, the
// stage's layers, its 3D model) and the buffers it reuses.
type View struct {
	loadedFor *game.Match
	// lazy is set for a view loaded with LoadLazy.
	lazy  *lazyLoad
	sizes map[Key]Size
	// layers places the stage's 2D layers, tick after tick: one simulation per match.
	layers *game.StageLayers
	// model is the match's 3D stage model, nil for a 2D stage or one whose
	// model could not be read; modelView is its camera's definition.
	model             *model3d.Stage
	modelView         model3d.StageView
	stageScale, shift float64

	// casts and order are the buffers of the shadows and reflections, and of
	// what the match draws in order (Match.DrawOrder).
	casts []game.Cast
	order []game.Drawn

	// The frame being composed: the list, the projection every quad goes
	// through, the match's camera in view pixels and the fighters' ground line.
	list         *List
	proj         projection
	camX, camY   float64
	groundY      float32
	screenGround float64
	// light is what the colours of all a SuperPause darkens are multiplied by (game.Match.Brightness).
	light float32
}

// New is a view with nothing loaded.
func New() *View {
	return &View{sizes: map[Key]Size{}}
}

// LoadedFor reports whether Load was called for m, the match it is composing.
func (v *View) LoadedFor(m *game.Match) bool { return m != nil && v.loadedFor == m }

// StageModel is the parsed 3D model of the loaded match's stage and its
// camera's definition, nil for a 2D stage.
func (v *View) StageModel() (*model3d.Stage, model3d.StageView) { return v.model, v.modelView }

// SetStageModel gives the view the stage's 3D model, read elsewhere than by
// Load (the web reads it once the page has fetched the file): the scene then
// names it, from the next Match.
func (v *View) SetStageModel(m *model3d.Stage, view model3d.StageView) {
	v.model, v.modelView = m, view
}

// Match composes f's match into l: the whole picture of the fight, under the
// lifebar.
func (v *View) Match(l *List, f *game.Flow) {
	l.reset()
	v.list = l
	m := f.Match
	v.light = float32(m.Brightness())
	v.screenGround = game.GroundLine(f.Stage, v.stageScale, v.shift, game.DefaultGround)
	v.camX, v.camY = game.ViewCamX(m), game.ViewCamY(m) // the match's camera, in view pixels, its height not yet zoomed
	// The layers are placed for this tick's camera: the height already times the zoom.
	v.layers.StepMatch(m)
	zoom := m.CameraZoom()
	// The fighters' ground line, which the camera's height and the element
	// zoffsetlink names move (Camera.setScreenPos, src/camera.go:207-213 @
	// v1.0.0).
	v.groundY = float32(game.CameraGround(v.screenGround, v.camY) + v.layers.GroundOffset())
	v.proj = projection{}
	if len(f.Stage.Elements) == 0 && v.model == nil { // a stage with no art keeps the flat backdrop
		// The floor is where the fighters' feet stand, zoomed with them.
		floorY := float32(game.FeetRow(v.screenGround, v.camY, zoom))
		v.fill(0, 0, ViewWidth, floorY, skyColour)
		v.fill(0, floorY, ViewWidth, ViewHeight-floorY, floorColour)
	}
	// The screen shake moves the whole match view up by its offset (stage.go:693-696), not the lifebar.
	v.proj.shiftY = float32(-m.Shake.Offset() * ViewWidth / game.FighterSpace)
	v.order = m.DrawOrder(v.order)
	if m.Env.Active() {
		v.drawEnvColor(f)
	} else {
		v.drawField(f)
	}
	v.lifebarAt(f, 1)
	v.zoomed(m)
	v.drawPass(f, game.PassTop)
	if f.ClsnDisplay {
		v.drawClsn(m)
	}
	v.lifebarAt(f, 2)
}

// zoomed scales what stands on the stage by the camera's zoom, about the view's
// middle and the ground line the camera's height does not move.
func (v *View) zoomed(m *game.Match) {
	v.proj.zoomAbout(float32(m.CameraZoom()), ViewWidth/2, float32(v.screenGround))
}

// drawEnvColor adds the EnvColor that fills the screen instead of the stage, of
// the shadows and of the lifebar's first layers, the fighters over it only when
// under; the sprites on top are drawn over it anyway (system.go:3708-3849).
func (v *View) drawEnvColor(f *game.Flow) {
	c := f.Match.Env.Color
	v.cover([4]float32{float32(c[0]) / 255, float32(c[1]) / 255, float32(c[2]) / 255, 1})
	if f.Match.Env.Under {
		v.zoomed(f.Match)
		v.drawPass(f, game.PassMain)
	}
}

// drawField adds the stage, what lies on it, the lifebar's first layers and the
// fighters.
func (v *View) drawField(f *game.Flow) {
	m := f.Match
	noBG := m.AssertedByAny("nobg")
	if len(f.Stage.Elements) > 0 || v.model != nil {
		// What the stage leaves bare, the edge a shake uncovers among it.
		v.cover(bareColour(f.Stage.BGdef, noBG))
	}
	if !noBG {
		v.stageModel(m, false)
		v.drawLayers(f, v.layers.Below())
	}
	// The sprites of layer -1 are over the stage's elements of a layer
	// under 0 and under the others (system.go:3731-3744).
	v.zoomed(m)
	v.drawPass(f, game.PassBack)
	v.proj.zoom = 0
	if !noBG {
		v.drawLayers(f, v.layers.Behind()[len(v.layers.Below()):])
	}
	// What Ikemen GO draws before the shadows is drawn under them
	// (system.go:3751).
	v.zoomed(m)
	v.drawPass(f, game.PassUnder)
	v.lifebarAt(f, -1)
	// The shadows and reflections lie on the stage under every fighter
	// (system.go:3762-3769).
	v.drawCasts(f)
	v.lifebarAt(f, 0)
	v.drawPass(f, game.PassMain)
	v.proj.zoom = 0
	if !m.AssertedByAny("nofg") {
		v.stageModel(m, true)
		v.drawLayers(f, v.layers.Front())
	}
}

// bareColour is what the view is filled with before the stage is drawn
// (system.go:3708-3727): the stage's bgclearcolor, magenta when it says
// debugbg, black while a fighter hides the stage.
func bareColour(def stage.BGdef, hidden bool) [4]float32 {
	if hidden {
		return rgb(0, 0, 0)
	}
	if def.DebugBG {
		return rgb(255, 0, 255)
	}
	c := def.ClearColor
	return rgb(uint8(c.R), uint8(c.G), uint8(c.B))
}

// lifebarAt marks where the lifebar's runs of each of layers are drawn, when
// the match shows a lifebar.
func (v *View) lifebarAt(f *game.Flow, layers ...int) {
	if f.Lifebar == nil || f.BarsHidden() {
		return
	}
	for _, layer := range layers {
		v.list.Ops = append(v.list.Ops, Op{Kind: OpLifebar, Layer: layer})
	}
}

// darken multiplies the colours of the ops of the list from the one of index from on by the light a SuperPause leaves
// (sys.brightness times the source of every blend, v1.0.0, anim.go:859-860).
func (v *View) darken(from int) {
	if v.light == 1 {
		return
	}
	ops := v.list.Ops[from:]
	for i := range ops {
		op := &ops[i]
		switch op.Kind {
		case OpRect, OpSprite, OpLayerTiles:
			if op.Shade == ShadeGrey {
				// Weighed by the destination, which stays bright (render.go:877-883).
				continue
			}
			// A palette effect's own multiplication is what its shade reads.
			colour := op.Colour[:3]
			if op.Shade == ShadePalFX {
				colour = op.Tint.Mul[:]
			}
			for j := range colour {
				colour[j] *= v.light
			}
		case OpBody:
			v.list.Bodies[op.Body].Light *= v.light
		}
	}
}
