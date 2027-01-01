package game

import (
	"github.com/openkakutou/engine/v2/round"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/engine/v2/match"
	"github.com/openkakutou/game/native/internal/mode"
	"github.com/openkakutou/stage"
)

// trainingFlow plays the built-in Training mode over the fixture content up
// to the match: both fighters picked, then the stage.
func trainingFlow(t *testing.T) *Flow {
	t.Helper()
	fsys := os.DirFS(content)
	chars, _ := DiscoverCharacters(fsys, "chars")
	stages, _ := DiscoverStages(fsys, "stages")
	f := NewFlow(fsys, chars, stages, DefaultLoader(fsys), []mode.Mode{builtInMode(t, "training")})
	inMode(t, f)
	f.Navigate(NavConfirm) // P1 picks fighter
	f.Navigate(NavConfirm) // P2 (the dummy) picks fighter
	f.Navigate(NavConfirm) // stage
	if f.Screen != ScreenMatch {
		t.Fatalf("screen = %v (%q), want the match right after the stage", f.Screen, f.Message)
	}
	return f
}

func pauseLabels(f *Flow) string {
	var labels []string
	for _, item := range f.PauseItems() {
		labels = append(labels, f.PauseLabel(item))
	}
	return strings.Join(labels, ",")
}

// chooseInPause opens the pause menu on the entry labelled label and confirms.
func chooseInPause(t *testing.T, f *Flow, item PauseItem) {
	t.Helper()
	if !f.Paused {
		f.Navigate(NavPause)
	}
	for i, it := range f.PauseItems() {
		if it == item {
			f.PauseCursor = i
			f.Navigate(NavConfirm)
			return
		}
	}
	t.Fatalf("pause menu has no %q entry: %s", item.Label(), pauseLabels(f))
}

func setHealth(m *Match, side int, health int) {
	m.State.Fighters[side].Health = health
	m.runtimes[side].Context.Health = health
}

func stepN(t *testing.T, m *Match, n int) {
	t.Helper()
	for range n {
		if err := m.Step([2]input.TickInput{}); err != nil {
			t.Fatal(err)
		}
	}
}

func trainingMatch(t *testing.T, training bool) *Match {
	t.Helper()
	a, b := loadPair(t)
	m, err := NewMatch(a, b, closeStage(), Setup{Rounds: 1, Training: training})
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func TestPauseItems_VersusKeepsOnlyTheGamesEntries(t *testing.T) {
	f := pausedMatch(t)
	if got := pauseLabels(f); got != "Continue,Restart,Character Change,Move List,Options,Exit" {
		t.Errorf("versus items = %s", got)
	}
}

func TestPauseItems_TrainingAddsResetPositionsAndDummyAfterRestart(t *testing.T) {
	f := trainingFlow(t)
	if got := pauseLabels(f); got != "Continue,Restart,Reset Positions,Dummy: Stand,Character Change,Move List,Options,Exit" {
		t.Errorf("training items = %s", got)
	}
}

func TestPauseItems_TrainingMoveListIsReachableAndOpens(t *testing.T) {
	f := trainingFlow(t)
	chooseInPause(t, f, PauseMoveList)
	if !f.moveList.open {
		t.Error("Move List from the training pause menu did not open the move list")
	}
}

func TestDummy_ConfirmCyclesStandCrouchJumpGuardCPUThenStand(t *testing.T) {
	f := trainingFlow(t)
	want := []string{"Dummy: Crouch", "Dummy: Jump", "Dummy: Guard", "Dummy: CPU", "Dummy: Stand"}
	for _, label := range want {
		chooseInPause(t, f, PauseDummy)
		if !f.Paused {
			t.Fatal("choosing Dummy must keep the pause menu open")
		}
		if got := f.PauseLabel(PauseDummy); got != label {
			t.Fatalf("after confirm the entry reads %q, want %q", got, label)
		}
	}
}

func TestDummy_InputsPerSetting(t *testing.T) {
	left, right := match.Position{X: -50}, match.Position{X: 50}
	cases := []struct {
		name           string
		dummy          Dummy
		self, opponent match.Position
		up, down, l, r bool
	}{
		{"stand holds nothing", DummyStand, right, left, false, false, false, false},
		{"crouch holds down", DummyCrouch, right, left, false, true, false, false},
		{"jump holds up", DummyJump, right, left, true, false, false, false},
		{"guard on the right of the player holds right, away from them", DummyGuard, right, left, false, false, false, true},
		{"guard on the left of the player holds left, away from them", DummyGuard, left, right, false, false, true, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dst := input.TickInput{Up: true, Down: true, Left: true, Right: true, Buttons: map[string]bool{"a": true}}
			c.dummy.Decide(c.self, c.opponent, &dst)
			if dst.Up != c.up || dst.Down != c.down || dst.Left != c.l || dst.Right != c.r || dst.Buttons["a"] {
				t.Errorf("input = %+v, want up=%v down=%v left=%v right=%v and no button", dst, c.up, c.down, c.l, c.r)
			}
		})
	}
}

