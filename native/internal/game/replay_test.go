package game

import (
	"fmt"
	"math/rand/v2"
	"os"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/engine/v2/match"
	"github.com/openkakutou/game/native/internal/mode"
	"github.com/openkakutou/stage"
)

// replayAt is the clock the flows of these tests save their replays at.
var replayAt = time.Date(2026, 12, 5, 15, 30, 12, 0, time.UTC)

// versusReplayFlow is a flow in the built-in Versus mode over the arcade
// fixtures (every character is the fixture's fighter, every stage the close
// one), with the clock fixed at replayAt, a started match of "a" against "b"
// of one round with no time limit, player 2 on the CPU when cpu2.
func versusReplayFlow(t *testing.T, cpu2 bool) *Flow { return versusReplayFlowOf(t, cpu2, 1) }

// versusReplayFlowOf is versusReplayFlow in a match of the given rounds.
func versusReplayFlowOf(t *testing.T, cpu2 bool, rounds int) *Flow {
	t.Helper()
	f, _ := arcadeFlow(t, shippedMode(t, "versus"), rand.New(rand.NewPCG(3, 4)).IntN)
	f.Now = func() time.Time { return replayAt }
	f.roundOpts, f.timeOpts, f.RoundIdx, f.TimeIdx = []int{rounds}, []int{0}, 0, 0
	f.Player2CPU = cpu2
	f.Picks, f.StageNo = [2]int{0, 1}, 1
	f.startMatch()
	if f.Match == nil {
		t.Fatalf("no match: screen %v, %q", f.Screen, f.Message)
	}
	return f
}

// matchPrint is the state of a match as a string: every present fighter's
// state, the round, its clock and the score.
func matchPrint(m *Match) string {
	var sb strings.Builder
	fmt.Fprintf(&sb, "round %d timer %d phase %d over %v winner %v wins %v|", m.State.Round, m.State.RoundTimer, m.RoundState(), m.Over, m.Winner, m.Progress().Wins)
	for slot := range match.MaxPlayers {
		if m.Present(slot) {
			fmt.Fprintf(&sb, "%d:%+v|", slot, m.FighterState(slot))
		}
	}
	return sb.String()
}

// playMatch ticks f, player 1 tapping "a" and player 2 holding "b", until
// the screen leaves the match; it returns the match's state after each tick.
func playMatch(t *testing.T, f *Flow, limit int) []string {
	t.Helper()
	m := f.Match
	heldB := input.TickInput{Buttons: map[string]bool{"b": true}}
	var prints []string
	for i := 0; i < limit && f.Screen == ScreenMatch; i++ {
		f.Tick([2]input.TickInput{tapA(i), heldB})
		prints = append(prints, matchPrint(m))
	}
	if f.Screen == ScreenMatch {
		t.Fatalf("the match did not end in %d ticks", limit)
	}
	return prints
}

// replayNames are the names of the replays the flow's store lists, newest
// first.
func replayNames(f *Flow) []string {
	var names []string
	for _, r := range f.Replays.List() {
		names = append(names, r.Name)
	}
	return names
}

// openReplays walks from the main menu to the replays menu.
func openReplays(t *testing.T, f *Flow) {
	t.Helper()
	f.Screen = ScreenMainMenu
	f.MenuCursor = len(f.Modes)
	f.Navigate(NavConfirm)
	if f.Screen != ScreenReplays {
		t.Fatalf("screen = %v (%q), want the replays menu", f.Screen, f.Message)
	}
}

func TestReplayInputs_AreWrittenAsRunsOfTheDifferentialScriptFormat(t *testing.T) {
	var r tape
	left := input.TickInput{Left: true}
	hit := input.TickInput{Down: true, Right: true, Buttons: map[string]bool{"a": true, "x": true}}
	for _, tick := range [][match.MaxPlayers]input.TickInput{
		{left, {}}, {left, {}}, {left, {}},
		{{}, {}},
		{hit, left, {}, {Buttons: map[string]bool{"m": true}}},
	} {
		r.add(&tick)
	}
	want := "3 L -\n1 - -\n1 DRax L - m\n"
	if got := r.text(); got != want {
		t.Errorf("inputs = %q, want %q", got, want)
	}
}

