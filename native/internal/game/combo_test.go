package game

import (
	"testing"

	engine "github.com/openkakutou/engine/v2"
	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/game/native/internal/mode"
	sharedlifebar "github.com/openkakutou/lifebar"
)

func comboCfg() sharedlifebar.Combo {
	return sharedlifebar.Combo{StartX: -40, DisplayTime: 10, ShowSpeed: 2, HideSpeed: 40}
}

// fightscreen.go:2496-2581: hidden at start.x*2, slides in from a 2-hit combo, stays
// displaytime ticks once shown, then slides back out.
func TestComboCounter_SlidesInStaysThenOut(t *testing.T) {
	cfg := comboCfg()
	var c ComboCounter
	c.Step(cfg, 320, Combo{})
	if c.Visible(cfg) || c.X != -80 {
		t.Fatalf("idle counter visible %v at %v, want hidden at -80", c.Visible(cfg), c.X)
	}
	c.Step(cfg, 320, Combo{Received: 1, Hits: 1, Damage: 50})
	c.Step(cfg, 320, Combo{Received: 2, Hits: 2, Damage: 100})
	if !c.Visible(cfg) || c.Hits != 2 || c.Damage != 100 {
		t.Fatalf("2-hit combo: visible %v hits %d damage %d, want shown 2 hits for 100", c.Visible(cfg), c.Hits, c.Damage)
	}
	ticks := 0
	for ; c.X != 0 && ticks < 50; ticks++ {
		c.Step(cfg, 320, Combo{Received: 2, Hits: 2, Damage: 100})
	}
	if c.X != 0 {
		t.Fatal("never slid in")
	}
	for range 30 {
		c.Step(cfg, 320, Combo{})
	}
	if c.Visible(cfg) {
		t.Errorf("still visible at %v after the combo ended and its display time", c.X)
	}
}

func TestComboCounter_OneHitShowsNothing(t *testing.T) {
	cfg := comboCfg()
	var c ComboCounter
	for range 20 {
		c.Step(cfg, 320, Combo{Received: 1, Hits: 1, Damage: 50})
	}
	if c.Visible(cfg) || c.Hits != 0 {
		t.Errorf("single hit shown: %+v", c)
	}
}

// v1.0.0, fightscreen.go:2500-2503: a combo of the same hits and damage as the
// last one is shown again, though the count of the side never fell: its
// opponents took turns, the received hits fell under 2.
func TestComboCounter_ACombosOpponentsTakingTurnsStartANewOne(t *testing.T) {
	cfg := comboCfg()
	var c ComboCounter
	c.Step(cfg, 320, Combo{Received: 2, Hits: 2, Damage: 100})
	c.Step(cfg, 320, Combo{Received: 2, Hits: 2, Damage: 100})
	if c.Changed != 2 {
		t.Fatalf("changed = %d, want 2: the same combo goes on", c.Changed)
	}
	c.Step(cfg, 320, Combo{Received: 1, Hits: 2, Damage: 100})
	if c.Changed != 1 {
		t.Errorf("changed = %d with 1 received hit left, want 1: a new combo", c.Changed)
	}
}

// received leaves the fighter in slot as the engine does once it took hits.
func received(m *Match, slot, hits, damage int) {
	ctx := &m.runtime(slot).Context
	ctx.BeforeHits.ReceivedHits, ctx.ReceivedDamage = hits, damage
}

// v1.0.0, fightscreen.go:5466-5491: the hits, the damage and its percent are
// those of the fighters of the other side that have received hits.
func TestMatch_ComboAddsUpTheOpponentsThatReceivedHits(t *testing.T) {
	m := teamMatchFlow(t, [2]Team{simul2, simul2}, true).Match
	half, tenth := m.LifeMaxOf(1)/2, m.LifeMaxOf(3)/10
	m.runtime(0).Context.BeforeHits.ComboCount, m.runtime(2).Context.BeforeHits.ComboCount = 5, 5
	received(m, 1, 2, half)
	received(m, 3, 1, tenth)
	received(m, 0, 4, 40)
	if got, want := m.Combo(0), (Combo{Received: 3, Hits: 5, Damage: half + tenth, Percent: 30}); got != want {
		t.Errorf("combo = %+v, want %+v", got, want)
	}
	received(m, 3, 0, tenth)
	if got, want := m.Combo(0), (Combo{Received: 2, Hits: 5, Damage: half, Percent: 50}); got != want {
		t.Errorf("one opponent recovered: combo = %+v, want %+v", got, want)
	}
}

// fightscreen.go:5473: a knocked out fighter counts until it lies in 5150.
func TestMatch_ComboLeavesOutAnOpponentLyingKnockedOut(t *testing.T) {
	m := teamMatchFlow(t, [2]Team{simul2, simul2}, true).Match
	received(m, 1, 4, 100)
	m.runtime(1).Context.Health = 0
	if got := m.Combo(0).Damage; got != 100 {
		t.Errorf("falling: damage = %d, want 100", got)
	}
	m.runtime(1).Context.OverKO = true
	if got := m.Combo(0); got.Damage != 0 || got.Received != 0 {
		t.Errorf("lying: combo = %+v, want no damage and no received hit", got)
	}
}

