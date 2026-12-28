package game

import (
	"testing"

	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/engine/v2/round"
	sharedlifebar "github.com/openkakutou/lifebar"
)

// koMatch is a best of three of the reference kung fu men where the second
// has 40 life in round 1, so that the first one's few punches end it.
func koMatch(t *testing.T) *Match {
	t.Helper()
	p1, p2 := kfmPairWithShippedCommon(t)
	setup := Setup{Rounds: 3, Start: [2]StartValues{{}, {Life: 40}}}
	m, err := NewMatch(p1, p2, wideStage(), setup)
	if err != nil {
		t.Fatal(err)
	}
	return m
}

// punchTick is P1 walking in, then punching on and off.
func punchTick(m *Match, tick int) input.TickInput {
	switch {
	case m.FighterState(0).Position.X <= 20:
		return input.TickInput{Right: true}
	case tick%12 < 6:
		return input.TickInput{Buttons: map[string]bool{"x": true}}
	}
	return input.TickInput{}
}

// playUntilKO steps until the round is decided and returns the tick of the decision.
func playUntilKO(t *testing.T, m *Match) {
	t.Helper()
	for tick := 0; m.DecidedResult().Outcome == round.OutcomeNone; tick++ {
		if tick > 3000 {
			t.Fatal("no KO after 3000 ticks")
		}
		if err := m.Step([2]input.TickInput{punchTick(m, tick), {}}); err != nil {
			t.Fatal(err)
		}
	}
}

// Ikemen GO resets the power in round 1 only (system.go:4425-4435): round 2
// starts with the power each fighter ended round 1 with.
func TestMatch_TheNextRoundStartsWithThePowerTheLastEnded(t *testing.T) {
	m := koMatch(t)
	playUntilKO(t, m)
	for !m.RoundEnded() {
		if err := m.Step([2]input.TickInput{}); err != nil {
			t.Fatal(err)
		}
	}
	ended := [2]int{m.FighterState(0).Power, m.FighterState(1).Power}
	if ended[0] == 0 && ended[1] == 0 {
		t.Fatal("neither fighter gained power in round 1: the test proves nothing")
	}
	if err := m.NextRound(); err != nil {
		t.Fatal(err)
	}
	got := [2]int{m.FighterState(0).Power, m.FighterState(1).Power}
	if got != ended {
		t.Errorf("power at the start of round 2 = %v, want %v, the power round 1 ended with", got, ended)
	}
	if m.State.Round != 2 {
		t.Errorf("round = %d, want 2", m.State.Round)
	}
}

// The tick after a KO counts as fight time (system.go:3377-3391).
func TestMatch_TheTickAfterAKOCountsAsFightTime(t *testing.T) {
	m := koMatch(t)
	playUntilKO(t, m)
	before := m.fightTicks
	if err := m.Step([2]input.TickInput{}); err != nil {
		t.Fatal(err)
	}
	if m.fightTicks != before+1 {
		t.Errorf("fight ticks %d then %d, want one more for the tick after the KO", before, m.fightTicks)
	}
}

// The lifebar's over.hittime and over.forcewintime are the round's.
func TestLifebarTimings_CarryOverHitTimeAndOverForceWinTime(t *testing.T) {
	got := lifebarTimings(&sharedlifebar.Lifebar{Round: sharedlifebar.Round{StartWaitTime: 30, CtrlTime: 40, OverWaitTime: 50, OverWinTime: 60, OverTime: 70, RoundTime: 20, CallFightTime: 15, OverHitTime: 25, OverForceWinTime: 33}})
	want := round.Timings{StartWaitTime: 30, CtrlTime: 40, OverWaitTime: 50, OverWinTime: 60, OverTime: 70, CallTime: 35, OverHitTime: 25, OverForceWinTime: 33}
	if got != want {
		t.Errorf("timings = %+v, want %+v", got, want)
	}
}

// A combo counter tells how long ago its hit count changed (that tick being 1,
// the shake and the text effects of the lifebar start again then) and the damage
// percent it was last given with the hits.
func TestComboCounter_ChangedCountsTheTicksSinceTheHitsChanged(t *testing.T) {
	cfg := sharedlifebar.Combo{ShowSpeed: 2, HideSpeed: 1, DisplayTime: 90}
	var c ComboCounter
	c.Step(cfg, 320, Combo{Received: 2, Hits: 2, Damage: 40, Percent: 4.5})
	if c.Changed != 1 || c.Percent != 4.5 {
		t.Fatalf("first step: changed %d percent %v, want 1 and 4.5", c.Changed, c.Percent)
	}
	c.Step(cfg, 320, Combo{Received: 2, Hits: 2, Damage: 40, Percent: 4.5})
	c.Step(cfg, 320, Combo{Received: 2, Hits: 2, Damage: 40, Percent: 4.5})
	if c.Changed != 3 {
		t.Errorf("changed after two more ticks = %d, want 3", c.Changed)
	}
	c.Step(cfg, 320, Combo{Received: 3, Hits: 3, Damage: 60, Percent: 6})
	if c.Changed != 1 || c.Percent != 6 {
		t.Errorf("hits 2 to 3: changed %d percent %v, want 1 and 6", c.Changed, c.Percent)
	}
}

// The lifebar's [Time] framespercount is how many ticks a count of the timer
// lasts (60 by default): the round lasts the time limit in counts, and the timer
// shows the counts left (Z-S Green counts one every 30 ticks).
func TestSetup_TheRoundTimerIsTheTimeLimitInCountsOfTheLifebarsFramesPerCount(t *testing.T) {
	for _, c := range []struct{ perCount, want int }{{0, 5940}, {60, 5940}, {30, 2970}, {1, 99}} {
		if got := (Setup{TimeLimitSeconds: 99, FramesPerCount: c.perCount}).RoundTimerTicks(); got != c.want {
			t.Errorf("framespercount %d: %d ticks, want %d", c.perCount, got, c.want)
		}
	}
	if got := (Setup{FramesPerCount: 30}).RoundTimerTicks(); got != UnlimitedTimer {
		t.Errorf("no time limit: %d, want unlimited", got)
	}
}

func TestLifebarSetup_CarriesTheFramesPerCount(t *testing.T) {
	lb := &sharedlifebar.Lifebar{}
	lb.Time.FramesPerCount = 30
	var setup Setup
	setup.useLifebar(&HUDLifebar{Lifebar: lb})
	if setup.FramesPerCount != 30 {
		t.Errorf("setup FramesPerCount = %d, want the lifebar's 30", setup.FramesPerCount)
	}
}
