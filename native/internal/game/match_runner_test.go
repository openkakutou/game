package game

import (
	"os"
	"strings"
	"testing"

	"github.com/openkakutou/engine/v2"
	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/engine/v2/round"
	sharedlifebar "github.com/openkakutou/lifebar"
)

// scriptedInput is a fixed play: P1 walks forward then taps a, P2 taps a.
func scriptedInput(tick int) [2]input.TickInput {
	var p1 input.TickInput
	if tick > 210 && tick < 260 {
		p1.Right = true
	}
	if tick >= 260 {
		p1 = tapA(tick)
	}
	return [2]input.TickInput{p1, tapA(tick)}
}

// The match plays the frames the engine's round runner plays: the same
// programs, starts, timer, timings and seed give the same fighters every tick.
func TestMatch_PlaysTheSameFramesAsABareEngineRoundRunner(t *testing.T) {
	p1, p2 := kfmPair(t)
	setup := Setup{Rounds: 3, TimeLimitSeconds: 99, Seed: 1234}
	m, err := NewMatch(p1, p2, wideStage(), setup)
	if err != nil {
		t.Fatal(err)
	}
	bounds := ResolveBounds(wideStage())
	starts := StartingFighters(wideStage())
	starts[0].Health, starts[1].Health = DefaultHealth, DefaultHealth
	runner, err := engine.NewRoundRunner([2]engine.FighterProgram{p1.Program, p2.Program}, starts, 99*TickRateHz, round.DefaultTimings, 1234)
	if err != nil {
		t.Fatal(err)
	}
	runner.EndsMatch = func(round.RoundResult) bool { return false }
	cfg := engine.TickConfig{Bounds: &bounds, Screen: [2]float64{-145, 145}, ComboWindow: engine.DefaultComboWindow}
	hits := 0
	for tick := 1; tick <= 460; tick++ {
		in := scriptedInput(tick)
		if err := m.Step(in); err != nil {
			t.Fatalf("match tick %d: %v", tick, err)
		}
		if err := runner.Step(in, cfg); err != nil {
			t.Fatalf("runner tick %d: %v", tick, err)
		}
		for i := range m.State.Fighters {
			got, want := m.State.Fighters[i], runner.State.Fighters[i]
			if got.StateNo != want.StateNo || got.Position != want.Position || got.Velocity != want.Velocity || got.Health != want.Health || got.Power != want.Power {
				t.Fatalf("tick %d side %d: match %+v, runner %+v", tick, i, got, want)
			}
			if got.Health < DefaultHealth {
				hits++
			}
		}
	}
	if hits == 0 {
		t.Fatal("the script never landed a hit: the equivalence says little")
	}
}

func TestMatch_StartsFromTheSetupSeed(t *testing.T) {
	p1, p2 := kfmPair(t)
	for _, training := range []bool{false, true} {
		m, err := NewMatch(p1, p2, wideStage(), Setup{Rounds: 3, Seed: 1234, Training: training})
		if err != nil {
			t.Fatal(err)
		}
		if m.State.RandSeed != 1234 {
			t.Errorf("training %v: RandSeed = %d, want 1234", training, m.State.RandSeed)
		}
		m, err = NewMatch(p1, p2, wideStage(), Setup{Rounds: 3, Training: training})
		if err != nil {
			t.Fatal(err)
		}
		if m.State.RandSeed != 0 {
			t.Errorf("training %v: RandSeed without a seed = %d, want 0", training, m.State.RandSeed)
		}
	}
}

// Ikemen GO does not reseed between rounds: round 2 goes on with the
// generator where round 1 left it (kfm never draws a random number, so the
// test moves the generator itself).
func TestMatch_NextRoundCarriesTheRandomSeedOn(t *testing.T) {
	p1, p2 := kfmPair(t)
	m, err := NewMatch(p1, p2, wideStage(), Setup{Rounds: 3, Seed: 1234})
	if err != nil {
		t.Fatal(err)
	}
	for tick := 1; tick <= 3; tick++ {
		if err := m.Step(scriptedInput(tick)); err != nil {
			t.Fatal(err)
		}
	}
	m.State.RandSeed = 777
	if err := m.NextRound(); err != nil {
		t.Fatal(err)
	}
	if m.State.Round != 2 {
		t.Errorf("Round = %d, want 2", m.State.Round)
	}
	if m.State.RandSeed != 777 {
		t.Errorf("round 2 seed = %d, want round 1's last 777", m.State.RandSeed)
	}
}

