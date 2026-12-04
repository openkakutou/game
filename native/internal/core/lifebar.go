package core

import (
	"bytes"
	"fmt"
	"image/color"
	"io/fs"

	"github.com/openkakutou/game/native/internal/game"
	"github.com/openkakutou/game/native/internal/lifebarview"
	"github.com/openkakutou/sff"
)

// Op codes of a frame's lifebar "ops" (see appendLifebar): each op is an
// array starting with its code. Positions and sizes are view pixels; flip is
// 0 or 1.
const (
	lbSprite = 0 // [0,group,image,x,y,w,h,flip]: a sprite of the lifebar's sheet
	lbFace   = 1 // [1,side,x,y,w,h,flip]: the portrait of fighter side (see LifebarFace)
	lbGlyph  = 2 // [2,font,bank,codepoint,x,y,w,h]: a glyph of a lifebar font (see LifebarGlyph)
	lbText   = 3 // [3,index,x,y]: "texts"[index] in the built-in font, its top left at x,y
	lbClip   = 4 // [4,x,y,w,h]: limits the next ops to this rectangle
	lbNoClip = 5 // [5]: lifts the clip
)

// sampleShift moves the appearance screen's sample lifebar below the page's
// menu, as the native painter does.
const sampleShift = lifebarview.ViewHeight / 2

// lifebarViewOf is a lifebar and the view that builds its draw lists.
type lifebarViewOf struct {
	hud  *game.HUDLifebar
	view *lifebarview.View
}

// follow points the view at hud, building it anew when hud changed, and
// reports whether it did.
func (l *lifebarViewOf) follow(hud *game.HUDLifebar, fsys fs.FS) bool {
	if l.hud == hud {
		return false
	}
	*l = lifebarViewOf{hud: hud, view: lifebarview.New(hud, fsys)}
	return true
}

// buildLifebar fills the lifebar's draw list for the frame in exactly the
// cases the native painter draws one: the appearance sample while the
// Lifebar row is highlighted, a match shown with a lifebar the flow does not
// hide. shown is nil when the frame has no lifebar.
func (s *flowSession) buildLifebar() {
	f := s.flow
	s.shown = nil
	if sample := f.PreviewLifebar(); sample != nil {
		s.sample.follow(sample, f.FS)
		s.sample.view.Sample(&s.lbList, s.screens.ElapsedMs()*game.TickRateHz/1000)
		s.shiftLifebar(sampleShift)
		s.shown = sample
		return
	}
	s.sample = lifebarViewOf{}
	if f.Screen != game.ScreenMatch || f.Match == nil || f.Lifebar == nil || f.HideLifebars {
		return
	}
	changed := s.lifebar.follow(f.Lifebar, f.FS)
	if changed || s.lbMatch != f.Match {
		s.lbMatch = f.Match
		s.lifebar.view.Reset()
		s.faces = faceBoxes(f)
	}
	s.lifebar.view.Match(&s.lbList, f, s.faces)
	s.shown = f.Lifebar
}

func (s *flowSession) shiftLifebar(dy float32) {
	for i := range s.lbList.Ops {
		s.lbList.Ops[i].Y += dy
	}
}

// faceBoxes is the size and axis of each fighter's lifebar portrait; a fighter
// without the sprite has a zero Face.
func faceBoxes(f *game.Flow) [2]lifebarview.Face {
	var out [2]lifebarview.Face
	for i := range out {
		_, w, h, axis, err := faceSprite(f, i)
		if err == nil {
			out[i] = lifebarview.Face{Size: [2]int{w, h}, Axis: axis}
		}
	}
	return out
}

// faceSprite decodes the sprite the lifebar's face.spr names in fighter
// side's sheet, in its palette, with its axis.
func faceSprite(f *game.Flow, side int) (pixels []color.RGBA, w, h int, axis [2]int, err error) {
	if f.Lifebar == nil {
		return nil, 0, 0, axis, fmt.Errorf("no lifebar")
	}
	if side < 0 || side >= len(f.Fighters) {
		return nil, 0, 0, axis, fmt.Errorf("no fighter %d", side)
	}
	ref := f.Lifebar.Face[side].FaceSprite
	if ref.Group < 0 {
		return nil, 0, 0, axis, fmt.Errorf("the lifebar names no face sprite")
	}
	fighter := f.Fighters[side]
	data, err := fs.ReadFile(f.FS, fighter.SffPath)
	if err != nil {
		return nil, 0, 0, axis, err
	}
	file := bytes.NewReader(data)
	pixels, w, h, err = sff.ResolveCharacterSpritePixels(file, ref.Group, ref.Image, fighter.Palette)
	if err != nil {
		return nil, 0, 0, axis, err
	}
	if w == 0 || h == 0 {
		return nil, 0, 0, axis, fmt.Errorf("face sprite %d,%d is empty", ref.Group, ref.Image)
	}
	return pixels, w, h, spriteAxis(file, ref.Group, ref.Image), nil
}

