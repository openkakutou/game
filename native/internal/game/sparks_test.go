package game

import (
	"os"
	"testing"

	"github.com/openkakutou/character/air"
	"github.com/openkakutou/engine/v2"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/engine/v2/match"
)

func sparkEvent(anim string, x, y float64) evaluator.ControllerEvent {
	return evaluator.ControllerEvent{Type: "HitSpark", Params: []evaluator.EventParam{
		{Name: "anim", Raw: anim}, {Name: "x", Values: []float64{x}}, {Name: "y", Values: []float64{y}},
	}}
}

// A 3 + 2 tick spark animation.
var shortSpark = []air.Animation{{Number: 2, Frames: []air.Frame{{Time: 3}, {Time: 2}}}}

func TestSparks_AHitSparkIsShownUntilItsAnimationEnds(t *testing.T) {
	var s Sparks
	s.Add([match.MaxPlayers][]evaluator.ControllerEvent{{sparkEvent("2", 10, 30)}, nil}, [match.MaxPlayers]SparkSource{{Facing: match.FacingRight, Scl: 0.5, DrawScl: 0.25}, {Facing: match.FacingLeft}})
	if len(s.Live) != 1 {
		t.Fatalf("sparks = %+v, want one", s.Live)
	}
	sp := s.Live[0]
	if sp.Anim != 2 || sp.Own || sp.Slot != 0 || sp.X != 10 || sp.Y != 30 || sp.Scl != 0.5 || sp.DrawScl != 0.25 || sp.Facing != match.FacingRight {
		t.Errorf("spark = %+v", sp)
	}
	for range 4 {
		s.Step(shortSpark, [match.MaxPlayers][]air.Animation{})
	}
	if len(s.Live) != 1 || s.Live[0].Age != 4 {
		t.Fatalf("after 4 ticks: %+v, want still shown, age 4", s.Live)
	}
	s.Step(shortSpark, [match.MaxPlayers][]air.Animation{})
	if len(s.Live) != 0 {
		t.Errorf("after 5 ticks: %+v, want gone (animation of 5 ticks)", s.Live)
	}
}

// Ikemen GO draws a spark at its attacker's ratio times the HitDef's
// sparkscale (char.go:11399), 1 by 1 without one (engine v2.93.0).
func TestSparks_TheSparkscaleOfTheEventScalesTheSpark(t *testing.T) {
	var s Sparks
	scaled := sparkEvent("2", 0, 0)
	scaled.Params = append(scaled.Params, evaluator.EventParam{Name: "sparkscale", Values: []float64{2, 0.5}})
	s.Add([match.MaxPlayers][]evaluator.ControllerEvent{{scaled, sparkEvent("2", 0, 0)}}, [match.MaxPlayers]SparkSource{})
	if len(s.Live) != 2 || s.Live[0].Scale != [2]float64{2, 0.5} || s.Live[1].Scale != [2]float64{1, 1} {
		t.Errorf("sparks = %+v, want scales 2 0.5 and 1 1", s.Live)
	}
}

func TestSparks_OwnSparksUseTheCharactersAnimationsAndUnknownOnesAreDropped(t *testing.T) {
	var s Sparks
	s.Add([match.MaxPlayers][]evaluator.ControllerEvent{nil, {sparkEvent("S2", 0, 0), sparkEvent("77", 0, 0), sparkEvent("x", 0, 0)}}, [match.MaxPlayers]SparkSource{})
	if len(s.Live) != 2 || !s.Live[0].Own || s.Live[0].Anim != 2 || s.Live[1].Anim != 77 {
		t.Fatalf("sparks = %+v, want own 2 then common 77 (x unreadable)", s.Live)
	}
	s.Step(nil, [match.MaxPlayers][]air.Animation{nil, shortSpark})
	if len(s.Live) != 1 || !s.Live[0].Own {
		t.Errorf("sparks = %+v, want the own spark kept, the common one without animation dropped", s.Live)
	}
}

