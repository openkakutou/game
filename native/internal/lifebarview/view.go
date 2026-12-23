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
	"math"
	"os"
	"strconv"
	"strings"

	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/match"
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
	// OpFace draws portrait Face (see Portrait) into X, Y, W, H.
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
	Face         int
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
// without one. Scl is the ratio of its character's localcoord (320 over its
// width) the portrait is drawn with on top of the layout's scale, as Ikemen
// GO's portraitscale; 0 reads 1.
type Face struct {
	Size, Axis [2]int
	Scl        float64
}

// Portraits is how many portraits a match has: two for each sheet.
const Portraits = 2 * match.MaxPlayers

// Faces are a match's portraits, by Portrait.
type Faces [Portraits]Face

// Portrait numbers a sheet's portrait: its lifebar face, or with mate its
// teammate face (a Turns side's waiting members). The sheet is the one of
// game.Match.SheetOf, so one-on-one portraits are 0 and 1.
func Portrait(sheet int, mate bool) int {
	if mate {
		return match.MaxPlayers + sheet
	}
	return sheet
}

// PowerLevel is a fighter's power and its power cap.
type PowerLevel struct{ Value, Max float64 }

// Fraction is how full the power bar is, 0 to 1.
func (p PowerLevel) Fraction() float64 {
	if p.Max <= 0 {
		return 0
	}
	return min(max(p.Value/p.Max, 0), 1)
}

// LevelFraction is how full a power bar with levelbars is: the power within the
// level it reached, each 1000 filling the bar again, and the top level (the max
// less 1000) filling it as a bar of one (PowerBar.draw, fightscreen.go:1168-1170).
// Like Ikemen GO's, it is not clamped, so a max under 1000 reads over 1.
func (p PowerLevel) LevelFraction() float32 {
	if p.Max <= 0 {
		return 0
	}
	value := int(min(max(p.Value, 0), p.Max))
	level := float32(value / levelPower)
	return float32(value)/levelPower - min(level, float32(p.Max)/levelPower-1)
}

// levelPower is the power of one level of a power bar.
const levelPower = 1000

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
	fr     frame
	health [match.MaxPlayers]int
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
func (v *View) step(tick int, fr *frame) {
	if tick == v.tick {
		return
	}
	steps := 1
	if tick < v.tick || v.tick < 0 {
		for i := range fr.meters {
			fr.meters[i] = lifebar.NewMeter()
			v.health[i] = fr.healthOf(i)
		}
	} else {
		steps = tick - v.tick
	}
	for range steps {
		v.stepMeters(fr)
	}
	v.tick = tick
}

func (v *View) stepMeters(fr *frame) {
	for side := range fr.sides {
		sf := &fr.sides[side]
		for k := range sf.count {
			slot := game.SlotOf(side, k)
			health := sf.bars[k].health
			// The engine exposes no move type: a drop in life stands in for
			// Ikemen GO's getHit, which freezes the trailing fill.
			hit := health < v.health[slot]
			life := sf.layout.Life[slot]
			mid := life.Mid
			fr.meters[slot].Step(life, lifebar.LifeTick{Life: float32(LifeFraction(health, sf.bars[k].lifeMax)), GetHit: hit, HasMid: mid.HasAnim || mid.HasSprite})
			v.health[slot] = health
		}
	}
}

// sampleNames and sampleSeconds are the texts of the sample lifebar the
// appearance screen shows.
var sampleNames = [2]string{"Player 1", "Player 2"}

const sampleSeconds = 99

// NoTimeLimit is the seconds left of a round without a time limit.
const NoTimeLimit = -1

// Sample fills l with the lifebar as the appearance screen previews it: both
// life bars full, the power bars empty, ticks into the animations.
func (v *View) Sample(l *List, ticks int) {
	var fr frame
	for side := range fr.sides {
		sf := &fr.sides[side]
		sf.layout = v.hud.TeamLayout(game.Team{})
		sf.count = 1
		sf.bars[0] = seat{name: sampleNames[side], power: PowerLevel{Max: evaluator.DefaultPowerMax}}
		fr.meters[side] = lifebar.NewMeter()
		fr.meters[side].Top = 1
	}
	v.paint(l, ticks, &fr, sampleSeconds)
}

// paint adds the lifebar in Ikemen GO's order: layer by layer, life then
// power bars, each one's backgrounds, trailing fill, front fill, top
// (FightScreen.draw, fightscreen.go:5757), side by side and slot by slot.
func (v *View) paint(l *List, ticks int, fr *frame, seconds int) {
	l.reset()
	v.out = l
	s := v.screen()
	for layer := range 3 {
		for side := range fr.sides {
			v.addLifeBars(s, fr, side, layer, ticks)
		}
		for side := range fr.sides {
			v.addPowerBars(s, fr, side, layer, ticks)
		}
		for side := range fr.sides {
			v.addNameBgs(s, fr, side, layer, ticks)
		}
		v.addElement(s, v.hud.Time.Bg, v.hud.Time.Pos, layer, ticks)
	}
	v.addTexts(s, fr, seconds)
	for layer := range 3 {
		for side := range fr.sides {
			sf := &fr.sides[side]
			first, last, step := seatOrder(sf.count, sf.layout.Name[side].LeaderOnTop)
			for k := first; k != last; k += step {
				n := sf.layout.Name[game.SlotOf(side, k)]
				v.addElement(s, n.Top, n.Pos, layer, ticks)
			}
		}
		v.addElement(s, v.hud.Time.Top, v.hud.Time.Pos, layer, ticks)
	}
}

