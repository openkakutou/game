package game

import (
	"fmt"
	"github.com/openkakutou/engine/v2/round"
	sharedlifebar "github.com/openkakutou/lifebar"
	"io/fs"
	"math"
	"math/rand/v2"
	"path"
	"slices"
	"time"

	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/engine/v2/match"
	"github.com/openkakutou/game/native/internal/lifebar"
	"github.com/openkakutou/game/native/internal/mode"
	"github.com/openkakutou/stage"
)

// Screen identifies which screen the game is showing.
type Screen int

// The game's screens, in flow order. ScreenError is shown when content cannot
// be loaded or the mode asks for something not supported yet.
const (
	ScreenTitle    Screen = iota
	ScreenMainMenu        // the installed modes, then Quit
	ScreenSelect          // the sides of a characterSelect step pick a character
	ScreenStage           // pick a stage
	ScreenSetup           // rounds and time limit
	ScreenVersus          // both picked characters, before the match
	ScreenMatch
	ScreenResult
	ScreenContinue        // after a lost ladder fight: a countdown, then retry or game over
	ScreenVictory         // after the last ladder opponent
	ScreenOptions         // the settings concerns: Gameplay, Audio, Video, Controls, Appearance, Back
	ScreenOptionsGameplay // the rows of one concern, in Concern order
	ScreenOptionsAudio
	ScreenOptionsVideo
	ScreenOptionsControls   // Player 1, Player 2, Reset to defaults, Back
	ScreenOptionsBindings   // one player's actions with their key and button
	ScreenOptionsAppearance // the screenpack and the lifebar, with a preview
	ScreenError
	ScreenBonus   // a bonus games mode's characters, then Back
	ScreenReplays // the saved replays, newest first, then Back
	// ScreenStoryboard plays a character's intro or ending storyboard
	// (Flow.Storyboard).
	ScreenStoryboard
)

// Nav is a menu input, already decoded from keyboard or gamepad.
type Nav int

// Menu inputs.
const (
	NavUp Nav = iota
	NavDown
	NavLeft
	NavRight
	NavConfirm
	NavCancel
	// NavPause is Escape or a controller's start button in a match: it opens
	// and closes the pause menu, and does nothing elsewhere.
	NavPause
)

// Options offered on the setup screen.
var (
	RoundOptions = []int{1, 3, 5}
	// DifficultyOptions are Ikemen GO's AI levels.
	DifficultyOptions = []int{1, 2, 3, 4, 5, 6, 7, 8}
	TimeOptions       = []int{0, 30, 60, 99} // seconds; 0 = no limit
)

// VersusTicks is how long the VS screen shows before the match starts:
// 2 seconds.
const VersusTicks = 2 * TickRateHz

// ContinueTicks is how long the continue screen counts down before the game
// is over: 10 seconds.
const ContinueTicks = 10 * TickRateHz

// Rows of the setup screen.
const (
	SetupRowRounds = iota
	SetupRowTime
	SetupRowPlayer2
	SetupRowStart
	setupRowCount
)

// Loader loads content, by the name of its .def in the content file system;
// replaceable so flow logic is testable.
type Loader struct {
	Fighter func(defName string) (*Fighter, error)
	// TagFighter and TurnsFighter load a member of a Tag team and a fighter
	// of a match with a Turns side (see LoadTagFighter, LoadTurnsFighter).
	TagFighter, TurnsFighter func(defName string) (*Fighter, error)
	Stage                    func(defName string) (*stage.Stage, error)
}

// DefaultLoader reads the content of fsys with the character and stage
// libraries. stateDirs are folders of fsys searched for state files
// (stcommon) a character folder lacks.
func DefaultLoader(fsys fs.FS, stateDirs ...string) Loader {
	return Loader{
		Fighter:      func(defName string) (*Fighter, error) { return LoadFighter(fsys, defName, stateDirs...) },
		TagFighter:   func(defName string) (*Fighter, error) { return LoadTagFighter(fsys, defName, stateDirs...) },
		TurnsFighter: func(defName string) (*Fighter, error) { return LoadTurnsFighter(fsys, defName, stateDirs...) },
		Stage:        func(defName string) (*stage.Stage, error) { return LoadStage(fsys, defName) },
	}
}