func TestMatch_InputsHeldDuringTheIntroAreIgnored(t *testing.T) {
	p1, p2 := kfmPair(t)
	m, err := NewMatch(p1, p2, wideStage(), Setup{Rounds: 1})
	if err != nil {
		t.Fatal(err)
	}
	start := m.State.Fighters[0].Position
	for tick := 0; tick < 20; tick++ {
		if err := m.Step([2]input.TickInput{{Right: true}, {}}); err != nil {
			t.Fatal(err)
		}
	}
	if m.RoundState() == 2 {
		t.Fatal("test setup: the fight already started")
	}
	if got := m.State.Fighters[0].Position; got != start {
		t.Errorf("position = %v, want %v: the intro must ignore inputs", got, start)
	}
}

func TestNewMatch_AMissingStateNamesTheFilesNotFound(t *testing.T) {
	p1, p2 := kfmPair(t)
	broken := *p1
	broken.Program.States = nil
	broken.Missing = []string{"common1.cns"}
	_, err := NewMatch(&broken, p2, wideStage(), Setup{Rounds: 1})
	if err == nil || !strings.Contains(err.Error(), "side 0") || !strings.Contains(err.Error(), "state files not found: common1.cns") {
		t.Fatalf("err = %v, want one naming side 0 and the missing file", err)
	}
}

// A KO slows the match down for the setup's slow time; a timeout does not
// (system.go:2986-2997).
func TestMatch_AKOStartsTheSlowMotionButATimeoutDoesNot(t *testing.T) {
	a, b := loadPair(t)
	m, err := NewMatch(a, b, closeStage(), Setup{Rounds: 3, Slow: SlowMotion{Time: 7}})
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2000 && m.LastRound.Outcome == round.OutcomeNone; i++ {
		if err := m.Step([2]input.TickInput{tapA(i), {}}); err != nil {
			t.Fatal(err)
		}
	}
	if m.LastRound.Outcome != round.OutcomeKO {
		t.Fatalf("round = %+v, want a KO", m.LastRound)
	}
	if m.slowLeft != 7 {
		t.Errorf("slowLeft after the KO = %d, want 7", m.slowLeft)
	}
	if !m.Advances() {
		t.Error("the frame after the KO's tick still steps (a recorded KO shows the next tick there)")
	}
	held := 0
	for range 6 {
		if !m.Advances() {
			held++
		}
	}
	if held == 0 {
		t.Error("the slow motion held no frame in the six after the KO")
	}

	m, err = NewMatch(a, b, closeStage(), Setup{Rounds: 3, TimeLimitSeconds: 1, Slow: SlowMotion{Time: 7}})
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 400 && m.LastRound.Outcome == round.OutcomeNone; i++ {
		if err := m.Step([2]input.TickInput{}); err != nil {
			t.Fatal(err)
		}
	}
	if m.LastRound.Outcome != round.OutcomeTimeoutDraw {
		t.Fatalf("round = %+v, want a timeout draw", m.LastRound)
	}
	if m.slowLeft != 0 || !m.Advances() {
		t.Errorf("slowLeft after a timeout = %d, want 0 and frames advancing", m.slowLeft)
	}
}

// NewRoundRunner starts round 1 and the match sets the round number on it
// afterwards: round 3 must start as round.ResetRound(3) says, at round 1's
// clock.
func TestMatch_Round3StartsAsResetRoundGivesIt(t *testing.T) {
	p1, p2 := kfmPair(t)
	setup := Setup{Rounds: 5, TimeLimitSeconds: 99}
	m, err := NewMatch(p1, p2, wideStage(), setup)
	if err != nil {
		t.Fatal(err)
	}
	intro1, _ := m.Intro()
	state1 := m.RoundState()
	if err := m.reset(3); err != nil {
		t.Fatal(err)
	}
	starts := StartingFighters(wideStage())
	starts[0].Health, starts[1].Health = DefaultHealth, DefaultHealth
	want, err := round.ResetRound(3, 99*TickRateHz, starts[0], starts[1])
	if err != nil {
		t.Fatal(err)
	}
	if m.State.Round != 3 || m.State.RoundTimer != want.RoundTimer {
		t.Errorf("round %d timer %d, want 3 and %d", m.State.Round, m.State.RoundTimer, want.RoundTimer)
	}
	for i, got := range m.State.Fighters {
		w := want.Fighters[i]
		if got.Position != w.Position || got.Facing != w.Facing || got.Health != w.Health || got.Power != w.Power {
			t.Errorf("side %d starts %+v, want %+v", i, got, w)
		}
	}
	if intro, _ := m.Intro(); intro != intro1 || m.RoundState() != state1 {
		t.Errorf("round 3 clock = intro %d state %d, want round 1's %d, %d", intro, m.RoundState(), intro1, state1)
	}
}

