package lifebarhud

import (
	"math"

	"github.com/openkakutou/engine/v2/match"
	"github.com/openkakutou/game/native/internal/game"
	"github.com/openkakutou/lifebar"
	"github.com/openkakutou/lifebar/view"
)

// Darkener gives a lifebar's draw list the colours of the match, for both painters: an AllPalFX, then the darkening of a
// SuperPause. It keeps its buffers from a frame to
// the next.
type Darkener struct {
	ops []view.Op
	// places is where each op of the list went in ops, and the end of them.
	places []int
}

// Apply puts the AllPalFX of f's match over everything l draws (getSynFx, v1.0.0, image.go:95-121), then multiplies the
// colours of what l draws by the light its SuperPause leaves, with palette effects the painters know. The round's calls and fades keep theirs, as does the portrait of the one who asked for the SuperPause
// when the lifebar says so (face.darkenshare) (v1.0.0, fightscreen.go:1890-1908, 3904-3906, 4162; font.go:673).
// A TrueType text keeps its colours as well (DrawTtf, font.go:722-757).
// shortcut: the text of a lifebar without a font is neither, its painters take no palette effect; the web's grey pass
// of a "subadd" element is darkened too, its tint carrying the light.
func (d *Darkener) Apply(l *view.List, f *game.Flow) {
	keepsColours := func(op *view.Op) bool {
		return op.Kind == view.OpGlyph && f.Lifebar.Resources.Fonts[op.Font].TrueTypePath != ""
	}
	if all := f.Match.FillTint(); all.On {
		d.recolour(l, over(all), false, keepsColours)
		recolourFills(l, all)
	}
	light := float32(f.Match.Brightness())
	if light == 1 {
		return
	}
	d.recolour(l, times(light), true, func(op *view.Op) bool {
		if op.Kind == view.OpFace {
			return sharesDarkening(f, op.Face)
		}
		return keepsColours(op)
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

// recolour rewrites l's ops: every sprite, glyph and portrait is drawn with what change makes of its palette effect, or
// of the one that changes nothing when it has none. The round's calls and fades keep theirs with roundKeeps, as does
// what keeps says of.
func (d *Darkener) recolour(l *view.List, change func(lifebar.Tint) lifebar.Tint, roundKeeps bool, keeps func(op *view.Op) bool) {
	lit := len(l.Tints)
	for _, t := range l.Tints[:lit] {
		l.Tints = append(l.Tints, change(t))
	}
	plain := len(l.Tints)
	l.Tints = append(l.Tints, change(lifebar.Tint{Mul: [3]float32{1, 1, 1}}))
	d.ops, d.places = d.ops[:0], d.places[:0]
	tinted, tint, owner := false, 0, 0
	for i, op := range l.Ops {
		d.places = append(d.places, len(d.ops))
		for owner < len(l.Owners) && l.Owners[owner].To <= i {
			owner++
		}
		kept := roundKeeps && owner < len(l.Owners) && l.Owners[owner].Section == view.SectionRound
		switch op.Kind {
		case view.OpTint:
			tinted, tint = true, op.Effect
			if !kept {
				op.Effect += lit
			}
		case view.OpNoTint:
			tinted = false
		}
		if tinted && !kept && keeps(&op) {
			d.ops = append(d.ops, view.Op{Kind: view.OpTint, Effect: tint}, op, view.Op{Kind: view.OpTint, Effect: tint + lit})
			continue
		}
		if kept || tinted || !takesTint(op.Kind) || keeps(&op) {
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

// recolourFills puts all on the flat colours of l, the round's fades (Fade.drawRect, v1.0.0, rect.go:126-131).
func recolourFills(l *view.List, all game.Tint) {
	for i := range l.Ops {
		op := &l.Ops[i]
		if op.Kind != view.OpFill {
			continue
		}
		var colour [4]float32
		for j, c := range op.Color {
			colour[j] = float32(c) / 255
		}
		colour = all.Fill(colour)
		for j := range op.Color {
			op.Color[j] = int(math.Round(float64(colour[j] * 255)))
		}
	}
}

// times multiplies an effect's multiplication by light.
func times(light float32) func(lifebar.Tint) lifebar.Tint {
	return func(t lifebar.Tint) lifebar.Tint {
		for i := range t.Mul {
			t.Mul[i] *= light
		}
		return t
	}
}

// over puts all on top of an effect.
func over(all game.Tint) func(lifebar.Tint) lifebar.Tint {
	return func(t lifebar.Tint) lifebar.Tint {
		own := game.Tint{On: true, Mul: t.Mul, Add: t.Add, Gray: t.Gray, Hue: t.Hue, Invert: t.Invert}
		stacked := own.Stacked(all)
		return lifebar.Tint{Mul: stacked.Mul, Add: stacked.Add, Gray: stacked.Gray, Hue: stacked.Hue, Invert: stacked.Invert}
	}
}
