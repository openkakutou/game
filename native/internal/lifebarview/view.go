// Package lifebarview turns a lifebar and what the match shows into a flat
// draw list: sprites of the lifebar's sheet, fighter faces, glyphs of its
// fonts, built-in text, and clip rectangles. It draws nothing itself and has
// no graphics dependency, so the native painter and the web build run the same
// stepping, layering, placement and text layout.
package lifebarview

import (
	"bytes"
	"fmt"
	"io/fs"
	"os"

	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/game/native/internal/bmfont"
	"github.com/openkakutou/game/native/internal/game"
	"github.com/openkakutou/lifebar"
	"github.com/openkakutou/sff"
)

// ViewWidth and ViewHeight are the view the lifebar lands in.
const (
	ViewWidth  = 320
	ViewHeight = 240
)

// BuiltInGlyphWidth and BuiltInGlyphHeight are the built-in font's cell: a
// built-in text is as wide as its letters times the width, and a lifebar text
// position is a baseline, the height under the text's top.
const (
	BuiltInGlyphWidth  = 6
	BuiltInGlyphHeight = 7
)

// Kind says which fields of an Op are used. Its values are the op codes of
// the web frame's lifebar ops, so they must not be reordered.
type Kind uint8

const (
	// OpSprite draws sprite Group, Image of the lifebar's sheet into X, Y, W, H.
	OpSprite Kind = iota
	// OpFace draws the portrait of fighter Side into X, Y, W, H.
	OpFace
	// OpGlyph draws the glyph of Rune in bank Bank of lifebar font Font into X, Y, W, H.
	OpGlyph
	// OpText draws List.Texts[Text] in the built-in font, its top left at X, Y.
	OpText
	// OpClip limits the following ops to X, Y, W, H, until the next OpClip or OpNoClip.
	OpClip
	// OpNoClip lifts the clip.
	OpNoClip
)

// Op is one thing to draw, in pixels of the 320x240 view; FlipX mirrors a
// sprite or a face.
type Op struct {
	Kind         Kind
	X, Y, W, H   float32
	FlipX        bool
	Group, Image int
	Side         int
	Font, Bank   int
	Rune         rune
	Text         int
}

// List is a frame's ops in paint order, later on top. Drawing into a List
// empties it first and keeps its capacity, so a list reused every frame stops
// allocating.
type List struct {
	Ops   []Op
	Texts []string
}

func (l *List) reset() {
	l.Ops = l.Ops[:0]
	l.Texts = l.Texts[:0]
}

// Face is the size and axis of a fighter's portrait; a zero Size is a fighter
// without one.
type Face struct{ Size, Axis [2]int }

// PowerLevel is a fighter's power and its power cap.
type PowerLevel struct{ Value, Max float64 }

// Fraction is how full the power bar is, 0 to 1.
func (p PowerLevel) Fraction() float64 {
	if p.Max <= 0 {
		return 0
	}
	return min(max(p.Value/p.Max, 0), 1)
}

// LifeFraction is how full a bar of life h is, for a fighter of life lifeMax.
func LifeFraction(h, lifeMax int) float64 {
	if lifeMax <= 0 {
		return 0
	}
	return float64(min(max(h, 0), lifeMax)) / float64(lifeMax)
}

type spriteID struct{ group, image int }

// spriteBox is a sheet sprite's size and axis, read from its header.
type spriteBox = lifebar.SpriteBox

// View builds the draw list of one lifebar. It keeps the life meters' state
// between frames, and the sheet's sprite sizes and axes read once.
type View struct {
	hud    *game.HUDLifebar
	sheet  map[spriteID]spriteBox
	meters [2]lifebar.Meter
	health [2]int
	tick   int
	placed []bmfont.Placed
	out    *List
}