func TestReplayInputs_ReadBackAsTheSameTicksAndRejectAMalformedScript(t *testing.T) {
	runs, err := parseInputs("2 L -\n1 DRax L - m\n")
	if err != nil {
		t.Fatal(err)
	}
	var player replayPlayer
	player.runs = runs
	var got []string
	var slots [match.MaxPlayers]input.TickInput
	for player.next(&slots) {
		got = append(got, fmt.Sprintf("%v/%v/%v/%v", slots[0].Left, slots[0].Down && slots[0].Right && slots[0].Buttons["a"] && slots[0].Buttons["x"], slots[1].Left, slots[3].Buttons["m"]))
	}
	if want := []string{"true/false/false/false", "true/false/false/false", "false/true/true/true"}; !slices.Equal(got, want) {
		t.Errorf("ticks = %v, want %v", got, want)
	}
	for name, src := range map[string]string{
		"an unknown letter":      "1 Q -\n",
		"a zero count":           "0 - -\n",
		"a count that is no int": "x - -\n",
		"a missing player":       "1 -\n",
		"too many slots":         "1 - - - - - - - - -\n",
	} {
		if _, err := parseInputs(src); err == nil {
			t.Errorf("%s: want an error", name)
		}
	}
}

func TestReplays_SavingAnEleventhDropsTheOldest(t *testing.T) {
	r := NewReplays()
	for i := range MaxReplays + 1 {
		r.Save(fmt.Sprintf("2026-12-05_10-00-%02d_a_vs_b", i), []byte(testReplay))
	}
	var names []string
	for _, f := range r.List() {
		names = append(names, f.Name)
	}
	if len(names) != MaxReplays {
		t.Fatalf("%d replays kept, want %d: %v", len(names), MaxReplays, names)
	}
	if names[0] != "2026-12-05_10-00-10_a_vs_b" || names[MaxReplays-1] != "2026-12-05_10-00-01_a_vs_b" {
		t.Errorf("names = %v, want the newest first and 10-00-00 dropped", names)
	}
}

func TestReplays_TwoMatchesOfTheSameSecondAndFightersKeepBothInOrder(t *testing.T) {
	r := NewReplays()
	r.Save("2026-12-05_10-00-00_a_vs_b", []byte(testReplay))
	r.Save("2026-12-05_10-00-00_a_vs_b", []byte(testReplay))
	var names []string
	for _, f := range r.List() {
		names = append(names, f.Name)
	}
	if want := []string{"2026-12-05_10-00-00_a_vs_b-2", "2026-12-05_10-00-00_a_vs_b"}; !slices.Equal(names, want) {
		t.Errorf("names = %v, want %v", names, want)
	}
}

// A file saved before the round flow took Ikemen GO's would play another
// match: it is refused, and its message names both versions.
func TestParseReplay_RefusesAFileOfTheFormatBeforeTheRoundFlow(t *testing.T) {
	_, err := ParseReplay([]byte(testReplayOfFormat(1)))
	if want := fmt.Sprintf("formatVersion 1, want %d", ReplayFormat); err == nil || err.Error() != want {
		t.Errorf("err = %v, want %s", err, want)
	}
}

// Engine v2.92.0 and v2.93.0 changed how a fight plays (numbers rounded as
// Ikemen GO does, the order of the pushes, a helper's own size): a file saved
// with v2.91.0 would play another match.
func TestParseReplay_RefusesAFileSavedBeforeEngine292(t *testing.T) {
	_, err := ParseReplay([]byte(testReplayOfFormat(8)))
	if err == nil || err.Error() != fmt.Sprintf("formatVersion 8, want %d", ReplayFormat) {
		t.Errorf("err = %v, want formatVersion 8, want %d", err, ReplayFormat)
	}
}