// Flow is the screen state machine: title, main menu, then the steps of the
// chosen mode's flow.
type Flow struct {
	Chars, Stages []Entry
	// charView and stageView are the roster indexes the mode's select
	// screens show (see VisibleChars, VisibleStages).
	charView, stageView []int
	Loader              Loader
	// Held are the players' held inputs of the last TickAll, one per player
	// (Players); the maps are the host's, valid until its next read. Nothing
	// plays players 3 and 4 yet, the co-op modes will.
	Held [Players]input.TickInput
	// Pads says which of players 3 and 4 have a controller: the host sets
	// it. Players 1 and 2 always have a device, see HasDevice.
	Pads [Players]bool
	// MaxPowerMode is -maxpowermode, applied to every match of the run.
	MaxPowerMode bool
	// ClsnDisplay shows every fighter's Clsn boxes in a match (Ctrl+C, or
	// -clsn at start); the renderer reads it, the host toggles it.
	ClsnDisplay bool
	// HideLifebars is -togglelifebars: matches show no life or power bars.
	HideLifebars bool
	// RunAILevel is -ailevel: the CPU level of this run, 0 for the
	// Difficulty setting.
	RunAILevel int
	// CommonSounds is common/common.snd, read by F-prefixed PlaySnd cues.
	CommonSounds *CommonSounds
	// Settings are the persisted settings; the host replaces the defaults
	// with LoadSettings' result.
	Settings *Settings
	options  optionsState
	// Modes are the installed modes, in main menu order; Mode is the one being
	// played.
	Modes []mode.Mode
	Mode  mode.Mode
	// MenuCursor is the highlighted main menu item: a mode's index in Modes,
	// then len(Modes) for Options and len(Modes)+1 for Quit.
	MenuCursor int
	// BonusCursor is the highlighted BonusItems entry; bonusMenu are the
	// roster indexes of the bonus mode's characters and bonusLabels their
	// names, then Back.
	BonusCursor int
	bonusMenu   []int
	bonusLabels []string
	menuLabels  []string // mode names, then "Replays", "Options" and "Quit" (see MainMenuItems)
	// Replays are the saved replays; the host replaces them with the files
	// of the game folder. Now is the clock their names are made with.
	Replays *Replays
	Now     func() time.Time
	// ReplayCursor is the highlighted ReplayItems entry; replayList and
	// replayLabels are the replays the menu was opened with and their names,
	// then Back; inReplays is set from the replays menu until the main menu.
	ReplayCursor int
	replayList   []ReplayFile
	replayLabels []string
	inReplays    bool
	// rec records the running match's inputs; nil when the match is not
	// recorded (a replay, Training). replay feeds a replayed match.
	rec    *tape
	replay *replayPlayer
	// Demo is the title's attract mode; the host sets it from the screenpack.
	// idleTicks is how long the title was left alone, inDemo is set while the
	// demo match plays and demoLeft is what is left of its time.
	Demo      Demo
	idleTicks int
	inDemo    bool
	demoLeft  int
	// Step is the index in Mode.Flow of the step being shown.
	Step int
	// Rand returns a random number in [0, n) for n > 0: the ladder's draw,
	// each fight's stage and the CPUs' jams. The host seeds it from the clock
	// (SeedRandom).
	Rand func(n int) int
	// randSeed is the seed of the next match's fighters (Setup.Seed), Ikemen
	// GO's sys.randseed: it runs on with every match played.
	randSeed int32
	// ladder is the roster indexes of the fights of the ladder being played,
	// ladderPos the one in progress; ladder is nil until the player's pick has
	// been made (see ensureLadder).
	ladder    []int
	ladderPos int
	// aiRamp is the CPU level of each fight of the ladder, by match number
	// less one (see extendAIRamp); nil in a mode without an AI ramp.
	aiRamp []float64
	// runWins counts the fights won in an endless run (see RunWins).
	runWins int
	// carriedLife is the life each member of side 1, by slot, starts the next
	// fight of a run with, under the persistLife rule; 0 starts it at full
	// life.
	carriedLife [match.MaxPlayers]int
	// runTicks is the fight time of the run so far, under the recordTime
	// rule; newBest is whether the cleared run beat the character's best.
	runTicks int
	newBest  bool
	// Records are the best run times; the host replaces them with the saved
	// ones.
	Records *Records
	// ContinueCursor is the highlighted ContinueItems entry; continueTicks
	// counts down the continue screen.
	ContinueCursor int
	continueTicks  int
	// VictoryTicks is how long the victory screen shows (the screenpack's
	// durationMs), victoryTicks what is left of it.
	VictoryTicks int
	victoryTicks int

	Screen Screen
	// Picking is which player is choosing a character (0 or 1); pickPos is
	// its position in the characterSelect step's sides.
	Picking int
	pickPos int
	// Cursor is the highlighted cell of the select screen being shown: a
	// position in VisibleChars or VisibleStages.
	Cursor int
	// GridColumns is how many cells a row of the character select grid has
	// (the screenpack's); 0 means a single row of every character.
	GridColumns int
	// RandomCell adds a cell after the characters that picks one of them at
	// random (the screenpack's grid random element).
	RandomCell bool
	Picks      [2]int // chosen roster indexes: each side's leader, see Member
	// Teams are the sides' teams; a side that does not choose one is Single.
	Teams [2]Team
	mates [2][match.MaxTeamSize - 1]int // the members after the leader
	// TeamHidden are the team modes the screenpack's team menu hides, by side.
	TeamHidden [2][]mode.TeamMode
	// TeamOrder are the team modes the screenpack's team menu lists first, by side.
	TeamOrder [2][]mode.TeamMode
	// TeamCursor is the highlighted entry of TeamChoices and TeamCount the
	// number of fighters it is set to, while the team menu is open.
	TeamCursor, TeamCount int
	teamMenu              bool
	teamChoices           []mode.TeamMode
	// member is the team member the picking side is choosing, 0 for the leader.
	member  int
	StageNo int

	// RoundIdx and TimeIdx index roundOpts and timeOpts: RoundOptions and
	// TimeOptions plus the rules' own value when they lack it.
	RoundIdx, TimeIdx int
	roundOpts         []int
	timeOpts          []int
	SetupRow          int // a SetupRow* constant
	Player2CPU        bool

	Fighters [2]*Fighter
	Stage    *stage.Stage
	// StageDefPath is the name of the chosen stage's .def, to find its sprite sheet.
	StageDefPath string
	// FS is the content: the game folder, where a stage looks for files not
	// found beside its .def.
	FS fs.FS
	// Lifebar is the HUD's lifebar; nil keeps the built-in bars.
	Lifebar *HUDLifebar
	// Announcer paces the lifebar's round, fight and KO calls.
	Announcer Announcer
	// Combos are each side's lifebar combo counter.
	Combos [2]ComboCounter
	// callSounds is the buffer of the lifebar calls' sounds.
	callSounds []sharedlifebar.SoundRef
	// Lifebars are the usable folders of lifebars/ and Packs the installed
	// screenpacks' names, which Options > Appearance offers.
	Lifebars []lifebar.Entry
	Packs    []string
	Match    *Match
	// Storyboard is the storyboard playing on ScreenStoryboard.
	Storyboard *StoryboardPlayer
	cpus       [match.MaxPlayers]*CPU // drive the slots the match gives to the CPU
	cpuIn      [match.MaxPlayers]input.TickInput
	// quick is the setup of a quick versus match started from the command
	// line: no menus before it, and the game quits when it ends.
	quick *Setup
	// musicFrom/musicPath memoize Music's resolved path (see Music).
	musicFrom [2]string
	musicPath string
	// versusTicks counts down while the VS screen shows.
	versusTicks int
	// ResultWinner is the match winner shown on the result screen.
	ResultWinner match.Side
	// menuCues are the menu sounds not yet drained by the host.
	menuCues []MenuCue
	// ResultCursor is the highlighted entry of ResultItems.
	ResultCursor int
	// Message is the error text shown on ScreenError.
	Message string
	// Paused is set while the pause menu is open over the match; the
	// simulation does not advance.
	Paused bool
	// PauseCursor is the highlighted PauseItems entry.
	PauseCursor int
	// pauseItems are the current mode's pause entries (see pauseItemsOf).
	pauseItems []PauseItem
	// Dummy is the training dummy's setting, set from the pause menu.
	Dummy Dummy
	// pauser is the side of the player who opened the pause menu, whose
	// character the move list shows first; actor is the player whose input is
	// being handled.
	pauser, actor int
	moveList      moveListState
	// MoveListWindow is how many lines the move list shows at once (the
	// screenpack's visibleLines), which bounds its scrolling.
	MoveListWindow int
	// lastChars/lastStage are what the running match was started with, for
	// Restart.
	lastChars [2]Entry
	// lastPalettes are the palettes the running match's fighters wear, by side
	// and member, for its replay.
	lastPalettes [2][]int
	// quickPalettes are the palettes quick versus gave its two players, for the
	// match it is about to start.
	quickPalettes [2]int
	// palButtons are the select buttons (1 to 6: a, b, c, x, y, z) each side's
	// members were confirmed with, 0 for a confirmation without one; palButton
	// is the one being pressed.
	palButtons [2][match.MaxTeamSize]int
	palButton  int
	// mateDefs are the .def files of the members after each side's first,
	// by sheet (SlotOf) less two, "" for none.
	mateDefs  [match.MaxPlayers - 2]string
	lastStage Entry
	// Quit is set when the player asks to leave the game.
	Quit bool
	// OmitQuit leaves Quit out of the main menu, OmitControls the Controls
	// page and OmitVideo the Video page out of Options: a host that cannot
	// quit, rebind or set the window sets them.
	OmitQuit, OmitControls, OmitVideo bool
}

