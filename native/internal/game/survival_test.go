package game

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/engine/v2/match"
)

// survivalSrc is a Survival-like mode: endless opponents from the roster
// rule ("" for none), one round, life carried when persist is set.
func survivalSrc(roster string, persist bool) string {
	if roster != "" {
		roster = `"roster": ` + roster + `,`
	}
	return fmt.Sprintf(`{"formatVersion": 1, "id": "survival", "name": "Survival",
	"flow": [%s, %s, %s, %s, {"screen": "results"}],
	"rules": {"sides": [{"control": "human", "characters": 1}, {"control": "cpu", "characters": 1}],
	%s "rounds": 1, "timeLimitSeconds": 0, "opponents": {"kind": "endless"},
	"onWin": "nextOpponent", "onLose": "results", "persistLife": %t}}`,
		stepSelectP1, stepStage, stepVS, stepMatch, roster, persist)
}

// survivalAt picks a (the first character) and the stage s1, then shows the
// first fight's VS screen.
func survivalAt(t *testing.T, src string, rand ...int) *Flow {
	t.Helper()
	f, _ := arcadeFlow(t, src, scripted(t, rand...))
	pick(f, 0)
	f.Navigate(NavRight)
	f.Navigate(NavConfirm)
	if f.Screen != ScreenVersus {
		t.Fatalf("screen = %v (%q), want the VS screen", f.Screen, f.Message)
	}
	return f
}

// winWithLife plays the match of the VS screen shown, player 1 starting at
// the life the flow's setup gives and dropping to life (when > 0) before
// winning it.
func winWithLife(t *testing.T, f *Flow, life int) (startLife int) {
	t.Helper()
	f.Navigate(NavConfirm)
	f.Match, _ = NewMatch(f.Fighters[0], f.Fighters[1], closeStage(), f.Setup())
	f.cpus = [match.MaxPlayers]*CPU{}
	startLife = f.Match.State.Fighters[0].Health
	if life > 0 {
		f.Match.State.Fighters[0].Health = life
		f.Match.runtimes[0].Context.Health = life
	}
	for i := 0; i < 20000 && f.Screen == ScreenMatch; i++ {
		var in [2]input.TickInput
		in[0] = tapA(i)
		f.Tick(in)
	}
	if f.Screen == ScreenMatch {
		t.Fatal("the match never ended")
	}
	return startLife
}

func TestSurvival_OpponentsComeOnceEachInRandomOrderThenAreDrawnAgain(t *testing.T) {
	// Pool b c (the player is a). Rand(2)=0 turns [b c] into [c b]; the next
	// draws, Rand(2)=1, keep [b c]. No stage draw: the player picked s1.
	f := survivalAt(t, survivalSrc(pool2, false), 0, 1, 1)
	var fought []int
	for range 4 {
		opponent, stageNo := versusOpponentOnStage(t, f)
		if stageNo != 1 {
			t.Fatalf("stage = %d, want the picked s1 (1) for every fight", stageNo)
		}
		fought = append(fought, opponent)
		f.Navigate(NavConfirm)
		finishMatch(t, f, match.SideP1)
	}
	if want := []int{2, 1, 1, 2}; !slices.Equal(fought, want) {
		t.Errorf("opponents = %v, want c b then b c: %v", fought, want)
	}
}

func TestSurvival_TheNextFightStartsWithTheLifeTheLastOneLeft(t *testing.T) {
	f := survivalAt(t, survivalSrc(pool2, true), 0, 0)
	full := winWithLife(t, f, 400)
	if got := winWithLife(t, f, 0); got != 400 {
		t.Errorf("second fight starts at %d life, want the 400 the first left (full is %d)", got, full)
	}
	if got := f.Match.State.Fighters[0].Health; got != 400 {
		t.Fatalf("life after the second fight = %d, want 400 kept", got)
	}
	// The third fight comes after a new draw of the pool: the life still carries.
	if got := winWithLife(t, f, 0); got != 400 {
		t.Errorf("third fight starts at %d life, want 400", got)
	}
}

func TestSurvival_WithoutPersistLifeEveryFightStartsAtFullLife(t *testing.T) {
	f := survivalAt(t, survivalSrc(pool2, false), 0, 0)
	full := winWithLife(t, f, 400)
	if got := winWithLife(t, f, 0); got != full {
		t.Errorf("second fight starts at %d life, want the full %d", got, full)
	}
}