// Engine v2.97.0 changed the corner push, the size boxes and the round's end:
// a file saved with v2.96.0 would play another match.
func TestParseReplay_RefusesAFileSavedBeforeEngine297(t *testing.T) {
	_, err := ParseReplay([]byte(testReplayOfFormat(11)))
	if err == nil || err.Error() != fmt.Sprintf("formatVersion 11, want %d", ReplayFormat) {
		t.Errorf("err = %v, want formatVersion 11, want %d", err, ReplayFormat)
	}
}

func TestReplays_ABrokenFileIsSkippedWithANotice(t *testing.T) {
	var notices []string
	r := NewReplays()
	r.warn = func(msg string) { notices = append(notices, msg) }
	r.Save("2026-12-05_10-00-01_good", []byte(testReplay))
	r.Save("2026-12-05_10-00-02_notjson", []byte("not json"))
	r.Save("2026-12-05_10-00-03_future", []byte(testReplayOfFormat(ReplayFormat+1)))
	r.Save("2026-12-05_10-00-06_beforeroundflow", []byte(testReplayOfFormat(1)))
	r.Save("2026-12-05_10-00-04_badinputs", []byte(strings.Replace(testReplay, `"inputs":"3 R -\n"`, `"inputs":"3 Q -\n"`, 1)))
	r.Save("2026-12-05_10-00-05_nostage", []byte(strings.Replace(testReplay, `"stage":"stages/s.def"`, `"stage":""`, 1)))
	var names []string
	for _, f := range r.List() {
		names = append(names, f.Name)
	}
	if want := []string{"2026-12-05_10-00-01_good"}; !slices.Equal(names, want) {
		t.Fatalf("listed %v, want only the good one", names)
	}
	if len(notices) != 5 {
		t.Fatalf("notices = %q, want one per broken file", notices)
	}
	for _, name := range []string{"notjson", "future", "beforeroundflow", "badinputs", "nostage"} {
		if !slices.ContainsFunc(notices, func(n string) bool { return strings.Contains(n, name) }) {
			t.Errorf("no notice names %s: %q", name, notices)
		}
	}
}

// testReplay is a valid replay file of the fixture content.
var testReplay = testReplayOfFormat(ReplayFormat)

// testReplayOfFormat is testReplay with the given formatVersion.
func testReplayOfFormat(version int) string {
	return fmt.Sprintf(`{"formatVersion":%d,"mode":"versus","sides":[{"team":"single","characters":["a"]},{"team":"single","characters":["b"]}],"stage":"stages/s.def","setup":{"Rounds":1},"inputs":"3 R -\n"}`, version)
}

func TestMatch_FinishedMatchIsSavedAsAReplayNamedByDateTimeAndFighters(t *testing.T) {
	f := versusReplayFlow(t, false)
	if got := replayNames(f); len(got) != 0 {
		t.Fatalf("replays before the match = %v", got)
	}
	playMatch(t, f, 6000)
	got := replayNames(f)
	if want := []string{"2026-12-05_15-30-12_a_vs_b"}; !slices.Equal(got, want) {
		t.Fatalf("replays = %v, want %v", got, want)
	}
	r := f.Replays.List()[0].Replay
	if r.Mode != "versus" || r.Stage != "s1" || r.Setup.Rounds != 1 || r.Sides[0].Characters[0] != "a" || r.Sides[1].Characters[0] != "b" {
		t.Errorf("replay header = %+v, want the Versus match of a against b on s1 in one round", r)
	}
	if r.Sides[0].Team != mode.TeamSingle {
		t.Errorf("side 1 team = %q, want single", r.Sides[0].Team)
	}
	if len(r.runs) == 0 {
		t.Error("the replay holds no input")
	}
}

func TestMatch_AMatchLeftBeforeItsEndIsNotSaved(t *testing.T) {
	f := versusReplayFlow(t, false)
	for i := range 300 {
		f.Tick([2]input.TickInput{tapA(i), {}})
	}
	f.toSelect()
	if got := replayNames(f); len(got) != 0 {
		t.Errorf("replays = %v, want none for an unfinished match", got)
	}
}