// NewFlow starts on the title screen, over the content fsys, offering modes
// in the main menu. An empty roster or stage list goes straight to an error
// screen instead of an unusable menu.
func NewFlow(fsys fs.FS, chars, stages []Entry, l Loader, modes []mode.Mode) *Flow {
	// A bonus mode that lists no installed character is left out of the
	// main menu (Ikemen GO skips the bonus games without bonus characters,
	// main.lua:3104 @ 54d4148a).
	modes = slices.DeleteFunc(slices.Clone(modes), func(m mode.Mode) bool {
		return m.Rules.Bonus && len(allowedIndexes(chars, m.Rules.Roster.Characters.Opponents)) == 0
	})
	f := &Flow{FS: fsys, Chars: chars, Stages: stages, Loader: l, Modes: modes, Settings: NewSettings(), Records: NewRecords(), Replays: NewReplays(), Now: time.Now, CommonSounds: NewCommonSounds(fsys)}
	for _, m := range modes {
		f.menuLabels = append(f.menuLabels, m.Name)
	}
	f.menuLabels = append(f.menuLabels, "Replays", "Options", "Quit")
	switch {
	case len(chars) == 0:
		f.fail("No characters found. Put character folders in the characters folder.")
	case len(stages) == 0:
		f.fail("No stages found. Put stage .def files in the stages folder.")
	default:
		f.Screen = ScreenTitle
	}
	return f
}

// SeedRandom seeds the flow's random draws (Rand) and those of the fighters of
// its matches. A host gives it the clock once, when the game starts, as Ikemen
// GO does (system.go:189), or a fixed value for matches that must repeat.
func (f *Flow) SeedRandom(seed uint64) {
	f.Rand = rand.New(rand.NewPCG(seed, 0)).IntN
	f.randSeed = int32(seed)
}

// MainMenuItems are the main menu's labels: each mode's name, then Replays, Options
// and, unless OmitQuit, Quit.
func (f *Flow) MainMenuItems() []string {
	if f.OmitQuit {
		return f.menuLabels[:len(f.menuLabels)-1]
	}
	return f.menuLabels
}

// enterMode starts the mode Modes[i] afresh, at its first step.
func (f *Flow) enterMode(i int) {
	if !f.setMode(i) {
		return
	}
	m := f.Mode
	if m.Rules.Bonus {
		f.bonusMenu = f.OpponentPool()
		f.bonusLabels = f.bonusLabels[:0]
		for _, i := range f.bonusMenu {
			f.bonusLabels = append(f.bonusLabels, f.Chars[i].Name)
		}
		f.bonusLabels = append(f.bonusLabels, "Back")
		f.BonusCursor, f.Screen = 0, ScreenBonus
		return
	}
	f.enter(0, false)
}

// setMode makes Modes[i] the mode being played, with its options, rosters
// and picks reset; false when it cannot be played, the error screen then
// showing why.
func (f *Flow) setMode(i int) bool {
	m := f.Modes[i]
	f.Mode, f.MenuCursor = m, i
	rounds, timeLimit := m.Rules.Rounds, m.Rules.TimeLimitSeconds
	if hasMatchSetup(m) {
		rounds, timeLimit = f.Settings.Gameplay.Rounds, f.Settings.Gameplay.TimeLimitSeconds
	}
	f.roundOpts = withOption(RoundOptions, rounds)
	f.timeOpts = withOption(TimeOptions, timeLimit)
	f.RoundIdx = slices.Index(f.roundOpts, rounds)
	f.TimeIdx = slices.Index(f.timeOpts, timeLimit)
	f.Player2CPU = false
	f.Match, f.Paused, f.ladder = nil, false, nil
	f.pauseItems, f.Dummy = pauseItemsOf(m), DummyStand
	f.applyRoster()
	msg := f.emptyRosterMessage()
	if msg != "" {
		f.fail(msg)
		return false
	}
	// A side that never picks, or a flow without stage select, plays the
	// first visible entry.
	f.Picks, f.StageNo = [2]int{f.charView[0], f.charView[0]}, f.stageView[0]
	f.Teams = [2]Team{singleTeam, singleTeam}
	if len(m.Flow) == 0 {
		f.fail("The game mode has no screens.")
		return false
	}
	return true
}

// hasMatchSetup is whether m's flow has a matchSetup step, whose preselected
// values are the gameplay settings; a mode without one keeps its rules.
func hasMatchSetup(m mode.Mode) bool {
	return slices.ContainsFunc(m.Flow, func(s mode.Step) bool { return s.Screen == mode.ScreenMatchSetup })
}

// ErrorReturnsToMenu is true when the error screen came from a mode the
// player chose from the main menu: leaving it goes back there. Errors before
// any mode (content missing) and in quick versus quit.
func (f *Flow) ErrorReturnsToMenu() bool {
	return f.quick == nil && (f.Mode.ID != "" || f.inReplays)
}

// toMenu leaves the mode being played for the menu it was chosen from: the
// main menu, its cursor on the mode, or a bonus mode's menu.
func (f *Flow) toMenu() {
	if f.Mode.Rules.Bonus && f.quick == nil {
		f.Match, f.Paused = nil, false
		f.Screen = ScreenBonus
		return
	}
	f.toMainMenu()
}

// toMainMenu shows the main menu, its cursor on the mode being played.
func (f *Flow) toMainMenu() {
	f.Match, f.Paused, f.inReplays = nil, false, false
	f.Screen = ScreenMainMenu
}

// BonusItems are the entries of the bonus menu: each bonus character's name,
// then Back.
func (f *Flow) BonusItems() []string { return f.bonusLabels }

// navBonus moves over the bonus menu; confirming a character has the player
// pick a fighter to fight it (Ikemen GO's bonus item forces it as player 2,
// main.lua:2217-2233 @ 54d4148a).
func (f *Flow) navBonus(n Nav) {
	switch n {
	case NavUp:
		f.BonusCursor = wrap(f.BonusCursor, -1, len(f.bonusLabels))
	case NavDown:
		f.BonusCursor = wrap(f.BonusCursor, 1, len(f.bonusLabels))
	case NavConfirm:
		if f.BonusCursor == len(f.bonusMenu) {
			f.toMainMenu()
			return
		}
		f.Picks[1] = f.bonusMenu[f.BonusCursor]
		f.drawStage()
		f.enter(0, false)
	case NavCancel:
		f.toMainMenu()
	}
}

func (f *Flow) navTitle(n Nav) {
	f.idleTicks = 0
	switch n {
	case NavConfirm, NavPause:
		f.toMainMenu()
	case NavCancel:
		f.Quit = true
	}
}

func (f *Flow) navMainMenu(n Nav) {
	switch n {
	case NavUp:
		f.MenuCursor = wrap(f.MenuCursor, -1, len(f.MainMenuItems()))
	case NavDown:
		f.MenuCursor = wrap(f.MenuCursor, 1, len(f.MainMenuItems()))
	case NavConfirm:
		switch f.MenuCursor {
		case len(f.Modes):
			f.ReplayCursor = 0
			f.openReplays()
		case len(f.Modes) + 1:
			f.openOptions(false)
		case len(f.Modes) + 2:
			f.Quit = true
		default:
			f.enterMode(f.MenuCursor)
		}
	case NavCancel:
		f.Screen = ScreenTitle
	}
}

// withOption returns options, with value added in order when it lacks it.
func withOption(options []int, value int) []int {
	if slices.Contains(options, value) {
		return options
	}
	out := append(slices.Clone(options), value)
	slices.Sort(out)
	return out
}