// End to end: kfm's light kick on kfm makes the match show a spark.
func TestMatch_ALandedHitShowsItsSpark(t *testing.T) {
	a, b := kfmPair(t)
	m, err := NewMatch(a, b, wideStage(), Setup{Rounds: 1})
	if err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile("../../../common/fightfx.air")
	if err != nil {
		t.Fatal(err)
	}
	if err := m.SetCommonAnimations(raw); err != nil {
		t.Fatal(err)
	}
	untilFight(t, m) // the fight puts the fighters back at their start places
	m.State.Fighters[1].Position.X = m.State.Fighters[0].Position.X + 40
	m.runtimes[1].Context.Position.X = m.State.Fighters[1].Position.X
	seen := false
	for i := 0; i < 40 && !seen; i++ {
		in := [2]input.TickInput{}
		if i == 0 {
			in[0] = input.TickInput{Buttons: map[string]bool{"a": true}}
		}
		if err := m.Step(in); err != nil {
			t.Fatal(err)
		}
		seen = len(m.Sparks.Live) > 0
	}
	if !seen {
		t.Fatal("the light kick never showed a spark")
	}
}

// A projectile lives in the engine runtime; the match shows it until the
// next round, which starts without any.
func TestMatch_ProjectilesAndHelpersAreShownAndClearedOnTheNextRound(t *testing.T) {
	a, b := kfmPair(t)
	m, err := NewMatch(a, b, wideStage(), Setup{Rounds: 3})
	if err != nil {
		t.Fatal(err)
	}
	m.runtimes[0].Projectiles = []engine.Projectile{{Anim: 0, Position: match.Position{X: 50}}}
	m.runtimes[1].Helpers = []engine.Helper{{}}
	m.runtimes[1].Explods = []engine.Explod{{ID: 3}}
	if got := m.Explods(1); len(got) != 1 || got[0].ID != 3 {
		t.Fatalf("P2 explods = %+v, want explod 3", got)
	}
	if got := m.Helpers(1); len(got) != 1 {
		t.Fatalf("P2 helpers = %d, want 1", len(got))
	}
	if got := m.Projectiles(0); len(got) != 1 || got[0].Position.X != 50 {
		t.Fatalf("projectiles = %+v, want the one at 50", got)
	}
	if got := m.Projectiles(1); len(got) != 0 {
		t.Errorf("P2 projectiles = %+v, want none", got)
	}
	if err := m.reset(2); err != nil {
		t.Fatal(err)
	}
	if got := m.Projectiles(0); len(got) != 0 {
		t.Errorf("after the round reset: %+v, want none", got)
	}
	if got := m.Helpers(1); len(got) != 0 {
		t.Errorf("helpers after the round reset: %d, want none", len(got))
	}
	if got := m.Explods(1); len(got) != 0 {
		t.Errorf("explods after the round reset: %d, want none", len(got))
	}
}

// A fighter showing its opponent's animation (ChangeAnim2, a thrown kfm) is
// drawn from the opponent's animations.
func TestMatch_AnimOwnerFollowsChangeAnim2(t *testing.T) {
	a, b := kfmPair(t)
	m, err := NewMatch(a, b, wideStage(), Setup{Rounds: 1})
	if err != nil {
		t.Fatal(err)
	}
	m.runtimes[1].Context.AnimFromOpponent = true
	m.syncAnim()
	if m.Anim[0].Owner != 0 || m.Anim[1].Owner != 0 {
		t.Errorf("animations = %+v, want P1 owning both", m.Anim)
	}
}

func TestSparks_ATeammatesHitSparkCarriesItsSlotAndFacing(t *testing.T) {
	var s Sparks
	var events [match.MaxPlayers][]evaluator.ControllerEvent
	events[3] = []evaluator.ControllerEvent{sparkEvent("S2", 7, 9)}
	sources := [match.MaxPlayers]SparkSource{{Facing: match.FacingRight}, {Facing: match.FacingLeft}, {Facing: match.FacingRight}, {Facing: match.FacingLeft}}
	s.Add(events, sources)
	if len(s.Live) != 1 {
		t.Fatalf("sparks = %+v, want one", s.Live)
	}
	if sp := s.Live[0]; sp.Slot != 3 || !sp.Own || sp.Facing != match.FacingLeft {
		t.Errorf("spark = %+v, want slot 3, own, facing left", sp)
	}
	var own [match.MaxPlayers][]air.Animation
	own[3] = shortSpark
	for range 4 {
		s.Step(nil, own)
	}
	if len(s.Live) != 1 {
		t.Errorf("a spark of slot 3 ended early: it plays slot 3's animations, not another's (%+v)", s.Live)
	}
}
