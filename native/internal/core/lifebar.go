package core

import (
	"fmt"
	"io/fs"
	"slices"
	"strconv"

	"github.com/openkakutou/game/native/internal/game"
	"github.com/openkakutou/game/native/internal/lifebarhud"
	"github.com/openkakutou/lifebar/view"
)

// sampleShift moves the appearance screen's sample lifebar below the page's
// menu, as the native painter does.
const sampleShift = view.Height / 2

// lifebarViewOf is a lifebar and the view that builds its draw lists.
type lifebarViewOf struct {
	hud  *game.HUDLifebar
	view *view.View
}

// follow points the view at hud, building it anew when hud changed, and
// reports whether it did.
func (l *lifebarViewOf) follow(hud *game.HUDLifebar, fsys fs.FS) bool {
	if l.hud == hud {
		return false
	}
	*l = lifebarViewOf{hud: hud, view: view.New(hud.Lifebar, hud.Resources, fsys)}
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
		s.faces.forget()
	}
	s.faces.follow(f)
	s.lifebar.view.SetPixels(s.view.W, s.view.H)
	lifebarhud.Fill(&s.lbState, f, &s.faces.boxes)
	s.lifebar.view.Draw(&s.lbList, &s.lbState, f.Match.Ticks())
	s.dark.Apply(&s.lbList, f)
	s.shown = f.Lifebar
}

func (s *flowSession) shiftLifebar(dy float32) {
	for i := range s.lbList.Ops {
		s.lbList.Ops[i].Y += dy
	}
}

// faces are the portraits of the match shown: what each shows, its number for
// the page, and its size and axis (a zero Face without the sprite).
type faces struct {
	palettes lifebarhud.PaletteCache
	keys     [view.Portraits]int
	boxes    view.Faces
	// seen are the looks met in the match, whose place plus one is the key: 0 is no sprite named.
	seen []seenFace
}

type seenFace struct {
	portrait int
	look     lifebarhud.FaceLook
	box      view.Face
}

// forget drops what belongs to a match that is over.
func (p *faces) forget() { p.seen = p.seen[:0] }

// follow notes what each portrait of f's match shows now, each look decoded once.
func (p *faces) follow(f *game.Flow) {
	for portrait := range p.keys {
		look := p.palettes.FaceLook(f, portrait)
		if look.Sprite.Group < 0 {
			p.keys[portrait], p.boxes[portrait] = 0, view.Face{}
			continue
		}
		at := slices.IndexFunc(p.seen, func(s seenFace) bool { return s.portrait == portrait && s.look == look })
		if at < 0 {
			at = len(p.seen)
			p.seen = append(p.seen, seenFace{portrait: portrait, look: look})
			face, err := lifebarhud.LoadFace(f, portrait, look)
			if err == nil {
				p.seen[at].box = face.Face
			}
		}
		p.keys[portrait], p.boxes[portrait] = at+1, p.seen[at].box
	}
}

// LifebarFace is the straight-alpha RGBA pixels of lifebar portrait number
// portrait (view.Portrait) of the match shown, as it is now.
func (c *Core) LifebarFace(portrait int) SpritePixels {
	s := c.flow
	if s == nil {
		return SpritePixels{Err: "no flow started"}
	}
	face, err := lifebarhud.LoadFace(s.flow, portrait, s.faces.palettes.FaceLook(s.flow, portrait))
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
	shownView := s.sample.view
	if s.shown == s.lifebar.hud {
		shownView = s.lifebar.view
	}
	if shownView == nil {
		return SpritePixels{Err: "no lifebar shown"}
	}
	pixels, w, h, ok := shownView.GlyphPixels(font, bank, r)
	if !ok {
		return SpritePixels{Err: fmt.Sprintf("font %d has no glyph %q in bank %d", font, r, bank)}
	}
	return SpritePixels{Pixels: rgbaBytes(pixels), Width: w, Height: h}
}

// appendFaceKeys writes `,"faces":[1,2,...]`: for each portrait the number of
// what it shows (a sprite in a palette), the same number for the same look all
// through a match, so the page draws a portrait again when its number changes
// (lifebarFace gives the pixels). 0 for a portrait the lifebar names no sprite
// for, and in a lifebar that is not a match's.
func (s *flowSession) appendFaceKeys(b []byte) []byte {
	b = append(b, `,"faces":[`...)
	for portrait := range view.Portraits {
		if portrait > 0 {
			b = append(b, ',')
		}
		key := 0
		if s.shown == s.lifebar.hud && s.flow.Match != nil {
			key = s.faces.keys[portrait]
		}
		b = strconv.AppendInt(b, int64(key), 10)
	}
	return append(b, ']')
}

// appendLifebar writes the frame's "lifebar" value: null, or
//
//	{"sheet":"lifebars/default/fight.sff","calls":false,"faces":[0,...],"ops":[[0,...],...],"texts":["Player 1",...]}
//
// sheet is the mounted sprite file ("" when the lifebar has none), calls says
// the lifebar draws its own round, fight and KO calls (so no banner is
// needed), ops and texts are the library's list (view.List.AppendJSON, which
// documents the ops).
func (s *flowSession) appendLifebar(b []byte) []byte {
	if s.shown == nil {
		return append(b, "null"...)
	}
	b = append(b, `{"sheet":`...)
	b = appendString(b, s.shown.Sprites)
	b = appendBool(b, "calls", s.shown.HasCalls())
	b = s.appendFaceKeys(b)
	b = append(b, ',')
	s.lbWire = s.lbList.AppendJSON(s.lbWire[:0])
	return append(b, s.lbWire[1:]...)
}
