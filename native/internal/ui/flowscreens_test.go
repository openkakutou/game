package ui_test

import (
	"fmt"
	"slices"
	"testing"
	"testing/fstest"

	"github.com/openkakutou/engine/v2/match"
	"github.com/openkakutou/engine/v2/round"
	"github.com/openkakutou/game/native/internal/game"
	"github.com/openkakutou/game/native/internal/mode"
	"github.com/openkakutou/game/native/internal/ui"
)

// testFlow is a flow on the title over two characters and one stage, with
// the built-in modes (every file of the mode package, in file-name order).
func testFlow(t *testing.T) *game.Flow {
	t.Helper()
	modes, err := mode.BuiltIn()
	if err != nil {
		t.Fatal(err)
	}
	chars := []game.Entry{{Name: "kfm", Display: "Kung Fu Man"}, {Name: "rival", Display: "Rival"}}
	stages := []game.Entry{{Name: "arena", Display: "Arena"}}
	return game.NewFlow(fstest.MapFS{}, chars, stages, game.Loader{}, modes)
}

func navAll(f *game.Flow, ns ...game.Nav) {
	for _, n := range ns {
		f.Navigate(n)
	}
}

// enterMode walks the flow from the title into the mode id's first screen.
func enterMode(t *testing.T, f *game.Flow, id string) {
	t.Helper()
	f.Navigate(game.NavConfirm)
	for range slices.IndexFunc(f.Modes, func(m mode.Mode) bool { return m.ID == id }) {
		f.Navigate(game.NavDown)
	}
	f.Navigate(game.NavConfirm)
}

// inVersus walks the flow from the title into the Versus mode's first screen.
func inVersus(t *testing.T, f *game.Flow) {
	t.Helper()
	enterMode(t, f, "versus")
	if f.Screen != game.ScreenSelect {
		t.Fatalf("screen = %v, want the character select", f.Screen)
	}
}

// filled is the draw list of f's screen at nowMs, with a fresh Screens.
func filled(t *testing.T, f *game.Flow) *ui.DrawList {
	t.Helper()
	var s ui.Screens
	return fillWith(t, &s, f, 10000)
}

func fillWith(t *testing.T, s *ui.Screens, f *game.Flow, nowMs int) *ui.DrawList {
	t.Helper()
	var list ui.DrawList
	s.Fill(&list, layoutOf(t, fstest.MapFS{}), f, view720, nil, nowMs)
	return &list
}

// contains reports whether want appear in got in that order, others between.
func containsInOrder(got, want []string) bool {
	at := 0
	for _, g := range got {
		if at < len(want) && g == want[at] {
			at++
		}
	}
	return at == len(want)
}

func TestScreens_TheMainMenuDrawsEachModeThenOptionsAndQuitInOrder(t *testing.T) {
	f := testFlow(t)
	f.Navigate(game.NavConfirm)
	got := shownTexts(filled(t, f))
	// The default pack shows 6 entries at once: Options and Quit are below them.
	want := []string{"Arcade", "Free Battle", "Survival", "Survival Co-op", "Team Arcade", "Team Co-op"}
	if !containsInOrder(got, want) || slices.Contains(got, "Options") || slices.Contains(got, "Quit") {
		t.Errorf("texts = %q, want %q in order, Options and Quit scrolled out", got, want)
	}
	f.Navigate(game.NavUp) // wraps to Quit
	got = shownTexts(filled(t, f))
	if want := []string{"Versus", "Versus Co-op", "Watch", "Replays", "Options", "Quit"}; !containsInOrder(got, want) || slices.Contains(got, "Arcade") {
		t.Errorf("texts on Quit = %q, want the window scrolled to %q", got, want)
	}
}

func TestScreens_TheReplaysMenuDrawsTheSavedReplaysThenBack(t *testing.T) {
	f := testFlow(t)
	f.Replays.Save("2026-12-05_10-00-00_a_vs_b", []byte(fmt.Sprintf(`{"formatVersion":%d,"mode":"","sides":[{"team":"single","characters":["a"]},{"team":"single","characters":["b"]}],"stage":"s","setup":{"Rounds":1},"inputs":"1 - -\n"}`, game.ReplayFormat)))
	f.Navigate(game.NavConfirm)
	for range len(f.Modes) {
		f.Navigate(game.NavDown)
	}
	f.Navigate(game.NavConfirm)
	if f.Screen != game.ScreenReplays {
		t.Fatalf("screen = %v, want the replays menu", f.Screen)
	}
	if got := shownTexts(filled(t, f)); !containsInOrder(got, []string{"2026-12-05_10-00-00_a_vs_b", "Back"}) {
		t.Errorf("texts = %q, want the replay then Back", got)
	}
}

