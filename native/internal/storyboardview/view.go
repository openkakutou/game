// Package storyboardview turns what a storyboard player shows into a flat draw
// list of rectangles, sprites of the storyboard's sprite sheet, sheared quads
// and the glyphs of its texts, in pixels of the storyboard's view, each with
// the clip window it is cut to. It draws nothing itself and has no graphics
// dependency, so the native painter and the web build run the same ordering,
// placement and flips (ADR 040).
package storyboardview

import (
	"strings"

	"github.com/openkakutou/engine/v2/match"
	"github.com/openkakutou/game/native/internal/game"
	"github.com/openkakutou/stage"
)

// Kind says which fields of an Op are used. Its values are the op codes of the
// web frame's storyboard ops, so they must not be reordered.
type Kind uint8

const (
	// OpRect fills X, Y, W, H with the color R, G, B as Blend says: normal,
	// over what is behind it at the opacity Alpha (0 to 1), or add and
	// subtract, which weigh the color by Alpha and what is behind by Dst:
	// back*Dst + color*Alpha, back*Dst - color*Alpha.
	OpRect Kind = iota
	// OpSprite draws sprite Group, Image of the storyboard's sheet into X, Y,
	// W, H, mirrored by FlipX and FlipY, mixed with what is behind it as Blend
	// says (game.Blend) at the opacity Alpha. A sprite with HasQuad is drawn
	// on Quad instead of X, Y, W, H; one with HasClip is cut to Clip.
	OpSprite
	// OpGlyph draws the glyph Rune of font number Font of the storyboard at
	// Variant (see game.StoryboardText) into X, Y, W, H, its colors multiplied
	// by R, G, B and its opacity Alpha; one with HasClip is cut to Clip, and one
	// with HasQuad is drawn on Quad instead of X, Y, W, H.
	OpGlyph
)