func (f *Flow) fail(msg string) {
	f.Screen, f.Message = ScreenError, msg
	f.cue(SoundError)
}

// HasPlayer2Row is whether the setup screen lets the player choose who plays
// side 2.
// shortcut: side 1 is human unless its control is cpu, a humanOrCpu side 1
// gets no row; upgrade when a mode needs it.
func (f *Flow) HasPlayer2Row() bool {
	return f.Mode.Rules.Sides[1].Control == mode.ControlHumanOrCPU
}

// Setup returns the currently chosen match setup: the setup screen's choices,
// preselected to the rules (which apply as written when the flow has no
// matchSetup step). A cpu side is always CPU-driven, a human side never. A
// quick match and a replayed one keep the setup they were started with.
func (f *Flow) Setup() Setup {
	if f.quick != nil {
		return *f.quick
	}
	if f.replay != nil {
		return f.replay.setup
	}
	cpu := [2]bool{f.cpuSide(0), f.cpuSide(1)}
	setup := Setup{Rounds: f.roundOpts[f.RoundIdx], TimeLimitSeconds: f.timeOpts[f.TimeIdx], Training: f.Mode.Rules.Training, HomeSide: f.Mode.Rules.HomeSide()}
	if f.inDemo {
		setup.HomeSide = demoHomeSide
	}
	if f.Mode.Rules.PersistLife {
		setup.Start[0].Life = f.carriedLife[0]
		for slot := 2; slot < match.MaxPlayers; slot++ {
			setup.MateLife[slot] = f.carriedLife[slot]
		}
	}
	for i, isCPU := range cpu {
		if isCPU {
			setup.AILevel[i] = f.AILevel()
		}
		if isCPU && f.inDemo {
			setup.AILevel[i] = demoAILevel
		}
	}
	return setup
}

func wrap(i, delta, n int) int { return ((i+delta)%n + n) % n }

// navigate applies a menu input to the current screen.
func (f *Flow) navigate(n Nav) {
	if f.inDemo {
		f.endDemo() // any key returns to the title (main.f_demoCancelled)
		return
	}
	switch f.Screen {
	case ScreenTitle:
		f.navTitle(n)
	case ScreenMainMenu:
		f.navMainMenu(n)
	case ScreenBonus:
		f.navBonus(n)
	case ScreenReplays:
		f.navReplays(n)
	case ScreenSelect:
		f.navSelect(n)
	case ScreenStage:
		f.navStage(n)
	case ScreenSetup:
		f.navSetup(n)
	case ScreenVersus:
		f.navVersus(n)
	case ScreenResult:
		f.navResult(n)
	case ScreenContinue:
		f.navContinue(n)
	case ScreenVictory:
		if n == NavConfirm {
			f.leaveVictory()
		}
	case ScreenStoryboard:
		f.Storyboard.Press(n)
	case ScreenOptions:
		f.navOptions(n)
	case ScreenOptionsGameplay, ScreenOptionsAudio, ScreenOptionsVideo, ScreenOptionsControls, ScreenOptionsAppearance:
		f.navConcern(n)
	case ScreenOptionsBindings:
		f.navBindings(n)
	case ScreenError:
		if n != NavCancel && n != NavConfirm {
			return
		}
		if f.inReplays {
			f.replay = nil
			f.openReplays()
			return
		}
		if f.ErrorReturnsToMenu() {
			f.toMainMenu()
			return
		}
		f.Quit = true
	case ScreenMatch:
		f.navMatch(n)
	}
}

// navMatch opens the pause menu on NavPause (Escape, the bound start button),
// then hands it the inputs. Cancel (a pad's B, Backspace) is a fighter's
// button there.
func (f *Flow) navMatch(n Nav) {
	if f.replay != nil {
		if n == NavPause {
			f.endReplay()
		}
		return
	}
	if f.Paused {
		f.navPause(n)
		return
	}
	if n == NavPause {
		f.Paused, f.PauseCursor, f.pauser = true, 0, f.sideOfPlayer(f.actor)
	}
}

// sideIndex is the player index of a characterSelect side name ("p1", "p2").
func sideIndex(side string) int {
	if side == "p2" {
		return 1
	}
	return 0
}

// enter shows step i. returning is set when the player comes back to it with
// cancel, so a characterSelect starts on its last picker instead of its first.
func (f *Flow) enter(i int, returning bool) {
	f.Step = i
	step := f.Mode.Flow[i]
	switch step.Screen {
	case mode.ScreenCharacterSelect:
		if len(step.Sides) == 0 {
			f.fail("The characterSelect screen lists no sides.")
			return
		}
		if !returning {
			f.palButtons = [2][match.MaxTeamSize]int{}
		}
		pos := 0
		if returning {
			pos = len(step.Sides) - 1
		}
		f.Screen, f.ladder = ScreenSelect, nil
		f.setPicker(pos)
		f.Cursor = viewPos(f.charView, f.Picks[f.Picking])
	case mode.ScreenStageSelect:
		f.Screen, f.Cursor = ScreenStage, viewPos(f.stageView, f.StageNo)
	case mode.ScreenMatchSetup:
		f.Screen, f.SetupRow = ScreenSetup, SetupRowStart
	case mode.ScreenVersus:
		if !f.ensureLadder() {
			return
		}
		f.Screen, f.versusTicks = ScreenVersus, VersusTicks
	case mode.ScreenMatch:
		if !f.ensureLadder() {
			return
		}
		f.startMatch()
	case mode.ScreenResults:
		f.Screen, f.ResultCursor = ScreenResult, 0
	case mode.ScreenContinue:
		f.Screen, f.ContinueCursor, f.continueTicks = ScreenContinue, 0, ContinueTicks
	case mode.ScreenVictory:
		f.Screen, f.victoryTicks = ScreenVictory, f.VictoryTicks
	case mode.ScreenIntro:
		f.enterStoryboard(f.introOfSide1())
	case mode.ScreenEnding:
		f.enterStoryboard(f.endingOfSide1())
	default:
		f.fail(fmt.Sprintf("The %s screen is not supported yet.", step.Screen))
	}
}

// setPicker makes the pos-th side of the current characterSelect step pick.
// A side no characterSelect step lists keeps the first visible character.
func (f *Flow) setPicker(pos int) {
	f.pickPos = pos
	f.Picking = sideIndex(f.Mode.Flow[f.Step].Sides[pos])
	f.beginSide()
}

// next shows the step after the current one.
func (f *Flow) next() {
	if f.Step+1 >= len(f.Mode.Flow) {
		f.fail("The game mode has no screen after this one.")
		return
	}
	f.enter(f.Step+1, false)
}

// back shows the previous interactive step, never the VS screen nor the
// match; cancelling the first one shows the main menu.
func (f *Flow) back() {
	for i := f.Step - 1; i >= 0; i-- {
		switch f.Mode.Flow[i].Screen {
		case mode.ScreenCharacterSelect, mode.ScreenStageSelect, mode.ScreenMatchSetup:
			f.enter(i, true)
			return
		}
	}
	f.toMenu()
}

