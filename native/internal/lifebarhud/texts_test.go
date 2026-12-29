package lifebarhud

import (
	"testing"

	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/lifebar/view"
)

func TestPrinted_IsTheTextWhereItHasMoved(t *testing.T) {
	text := evaluator.NewText(0.25)
	text.Text, text.Font, text.Align, text.LayerNo = "7", evaluator.TextFont{Source: "f", No: 3}, -1, 2
	text.Pos, text.Moved = [2]float64{300, 20}, [2]float64{0, -4}
	got := printed(&text)
	// One pixel of its own space farther, as it ends at its place (font.go:1414-1418).
	if got.X != 300.25 || got.Y != 16 || got.Font != 3 || got.Layer != 2 || got.Shown != view.AllLetters || !got.Tint.Neutral() {
		t.Errorf("printed %+v", got)
	}
}

func TestPrinted_ShowsTheLettersOfItsDelay(t *testing.T) {
	text := evaluator.NewText(1)
	text.Text, text.Delay, text.RemoveTime = "abc", 2, -1
	shown := evaluator.StepTexts([]evaluator.Text{text})
	if got := printed(&shown[0]).Shown; got != 1 {
		t.Errorf("%d letters in the first tick, want 1", got)
	}
}

func TestPrinted_TakesTheBuiltInFontForOneThatIsNotTheLifebars(t *testing.T) {
	for _, font := range []evaluator.TextFont{{No: -1}, {No: 2}, {Source: "m", No: 2}} {
		text := evaluator.NewText(1)
		text.Font = font
		if got := printed(&text).Font; got != view.NoFont {
			t.Errorf("font %v gives %d, want none", font, got)
		}
	}
}

// A ModifyText may give a font of the lifebar to a text scaled for one of the screenpack's.
func TestPrinted_DividesTheScaleOfAFontOfTheScreenpackToo(t *testing.T) {
	text := evaluator.NewText(1)
	text.Font = evaluator.TextFont{Source: "m", No: 1}
	text.SetRatio(320, 320)
	text.SetScale(0, 1)
	text.Font = evaluator.TextFont{Source: "f", No: 1}
	if got := printed(&text).OverLocalcoord; got != [2]bool{true, false} {
		t.Errorf("divided %v, want across only", got)
	}
}