func TestScreens_TheMainMenuWithoutQuitDrawsNoQuit(t *testing.T) {
	f := testFlow(t)
	f.OmitQuit = true
	f.Navigate(game.NavConfirm)
	f.Navigate(game.NavUp) // wraps to Options, the last entry
	got := shownTexts(filled(t, f))
	if !containsInOrder(got, []string{"Training", "Versus", "Versus Co-op", "Watch", "Replays", "Options"}) {
		t.Errorf("texts = %q, want the modes then Options", got)
	}
	if slices.Contains(got, "Quit") {
		t.Errorf("texts = %q, want no Quit", got)
	}
}

func TestScreens_TheTitleDrawsNoMainMenuEntries(t *testing.T) {
	got := shownTexts(filled(t, testFlow(t)))
	for _, label := range []string{"Arcade", "Versus", "Options", "Quit"} {
		if slices.Contains(got, label) {
			t.Errorf("title draws %q: %q", label, got)
		}
	}
}

func TestScreens_TheCharacterSelectNamesTheSideAndShowsTheRoster(t *testing.T) {
	f := testFlow(t)
	inVersus(t, f)
	got := shownTexts(filled(t, f))
	if !slices.Contains(got, "PLAYER 1: SELECT YOUR FIGHTER") {
		t.Errorf("texts = %q, want the player 1 prompt", got)
	}
	if !slices.Contains(got, "Kung Fu Man") {
		t.Errorf("texts = %q, want the roster's first character", got)
	}
	f.Navigate(game.NavConfirm) // player 1 picks
	got = shownTexts(filled(t, f))
	if !slices.Contains(got, "PLAYER 2: SELECT YOUR FIGHTER") {
		t.Errorf("texts = %q, want the player 2 prompt", got)
	}
}

func TestScreens_TheSetupListsRoundsTimeAndPlayer2ThenStart(t *testing.T) {
	f := testFlow(t)
	inVersus(t, f)
	for i := 0; i < 6 && f.Screen != game.ScreenSetup; i++ {
		f.Navigate(game.NavConfirm)
	}
	if f.Screen != game.ScreenSetup {
		t.Fatalf("screen = %v, want the match setup", f.Screen)
	}
	got := shownTexts(filled(t, f))
	want := []string{"MATCH SETUP", "Rounds", "best of 3", "Time", "99 seconds", "Player 2", "Human", "Start match"}
	if !containsInOrder(got, want) {
		t.Errorf("texts = %q, want %q in order", got, want)
	}
}

func TestScreens_TheSetupRowsFollowTheChoices(t *testing.T) {
	f := testFlow(t)
	inVersus(t, f)
	for i := 0; i < 6 && f.Screen != game.ScreenSetup; i++ {
		f.Navigate(game.NavConfirm)
	}
	var s ui.Screens
	if got := shownTexts(fillWith(t, &s, f, 0)); slices.Contains(got, "best of 5") {
		t.Fatalf("texts = %q, want best of 3 first", got)
	}
	f.Navigate(game.NavDown)  // wraps from Start to the Rounds row
	f.Navigate(game.NavRight) // next count
	if got := shownTexts(fillWith(t, &s, f, 16)); !slices.Contains(got, "best of 5") {
		t.Errorf("texts = %q, want the changed rounds drawn, not the cached rows", got)
	}
}

func TestScreens_TheResultNamesTheWinnerAndShowsTheScoreAndChoices(t *testing.T) {
	f := testFlow(t)
	f.Screen, f.Match, f.ResultWinner = game.ScreenResult, &game.Match{}, match.SideP2
	f.Match.StartCount.Wins = [2]int{1, 2}
	got := shownTexts(filled(t, f))
	want := []string{"PLAYER 2 WINS", "1 - 2", "Rematch", "Back to selection"}
	if !containsInOrder(got, want) {
		t.Errorf("texts = %q, want %q in order", got, want)
	}
}

func TestScreens_TheResultOfADrawNamesNobody(t *testing.T) {
	f := testFlow(t)
	f.Screen, f.Match, f.ResultWinner = game.ScreenResult, &game.Match{}, round.NoWinner
	f.Match.StartCount.Wins = [2]int{2, 2}
	got := shownTexts(filled(t, f))
	want := []string{"DRAW GAME", "2 - 2", "Rematch", "Back to selection"}
	if !containsInOrder(got, want) {
		t.Errorf("texts = %q, want %q in order", got, want)
	}
}