func TestSurvival_ALossShowsTheResultsWithTheNumberOfFightsWon(t *testing.T) {
	f := survivalAt(t, survivalSrc(pool2, true), 0, 1)
	f.Navigate(NavConfirm)
	finishMatch(t, f, match.SideP1)
	f.Navigate(NavConfirm)
	finishMatch(t, f, match.SideP1)
	f.Navigate(NavConfirm)
	finishMatch(t, f, match.SideP2)
	if f.Screen != ScreenResult {
		t.Fatalf("screen = %v (%q), want the results after the loss", f.Screen, f.Message)
	}
	if wins, ok := f.RunWins(); !ok || wins != 2 {
		t.Errorf("RunWins() = %d, %v, want 2 fights won in an endless run", wins, ok)
	}
	if want := []string{"Try again", "Back to selection"}; !slices.Equal(f.ResultItems(), want) {
		t.Errorf("result items = %q, want %q", f.ResultItems(), want)
	}
}

func TestSurvival_LosingTheFirstFightCountsNoWin(t *testing.T) {
	f := survivalAt(t, survivalSrc(pool2, true), 0)
	f.Navigate(NavConfirm)
	finishMatch(t, f, match.SideP2)
	if wins, ok := f.RunWins(); f.Screen != ScreenResult || !ok || wins != 0 {
		t.Errorf("screen %v, RunWins() = %d, %v, want the results with 0 wins", f.Screen, wins, ok)
	}
}

func TestSurvival_TryAgainStartsANewRunAtFullLifeWithTheSameCharacterAndStage(t *testing.T) {
	// First run: [c b] (Rand 0); the try again draws [b c] (Rand 1).
	f := survivalAt(t, survivalSrc(pool2, true), 0, 1)
	full := winWithLife(t, f, 400)
	f.Navigate(NavConfirm)
	finishMatch(t, f, match.SideP2)
	f.Navigate(NavConfirm) // Try again
	opponent, stageNo := versusOpponentOnStage(t, f)
	if opponent != 1 || stageNo != 1 || f.Picks[0] != 0 {
		t.Errorf("new run: a (%d) against %d on stage %d, want a against b (1) on s1 (1)", f.Picks[0], opponent, stageNo)
	}
	if got := winWithLife(t, f, 0); got != full {
		t.Errorf("new run starts at %d life, want the full %d", got, full)
	}
	if wins, _ := f.RunWins(); wins != 1 {
		t.Errorf("RunWins() = %d after the new run's first win, want 1", wins)
	}
}

func TestSurvival_BackToSelectionFromTheResultsShowsTheCharacterSelect(t *testing.T) {
	f := survivalAt(t, survivalSrc(pool2, true), 0)
	f.Navigate(NavConfirm)
	finishMatch(t, f, match.SideP2)
	f.Navigate(NavDown)
	f.Navigate(NavConfirm)
	if f.Screen != ScreenSelect || f.ladder != nil {
		t.Errorf("screen = %v, ladder %v, want the character select and no run drawn", f.Screen, f.ladder)
	}
}

func TestSurvival_NobodyToFightShowsAnErrorNamingTheMode(t *testing.T) {
	f, _ := arcadeFlow(t, survivalSrc(`{"characters": {"opponents": {"include": []}}}`, true), scripted(t))
	pick(f, 0)
	f.Navigate(NavConfirm)
	if f.Screen != ScreenError || !strings.Contains(f.Message, "Survival") || !strings.Contains(f.Message, "opponent") {
		t.Errorf("screen = %v, message = %q, want an error naming the mode and the missing opponents", f.Screen, f.Message)
	}
}

func TestSurvival_ALadderModeHasNoRunWinsAndKeepsRematch(t *testing.T) {
	f, _ := arcadeFlow(t, ladderSrc(`"count": 1`, pool2, "results", "results", stepSelectP1, stepVS, stepMatch, `{"screen": "results"}`), scripted(t, 0, 0))
	pick(f, 0)
	f.Navigate(NavConfirm)
	finishMatch(t, f, match.SideP1)
	if _, ok := f.RunWins(); ok {
		t.Error("RunWins() reports a count for a ladder mode")
	}
	if want := []string{"Rematch", "Back to selection"}; !slices.Equal(f.ResultItems(), want) {
		t.Errorf("result items = %q, want %q", f.ResultItems(), want)
	}
}

func TestSurvival_TheCarriedLifeStaysInTheRun(t *testing.T) {
	f := survivalAt(t, survivalSrc(pool2, true), 0)
	winWithLife(t, f, 400)
	f.Mode.Rules.PersistLife = false // another mode, entered from the main menu
	if got := f.Setup().Start[0].Life; got != 0 {
		t.Errorf("a mode without persistLife starts player 1 at %d life, want 0 (full)", got)
	}
}
