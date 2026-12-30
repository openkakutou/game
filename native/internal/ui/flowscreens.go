package ui

import (
	"fmt"
	"strconv"

	"github.com/openkakutou/engine/v2/match"
	"github.com/openkakutou/engine/v2/round"
	"github.com/openkakutou/game/native/internal/game"
	"github.com/openkakutou/game/native/internal/mode"
	"github.com/openkakutou/screenpack/view"
)

// PackScreen says which screenpack screen the flow is showing, if any.
type PackScreen uint8

const (
	PackNone PackScreen = iota
	PackTitle
	PackOptions
	PackSelect
	PackStage
	PackPause
	PackMoveList
	PackSetup
	PackVersus
	PackResult
	PackContinue
	PackVictory
	PackError
)

// packScreens maps the flow's screenpack screen names (Flow.PackScreen) to
// the screens drawn here.
var packScreens = map[string]PackScreen{
	"title": PackTitle, "options": PackOptions, "characterSelect": PackSelect,
	"stageSelect": PackStage, "pause": PackPause, "moveList": PackMoveList,
	"matchSetup": PackSetup, "versus": PackVersus, "results": PackResult,
	"continue": PackContinue, "victory": PackVictory, "error": PackError,
}

// PackName is the name of the screenpack f's screen is drawn with: the
// candidate while the appearance screen previews one, else active.
func PackName(f *game.Flow, active string) string {
	if preview := f.PreviewPack(); preview != "" {
		return preview
	}
	return active
}

// Screens turns the flow's state into the draw list of its screenpack screen.
// It keeps the screen clock, and the rows and texts it builds again only when
// what they show changes, so a frame allocates nothing in the steady state.
type Screens struct {
	kind    PackScreen
	sinceMs int // nowMs when the screen appeared
	nowMs   int // nowMs of the last Track
	rows    []Row
	names   []view.Entry // the roster's names, as the screens take them
	teams   []Row        // the team menu's rows
	labels  []string
	setup   setupRows
	result  resultTexts
	count   countdownText
	// pictures are the portraits of the character dialogues.
	pictures dialoguePictures
}

// Track follows the screen f shows at nowMs (a monotonic clock in
// milliseconds): the screen's clock restarts when the screen changes. It
// returns the screen, PackNone for one drawn by the renderer itself. Fill
// calls it; a host calls it on the frames it does not fill.
func (s *Screens) Track(f *game.Flow, nowMs int) PackScreen {
	kind := packScreens[f.PackScreen()]
	s.nowMs = nowMs
	if kind != s.kind {
		s.kind, s.sinceMs = kind, nowMs
	}
	if !ShowsDialogue(f) {
		s.pictures.forget()
	}
	return kind
}

// ElapsedMs is how long the screen has been shown, as of the last Track.
func (s *Screens) ElapsedMs() int { return s.nowMs - s.sinceMs }

// Fill replaces dst with the draw list of the screen f shows at nowMs, laid
// out by l over view; portraits sizes the characters' portraits. A match has the character
// dialogue that plays, under its pause menu; any other screen the renderer draws itself leaves dst empty.
func (s *Screens) Fill(dst *DrawList, l *Layout, f *game.Flow, view View, portraits PortraitSizes, nowMs int) {
	kind := s.Track(f, nowMs)
	ms := s.ElapsedMs()
	dst.Reset()
	if ShowsDialogue(f) {
		s.dialogue(dst, l, f, view)
	}
	switch kind {
	case PackTitle:
		s.title(dst, l, f, view, ms)
	case PackOptions:
		s.options(dst, l, f, view, ms)
	case PackSelect:
		s.charSelect(dst, l, f, view, portraits, ms)
	case PackStage:
		l.StageSelect(dst, view, StageSelectState{Title: "Select a stage", Roster: s.entries(f.Stages), Cells: f.VisibleStages(), Cursor: f.Cursor, ElapsedMs: ms})
	case PackPause:
		s.pause(dst, l, f, view, ms)
	case PackMoveList:
		l.MoveList(dst, view, MoveListState{Title: f.MoveListTitle(), Lines: f.MoveListLines(), Top: f.MoveListTop(), ElapsedMs: ms})
	case PackSetup:
		s.matchSetup(dst, l, f, view, ms)
	case PackVersus:
		versus(dst, l, f, view, portraits, ms)
	case PackResult:
		s.results(dst, l, f, view, portraits, ms)
	case PackContinue:
		s.continueScreen(dst, l, f, view, portraits, ms)
	case PackVictory:
		side := f.RunSide()
		l.Victory(dst, view, VictoryState{
			Side: sideOf(side), Name: charName(f, side), Message: "Congratulations!", Char: f.Picks[side], Portraits: portraits, ElapsedMs: ms,
		})
	case PackError:
		errorScreen(dst, l, f, view, ms)
	}
}

