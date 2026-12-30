package game

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/engine/v2/match"
	"github.com/openkakutou/engine/v2/round"
	"github.com/openkakutou/game/native/internal/mode"
	"github.com/openkakutou/stage"
)

const content = "../../testdata/content"

func names(es []Entry) []string {
	var out []string
	for _, e := range es {
		out = append(out, e.Name)
	}
	return out
}

func TestDiscoverCharacters_FindsFolderConventionSorted(t *testing.T) {
	got, err := DiscoverCharacters(os.DirFS(content), "chars")
	if err != nil {
		t.Fatal(err)
	}
	if n := names(got); len(n) != 2 || n[0] != "fighter" || n[1] != "rival" {
		t.Fatalf("got %v, want [fighter rival]", n)
	}
}

func TestDiscoverCharacters_IgnoresFoldersWithoutMatchingDefAndFiles(t *testing.T) {
	root := t.TempDir()
	os.MkdirAll(filepath.Join(root, "empty"), 0o755)
	os.MkdirAll(filepath.Join(root, "wrong"), 0o755)
	os.WriteFile(filepath.Join(root, "wrong", "other.def"), []byte("[Info]"), 0o644)
	os.WriteFile(filepath.Join(root, "loose.def"), []byte("[Info]"), 0o644)
	got, err := DiscoverCharacters(os.DirFS(root), ".")
	if err != nil || len(got) != 0 {
		t.Fatalf("got %v, %v; want empty list and no error", got, err)
	}
}

func TestDiscoverCharacters_MissingRootIsError(t *testing.T) {
	if _, err := DiscoverCharacters(os.DirFS(t.TempDir()), "nope"); err == nil {
		t.Fatal("want an error for a missing folder")
	}
}

func TestDiscoverCharacters_SortsByFolderNameIgnoringCase(t *testing.T) {
	root := t.TempDir()
	for _, n := range []string{"bob", "Zed", "alice", "Carl"} {
		os.MkdirAll(filepath.Join(root, n), 0o755)
		os.WriteFile(filepath.Join(root, n, n+".def"), []byte("[Info]"), 0o644)
	}
	got, err := DiscoverCharacters(os.DirFS(root), ".")
	if err != nil {
		t.Fatal(err)
	}
	if n := names(got); len(n) != 4 || n[0] != "alice" || n[1] != "bob" || n[2] != "Carl" || n[3] != "Zed" {
		t.Fatalf("got %v, want [alice bob Carl Zed]", n)
	}
}

func TestDiscoverStages_SortsByFileNameIgnoringCase(t *testing.T) {
	root := t.TempDir()
	for _, n := range []string{"beach", "Temple", "Arena"} {
		os.WriteFile(filepath.Join(root, n+".def"), []byte("[BGdef]\n"), 0o644)
	}
	got, err := DiscoverStages(os.DirFS(root), ".")
	if err != nil {
		t.Fatal(err)
	}
	if n := names(got); len(n) != 3 || n[0] != "Arena" || n[1] != "beach" || n[2] != "Temple" {
		t.Fatalf("got %v, want [Arena beach Temple]", n)
	}
}

func TestDiscoverStages_KeepsOnlyDefsWithBGdef(t *testing.T) {
	root := t.TempDir()
	os.WriteFile(filepath.Join(root, "a.def"), []byte("[BGDef]\nspr=a.sff\n"), 0o644)
	os.WriteFile(filepath.Join(root, "b.def"), []byte("[Info]\nname=x\n"), 0o644)
	os.WriteFile(filepath.Join(root, "c.txt"), []byte("[BGdef]"), 0o644)
	got, err := DiscoverStages(os.DirFS(root), ".")
	if err != nil {
		t.Fatal(err)
	}
	if n := names(got); len(n) != 1 || n[0] != "a" {
		t.Fatalf("got %v, want [a]", n)
	}
}

func TestDiscoverStages_AHeaderInACommentIsNotAStage(t *testing.T) {
	got, err := DiscoverStages(charFS(map[string]string{
		"stages/notes.def": "; the [BGDef] section goes here\n[Info]\nname = x\n",
		"stages/real.def":  "[BGDef] ; the background\nspr = a.sff\n",
	}), "stages")
	if err != nil {
		t.Fatal(err)
	}
	if n := names(got); len(n) != 1 || n[0] != "real" {
		t.Fatalf("got %v, want [real]", n)
	}
}

