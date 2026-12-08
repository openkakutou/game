// Package storyboardview turns what a storyboard player shows into a flat draw
// list of rectangles and sprites of the storyboard's sprite sheet, in pixels
// of the storyboard's view. It draws nothing itself and has no graphics
// dependency, so the native painter and the web build run the same ordering,
// placement and flips (ADR 040).
package storyboardview

import (
	"github.com/openkakutou/engine/v2/match"
	"github.com/openkakutou/game/native/internal/game"
	"github.com/openkakutou/stage"
)

// Kind says which fields of an Op are used. Its values are the op codes of the
// web frame's storyboard ops, so they must not be reordered.
type Kind uint8

const (
	// OpRect fills X, Y, W, H with the color R, G, B at the opacity Alpha (0 to 1).
	OpRect Kind = iota
	// OpSprite draws sprite Group, Image of the storyboard's sheet into X, Y,
	// W, H, mirrored by FlipX and FlipY, mixed with what is behind it as Blend
	// says (game.Blend) at the opacity Alpha.
	OpSprite
)

// Op is one thing to draw, in pixels of the view (Size).
type Op struct {
	Kind         Kind
	X, Y, W, H   float32
	FlipX, FlipY bool
	Group, Image int
	Blend        game.Blend
	R, G, B      uint8
	Alpha        float32
}

// List is a frame's ops in paint order, later on top. Drawing into a List
// empties it first and keeps its capacity, so a list reused every frame stops
// allocating.
type List struct{ Ops []Op }

// The view of a storyboard that does not say, and the layer numbers it draws:
// Ikemen GO draws a storyboard once for each (script.go:6195-6197 @ 54d4148a).
const (
	defaultWidth  = 320
	defaultHeight = 240
	layerPasses   = 3
)

type spriteID struct{ group, image int }

// spriteBox is a sheet sprite's size and axis, read from its header.
type spriteBox struct{ width, height, axisX, axisY int }

// View builds the draw list of one storyboard playing.
type View struct {
	player        *game.StoryboardPlayer
	sheet         map[spriteID]spriteBox
	width, height int
	// states are the controller states of the background elements of
	// statesFor at statesTick, kept while the background and tick stay.
	states     []stage.BGLayerState
	statesFor  *stage.Stage
	statesTick int
}

// New reads the sprite sizes and axes of the sheet of p's storyboard, no pixel
// decoded. A storyboard without a sheet draws its rectangles only.
func New(p *game.StoryboardPlayer) *View {
	v := &View{player: p, sheet: map[spriteID]spriteBox{}, width: defaultWidth, height: defaultHeight}
	coord := p.File.Storyboard.Info.Localcoord
	if coord[0] > 0 && coord[1] > 0 {
		v.width, v.height = coord[0], coord[1]
	}
	for _, g := range p.Files.Sprites {
		for _, sp := range g.Sprites {
			if sp.Width == 0 || sp.Height == 0 {
				continue
			}
			v.sheet[spriteID{sp.Group, sp.Image}] = spriteBox{sp.Width, sp.Height, sp.AxisX, sp.AxisY}
		}
	}
	return v
}

// Size is the view's width and height: the storyboard's localcoord, 320x240
// when it has none.
func (v *View) Size() (width, height int) { return v.width, v.height }

// Draw fills l with what the player shows after its last Tick, in Ikemen GO's
// order (storyboard.go:1080-1110 @ 54d4148a): for each layer number 0 to 2, the
// clear color when it is the scene's, the background elements of that number,
// and the layers of that number; then the fade.
func (v *View) Draw(l *List) {
	l.Ops = l.Ops[:0]
	if !v.player.Active() {
		return
	}
	sv := v.player.View()
	for pass := range layerPasses {
		if sv.Clear && sv.ClearLayerNo == pass {
			v.addRect(l, sv.ClearColor, 1)
		}
		v.addBackground(l, sv, pass)
		for i := range sv.Layers {
			if sv.Layers[i].LayerNo == pass {
				v.addLayer(l, &sv.Layers[i])
			}
		}
	}
	if sv.FadeAlpha > 0 {
		v.addRect(l, sv.FadeColor, float32(sv.FadeAlpha))
	}
}

func (v *View) addRect(l *List, color [3]int, alpha float32) {
	l.Ops = append(l.Ops, Op{Kind: OpRect, W: float32(v.width), H: float32(v.height), R: channel(color[0]), G: channel(color[1]), B: channel(color[2]), Alpha: alpha})
}