func TestDummy_DecideAllocatesNothing(t *testing.T) {
	dst := input.TickInput{Buttons: map[string]bool{"a": true}}
	allocs := testing.AllocsPerRun(100, func() {
		DummyGuard.Decide(match.Position{X: 50}, match.Position{X: -50}, &dst)
	})
	if allocs != 0 {
		t.Errorf("Decide allocates %v times per call, want 0", allocs)
	}
}

func TestFlowTick_TrainingDummyFollowsItsSetting(t *testing.T) {
	f := trainingFlow(t)
	f.Tick([2]input.TickInput{})
	if in := f.cpuIn[1]; in.Up || in.Down || in.Left || in.Right {
		t.Errorf("Stand: dummy input %+v, want none", in)
	}
	chooseInPause(t, f, PauseDummy) // Crouch
	f.Navigate(NavPause)
	f.Tick([2]input.TickInput{})
	if !f.cpuIn[1].Down {
		t.Errorf("Crouch: dummy input %+v, want down", f.cpuIn[1])
	}
	f.Dummy = DummyGuard
	f.Tick([2]input.TickInput{})
	if in := f.cpuIn[1]; !in.Right || in.Left || in.Down {
		t.Errorf("Guard with the dummy right of the player: %+v, want right only", in)
	}
	f.Match.State.Fighters[0].Position.X, f.Match.State.Fighters[1].Position.X = 50, -50
	f.Tick([2]input.TickInput{})
	if in := f.cpuIn[1]; !in.Left || in.Right {
		t.Errorf("Guard with the dummy left of the player: %+v, want left only", in)
	}
	f.Dummy = DummyCPU
	f.cpus[1] = NewCPU(4, lowest) // jams up and every button
	f.Tick([2]input.TickInput{})
	if in := f.cpuIn[1]; !in.Up || !in.Buttons["a"] {
		t.Errorf("Dummy CPU: %+v, want the CPU's input", in)
	}
}

func TestFlowTick_TrainingDummyNeverReadsPlayer2Controls(t *testing.T) {
	f := trainingFlow(t)
	f.Tick([2]input.TickInput{{}, {Up: true, Left: true}})
	if in := f.cpuIn[1]; in.Up || in.Left {
		t.Errorf("dummy input %+v, want the dummy setting (stand), not the controls", in)
	}
}

func TestTraining_FighterNotHitForOneSecondGetsItsLifeBack(t *testing.T) {
	m := trainingMatch(t, true)
	setHealth(m, 0, 600)
	stepN(t, m, 1) // the tick that sees the loss
	stepN(t, m, 59)
	if got := m.State.Fighters[0].Health; got != 600 {
		t.Fatalf("health after 59 quiet ticks = %d, want 600: refilled too early", got)
	}
	stepN(t, m, 1)
	if got := m.State.Fighters[0].Health; got != DefaultHealth {
		t.Fatalf("health after 60 quiet ticks = %d, want %d", got, DefaultHealth)
	}
	if got := m.runtimes[0].Context.Health; got != DefaultHealth {
		t.Errorf("runtime health = %d, want %d: the refill must reach the state machine's context", got, DefaultHealth)
	}
}

// data/training.zss:31 refills with lifeSet{value: lifeMax}, the life max the fighter has now (v1.0.0).
func TestTraining_RefillsToTheLifeMaxNowNotTheOneTheRoundStartedWith(t *testing.T) {
	m := trainingMatch(t, true)
	m.runtimes[0].Context.LifeMax = 3 * DefaultHealth // as ModifyPlayer lifemax sets it
	setHealth(m, 0, 0)
	stepN(t, m, 1)
	if got := m.State.Fighters[0].Health; got != 3*DefaultHealth {
		t.Errorf("health = %d, want the life max now, %d", got, 3*DefaultHealth)
	}
	if got := m.runtimes[0].Context.Health; got != 3*DefaultHealth {
		t.Errorf("runtime health = %d, want %d", got, 3*DefaultHealth)
	}
}