// Real stages start with a byte order mark, which hid the first section.
func TestDiscoverStages_AByteOrderMarkDoesNotHideTheName(t *testing.T) {
	got, err := DiscoverStages(charFS(map[string]string{
		"stages/marked.def": "\ufeff[Info]\nname = \"Marked\"\nauthor = \"Someone\"\n[BGDef]\n",
	}), "stages")
	if err != nil {
		t.Fatal(err)
	}
	if got[0].Display != "Marked" || got[0].Author != "Someone" {
		t.Errorf("shown as %q by %q, want Marked by Someone", got[0].Display, got[0].Author)
	}
}

func TestSetupValidate(t *testing.T) {
	for _, tc := range []struct {
		s  Setup
		ok bool
	}{{Setup{Rounds: 3, TimeLimitSeconds: 60}, true}, {Setup{Rounds: 1}, true}, {Setup{Rounds: 2, TimeLimitSeconds: 60}, false}, {Setup{TimeLimitSeconds: 60}, false}, {Setup{Rounds: 3, TimeLimitSeconds: -1}, false}} {
		if err := tc.s.Validate(); (err == nil) != tc.ok {
			t.Errorf("%+v: err=%v, want ok=%v", tc.s, err, tc.ok)
		}
	}
}

func TestRoundTimerTicks(t *testing.T) {
	if got := (Setup{Rounds: 3, TimeLimitSeconds: 99}).RoundTimerTicks(); got != 5940 {
		t.Errorf("99s = %d ticks, want 5940", got)
	}
	if got := (Setup{Rounds: 3}).RoundTimerTicks(); got != UnlimitedTimer {
		t.Errorf("unlimited = %d, want %d", got, UnlimitedTimer)
	}
}

func TestResolveBounds(t *testing.T) {
	own := &stage.Stage{StageBoundaries: stage.StageBoundaries{Left: -50, Right: 80}}
	if b := ResolveBounds(own); b.Left != -50 || b.Right != 80 {
		t.Errorf("valid bounds changed: %+v", b)
	}
	wide := &stage.Stage{BGdef: stage.BGdef{LocalCoordWidth: 640}}
	if b := ResolveBounds(wide); b.Left != -320 || b.Right != 320 {
		t.Errorf("coord fallback = %+v, want +-320", b)
	}
	if b := ResolveBounds(&stage.Stage{}); b.Left != -200 || b.Right != 200 {
		t.Errorf("fixed fallback = %+v, want +-200", b)
	}
}

// defaultStarts are the starts the stage library gives a stage whose
// [PlayerInfo] writes none: players 1 and 2 at -70 and 70 (facing left of the
// centre left to the library's 0, see startFacing), partners 25 further out.
func defaultStarts() stage.PlayerStarts {
	p := stage.PlayerStarts{PartnerSpacing: 25}
	p.Players[0].X, p.Players[1].X = -70, 70
	p.Players[2], p.Players[3] = stage.PlayerStart{X: -95, Facing: 1}, stage.PlayerStart{X: 95, Facing: -1}
	return p
}

// char.go:7743-7758: a round starts a fighter at its stage's pNstartx and
// pNstarty times the stage's localscl (320 over its localcoord width), facing
// pNfacing. The engine's y is up where the stage's is down.
func TestStartingFighters_FollowTheStagesPlayerStarts(t *testing.T) {
	st := &stage.Stage{BGdef: stage.BGdef{LocalCoordWidth: 1280}}
	st.PlayerStarts.Players[0] = stage.PlayerStart{X: -320, Y: 0, Facing: 1}
	st.PlayerStarts.Players[1] = stage.PlayerStart{X: 200, Y: -20, Facing: -1}

	f := StartingFighters(st)

	// 1280 wide: a stage unit is a quarter of a fighter unit.
	if f[0].Position.X != -80 || f[0].Position.Y != 0 || f[0].Facing != match.FacingRight {
		t.Errorf("player 1 starts %+v, want x -80 facing right", f[0])
	}
	if f[1].Position.X != 50 || f[1].Position.Y != 5 || f[1].Facing != match.FacingLeft {
		t.Errorf("player 2 starts %+v, want x 50, 5 up, facing left", f[1])
	}
	if f[0].Health != DefaultHealth || f[0].Side != match.SideP1 || f[1].Side != match.SideP2 {
		t.Errorf("unexpected sides or life: %+v", f)
	}
}