func TestTraining_ProducesNoReplay(t *testing.T) {
	f := trainingFlow(t)
	f.Replays = NewReplays()
	for i := range 3000 {
		f.Tick([2]input.TickInput{tapA(i), {}})
	}
	f.toMenu()
	if got := replayNames(f); len(got) != 0 {
		t.Errorf("replays = %v, want none in Training", got)
	}
}

func TestReplay_PlaysBackTheSameMatchTickByTick(t *testing.T) {
	for _, cpu2 := range []bool{false, true} {
		t.Run(fmt.Sprintf("player 2 cpu %v", cpu2), func(t *testing.T) {
			f := versusReplayFlow(t, cpu2)
			recorded := playMatch(t, f, 6000)
			if recorded[0] == recorded[len(recorded)-1] || !strings.Contains(recorded[len(recorded)-1], "over true") {
				t.Fatalf("the recorded match did not play out: first %q, last %q", recorded[0], recorded[len(recorded)-1])
			}
			// The replay is played with no CPU and none of the players'
			// input: neither the random source nor the keys may matter.
			f.Rand = func(int) int { t.Fatal("the replay drew a random number"); return 0 }
			openReplays(t, f)
			f.Navigate(NavConfirm)
			if f.Screen != ScreenMatch || f.Match == nil {
				t.Fatalf("screen = %v (%q), want the replayed match", f.Screen, f.Message)
			}
			m := f.Match
			var played []string
			for i := 0; i < 6000 && f.Screen == ScreenMatch; i++ {
				f.Tick([2]input.TickInput{{Left: true, Buttons: map[string]bool{"c": true}}, tapA(i)})
				played = append(played, matchPrint(m))
			}
			if !slices.Equal(played, recorded) {
				at := 0
				for at < len(played) && at < len(recorded) && played[at] == recorded[at] {
					at++
				}
				t.Fatalf("the replay differs from the match at tick %d of %d recorded, %d replayed", at+1, len(recorded), len(played))
			}
			if f.Screen != ScreenReplays || f.Match != nil {
				t.Errorf("after its end the replay shows screen %v, want the replays menu", f.Screen)
			}
		})
	}
}

// teamReplayFlow is a Simul 2 against Simul 2 match of kung fu men, player 2
// on the CPU, the clock fixed, as teamMatchFlow starts it.
func teamReplayFlow(t *testing.T) *Flow {
	t.Helper()
	fsys := os.DirFS(contentWithShippedCommon(t, "kfm"))
	f := newTitleFlow(t)
	f.Navigate(NavConfirm)
	f.Navigate(NavConfirm)
	l := DefaultLoader(fsys, CommonFolder(fsys))
	l.Stage = func(string) (*stage.Stage, error) { return wideStage(), nil }
	f.Loader, f.FS = l, fsys
	f.Now = func() time.Time { return replayAt }
	f.Settings.Gameplay.Difficulty = 5
	f.Player2CPU = true
	f.Rand = rand.New(rand.NewPCG(1, 2)).IntN
	f.Chars = []Entry{{Name: "kfm", DefPath: "chars/kfm/kfm.def"}}
	f.Stages = []Entry{{Name: "wide", DefPath: "stages/wide.def"}}
	f.Teams, f.Picks = [2]Team{simul2, simul2}, [2]int{}
	f.startMatch()
	if f.Match == nil {
		t.Fatalf("no match: screen %v, %q", f.Screen, f.Message)
	}
	return f
}

