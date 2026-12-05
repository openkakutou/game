package core

import (
	"fmt"
	"io/fs"
	"strconv"

	"github.com/openkakutou/game/native/internal/game"
	"github.com/openkakutou/game/native/internal/lifebarview"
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
	if f.Screen != game.ScreenMatch || f.Match == nil || f.Lifebar == nil || f.BarsHidden() {
		return
	}
	changed := s.lifebar.follow(f.Lifebar, f.FS)
	if changed || s.lbMatch != f.Match {
		s.lbMatch = f.Match
		s.lifebar.view.Reset()
		s.faces = faceBoxes(f)
	}
	s.lifebar.view.Match(&s.lbList, f, &s.faces)
	s.shown = f.Lifebar
}

func (s *flowSession) shiftLifebar(dy float32) {
	for i := range s.lbList.Ops {
		s.lbList.Ops[i].Y += dy
	}
}

// faceBoxes is the size and axis of each lifebar portrait; a fighter without
// the sprite has a zero Face.
func faceBoxes(f *game.Flow) lifebarview.Faces {
	var out lifebarview.Faces
	for i := range out {
		face, err := lifebarview.LoadFace(f, i)
		if err == nil {
			out[i] = face.Face
		}
	}
	return out
}

// LifebarFace is the straight-alpha RGBA pixels of lifebar portrait number
// portrait (lifebarview.Portrait) of the match shown: the sprite the
// lifebar's face.spr or teammate.face.spr names, in the fighter's palette.
func (c *Core) LifebarFace(portrait int) SpritePixels {
	s := c.flow
	if s == nil {
		return SpritePixels{Err: "no flow started"}
	}
	face, err := lifebarview.LoadFace(s.flow, portrait)
	if err != nil {
		return SpritePixels{Err: err.Error()}
	}
	return SpritePixels{Pixels: rgbaBytes(face.Pixels), Width: face.Size[0], Height: face.Size[1]}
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
// needed), ops are in paint order (see appendLifebarOp), texts are the strings
// the text ops index.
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

// appendLifebarOp writes an op as an array starting with its code, the
// lifebarview.Kind value. Positions and sizes are view pixels, flip is 0 or 1:
//
//	[0,group,image,x,y,w,h,flip]  a sprite of the lifebar's sheet
//	[1,portrait,x,y,w,h,flip]     portrait number portrait (see LifebarFace)
//	[2,font,bank,codepoint,x,y,w,h]  a glyph of a lifebar font (see LifebarGlyph)
//	[3,index,x,y]                 "texts"[index] in the built-in font, its top left at x,y
//	[4,x,y,w,h]                   limits the next ops to this rectangle
//	[5]                           lifts the clip
func appendLifebarOp(b []byte, op *lifebarview.Op) []byte {
	b = append(b, '[')
	b = strconv.AppendInt(b, int64(op.Kind), 10)
	switch op.Kind {
	case lifebarview.OpSprite:
		b = appendCount(b, op.Group)
		b = appendCount(b, op.Image)
		b = appendBoxFlip(b, op)
	case lifebarview.OpFace:
		b = appendCount(b, op.Face)
		b = appendBoxFlip(b, op)
	case lifebarview.OpGlyph:
		b = appendCount(b, op.Font)
		b = appendCount(b, op.Bank)
		b = appendCount(b, int(op.Rune))
		b = appendNum(b, op.X)
		b = appendNum(b, op.Y)
		b = appendNum(b, op.W)
		b = appendNum(b, op.H)
	case lifebarview.OpText:
		b = appendCount(b, op.Text)
		b = appendNum(b, op.X)
		b = appendNum(b, op.Y)
	case lifebarview.OpClip:
		b = appendNum(b, op.X)
		b = appendNum(b, op.Y)
		b = appendNum(b, op.W)
		b = appendNum(b, op.H)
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
