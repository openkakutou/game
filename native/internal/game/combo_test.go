package game

import (
	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/game/native/internal/mode"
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
	c.Step(cfg, 320, 0, 0, 0)
	if c.Visible(cfg) || c.X != -80 {
		t.Fatalf("idle counter visible %v at %v, want hidden at -80", c.Visible(cfg), c.X)
	}
	c.Step(cfg, 320, 1, 50, 0)
	c.Step(cfg, 320, 2, 100, 0)
	if !c.Visible(cfg) || c.Hits != 2 || c.Damage != 100 {
		t.Fatalf("2-hit combo: visible %v hits %d damage %d, want shown 2 hits for 100", c.Visible(cfg), c.Hits, c.Damage)
	}
	ticks := 0
	for ; c.X != 0 && ticks < 50; ticks++ {
		c.Step(cfg, 320, 2, 100, 0)
	}
	if c.X != 0 {
		t.Fatal("never slid in")
	}
	for range 30 {
		c.Step(cfg, 320, 0, 0, 0)
	}
	if c.Visible(cfg) {
		t.Errorf("still visible at %v after the combo ended and its display time", c.X)
	}
}

func TestComboCounter_OneHitShowsNothing(t *testing.T) {
	cfg := comboCfg()
	var c ComboCounter
	for range 20 {
		c.Step(cfg, 320, 1, 50, 0)
	}
	if c.Visible(cfg) || c.Hits != 0 {
		t.Errorf("single hit shown: %+v", c)
	}
}

// hitTick shows trackDamage the fighter in slot as the engine leaves it after
// a tick in which it took a hit: in the hit state with count hits taken, the
// last one guarded or not.
func hitTick(m *Match, slot, count int, guarded bool) {
	ctx := &m.runtime(slot).Context
	ctx.MoveType, ctx.GetHit.HitCount, ctx.GetHit.Guarded = 'H', count, guarded
	m.trackDamage()
}

// recoverTick has the fighter in slot leave the hit state.
func recoverTick(m *Match, slot int) {
	m.runtime(slot).Context.MoveType = 'I'
	m.trackDamage()
}

// wantCombo fails the test unless side's combo count is want.
func wantCombo(t *testing.T, m *Match, side, want int, when string) {
	t.Helper()
	if got := m.ComboHits(side); got != want {
		t.Errorf("%s: ComboHits(%d) = %d, want %d", when, side, got, want)
	}
}

// char.go:12081-12085, fightscreen.go:6185-6190: each unguarded hit adds its
// numhits (1) to the hitting side's combo count, which stays while the opponent is
// being hit.
func TestMatch_ComboCountAddsEachHitTheOpponentTakes(t *testing.T) {
	m := &Match{}
	hitTick(m, 1, 1, false)
	wantCombo(t, m, 0, 1, "first hit")
	hitTick(m, 1, 2, false)
	hitTick(m, 1, 3, false)
	wantCombo(t, m, 0, 3, "third hit")
	wantCombo(t, m, 1, 0, "the side that was hit")
}

// char.go:12081-12085: only hitResult 1 (a hit) adds to the count, a guarded
// hit (2) does not: Ikemen GO's recording reads 0 after one guarded hit.
func TestMatch_ComboCountIgnoresAGuardedHit(t *testing.T) {
	m := &Match{}
	hitTick(m, 1, 1, true)
	wantCombo(t, m, 0, 0, "one guarded hit")
	hitTick(m, 1, 2, true)
	wantCombo(t, m, 0, 0, "two guarded hits")
	hitTick(m, 1, 3, false)
	wantCombo(t, m, 0, 1, "a hit after the guarded ones adds 1, not the engine's count of 3")
}

// A fighter that leaves its guard and is hit within the tick: the engine
// starts its hit count over at 1, the count the guarded hit had left.
// Ikemen GO counts the new hit (char.go:12677-12679, 12084-12085).
func TestMatch_ComboCountCountsAHitOnTheTickAGuardEnds(t *testing.T) {
	m := &Match{}
	hitTick(m, 1, 1, true)
	hitTick(m, 1, 1, false)
	wantCombo(t, m, 0, 1, "hit as the guard ends")
	hitTick(m, 1, 2, false)
	wantCombo(t, m, 0, 2, "second hit")
}