func TestReplay_PlaysBackATeamMatchTickByTick(t *testing.T) {
	f := teamReplayFlow(t)
	var recorded []string
	for i := range 1500 {
		f.Tick([2]input.TickInput{{Right: i%90 < 60, Buttons: map[string]bool{"a": i%4 == 0}}, {}})
		recorded = append(recorded, matchPrint(f.Match))
	}
	moved := map[int]bool{}
	for _, p := range recorded {
		moved[len(p)] = true
	}
	if !strings.Contains(recorded[len(recorded)-1], "3:") || len(moved) < 20 {
		t.Fatalf("the recorded team match is not a four fighter fight that moved: %q", recorded[len(recorded)-1])
	}
	rep := f.rec.replay()
	data, err := EncodeReplay(rep)
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := ParseReplay(data)
	if err != nil {
		t.Fatal(err)
	}
	if got := [2]int{len(parsed.Sides[0].Characters), len(parsed.Sides[1].Characters)}; got != [2]int{2, 2} || parsed.Sides[0].Team != mode.TeamSimul {
		t.Fatalf("replay sides = %+v, want two simul teams of two", parsed.Sides)
	}
	f.Rand = func(int) int { t.Fatal("the replay drew a random number"); return 0 }
	f.toMainMenu()
	f.PlayReplay(parsed)
	if f.Screen != ScreenMatch || f.Match == nil {
		t.Fatalf("screen = %v (%q), want the replayed match", f.Screen, f.Message)
	}
	for i := range recorded {
		f.Tick([2]input.TickInput{{Left: true}, {}})
		if got := matchPrint(f.Match); got != recorded[i] {
			t.Fatalf("tick %d of the replay differs:\n got %s\nwant %s", i+1, got, recorded[i])
		}
	}
}

func TestReplay_ARunOfInputsEndedEarlyLeavesTheMatchForTheMenu(t *testing.T) {
	f := versusReplayFlow(t, false)
	playMatch(t, f, 6000)
	rep := f.Replays.List()[0].Replay
	rep.runs = rep.runs[:len(rep.runs)/2]
	f.PlayReplay(rep)
	for i := 0; i < 6000 && f.Screen == ScreenMatch; i++ {
		f.Tick([2]input.TickInput{})
	}
	if f.Screen != ScreenReplays {
		t.Errorf("screen = %v, want the replays menu once the inputs ran out", f.Screen)
	}
}

func TestReplay_PauseStopsItAndOtherInputsAreIgnored(t *testing.T) {
	f := versusReplayFlow(t, false)
	playMatch(t, f, 6000)
	openReplays(t, f)
	f.Navigate(NavConfirm)
	for _, n := range []Nav{NavConfirm, NavCancel, NavUp, NavDown, NavLeft, NavRight} {
		f.Navigate(n)
	}
	if f.Screen != ScreenMatch || f.Paused {
		t.Fatalf("screen = %v paused = %v, want the replay still playing", f.Screen, f.Paused)
	}
	f.Navigate(NavPause)
	if f.Screen != ScreenReplays || f.Match != nil || f.Paused {
		t.Errorf("after Pause: screen = %v, match %v, paused %v; want the replays menu", f.Screen, f.Match, f.Paused)
	}
}

func TestReplaysMenu_ListsTheReplaysNewestFirstThenBack(t *testing.T) {
	f := versusReplayFlow(t, false)
	f.Replays = NewReplays()
	for _, stem := range []string{"2026-12-01_10-00-00_a_vs_b", "2026-12-03_10-00-00_a_vs_b", "2026-12-02_10-00-00_a_vs_b"} {
		f.Replays.Save(stem, []byte(testReplay))
	}
	openReplays(t, f)
	want := []string{"2026-12-03_10-00-00_a_vs_b", "2026-12-02_10-00-00_a_vs_b", "2026-12-01_10-00-00_a_vs_b", "Back"}
	if got := f.ReplayItems(); !slices.Equal(got, want) {
		t.Fatalf("items = %q, want %q", got, want)
	}
	f.Navigate(NavUp) // wraps to Back
	if f.ReplayCursor != 3 {
		t.Fatalf("cursor = %d, want Back (3)", f.ReplayCursor)
	}
	f.Navigate(NavConfirm)
	if f.Screen != ScreenMainMenu || f.MenuCursor != len(f.Modes) {
		t.Errorf("Back: screen = %v cursor = %d, want the main menu on Replays", f.Screen, f.MenuCursor)
	}
	openReplays(t, f)
	f.Navigate(NavCancel)
	if f.Screen != ScreenMainMenu {
		t.Errorf("Cancel: screen = %v, want the main menu", f.Screen)
	}
}