func TestScreens_TheResultOfASurvivalRunCountsTheFightsWonThenOffersANewRun(t *testing.T) {
	f := testFlow(t)
	f.Rand = func(int) int { return 0 }
	navAll(f, game.NavConfirm, game.NavDown, game.NavDown, game.NavConfirm) // Survival
	navAll(f, game.NavConfirm, game.NavConfirm)                             // kfm, then the arena: the VS screen
	if f.Screen != game.ScreenVersus {
		t.Fatalf("screen = %v (%q), want the VS screen", f.Screen, f.Message)
	}
	f.Screen, f.Match, f.ResultWinner = game.ScreenResult, &game.Match{}, match.SideP2
	got := shownTexts(filled(t, f))
	want := []string{"SURVIVAL OVER", "0 wins", "Try again", "Back to selection"}
	if !containsInOrder(got, want) {
		t.Errorf("texts = %q, want %q in order", got, want)
	}
}

func TestScreens_TheResultOfATimeAttackRunShowsItsTimeAndTheBestThenOffersANewRun(t *testing.T) {
	f := testFlow(t)
	f.Rand = func(int) int { return 0 }
	enterMode(t, f, "timeattack")
	f.Navigate(game.NavConfirm) // kfm: the VS screen
	if f.Screen != game.ScreenVersus {
		t.Fatalf("screen = %v (%q), want the VS screen", f.Screen, f.Message)
	}
	f.Records.OfferTime("timeattack", game.CharacterKey(f.Chars[f.Picks[0]].DefPath), 5940)
	f.Screen, f.Match, f.ResultWinner = game.ScreenResult, &game.Match{}, match.SideP1
	got := shownTexts(filled(t, f))
	want := []string{"CLEAR TIME 00:00.00", "Best 01:39.00", "Try again", "Back to selection"}
	if !containsInOrder(got, want) {
		t.Errorf("texts = %q, want %q in order", got, want)
	}
}

func TestScreens_TheContinueAsksWithTheCountdownThenYesAndNo(t *testing.T) {
	f := testFlow(t)
	f.Screen = game.ScreenContinue
	got := shownTexts(filled(t, f))
	if !containsInOrder(got, []string{"CONTINUE?", "0", "Yes", "No"}) {
		t.Errorf("texts = %q, want the question, the seconds, then Yes and No", got)
	}
}

func TestScreens_TheErrorShowsTheMessageAndWhatEnterDoes(t *testing.T) {
	f := game.NewFlow(fstest.MapFS{}, nil, nil, game.Loader{}, nil)
	got := shownTexts(filled(t, f))
	want := []string{"SOMETHING WENT WRONG", "No characters found. Put character folders in the characters folder.", "Press Enter to quit"}
	if !containsInOrder(got, want) {
		t.Errorf("texts = %q, want %q in order", got, want)
	}
}

func TestScreens_AScreenDrawnByTheMatchDrawsNothing(t *testing.T) {
	f := testFlow(t)
	f.Screen = game.ScreenMatch
	if list := filled(t, f); len(list.Ops) != 0 {
		t.Errorf("ops = %d, want none for the match itself", len(list.Ops))
	}
}

func TestScreens_TheClockRestartsWhenTheScreenChangesNotWithinOne(t *testing.T) {
	f := testFlow(t)
	var s ui.Screens
	fillWith(t, &s, f, 1000)
	fillWith(t, &s, f, 1500)
	if s.ElapsedMs() != 500 {
		t.Fatalf("title elapsed = %d, want 500", s.ElapsedMs())
	}
	f.Navigate(game.NavConfirm) // main menu: the title screen's second phase
	fillWith(t, &s, f, 1700)
	if s.ElapsedMs() != 700 {
		t.Errorf("main menu elapsed = %d, want 700, the same screen going on", s.ElapsedMs())
	}
	navAll(f, game.NavDown, game.NavDown, game.NavDown, game.NavConfirm) // Survival Co-op: a mode that opens on the select
	fillWith(t, &s, f, 2000)
	if s.ElapsedMs() != 0 {
		t.Errorf("select elapsed = %d, want 0 on its first frame", s.ElapsedMs())
	}
	fillWith(t, &s, f, 2250)
	if s.ElapsedMs() != 250 {
		t.Errorf("select elapsed = %d, want 250", s.ElapsedMs())
	}
}

