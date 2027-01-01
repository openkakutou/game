package game

import (
	"strconv"
	"strings"

	"github.com/openkakutou/character/air"
	"github.com/openkakutou/engine/v2"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/match"
)

// HitSpark is a spark shown where a hit landed (the engine's HitSpark
// event, Ikemen GO hitspark): an animation of the common fightfx, or of the
// attacker's own when Own (the S prefix), at a world position, Age ticks
// after it appeared. X and Y are in the attacker's space, Scl the ratio that
// brings them to the common one. DrawScl is the ratio its sprite is drawn with
// (engine docs/localcoord.md): that of the attacker's own character, even while the
// attacker shows the sprites of another. Scale is the HitDef's sparkscale
// (char.go:11399), on top of it.
type HitSpark struct {
	Anim         int
	Own          bool
	Slot         int
	X, Y         float64
	Scl, DrawScl float64
	Scale        [2]float64
	Facing       match.Facing
	Age          int
}

// SparkSource is what an attacker gives its sparks: the ratios of its localcoord.
type SparkSource struct{ Scl, DrawScl float64 }

// Sparks are the hit sparks being shown.
type Sparks struct {
	Live []HitSpark
}

// Add starts the sparks of one tick's events; sources are what each slot gives them.
func (s *Sparks) Add(events [match.MaxPlayers][]evaluator.ControllerEvent, sources [match.MaxPlayers]SparkSource) {
	for slot, evs := range events {
		for _, e := range evs {
			if e.Type != "HitSpark" {
				continue
			}
			anim, own, ok := sparkAnim(e.Param("anim").Raw)
			x, y := e.Param("x").Values, e.Param("y").Values
			if !ok || len(x) != 1 || len(y) != 1 {
				continue
			}
			s.Live = append(s.Live, HitSpark{Anim: anim, Own: own, Slot: slot, X: x[0], Y: y[0], Scl: sources[slot].Scl, DrawScl: sources[slot].DrawScl, Scale: sparkScale(e), Facing: sparkFacing(e)})
		}
	}
}

// sparkFacing is the event's facing, that of the one that hits, a helper included (Explod.setPos, v1.0.0,
// char.go:1768-1777).
func sparkFacing(e evaluator.ControllerEvent) match.Facing {
	values := e.Param("facing").Values
	if len(values) == 1 && values[0] < 0 {
		return match.FacingLeft
	}
	return match.FacingRight
}

// sparkScale is the event's sparkscale, 1 by 1 when it has none.
func sparkScale(e evaluator.ControllerEvent) [2]float64 {
	values := e.Param("sparkscale").Values
	if len(values) != 2 {
		return [2]float64{1, 1}
	}
	return [2]float64{values[0], values[1]}
}

// Step ages every spark a tick and drops those whose animation is over or
// missing: common ones read common, own ones their side's animations.
func (s *Sparks) Step(common []air.Animation, own [match.MaxPlayers][]air.Animation) {
	kept := s.Live[:0]
	for _, sp := range s.Live {
		sp.Age++
		anims := common
		if sp.Own {
			anims = own[sp.Slot]
		}
		if length, ok := animationLength(anims, sp.Anim); ok && sp.Age < length {
			kept = append(kept, sp)
		}
	}
	s.Live = kept
}

// sparkAnim reads a sparkno as written: S for the character's own
// animation, F or nothing for the common fightfx.
func sparkAnim(raw string) (anim int, own, ok bool) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return 0, false, false
	}
	switch raw[0] {
	case 'S', 's':
		own, raw = true, raw[1:]
	case 'F', 'f':
		raw = raw[1:]
	}
	n, err := strconv.Atoi(strings.TrimSpace(raw))
	return n, own, err == nil && n >= 0
}

// sparkMaxTicks bounds a spark whose animation never ends (a frame of time
// -1): it is shown this long.
const sparkMaxTicks = 60

// animationLength is the ticks animation number lasts, false when missing.
func animationLength(anims []air.Animation, number int) (int, bool) {
	for _, a := range anims {
		if a.Number != number || len(a.Frames) == 0 {
			continue
		}
		total := 0
		for _, f := range a.Frames {
			if f.Time < 0 {
				return sparkMaxTicks, true
			}
			total += f.Time
		}
		return total, true
	}
	return 0, false
}

// CommonAnimations are the common fightfx animations the sparks play.
func (m *Match) CommonAnimations() []air.Animation { return m.effects.Anims }

// GoFx are the effects of the prefix GO, nil when the match has none.
func (m *Match) GoFx() *GoFx { return m.effects.GoFx }

// Projectiles are slot's live projectiles, playing its own animations.
func (m *Match) Projectiles(slot int) []engine.Projectile {
	return m.runtime(slot).Projectiles
}

// Helpers are slot's live helpers, drawn like a fighter with its
// animations.
func (m *Match) Helpers(slot int) []engine.Helper {
	return m.runtime(slot).Helpers
}

// EachText calls do with the texts the fighters and their helpers show, in the order of the players.
func (m *Match) EachText(do func(t *evaluator.Text)) {
	for slot := range match.MaxPlayers {
		if m.Present(slot) {
			m.runtime(slot).EachText(do)
		}
	}
}

// Explods are slot's live explods.
func (m *Match) Explods(slot int) []engine.Explod {
	return m.runtime(slot).Explods
}