// Hit detection skips a fighter on standby (char.go:14145-14148), so it never
// adds to the count.
func TestMatch_ComboCountIgnoresATagMemberOnStandby(t *testing.T) {
	m := teamMatchFlow(t, [2]Team{simul2, tag2}, true).Match
	m.team.Match.State.SetStandby(1, true)
	m.team.Match.State.SetStandby(3, false)
	hitTick(m, 1, 6, false)
	hitTick(m, 3, 2, false)
	wantCombo(t, m, 0, 2, "partner on standby")
}

// char.go:12644-12649, fightscreen.go:2629-2630: a guard drops the hits
// the fighter received, and with nobody else hit the combo count with them.
func TestMatch_ComboCountEndsWhenTheOpponentGuards(t *testing.T) {
	m := &Match{}
	hitTick(m, 1, 1, false)
	hitTick(m, 1, 2, false)
	hitTick(m, 1, 3, true)
	wantCombo(t, m, 0, 0, "guard in a combo")
}

// fightscreen.go:2629-2630: the count resets on the tick nobody is getting
// hit, and a later hit starts from 1.
func TestMatch_ComboCountResetsWhenTheOpponentRecovers(t *testing.T) {
	m := &Match{}
	hitTick(m, 1, 1, false)
	hitTick(m, 1, 2, false)
	recoverTick(m, 1)
	wantCombo(t, m, 0, 0, "recovered")
	hitTick(m, 1, 1, false)
	wantCombo(t, m, 0, 1, "hit again")
}

// Each side keeps its own count: both fighters hit on the same tick.
func TestMatch_ComboCountKeepsOneCountPerSide(t *testing.T) {
	m := &Match{}
	hitTick(m, 1, 1, false)
	hitTick(m, 1, 2, false)
	hitTick(m, 0, 1, false)
	wantCombo(t, m, 0, 2, "P1 combo")
	wantCombo(t, m, 1, 1, "P2 combo")
}

// fightscreen.go:6181-6184, 5596-5604: the count
// is the team's, so partners taking turns hit different enemies and it still
// adds up; it ends only when no enemy of the side is being hit.
func TestMatch_ComboCountAddsUpAcrossTheOpposingTeamMembers(t *testing.T) {
	m := teamMatchFlow(t, [2]Team{simul2, simul2}, true).Match
	hitTick(m, 1, 1, false)
	hitTick(m, 3, 1, false)
	wantCombo(t, m, 0, 2, "one hit on each opponent")
	recoverTick(m, 1)
	wantCombo(t, m, 0, 2, "the leader recovered, the partner is still hit")
	hitTick(m, 3, 2, false)
	wantCombo(t, m, 0, 3, "the partner hit again")
	recoverTick(m, 3)
	wantCombo(t, m, 0, 0, "nobody hit")
	wantCombo(t, m, 1, 0, "the other side")
}

// system.go:2935-2945 (character update, combo step, then hit detection): a fighter that leaves the hit state and is hit again within one
// tick ends the combo first, so the count restarts at that hit.
func TestMatch_ComboCountRestartsWhenTheHitCountRestartsInOneTick(t *testing.T) {
	m := &Match{}
	hitTick(m, 1, 1, false)
	hitTick(m, 1, 2, false)
	hitTick(m, 1, 3, false)
	hitTick(m, 1, 1, false)
	wantCombo(t, m, 0, 1, "recovered and hit again within a tick")
}

// fightscreen.go:5599: a knocked out opponent lying in 5150 ends the combo.
func TestMatch_ComboEndsOnAnOpponentLyingKO(t *testing.T) {
	m := &Match{}
	opp := &m.runtimes[1].Context
	opp.Health, opp.StateNo = 0, 5100
	hitTick(m, 1, 4, false)
	wantCombo(t, m, 0, 4, "falling KO")
	opp.StateNo = koLieState
	m.trackDamage()
	wantCombo(t, m, 0, 0, "lying KO")
}