// Recorded in Ikemen GO on a test stage that wrote no p1facing and p2facing: the
// fighters stay at their start whatever they are told to do (facing 0 scales
// every move along x by 0). The engine has no facing 0: the fighters face their
// side's usual way, which the first fixture of a bare stage relies on.
func TestStartingFighters_ALeftOutFacingIsTheSidesUsualOne(t *testing.T) {
	st := &stage.Stage{}
	st.PlayerStarts = defaultStarts()

	f := StartingFighters(st)

	if f[0].Facing != match.FacingRight || f[1].Facing != match.FacingLeft {
		t.Errorf("facings %v %v, want right and left", f[0].Facing, f[1].Facing)
	}
}

// stage.go:1348-1356: a partner starts partnerspacing past the player two places
// before it, which the library resolved; the slot of a member is 2 * member + side.
func TestMatch_ATeamMemberStartsAtItsSlotsPlace(t *testing.T) {
	st := &stage.Stage{}
	st.PlayerStarts = defaultStarts()
	m := &Match{stage: st, teams: [2]Team{simul2, {Mode: mode.TeamTurns}}}

	second := m.memberStart(0, 1, &Fighter{})
	turns := m.memberStart(1, 1, &Fighter{})

	if second.Position.X != -95 || second.Facing != match.FacingRight {
		t.Errorf("simul partner starts %+v, want x -95 facing right", second)
	}
	if turns.Position.X != 70 || turns.Facing != match.FacingLeft {
		t.Errorf("turns member starts %+v, want its side's first, x 70", turns)
	}
}

func loadPair(t *testing.T) (*Fighter, *Fighter) {
	t.Helper()
	a, err := LoadFighter(os.DirFS(content), "chars/fighter/fighter.def")
	if err != nil {
		t.Fatal(err)
	}
	b, err := LoadFighter(os.DirFS(content), "chars/rival/rival.def")
	if err != nil {
		t.Fatal(err)
	}
	return a, b
}

func closeStage() *stage.Stage {
	st := &stage.Stage{StageBoundaries: stage.StageBoundaries{Left: -6, Right: 6}}
	st.PlayerStarts.Players[0] = stage.PlayerStart{X: -6, Facing: 1}
	st.PlayerStarts.Players[1] = stage.PlayerStart{X: 6, Facing: -1}
	return st
}

// tapA presses "a" on even ticks and releases it on odd ones: engine reads a
// held button as one press, as Ikemen GO does (input.go:2621-2625), so
// repeated attacks need repeated presses.
func tapA(tick int) input.TickInput {
	if tick%2 == 1 {
		return input.TickInput{}
	}
	return input.TickInput{Buttons: map[string]bool{"a": true}}
}

func TestLoadFighter_ReadsCharacterCommandsAndSpritePath(t *testing.T) {
	a, _ := loadPair(t)
	if a.Char.Name != "fighter" || len(a.Cmd.Commands) == 0 || filepath.Base(a.SffPath) != "fighter.sff" {
		t.Errorf("unexpected fighter: name=%q cmds=%d sff=%q", a.Char.Name, len(a.Cmd.Commands), a.SffPath)
	}
}

func TestLoadFighter_MissingDefIsError(t *testing.T) {
	if _, err := LoadFighter(os.DirFS(t.TempDir()), "x.def"); err == nil {
		t.Fatal("want an error")
	}
}