// AILevel is the level a CPU side plays at: in a mode with an AI ramp, the
// level of the ladder's fight in progress (Ikemen GO's t_aiRamp,
// start.lua:255-260 @ 54d4148a), else -ailevel, else the Difficulty setting.
func (f *Flow) AILevel() float64 {
	if f.ladder != nil && f.ladderPos < len(f.aiRamp) {
		return f.aiRamp[f.ladderPos]
	}
	return f.baseAILevel()
}

// SelectCells is the character select's cell count: the visible characters,
// then the random cell when the screenpack draws one.
func (f *Flow) SelectCells() int {
	if f.RandomCell && len(f.charView) > 0 {
		return len(f.charView) + 1
	}
	return len(f.charView)
}

func (f *Flow) navSelect(n Nav) {
	if f.teamMenu {
		f.navTeamMenu(n)
		return
	}
	if n != NavCancel && !f.pickerAccepts(f.actor) {
		return
	}
	if n == NavCancel && !f.cancelAccepts(f.actor) {
		return
	}
	switch n {
	case NavUp, NavDown, NavLeft, NavRight:
		f.Cursor = gridMove(f.Cursor, n, f.GridColumns, f.SelectCells())
	case NavConfirm:
		f.pickMember()
	case NavCancel:
		f.cancelPick()
	}
}

// PaletteButtons are the buttons that confirm a character on the select screen
// and choose its palette, in the order of the palettes they give by default:
// a is 1 ... z is 6 (main.f_btnPalNo, main.lua:36-43 @ 54d4148a).
var PaletteButtons = []string{"a", "b", "c", "x", "y", "z"}

// PressPaletteButton is the press of the attack button name (one of
// PaletteButtons) of player on the character select: it confirms the picking
// side's character as a confirmation does, and chooses its palette. The start
// button held with it, which gives the palettes 7 to 12, is not read. Off the
// character select, and for any other name, it does nothing.
func (f *Flow) PressPaletteButton(name string, player int) {
	button := slices.Index(PaletteButtons, name) + 1
	if button == 0 || f.Screen != ScreenSelect {
		return
	}
	f.palButton = button
	f.NavigateBy(NavConfirm, player)
	f.palButton = 0
}

// pickMember gives the picking side's current member the cell on the cursor,
// then moves to the next member, the next side or the next step.
func (f *Flow) pickMember() {
	roster := 0
	if f.Cursor >= len(f.charView) {
		roster = f.charView[f.Rand(len(f.charView))]
		f.cue(SoundRandom)
	} else {
		roster = f.charView[f.Cursor]
	}
	f.setMember(f.Picking, f.member, roster)
	f.palButtons[f.Picking][f.member] = f.palButton
	f.member++
	if f.member < f.Teams[f.Picking].Size {
		return
	}
	if f.pickPos < len(f.Mode.Flow[f.Step].Sides)-1 {
		f.presetCPUTeam()
		f.setPicker(f.pickPos + 1)
		return
	}
	if f.beginEnemyTeam() {
		return
	}
	f.next()
}

// cancelPick takes back the last member picked; with none left, shows the
// side's team menu if it has one, else cancels the side.
func (f *Flow) cancelPick() {
	switch {
	case f.member > 0:
		f.member--
		f.Cursor = viewPos(f.charView, f.Member(f.Picking, f.member))
	case f.hasTeamMenu():
		f.openTeamMenu()
	default:
		f.cancelSide()
	}
}

// cancelSide goes back to the previous side of the step, else to the previous
// screen.
func (f *Flow) cancelSide() {
	if f.enemyMenu() {
		f.leaveEnemyMenu()
		return
	}
	if f.pickPos > 0 {
		f.setPicker(f.pickPos - 1)
		f.Cursor = viewPos(f.charView, f.Picks[f.Picking])
		return
	}
	f.back()
}

func (f *Flow) navStage(n Nav) {
	switch n {
	case NavUp, NavLeft:
		f.Cursor = wrap(f.Cursor, -1, len(f.stageView))
	case NavDown, NavRight:
		f.Cursor = wrap(f.Cursor, 1, len(f.stageView))
	case NavConfirm:
		f.StageNo = f.stageView[f.Cursor]
		f.next()
	case NavCancel:
		f.back()
	}
}

// moveRow moves the setup cursor, skipping the player 2 row when it is not
// offered.
func (f *Flow) moveRow(delta int) {
	f.SetupRow = wrap(f.SetupRow, delta, setupRowCount)
	if f.SetupRow == SetupRowPlayer2 && !f.HasPlayer2Row() {
		f.SetupRow = wrap(f.SetupRow, delta, setupRowCount)
	}
}

func (f *Flow) navSetup(n Nav) {
	switch n {
	case NavUp:
		f.moveRow(-1)
	case NavDown:
		f.moveRow(1)
	case NavLeft, NavRight:
		d := 1
		if n == NavLeft {
			d = -1
		}
		switch f.SetupRow {
		case SetupRowRounds:
			f.RoundIdx = wrap(f.RoundIdx, d, len(f.roundOpts))
		case SetupRowTime:
			f.TimeIdx = wrap(f.TimeIdx, d, len(f.timeOpts))
		case SetupRowPlayer2:
			f.Player2CPU = !f.Player2CPU
		}
	case NavConfirm:
		if f.SetupRow == SetupRowStart {
			f.next()
		} else {
			f.moveRow(1)
		}
	case NavCancel:
		f.back()
	}
}

func (f *Flow) navVersus(n Nav) {
	switch n {
	case NavConfirm:
		f.next()
	case NavCancel:
		f.back()
	}
}

// resultItems are the entries of the result screen: rematch (same characters
// and stage), then back to the character select.
var resultItems = []string{"Rematch", "Back to selection"}

// runResultItems are the entries of the result screen that ends a run (an
// endless one, or one whose time is recorded): a new run with the same
// character, then back to the character select.
var runResultItems = []string{"Try again", "Back to selection"}

// ResultItems are the entries the result screen offers.
func (f *Flow) ResultItems() []string {
	if f.isRun() {
		return runResultItems
	}
	return resultItems
}

func (f *Flow) navResult(n Nav) {
	switch n {
	case NavUp:
		f.ResultCursor = wrap(f.ResultCursor, -1, len(f.ResultItems()))
	case NavDown:
		f.ResultCursor = wrap(f.ResultCursor, 1, len(f.ResultItems()))
	case NavConfirm:
		switch {
		case f.ResultCursor != 0:
			f.toSelect()
		case f.isRun():
			f.retryRun()
		default:
			f.startMatch()
		}
	case NavCancel:
		f.toSelect()
	}
}

// toSelect goes back to the flow's first characterSelect step, P1 picking.
// shortcut: a flow without one shows the main menu, upgrade when a mode needs
// another way to change characters.
func (f *Flow) toSelect() {
	i := slices.IndexFunc(f.Mode.Flow, func(s mode.Step) bool { return s.Screen == mode.ScreenCharacterSelect })
	if i < 0 {
		f.toMenu()
		return
	}
	f.Match, f.Paused = nil, false
	f.enter(i, false)
}

