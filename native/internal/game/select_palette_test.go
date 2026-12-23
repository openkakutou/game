package game

import (
	"fmt"
	"os"
	"slices"
	"testing"

	"github.com/openkakutou/game/native/internal/mode"
	"github.com/openkakutou/stage"
)

// kfmFlow is a flow in a mode whose select lists both sides and offers the team
// modes given (a JSON array, "" for Single only), over a roster of Kung Fu Man
// alone: both sides pick him, with his 12 palettes and his [Palette Keymap]
// (testdata/reference).
func kfmFlow(t *testing.T, teams string) *Flow {
	t.Helper()
	if teams != "" {
		teams = `, "teams": ` + teams
	}
	src := fmt.Sprintf(`{"formatVersion": 1, "id": "kfm", "name": "Kfm", "flow": [%s],
	"rules": {"sides": [{"control": "human", "characters": 1%s}, {"control": "human", "characters": 1%s}], "rounds": 1,
	"timeLimitSeconds": 0, "opponents": {"kind": "chosen"}, "onWin": "results", "onLose": "results"}}`,
		steps(stepSelect, stepStage, stepMatch), teams, teams)
	m, err := mode.Parse("kfm.jsonc", []byte(src))
	if err != nil {
		t.Fatal(err)
	}
	fsys := os.DirFS(reference)
	loader := Loader{
		Fighter: func(def string) (*Fighter, error) { return LoadFighter(fsys, def, "common") },
		Stage:   func(string) (*stage.Stage, error) { return closeStage(), nil },
	}
	chars := []Entry{{Name: "kfm", DefPath: "chars/kfm/kfm.def"}}
	stages := []Entry{{Name: "s0", DefPath: "s0"}}
	return inMode(t, NewFlow(fsys, chars, stages, loader, []mode.Mode{m}))
}

// palettesOf are the palettes the fighters of the running match wear, by side.
func palettesOf(f *Flow) [2][]int {
	var out [2][]int
	for side := range out {
		for member := 0; f.Match.Member(SlotOf(side, member)) != nil; member++ {
			out[side] = append(out[side], f.Match.Member(SlotOf(side, member)).PaletteNo)
		}
	}
	return out
}

// The button a player confirms a character with chooses its palette, as
// Ikemen GO's select screen does: Kung Fu Man's a is palette 4, and a second
// Kung Fu Man whose player also presses a takes the next one, 5 (seen in the
// real program, see TestPickPaletteByButton_FollowsTheKeymapAndTheNextFreePalette).
// The palettes go into the replay's head, so a replay plays them again.
func TestFlow_TheButtonConfirmingACharacterChoosesItsPalette(t *testing.T) {
	f := kfmFlow(t, "")

	f.PressPaletteButton("a", 0)
	f.PressPaletteButton("a", 1)
	f.Navigate(NavConfirm) // the stage

	if f.Match == nil {
		t.Fatalf("no match: screen %v, %q", f.Screen, f.Message)
	}
	if got, want := palettesOf(f), [2][]int{{4}, {5}}; !slices.Equal(got[0], want[0]) || !slices.Equal(got[1], want[1]) {
		t.Errorf("palettes = %v, want %v", got, want)
	}
	if got := [2][]int{f.rec.head.Sides[0].Palettes, f.rec.head.Sides[1].Palettes}; !slices.Equal(got[0], []int{4}) || !slices.Equal(got[1], []int{5}) {
		t.Errorf("the replay records %v, want 4 and 5", got)
	}
}

// A confirmation without an attack button (Enter, a pad's A, a tap) asks for
// no palette: the fighters take the first free ones of the character's
// pal.defaults, 1 then 2 (decision 056).
func TestFlow_AConfirmationWithoutAButtonTakesTheDefaultPalettes(t *testing.T) {
	f := kfmFlow(t, "")

	f.Navigate(NavConfirm)
	f.Navigate(NavConfirm)
	f.Navigate(NavConfirm)

	if f.Match == nil {
		t.Fatalf("no match: screen %v, %q", f.Screen, f.Message)
	}
	if got := palettesOf(f); !slices.Equal(got[0], []int{1}) || !slices.Equal(got[1], []int{2}) {
		t.Errorf("palettes = %v, want 1 and 2", got)
	}
}

// The members of a team wear distinct palettes too, in the order they are
// picked, both sides counted: four presses of a give 4, 5, 6 and 1, as in the
// real program.
func TestFlow_TheMembersOfTwoTeamsPickedWithOneButtonWearDifferentPalettes(t *testing.T) {
	f := kfmFlow(t, `["simul"]`)
	f.Navigate(NavConfirm) // player 1's team: simul of 2
	for range 2 {
		f.PressPaletteButton("a", 0)
	}
	f.Navigate(NavConfirm) // player 2's team
	for range 2 {
		f.PressPaletteButton("a", 1)
	}
	f.Navigate(NavConfirm) // the stage

	if f.Match == nil {
		t.Fatalf("no match: screen %v, %q", f.Screen, f.Message)
	}
	if got := palettesOf(f); !slices.Equal(got[0], []int{4, 5}) || !slices.Equal(got[1], []int{6, 1}) {
		t.Errorf("palettes = %v, want [4 5] and [6 1]", got)
	}
}

// A button pressed outside the character select, or one that is not an attack
// button, does nothing there.
func TestFlow_AButtonOutsideTheCharacterSelectChoosesNothing(t *testing.T) {
	f := newTitleFlow(t)
	f.PressPaletteButton("a", 0)
	if f.Screen != ScreenTitle {
		t.Errorf("screen = %v after a button on the title, want the title", f.Screen)
	}

	f = kfmFlow(t, "")
	f.PressPaletteButton("s", 0)
	f.PressPaletteButton("q", 0)
	if f.Screen != ScreenSelect || f.Picks != [2]int{} {
		t.Errorf("screen = %v, picks %v after start and an unknown button, want the select untouched", f.Screen, f.Picks)
	}
}