func TestMatch_TappingAttackKOsOpponentAndEndsBestOfOne(t *testing.T) {
	a, b := loadPair(t)
	m, err := NewMatch(a, b, closeStage(), Setup{Rounds: 1, TimeLimitSeconds: 0})
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2000 && !m.RoundEnded(); i++ {
		if err := m.Step([2]input.TickInput{tapA(i), {}}); err != nil {
			t.Fatal(err)
		}
	}
	if m.LastRound.Outcome != round.OutcomeKO || m.LastRound.Winner != match.SideP1 {
		t.Fatalf("round = %+v, want P1 KO", m.LastRound)
	}
	if got := m.State.Fighters[match.SideP2].Health; got > 0 {
		t.Errorf("loser health = %d, want <= 0", got)
	}
	if !m.Over || m.Winner != match.SideP1 || m.Progress().Wins[0] != 1 {
		t.Errorf("over=%v winner=%v progress=%+v", m.Over, m.Winner, m.Progress())
	}
	if err := m.Step([2]input.TickInput{}); err == nil {
		t.Error("stepping a finished match must fail")
	}
	if err := m.NextRound(); err == nil {
		t.Error("NextRound on a finished match must fail")
	}
}

func TestMatch_NextRoundResetsHealthAndPositions(t *testing.T) {
	a, b := loadPair(t)
	m, _ := NewMatch(a, b, closeStage(), Setup{Rounds: 3, TimeLimitSeconds: 0})
	for i := 0; i < 2000 && !m.RoundEnded(); i++ {
		m.Step([2]input.TickInput{tapA(i), {}})
	}
	if m.Over {
		t.Fatal("best of 3 must not be over after one round")
	}
	if err := m.NextRound(); err != nil {
		t.Fatal(err)
	}
	if m.State.Round != 2 || m.State.Fighters[1].Health != DefaultHealth || m.RoundEnded() {
		t.Errorf("round not reset: %+v ended=%v", m.State, m.RoundEnded())
	}
	if m.Progress().Wins[0] != 1 {
		t.Errorf("round win lost on reset: %+v", m.Progress())
	}
}

func TestMatch_TimeoutWithEqualHealthIsDraw(t *testing.T) {
	a, b := loadPair(t)
	m, _ := NewMatch(a, b, closeStage(), Setup{Rounds: 1, TimeLimitSeconds: 1})
	for i := 0; i < 200 && !m.RoundEnded(); i++ {
		m.Step([2]input.TickInput{})
	}
	if m.LastRound.Outcome != round.OutcomeTimeoutDraw || m.Over {
		t.Errorf("round=%+v over=%v, want draw and not over", m.LastRound, m.Over)
	}
}

func TestNewMatch_RejectsBadInput(t *testing.T) {
	a, b := loadPair(t)
	if _, err := NewMatch(a, b, closeStage(), Setup{Rounds: 2}); err == nil {
		t.Error("even rounds must be rejected")
	}
	if _, err := NewMatch(nil, b, closeStage(), Setup{Rounds: 1}); err == nil {
		t.Error("missing fighter must be rejected")
	}
}

// newTitleFlow is a flow over the fixture content with the Versus mode only,
// on the title screen.
func newTitleFlow(t *testing.T) *Flow {
	t.Helper()
	fsys := os.DirFS(content)
	chars, _ := DiscoverCharacters(fsys, "chars")
	stages, _ := DiscoverStages(fsys, "stages")
	return NewFlow(fsys, chars, stages, DefaultLoader(fsys), []mode.Mode{versusMode(t)})
}

// newTestFlow is newTitleFlow already inside the Versus mode.
func newTestFlow(t *testing.T) *Flow { return inMode(t, newTitleFlow(t)) }

// inMode walks a flow from the title through the main menu into the mode under
// the menu cursor.
func inMode(t *testing.T, f *Flow) *Flow {
	t.Helper()
	f.Navigate(NavConfirm) // title -> main menu
	f.Navigate(NavConfirm) // the mode
	if f.Screen == ScreenTitle || f.Screen == ScreenMainMenu {
		t.Fatalf("screen = %v, want inside the mode", f.Screen)
	}
	return f
}

func versusMode(t *testing.T) mode.Mode { return builtInMode(t, "versus") }

// builtInMode is the built-in mode with the given id.
func builtInMode(t *testing.T, id string) mode.Mode {
	t.Helper()
	builtins, err := mode.BuiltIn()
	if err != nil {
		t.Fatal(err)
	}
	i := slices.IndexFunc(builtins, func(m mode.Mode) bool { return m.ID == id })
	if i < 0 {
		t.Fatalf("no built-in mode %q", id)
	}
	return builtins[i]
}