// entries are the names of a roster, in the scratch of s, which the next call
// replaces.
func (s *Screens) entries(roster []game.Entry) []view.Entry {
	s.names = s.names[:0]
	for _, e := range roster {
		s.names = append(s.names, view.Entry{Display: e.Display})
	}
	return s.names
}

// title is the "press start" phase on the game's title, the menu phase on its
// main menu.
func (s *Screens) title(dst *DrawList, l *Layout, f *game.Flow, view View, ms int) {
	state := TitleState{Phase: PhasePressStart, ElapsedMs: ms}
	if f.Screen == game.ScreenMainMenu {
		state.Phase, state.Entries, state.Cursor = PhaseMenu, f.MainMenuItems(), f.MenuCursor
	}
	if f.Screen == game.ScreenBonus {
		state.Phase, state.Entries, state.Cursor = PhaseMenu, f.BonusItems(), f.BonusCursor
	}
	if f.Screen == game.ScreenReplays {
		state.Phase, state.Entries, state.Cursor = PhaseMenu, f.ReplayItems(), f.ReplayCursor
	}
	l.Title(dst, view, state)
}

func (s *Screens) options(dst *DrawList, l *Layout, f *game.Flow, view View, ms int) {
	s.rows = s.rows[:0]
	for _, row := range f.OptionsRows() {
		s.rows = append(s.rows, Row{Label: row.Label, Values: row.Values, Flagged: row.Flagged})
	}
	_, waiting := f.WaitingForBinding()
	l.Options(dst, view, OptionsState{
		Title: f.OptionsTitle(), Rows: s.rows, Cursor: f.OptionsCursor(),
		Controls: f.Screen == game.ScreenOptionsBindings, Column: f.OptionsColumn(), Waiting: waiting,
		Prompt: f.OptionsPrompt(), Notices: f.Settings.Notices(), ElapsedMs: ms,
	})
}

// pause lists the pause menu, titled PAUSE as Ikemen GO's default
// [Pause Menu]; the match stays drawn underneath.
func (s *Screens) pause(dst *DrawList, l *Layout, f *game.Flow, view View, ms int) {
	s.labels = s.labels[:0]
	for _, item := range f.PauseItems() {
		s.labels = append(s.labels, f.PauseLabel(item))
	}
	l.Pause(dst, view, PauseState{Title: "PAUSE", Entries: s.labels, Cursor: f.PauseCursor, ElapsedMs: ms})
}

// setupRows are the setup screen's rows, built again only when the choices
// change (formatting them every frame would allocate).
type setupRows struct {
	built  bool
	choice game.Setup
	hasP2  bool
	rows   []Row
}

func (c *setupRows) update(f *game.Flow) {
	choice, hasP2 := f.Setup(), f.HasPlayer2Row()
	if c.built && choice == c.choice && hasP2 == c.hasP2 {
		return
	}
	c.built, c.choice, c.hasP2 = true, choice, hasP2
	limit := "No limit"
	if choice.TimeLimitSeconds > 0 {
		limit = fmt.Sprintf("%d seconds", choice.TimeLimitSeconds)
	}
	c.rows = append(c.rows[:0],
		Row{Label: "Rounds", Values: [2]string{fmt.Sprintf("best of %d", choice.Rounds)}},
		Row{Label: "Time", Values: [2]string{limit}})
	if hasP2 {
		who := "Human"
		if choice.CPU()[1] {
			who = "CPU"
		}
		c.rows = append(c.rows, Row{Label: "Player 2", Values: [2]string{who}})
	}
	c.rows = append(c.rows, Row{Label: "Start match"})
}

