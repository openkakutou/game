package ui

import (
	"bytes"
	"fmt"
	"image/color"
	"io/fs"
	"strings"
	"unicode/utf8"

	"github.com/openkakutou/character/air"
	"github.com/openkakutou/game/native/internal/game"
	"github.com/openkakutou/game/native/internal/lifebarhud"
	"github.com/openkakutou/screenpack/view"
)

// facePicture is a sprite of a fighter's sheet in a palette of it.
type facePicture struct {
	fighter      *game.Fighter
	group, image int
	remap        game.Remap
}

// dialoguePictures numbers the portraits the dialogues show: an op names one by its number (view.OpPicture), and the
// host asks for its pixels the first time. A number is never given twice, though the pictures of a dialogue are
// forgotten with it: they hold the fighters of its match.
type dialoguePictures struct {
	numbers  map[facePicture]int
	pictures map[int]facePicture
	next     int
	palettes lifebarhud.PaletteCache
	// sheet is the last sprite file read, of.
	sheet *bytes.Reader
	of    *game.Fighter
}

func (p *dialoguePictures) number(picture facePicture) int {
	if n, known := p.numbers[picture]; known {
		return n
	}
	if p.numbers == nil {
		p.numbers, p.pictures = map[facePicture]int{}, map[int]facePicture{}
	}
	n := p.next
	p.next++
	p.numbers[picture], p.pictures[n] = n, picture
	return n
}

// forget lets go of the pictures, their sheet and their palettes.
func (p *dialoguePictures) forget() {
	if p.numbers != nil {
		*p = dialoguePictures{next: p.next}
	}
}

// Picture is the pixels of the picture an OpPicture of the last frames numbers.
func (s *Screens) Picture(fsys fs.FS, number int) (pixels []color.RGBA, w, h int, err error) {
	p := &s.pictures
	picture, known := p.pictures[number]
	if !known {
		return nil, 0, 0, fmt.Errorf("no picture %d", number)
	}
	if p.of != picture.fighter {
		data, err := fs.ReadFile(fsys, picture.fighter.SffPath)
		if err != nil {
			return nil, 0, 0, err
		}
		p.sheet, p.of = bytes.NewReader(data), picture.fighter
	}
	if picture.remap.On {
		return picture.fighter.ResolveSpriteRemapped(p.sheet, picture.group, picture.image, picture.remap)
	}
	return picture.fighter.ResolveSprite(p.sheet, picture.group, picture.image)
}

// ShowsDialogue reports a character dialogue drawn over the match f shows.
func ShowsDialogue(f *game.Flow) bool {
	return f.Screen == game.ScreenMatch && f.Match != nil && f.Match.Dialogue() != nil
}

// dialogue draws the character dialogue over the match.
func (s *Screens) dialogue(dst *DrawList, l *Layout, f *game.Flow, v View) {
	d := f.Match.Dialogue()
	state := view.DialogueState{Started: d.Started, ElapsedMs: d.Ticks * 1000 / game.TickRateHz}
	if d.Side >= 0 {
		state.Side = sideOf(d.Side)
	}
	for i := range d.Sides {
		side := &d.Sides[i]
		text, typed := shownLine(side.Text, side.Typed)
		state.Lines[i] = view.DialogueLine{Name: side.Name, Text: text, Typed: typed, Face: s.face(f, side)}
	}
	l.Dialogue(dst, v, state)
}

// face is the portrait a side shows, placed from its still one as their axes and offsets say.
// shortcut: a frame's flip, scale and angle are not followed; upgrade when a portrait is written with one.
func (s *Screens) face(f *game.Flow, side *game.DialogueSide) view.DialogueFace {
	base, ok := baseBox(f.Match, side.Still)
	if !ok {
		base, ok = baseBox(f.Match, side.Face)
	}
	if !ok {
		return view.DialogueFace{}
	}
	frame, ok := f.Match.FaceFrame(side.Face, side.FaceTicks)
	if !ok {
		return view.DialogueFace{}
	}
	shown, ok := faceBox(f.Match, side.Face, frame)
	if !ok {
		return view.DialogueFace{}
	}
	fighter := f.Match.Fighter(side.Face.Slot)
	remap := s.pictures.palettes.SpriteRemap(f.Match, side.Face.Slot, fighter, f.FS, shown.frame.Group, shown.frame.Image)
	return view.DialogueFace{
		Shown:   true,
		Picture: s.pictures.number(facePicture{fighter, shown.frame.Group, shown.frame.Image, remap}),
		X:       shown.x - base.x, Y: shown.y - base.y, W: shown.w, H: shown.h, BaseW: base.w, BaseH: base.h,
	}
}

// placedFace is a frame of a portrait and its box from the portrait's axis, at 320 pixels a screen.
type placedFace struct {
	frame      air.Frame
	x, y, w, h float32
}

// baseBox is the box a portrait gives its side: that of its first picture.
func baseBox(m *game.Match, face game.DialogueFace) (placedFace, bool) {
	frame, ok := m.FirstFaceFrame(face)
	if !ok {
		return placedFace{}, false
	}
	return faceBox(m, face, frame)
}

func faceBox(m *game.Match, face game.DialogueFace, frame air.Frame) (placedFace, bool) {
	sprite, ok := m.FaceSprite(face, frame)
	if !ok {
		return placedFace{}, false
	}
	ratio := float32(m.Fighter(face.Slot).Program.Scl())
	return placedFace{
		frame: frame,
		x:     float32(frame.X-sprite.AxisX) * ratio, y: float32(frame.Y-sprite.AxisY) * ratio,
		w: float32(sprite.Width) * ratio, h: float32(sprite.Height) * ratio,
	}, true
}

// newLineMark is a new line as a character writes it in a text: it is typed as the two characters it is.
const newLineMark = `\n`

// shownLine is a line of a dialogue with its new lines made, and how many of its characters show.
func shownLine(line string, typed int) (string, int) {
	if !strings.Contains(line, newLineMark) {
		return line, typed
	}
	shown := 0
	for at := 0; at < len(line) && typed > 0; shown++ {
		if strings.HasPrefix(line[at:], newLineMark) {
			at += len(newLineMark)
			typed -= len(newLineMark)
			continue
		}
		_, size := utf8.DecodeRuneInString(line[at:])
		at += size
		typed--
	}
	return strings.ReplaceAll(line, newLineMark, "\n"), shown
}