func TestFlow_FullPathSelectionToResultAndRematch(t *testing.T) {
	f := newTestFlow(t)
	if f.Screen != ScreenSelect {
		t.Fatalf("start screen = %v", f.Screen)
	}
	f.Navigate(NavConfirm) // P1 picks fighter
	f.Navigate(NavRight)
	f.Navigate(NavConfirm) // P2 picks rival
	if f.Screen != ScreenStage || f.Picks != [2]int{0, 1} {
		t.Fatalf("screen=%v picks=%v", f.Screen, f.Picks)
	}
	f.Navigate(NavConfirm)
	if f.Screen != ScreenSetup {
		t.Fatalf("screen = %v, want setup", f.Screen)
	}
	f.Navigate(NavUp) // player 2 row
	f.Navigate(NavUp) // time row
	f.Navigate(NavUp) // rounds row
	f.Navigate(NavLeft)
	if got := f.Setup(); got.Rounds != 1 {
		t.Fatalf("setup = %+v, want 1 round", got)
	}
	f.SetupRow = SetupRowStart
	f.Navigate(NavConfirm)
	f.Navigate(NavConfirm) // VS screen
	if f.Screen != ScreenMatch || f.Match == nil {
		t.Fatalf("screen=%v msg=%q", f.Screen, f.Message)
	}
	// Shrink the stage so the fixture fighters can reach each other.
	f.Match, _ = NewMatch(f.Fighters[0], f.Fighters[1], closeStage(), f.Setup())
	for i := 0; i < 5000 && f.Screen == ScreenMatch; i++ {
		f.Tick([2]input.TickInput{tapA(i), {}})
	}
	if f.Screen != ScreenResult || f.ResultWinner != match.SideP1 {
		t.Fatalf("screen=%v winner=%v", f.Screen, f.ResultWinner)
	}
	f.Navigate(NavConfirm) // rematch
	if f.Screen != ScreenMatch || f.Match.State.Round != 1 || f.Match.Progress().RoundsPlayed != 0 {
		t.Errorf("rematch did not start fresh: screen=%v", f.Screen)
	}
	f.Navigate(NavPause)   // pause
	f.Navigate(NavDown)    // Restart
	f.Navigate(NavDown)    // Character Change
	f.Navigate(NavConfirm) // leave match
	if f.Screen != ScreenSelect || f.Picking != 0 {
		t.Errorf("Character Change should return to selection, got %v", f.Screen)
	}
}

func TestFlow_CursorWrapsAndCancelBacksOut(t *testing.T) {
	f := newTestFlow(t)
	f.Navigate(NavLeft)
	if f.Cursor != 1 {
		t.Errorf("cursor = %d, want wrap to 1", f.Cursor)
	}
	f.Navigate(NavConfirm)
	f.Navigate(NavCancel)
	if f.Picking != 0 || f.Cursor != 1 {
		t.Errorf("cancel in P2 pick: picking=%d cursor=%d", f.Picking, f.Cursor)
	}
	f.Navigate(NavCancel)
	if f.Screen != ScreenMainMenu || f.MenuCursor != 0 || f.Quit {
		t.Errorf("screen=%v menu cursor=%d quit=%v, want the main menu on Versus", f.Screen, f.MenuCursor, f.Quit)
	}
}

func TestFlow_MirrorMatchAllowed(t *testing.T) {
	f := newTestFlow(t)
	f.Navigate(NavConfirm)
	f.Navigate(NavConfirm)
	if f.Picks != [2]int{0, 0} || f.Screen != ScreenStage {
		t.Errorf("picks=%v screen=%v", f.Picks, f.Screen)
	}
}

func TestFlow_EmptyRosterOrStagesShowsError(t *testing.T) {
	f := NewFlow(os.DirFS("."), nil, []Entry{{Name: "s", DefPath: "s.def"}}, DefaultLoader(os.DirFS(".")), []mode.Mode{versusMode(t)})
	if f.Screen != ScreenError || f.Message == "" {
		t.Errorf("no characters: screen=%v", f.Screen)
	}
	f = NewFlow(os.DirFS("."), []Entry{{Name: "c", DefPath: "c.def"}}, nil, DefaultLoader(os.DirFS(".")), []mode.Mode{versusMode(t)})
	if f.Screen != ScreenError {
		t.Errorf("no stages: screen=%v", f.Screen)
	}
	f.Navigate(NavConfirm)
	if !f.Quit {
		t.Error("confirming the error screen should quit")
	}
}