func (s *Screens) matchSetup(dst *DrawList, l *Layout, f *game.Flow, view View, ms int) {
	s.setup.update(f)
	cursor := f.SetupRow
	if !s.setup.hasP2 && cursor > game.SetupRowPlayer2 {
		cursor-- // the player 2 row is not listed
	}
	l.MatchSetup(dst, view, MatchSetupState{Title: "Match setup", Rows: s.setup.rows, Cursor: cursor, ElapsedMs: ms})
}

// selectTitles name the side picking, indexed by side.
var selectTitles = [2]string{"Player 1: select your fighter", "Player 2: select your fighter"}

// teamTitles are the team menu's title for the side's own team and, driven by
// player 1, for the opponent's.
const (
	teamTitle      = "Choose your team"
	teamEnemyTitle = "Choose the opponent's team"
)

// teamLabels are the team menu's entries.
var teamLabels = map[mode.TeamMode]string{
	mode.TeamSingle: "Single", mode.TeamSimul: "Simul", mode.TeamTurns: "Turns", mode.TeamTag: "Tag",
}

// charSelect draws the character select: the sides' cursors, the grid
// scrolled to the picking side's, and the team menu while a side chooses its
// team.
func (s *Screens) charSelect(dst *DrawList, l *Layout, f *game.Flow, view View, portraits PortraitSizes, ms int) {
	var sides [2]SideSelect
	for i, c := range f.SelectCursors() {
		sides[i] = SideSelect{Shown: c.Shown, Cursor: c.Cursor, Team: Members{Roster: c.Members, Count: c.Team}}
	}
	l.CharacterSelect(dst, view, SelectState{
		Title: selectTitles[f.Picking], Roster: s.entries(f.Chars), Cells: f.VisibleChars(), Sides: sides, Focus: f.Cursor,
		TeamMenu: s.teamMenu(f), Portraits: portraits, ElapsedMs: ms,
	})
}

// teamMenu is the state of the team menu f shows, closed when it shows none.
func (s *Screens) teamMenu(f *game.Flow) TeamMenuState {
	if !f.TeamMenuOpen() {
		return TeamMenuState{}
	}
	s.teams = s.teams[:0]
	for _, m := range f.TeamChoices() {
		s.teams = append(s.teams, Row{Label: teamLabels[m]})
	}
	title := teamTitle
	if f.TeamMenuEnemy() {
		title = teamEnemyTitle
	}
	return TeamMenuState{
		Open: true, Side: f.Picking, Enemy: f.TeamMenuEnemy(), Title: title, Rows: s.teams,
		Cursor: f.TeamCursor, Counted: f.TeamCounted(), Count: f.TeamCount,
	}
}

// charName is the name of the character side picked, "" before any pick.
func charName(f *game.Flow, side int) string {
	pick := f.Picks[side]
	if pick >= len(f.Chars) {
		return ""
	}
	if f.Chars[pick].Display == "" {
		return f.Chars[pick].Name
	}
	return f.Chars[pick].Display
}

// teamOf is the members of side's team, none for a side of one.
func teamOf(f *game.Flow, side int) Members {
	size := f.Teams[side].Size
	if size < 2 {
		return Members{}
	}
	m := Members{Count: size}
	for i := range size {
		m.Roster[i] = f.Member(side, i)
	}
	return m
}

func versus(dst *DrawList, l *Layout, f *game.Flow, view View, portraits PortraitSizes, ms int) {
	stage := ""
	if f.StageNo < len(f.Stages) {
		stage = f.Stages[f.StageNo].Display
	}
	l.Versus(dst, view, VersusState{
		P1: charName(f, 0), P2: charName(f, 1), Stage: stage,
		P1Char: f.Picks[0], P2Char: f.Picks[1], Teams: [2]Members{teamOf(f, 0), teamOf(f, 1)},
		Portraits: portraits, ElapsedMs: ms,
	})
}