func TestReplaysMenu_WithNoReplayOffersBackOnly(t *testing.T) {
	f := versusReplayFlow(t, false)
	openReplays(t, f)
	if got := f.ReplayItems(); !slices.Equal(got, []string{"Back"}) {
		t.Errorf("items = %q, want Back only", got)
	}
}

func TestReplay_NamingWhatIsNotInstalledShowsAMessageAndReturnsToTheMenu(t *testing.T) {
	cases := []struct {
		name, from, to, mentions string
	}{
		{"a character", `"characters":["a"]`, `"characters":["ghost"]`, "ghost"},
		{"a stage", `"stage":"stages/s.def"`, `"stage":"stages/gone.def"`, "gone"},
		{"a mode", `"mode":"versus"`, `"mode":"nowhere"`, "nowhere"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			f := versusReplayFlow(t, false)
			f.Replays = NewReplays()
			f.Replays.Save("2026-12-05_10-00-00_x", []byte(strings.Replace(testReplay, c.from, c.to, 1)))
			openReplays(t, f)
			f.Navigate(NavConfirm)
			if f.Screen != ScreenError || !strings.Contains(f.Message, c.mentions) || !strings.Contains(f.Message, "no longer installed") {
				t.Fatalf("screen = %v, message = %q, want an error saying %s is no longer installed", f.Screen, f.Message, c.mentions)
			}
			f.Navigate(NavConfirm)
			if f.Screen != ScreenReplays {
				t.Errorf("after the message: screen = %v, want the replays menu", f.Screen)
			}
		})
	}
}

func TestMainMenu_ListsReplaysAfterTheModesAndBeforeOptions(t *testing.T) {
	f := twoModeFlow(t)
	want := []string{"Arcade", "Versus", "Replays", "Options", "Quit"}
	if got := f.MainMenuItems(); !slices.Equal(got, want) {
		t.Fatalf("items = %q, want %q", got, want)
	}
	f.Navigate(NavConfirm)
	f.MenuCursor = 2
	f.Navigate(NavConfirm)
	if f.Screen != ScreenReplays {
		t.Errorf("screen = %v after confirming Replays, want the replays menu", f.Screen)
	}
	f.Navigate(NavCancel)
	f.Navigate(NavDown)
	f.Navigate(NavConfirm)
	if f.Screen != ScreenOptions {
		t.Errorf("screen = %v after confirming the entry below Replays, want Options", f.Screen)
	}
}

func TestReplay_PlaysBackAThreeRoundMatchAcrossItsRoundTransitions(t *testing.T) {
	f := versusReplayFlowOf(t, false, 3)
	recorded := playMatch(t, f, 20000)
	last := recorded[len(recorded)-1]
	if !strings.Contains(last, "over true") || !slices.ContainsFunc(recorded, func(p string) bool { return strings.HasPrefix(p, "round 2 ") }) {
		t.Fatalf("the recorded match did not go through a second round and end: last %q", last)
	}
	f.Rand = func(int) int { t.Fatal("the replay drew a random number"); return 0 }
	openReplays(t, f)
	f.Navigate(NavConfirm)
	m := f.Match
	var played []string
	for i := 0; i < 20000 && f.Screen == ScreenMatch; i++ {
		f.Tick([2]input.TickInput{})
		played = append(played, matchPrint(m))
	}
	if !slices.Equal(played, recorded) {
		t.Fatalf("the replay differs from the match: %d ticks replayed, %d recorded", len(played), len(recorded))
	}
}