// The intro counts 31 ticks down to ctrl.time (81 to 50), holds 60 for the
// round and fight calls (round.time 0 and callfight.time 60), then counts the
// last 50: the fight starts on tick 141.
func TestMatch_TheFightStartsAfterTheCallsHold(t *testing.T) {
	a, b := loadPair(t)
	m, err := NewMatch(a, b, closeStage(), Setup{Rounds: 1})
	if err != nil {
		t.Fatal(err)
	}
	stepN(t, m, 140)
	if m.RoundState() == 2 {
		t.Fatalf("after 140 ticks: round state %d, want the intro (1)", m.RoundState())
	}
	stepN(t, m, 1)
	if m.RoundState() != 2 {
		t.Errorf("after 141 ticks: round state %d, want the fight (2)", m.RoundState())
	}
}

// callfight.time 0 holds nothing: the fight starts as soon as the intro has
// counted down (31 + 50 ticks).
func TestMatch_ACallFightTimeOfZeroStartsTheFightAfterTheIntroAlone(t *testing.T) {
	a, b := loadPair(t)
	setup := Setup{Rounds: 1, Timings: round.Timings{StartWaitTime: 30, CtrlTime: 50}}
	m, err := NewMatch(a, b, closeStage(), setup)
	if err != nil {
		t.Fatal(err)
	}
	stepN(t, m, 80)
	if m.RoundState() == 2 {
		t.Fatal("the fight started before tick 81")
	}
	stepN(t, m, 1)
	if m.RoundState() != 2 {
		t.Errorf("round state %d after 81 ticks, want the fight (2)", m.RoundState())
	}
}

// introTicks steps m with nobody pressing for ticks ticks, comparing before
// each one what InFightAfterStep predicts with the intro the real step
// reaches; it returns the tick that started the fight (0 when none did).
func introTicks(t *testing.T, m *Match, ticks int) (fightTick int) {
	t.Helper()
	for tick := 1; tick <= ticks; tick++ {
		predicted := m.InFightAfterStep()
		stepN(t, m, 1)
		intro, _ := m.Intro()
		if actual := intro == 0; predicted != actual {
			t.Fatalf("tick %d: predicted in the fight = %v, the step reached intro %d", tick, predicted, intro)
		}
		if predicted && fightTick == 0 {
			fightTick = tick
		}
	}
	return fightTick
}

// The CPU decides on what the coming step does to the clock: the prediction
// is the real step's, for the default holds, a callfight.time of 0, a short
// ctrl.time, and an intro asserted by a fighter while the clock counts down.
func TestMatch_InFightAfterStepIsWhatTheRealStepReaches(t *testing.T) {
	cases := []struct {
		name     string
		timings  round.Timings
		asserted bool
		want     int
	}{
		{"default timings", round.Timings{}, false, 141},
		{"callfight.time 0", round.Timings{StartWaitTime: 30, CtrlTime: 50}, false, 81},
		{"ctrl.time 1", round.Timings{StartWaitTime: 30, CtrlTime: 1, CallTime: 20}, false, 52},
		{"an intro asserted during the countdown", round.Timings{}, true, 141},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			a, b := loadPair(t)
			m, err := NewMatch(a, b, closeStage(), Setup{Rounds: 1, Timings: c.timings})
			if err != nil {
				t.Fatal(err)
			}
			if c.asserted {
				if err := m.runtime(0).Context.Asserted.Set("intro", true); err != nil {
					t.Fatal(err)
				}
			}
			if got := introTicks(t, m, c.want+5); got != c.want {
				t.Errorf("the fight starts on tick %d, want %d", got, c.want)
			}
		})
	}
}