// resultTexts are the result screen's texts, built again only when the
// match's outcome changes.
type resultTexts struct {
	built          bool
	winner         match.Side
	wins           [2]int
	runWins        int
	inRun          bool
	time           game.RunTime
	timed          bool
	message, score string
}

// update builds the texts again when what they show changed: the winner and
// the rounds won, at the end of an endless run the fights won, or, at the
// end of a timed run, its time and the best one.
func (c *resultTexts) update(f *game.Flow) {
	wins := f.Match.Progress().Wins
	runWins, inRun := f.RunWins()
	time, timed := f.RunTime()
	if c.built && c.winner == f.ResultWinner && c.wins == wins && c.runWins == runWins && c.inRun == inRun && c.time == time && c.timed == timed {
		return
	}
	c.built, c.winner, c.wins, c.runWins, c.inRun, c.time, c.timed = true, f.ResultWinner, wins, runWins, inRun, time, timed
	if timed {
		c.message, c.score = "Clear time "+game.FormatRunTime(time.Ticks), bestTime(time)
		return
	}
	if inRun {
		c.message, c.score = "Survival over", fightsWon(runWins)
		return
	}
	c.message = "Draw game"
	if f.ResultWinner != round.NoWinner {
		c.message = fmt.Sprintf("Player %d wins", int(f.ResultWinner)+1)
	}
	c.score = fmt.Sprintf("%d - %d", wins[0], wins[1])
}

// bestTime is the line under a timed run's clear time: the character's best
// time, or that the run just set it.
func bestTime(t game.RunTime) string {
	if t.NewBest {
		return "New best time!"
	}
	return "Best " + game.FormatRunTime(t.Best)
}

// fightsWon is the count of fights won an endless run ends with.
func fightsWon(n int) string {
	if n == 1 {
		return "1 win"
	}
	return fmt.Sprintf("%d wins", n)
}

func (s *Screens) results(dst *DrawList, l *Layout, f *game.Flow, view View, portraits PortraitSizes, ms int) {
	s.result.update(f)
	state := ResultsState{
		Side: sideOf(int(f.ResultWinner)), Message: s.result.message, Score: s.result.score,
		Entries: f.ResultItems(), Cursor: f.ResultCursor, ElapsedMs: ms,
	}
	if f.ResultWinner != round.NoWinner {
		state.Winner, state.WinnerChar, state.Portraits = charName(f, int(f.ResultWinner)), f.Picks[f.ResultWinner], portraits
	}
	l.Results(dst, view, state)
}

// countdownText is the continue screen's seconds as text, built again only
// when the second changes.
type countdownText struct {
	seconds int
	text    string
}

func (c *countdownText) update(seconds int) {
	if c.text != "" && c.seconds == seconds {
		return
	}
	c.seconds, c.text = seconds, strconv.Itoa(seconds)
}

// continueScreen shows the player's character, the question, the seconds left
// and Yes and No.
func (s *Screens) continueScreen(dst *DrawList, l *Layout, f *game.Flow, view View, portraits PortraitSizes, ms int) {
	s.count.update(f.ContinueSeconds())
	side := f.RunSide()
	l.Continue(dst, view, ContinueState{
		Side: sideOf(side), Message: "Continue?", Countdown: s.count.text, Char: f.Picks[side], Portraits: portraits,
		Entries: f.ContinueItems(), Cursor: f.ContinueCursor, ElapsedMs: ms,
	})
}

const errorTitle = "Something went wrong"

// errorScreen says what went wrong and what Enter does: quit, or back to the
// main menu for an error a mode caused.
func errorScreen(dst *DrawList, l *Layout, f *game.Flow, view View, ms int) {
	hint := "Press Enter to quit"
	if f.ErrorReturnsToMenu() {
		hint = "Press Enter to return to the main menu"
	}
	l.Error(dst, view, ErrorState{Title: errorTitle, Message: f.Message, Hint: hint, ElapsedMs: ms})
}

// sideOf is the side of a side's index: 0 is player 1, 1 is player 2, anything
// else none.
func sideOf(side int) Side {
	switch side {
	case 0:
		return Player1
	case 1:
		return Player2
	}
	return NoSide
}