func TestScreens_TheClockRestartsAfterAScreenTheMatchDraws(t *testing.T) {
	f := testFlow(t)
	var s ui.Screens
	fillWith(t, &s, f, 1000)
	f.Screen = game.ScreenMatch
	fillWith(t, &s, f, 1400)
	f.Screen = game.ScreenError
	fillWith(t, &s, f, 1600)
	if s.ElapsedMs() != 0 {
		t.Errorf("elapsed = %d, want 0 on the first frame of the new screen", s.ElapsedMs())
	}
}

func TestPackName_IsTheActivePackExceptWhileTheAppearancePagePreviewsAnother(t *testing.T) {
	f := testFlow(t)
	f.OmitControls = true
	f.Packs = []string{"alt", "default", "zeta"}
	if got := ui.PackName(f, "default"); got != "default" {
		t.Errorf("on the title: %q, want the active pack", got)
	}
	navAll(f, game.NavConfirm, game.NavUp, game.NavUp, game.NavConfirm)  // main menu, up past Quit to Options
	navAll(f, game.NavDown, game.NavDown, game.NavDown, game.NavConfirm) // Appearance
	if f.Screen != game.ScreenOptionsAppearance {
		t.Fatalf("screen = %v, want the appearance page", f.Screen)
	}
	if got := ui.PackName(f, "default"); got != "default" {
		t.Errorf("appearance, nothing changed: %q, want default", got)
	}
	f.Navigate(game.NavRight) // Screenpack row: next installed pack
	if got := ui.PackName(f, "default"); got != "zeta" {
		t.Errorf("appearance, zeta chosen: %q, want the previewed pack", got)
	}
	f.Navigate(game.NavCancel)
	if got := ui.PackName(f, "default"); got != "default" {
		t.Errorf("back on the options list: %q, want the active pack", got)
	}
}

// teamModeFlow is a flow inside a mode whose player 1 offers Single and Simul
// and whose CPU side offers Single and Tag, over two characters.
func teamModeFlow(t *testing.T) *game.Flow {
	t.Helper()
	src := `{"formatVersion": 1, "id": "team", "name": "Team",
	  "flow": [{"screen": "characterSelect", "params": {"sides": ["p1", "p2"]}}, {"screen": "versus"}, {"screen": "match"}],
	  "rules": {"sides": [{"control": "human", "characters": 1, "teams": ["single", "simul"]}, {"control": "cpu", "characters": 1, "teams": ["single", "tag"]}],
	            "rounds": 1, "timeLimitSeconds": 0, "opponents": {"kind": "chosen"}, "onWin": "results", "onLose": "results"}}`
	m, err := mode.Parse("team.jsonc", []byte(src))
	if err != nil {
		t.Fatal(err)
	}
	chars := []game.Entry{{Name: "kfm", Display: "Kung Fu Man"}, {Name: "rival", Display: "Rival"}}
	f := game.NewFlow(fstest.MapFS{}, chars, []game.Entry{{Name: "arena"}}, game.Loader{}, []mode.Mode{m})
	navAll(f, game.NavConfirm, game.NavConfirm)
	return f
}

func TestScreens_TheCharacterSelectDrawsTheTeamMenuOfTheSideThatChoosesItsTeam(t *testing.T) {
	f := teamModeFlow(t)
	got := onlyTexts(filled(t, f))
	if !containsInOrder(got, []string{"Choose your team", "Single", "Simul"}) || slices.Contains(got, "Tag") {
		t.Errorf("texts = %v, want player 1's title and its two offered modes", got)
	}
	navAll(f, game.NavDown, game.NavConfirm) // Simul of 2
	if texts := onlyTexts(filled(t, f)); slices.Contains(texts, "Simul") || slices.Contains(texts, "Choose your team") {
		t.Errorf("texts = %v, want no team menu once the team is chosen", texts)
	}
}

func TestScreens_ThePlayerOneDrivenCPUTeamMenuHasTheEnemyTitle(t *testing.T) {
	f := teamModeFlow(t)
	navAll(f, game.NavConfirm, game.NavConfirm) // Single, then its character
	got := onlyTexts(filled(t, f))
	if !containsInOrder(got, []string{"Choose the opponent's team", "Single", "Tag"}) || slices.Contains(got, "Choose your team") {
		t.Errorf("texts = %v, want the enemy title over the CPU side's modes Single and Tag", got)
	}
}
