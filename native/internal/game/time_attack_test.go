package game

import (
	"errors"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/engine/v2/match"
	"github.com/openkakutou/engine/v2/round"
)

// timeAttackSrc is a Time Attack-like mode: a ladder of two from pool2, a
// continue after a loss, the results after the last opponent, time recorded.
func timeAttackSrc() string {
	src := ladderSrc(`"count": 2`, pool2, "nextOpponent", "continue", stepSelectP1, stepVS, stepMatch, stepContinue, `{"screen": "results"}`)
	return strings.Replace(src, `"onLose": "continue"`, `"onLose": "continue", "recordTime": true`, 1)
}

// timeAttackAt picks a and shows the first fight's VS screen; the ladder is
// [c b] (Rand 0) on stages drawn by the next values.
func timeAttackAt(t *testing.T, rand ...int) *Flow {
	t.Helper()
	f, _ := arcadeFlow(t, timeAttackSrc(), scripted(t, rand...))
	pick(f, 0)
	if f.Screen != ScreenVersus {
		t.Fatalf("screen = %v (%q), want the VS screen", f.Screen, f.Message)
	}
	return f
}

// fight plays the match of the VS screen shown, won by p, and returns its
// fight time.
func fight(t *testing.T, f *Flow, p match.Side) int {
	t.Helper()
	f.Navigate(NavConfirm)
	finishMatch(t, f, p)
	return f.Match.FightTicks()
}

func TestTimeAttack_ClearingTheLadderShowsTheResultsWithTheRunTimeAsTheNewBest(t *testing.T) {
	f := timeAttackAt(t, 0, 0, 0)
	total := fight(t, f, match.SideP1) + fight(t, f, match.SideP1)
	if f.Screen != ScreenResult {
		t.Fatalf("screen = %v (%q), want the results after the last opponent", f.Screen, f.Message)
	}
	got, ok := f.RunTime()
	if !ok || got.Ticks != total || got.Ticks <= 0 || !got.NewBest || got.Best != total {
		t.Errorf("RunTime() = %+v, %v, want %d ticks, the new best", got, ok, total)
	}
	if best, ok := f.Records.BestTime("arcade", "a"); !ok || best != total {
		t.Errorf("records: best of a = %d, %v, want %d", best, ok, total)
	}
	if want := []string{"Try again", "Back to selection"}; !slices.Equal(f.ResultItems(), want) {
		t.Errorf("result items = %q, want %q", f.ResultItems(), want)
	}
}

func TestTimeAttack_ALostFightBeforeAContinueCountsInTheRunTime(t *testing.T) {
	f := timeAttackAt(t, 0, 0, 0)
	lost := fight(t, f, match.SideP2)
	if f.Screen != ScreenContinue {
		t.Fatalf("screen = %v, want the continue screen", f.Screen)
	}
	f.Navigate(NavConfirm) // Yes: the same opponent again
	total := lost + fight(t, f, match.SideP1)
	f.Navigate(NavConfirm)
	total += fight(t, f, match.SideP1)
	if got, ok := f.RunTime(); f.Screen != ScreenResult || !ok || got.Ticks != total {
		t.Errorf("screen %v, RunTime() = %+v, %v, want the results with %d ticks, the lost fight's %d included", f.Screen, got, ok, total, lost)
	}
}

func TestTimeAttack_ASlowerRunKeepsTheBestTime(t *testing.T) {
	f := timeAttackAt(t, 0, 0, 0)
	f.Records.OfferTime("arcade", "a", 1)
	fight(t, f, match.SideP1)
	fight(t, f, match.SideP1)
	got, _ := f.RunTime()
	if got.NewBest || got.Best != 1 || got.Ticks <= 1 {
		t.Errorf("RunTime() = %+v, want the run slower than the best 1 kept", got)
	}
}

func TestTimeAttack_AFasterRunReplacesTheBestTimeAndSavesIt(t *testing.T) {
	f := timeAttackAt(t, 0, 0, 0)
	saved := map[string]string{}
	f.Records = LoadRecords(fstest.MapFS{RecordsFile: {Data: []byte(`{"formatVersion": 1, "bestTimes": {"arcade": {"a": 999999, "b": 7}}}`)}},
		func(name string, data []byte) error { saved[name] = string(data); return nil }, nil)
	total := fight(t, f, match.SideP1) + fight(t, f, match.SideP1)
	if got, _ := f.RunTime(); !got.NewBest || got.Best != total {
		t.Errorf("RunTime() = %+v, want %d as the new best", got, total)
	}
	reread := LoadRecords(fstest.MapFS{RecordsFile: {Data: []byte(saved[RecordsFile])}}, nil, nil)
	if best, _ := reread.BestTime("arcade", "a"); best != total {
		t.Errorf("saved best of a = %d, want %d (file %q)", best, total, saved[RecordsFile])
	}
	if best, _ := reread.BestTime("arcade", "b"); best != 7 {
		t.Errorf("saved best of b = %d, want 7 kept", best)
	}
}

func TestTimeAttack_ARunEndedByAGameOverRecordsNothing(t *testing.T) {
	f := timeAttackAt(t, 0, 0)
	fight(t, f, match.SideP2)
	f.Navigate(NavRight) // No
	f.Navigate(NavConfirm)
	if _, ok := f.Records.BestTime("arcade", "a"); f.Screen != ScreenMainMenu || ok {
		t.Errorf("screen %v, a best time recorded %v; want the main menu and no record", f.Screen, ok)
	}
}

