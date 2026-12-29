package lifebarhud

import (
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/game/native/internal/game"
	"github.com/openkakutou/lifebar"
	"github.com/openkakutou/lifebar/view"
)

// textFontOfLifebar is the source of the fonts a Text takes from the lifebar.
const textFontOfLifebar = "f"

// fillTexts sets the texts the fighters show, over the lifebar on their layer (drawCharTexts, Ikemen GO v1.0.0,
// system.go:3796-3806).
// shortcut: they show with the lifebar only (not with -togglelifebars), a font of the character's or of the screenpack's
// is the built-in one, a text turned in depth (xangle, yangle, projection, focallength) is flat, and one placed for a
// screen wider than 4:3 is placed in 4:3; upgrade when a character writes one (every text of the collection takes a font
// of the lifebar).
func fillTexts(st *view.State, m *game.Match) {
	st.Printed = st.Printed[:0]
	hidden := m.HidesWithBars()
	m.EachText(func(t *evaluator.Text) {
		if hidden && t.HideWithBars {
			return
		}
		st.Printed = append(st.Printed, printed(t))
	})
}

func printed(t *evaluator.Text) view.Printed {
	p := view.Printed{
		Text: t.Text, Shown: view.AllLetters, Font: view.NoFont, Bank: t.Bank, Align: t.Align, Layer: t.LayerNo,
		X: t.Pos[0] + t.Moved[0], Y: t.Pos[1] + t.Moved[1], Scale: t.Scale, Spacing: t.Spacing,
		XShear: t.XShear, Angle: t.Angle, Color: t.Color, Tint: lifebar.Tint{Mul: [3]float32{1, 1, 1}},
	}
	for axis, over := range t.ScaleOver {
		// shortcut: the width of the lifebar's localcoord stands for the screenpack's too.
		p.OverLocalcoord[axis] = over != ""
	}
	if t.Delay > 0 {
		p.Shown = t.Shown()
	}
	if t.Font.Source == textFontOfLifebar {
		p.Font = t.Font.No
	}
	if t.Align == -1 {
		// The extra pixel of a text that ends at its place (font.go:1414-1418).
		p.X += t.Space()
	}
	tint := game.TintOf(t.PalFX)
	if tint.On {
		p.Tint = lifebar.Tint{Hue: tint.Hue, Invert: tint.Invert, Gray: tint.Gray, Add: tint.Add, Mul: tint.Mul}
	}
	return p
}
