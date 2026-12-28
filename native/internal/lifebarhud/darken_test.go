package lifebarhud

import (
	"reflect"
	"testing"

	"github.com/openkakutou/lifebar"
	"github.com/openkakutou/lifebar/view"
)

// Each sprite, glyph and portrait is drawn at the light left, through the palette effect it has or one of its own; the
// round's calls and a portrait left out keep their colours, and the runs of the list still hold the same ops.
func TestDarken_MultipliesWhatIsDrawnAndKeepsTheCallsAndTheAskersPortrait(t *testing.T) {
	red := lifebar.Tint{Mul: [3]float32{1, 0.5, 0.5}}
	l := &view.List{
		Tints: []lifebar.Tint{red},
		Ops: []view.Op{
			{Kind: view.OpSprite, Group: 1},
			{Kind: view.OpTint}, {Kind: view.OpGlyph, Group: 2}, {Kind: view.OpGlyph, Group: 5, Font: 7}, {Kind: view.OpGlyph, Group: 2}, {Kind: view.OpNoTint},
			{Kind: view.OpFace, Face: 0}, {Kind: view.OpFace, Face: 1},
			{Kind: view.OpTint}, {Kind: view.OpSprite, Group: 3}, {Kind: view.OpNoTint}, {Kind: view.OpSprite, Group: 4},
			{Kind: view.OpFill, Color: [3]int{9, 9, 9}},
		},
		Layers: []view.LayerSpan{{Layer: 0, From: 0, To: 6}, {Layer: 1, From: 6, To: 13}},
		Owners: []view.OwnerSpan{{Section: view.SectionLife, From: 0, To: 6}, {Section: view.SectionFace, From: 6, To: 8}, {Section: view.SectionRound, From: 8, To: 13}},
	}
	var d Darkener
	d.darken(l, 0.5, func(op *view.Op) bool {
		return op.Kind == view.OpFace && op.Face == 0 || op.Kind == view.OpGlyph && op.Font == 7
	})

	type drawn struct {
		kind       view.Kind
		group      int
		mul        [3]float32
		layer      int
		section    view.Section
		face, fill int
	}
	var got []drawn
	mul := [3]float32{1, 1, 1}
	for i, op := range l.Ops {
		switch op.Kind {
		case view.OpTint:
			mul = l.Tints[op.Effect].Mul
			continue
		case view.OpNoTint:
			mul = [3]float32{1, 1, 1}
			continue
		}
		at := drawn{kind: op.Kind, group: op.Group, mul: mul, layer: -9, face: op.Face, fill: op.Color[0]}
		for _, span := range l.Layers {
			if span.From <= i && i < span.To {
				at.layer = span.Layer
			}
		}
		for _, span := range l.Owners {
			if span.From <= i && i < span.To {
				at.section = span.Section
			}
		}
		got = append(got, at)
	}
	half, white := [3]float32{0.5, 0.5, 0.5}, [3]float32{1, 1, 1}
	want := []drawn{
		{view.OpSprite, 1, half, 0, view.SectionLife, 0, 0},
		{view.OpGlyph, 2, [3]float32{0.5, 0.25, 0.25}, 0, view.SectionLife, 0, 0},
		{view.OpGlyph, 5, red.Mul, 0, view.SectionLife, 0, 0},
		{view.OpGlyph, 2, [3]float32{0.5, 0.25, 0.25}, 0, view.SectionLife, 0, 0},
		{view.OpFace, 0, white, 1, view.SectionFace, 0, 0},
		{view.OpFace, 0, half, 1, view.SectionFace, 1, 0},
		{view.OpSprite, 3, red.Mul, 1, view.SectionRound, 0, 0},
		{view.OpSprite, 4, white, 1, view.SectionRound, 0, 0},
		{view.OpFill, 0, white, 1, view.SectionRound, 0, 9},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("drawn\n%+v\nwant\n%+v", got, want)
	}
	if last := l.Layers[1].To; last != len(l.Ops) {
		t.Errorf("the last layer ends at %d, want the end, %d", last, len(l.Ops))
	}
}

// face.darkenshare keeps the portrait of the one that asked for the SuperPause bright, and only that one.
func TestSharesDarkening_NeedsTheLifebarsWordAndTheOneThatAsked(t *testing.T) {
	f := actionMatch(t)
	m := f.Match
	m.FighterContext(0).UndarkenedTime = 3
	if sharesDarkening(f, 0) {
		t.Error("bright without face.darkenshare")
	}
	for side := range f.Lifebar.Face {
		f.Lifebar.Face[side].FaceDarkenShare = true
	}
	if !sharesDarkening(f, 0) || sharesDarkening(f, 1) || sharesDarkening(f, 8) {
		t.Errorf("bright: the asker %v, the other %v, a teammate portrait %v, want only the first", sharesDarkening(f, 0), sharesDarkening(f, 1), sharesDarkening(f, 8))
	}
}