func TestReplay_ContentOutsideTheRosterIsPlayedWhenItsFilesAreStillThere(t *testing.T) {
	f := versusReplayFlow(t, false)
	f.FS = fstest.MapFS{"chars/kfm/kfm720.def": {}, "stages/sub/arena.def": {}}
	rep, err := ParseReplay([]byte(strings.NewReplacer(`"a"`, `"chars/kfm/kfm720.def"`, `"stages/s.def"`, `"stages/sub/arena.def"`).Replace(testReplay)))
	if err != nil {
		t.Fatal(err)
	}
	f.PlayReplay(rep)
	if f.Screen != ScreenMatch || f.Match == nil {
		t.Fatalf("screen = %v (%q), want the replayed match of files outside the roster", f.Screen, f.Message)
	}
	f.endReplay()
	rep.Stage = "stages/gone.def"
	f.PlayReplay(rep)
	if f.Screen != ScreenError || !strings.Contains(f.Message, "no longer installed") {
		t.Errorf("screen = %v (%q), want a missing stage reported", f.Screen, f.Message)
	}
}

// Every .replay file counts towards the cap, whatever its version, so the
// files of an older format do not stay for ever; another extension is left.
func TestReplays_FilesOfAnOlderFormatCountTowardsTheCapAndAreRemoved(t *testing.T) {
	// Files this game did not write, the oldest of all by name.
	foreign := map[string]string{
		"save/replays/2020-01-01_00-00-00.replay": "\x00\x01 an Ikemen GO replay",
		"save/replays/2020-01-02_00-00-00.replay": testReplayOfFormat(ReplayFormat + 1),
		"save/replays/notes.txt":                  "not a replay",
	}
	files := fstest.MapFS{}
	for name, content := range foreign {
		files[name] = &fstest.MapFile{Data: []byte(content)}
	}
	old := testReplayOfFormat(1)
	for i := range MaxReplays {
		files[fmt.Sprintf("save/replays/2026-11-05_10-00-%02d_a_vs_b.replay", i)] = &fstest.MapFile{Data: []byte(old)}
	}
	r := LoadReplays(files,
		func(name string, data []byte) error { files[name] = &fstest.MapFile{Data: data}; return nil },
		func(name string) error { delete(files, name); return nil }, nil)
	r.Save("2026-12-05_10-00-00_a_vs_b", []byte(testReplay))
	var replays []string
	for name := range files {
		if _, ok := foreign[name]; !ok {
			replays = append(replays, name)
		}
	}
	if len(replays) != MaxReplays {
		t.Errorf("%d replays of the game kept, want %d: %v", len(replays), MaxReplays, replays)
	}
	if _, ok := files["save/replays/2026-11-05_10-00-00_a_vs_b.replay"]; ok {
		t.Error("the oldest file, of version 1, was kept")
	}
	if got := r.List(); len(got) != 1 || got[0].Name != "2026-12-05_10-00-00_a_vs_b" {
		t.Errorf("listed %v, want the new replay alone", got)
	}
	for name := range foreign {
		if _, ok := files[name]; !ok {
			t.Errorf("%s, which this game did not write, was removed", name)
		}
	}
}

func TestMatch_ReplayNameUsesUTC(t *testing.T) {
	f := versusReplayFlow(t, false)
	f.Now = func() time.Time { return time.Date(2026, 12, 5, 20, 30, 12, 0, time.FixedZone("far", 5*3600)) }
	playMatch(t, f, 6000)
	if got, want := replayNames(f), []string{"2026-12-05_15-30-12_a_vs_b"}; !slices.Equal(got, want) {
		t.Errorf("replays = %v, want %v", got, want)
	}
}

func TestNewReplay_GroupsTheTicksOfEachSlotIntoRuns(t *testing.T) {
	left := input.TickInput{Left: true}
	hit := input.TickInput{Down: true, Right: true, Buttons: map[string]bool{"a": true, "x": true}}

	r := NewReplay(Replay{Stage: "stages/s.def"}, [][2]input.TickInput{{left, {}}, {left, {}}, {left, {}}, {{}, {}}, {hit, left}})

	if got, want := inputsText(r.runs), "3 L -\n1 - -\n1 DRax L\n"; got != want {
		t.Errorf("inputs = %q, want %q", got, want)
	}
	if r.Stage != "stages/s.def" {
		t.Errorf("stage = %q, want the head's", r.Stage)
	}
}

