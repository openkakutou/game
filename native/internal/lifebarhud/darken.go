package lifebarhud

import (
	"github.com/openkakutou/engine/v2/match"
	"github.com/openkakutou/game/native/internal/game"
	"github.com/openkakutou/lifebar"
	"github.com/openkakutou/lifebar/view"
)

// Darkener darkens a lifebar's draw list during a SuperPause, for both painters. It keeps its buffers from a frame to
// the next.
type Darkener struct {
	ops []view.Op
	// places is where each op of the list went in ops, and the end of them.
	places []int
}

// Apply multiplies the colours of what l draws by the light the SuperPause of f's match leaves, with palette effects the
// painters know. The round's calls and fades keep theirs, as does the portrait of the one who asked for the SuperPause
// when the lifebar says so (face.darkenshare) (v1.0.0, fightscreen.go:1890-1908, 3904-3906, 4162; font.go:673).
// A TrueType text keeps its colours as well (DrawTtf, font.go:722-757).
// shortcut: the text of a lifebar without a font is not darkened, its painters take no palette effect; the web's grey pass
// of a "subadd" element is darkened too, its tint carrying the light.
func (d *Darkener) Apply(l *view.List, f *game.Flow) {
	light := float32(f.Match.Brightness())
	if light == 1 {
		return
	}
	d.darken(l, light, func(op *view.Op) bool {
		switch op.Kind {
		case view.OpFace:
			return sharesDarkening(f, op.Face)
		case view.OpGlyph:
			return f.Lifebar.Resources.Fonts[op.Font].TrueTypePath != ""
		}
		return false
	})
}

// sharesDarkening reports that portrait, a fighter's own, is left out of the darkening its fighter is left out of.
func sharesDarkening(f *game.Flow, portrait int) bool {
	if portrait >= match.MaxPlayers || !f.Match.Present(portrait) {
		return false
	}
	face := faceOf(f, portrait)
	if face == nil || !face.FaceDarkenShare {
		return false
	}
	return f.Match.FighterContext(portrait).UndarkenedTime > 0
}

// darken rewrites l's ops: a sprite, a glyph or a portrait with no palette effect takes the light as one, and an effect is
// multiplied by it. What bright says of keeps its colours.
func (d *Darkener) darken(l *view.List, light float32, bright func(op *view.Op) bool) {
	lit := len(l.Tints)
	for _, t := range l.Tints[:lit] {
		l.Tints = append(l.Tints, times(t, light))
	}
	plain := len(l.Tints)
	l.Tints = append(l.Tints, times(lifebar.Tint{Mul: [3]float32{1, 1, 1}}, light))
	d.ops, d.places = d.ops[:0], d.places[:0]
	tinted, tint, owner := false, 0, 0
	for i, op := range l.Ops {
		d.places = append(d.places, len(d.ops))
		for owner < len(l.Owners) && l.Owners[owner].To <= i {
			owner++
		}
		keeps := owner < len(l.Owners) && l.Owners[owner].Section == view.SectionRound
		switch op.Kind {
		case view.OpTint:
			tinted, tint = true, op.Effect
			if !keeps {
				op.Effect += lit
			}
		case view.OpNoTint:
			tinted = false
		}
		if tinted && !keeps && bright(&op) {
			d.ops = append(d.ops, view.Op{Kind: view.OpTint, Effect: tint}, op, view.Op{Kind: view.OpTint, Effect: tint + lit})
			continue
		}
		if keeps || tinted || !takesTint(op.Kind) || bright(&op) {
			d.ops = append(d.ops, op)
			continue
		}
		d.ops = append(d.ops, view.Op{Kind: view.OpTint, Effect: plain}, op, view.Op{Kind: view.OpNoTint})
	}
	d.places = append(d.places, len(d.ops))
	for i := range l.Layers {
		span := &l.Layers[i]
		span.From, span.To = d.places[span.From], d.places[span.To]
	}
	for i := range l.Owners {
		span := &l.Owners[i]
		span.From, span.To = d.places[span.From], d.places[span.To]
	}
	l.Ops, d.ops = d.ops, l.Ops
}

// takesTint reports an op the painters draw with the palette effect in force.
func takesTint(kind view.Kind) bool {
	return kind == view.OpSprite || kind == view.OpShift || kind == view.OpGlyph || kind == view.OpFace
}

// times is t with its multiplication times light.
func times(t lifebar.Tint, light float32) lifebar.Tint {
	for i := range t.Mul {
		t.Mul[i] *= light
	}
	return t
}