// Op is one thing to draw, in pixels of the canvas (Size).
type Op struct {
	Kind         Kind
	X, Y, W, H   float32
	FlipX, FlipY bool
	Group, Image int
	// Font, Variant and Rune name an OpGlyph's glyph.
	Font, Variant int
	Rune          rune
	// Smooth says an OpGlyph's texture is filtered linearly, as Ikemen GO's
	// TrueType atlases are (font_gl33.go:457-470, newTexture filter true); a
	// bitmap font's 8-bit sprites are filtered nearest (image.go:939).
	Smooth  bool
	Blend   game.Blend
	R, G, B uint8
	Alpha   float32
	// Dst is the weight of what is behind a rectangle that adds or subtracts.
	Dst float32
	// Clip is the rectangle x, y, width, height the op is cut to when HasClip.
	Clip    [4]float32
	HasClip bool
	// Quad is where the corners of the sprite's image go when HasQuad, the
	// x and y of each in turn: top left, top right, bottom right and bottom
	// left of the image as stored, the flips already in the corners.
	Quad    [8]float32
	HasQuad bool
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

// View builds the draw list of one storyboard playing. Its view is the
// storyboard's localcoord, width x height. A localcoord wider than 4:3 is shown
// as Ikemen GO shows it at its default 1280x720 screen: the picture is
// 16:9 wide and as high as the view, centered (Anim.SetPos and Draw, anim.go:
// 2447-2463 and 2613; aspectStateForSize, system.go:654-676 @ 54d4148a). The
// ops are then placed in a 4:3 canvas holding that picture (ADR 049), which
// the painters stretch uniformly to the 4:3 screen.
type View struct {
	player           *game.StoryboardPlayer
	sheet            map[spriteID]spriteBox
	width, height    int
	wide             bool
	canvasW, canvasH float32
	// shiftX and shiftY move the view's origin to the canvas's (shiftX is
	// negative for a view wider than 16:9).
	shiftX, shiftY float32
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
	v.placeCanvas()
	return v
}

func (v *View) placeCanvas() {
	_, wide := game.FourThirdsWidth(float64(v.width), float64(v.height))
	v.canvasW, v.canvasH = float32(v.width), float32(v.height)
	if !wide {
		return
	}
	v.wide = true
	height := float32(v.height)
	v.canvasW, v.canvasH = height*game.ReferenceScreenWidth/game.ReferenceScreenHeight, height*4/3
	v.shiftX = (v.canvasW - float32(v.width)) / 2
	v.shiftY = (v.canvasH - height) / 2
}

// Size is the canvas's width and height in pixels: the storyboard's localcoord
// (320x240 when it has none) when it is 4:3 or narrower, else the 4:3 canvas
// that holds its 16:9 picture, such as 1280x960 for 1280x720.
func (v *View) Size() (width, height float32) { return v.canvasW, v.canvasH }

// Draw fills l with what the player shows after its last Tick, in Ikemen GO's
// order (storyboard.go:1080-1110 @ 54d4148a): for each layer number 0 to 2, the
// clear color when it is the scene's, the background elements of that number,
// and the layers of that number, each followed by its text; then the fade's
// animation and its rectangle (Fade.draw, rect.go:152-175).
func (v *View) Draw(l *List) {
	l.Ops = l.Ops[:0]
	if !v.player.Active() {
		return
	}
	sv := v.player.View()
	for pass := range layerPasses {
		if sv.Clear && sv.ClearLayerNo == pass {
			v.addClear(l, sv)
		}
		v.addBackground(l, sv, pass)
		v.addTexts(l, sv, pass, 0)
		for i := range sv.Layers {
			if sv.Layers[i].LayerNo == pass {
				v.addLayer(l, &sv.Layers[i])
			}
			v.addTexts(l, sv, pass, i+1)
		}
	}
	if sv.HasFadeAnim {
		v.addLayer(l, &sv.FadeAnim)
	}
	if sv.FadeAlpha > 0 {
		v.addRect(l, sv.FadeColor, float32(sv.FadeAlpha))
	}
	v.fit(l)
}

// fit moves the ops of a wide storyboard from the view into the canvas and cuts
// each to the picture. The rectangles are not touched: they cover the picture
// as built (picture).
func (v *View) fit(l *List) {
	if !v.wide {
		return
	}
	picture := v.picture()
	for i := range l.Ops {
		op := &l.Ops[i]
		if op.Kind == OpRect {
			continue
		}
		v.move(op)
		if op.HasClip {
			op.Clip = intersect(op.Clip, picture)
		} else {
			op.Clip = picture
		}
		op.HasClip = true
	}
}

// picture is the rectangle x, y, width, height of the canvas that shows the
// view's picture: all of the canvas but the bands above and below.
func (v *View) picture() [4]float32 {
	return [4]float32{0, v.shiftY, v.canvasW, float32(v.height)}
}

func (v *View) move(op *Op) {
	op.X += v.shiftX
	op.Y += v.shiftY
	if op.HasClip {
		op.Clip[0] += v.shiftX
		op.Clip[1] += v.shiftY
	}
	if op.HasQuad {
		for i := 0; i < len(op.Quad); i += 2 {
			op.Quad[i] += v.shiftX
			op.Quad[i+1] += v.shiftY
		}
	}
}

// intersect is the rectangle x, y, width, height both a and b hold, of no size
// when they do not meet.
func intersect(a, b [4]float32) [4]float32 {
	x1, y1 := max(a[0], b[0]), max(a[1], b[1])
	x2, y2 := min(a[0]+a[2], b[0]+b[2]), min(a[1]+a[3], b[1]+b[3])
	return [4]float32{x1, y1, max(x2-x1, 0), max(y2-y1, 0)}
}

// addTexts adds the glyphs of the texts of the layer number pass that draw
// after the first after layers of the view (StoryboardText.After).
func (v *View) addTexts(l *List, sv *game.StoryboardView, pass, after int) {
	for i := range sv.Texts {
		text := &sv.Texts[i]
		if text.LayerNo != pass || text.After != after {
			continue
		}
		sheared := text.Angle != 0 || text.XAngle != 0 || text.YAngle != 0 || text.XShear != 0
		for _, g := range text.Glyphs {
			op := Op{
				Kind: OpGlyph, Font: text.Font, Variant: text.Variant, Rune: g.Rune,
				X: g.X, Y: g.Y, W: g.W, H: g.H, R: text.Color[0], G: text.Color[1], B: text.Color[2], Alpha: text.Alpha, Smooth: text.Smooth,
				HasClip: text.HasWindow, Clip: text.Window,
			}
			if sheared {
				quad, ok := v.glyphQuad(text, g)
				if !ok {
					continue
				}
				op.Quad, op.HasQuad = quad, true
			}
			l.Ops = append(l.Ops, op)
		}
	}
}

func (v *View) addRect(l *List, color [3]int, alpha float32) {
	p := v.picture()
	l.Ops = append(l.Ops, Op{Kind: OpRect, X: p[0], Y: p[1], W: p[2], H: p[3], R: channel(color[0]), G: channel(color[1]), B: channel(color[2]), Alpha: alpha})
}

// addClear adds the scene's clear color as its cleartrans and clearalpha say.
// The alpha is the key's own, clamped to 0..255, and the trans only picks the
// equation (SetRect, iniutils.go:2526-2556 @ 54d4148a); none is opaque
// whatever the alpha (Rect.Draw, rect.go:289-298), and the default is add
// (FillRectTrans, render.go:1174-1180). An add of source 1 and destination 0
// is the opaque fast path (renderWithBlending, render.go:1136-1138). A sub
// weighs what is behind by the destination and takes the color off by the
// source (render.go:1040-1066); a subadd takes the color's mean off by the
// destination, then adds the color by the source (render.go:1068-1105), each
// pass drawn only when its weight is not 0. Every other add weighs what is
// behind by the destination, then adds the color by the source
// (render.go:1139-1162).
// shortcut: a trans name Ikemen GO does not know is the default without
// being logged, as transBlend logs it (anim.go:2434); upgrade by logging it
// once when the storyboard loads.
func (v *View) addClear(l *List, sv *game.StoryboardView) {
	c := sv.ClearColor
	src, dst := clearWeight(sv.ClearAlpha[0]), clearWeight(sv.ClearAlpha[1])
	switch strings.ToLower(strings.TrimSpace(sv.ClearTrans)) {
	case "none":
		v.addRect(l, c, 1)
	case "sub":
		v.addMixed(l, c, game.BlendSub, src, dst)
	case "subadd":
		mean := (int(channel(c[0])) + int(channel(c[1])) + int(channel(c[2]))) / 3
		if dst > 0 {
			v.addMixed(l, [3]int{mean, mean, mean}, game.BlendSub, dst, 1)
		}
		if src > 0 {
			v.addMixed(l, c, game.BlendAdd, src, 1)
		}
	default:
		if src == 1 && dst == 0 {
			v.addRect(l, c, 1)
			return
		}
		v.addMixed(l, c, game.BlendAdd, src, dst)
	}
}

// clearWeight is a clearalpha value, 0 to 255 held, as a weight from 0 to 1.
func clearWeight(alpha int) float32 { return float32(min(max(alpha, 0), 255)) / 255 }

// addMixed adds a rectangle over the whole picture weighing its color by alpha and what is
// behind it by dst.
func (v *View) addMixed(l *List, color [3]int, blend game.Blend, alpha, dst float32) {
	p := v.picture()
	l.Ops = append(l.Ops, Op{
		Kind: OpRect, X: p[0], Y: p[1], W: p[2], H: p[3], Blend: blend, Alpha: alpha, Dst: dst,
		R: channel(color[0]), G: channel(color[1]), B: channel(color[2]),
	})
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
	// shortcut: a storyboard frame's blend is an add or nothing, at full weight: its Op has one pass and no shade for
	// the black and grey ones of game.BlendPasses; upgrade when a storyboard needs an alpha.
	blend, alpha := game.BlendNormal, float32(1)
	if game.AdditiveBlend(string(layer.Blend)) {
		blend = game.BlendAdd
	}
	op := Op{
		Kind: OpSprite, Group: layer.Group, Image: layer.Image,
		X: layer.X + ox*sx, Y: layer.Y + oy*sy, W: float32(box.width) * sx, H: float32(box.height) * sy,
		FlipX: mirror.H, FlipY: mirror.V, Blend: blend, Alpha: alpha,
	}
	if layer.Window != [4]float32{} {
		w := layer.Window
		op.Clip, op.HasClip = [4]float32{w[0], w[1], w[2] - w[0], w[3] - w[1]}, true
	}
	if layer.Angle != 0 || layer.XAngle != 0 || layer.YAngle != 0 || layer.XShear != 0 {
		quad, ok := v.spriteQuad(layer, box, mirror)
		if !ok {
			return
		}
		op.Quad, op.HasQuad = quad, true
	}
	l.Ops = append(l.Ops, op)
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
	x, y := game.LayerOrigin(e, box.axisX, box.axisY, 0, 0, 1, float64(v.width), 0)
	x, y = x+state.OffsetX, y+state.OffsetY
	sclX, sclY := game.ElementScale(e, 0)
	w, h := float64(box.width)*sclX, float64(box.height)*sclY
	stepX, stepY := w+float64(e.TileSpacingX), h+float64(e.TileSpacingY)
	// A view narrower than the picture has copies out to its edges: the run
	// starts and ends margin further out.
	margin := max(float64(v.shiftX), 0)
	x0, nx := game.TileRun(x+margin, stepX, float64(v.width)+2*margin, e.TileX)
	x0 -= margin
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