func TestFlowReplayTicks_CountsTheTicksTheReplayedMatchAdvanced(t *testing.T) {
	f := versusReplayFlow(t, false)
	playMatch(t, f, 6000)
	if f.ReplayTicks() != 0 {
		t.Errorf("ReplayTicks = %d for a match that is no replay, want 0", f.ReplayTicks())
	}
	f.PlayReplay(f.Replays.List()[0].Replay)
	for range 7 {
		f.Tick([2]input.TickInput{})
	}
	if got := f.ReplayTicks(); got != 7 {
		t.Errorf("ReplayTicks = %d after 7 ticks, want 7", got)
	}
}

// A replay holds the palette each fighter wore, so that it plays in the same
// colours; one saved without (before palettes were chosen) plays every fighter
// in palette 1.
func TestReplay_KeepsThePalettesOfTheFighters(t *testing.T) {
	f := versusReplayFlow(t, false)
	playMatch(t, f, 6000)
	rep := f.Replays.List()[0].Replay
	if got := [2][]int{rep.Sides[0].Palettes, rep.Sides[1].Palettes}; !slices.Equal(got[0], []int{1}) || !slices.Equal(got[1], []int{1}) {
		t.Fatalf("recorded palettes = %v, want 1 for each side", got)
	}
	rep.Sides[0].Palettes, rep.Sides[1].Palettes = []int{3}, []int{5}
	data, err := EncodeReplay(rep)
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := ParseReplay(data)
	if err != nil {
		t.Fatal(err)
	}
	f.toMainMenu()
	f.PlayReplay(parsed)
	if f.Match == nil || [2]int{f.Fighters[0].PaletteNo, f.Fighters[1].PaletteNo} != [2]int{3, 5} {
		t.Fatalf("the replay plays in palettes %v, want 3 and 5", [2]int{f.Fighters[0].PaletteNo, f.Fighters[1].PaletteNo})
	}
	parsed.Sides[0].Palettes, parsed.Sides[1].Palettes = nil, nil
	f.toMainMenu()
	f.PlayReplay(parsed)
	if f.Match == nil || [2]int{f.Fighters[0].PaletteNo, f.Fighters[1].PaletteNo} != [2]int{1, 1} {
		t.Fatalf("a replay without palettes plays in %v, want 1 and 1", [2]int{f.Fighters[0].PaletteNo, f.Fighters[1].PaletteNo})
	}
}

func TestReplay_TheSetupOfAReplayedMatchIsTheReplays(t *testing.T) {
	f := versusReplayFlow(t, false)
	playMatch(t, f, 6000)
	rep := f.Replays.List()[0].Replay
	// A flow with no round or time options, as the one -replay builds before any setup screen exists.
	f.roundOpts, f.timeOpts = nil, nil
	f.PlayReplay(rep)
	if got := f.Setup(); got != rep.Setup {
		t.Errorf("Setup() = %+v, want the replay's %+v", got, rep.Setup)
	}
}

// A replay played straight from the command line (-replay) never went through
// a mode's options: the setup is the replay's own, whatever the flow's option
// lists hold (an empty list used to panic when the built-in bars read it).
func TestReplay_SetupIsTheReplaysWhenTheFlowHasNoOptions(t *testing.T) {
	f := versusReplayFlow(t, false)
	playMatch(t, f, 6000)
	rep := f.Replays.List()[0].Replay
	rep.Setup.TimeLimitSeconds = 77
	f.roundOpts, f.timeOpts = nil, nil

	f.PlayReplay(rep)

	if f.Screen != ScreenMatch {
		t.Fatalf("screen = %v (%q), want the replayed match", f.Screen, f.Message)
	}
	if got := f.Setup().TimeLimitSeconds; got != 77 {
		t.Errorf("time limit = %d, want the replay's 77", got)
	}
}