// finishMatch follows the rules' outcome of the match that just ended:
// onWin when player 1 won, onLose otherwise (a match always has a winner;
// player 2 winning is player 1 losing).
func (f *Flow) finishMatch() {
	f.ResultWinner = f.Match.Winner
	if f.Mode.Rules.RecordTime {
		f.runTicks += f.Match.FightTicks()
	}
	outcome := f.Mode.Rules.OnLose
	if f.Match.Winner == match.SideP1 {
		outcome = f.Mode.Rules.OnWin
		f.carryLife()
	}
	switch outcome {
	case mode.OutcomeResults:
		f.enterScreen(mode.ScreenResults, "The game mode ends on results but has no results screen.")
	case mode.OutcomeNextOpponent:
		f.nextOpponent()
	case mode.OutcomeContinue:
		f.enterScreen(mode.ScreenContinue, "The game mode ends a lost match on continue but has no continue screen.")
	case mode.OutcomeGameOver:
		f.toMenu()
	case mode.OutcomeSelect:
		f.toSelect()
	}
}

// carryLife keeps, under the persistLife rule, the life each member of side
// 1 won the match with for the run's next fight, as Ikemen GO keeps a
// fighter's life that was not KOed (start.lua:1735-1745 @ 54d4148a). A member
// with no life left (KOed, or a double KO) comes back with Ikemen GO's
// recovery, at least 1 (reviveLife).
func (f *Flow) carryLife() {
	if !f.Mode.Rules.PersistLife {
		return
	}
	for member := range match.MaxTeamSize {
		slot := SlotOf(0, member)
		if f.Match.Present(slot) {
			health := f.Match.FighterState(slot).Health
			if health <= 0 {
				health = f.reviveLife(f.Match.LifeMaxOf(slot))
			}
			f.carriedLife[slot] = health
		}
	}
}

// Ikemen GO's defaults of Options.Turns.Recovery.Base and .Bonus, in percent
// of the life max (defaultConfig.ini:93-95).
const (
	recoveryBasePercent  = 0.0
	recoveryBonusPercent = 27.5
)

// reviveLife is the life a KOed member comes back with: the base share of its
// life max plus the bonus share scaled by the part of the round's time that was
// left (rounded half up), and at least 1 (start.lua:1655-1661, 1735-1745).
func (f *Flow) reviveLife(lifeMax int) int {
	left, elapsed := f.Match.RoundTimeLeftAndElapsed()
	base := float64(lifeMax) * recoveryBasePercent / 100
	bonus := float64(lifeMax) * recoveryBonusPercent / 100
	timeShare := 0.0
	if left+elapsed != 0 {
		timeShare = float64(left) / float64(left+elapsed)
	}
	return max(1, int(base)+int(math.Floor(timeShare*bonus+0.5)))
}

// enterScreen shows the flow's first step of the screen type s, or the error
// screen with missing when the flow has none.
func (f *Flow) enterScreen(s mode.Screen, missing string) {
	i := slices.IndexFunc(f.Mode.Flow, func(step mode.Step) bool { return step.Screen == s })
	if i < 0 {
		f.fail(missing)
		return
	}
	f.enter(i, false)
}

// startMatch loads both characters and the stage; any failure lands on the
// error screen with a message naming what could not be loaded.
func (f *Flow) startMatch() {
	f.start([2]Entry{f.Chars[f.Picks[0]], f.Chars[f.Picks[1]]}, f.Stages[f.StageNo])
}

// MatchDefs are the names of the .def files of the running match's two
// characters and of its stage.
func (f *Flow) MatchDefs() (chars [2]string, stageDef string) {
	return [2]string{f.lastChars[0].DefPath, f.lastChars[1].DefPath}, f.lastStage.DefPath
}

// MatchMates are the names of the .def files of the running match's members
// after each side's first, by sheet (see Match.SheetOf) from 2, "" where
// there is none.
func (f *Flow) MatchMates() [match.MaxPlayers - 2]string { return f.mateDefs }

// teamEntries are the characters of side's team, leader first: chars[side]
// then the members the flow picked.
func (f *Flow) teamEntries(chars [2]Entry, side int) []Entry {
	if f.replay != nil {
		return f.replay.sides[side]
	}
	team := f.Teams[side]
	if team.single() {
		return []Entry{chars[side]}
	}
	entries := []Entry{chars[side]}
	for i := 1; i < team.Size; i++ {
		entries = append(entries, f.Chars[f.Member(side, i)])
	}
	return entries
}

// programKind is which common data a fighter's program loads.
type programKind int

const (
	plainProgram programKind = iota
	tagProgram
	turnsProgram
)

// kindFor is the program of the fighters of side: Tag members load the Tag
// common data, every other fighter of a match with a Turns side the Turns one.
// shortcut: a Tag side against a Turns side loads the Tag data only, the
// engine has no loader for both; upgrade when it has.
func kindFor(teams [2]Team, side int) programKind {
	switch {
	case teams[side].Mode == mode.TeamTag:
		return tagProgram
	case teams[0].Mode == mode.TeamTurns || teams[1].Mode == mode.TeamTurns:
		return turnsProgram
	}
	return plainProgram
}

// load loads the fighter of a .def with the common data of kind.
func (l Loader) load(kind programKind, defName string) (*Fighter, error) {
	switch kind {
	case tagProgram:
		return l.TagFighter(defName)
	case turnsProgram:
		return l.TurnsFighter(defName)
	}
	return l.Fighter(defName)
}

// start loads chars and the stage se, then starts the match: a team match
// when a side has a team (Teams, Member).
func (f *Flow) start(chars [2]Entry, se Entry) {
	f.lastChars, f.lastStage, f.Paused = chars, se, false
	f.mateDefs = [match.MaxPlayers - 2]string{}
	teams := f.Teams
	var sides [2]TeamSide
	var palettes [2][]int
	asked := f.quickPalettes
	f.quickPalettes = [2]int{}
	worn := newPaletteTable(f.FS, f.Rand)
	for side := range chars {
		if teams[side].single() {
			teams[side] = singleTeam
		}
		sides[side].Team = teams[side]
		kind := kindFor(teams, side)
		for member, e := range f.teamEntries(chars, side) {
			if member > 0 {
				f.mateDefs[SlotOf(side, member-1)] = e.DefPath
			}
			fighter, err := f.Loader.load(kind, e.DefPath)
			if err != nil {
				f.fail(fmt.Sprintf("Could not load character %q: %v", e.Name, err))
				return
			}
			fighter.PaletteNo = f.paletteOf(worn, asked, side, member, e.DefPath, fighter)
			palettes[side] = append(palettes[side], fighter.PaletteNo)
			sides[side].Fighters = append(sides[side].Fighters, fighter)
		}
	}
	f.lastPalettes = palettes
	f.Fighters = [2]*Fighter{sides[0].Fighters[0], sides[1].Fighters[0]}
	st, err := f.Loader.Stage(se.DefPath)
	if err != nil {
		f.fail(fmt.Sprintf("Could not load stage %q: %v", se.Name, err))
		return
	}
	f.Stage, f.StageDefPath = st, se.DefPath
	team := teams[0] != singleTeam || teams[1] != singleTeam
	setup := f.matchSetup(teams, team)
	var m *Match
	if team {
		m, err = NewTeamMatch(sides, st, setup)
	} else {
		m, err = NewMatch(sides[0].Fighters[0], sides[1].Fighters[0], st, setup)
	}
	if err != nil {
		f.fail(fmt.Sprintf("Could not start the match: %v", err))
		return
	}
	// The common hit sparks (common/fightfx.air); without it a hit shows no
	// spark.
	if f.FS != nil {
		if raw, err := fs.ReadFile(f.FS, path.Join(CommonFolder(f.FS), "fightfx.air")); err == nil {
			_ = m.SetCommonAnimations(raw) // an unreadable file shows no common spark
		}
	}
	m.LimitCommonAnims(FightFxNumbers(f.FS, f.Lifebar))
	if f.FS != nil {
		m.BlackShadow = Mugen11Stage(f.FS, se.DefPath, st)
	}
	f.Match, f.Screen, f.Announcer, f.Combos = m, ScreenMatch, Announcer{}, [2]ComboCounter{}
	// The CPUs draw from the flow's random source, as Ikemen GO's AI draws
	// from its one Rand.
	var draw func(lo, hi int) int
	if f.Rand != nil {
		draw = func(lo, hi int) int { return lo + f.Rand(hi-lo+1) }
	}
	f.rec = nil
	if f.replay == nil && !setup.Training && !f.inDemo {
		f.rec = &tape{head: f.replayHead(chars, se, teams, setup)}
	}
	for slot := range f.cpus {
		f.cpus[slot] = nil
		// A replay plays the inputs it recorded, the CPUs' included.
		if level := m.aiLevel(slot); f.replay == nil && m.Present(slot) && level > 0 {
			f.cpus[slot] = NewCPU(level, draw)
		}
	}
}