// seatOrder is the order a side's slots are drawn in: the first one first, or
// last when the layout puts the leader on top.
func seatOrder(count int, leaderOnTop bool) (first, last, step int) {
	if leaderOnTop {
		return count - 1, -1, -1
	}
	return 0, count, 1
}

func (v *View) addLifeBars(s lifebar.Screen, fr *frame, side, layer, ticks int) {
	sf := &fr.sides[side]
	first, last, step := seatOrder(sf.count, sf.layout.Life[side].LeaderOnTop)
	for k := first; k != last; k += step {
		slot := game.SlotOf(side, k)
		m := fr.meters[slot]
		bar := atRatio(sf.layout.Life[slot].Bar, lifeRatio(sf.bars[k]))
		v.addBar(s, bar, layer, ticks, fills{top: m.Top, mid: m.Mid, scale: sf.layout.Life[slot].ScaleFill})
	}
}

// addPowerBars adds side's power bars; a side sharing its power has only its
// first one (fightscreen.go:5785). Each prints its counter and value texts
// between its fills and its top (PowerBar.draw, fightscreen.go:1160-1262).
func (v *View) addPowerBars(s lifebar.Screen, fr *frame, side, layer, ticks int) {
	sf := &fr.sides[side]
	first, last, step := seatOrder(sf.count, sf.layout.Power[side].LeaderOnTop)
	for k := first; k != last; k += step {
		if k != 0 && sf.sharedPower {
			continue
		}
		p := sf.bars[k].power
		pb := sf.layout.Power[game.SlotOf(side, k)]
		bar := atPower(pb.Bar, int(min(p.Value, p.Max)), int(p.Max))
		fill := float32(p.Fraction())
		if pb.LevelBars {
			fill = p.LevelFraction()
		}
		v.addBarBody(s, bar, layer, ticks, fills{top: fill, mid: fill, scale: pb.ScaleFill})
		v.addPowerTexts(s, pb, p, fill, layer)
		v.addElement(s, bar.Top, bar.Pos, layer, ticks)
	}
}

// addPowerTexts adds a power bar's counter, the power over its rounding as the
// level reached, and its value, the power over its own rounding or its
// percentage of the max. Each is drawn when the base counter has a font, in the
// text the counter's key picks (fightscreen.go:1229, 1250).
func (v *View) addPowerTexts(s lifebar.Screen, pb lifebar.PowerBar, p PowerLevel, fill float32, layer int) {
	if pb.Counter.Font.No < 0 {
		return
	}
	power := int(min(p.Value, p.Max))
	limit := int(p.Max)
	counter := pb.CounterText(power, limit)
	if counter.Layout.LayerNo == layer {
		v.addText(s, counter, pb.Pos, strings.Replace(counter.Text, "%i", strconv.Itoa(power/pb.CounterRounding), 1))
	}
	value := pb.ValueText(power, limit)
	if value.Font.No < 0 || value.Layout.LayerNo != layer {
		return
	}
	text := strings.Replace(value.Text, "%d", strconv.Itoa(power/pb.ValueRounding), 1)
	text = strings.Replace(text, "%p", strconv.Itoa(int(math.Round(float64(fill)*100))), 1)
	v.addText(s, value, pb.Pos, text)
}

// addNameBgs adds the backgrounds of side's names, and of its Turns
// teammates' names.
func (v *View) addNameBgs(s lifebar.Screen, fr *frame, side, layer, ticks int) {
	sf := &fr.sides[side]
	first, last, step := seatOrder(sf.count, sf.layout.Name[side].LeaderOnTop)
	for k := first; k != last; k += step {
		n := sf.layout.Name[game.SlotOf(side, k)]
		if k == 0 {
			mates, count := sf.teammates(n.Teammate.KoHide, n.Teammate.Pos, n.Teammate.Spacing)
			for _, mate := range mates[:count] {
				v.addElement(s, n.Teammate.Bg, mate.pos, layer, ticks)
			}
		}
		v.addElement(s, n.Bg, n.Pos, layer, ticks)
	}
}

// atRatio is b with the backgrounds and front its per-value variants pick at
// ratio, the life over the max life.
func atRatio(b lifebar.Bar, ratio float32) lifebar.Bar {
	b.Bg0 = lifebar.Pick(b.Bg0, b.Bg0Variants, ratio)
	b.Bg1 = lifebar.Pick(b.Bg1, b.Bg1Variants, ratio)
	b.Bg2 = lifebar.Pick(b.Bg2, b.Bg2Variants, ratio)
	b.Front = lifebar.Pick(b.Front, b.FrontVariants, ratio)
	return b
}