// New reads the sprite sizes and axes of hud's sheet from fsys, no pixel
// decoded. A sheet that is missing or unreadable leaves the view without
// sprites; the texts still draw.
func New(hud *game.HUDLifebar, fsys fs.FS) *View {
	v := &View{hud: hud, sheet: map[spriteID]spriteBox{}, tick: -1}
	v.loadSheet(fsys)
	return v
}

func (v *View) loadSheet(fsys fs.FS) {
	if v.hud.Sprites == "" {
		return
	}
	data, err := fs.ReadFile(fsys, v.hud.Sprites)
	if err != nil {
		return
	}
	groups, err := sff.Load(bytes.NewReader(data))
	if err != nil {
		fmt.Fprintln(os.Stderr, "openkakutou: lifebar sprites:", err)
		return
	}
	for _, g := range groups {
		for _, sp := range g.Sprites {
			if sp.Width == 0 || sp.Height == 0 {
				continue
			}
			v.sheet[spriteID{sp.Group, sp.Image}] = spriteBox{Axis: [2]int{sp.AxisX, sp.AxisY}, Size: [2]int{sp.Width, sp.Height}}
		}
	}
}

// Reset makes the next match frame start the meters again, as a new match does.
func (v *View) Reset() { v.tick = -1 }

// screen is where the lifebar lands in the 320x240 view (Ikemen GO's
// fightscreen scale and offset for that game size).
func (v *View) screen() lifebar.Screen {
	return v.hud.Screen([2]int{ViewWidth, ViewHeight}, [2]int{ViewWidth, ViewHeight})
}

// step advances the life meters once per simulated tick since the last call;
// a tick going back means a new round, which starts full.
func (v *View) step(tick int, health, lifeMax [2]int) {
	if tick == v.tick {
		return
	}
	steps := 1
	if tick < v.tick || v.tick < 0 {
		for i := range v.meters {
			v.meters[i] = lifebar.NewMeter()
			v.health[i] = health[i]
		}
	} else {
		steps = tick - v.tick
	}
	for range steps {
		v.stepMeters(health, lifeMax)
	}
	v.tick = tick
}

func (v *View) stepMeters(health, lifeMax [2]int) {
	for i := range v.meters {
		// The engine exposes no move type: a drop in life stands in for
		// Ikemen GO's getHit, which freezes the trailing fill.
		hit := health[i] < v.health[i]
		mid := v.hud.Life[i].Mid
		v.meters[i].Step(v.hud.Life[i], lifebar.LifeTick{Life: float32(LifeFraction(health[i], lifeMax[i])), GetHit: hit, HasMid: mid.HasAnim || mid.HasSprite})
		v.health[i] = health[i]
	}
}

// sampleNames and sampleTimer are the texts of the sample lifebar the
// appearance screen shows.
var sampleNames = [2]string{"Player 1", "Player 2"}

const sampleTimer = "99"

// Sample fills l with the lifebar as the appearance screen previews it: both
// life bars full, the power bars empty, ticks into the animations.
func (v *View) Sample(l *List, ticks int) {
	full := [2]lifebar.Meter{lifebar.NewMeter(), lifebar.NewMeter()}
	full[0].Top, full[1].Top = 1, 1
	empty := PowerLevel{Max: evaluator.DefaultPowerMax}
	v.paint(l, ticks, full, [2]PowerLevel{empty, empty}, sampleNames, sampleTimer)
}

