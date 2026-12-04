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
	c.Step(cfg, 320, 0, 0)
	if c.Visible(cfg) || c.X != -80 {
		t.Fatalf("idle counter visible %v at %v, want hidden at -80", c.Visible(cfg), c.X)
	}
	c.Step(cfg, 320, 1, 50)
	c.Step(cfg, 320, 2, 100)
	if !c.Visible(cfg) || c.Hits != 2 || c.Damage != 100 {
		t.Fatalf("2-hit combo: visible %v hits %d damage %d, want shown 2 hits for 100", c.Visible(cfg), c.Hits, c.Damage)
	}
	ticks := 0
	for ; c.X != 0 && ticks < 50; ticks++ {
		c.Step(cfg, 320, 2, 100)
	}
	if c.X != 0 {
		t.Fatal("never slid in")
	}
	for range 30 {
		c.Step(cfg, 320, 0, 0)
	}
	if c.Visible(cfg) {
		t.Errorf("still visible at %v after the combo ended and its display time", c.X)
	}
}

func TestComboCounter_OneHitShowsNothing(t *testing.T) {
	cfg := comboCfg()
	var c ComboCounter
	for range 20 {
		c.Step(cfg, 320, 1, 50)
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

// Each fighter adds up the life it lost while hit and drops it when it leaves
// the hit state or guards (char.go:8954, 12647, 12678-12679); the combo's
// damage is the sum over the opponent side's fighters on the field that are
// being hit (fightscreen.go:5596-5604).
func TestMatch_ComboDamageAddsUpTheOpponentFightersThatAreHit(t *testing.T) {
	m := teamMatchFlow(t, [2]Team{simul2, simul2}, true).Match
	m.trackDamage() // everybody at full life
	hit := func(slot, hits, health int) {
		ctx := &m.runtime(slot).Context
		ctx.MoveType, ctx.GetHit.HitCount = 'H', hits
		m.fighterState(slot).Health, ctx.Health = health, health
		m.trackDamage()
	}
	full := m.FighterState(1).Health
	hit(3, 1, full-50)
	hit(3, 2, full-120)
	if got := m.ComboDamage(0); got != 120 {
		t.Errorf("one partner hit twice: damage = %d, want 50 + 70", got)
	}
	hit(1, 1, full-30)
	if got := m.ComboDamage(0); got != 150 {
		t.Errorf("both opponents hit: damage = %d, want 120 + 30", got)
	}
	if got := m.ComboDamage(1); got != 0 {
		t.Errorf("the other side's damage = %d, want 0", got)
	}
	m.runtime(3).Context.MoveType = 'I' // the partner recovers
	m.trackDamage()
	if got := m.ComboDamage(0); got != 30 {
		t.Errorf("partner recovered: damage = %d, want the leader's 30 alone", got)
	}
	// Back in the hit state it starts again from nothing.
	hit(3, 1, full-120-5)
	if got := m.ComboDamage(0); got != 35 {
		t.Errorf("partner hit again: damage = %d, want 30 + 5", got)
	}
	ctx := &m.runtime(1).Context
	ctx.GetHit.Guarded = true
	m.trackDamage()
	if got := m.ComboDamage(0); got != 5 {
		t.Errorf("leader guarded: damage = %d, want the partner's 5", got)
	}
}

// A hit on the Simul partner (slot 3) is side 0's combo, not side 1's: the
// flow steps counter 0 with the hits and damage of the opposing side's
// fighters added up (fightscreen.go:5596-5604, cd[1-teamside]).
func TestFlow_SimulPartnerHitReachesTheCounterOfTheHittingSide(t *testing.T) {
	f := teamMatchFlow(t, [2]Team{simul2, simul2}, true)
	f.Lifebar = &HUDLifebar{Lifebar: &sharedlifebar.Lifebar{Combo: [2]sharedlifebar.Combo{comboCfg(), comboCfg()}, Localcoord: [2]int{320, 240}}}
	m := f.Match
	m.trackDamage()
	f.stepCombos() // nobody hit
	full := m.FighterState(1).Health
	hit := func(slot, hits, health int) {
		ctx := &m.runtime(slot).Context
		ctx.MoveType, ctx.GetHit.HitCount = 'H', hits
		m.fighterState(slot).Health, ctx.Health = health, health
		m.trackDamage()
	}
	hit(3, 1, full-50)
	f.stepCombos()
	hit(3, 2, full-100)
	hit(1, 1, full-20)
	f.stepCombos()
	if f.Combos[0].Hits != 3 || f.Combos[0].Damage != 120 {
		t.Errorf("side 0 counter = %d hits for %d, want 3 hits (2 + 1) for 120 (partner 50 + 50, leader 20)", f.Combos[0].Hits, f.Combos[0].Damage)
	}
	if f.Combos[1].Hits != 0 || f.Combos[1].Damage != 0 {
		t.Errorf("side 1 counter = %d hits for %d, want none", f.Combos[1].Hits, f.Combos[1].Damage)
	}
}
