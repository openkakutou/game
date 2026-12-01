package game

import (
	"strings"
	"testing"

	"github.com/openkakutou/engine/v2"
	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/engine/v2/round"
)

// scriptedInput is a fixed play: P1 walks forward then taps a, P2 taps a.
func scriptedInput(tick int) [2]input.TickInput {
	var p1 input.TickInput
	if tick > 150 && tick < 200 {
		p1.Right = true
	}
	if tick >= 200 {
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
	starts := StartingFighters(bounds)
	starts[0].Health, starts[1].Health = DefaultHealth, DefaultHealth
	runner, err := engine.NewRoundRunner([2]engine.FighterProgram{p1.Program, p2.Program}, starts, 99*TickRateHz, round.DefaultTimings, 1234)
	if err != nil {
		t.Fatal(err)
	}
	runner.EndsMatch = func(round.RoundResult) bool { return false }
	cfg := engine.TickConfig{Bounds: &bounds, Screen: [2]float64{-145, 145}, ComboWindow: engine.DefaultComboWindow}
	hits := 0
	for tick := 1; tick <= 400; tick++ {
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
	if m.Advances() {
		t.Error("the first slowed frame must not step the simulation")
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
	starts := StartingFighters(ResolveBounds(wideStage()))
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
