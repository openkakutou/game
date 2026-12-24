package game

import (
	"github.com/openkakutou/engine/v2/match"
	sharedlifebar "github.com/openkakutou/lifebar"
)

// koLieState is the state a knocked out fighter lies in (common1.cns 5150):
// Ikemen GO's SCF_over_ko, which ends the combo on it.
const koLieState = 5150

// ComboHits is side's combo count, Ikemen GO's sys.comboCount[side]: the hits
// its team landed (unguarded) since the last tick on which none of its
// opponents was being hit. It adds up over the opposing
// members, so partners taking turns still make one combo (char.go:12081-12085,
// fightscreen.go:2629-2630, 6181-6190).
func (m *Match) ComboHits(side int) int { return m.comboCount[side] }

// ComboDamage is the damage of side's combo: the life its opponents on the
// field lost while hit, added up over those still being hit (Ikemen GO
// receivedDmg, fightscreen.go:5596-5604).
func (m *Match) ComboDamage(side int) int {
	damage := 0
	for slot := 1 - side; slot < match.MaxPlayers; slot += 2 {
		if m.inCombo(slot) {
			damage += m.receivedDmg[slot]
		}
	}
	return damage
}

// ComboPercent is the damage of side's combo as a share of the life of what it
// hit, in percent: the mean over the opposing fighters in the combo of the
// damage each received over its life max (fightscreen.go:5595-5612).
func (m *Match) ComboPercent(side int) float64 {
	total, hit := 0.0, 0
	for slot := 1 - side; slot < match.MaxPlayers; slot += 2 {
		if m.inCombo(slot) {
			total += float64(m.receivedDmg[slot]) / float64(m.LifeMaxOf(slot)) * 100
			hit++
		}
	}
	if hit == 0 {
		return 0
	}
	return total / float64(hit)
}

// inCombo reports that the fighter in slot is on the field with hits received
// and not lying knocked out (Ikemen GO fightscreen.go:5599).
func (m *Match) inCombo(slot int) bool {
	if !m.Present(slot) || m.Standby(slot) || m.receivedHits[slot] == 0 {
		return false
	}
	ctx := &m.runtime(slot).Context
	return ctx.Health > 0 || ctx.StateNo != koLieState
}

// trackDamage follows each fighter's received hits and damage (Ikemen GO
// receivedHits and receivedDmg) and each side's combo count, after a tick.
// Ikemen GO's order within a tick is the character update, then the combo
// step, then hit detection (system.go:2935-2945), so here the fighters that
// left the hit state or guarded drop theirs first, a side none of whose
// opponents is hit starts its count over, and the hits landed this tick add
// to it (char.go:12081-12085, 12644-12649, 12677-12679, fightscreen.go:2629-2630).
//
// A fighter's hit count rising is a hit landed; falling is a fighter that
// recovered and was hit again within the tick (the engine restarts it at 1
// when the hit finds it outside the hit state, tick.go), which starts its
// damage afresh with this tick's loss. Any other loss while hit (a fall's
// damage, a throw's TargetLifeAdd) adds to the damage. A guarded hit adds
// nothing (the engine counts it in the fighter's hit count all the same).
// shortcut: a recovery and a new hit within one tick that restarts the count
// at the count an unguarded hit had left (1 over 1) is not seen; a guard clears the combo on its
// own tick, not once the guarder's hit pause ends; each hit counts 1, not its
// HitDef's numhits; the dizzy flag is not read. Upgrade when the engine
// reports the hits landed each tick, numhits and the dizzy flag (engine item
// 096).
func (m *Match) trackDamage() {
	var landed [match.MaxPlayers]int
	for slot := range match.MaxPlayers {
		if !m.Present(slot) {
			continue
		}
		ctx := &m.runtime(slot).Context
		health := ctx.Health
		lost := m.healthBefore[slot] - health
		hits := 0
		if ctx.MoveType == 'H' {
			hits = ctx.GetHit.HitCount
		}
		prev, guardedBefore := m.hitCountBefore[slot], m.guardedBefore[slot]
		guarded := ctx.MoveType == 'H' && ctx.GetHit.Guarded
		m.guardedBefore[slot] = guarded
		// An unguarded hit raises the count, unless it starts over: at a lower
		// count, or at the one a guarded hit had left.
		restarted := hits < prev || (hits == prev && hits > 0 && guardedBefore)
		switch {
		case ctx.MoveType != 'H' || guarded || m.Standby(slot):
			m.receivedDmg[slot], m.receivedHits[slot] = 0, 0
		case restarted:
			m.receivedDmg[slot], m.receivedHits[slot] = max(lost, 0), 0
			landed[slot] = hits
		default:
			landed[slot] = hits - prev
			if lost > 0 {
				m.receivedDmg[slot] += lost
			}
		}
		m.healthBefore[slot], m.hitCountBefore[slot] = health, hits
	}
	for side := range m.comboCount {
		if m.receivedBy(side) == 0 {
			m.comboCount[side] = 0
		}
	}
	for slot, hits := range landed {
		m.receivedHits[slot] += hits
		m.comboCount[1-slot%2] += hits
	}
	for side := range m.comboCount {
		if m.receivedBy(side) == 0 {
			m.endEngineCombo(side)
		}
	}
}