func TestMatch_InFightAfterStepIsTrueWithoutARoundClock(t *testing.T) {
	m := trainingMatch(t, true)
	if !m.InFightAfterStep() {
		t.Error("a training match has no intro to wait for")
	}
}

// stepToFight steps m with nobody pressing until the round state is the
// fight, failing after limit ticks.
func stepToFight(t *testing.T, m *Match, limit int) {
	t.Helper()
	for range limit {
		if m.RoundState() == 2 {
			return
		}
		stepN(t, m, 1)
	}
	t.Fatalf("no fight after %d ticks", limit)
}

// A tick that began under a pause or a super pause is not fight time: the
// tick that starts the fight counts 1, the five paused ticks add nothing and
// the ten after them add ten.
func TestMatch_FightTicksSkipThePauseAndTheSuperPause(t *testing.T) {
	setPause := map[string]func(m *Match, ticks int){
		"pause": func(m *Match, ticks int) {
			for _, p := range pauseCounters(m).pause {
				*p = ticks
			}
		},
		"super pause": func(m *Match, ticks int) {
			for _, p := range pauseCounters(m).super {
				*p = ticks
			}
		},
	}
	builds := map[string]func(t *testing.T) *Match{
		"one-on-one": func(t *testing.T) *Match {
			a, b := loadPair(t)
			m, err := NewMatch(a, b, closeStage(), Setup{Rounds: 1})
			if err != nil {
				t.Fatal(err)
			}
			return m
		},
		"team": func(t *testing.T) *Match {
			return teamMatchFlow(t, [2]Team{simul2, simul2}, false).Match
		},
	}
	for buildName, build := range builds {
		for pauseName, set := range setPause {
			t.Run(buildName+" "+pauseName, func(t *testing.T) {
				m := build(t)
				stepToFight(t, m, 400)
				if got := m.FightTicks(); got != 1 {
					t.Fatalf("FightTicks() = %d on the tick that started the fight, want 1", got)
				}
				set(m, 5)
				stepN(t, m, 5)
				if got := m.FightTicks(); got != 1 {
					t.Errorf("FightTicks() = %d after 5 paused ticks, want 1", got)
				}
				stepN(t, m, 10)
				if got := m.FightTicks(); got != 11 {
					t.Errorf("FightTicks() = %d after 10 more ticks, want 11", got)
				}
			})
		}
	}
}

// matchPauses are the match's pause counters, as the runner and the match
// each hold them: a team match keeps the team runner's, which syncState
// copies to the match's after every step.
type matchPauses struct{ pause, super []*int }

func pauseCounters(m *Match) matchPauses {
	c := matchPauses{pause: []*int{&m.State.PauseTime}, super: []*int{&m.State.SuperTime}}
	if m.team != nil {
		ts := &m.team.Match.State
		c.pause = append(c.pause, &ts.PauseTime)
		c.super = append(c.super, &ts.SuperTime)
	}
	return c
}

// A fighter holding Right from the first tick stays where the match put it
// while the round state is the intro, however long the character's own intro
// keeps it, and walks once the fight has started. Kung Fu Man's own intro
// holds the clock 67 ticks past the calls' hold (measured: 141 and 171 are
// the holds alone), so the fight starts on tick 208, and on 238 with a
// callfight.time 30 ticks longer.
func TestMatch_AFighterHoldingRightStaysPutUntilTheFightStarts(t *testing.T) {
	lifebarFlow := newTestFlow(t)
	lifebarFlow.Lifebar = &HUDLifebar{Lifebar: &sharedlifebar.Lifebar{Round: sharedlifebar.Round{CallFightTime: 90}}}
	noTeams, teamMatch := [2]Team{}, false
	lifebarSetup := lifebarFlow.matchSetup(noTeams, teamMatch)
	lifebarSetup.Rounds = 1

	cases := []struct {
		name      string
		setup     Setup
		fightTick int
	}{
		{"default timings", Setup{Rounds: 1}, 208},
		{"a lifebar with callfight.time 90", lifebarSetup, 238},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			a, b := kfmPair(t)
			m, err := NewMatch(a, b, wideStage(), c.setup)
			if err != nil {
				t.Fatal(err)
			}
			start := m.FighterState(0).Position
			holdRight := [2]input.TickInput{{Right: true}, {}}
			fightTick := 0
			for tick := 1; tick <= 600 && fightTick == 0; tick++ {
				if err := m.Step(holdRight); err != nil {
					t.Fatal(err)
				}
				if m.RoundState() == 2 {
					fightTick = tick
					break
				}
				if got := m.FighterState(0).Position; got != start {
					t.Fatalf("tick %d, still in the intro: position %+v, want %+v", tick, got, start)
				}
			}
			if fightTick != c.fightTick {
				t.Fatalf("the fight started on tick %d, want %d", fightTick, c.fightTick)
			}
			for range 30 {
				if err := m.Step(holdRight); err != nil {
					t.Fatal(err)
				}
			}
			if m.FighterState(0).Position == start {
				t.Errorf("30 ticks into the fight the fighter is still at %+v, want it walking", start)
			}
		})
	}
}

