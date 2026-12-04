package game

import (
	"testing"

	sharedlifebar "github.com/openkakutou/lifebar"
)

func comboCfg() sharedlifebar.Combo {
	return sharedlifebar.Combo{StartX: -40, DisplayTime: 10, ShowSpeed: 2, HideSpeed: 40}
}

// fs.go:2616-2704: hidden at start.x*2, slides in from a 2-hit combo, stays
// displaytime ticks once shown, then slides back out.
func TestComboCounter_SlidesInStaysThenOut(t *testing.T) {
	cfg := comboCfg()
	var c ComboCounter
	c.Step(cfg, 320, 0, 1000)
	if c.Visible(cfg) || c.X != -80 {
		t.Fatalf("idle counter visible %v at %v, want hidden at -80", c.Visible(cfg), c.X)
	}
	c.Step(cfg, 320, 1, 950)
	c.Step(cfg, 320, 2, 900)
	if !c.Visible(cfg) || c.Hits != 2 || c.Damage != 50 {
		t.Fatalf("2-hit combo: visible %v hits %d damage %d, want shown 2 hits for 50", c.Visible(cfg), c.Hits, c.Damage)
	}
	ticks := 0
	for ; c.X != 0 && ticks < 50; ticks++ {
		c.Step(cfg, 320, 2, 900)
	}
	if c.X != 0 {
		t.Fatal("never slid in")
	}
	for range 30 {
		c.Step(cfg, 320, 0, 900)
	}
	if c.Visible(cfg) {
		t.Errorf("still visible at %v after the combo ended and its display time", c.X)
	}
}

func TestComboCounter_OneHitShowsNothing(t *testing.T) {
	cfg := comboCfg()
	var c ComboCounter
	for range 20 {
		c.Step(cfg, 320, 1, 900)
	}
	if c.Visible(cfg) || c.Hits != 0 {
		t.Errorf("single hit shown: %+v", c)
	}
}

func TestMatch_ComboHitsAreTheOpponentsWhileItIsHit(t *testing.T) {
	m := &Match{}
	m.runtimes[1].Context.MoveType = 'H'
	m.runtimes[1].Context.GetHit.HitCount = 3
	if got := m.ComboHits(0); got != 3 {
		t.Errorf("P1 combo = %d, want 3", got)
	}
	m.runtimes[1].Context.MoveType = 'I'
	if got := m.ComboHits(0); got != 0 {
		t.Errorf("opponent recovered: combo = %d, want 0", got)
	}
	if got := m.ComboHits(1); got != 0 {
		t.Errorf("P2 combo = %d, want 0", got)
	}
}

// fs.go:5598: a knocked out opponent lying in 5150 ends the combo.
func TestMatch_ComboEndsOnAnOpponentLyingKO(t *testing.T) {
	m := &Match{}
	opp := &m.runtimes[1].Context
	opp.MoveType, opp.GetHit.HitCount, opp.Health = 'H', 4, 0
	opp.StateNo = 5100
	if got := m.ComboHits(0); got != 4 {
		t.Errorf("falling KO: combo = %d, want 4", got)
	}
	opp.StateNo = koLieState
	if got := m.ComboHits(0); got != 0 {
		t.Errorf("lying KO: combo = %d, want 0", got)
	}
}

// char.go:12826: the camera follows only the fighters whose movecamera x is on.
func TestMatch_CameraFollowsOnlyMoveCameraFighters(t *testing.T) {
	m := &Match{}
	m.State.Fighters[0].Position.X, m.State.Fighters[1].Position.X = -50, 80
	m.runtimes[0].Context.MoveCamera = [2]bool{true, true}
	m.runtimes[1].Context.MoveCamera = [2]bool{false, true}
	if l, r, ok := m.cameraTargets(); !ok || l != -50 || r != -50 {
		t.Errorf("targets = %v %v %v, want P1 only", l, r, ok)
	}
	m.runtimes[0].Context.MoveCamera[0] = false
	if _, _, ok := m.cameraTargets(); ok {
		t.Error("no fighter followed, want none")
	}
}