func TestFlow_UnloadableCharacterShowsErrorNamingIt(t *testing.T) {
	f := NewFlow(os.DirFS("."), []Entry{{Name: "ghost", DefPath: "ghost/ghost.def"}}, []Entry{{Name: "s", DefPath: "s.def"}}, DefaultLoader(os.DirFS(".")), []mode.Mode{versusMode(t)})
	inMode(t, f)
	f.Navigate(NavConfirm)
	f.Navigate(NavConfirm)
	f.Navigate(NavConfirm)
	f.SetupRow = SetupRowStart
	f.Navigate(NavConfirm)
	f.Navigate(NavConfirm) // VS screen
	if f.Screen != ScreenError || !contains(f.Message, "ghost") {
		t.Errorf("screen=%v message=%q", f.Screen, f.Message)
	}
}

func TestFlow_TickOutsideMatchIsNoop(t *testing.T) {
	f := newTestFlow(t)
	f.Tick([2]input.TickInput{tapA(0), {}})
	if f.Screen != ScreenSelect {
		t.Errorf("screen changed to %v", f.Screen)
	}
}

func contains(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}

func TestFlow_SetupHasPlayer2ControlRowDefaultingToHuman(t *testing.T) {
	f := newTestFlow(t)
	f.Navigate(NavConfirm)
	f.Navigate(NavConfirm)
	f.Navigate(NavConfirm)
	if f.Screen != ScreenSetup || f.Setup().CPU()[1] {
		t.Fatalf("screen=%v setup=%+v, want setup with a human player 2", f.Screen, f.Setup())
	}
	if f.SetupRow != SetupRowStart {
		t.Fatalf("cursor starts on row %d, want Start (%d)", f.SetupRow, SetupRowStart)
	}
	f.Navigate(NavUp) // player 2 control row
	f.Navigate(NavRight)
	if !f.Setup().CPU()[1] {
		t.Error("Right on the Player 2 row should switch to CPU")
	}
	f.Navigate(NavLeft)
	if f.Setup().CPU()[1] {
		t.Error("Left should switch back to Human")
	}
}

func TestFlow_CPUDrivesPlayer2IgnoringItsKeysAndSurvivesRematch(t *testing.T) {
	f := newTestFlow(t)
	f.Navigate(NavConfirm)
	f.Navigate(NavRight)
	f.Navigate(NavConfirm)
	f.Navigate(NavConfirm)
	f.RoundIdx = 0
	f.SetupRow = SetupRowPlayer2
	f.Navigate(NavRight)
	f.SetupRow = SetupRowStart
	f.Navigate(NavConfirm)
	f.Navigate(NavConfirm) // VS screen
	if f.Screen != ScreenMatch || f.Match == nil {
		t.Fatalf("screen=%v msg=%q", f.Screen, f.Message)
	}
	f.Match, _ = NewMatch(f.Fighters[0], f.Fighters[1], closeStage(), f.Setup())
	heldB := input.TickInput{Buttons: map[string]bool{"b": true}}
	for i := 0; i < 5000 && f.Screen == ScreenMatch; i++ {
		f.Tick([2]input.TickInput{tapA(i), heldB})
	}
	if f.Screen != ScreenResult {
		t.Fatalf("screen=%v, match against the CPU never finished", f.Screen)
	}
	if f.cpus[1] == nil {
		t.Fatal("CPU controller missing during a CPU match")
	}
	f.Navigate(NavConfirm) // rematch keeps the choice
	if f.Screen != ScreenMatch || !f.Setup().CPU()[1] || f.cpus[1] == nil {
		t.Error("rematch must keep the CPU opponent")
	}
}

func TestFlow_HumanMatchLeavesPlayer2InputUntouched(t *testing.T) {
	f := newTestFlow(t)
	f.Navigate(NavConfirm)
	f.Navigate(NavConfirm)
	f.Navigate(NavConfirm)
	f.Navigate(NavConfirm)
	f.Navigate(NavConfirm)
	if f.Screen != ScreenMatch || f.cpus[1] != nil {
		t.Fatalf("screen=%v cpu=%v, want a human-vs-human match", f.Screen, f.cpus[1])
	}
}