// system.go:2512: a new round starts every count at 0.
func TestMatch_ComboCountStartsAgainWithTheRound(t *testing.T) {
	m := teamMatchFlow(t, [2]Team{simul2, simul2}, true).Match
	hitTick(m, 1, 2, false)
	m.startRound()
	wantCombo(t, m, 0, 0, "new round")
}

// char.go:12826: the camera follows only the fighters whose movecamera x is on.
func TestMatch_CameraFollowsOnlyMoveCameraFighters(t *testing.T) {
	m := &Match{}
	setX(m, 0, -50)
	setX(m, 1, 80)
	m.runtimes[0].Context.MoveCamera = [2]bool{true, true}
	m.runtimes[1].Context.MoveCamera = [2]bool{false, true}
	if got := m.cameraTargets(); !got.HasX || got.Leftest != -50 || got.Rightest != -50 {
		t.Errorf("targets = %+v, want P1 only", got)
	}
	m.runtimes[0].Context.MoveCamera[0] = false
	if got := m.cameraTargets(); got.HasX {
		t.Error("no fighter followed, want none")
	}
}

// Ikemen GO counts the hits of every fighter of the opposing side
// (fightscreen.go:5596-5604, char.go:12084-12085): the hits add up over the
// members, and only the opponents' side counts.
func TestMatch_ComboAddsUpTheOpponentSidesFightersOnTheField(t *testing.T) {
	for _, c := range []struct {
		name  string
		setup func(m *Match)
		want  int
	}{
		{"a hit on the partner alone", func(m *Match) { hitTick(m, 3, 3, false) }, 3},
		{"both opponents hit", func(m *Match) { hitTick(m, 1, 2, false); hitTick(m, 3, 3, false) }, 5},
		{"only the opponent side counts", func(m *Match) { hitTick(m, 0, 4, false); hitTick(m, 3, 3, false) }, 3},
	} {
		t.Run(c.name, func(t *testing.T) {
			m := teamMatchFlow(t, [2]Team{simul2, simul2}, true).Match
			c.setup(m)
			wantCombo(t, m, 0, c.want, c.name)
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

// A defender that leaves the hit state and is hit again within one tick never
// shows a non-hit state to trackDamage; the engine restarts its hit count at 1
// then (tick.go: hitCount = 1 unless the defender is in MoveType H), so the
// combo's damage starts afresh with this tick's loss (char.go:12678).
func TestMatch_ComboDamageStartsAfreshWhenTheHitCountRestartsInOneTick(t *testing.T) {
	m := teamMatchFlow(t, [2]Team{simul2, simul2}, true).Match
	m.trackDamage()
	full := m.FighterState(1).Health
	hit := func(slot, hits, health int) {
		ctx := &m.runtime(slot).Context
		ctx.MoveType, ctx.GetHit.HitCount = 'H', hits
		m.fighterState(slot).Health, ctx.Health = health, health
		m.trackDamage()
	}
	hit(3, 1, full-50)
	hit(3, 2, full-120)
	hit(3, 1, full-150) // recovered and hit again: count back to 1
	if got := m.ComboDamage(0); got != 30 {
		t.Errorf("count restarted from 2: damage = %d, want only the new hit's 30", got)
	}
	hit(1, 1, full-40)
	hit(1, 1, full-65) // a fall's damage after a single hit (HitFallDamage)
	if got := m.ComboDamage(0); got != 30+40+25 {
		t.Errorf("a loss at count 1 after a single hit: damage = %d, want 30 + the hit's 40 + the fall's 25", got)
	}
}

// Life gained while hit (a heal) is not damage and takes none from the combo.
func TestMatch_ComboDamageIgnoresLifeGainedWhileHit(t *testing.T) {
	m := teamMatchFlow(t, [2]Team{simul2, simul2}, true).Match
	m.trackDamage()
	full := m.FighterState(1).Health
	hit := func(hits, health int) {
		ctx := &m.runtime(3).Context
		ctx.MoveType, ctx.GetHit.HitCount = 'H', hits
		ctx.Health = health
		m.trackDamage()
	}
	hit(1, full-50)
	hit(1, full-20)
	if got := m.ComboDamage(0); got != 50 {
		t.Errorf("after a heal: damage = %d, want 50", got)
	}
}

// A Tag partner waiting on standby adds none of its damage to the combo.
func TestMatch_ComboDamageIgnoresATagMemberOnStandby(t *testing.T) {
	m := teamMatchFlow(t, [2]Team{simul2, tag2}, true).Match
	m.team.Match.State.SetStandby(1, true)
	m.team.Match.State.SetStandby(3, false)
	m.trackDamage()
	for slot, dmg := range map[int]int{1: 40, 3: 15} {
		ctx := &m.runtime(slot).Context
		ctx.MoveType, ctx.GetHit.HitCount = 'H', 2
		ctx.Health -= dmg
	}
	m.trackDamage()
	if got := m.ComboDamage(0); got != 15 {
		t.Errorf("damage = %d, want the fighter on the field's 15 without the standby member's 40", got)
	}
}

// Through real ticks (StepSlots), a hit's damage reaches the combo: the first
// hit included, equal to the life the defender lost.
func TestFlow_RealHitReachesTheComboDamageEqualToTheLifeLost(t *testing.T) {
	f := teamMatchFlow(t, [2]Team{{Mode: mode.TeamSingle, Size: 1}, {Mode: mode.TeamSingle, Size: 1}}, true)
	m := f.Match
	tickUntil(t, f, 2000, inFight(f))
	start := m.FighterState(1).Health
	buttons := []string{"x", "y", "z", "a", "b", "c"}
	for tick := range 3000 {
		walk := input.TickInput{Right: true, Buttons: map[string]bool{buttons[tick/6%len(buttons)]: true}}
		f.Tick([2]input.TickInput{walk, {}})
		lost := start - m.FighterState(1).Health
		if lost > 0 {
			if got := m.ComboDamage(0); got != lost {
				t.Fatalf("ComboDamage(0) = %d, life lost = %d", got, lost)
			}
			if m.ComboHits(0) < 1 {
				t.Fatalf("hit landed but ComboHits = 0")
			}
			return
		}
	}
	t.Fatal("no hit landed in 3000 ticks")
}

// The combo ends once the knocked out fighter lies in state 5150 (Ikemen GO
// fightscreen.go:2628-2631), so the engine's comboCount trigger falls then and
// the lifebar's "NICE COMBO" message (data/functions.zss IkSys_ComboCount) comes.
func TestFlow_ComboCountTriggerFallsWhenTheKnockedOutFighterLies(t *testing.T) {
	f := teamMatchFlow(t, [2]Team{{Mode: mode.TeamSingle, Size: 1}, {Mode: mode.TeamSingle, Size: 1}}, false)
	m := f.Match
	tickUntil(t, f, 2000, inFight(f))
	m.fighterState(1).Health = 60
	m.runtime(1).Context.Health = 60
	peak := 0
	for tick := range 3000 {
		// 70 ticks forward, then a punch (x held 3 ticks, released 12) as the recording does.
		in := input.TickInput{Right: tick < 70}
		if tick >= 70 && (tick-70)%15 < 3 {
			in = input.TickInput{Buttons: map[string]bool{"x": true}}
		}
		f.Tick([2]input.TickInput{in, {}})
		count := m.runtime(0).Context.ComboCount
		peak = max(peak, count)
		if m.runtime(1).Context.StateNo == koLieState {
			if peak < 2 {
				t.Fatalf("the combo peaked at %d hits, want at least 2", peak)
			}
			if count != 0 {
				t.Errorf("comboCount = %d with the knocked out fighter lying, want 0", count)
			}
			return
		}
	}
	t.Fatalf("never lay: peak %d life %d state %d x %v %v", peak, m.runtime(1).Context.Health, m.runtime(1).Context.StateNo, m.runtime(0).Context.StateNo, m.FighterState(0).Health)
}