// channel is a color component, held to 0..255.
func channel(c int) uint8 { return uint8(min(max(c, 0), 255)) }

// addLayer adds the layer's sprite: its axis on the layer's position, mirrored
// by the layer's facing and the frame's flip, scaled around the axis.
func (v *View) addLayer(l *List, layer *game.StoryboardLayer) {
	box, ok := v.sheet[spriteID{layer.Group, layer.Image}]
	if !ok {
		return
	}
	facing := match.FacingRight
	if layer.Facing < 0 {
		facing = match.FacingLeft
	}
	mirror := game.MirrorOf(facing, layer.Flip)
	sx, sy := layer.Scale[0], layer.Scale[1]
	ox := game.SpriteOffsetX(0, box.width, box.axisX, match.FacingRight, mirror)
	oy := game.SpriteOffsetY(0, box.height, box.axisY, mirror)
	blend, alpha := game.SpriteBlend("", [2]int{}, string(layer.Blend))
	l.Ops = append(l.Ops, Op{
		Kind: OpSprite, Group: layer.Group, Image: layer.Image,
		X: layer.X + ox*sx, Y: layer.Y + oy*sy, W: float32(box.width) * sx, H: float32(box.height) * sy,
		FlipX: mirror.H, FlipY: mirror.V, Blend: blend, Alpha: alpha,
	})
}

// addBackground adds the scene's background elements of the layer number pass,
// in file order, as the stage draws them with the camera at 0 and scale 1
// (BGDef.draw, bgdef.go:379-409 @ 54d4148a): placed by game.LayerOrigin, moved
// by their controllers, tiled as they ask.
// shortcut: the stage library reads no velocity, trans or mask of an element,
// so a background element does not scroll by itself, blend or cut a color;
// upgrade with the library.
func (v *View) addBackground(l *List, sv *game.StoryboardView, pass int) {
	st := v.player.Background(sv.Background)
	if st == nil {
		return
	}
	ticks := max(sv.BackgroundTicks-1, 0)
	states := v.controllerStates(st, ticks)
	for i, e := range st.Elements {
		state := states[i]
		if e.LayerNo != pass || !state.Visible || !state.Enabled {
			continue
		}
		if state.AnimAction >= 0 {
			e.Type, e.ActionNumber = stage.BGElementAnim, state.AnimAction
		}
		ref, ok := game.LayerSprite(st, e, ticks)
		if !ok {
			continue
		}
		box, ok := v.sheet[spriteID{ref.Group, ref.Image}]
		if !ok {
			continue
		}
		v.addTiles(l, e, ref, box, state)
	}
}

// addTiles adds the copies of a background element's sprite.
func (v *View) addTiles(l *List, e stage.BGElement, ref stage.SpriteRef, box spriteBox, state stage.BGLayerState) {
	x, y := game.LayerOrigin(e, box.axisX, box.axisY, 0, 1, float64(v.width), 0)
	x, y = x+state.OffsetX, y+state.OffsetY
	sclX, sclY := game.ElementScale(e)
	w, h := float64(box.width)*sclX, float64(box.height)*sclY
	stepX, stepY := w+float64(e.TileSpacingX), h+float64(e.TileSpacingY)
	x0, nx := game.TileRun(x, stepX, float64(v.width), e.TileX)
	y0, ny := game.TileRun(y, stepY, float64(v.height), e.TileY)
	for ty := range ny {
		for tx := range nx {
			l.Ops = append(l.Ops, Op{
				Kind: OpSprite, Group: ref.Group, Image: ref.Image,
				X: float32(x0 + float64(tx)*stepX), Y: float32(y0 + float64(ty)*stepY), W: float32(w), H: float32(h),
				Blend: game.BlendNormal, Alpha: 1,
			})
		}
	}
}

// controllerStates are the states the background's controllers put its
// elements in at tick, resolved once for each tick.
// shortcut: stage.ResolveBGCtrlState allocates its result, once per tick of a
// scene with a background; upgrade when the library fills a caller's slice.
func (v *View) controllerStates(st *stage.Stage, tick int) []stage.BGLayerState {
	if st != v.statesFor || tick != v.statesTick || v.states == nil {
		v.states = stage.ResolveBGCtrlState(*st, tick)
		v.statesFor, v.statesTick = st, tick
	}
	return v.states
}