// The stage's own clock, which the 3D model's animations follow, counts every
// tick of the round but those that began under a pause or a super pause
// (Ikemen GO's stage.action runs only when the stage is not paused, with
// pausebg at its default of 1), and starts again with the next round.
func TestMatch_StageTicksSkipThePauseAndTheSuperPauseAndRestartEachRound(t *testing.T) {
	for _, kind := range []string{"pause", "super pause"} {
		t.Run(kind, func(t *testing.T) {
			a, b := loadPair(t)
			m, err := NewMatch(a, b, closeStage(), Setup{Rounds: 3})
			if err != nil {
				t.Fatal(err)
			}
			stepN(t, m, 3)
			if got := m.StageTicks(); got != 3 {
				t.Fatalf("StageTicks() = %d after 3 ticks, want 3", got)
			}
			counters := pauseCounters(m).pause
			if kind == "super pause" {
				counters = pauseCounters(m).super
			}
			for _, c := range counters {
				*c = 5
			}
			stepN(t, m, 5)
			if got := m.StageTicks(); got != 3 {
				t.Errorf("StageTicks() = %d after 5 paused ticks, want 3", got)
			}
			stepN(t, m, 10)
			if got := m.StageTicks(); got != 13 {
				t.Errorf("StageTicks() = %d after 10 more ticks, want 13", got)
			}
			err = m.NextRound()
			if err != nil {
				t.Fatal(err)
			}
			if got := m.StageTicks(); got != 0 {
				t.Errorf("StageTicks() = %d in the next round, want 0", got)
			}
		})
	}
}

// A one-round match whose round is a draw (the clock runs out at equal life)
// is not over: Ikemen GO plays another round until a side wins, so the match
// asks for NextRound and a further step is refused as the engine's round
// runner refuses one after the round's end. A caller that steps on without
// NextRound (a harness playing a match to its end) meets "the round is over"
// (item 133).
func TestMatch_ADrawnOneRoundMatchIsNotOverAndNeedsTheNextRound(t *testing.T) {
	a, _ := loadPair(t)
	b, err := LoadFighter(os.DirFS(content), "chars/fighter/fighter.def")
	if err != nil {
		t.Fatal(err)
	}
	m, err := NewMatch(a, b, closeStage(), Setup{Rounds: 1, TimeLimitSeconds: 1})
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 5000 && !m.RoundEnded(); i++ {
		if err := m.Step([2]input.TickInput{}); err != nil {
			t.Fatalf("tick %d: %v", i+1, err)
		}
	}

	if got := m.DecidedResult().Outcome; got != round.OutcomeTimeoutDraw {
		t.Fatalf("outcome = %v, want a draw by the clock", got)
	}
	if m.Over {
		t.Error("the match is over after a drawn round, want a further round")
	}
	err = m.Step([2]input.TickInput{})
	if err == nil || !strings.Contains(err.Error(), "the round is over") {
		t.Errorf("a step after the round's end: error %v, want the engine's \"the round is over\"", err)
	}
	if err := m.NextRound(); err != nil {
		t.Fatal(err)
	}
	if err := m.Step([2]input.TickInput{}); err != nil {
		t.Errorf("a step in the next round: %v", err)
	}
}