func TestTimeAttack_TryAgainStartsANewRunFromZero(t *testing.T) {
	// The try again draws [b c] (Rand 1) on new stages.
	f := timeAttackAt(t, 0, 0, 0, 1, 0)
	fight(t, f, match.SideP1)
	fight(t, f, match.SideP1)
	f.Navigate(NavConfirm) // Try again
	if opponent, _ := versusOpponentOnStage(t, f); opponent != 1 {
		t.Errorf("new run opens on %d, want b (1)", opponent)
	}
	if got, ok := f.RunTime(); !ok || got.Ticks != 0 || got.NewBest {
		t.Errorf("RunTime() = %+v, %v at the new run's start, want 0 and no new best", got, ok)
	}
}

func TestTimeAttack_AModeWithoutRecordTimeHasNoRunTime(t *testing.T) {
	f, _ := arcadeFlow(t, ladderSrc(`"count": 1`, pool2, "nextOpponent", "continue", arcadeFlowSteps...), scripted(t, 0, 0))
	pick(f, 0)
	if _, ok := f.RunTime(); ok {
		t.Error("RunTime() reports a time in a mode without recordTime")
	}
}

func TestTimeAttack_ALadderWithNoVictoryNorResultsScreenShowsAnError(t *testing.T) {
	f, _ := arcadeFlow(t, ladderSrc(`"count": 1`, pool2, "nextOpponent", "continue", stepSelectP1, stepVS, stepMatch, stepContinue), scripted(t, 0, 0))
	pick(f, 0)
	fight(t, f, match.SideP1)
	if f.Screen != ScreenError || !strings.Contains(f.Message, "no victory or results screen") {
		t.Errorf("screen = %v, message = %q, want the error naming the missing screens", f.Screen, f.Message)
	}
}

func TestMatch_FightTicksCountTheRoundsFromFightToTheDecision(t *testing.T) {
	a, b := loadPair(t)
	m, err := NewMatch(a, b, closeStage(), Setup{Rounds: 3, TimeLimitSeconds: 1})
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 400 && m.LastRound.Outcome == round.OutcomeNone; i++ {
		if err := m.Step([2]input.TickInput{}); err != nil {
			t.Fatal(err)
		}
	}
	if m.LastRound.Outcome != round.OutcomeTimeoutDraw || m.FightTicks() != TickRateHz {
		t.Fatalf("round %+v, FightTicks() = %d, want a timeout after the whole second: %d", m.LastRound, m.FightTicks(), TickRateHz)
	}
	for range 300 {
		if err := m.Step([2]input.TickInput{}); err != nil {
			t.Fatal(err)
		}
	}
	if m.FightTicks() != TickRateHz {
		t.Errorf("FightTicks() = %d after the round's end and the next round's intro, want %d: only fight time counts", m.FightTicks(), TickRateHz)
	}
}

func TestRecords_FileStatesAndWrites(t *testing.T) {
	var warned []string
	warn := func(s string) { warned = append(warned, s) }
	if r := LoadRecords(fstest.MapFS{}, nil, warn); len(warned) != 0 {
		t.Errorf("a missing file warned %q", warned)
	} else if _, ok := r.BestTime("timeattack", "kfm"); ok {
		t.Error("a missing file gives a record")
	}
	for name, data := range map[string]string{
		"not JSON":       `{`,
		"future format":  `{"formatVersion": 2, "bestTimes": {"timeattack": {"kfm": 5}}}`,
		"time as string": `{"formatVersion": 1, "bestTimes": {"timeattack": {"kfm": "5"}}}`,
	} {
		warned = nil
		var written string
		r := LoadRecords(fstest.MapFS{RecordsFile: {Data: []byte(data)}}, func(_ string, d []byte) error { written = string(d); return nil }, warn)
		if len(warned) != 1 || !strings.Contains(warned[0], RecordsFile) {
			t.Errorf("%s: warned %q, want one notice naming the file", name, warned)
		}
		if !r.OfferTime("timeattack", "kfm", 9) || !strings.Contains(written, `"kfm": 9`) {
			t.Errorf("%s: a record after an ignored file wrote %q, want the file replaced", name, written)
		}
	}
	warned = nil
	r := LoadRecords(fstest.MapFS{}, func(string, []byte) error { return errors.New("disk full") }, warn)
	if !r.OfferTime("timeattack", "kfm", 9) || len(warned) != 1 || !strings.Contains(warned[0], "disk full") {
		t.Errorf("a failed write warned %q, want the reason", warned)
	}
	if best, ok := r.BestTime("timeattack", "kfm"); !ok || best != 9 {
		t.Errorf("after a failed write the best is %d, %v, want 9 kept in memory", best, ok)
	}
	if r.OfferTime("timeattack", "kfm", 9) {
		t.Error("an equal time replaced the best")
	}
}

func TestCharacterKey_IsTheDefFileNameInLowerCaseWithoutExtension(t *testing.T) {
	for def, want := range map[string]string{"chars/KFM/KFM.def": "kfm", `chars\Kung Fu\kfm720.DEF`: "kfm720", "solo": "solo"} {
		if got := CharacterKey(def); got != want {
			t.Errorf("CharacterKey(%q) = %q, want %q", def, got, want)
		}
	}
}

func TestFormatRunTime_ShowsMinutesSecondsAndHundredths(t *testing.T) {
	for ticks, want := range map[int]string{0: "00:00.00", 3: "00:00.05", 59: "00:00.98", 5940: "01:39.00", 60 * 3600: "60:00.00"} {
		if got := FormatRunTime(ticks); got != want {
			t.Errorf("FormatRunTime(%d) = %q, want %q", ticks, got, want)
		}
	}
}