func TestTraining_AHitRestartsTheOneSecondWait(t *testing.T) {
	m := trainingMatch(t, true)
	setHealth(m, 1, 600)
	stepN(t, m, 31)
	setHealth(m, 1, 500) // hit again
	stepN(t, m, 60)      // the tick that sees it, then 59 quiet ones
	if got := m.State.Fighters[1].Health; got != 500 {
		t.Fatalf("health = %d, want 500: the second hit must restart the wait", got)
	}
	stepN(t, m, 1)
	if got := m.State.Fighters[1].Health; got != DefaultHealth {
		t.Errorf("health = %d, want %d after a full second without a hit", got, DefaultHealth)
	}
}

func TestTraining_HealthReachingZeroIsRefilledAndNoRoundEnds(t *testing.T) {
	cases := []struct {
		name string
		dead []int
	}{{"player", []int{0}}, {"dummy", []int{1}}, {"both", []int{0, 1}}}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			m := trainingMatch(t, true)
			for _, side := range c.dead {
				setHealth(m, side, 0)
			}
			stepN(t, m, 1)
			if m.RoundEnded() || m.Over {
				t.Fatalf("round ended (%+v, over=%v), training never ends by KO", m.LastRound, m.Over)
			}
			for _, side := range c.dead {
				if got := m.State.Fighters[side].Health; got != DefaultHealth {
					t.Errorf("side %d health = %d, want %d at once", side, got, DefaultHealth)
				}
				if got := m.runtimes[side].Context.Health; got != DefaultHealth {
					t.Errorf("side %d runtime health = %d, want %d", side, got, DefaultHealth)
				}
			}
			if got := m.Progress(); got.Wins != [2]int{} {
				t.Errorf("progress = %+v, want no round recorded", got)
			}
		})
	}
}

func TestTraining_OffKeepsTheLifeLostAndEndsTheRoundOnKO(t *testing.T) {
	m := trainingMatch(t, false)
	setHealth(m, 0, 600)
	untilFight(t, m)
	if got := m.State.Fighters[0].Health; got != 600 {
		t.Errorf("health = %d, want 600: only a training match refills", got)
	}
	setHealth(m, 1, 0)
	stepN(t, m, 1)
	if m.LastRound.Outcome != round.OutcomeKO {
		t.Fatalf("last round = %+v, want a KO at once outside training", m.LastRound)
	}
	// These fighters have no common states, so the one knocked out never lies down: the round
	// waits for over.forcewintime, 900 ticks.
	for n := 0; n < 1500 && !m.RoundEnded(); n++ {
		stepN(t, m, 1)
	}
	if !m.RoundEnded() {
		t.Error("a KO must end the round outside training, once its poses are played")
	}
}

func TestTraining_ResetPositionsRestoresStartPositionsLifeAndState(t *testing.T) {
	m := trainingMatch(t, true)
	start := [2]match.Position{m.State.Fighters[0].Position, m.State.Fighters[1].Position}
	m.State.Fighters[0].Position.X, m.State.Fighters[1].Position.X = 3, -4
	m.runtimes[0].Context.Position.X = 3
	setHealth(m, 0, 100)
	stepN(t, m, 5)
	if err := m.ResetPositions(); err != nil {
		t.Fatal(err)
	}
	for i := range start {
		if got := m.State.Fighters[i].Position; got != start[i] {
			t.Errorf("side %d position = %+v, want the start %+v", i, got, start[i])
		}
		if got := m.runtimes[i].Context.Position; got != start[i] {
			t.Errorf("side %d runtime position = %+v, want the start %+v", i, got, start[i])
		}
		if got := m.State.Fighters[i].Health; got != DefaultHealth {
			t.Errorf("side %d health = %d, want %d", i, got, DefaultHealth)
		}
	}
	if m.Ticks() != 0 {
		t.Errorf("ticks = %d, want 0", m.Ticks())
	}
	// the refill's wait starts over: a loss right after the reset still waits a second
	setHealth(m, 0, 600)
	stepN(t, m, 60)
	if got := m.State.Fighters[0].Health; got != 600 {
		t.Errorf("health = %d, want 600 (the wait restarts after a reset)", got)
	}
}

func TestPause_ResetPositionsKeepsTheDummySettingAndClosesTheMenu(t *testing.T) {
	f := trainingFlow(t)
	chooseInPause(t, f, PauseDummy) // Crouch
	chooseInPause(t, f, PauseDummy) // Jump
	f.Navigate(NavCancel)
	for range 10 {
		f.Tick([2]input.TickInput{})
	}
	f.Match.State.Fighters[0].Position.X = 1
	before := f.Match
	chooseInPause(t, f, PauseResetPositions)
	if f.Paused {
		t.Error("Reset Positions must close the pause menu")
	}
	if f.Dummy != DummyJump {
		t.Errorf("dummy = %v, want Jump kept", f.Dummy)
	}
	if f.Match != before || f.Match.Ticks() != 0 || f.Match.State.Fighters[0].Position.X >= 0 {
		t.Errorf("match reset = %v (same match %v), ticks %d, p1 x %v: want the same match back at its start", f.Match != before, f.Match == before, f.Match.Ticks(), f.Match.State.Fighters[0].Position.X)
	}
}

