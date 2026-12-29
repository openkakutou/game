package game

import (
	"errors"
	"fmt"
	"os"
	"slices"
	"testing"

	"github.com/openkakutou/engine/v2/match"
	"github.com/openkakutou/game/native/internal/mode"
	"github.com/openkakutou/stage"
)

// bonusChars are the installed characters of the bonus tests: three normal
// ones, then two listed by the bonus mode.
var bonusChars = []Entry{{Name: "a", DefPath: "a"}, {Name: "b", DefPath: "b"}, {Name: "c", DefPath: "c"}, {Name: "bonus1", DefPath: "bonus1"}, {Name: "bonus2", DefPath: "bonus2"}}

// bonusSrc is a bonus mode listing names (a JSON list body).
func bonusSrc(names string) string {
	return fmt.Sprintf(`{"formatVersion": 1, "id": "bonusgames", "name": "Bonus Games",
	"flow": [%s],
	"rules": {"sides": [{"control": "human", "characters": 1}, {"control": "cpu", "characters": 1}],
	"bonus": true, "roster": {"characters": {"opponents": {"include": [%s]}}},
	"rounds": 1, "timeLimitSeconds": 0, "opponents": {"kind": "chosen"}, "onWin": "gameOver", "onLose": "gameOver"}}`,
		steps(stepSelectP1, stepVS, stepMatch), names)
}

// bonusFlow is a flow over bonusChars with the Arcade-like mode (no roster
// rule) first and the bonus mode second; loaded records the .def names the
// loader is asked for. Stage draws answer 1.
func bonusFlow(t *testing.T, names string) (*Flow, *[]string) {
	t.Helper()
	bonus, err := mode.Parse("bonusgames.jsonc", []byte(bonusSrc(names)))
	if err != nil {
		t.Fatal(err)
	}
	normal := parseArcade(t, "")
	var loaded []string
	l := Loader{
		Fighter: func(def string) (*Fighter, error) {
			loaded = append(loaded, def)
			return LoadFighter(os.DirFS(content), "chars/fighter/fighter.def")
		},
		Stage: func(def string) (*stage.Stage, error) { return closeStage(), nil },
	}
	f := NewFlow(nil, slices.Clone(bonusChars), slices.Clone(arcadeStages), l, []mode.Mode{normal, bonus})
	f.Rand = func(int) int { return 1 }
	return f, &loaded
}

// toBonusMenu opens the main menu and enters the bonus mode, listed second.
func toBonusMenu(t *testing.T, f *Flow) {
	t.Helper()
	f.Navigate(NavConfirm) // title -> main menu
	f.Navigate(NavDown)
	f.Navigate(NavConfirm)
	if f.Screen != ScreenBonus {
		t.Fatalf("screen = %v, want the bonus menu", f.Screen)
	}
}

func TestBonus_ModeListingNoInstalledCharacter_IsHiddenFromTheMainMenu(t *testing.T) {
	f, _ := bonusFlow(t, `"nobody"`)
	if got, want := f.MainMenuItems(), []string{"Arcade", "Replays", "Options", "Quit"}; !slices.Equal(got, want) {
		t.Errorf("MainMenuItems = %v, want %v", got, want)
	}
}

func TestBonus_ModeListingAnInstalledCharacter_IsInTheMainMenu(t *testing.T) {
	f, _ := bonusFlow(t, `"BONUS2"`)
	if got, want := f.MainMenuItems(), []string{"Arcade", "Bonus Games", "Replays", "Options", "Quit"}; !slices.Equal(got, want) {
		t.Errorf("MainMenuItems = %v, want %v", got, want)
	}
}

func TestBonus_ListedCharacters_AreOnNoModesSelectRosterNorOpponentPool(t *testing.T) {
	f, _ := bonusFlow(t, `"bonus1", "bonus2"`)
	f.Navigate(NavConfirm)
	f.Navigate(NavConfirm) // Arcade, which has no roster rule
	if got, want := f.VisibleChars(), []int{0, 1, 2}; !slices.Equal(got, want) {
		t.Errorf("Arcade VisibleChars = %v, want %v", got, want)
	}
	if got, want := f.OpponentPool(), []int{0, 1, 2}; !slices.Equal(got, want) {
		t.Errorf("Arcade OpponentPool = %v, want %v", got, want)
	}
}

func TestBonus_BonusMode_SelectsFromTheNormalRosterAndFightsTheListedOnes(t *testing.T) {
	f, _ := bonusFlow(t, `"bonus1", "bonus2"`)
	toBonusMenu(t, f)
	if got, want := f.VisibleChars(), []int{0, 1, 2}; !slices.Equal(got, want) {
		t.Errorf("VisibleChars = %v, want %v", got, want)
	}
	if got, want := f.OpponentPool(), []int{3, 4}; !slices.Equal(got, want) {
		t.Errorf("OpponentPool = %v, want %v", got, want)
	}
}

func TestBonus_Menu_ListsEachBonusCharacterThenBackAndBackReturnsToTheMainMenu(t *testing.T) {
	f, _ := bonusFlow(t, `"bonus1", "bonus2"`)
	toBonusMenu(t, f)
	if got, want := f.BonusItems(), []string{"bonus1", "bonus2", "Back"}; !slices.Equal(got, want) {
		t.Fatalf("BonusItems = %v, want %v", got, want)
	}
	f.Navigate(NavUp) // wraps to Back
	if f.BonusCursor != 2 {
		t.Fatalf("BonusCursor = %d, want 2 (Back)", f.BonusCursor)
	}
	f.Navigate(NavConfirm)
	if f.Screen != ScreenMainMenu || f.MenuCursor != 1 {
		t.Errorf("after Back: screen %v, menu cursor %d, want the main menu on Bonus Games", f.Screen, f.MenuCursor)
	}
}

