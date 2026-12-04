package game

import (
	"github.com/openkakutou/engine/v2/match"
	sharedlifebar "github.com/openkakutou/lifebar"
)

// koLieState is the state a knocked out fighter lies in (common1.cns 5150):
// Ikemen GO's SCF_over_ko, which ends the combo on it.
const koLieState = 5150

// ComboHits is the hits side's combo has landed on its opponents, added up
// over the members of the opposing side on the field while they stay hit and
// are not lying knocked out (Ikemen GO receivedHits, fightscreen.go:5596-5604).
// shortcut: guarded hits count, as the engine's ghv.hitcount does.
func (m *Match) ComboHits(side int) int {
	hits := 0
	for slot := 1 - side; slot < match.MaxPlayers; slot += 2 {
		if m.Present(slot) && !m.Standby(slot) {
			hits += m.hitsOn(slot)
		}
	}
	return hits
}

// ComboDamage is the damage of side's combo: the life its opponents on the
// field lost while hit, added up over those still being hit (Ikemen GO
// receivedDmg, fightscreen.go:5596-5604).
func (m *Match) ComboDamage(side int) int {
	damage := 0
	for slot := 1 - side; slot < match.MaxPlayers; slot += 2 {
		if m.Present(slot) && !m.Standby(slot) && m.hitsOn(slot) > 0 {
			damage += m.receivedDmg[slot]
		}
	}
	return damage
}

// trackDamage adds to each fighter's received damage the life it lost this
// tick while in the hit state, and drops it once the fighter guards or leaves
// the hit state (char.go:8954, 12647, 12678-12679).
// shortcut: the engine does not expose Ikemen GO's dizzy flag, which keeps
// the damage through a dizzy recovery; upgrade when it does.
func (m *Match) trackDamage() {
	for slot := range match.MaxPlayers {
		if !m.Present(slot) {
			continue
		}
		ctx := &m.runtime(slot).Context
		health := ctx.Health
		if ctx.MoveType != 'H' || ctx.GetHit.Guarded {
			m.receivedDmg[slot] = 0
		} else if lost := m.healthBefore[slot] - health; lost > 0 {
			m.receivedDmg[slot] += lost
		}
		m.healthBefore[slot] = health
	}
}

// hitsOn is the hits of the combo the fighter in slot is in.
func (m *Match) hitsOn(slot int) int {
	opp := &m.runtime(slot).Context
	if opp.MoveType != 'H' {
		return 0
	}
	if opp.Health <= 0 && opp.StateNo == koLieState {
		return 0
	}
	return opp.GetHit.HitCount
}

// ComboCounter is a side's lifebar combo counter (Ikemen GO
// FightScreenCombo.step, fs.go:2616-2704): it slides in once a combo
// reaches 2 hits, stays displaytime ticks after its last change, then slides
// out.
type ComboCounter struct {
	// Hits and Damage are the combo shown.
	Hits, Damage int
	// X is the counter's slide offset: 0 shown, start.x*2 hidden.
	X        float64
	rest     int
	newCombo bool
	started  bool
}

// Step advances the counter a tick: hits are the combo's, life the
// damage the life its opponents lost in it (Match.ComboDamage).
func (c *ComboCounter) Step(cfg sharedlifebar.Combo, localWidth, hits, damage int) {
	hidden := float64(cfg.StartX) * 2
	if !c.started {
		c.X, c.started = hidden, true
	}
	if hits < 2 && c.Hits >= 2 {
		c.newCombo = true
	}
	switch {
	case c.rest > 0:
		c.X -= c.X / float64(cfg.ShowSpeed)
		if c.X > -1 && c.X < 1 {
			c.X = 0
		}
	case hits < 2:
		c.X -= float64(cfg.HideSpeed) * float64(localWidth) / 320
		if c.X < hidden {
			c.X = hidden
		}
	}
	if c.X == 0 {
		c.rest--
	}
	if hits >= 2 && (c.newCombo || c.Hits != hits || c.Damage != damage) {
		c.rest = cfg.DisplayTime
		c.Hits, c.Damage, c.newCombo = hits, damage, false
	}
}

// Visible reports the counter on screen.
func (c *ComboCounter) Visible(cfg sharedlifebar.Combo) bool {
	return c.started && (c.rest > 0 || c.X != float64(cfg.StartX)*2)
}