// spriteAxis is a sprite's axis in its sheet, 0,0 when it cannot be read.
func spriteAxis(file *bytes.Reader, group, image int) [2]int {
	groups, err := sff.Load(file)
	if err != nil {
		return [2]int{}
	}
	for _, g := range groups {
		for _, sp := range g.Sprites {
			if sp.Group == group && sp.Image == image {
				return [2]int{sp.AxisX, sp.AxisY}
			}
		}
	}
	return [2]int{}
}

// LifebarFace is the straight-alpha RGBA pixels of the lifebar portrait of
// fighter side (0 or 1) of the match shown: the sprite the lifebar's face.spr
// names, in the fighter's palette.
func (c *Core) LifebarFace(side int) SpritePixels {
	s := c.flow
	if s == nil {
		return SpritePixels{Err: "no flow started"}
	}
	pixels, w, h, _, err := faceSprite(s.flow, side)
	if err != nil {
		return SpritePixels{Err: err.Error()}
	}
	return SpritePixels{Pixels: rgbaBytes(pixels), Width: w, Height: h}
}

// LifebarGlyph is the straight-alpha RGBA pixels of the glyph of r in bank of
// font number font of the lifebar the last frame showed.
func (c *Core) LifebarGlyph(font, bank int, r rune) SpritePixels {
	s := c.flow
	if s == nil {
		return SpritePixels{Err: "no flow started"}
	}
	if s.shown == nil {
		return SpritePixels{Err: "no lifebar shown"}
	}
	f := s.shown.Fonts[font]
	if f == nil {
		return SpritePixels{Err: fmt.Sprintf("no lifebar font %d", font)}
	}
	g := f.Glyph(bank, r)
	if g == nil {
		return SpritePixels{Err: fmt.Sprintf("font %d has no glyph %q in bank %d", font, r, bank)}
	}
	return SpritePixels{Pixels: rgbaBytes(g.Pixels), Width: g.W, Height: g.H}
}

// appendLifebar writes the frame's "lifebar" value: null, or
//
//	{"sheet":"lifebars/default/fight.sff","calls":false,"ops":[[0,...],...],"texts":["Player 1",...]}
//
// sheet is the mounted sprite file ("" when the lifebar has none), calls says
// the lifebar draws its own round, fight and KO calls (so no banner is
// needed), ops are in paint order (see the lb op codes), texts are the strings
// the lbText ops index.
func (s *flowSession) appendLifebar(b []byte) []byte {
	if s.shown == nil {
		return append(b, "null"...)
	}
	b = append(b, `{"sheet":`...)
	b = appendString(b, s.shown.Sprites)
	b = appendBool(b, "calls", game.HasCalls(s.shown.Lifebar))
	b = append(b, `,"ops":[`...)
	for i := range s.lbList.Ops {
		if i > 0 {
			b = append(b, ',')
		}
		b = appendLifebarOp(b, &s.lbList.Ops[i])
	}
	b = append(b, `],"texts":[`...)
	for i, text := range s.lbList.Texts {
		if i > 0 {
			b = append(b, ',')
		}
		b = appendString(b, text)
	}
	return append(b, `]}`...)
}

func appendLifebarOp(b []byte, op *lifebarview.Op) []byte {
	switch op.Kind {
	case lifebarview.OpSprite:
		b = append(b, "[0"...)
		b = appendCount(b, op.Group)
		b = appendCount(b, op.Image)
		b = appendBoxFlip(b, op)
	case lifebarview.OpFace:
		b = append(b, "[1"...)
		b = appendCount(b, op.Side)
		b = appendBoxFlip(b, op)
	case lifebarview.OpGlyph:
		b = append(b, "[2"...)
		b = appendCount(b, op.Font)
		b = appendCount(b, op.Bank)
		b = appendCount(b, int(op.Rune))
		b = appendNum(b, op.X)
		b = appendNum(b, op.Y)
		b = appendNum(b, op.W)
		b = appendNum(b, op.H)
	case lifebarview.OpText:
		b = append(b, "[3"...)
		b = appendCount(b, op.Text)
		b = appendNum(b, op.X)
		b = appendNum(b, op.Y)
	case lifebarview.OpClip:
		b = append(b, "[4"...)
		b = appendNum(b, op.X)
		b = appendNum(b, op.Y)
		b = appendNum(b, op.W)
		b = appendNum(b, op.H)
	case lifebarview.OpNoClip:
		b = append(b, "[5"...)
	}
	return append(b, ']')
}

// appendBoxFlip writes `,x,y,w,h,flip`.
func appendBoxFlip(b []byte, op *lifebarview.Op) []byte {
	b = appendNum(b, op.X)
	b = appendNum(b, op.Y)
	b = appendNum(b, op.W)
	b = appendNum(b, op.H)
	flip := 0
	if op.FlipX {
		flip = 1
	}
	return appendCount(b, flip)
}