func TestBonus_CancelOnTheMenu_ReturnsToTheMainMenu(t *testing.T) {
	f, _ := bonusFlow(t, `"bonus1", "bonus2"`)
	toBonusMenu(t, f)
	f.Navigate(NavCancel)
	if f.Screen != ScreenMainMenu {
		t.Errorf("screen = %v, want the main menu", f.Screen)
	}
}

func TestBonus_OneBonusCharacter_StillShowsTheMenu(t *testing.T) {
	// Ikemen GO's single-item shortcut skips the bonusgames menu
	// (main.lua:2824), so the menu shows with one character too.
	f, _ := bonusFlow(t, `"bonus2"`)
	toBonusMenu(t, f)
	if got, want := f.BonusItems(), []string{"bonus2", "Back"}; !slices.Equal(got, want) {
		t.Errorf("BonusItems = %v, want %v", got, want)
	}
}

func TestBonus_ChoosingACharacter_PlayerOnePicksThenFightsItUnderCPUControl(t *testing.T) {
	f, loaded := bonusFlow(t, `"bonus1", "bonus2"`)
	toBonusMenu(t, f)
	f.Navigate(NavDown)
	f.Navigate(NavConfirm) // bonus2
	if f.Screen != ScreenSelect || f.Picking != 0 {
		t.Fatalf("screen %v, picking %d, want player 1 on the select", f.Screen, f.Picking)
	}
	pick(f, 1) // b
	if f.Screen != ScreenVersus || f.Picks != [2]int{1, 4} {
		t.Fatalf("screen %v, picks %v, want the VS screen with picks [1 4]", f.Screen, f.Picks)
	}
	f.Navigate(NavConfirm)
	if f.Screen != ScreenMatch {
		t.Fatalf("screen = %v, want the match", f.Screen)
	}
	if want := []string{"b", "bonus2"}; !slices.Equal(*loaded, want) {
		t.Errorf("loaded %v, want %v", *loaded, want)
	}
	if cpu := f.Setup().CPU(); cpu != [2]bool{false, true} {
		t.Errorf("CPU = %v, want only player 2 under CPU control", cpu)
	}
	if f.StageNo != 1 {
		t.Errorf("StageNo = %d, want the drawn stage 1", f.StageNo)
	}
}

func TestBonus_AfterTheMatch_ReturnsToTheBonusMenuOnThatCharacter(t *testing.T) {
	for _, winner := range []match.Side{match.SideP1, match.SideP2} {
		t.Run(fmt.Sprint(winner), func(t *testing.T) {
			f, _ := bonusFlow(t, `"bonus1", "bonus2"`)
			toBonusMenu(t, f)
			f.Navigate(NavDown)
			f.Navigate(NavConfirm)
			pick(f, 0)
			f.Navigate(NavConfirm)
			finishMatch(t, f, winner)
			if f.Screen != ScreenBonus || f.BonusCursor != 1 {
				t.Errorf("screen %v, cursor %d, want the bonus menu on bonus2", f.Screen, f.BonusCursor)
			}
		})
	}
}

func TestBonus_CancellingTheSelect_ReturnsToTheBonusMenu(t *testing.T) {
	f, _ := bonusFlow(t, `"bonus1", "bonus2"`)
	toBonusMenu(t, f)
	f.Navigate(NavConfirm)
	f.Navigate(NavCancel)
	if f.Screen != ScreenBonus {
		t.Errorf("screen = %v, want the bonus menu", f.Screen)
	}
}

func TestBonus_FailingToLoadTheCharacter_ErrorReturnsToTheMainMenu(t *testing.T) {
	f, _ := bonusFlow(t, `"bonus1"`)
	f.Loader.Fighter = func(string) (*Fighter, error) { return nil, errors.New("broken") }
	toBonusMenu(t, f)
	f.Navigate(NavConfirm)
	pick(f, 0)
	f.Navigate(NavConfirm)
	if f.Screen != ScreenError {
		t.Fatalf("screen = %v, want the error screen", f.Screen)
	}
	f.Navigate(NavConfirm)
	if f.Screen != ScreenMainMenu {
		t.Errorf("screen = %v, want the main menu", f.Screen)
	}
}

// The title always leads to the main menu, even after the player visited
// Bonus Games and backed out to the title.
func TestBonus_TheTitleAfterBonusGames_LeadsToTheMainMenu(t *testing.T) {
	f, _ := bonusFlow(t, `"bonus1"`)
	toBonusMenu(t, f)
	f.Navigate(NavCancel) // bonus menu -> main menu
	f.Navigate(NavCancel) // main menu -> title
	if f.Screen != ScreenTitle {
		t.Fatalf("screen = %v, want the title", f.Screen)
	}
	f.Navigate(NavConfirm)
	if f.Screen != ScreenMainMenu {
		t.Errorf("screen = %v, want the main menu", f.Screen)
	}
}

// Each bonus game counts its wins from none: v1.0.0 clears them when a menu item is chosen (main.f_default,
// external/script/main.lua:1968-1969).
func TestBonus_TheWinsOfAGameDoNotGoOnToTheNext(t *testing.T) {
	f, _ := bonusFlow(t, `"bonus1", "bonus2"`)
	toBonusMenu(t, f)
	f.run.WinCounts = [2]int{1, 0} // the game before this one, won
	f.Navigate(NavConfirm)
	if f.run != (RunSoFar{}) {
		t.Errorf("the game starts from %+v, want nothing", f.run)
	}
}
