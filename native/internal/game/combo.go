package game

import (
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/match"
	sharedlifebar "github.com/openkakutou/lifebar"
)

// Combo is what the lifebar reads of the combo a side is making (Ikemen GO
// v1.0.0, fightscreen.go:5466-5491).
type Combo struct {
	// Received are the hits its opponents have received since they were last out
	// of a hit, added up.
	Received int
	// Hits is the count shown (sys.comboCount): it goes on while partners hit
	// different opponents in turn, and ends once no opponent is being hit.
	Hits int
	// Damage is the life those opponents lost, added up, and Percent the mean of
	// what each lost of its own life, in percent.
	Damage  int
	Percent float64
}

// Combo is the combo of side the lifebar shows, from the engine's counts: the helpers of its opponents count like them,
// and the hits of the last tick itself come a tick later (system.go:2879-2889).
func (m *Match) Combo(side int) Combo {
	combo := Combo{Hits: m.comboOf(side).BeforeHits.ComboCount}
	hit := 0
	receive := func(ctx *evaluator.Context, lifeMax int) {
		if !inCombo(ctx) {
			return
		}
		hit++
		combo.Received += ctx.BeforeHits.ReceivedHits
		combo.Damage += ctx.ReceivedDamage
		combo.Percent += float64(ctx.ReceivedDamage) / float64(lifeMax) * 100
	}
	for slot := 1 - side; slot < match.MaxPlayers; slot += 2 {
		if !m.Present(slot) {
			continue
		}
		receive(m.FighterContext(slot), m.LifeMaxOf(slot))
		helpers := m.Helpers(slot)
		for i := range helpers {
			helper := &helpers[i].Context
			receive(helper, helper.MaxLife())
		}
	}
	if hit > 0 {
		combo.Percent /= float64(hit)
	}
	return combo
}

// ComboCount is the hits of side's running combo, those of the last tick included (the trigger ComboCount).
func (m *Match) ComboCount(side int) int { return m.comboOf(side).ComboCount }

// comboOf is a fighter of side, each of which has the side's combo count.
func (m *Match) comboOf(side int) *evaluator.Context {
	for slot := side; slot < match.MaxPlayers; slot += 2 {
		if m.Present(slot) {
			return m.FighterContext(slot)
		}
	}
	return &evaluator.Context{}
}

// inCombo reports one that has received hits and does not lie knocked out
// (fightscreen.go:5473).
func inCombo(ctx *evaluator.Context) bool {
	if ctx.BeforeHits.ReceivedHits <= 0 {
		return false
	}
	return ctx.Health > 0 || !ctx.OverKO
}

// ComboCounter is a side's lifebar combo counter (Ikemen GO
// FightScreenCombo.step, v1.0.0, fightscreen.go:2496-2581): it slides in once a combo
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

// Step advances the counter a tick with the combo of its side.
func (c *ComboCounter) Step(cfg sharedlifebar.Combo, localWidth int, combo Combo) {
	hidden := float64(cfg.StartX) * 2
	if !c.started {
		c.X, c.started = hidden, true
	}
	// Two of the same combo in a row are shown twice (fightscreen.go:2500-2503).
	if combo.Received < 2 && c.Hits >= 2 {
		c.newCombo = true
	}
	switch {
	case c.rest > 0:
		c.X -= c.X / float64(cfg.ShowSpeed)
		if c.X > -1 && c.X < 1 {
			c.X = 0
		}
	case combo.Hits < 2:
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
	counted := c.newCombo || c.Hits != combo.Hits
	if combo.Hits >= 2 && (counted || c.Damage != combo.Damage) {
		c.rest = cfg.DisplayTime
		if counted {
			c.Changed = 1
		}
		c.Hits, c.Damage, c.Percent, c.newCombo = combo.Hits, combo.Damage, combo.Percent, false
	}
}

// Visible reports the counter on screen.
func (c *ComboCounter) Visible(cfg sharedlifebar.Combo) bool {
	return c.started && (c.rest > 0 || c.X != float64(cfg.StartX)*2)
}
