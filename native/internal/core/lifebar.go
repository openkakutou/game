package core

import (
	"fmt"
	"io/fs"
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
		s.faces = faceBoxes(f)
	}
	s.lifebar.view.SetPixels(s.view.W, s.view.H)
	lifebarhud.Fill(&s.lbState, f, &s.faces)
	s.lifebar.view.Draw(&s.lbList, &s.lbState, f.Match.Ticks())
	s.dark.Apply(&s.lbList, f)
	s.shown = f.Lifebar
}

func (s *flowSession) shiftLifebar(dy float32) {
	for i := range s.lbList.Ops {
		s.lbList.Ops[i].Y += dy
	}
}

// faceBoxes is the size and axis of each lifebar portrait; a fighter without
// the sprite has a zero Face.
func faceBoxes(f *game.Flow) view.Faces {
	var out view.Faces
	for i := range out {
		face, err := lifebarhud.LoadFace(f, i, game.Remap{})
		if err == nil {
			out[i] = face.Face
		}
	}
	return out
}

// LifebarFace is the straight-alpha RGBA pixels of lifebar portrait number
// portrait (view.Portrait) of the match shown: the sprite the
// lifebar's face.spr or teammate.face.spr names, in the fighter's palette.
func (c *Core) LifebarFace(portrait int) SpritePixels {
	s := c.flow
	if s == nil {
		return SpritePixels{Err: "no flow started"}
	}
	face, err := lifebarhud.LoadFace(s.flow, portrait, s.palettes.FaceRemap(s.flow, portrait))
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

// faceKey is 0 for no remap, else 1 + group * 65536 + item, so that a remap to
// the palette 0,0 is not taken for none.
func faceKey(remap game.Remap) int {
	if !remap.On {
		return 0
	}
	return 1 + remap.Group*65536 + remap.Item
}

// appendFaceKeys writes `,"faces":[0,65538,...]`: for each portrait 0, or the
// palette (1 + group * 65536 + item) its fighter's last remap draws it with, so the
// page draws a portrait again when its key changes (lifebarFace gives the pixels).
func (s *flowSession) appendFaceKeys(b []byte) []byte {
	b = append(b, `,"faces":[`...)
	for portrait := range view.Portraits {
		if portrait > 0 {
			b = append(b, ',')
		}
		key := 0
		if s.shown == s.lifebar.hud && s.flow.Match != nil {
			key = faceKey(s.palettes.FaceRemap(s.flow, portrait))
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