// paletteOf is the palette of the fighter of def that is member of side: the
// replay's own, else the one quick versus gave the leader, else the one the
// button it was confirmed with gives (paletteTable.pickByButton), else the
// first of its defaults free of its character's other fighters
// (paletteTable.pick).
func (f *Flow) paletteOf(worn *paletteTable, asked [2]int, side, member int, def string, fighter *Fighter) int {
	if f.replay != nil {
		return f.replay.palette(side, member)
	}
	if member == 0 && asked[side] > 0 {
		worn.wear(def, asked[side])
		return asked[side]
	}
	if button := f.palButtons[side][member]; button > 0 {
		return worn.pickByButton(def, fighter, button)
	}
	return worn.pick(def, fighter)
}

// lifebarTimings are the round's times a lifebar's [Round] writes, among them
// over.hittime and over.forcewintime (fightscreen.go:3445) and the length of
// its fade out, on which the round's end waits.
func lifebarTimings(lb *sharedlifebar.Lifebar) round.Timings {
	r := lb.Round
	return round.Timings{StartWaitTime: r.StartWaitTime, CtrlTime: r.CtrlTime,
		OverWaitTime: r.OverWaitTime, OverWinTime: r.OverWinTime, OverTime: r.OverTime,
		OverHitTime: r.OverHitTime, OverForceWinTime: r.OverForceWinTime,
		CallTime: max(r.RoundTime, 0) + max(r.CallFightTime, 0),
		FadeOut:  fadeTicks(lb, r.FadeOut)}
}

// fadeTicks is how long a [Round] fade lasts: its animation when it plays one,
// else its time (Fade.duration, rect.go:59-70).
func fadeTicks(lb *sharedlifebar.Lifebar, f sharedlifebar.Fade) int {
	length := 0
	if f.HasAnim {
		length = fadeAnimLength(lb.Animations[f.Anim])
	}
	if length > 0 {
		return length
	}
	return max(f.Time, 0)
}

// useLifebar takes the lifebar's own values into the setup: the round's times,
// the length of a timer count and the KO slow motion.
func (s *Setup) useLifebar(hud *HUDLifebar) {
	r := hud.Round
	s.Timings = lifebarTimings(hud.Lifebar)
	s.FramesPerCount = hud.Time.FramesPerCount
	s.Slow = lifebarSlowMotion(r)
}

// lifebarSlowMotion is the lifebar's KO slow motion.
func lifebarSlowMotion(r sharedlifebar.Round) SlowMotion {
	return SlowMotion{Time: r.SlowTime, FadeTime: r.SlowFadeTime, Speed: float64(r.SlowSpeed)}
}

// matchSetup is the setup of the match about to start: the replay's own when
// one is played, else the choices of the flow and the host.
func (f *Flow) matchSetup(teams [2]Team, team bool) Setup {
	if f.replay != nil {
		setup := f.replay.setup
		if f.Lifebar != nil {
			setup.Slow = lifebarSlowMotion(f.Lifebar.Round)
		}
		return setup
	}
	setup := f.Setup()
	setup.Seed = f.randSeed
	setup.MaxPowerMode = f.MaxPowerMode
	if f.Lifebar != nil {
		setup.useLifebar(f.Lifebar)
	}
	if team {
		setup.MateAILevel = f.AILevel()
		f.setPersons(&setup, teams)
	}
	return setup
}

// StartQuickVersus starts q's match straight away, as Ikemen GO's quick VS
// does (main.lua:1023-1256): characters and stage are found in f.FS
// (ResolveCharDef, ResolveStageDef), and the game quits when the match ends
// or the player leaves it. A character that cannot be found is an error
// screen naming it; a stage that cannot be found falls back to the default
// stage with a notice, as Ikemen GO does (main.lua:1150-1155). The default is
// stages/stage0.def (Ikemen GO's Debug.StartStage) or else the first stage
// found.
func (f *Flow) StartQuickVersus(q QuickVersus) (notices []string) {
	setup := q.Setup()
	if err := setup.Validate(); err != nil {
		f.fail(fmt.Sprintf("Cannot start the match: %v", err))
		return nil
	}
	f.quick = &setup
	f.quickPalettes = commandLinePalettes([2]string{q.P1, q.P2}, q.Colors)
	var chars [2]Entry
	for i, decl := range []string{q.P1, q.P2} {
		def, err := ResolveCharDef(f.FS, decl)
		if err != nil {
			f.fail(fmt.Sprintf("Cannot start the match: %v", err))
			return nil
		}
		chars[i] = Entry{Name: decl, DefPath: def}
	}
	stageDef := ""
	if q.Stage != "" {
		def, err := ResolveStageDef(f.FS, q.Stage)
		if err != nil {
			notices = append(notices, fmt.Sprintf("stage %q not found, using the default stage", q.Stage))
		}
		stageDef = def
	}
	if stageDef == "" {
		stageDef, _ = ResolveStageDef(f.FS, "stage0")
	}
	if stageDef == "" && len(f.Stages) > 0 {
		stageDef = f.Stages[0].DefPath
	}
	if stageDef == "" {
		f.fail("Cannot start the match: no stage found in the content")
		return notices
	}
	f.start(chars, Entry{Name: path.Base(stageDef), DefPath: stageDef})
	return notices
}

// TickAll is Tick for the four players: it keeps every player's held input
// in Held, and players 1 and 2 play the match.
func (f *Flow) TickAll(in *[Players]input.TickInput) {
	f.Held = *in
	f.Tick([2]input.TickInput{in[0], in[1]})
}