func TestTraining_HasNoTimerAndTheMatchKeepsRunning(t *testing.T) {
	f := trainingFlow(t)
	if got := f.Setup().TimeLimitSeconds; got != 0 {
		t.Errorf("time limit = %d, want 0", got)
	}
	if got := f.Match.State.RoundTimer; got != UnlimitedTimer {
		t.Errorf("round timer = %d at the start, want the unlimited %d", got, UnlimitedTimer)
	}
	for range 200 {
		f.Tick([2]input.TickInput{})
	}
	if f.Match.RoundEnded() || f.Screen != ScreenMatch {
		t.Fatalf("round ended or screen = %v: training never ends", f.Screen)
	}
}

func TestPause_ResetPositionsDuringARoundEndBannerChangesNothing(t *testing.T) {
	src := strings.Replace(modeSrc(steps(stepSelect, stepStage, stepMatch, stepResult), "human", "human", 3, 99, "results", "results"),
		`"name": "T",`, `"name": "T", "pause": ["resetPositions"],`, 1)
	f := flowFromSrc(t, src)
	for range 3 {
		f.Navigate(NavConfirm) // P1, P2, stage
	}
	for i := 0; i < 20000 && !f.Match.RoundEnded(); i++ {
		var in [2]input.TickInput
		in[0] = tapA(i)
		f.Tick(in)
	}
	if !f.Match.RoundEnded() || f.Match.Over {
		t.Fatalf("setup: round ended = %v, over = %v; want round 1 just won", f.Match.RoundEnded(), f.Match.Over)
	}
	round := f.Match.State.Round
	f.Navigate(NavPause)
	at := slices.Index(f.PauseItems(), PauseResetPositions)
	for range at {
		f.Navigate(NavDown)
	}
	f.Navigate(NavConfirm)
	if !f.Match.RoundEnded() || f.Match.State.Round != round {
		t.Errorf("round ended = %v, round = %d; want the finished round %d left as it was", f.Match.RoundEnded(), f.Match.State.Round, round)
	}
	f.Tick([2]input.TickInput{})
	if f.Screen != ScreenMatch || f.Match.State.Round != round+1 {
		t.Errorf("screen = %v (%q), round = %d; want round %d to start", f.Screen, f.Message, f.Match.State.Round, round+1)
	}
}

// Ikemen GO (54d4148a, system.go resetRound and RoundStartBackup.Restore,
// menu.lua's 'reset' item) restores the wins and the characters saved at the
// round's start whatever the round's phase: Reset Positions between the KO
// and the end of the round restarts the round, with the KO erased and the
// score as it was before the round.
func TestPause_ResetPositionsAfterAKOBeforeTheRoundEndsRestartsTheRound(t *testing.T) {
	for _, phase := range []string{"slow motion", "win poses"} {
		t.Run(phase, func(t *testing.T) {
			src := strings.Replace(modeSrc(steps(stepSelect, stepStage, stepMatch, stepResult), "human", "human", 3, 99, "results", "results"),
				`"name": "T",`, `"name": "T", "pause": ["resetPositions"],`, 1)
			f := flowFromSrc(t, src)
			for range 3 {
				f.Navigate(NavConfirm) // P1, P2, stage
			}
			for range 200 { // the intro
				f.Tick([2]input.TickInput{})
			}
			f.Match.State.Fighters[1].Health = 0
			for i := 0; i < 600 && f.Match.DecidedResult().Outcome == round.OutcomeNone; i++ {
				f.Tick([2]input.TickInput{})
			}
			for range 2 {
				f.Tick([2]input.TickInput{}) // the second tick after the decision is the first slowed one
			}
			if phase == "win poses" {
				for i := 0; i < 20000 && f.Match.inSlowMotion(); i++ {
					f.Tick([2]input.TickInput{})
				}
			}
			if f.Match.DecidedResult().Outcome != round.OutcomeKO || f.Match.RoundEnded() {
				t.Fatalf("setup: outcome %v, round ended %v; want a KO with the round still running", f.Match.DecidedResult().Outcome, f.Match.RoundEnded())
			}
			if (phase == "slow motion") != f.Match.inSlowMotion() {
				t.Fatalf("setup: slow motion %v in the %s", f.Match.inSlowMotion(), phase)
			}
			wins, roundNo := f.Match.Progress().Wins, f.Match.State.Round
			f.Navigate(NavPause)
			for range slices.Index(f.PauseItems(), PauseResetPositions) {
				f.Navigate(NavDown)
			}
			f.Navigate(NavConfirm)

			if got := f.Match.DecidedResult().Outcome; got != round.OutcomeNone {
				t.Errorf("outcome = %v after the reset, want the KO erased", got)
			}
			if f.Match.Progress().Wins != wins || f.Match.State.Round != roundNo {
				t.Errorf("wins %v round %d, want %v round %d as before the round", f.Match.Progress().Wins, f.Match.State.Round, wins, roundNo)
			}
		})
	}
}