func TestFlow_CPUDecisionReplacesPlayer2Keys(t *testing.T) {
	f := newTestFlow(t)
	f.Player2CPU = true
	f.Navigate(NavConfirm)
	f.Navigate(NavConfirm)
	f.Navigate(NavConfirm)
	f.Navigate(NavConfirm)
	f.Navigate(NavConfirm)
	f.Match, _ = NewMatch(f.Fighters[0], f.Fighters[1], closeStage(), f.Setup())
	f.cpus[1] = NewCPU(4, highest) // never presses anything
	f.Tick([2]input.TickInput{{}, {Buttons: map[string]bool{"b": true}, Up: true}})
	if f.cpuIn[1].Buttons["b"] || f.cpuIn[1].Up {
		t.Errorf("CPU input = %+v, want the CPU's (nothing), human keys ignored", f.cpuIn)
	}
}

// countedCPUFlow is a flow in a match against a CPU P2 whose draws are counted
// and always win (it jams up and every button whenever it draws).
func countedCPUFlow(t *testing.T) (*Flow, *int) {
	t.Helper()
	f := newTestFlow(t)
	f.Player2CPU = true
	for range 5 {
		f.Navigate(NavConfirm)
	}
	f.Match, _ = NewMatch(f.Fighters[0], f.Fighters[1], closeStage(), f.Setup())
	draws := 0
	f.cpus[1] = NewCPU(4, func(lo, _ int) int { draws++; return lo })
	return f, &draws
}

// tickToFight ticks f until its round's intro is over.
func tickToFight(t *testing.T, f *Flow) {
	t.Helper()
	for range 1000 {
		if intro, _ := f.Match.Intro(); intro == 0 {
			return
		}
		f.Tick([2]input.TickInput{})
	}
	t.Fatal("the intro never ended")
}

func TestFlow_CPUPressesNothingDuringTheIntro(t *testing.T) {
	f, draws := countedCPUFlow(t)
	if intro, ok := f.Match.Intro(); !ok || intro == 0 {
		t.Fatalf("Intro() = %d, %v, want a round in its intro", intro, ok)
	}
	f.Tick([2]input.TickInput{})
	if in := f.cpuIn[1]; in.Up || in.Buttons["a"] || *draws != 0 {
		t.Errorf("CPU input = %+v after %d draws, want nothing pressed and no draw", in, *draws)
	}
}

func TestFlow_CPUJamsOnceTheFightStarts(t *testing.T) {
	f, draws := countedCPUFlow(t)
	tickToFight(t, f)
	f.Tick([2]input.TickInput{})
	if in := f.cpuIn[1]; !in.Up || !in.Buttons["a"] || *draws == 0 {
		t.Errorf("CPU input = %+v after %d draws, want up and a jammed", in, *draws)
	}
}

func TestFlow_CPURestsAgainWhenTheRoundIsDecided(t *testing.T) {
	f, _ := countedCPUFlow(t)
	tickToFight(t, f)
	f.Tick([2]input.TickInput{})
	f.Match.State.Fighters[0].Health = 0
	for range 10 {
		f.Tick([2]input.TickInput{})
	}
	if intro, _ := f.Match.Intro(); intro == 0 {
		t.Fatal("the round is not decided after P1's KO")
	}
	if in := f.cpuIn[1]; in.Up || in.Buttons["a"] || f.cpus[1].dirTime != 0 {
		t.Errorf("CPU input = %+v, dirTime %d, want everything released", in, f.cpus[1].dirTime)
	}
}

func TestFlow_CPULeavesTheCharactersAIAloneWhenItAssertsNoAIButtonJam(t *testing.T) {
	f, draws := countedCPUFlow(t)
	tickToFight(t, f)
	if err := f.Match.FighterContext(1).Asserted.Set("noaibuttonjam", true); err != nil {
		t.Fatal(err)
	}
	drawsBefore := *draws
	f.Tick([2]input.TickInput{})
	if in := f.cpuIn[1]; in.Up || in.Buttons["a"] || *draws != drawsBefore {
		t.Errorf("CPU input = %+v after %d new draws, want nothing pressed and no draw", in, *draws-drawsBefore)
	}
}