// paint adds the lifebar in Ikemen GO's order: layer by layer, life then
// power bars, each one's backgrounds, trailing fill, front fill, top
// (FightScreen.draw, fightscreen.go:5757).
func (v *View) paint(l *List, ticks int, life [2]lifebar.Meter, power [2]PowerLevel, names [2]string, timer string) {
	l.reset()
	v.out = l
	s := v.screen()
	for layer := range 3 {
		for i := range 2 {
			bar := atValue(v.hud.Life[i].Bar, float64(life[i].Top)*100, 100)
			v.addBar(s, bar, layer, ticks, life[i].Top, life[i].Mid)
		}
		for i := range 2 {
			bar := atValue(v.hud.Power[i].Bar, min(power[i].Value, power[i].Max), power[i].Max)
			fill := float32(power[i].Fraction())
			v.addBar(s, bar, layer, ticks, fill, fill)
		}
		for i := range 2 {
			n := v.hud.Name[i]
			v.addElement(s, n.Bg, n.Pos, layer, ticks)
		}
		v.addElement(s, v.hud.Time.Bg, v.hud.Time.Pos, layer, ticks)
	}
	v.addTexts(s, names, timer)
	for layer := range 3 {
		for i := range 2 {
			n := v.hud.Name[i]
			v.addElement(s, n.Top, n.Pos, layer, ticks)
		}
		v.addElement(s, v.hud.Time.Top, v.hud.Time.Pos, layer, ticks)
	}
}

// atValue is b with the backgrounds and front its per-value variants pick
// at value (of max): a life percentage, or a power.
func atValue(b lifebar.Bar, value, max float64) lifebar.Bar {
	b.Bg0 = lifebar.Pick(b.Bg0, b.Bg0Variants, value, max)
	b.Bg1 = lifebar.Pick(b.Bg1, b.Bg1Variants, value, max)
	b.Bg2 = lifebar.Pick(b.Bg2, b.Bg2Variants, value, max)
	b.Front = lifebar.Pick(b.Front, b.FrontVariants, value, max)
	return b
}

func (v *View) addClip(r lifebar.Rect) {
	v.out.Ops = append(v.out.Ops, Op{Kind: OpClip, X: float32(r.X), Y: float32(r.Y), W: float32(r.W), H: float32(r.H)})
}

func (v *View) addBar(s lifebar.Screen, b lifebar.Bar, layer, ticks int, top, mid float32) {
	for _, e := range []lifebar.Element{b.Bg0, b.Bg1, b.Bg2} {
		v.addElement(s, e, b.Pos, layer, ticks)
	}
	if b.Mid.Layout.LayerNo == layer || b.Front.Layout.LayerNo == layer {
		v.addFills(s, b, layer, ticks, top, mid)
	}
	v.addElement(s, b.Top, b.Pos, layer, ticks)
}

// addFills adds the trailing fill clipped to mid, then the front fill clipped
// to top.
func (v *View) addFills(s lifebar.Screen, b lifebar.Bar, layer, ticks int, top, mid float32) {
	front, trail := b.Clips(s, top, mid)
	v.addClip(trail)
	v.addElement(s, b.Mid, b.Pos, layer, ticks)
	v.addClip(front)
	v.addElement(s, b.Front, b.Pos, layer, ticks)
	v.out.Ops = append(v.out.Ops, Op{Kind: OpNoClip})
}

func (v *View) addElement(s lifebar.Screen, e lifebar.Element, pos [2]int, layer, ticks int) {
	if e.Layout.LayerNo != layer {
		return
	}
	fr, ok := v.hud.Frame(e, ticks)
	if !ok {
		return
	}
	box, ok := v.sheet[spriteID{fr.Group, fr.Image}]
	if !ok {
		return
	}
	p := s.Place(e, fr, box, pos)
	v.out.Ops = append(v.out.Ops, Op{Kind: OpSprite, Group: fr.Group, Image: fr.Image, X: float32(p.X), Y: float32(p.Y), W: float32(p.W), H: float32(p.H), FlipX: p.FlipX})
}

// addTexts adds the names and the timer where the lifebar places them, in the
// lifebar's own font, else the built-in one.
func (v *View) addTexts(s lifebar.Screen, names [2]string, timer string) {
	for i, name := range v.hud.Name {
		if name.Name.Font.No >= 0 {
			v.addText(s, name.Name, name.Pos, names[i])
		}
	}
	if v.hud.Time.Counter.Font.No >= 0 {
		v.addText(s, v.hud.Time.Counter, v.hud.Time.Pos, timer)
	}
}