// atPower is b with the backgrounds and front its per-value variants pick at
// power (of max).
func atPower(b lifebar.Bar, power, max int) lifebar.Bar {
	b.Bg0 = lifebar.PickPower(b.Bg0, b.Bg0Variants, power, max)
	b.Bg1 = lifebar.PickPower(b.Bg1, b.Bg1Variants, power, max)
	b.Bg2 = lifebar.PickPower(b.Bg2, b.Bg2Variants, power, max)
	b.Front = lifebar.PickPower(b.Front, b.FrontVariants, power, max)
	return b
}

// lifeRatio is s's life over its max life, in float32 as Ikemen GO computes
// it for the bar variants (fightscreen.go:556); 0 without a max life.
func lifeRatio(s seat) float32 {
	if s.lifeMax <= 0 {
		return 0
	}
	return float32(s.health) / float32(s.lifeMax)
}

func (v *View) addClip(r lifebar.Rect) {
	v.out.Ops = append(v.out.Ops, Op{Kind: OpClip, X: float32(r.X), Y: float32(r.Y), W: float32(r.W), H: float32(r.H)})
}

func (v *View) addBar(s lifebar.Screen, b lifebar.Bar, layer, ticks int, f fills) {
	v.addBarBody(s, b, layer, ticks, f)
	v.addElement(s, b.Top, b.Pos, layer, ticks)
}

// fills is how full a bar's front fill (top) and trailing fill (mid) are, 0 to
// 1, and whether the bar shows them by scaling its sprites (scalefill) instead
// of clipping them.
type fills struct {
	top, mid float32
	scale    bool
}

// addBarBody adds a bar's backgrounds and fills, all but its top.
func (v *View) addBarBody(s lifebar.Screen, b lifebar.Bar, layer, ticks int, f fills) {
	for _, e := range []lifebar.Element{b.Bg0, b.Bg1, b.Bg2} {
		v.addElement(s, e, b.Pos, layer, ticks)
	}
	if b.Mid.Layout.LayerNo == layer || b.Front.Layout.LayerNo == layer {
		v.addFills(s, b, layer, ticks, f)
	}
}

// addFills adds the trailing fill clipped to mid, then the front fill clipped
// to top. With scalefill both are clipped to the full range and their sprites
// scaled along it by their fill (LifeBar.draw, fightscreen.go:721, 748-753).
func (v *View) addFills(s lifebar.Screen, b lifebar.Bar, layer, ticks int, f fills) {
	front, trail := b.Clips(s, f.top, f.mid)
	mid, top := b.Mid, b.Front
	if f.scale {
		front, _ = b.Clips(s, 1, 1)
		trail = front
		mid, top = scaledAlong(b, mid, f.mid), scaledAlong(b, top, f.top)
	}
	v.addClip(trail)
	v.addElement(s, mid, b.Pos, layer, ticks)
	v.addClip(front)
	v.addElement(s, top, b.Pos, layer, ticks)
	v.out.Ops = append(v.out.Ops, Op{Kind: OpNoClip})
}

// scaledAlong is e with its sprite scaled by fill along b's range: its height
// for a range on y, its width otherwise. Drawn at fill 0 it would be nothing.
func scaledAlong(b lifebar.Bar, e lifebar.Element, fill float32) lifebar.Element {
	axis := 0
	if b.RangeY != [2]int{} {
		axis = 1
	}
	e.Layout.Scale[axis] *= fill
	return e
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
// lifebar's own font, else the built-in one. The timer prints the seconds left
// as they are, "o" without a time limit (FightScreenTime.draw, fightscreen.go:
// 2436-2441).
func (v *View) addTexts(s lifebar.Screen, fr *frame, seconds int) {
	for side := range fr.sides {
		sf := &fr.sides[side]
		first, last, step := seatOrder(sf.count, sf.layout.Name[side].LeaderOnTop)
		for k := first; k != last; k += step {
			n := sf.layout.Name[game.SlotOf(side, k)]
			if k == 0 && n.Teammate.Name.Font.No >= 0 {
				mates, count := sf.teammates(n.Teammate.KoHide, n.Teammate.Pos, n.Teammate.Spacing)
				for _, mate := range mates[:count] {
					v.addText(s, n.Teammate.Name, mate.pos, sf.members[mate.member].name)
				}
			}
			if n.Name.Font.No >= 0 {
				v.addText(s, n.Name, n.Pos, sf.bars[k].name)
			}
		}
	}
	if v.hud.Time.Counter.Font.No >= 0 {
		timer := "o"
		points := math.MaxInt // the highest counterN. shows without a time limit
		if seconds != NoTimeLimit {
			timer = strconv.Itoa(seconds)
			points = seconds
		}
		counter := lifebar.PickTextPoints(v.hud.Time.Counter, v.hud.Time.CounterVariants, points)
		v.addText(s, counter, v.hud.Time.Pos, timer)
	}
}