// HasDevice reports whether the player has an input device: players 1 and 2
// always do (the keyboard when they have no pad), players 3 and 4 only with a
// pad (Pads).
func (f *Flow) HasDevice(player int) bool {
	if player < 0 || player >= Players {
		return false
	}
	return player < 2 || f.Pads[player]
}

// Tick advances the match screen by one simulation tick (60 per second) with
// both players' held inputs, and counts down the VS, continue and victory
// screens. It does nothing on other screens.
func (f *Flow) Tick(in [2]input.TickInput) {
	switch f.Screen {
	case ScreenVersus:
		f.versusTicks--
		if f.versusTicks <= 0 {
			f.next()
		}
		return
	case ScreenContinue:
		f.tickContinue()
		return
	case ScreenVictory:
		f.tickVictory()
		return
	case ScreenStoryboard:
		f.tickStoryboard()
		return
	case ScreenTitle:
		f.tickTitle()
		return
	}
	if f.Screen != ScreenMatch || f.Match == nil || f.Paused {
		return
	}
	if f.inDemo {
		f.demoLeft--
		if f.demoLeft <= 0 || f.anyHeld() {
			f.endDemo()
			return
		}
	}
	if f.Match.Over {
		f.leaveMatch()
		return
	}
	// The tick that ends a round is shown, and the next round starts on the
	// tick after it (runNextRound at the top of the loop, system.go:4169).
	if f.Match.RoundEnded() {
		f.Announcer = Announcer{}
		if err := f.Match.NextRound(); err != nil {
			f.fail(err.Error())
			return
		}
	}
	var slots [match.MaxPlayers]input.TickInput
	if f.replay == nil {
		slots = f.slotInputs(in)
	}
	if f.Lifebar != nil {
		f.Announcer.Frame(f.Lifebar.Lifebar)
		f.queueCallSounds()
	}
	if !f.Match.Advances() {
		f.Match.HoldFrame() // the KO slow motion holds this frame
		return
	}
	if f.replay != nil && !f.replay.next(&slots) {
		f.endReplay() // the file holds no more ticks
		return
	}
	if f.rec != nil {
		f.rec.add(&slots)
	}
	// Ikemen GO steps the calls before the fighters and the intro count (stepRoundState,
	// system.go:3335-3341): they see the clock and the result of the tick before.
	introBefore, hasIntro := f.Match.Intro()
	decidedBefore := f.Match.DecidedResult()
	if err := f.Match.StepSlots(slots); err != nil {
		f.fail(fmt.Sprintf("The match stopped: %v", err))
		return
	}
	if f.replay == nil {
		f.randSeed = f.Match.State.RandSeed
	}
	if intro, ok := f.Match.Intro(); ok && f.Lifebar != nil && intro > f.Lifebar.Round.CtrlTime {
		f.Combos = [2]ComboCounter{} // a new round's intro: the counters start over
	}
	if hasIntro && f.Lifebar != nil {
		f.Announcer.Tick(f.Lifebar.Lifebar, f.Match.State.Round, f.Match.RoundIsSingle(), introBefore, decidedBefore)
	}
	f.queueCallSounds()
	f.stepCombos()
	if f.Match.Over {
		f.saveReplay()
	}
}

// leaveMatch leaves a decided match for what follows it: the title after a
// demo, the replays menu after a replay, the end of the program after a quick
// versus, else what the mode says.
func (f *Flow) leaveMatch() {
	switch {
	case f.inDemo:
		f.endDemo()
	case f.replay != nil:
		f.endReplay()
	case f.quick != nil:
		f.Quit = true
	default:
		f.finishMatch()
	}
}

// slotInputs is each slot's input this tick: the CPU's for the slots it
// drives, and the held input of each side without a CPU for the slot it
// controls.
func (f *Flow) slotInputs(in [2]input.TickInput) [match.MaxPlayers]input.TickInput {
	var slots [match.MaxPlayers]input.TickInput
	for slot, cpu := range f.cpus {
		if cpu == nil {
			continue
		}
		f.decideCPU(slot, cpu)
		slots[slot] = f.cpuIn[slot]
	}
	for side := range in {
		switch {
		case f.cpus[side] != nil:
		case f.Mode.Rules.Sides[side].Coop:
			slots[SlotOf(side, 0)] = in[side]
		default:
			slots[f.Match.Controlled(side)] = in[side]
		}
	}
	f.coopInputs(&slots)
	return slots
}

// setPersons marks in setup the members after the first of a co-op side's
// team whose player has a device: each is played by that player.
func (f *Flow) setPersons(setup *Setup, teams [2]Team) {
	for side, team := range teams {
		for member := 1; member < team.Size; member++ {
			player := f.Mode.Rules.CoopPlayer(side, member)
			setup.Persons[SlotOf(side, member)] = player >= 0 && f.HasDevice(player)
		}
	}
}

// coopInputs gives the slots a person plays besides the first member of a
// side the held input of their player.
func (f *Flow) coopInputs(slots *[match.MaxPlayers]input.TickInput) {
	for slot, person := range f.Match.Setup.Persons {
		if person {
			slots[slot] = f.Held[f.Mode.Rules.CoopPlayer(SideOfSlot(slot), MemberOfSlot(slot))]
		}
	}
}

// decideCPU writes the input of the CPU-driven slot i into f.cpuIn[i]: the
// CPU's, except for a training dummy, which follows its pause menu setting
// unless that is CPU, and gives the slot's state machine its AI level, which a
// dummy that follows its menu setting does not have.
func (f *Flow) decideCPU(i int, cpu *CPU) {
	level := f.Match.aiLevel(i)
	dummyFollowsMenu := i == 1 && f.Match.Setup.Training && f.Dummy != DummyCPU
	if dummyFollowsMenu {
		level = 0
	}
	// A dummy that follows its menu setting does not play its character's own
	// AI either (states gated on AILevel).
	f.Match.runtime(i).Context.AILevel = level
	if dummyFollowsMenu {
		f.Dummy.Decide(f.Match.standingAt(i), f.Match.standingAt(f.Match.opponentSlot(i)), &f.cpuIn[i])
		return
	}
	cpu.Play(f.Match, i, &f.cpuIn[i])
}

// queueCallSounds hands the lifebar calls' due sounds to the match's cues.
func (f *Flow) queueCallSounds() {
	f.callSounds = f.Announcer.DrainSounds(f.callSounds[:0])
	for _, ref := range f.callSounds {
		f.Match.QueueLifebarSound(ref)
	}
}

// stepCombos advances each side's combo counter with the combo its team
// landed on the opposing side's fighters.
func (f *Flow) stepCombos() {
	if f.Lifebar == nil {
		return
	}
	for i := range f.Combos {
		f.Combos[i].Step(f.Lifebar.Combo[i], f.Lifebar.Localcoord[0], f.Match.ComboHits(i), f.Match.ComboDamage(i), f.Match.ComboPercent(i))
	}
}

// PressStoryboardButton delivers the press of the button name (one of
// StoryboardButtons) of any player's device to the storyboard playing, and
// does nothing on another screen.
func (f *Flow) PressStoryboardButton(name string) {
	if f.Screen == ScreenStoryboard && f.Storyboard != nil {
		f.Storyboard.PressButton(name)
	}
}