// Ikemen GO sums the hits and the damage of the combos on the opponent side's
// members (fightscreen.go:5596-5604).
func TestMatch_ComboAddsUpTheOpponentSidesFightersOnTheField(t *testing.T) {
	hit := func(m *Match, slot, hits int) {
		ctx := &m.runtime(slot).Context
		ctx.MoveType, ctx.GetHit.HitCount = 'H', hits
	}
	for _, c := range []struct {
		name  string
		teams [2]Team
		setup func(m *Match)
		want  int
	}{
		{"a hit on the partner alone", [2]Team{simul2, simul2}, func(m *Match) { hit(m, 3, 3) }, 3},
		{"both opponents hit", [2]Team{simul2, simul2}, func(m *Match) { hit(m, 1, 2); hit(m, 3, 3) }, 5},
		{"only the opponent side counts", [2]Team{simul2, simul2}, func(m *Match) { hit(m, 0, 4); hit(m, 3, 3) }, 3},
		{"a Tag partner on standby is ignored", [2]Team{simul2, tag2}, func(m *Match) {
			m.team.Match.State.SetStandby(1, true)
			m.team.Match.State.SetStandby(3, false)
			hit(m, 1, 6)
			hit(m, 3, 2)
		}, 2},
	} {
		t.Run(c.name, func(t *testing.T) {
			m := teamMatchFlow(t, c.teams, true).Match
			c.setup(m)
			if got := m.ComboHits(0); got != c.want {
				t.Errorf("ComboHits(0) = %d, want %d", got, c.want)
			}
		})
	}
}

// The life the combo's damage is taken from is the sum of the same members'.
func TestMatch_ComboLifeAddsUpTheOpponentSidesFightersOnTheField(t *testing.T) {
	m := teamMatchFlow(t, [2]Team{simul2, tag2}, true).Match
	m.fighterState(1).Health, m.fighterState(3).Health = 700, 400
	m.team.Match.State.SetStandby(1, false)
	m.team.Match.State.SetStandby(3, true)
	if got := m.ComboLife(0); got != 700 {
		t.Errorf("Tag side with its second member waiting: life = %d, want its leader's 700", got)
	}
	m.team.Match.State.SetStandby(1, true)
	m.team.Match.State.SetStandby(3, false)
	if got := m.ComboLife(0); got != 400 {
		t.Errorf("after the switch: life = %d, want 400", got)
	}
	simul := teamMatchFlow(t, [2]Team{simul2, simul2}, true).Match
	simul.fighterState(1).Health, simul.fighterState(3).Health = 700, 400
	if got := simul.ComboLife(0); got != 1100 {
		t.Errorf("Simul side: life = %d, want 700 + 400", got)
	}
	one := toMatch(t).Match
	one.State.Fighters[1].Health = 650
	if got := one.ComboLife(0); got != 650 {
		t.Errorf("one-on-one: life = %d, want the opponent's 650", got)
	}
}

// A hit on the Simul partner (slot 3) is side 0's combo, not side 1's: the
// flow steps counter 0 with the hits and damage of the opposing side's
// fighters added up (fightscreen.go:5596-5604, cd[1-teamside]).
func TestFlow_SimulPartnerHitReachesTheCounterOfTheHittingSide(t *testing.T) {
	f := teamMatchFlow(t, [2]Team{simul2, simul2}, true)
	f.Lifebar = &HUDLifebar{Lifebar: &sharedlifebar.Lifebar{Combo: [2]sharedlifebar.Combo{comboCfg(), comboCfg()}, Localcoord: [2]int{320, 240}}}
	m := f.Match
	f.stepCombos() // nobody hit: the baseline life
	hit := func(slot int, hits, health int) {
		ctx := &m.runtime(slot).Context
		ctx.MoveType, ctx.GetHit.HitCount = 'H', hits
		m.fighterState(slot).Health, ctx.Health = health, health
	}
	hit(3, 1, 950)
	f.stepCombos()
	hit(3, 2, 900)
	hit(1, 1, 980)
	f.stepCombos()
	if f.Combos[0].Hits != 3 || f.Combos[0].Damage != 70 {
		t.Errorf("side 0 counter = %d hits for %d, want 3 hits (2 + 1) for 70 (the life lost since the combo's first hit: partner 50, leader 20)", f.Combos[0].Hits, f.Combos[0].Damage)
	}
	if f.Combos[1].Hits != 0 || f.Combos[1].Damage != 0 {
		t.Errorf("side 1 counter = %d hits for %d, want none", f.Combos[1].Hits, f.Combos[1].Damage)
	}
}