// char.go:7743: a reset puts the fighters back where the stage starts them, in
// the air when the stage says so (starty is negative up).
func TestTraining_ResetPositionsPutsTheFightersOnTheStagesStarts(t *testing.T) {
	a, b := loadPair(t)
	st := closeStage()
	st.PlayerStarts.Players[0] = stage.PlayerStart{X: -50, Y: 0, Facing: 1}
	st.PlayerStarts.Players[1] = stage.PlayerStart{X: 30, Y: -20, Facing: -1}
	m, err := NewMatch(a, b, st, Setup{Rounds: 1, Training: true})
	if err != nil {
		t.Fatal(err)
	}
	m.State.Fighters[0].Position.X = 3

	if err := m.ResetPositions(); err != nil {
		t.Fatal(err)
	}

	if got := m.State.Fighters[0].Position; got.X != -50 || got.Y != 0 {
		t.Errorf("player 1 at %+v, want x -50", got)
	}
	if got := m.State.Fighters[1].Position; got.X != 30 || got.Y != 20 {
		t.Errorf("player 2 at %+v, want x 30 and 20 up", got)
	}
}

// A dummy set to stand, crouch, jump or guard does what the menu says: a
// character's own AI (states gated on AILevel) must not fight through it. Only
// the CPU setting leaves the dummy its level.
func TestFlowTick_TrainingDummyPlaysItsAILevelOnlyAsCPU(t *testing.T) {
	f := trainingFlow(t)
	level := f.Match.Setup.AILevel[1]
	if level == 0 {
		t.Fatal("the training dummy has no AI level: the test cannot tell")
	}
	for _, setting := range []Dummy{DummyStand, DummyCrouch, DummyJump, DummyGuard} {
		f.Dummy = setting
		f.Tick([2]input.TickInput{})
		if got := f.Match.runtimes[1].Context.AILevel; got != 0 {
			t.Errorf("dummy %v: AILevel = %v, want 0", dummyLabels[setting], got)
		}
	}
	f.Dummy = DummyCPU
	f.Tick([2]input.TickInput{})
	if got := f.Match.runtimes[1].Context.AILevel; got != level {
		t.Errorf("dummy CPU: AILevel = %v, want its level %v", got, level)
	}
}

// A deadly blow in training knocks nobody out (data/training.zss of Ikemen GO v1.0.0 asserts GlobalNoKO): the
// fighter hit has its life back, keeps its control and stays out of the states of a KO, however often it happens.
func TestTraining_AFighterAtZeroLifeStaysOnItsFeet(t *testing.T) {
	m := trainingMatch(t, true)
	untilFight(t, m)
	for blow := range 3 {
		setHealth(m, 1, 0)
		stepN(t, m, 5)
		ctx := &m.runtimes[1].Context
		if ctx.KnockedOut || !ctx.Ctrl || ctx.StateNo == 5030 {
			t.Fatalf("blow %d: knocked out %v, control %v, state %d", blow, ctx.KnockedOut, ctx.Ctrl, ctx.StateNo)
		}
		if got := m.State.Fighters[1].Health; got != DefaultHealth {
			t.Errorf("blow %d: life %d, want %d", blow, got, DefaultHealth)
		}
	}
}

// Without a round runner nor a time limit, the fighters still read the time they have played.
func TestTraining_TheFightersReadTheTimePlayed(t *testing.T) {
	m := trainingFlow(t).Match
	before := m.runtimes[0].Context.MatchInfo.TimePlayed
	stepN(t, m, 10)
	if got := m.runtimes[0].Context.MatchInfo.TimePlayed - before; got != 10 {
		t.Errorf("10 ticks later the time played went up by %d", got)
	}
}