// endEngineCombo zeroes the comboCount trigger of side's fighters, as Ikemen
// GO's lifebar step zeroes sys.comboCount[side] (fightscreen.go:2628-2631). The
// engine only ends it when no opponent is in a hit state, which a fighter
// knocked out and lying in state 5150 still is.
func (m *Match) endEngineCombo(side int) {
	for slot := side; slot < match.MaxPlayers; slot += 2 {
		if m.Present(slot) {
			m.runtime(slot).Context.ComboCount = 0
		}
	}
}

// receivedBy is the hits side's opponents on the field have received, Ikemen
// GO's cb (fightscreen.go:5596-5604).
func (m *Match) receivedBy(side int) int {
	hits := 0
	for slot := 1 - side; slot < match.MaxPlayers; slot += 2 {
		if m.inCombo(slot) {
			hits += m.receivedHits[slot]
		}
	}
	return hits
}

// ComboCounter is a side's lifebar combo counter (Ikemen GO
// FightScreenCombo.step, fs.go:2616-2704): it slides in once a combo
// reaches 2 hits, stays displaytime ticks after its last change, then slides
// out.
type ComboCounter struct {
	// Hits and Damage are the combo shown.
	Hits, Damage int
	// Percent is the combo's damage over the life of what it hit, in percent,
	// as it was when the counter last updated.
	Percent float64
	// Changed is the ticks since the hit count last changed, that tick being 1
	// (0 before any): the lifebar's shakes and text effects start again then.
	Changed int
	// X is the counter's slide offset: 0 shown, start.x*2 hidden.
	X        float64
	rest     int
	newCombo bool
	started  bool
}

// Step advances the counter a tick: hits are the combo count (Match.ComboHits),
// damage the life its opponents lost in it (Match.ComboDamage) and percent
// that damage over the life of what it hit (Match.ComboPercent).
// shortcut: Ikemen GO starts a new combo when the hits its opponents received
// fall under 2 (fightscreen.go:2626-2628), which differs from the count only
// with partners taking turns; upgrade with a Match.ComboReceived.
func (c *ComboCounter) Step(cfg sharedlifebar.Combo, localWidth, hits, damage int, percent float64) {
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
	if c.Changed > 0 {
		c.Changed++
	}
	if hits >= 2 && (c.newCombo || c.Hits != hits || c.Damage != damage) {
		c.rest = cfg.DisplayTime
		if c.newCombo || c.Hits != hits {
			c.Changed = 1
		}
		c.Hits, c.Damage, c.Percent, c.newCombo = hits, damage, percent, false
	}
}

// Visible reports the counter on screen.
func (c *ComboCounter) Visible(cfg sharedlifebar.Combo) bool {
	return c.started && (c.rest > 0 || c.X != float64(cfg.StartX)*2)
}