// fightscreen.go:5469-5479: every char of the side counts, its helpers too.
func TestMatch_ComboCountsAHelperHit(t *testing.T) {
	m := teamMatchFlow(t, [2]Team{simul2, simul2}, true).Match
	runtime := m.runtime(1)
	runtime.Helpers = append(runtime.Helpers, engine.Helper{})
	helper := &runtime.Helpers[len(runtime.Helpers)-1].Context
	helper.Health, helper.LifeMax = 150, 200
	helper.BeforeHits.ReceivedHits, helper.ReceivedDamage = 2, 50
	if got, want := m.Combo(0), (Combo{Received: 2, Damage: 50, Percent: 25}); got != want {
		t.Errorf("combo = %+v, want %+v", got, want)
	}
	if got := m.Combo(1); got != (Combo{}) {
		t.Errorf("its own side has a combo: %+v", got)
	}
}

func TestMatch_ComboStartsAgainWithTheRound(t *testing.T) {
	a, b := kfmPair(t)
	m, err := NewMatch(a, b, wideStage(), Setup{Rounds: 3})
	if err != nil {
		t.Fatal(err)
	}
	received(m, 1, 2, 100)
	m.runtimes[0].Context.BeforeHits.ComboCount = 2
	if err := m.NextRound(); err != nil {
		t.Fatal(err)
	}
	if got := m.Combo(0); got != (Combo{}) {
		t.Errorf("combo in the new round = %+v, want none", got)
	}
}

// hitAddFighter is the reference kfm whose standing light punch adds 2 hits when
// it lands.
func hitAddFighter(t *testing.T) *Fighter {
	t.Helper()
	const addsTwo = `
[Statedef 200]
type = S
movetype = A
physics = S
anim = 200
ctrl = 0

[State 200, hit]
type = HitDef
trigger1 = time = 0
attr = S, NA
damage = 23, 0
hitflag = MAF
pausetime = 8, 8
ground.hittime = 60
ground.velocity = 0
air.velocity = 0, 0

[State 200, add]
type = HitAdd
trigger1 = movehit = 1
persistent = 0
value = 2

[State 200, end]
type = ChangeState
trigger1 = animtime = 0
value = 0
ctrl = 1
`
	return kfmWith(t, "", addsTwo)
}

// v1.0.0, char.go:7521-7553: a HitAdd adds to the hits the target received and
// to the combo of its side, which the lifebar shows with the damage of the hit.
func TestFlow_AHitAddCountsInTheComboShown(t *testing.T) {
	m, err := NewMatch(hitAddFighter(t), hitAddFighter(t), wideStage(), Setup{Rounds: 1})
	if err != nil {
		t.Fatal(err)
	}
	var counter ComboCounter
	most := Combo{}
	for tick := range 1500 {
		in := input.TickInput{Right: tick%40 < 30}
		if tick%40 >= 30 {
			in = input.TickInput{Buttons: map[string]bool{"x": tick%40 < 34}}
		}
		if err := m.Step([2]input.TickInput{in, {}}); err != nil {
			t.Fatal(err)
		}
		combo := m.Combo(0)
		counter.Step(comboCfg(), 320, combo)
		if combo.Hits > most.Hits {
			most = combo
		}
		if most.Hits >= 3 {
			break
		}
	}
	if most.Hits != 3 || most.Received != 3 || most.Damage != 23 {
		t.Errorf("combo = %+v, want 3 hits (1 and the 2 of the HitAdd) for 23", most)
	}
	if counter.Hits != 3 {
		t.Errorf("counter shows %d hits, want 3", counter.Hits)
	}
}

// A hit on the Simul partner (slot 3) is side 0's combo, not side 1's.
func TestFlow_SimulPartnerHitReachesTheCounterOfTheHittingSide(t *testing.T) {
	f := teamMatchFlow(t, [2]Team{simul2, simul2}, true)
	f.Lifebar = &HUDLifebar{Lifebar: &sharedlifebar.Lifebar{Combo: [2]sharedlifebar.Combo{comboCfg(), comboCfg()}, Localcoord: [2]int{320, 240}}}
	received(f.Match, 3, 2, 100)
	received(f.Match, 1, 1, 20)
	f.Match.runtime(0).Context.BeforeHits.ComboCount = 3
	f.stepCombos()
	if f.Combos[0].Hits != 3 || f.Combos[0].Damage != 120 {
		t.Errorf("side 0 counter = %d hits for %d, want 3 hits for 120", f.Combos[0].Hits, f.Combos[0].Damage)
	}
	if f.Combos[1].Hits != 0 || f.Combos[1].Damage != 0 {
		t.Errorf("side 1 counter = %d hits for %d, want none", f.Combos[1].Hits, f.Combos[1].Damage)
	}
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
		before := m.ComboCount(0)
		f.Tick([2]input.TickInput{walk, {}})
		// The tick of the hit has neither its count nor its damage: both come with the next one.
		if before == 0 && m.ComboCount(0) > 0 && m.Combo(0) != (Combo{}) {
			t.Fatalf("Combo(0) = %+v on the tick of the hit, want none yet", m.Combo(0))
		}
		lost := start - m.FighterState(1).Health
		if lost > 0 {
			if got := m.Combo(0).Damage; got != lost {
				t.Fatalf("Combo(0).Damage = %d, life lost = %d", got, lost)
			}
			if m.Combo(0).Hits < 1 {
				t.Fatalf("hit landed but the combo has none")
			}
			return
		}
	}
	t.Fatal("no hit landed in 3000 ticks")
}

// koLyingState is the state a knocked out fighter lies in (common1.cns).
const koLyingState = 5150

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
		if m.runtime(1).Context.StateNo == koLyingState {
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
