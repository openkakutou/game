package game

import (
	"math"
	"slices"

	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/match"
)

// DrawKind is what a Drawn is.
type DrawKind int

const (
	DrawFighter DrawKind = iota
	DrawHelper
	DrawProjectile
	DrawExplod
	DrawSpark
)

// DrawPass is the moment of the picture a Drawn is drawn at: Ikemen GO draws
// its sprite list in passes (system.go:3743-3840), the ones of layer 0 and 1.
type DrawPass int

const (
	// PassUnder is before the shadows: a fighter or helper asserting drawunder.
	PassUnder DrawPass = iota
	// PassMain is over the shadows and under the stage's front layers.
	PassMain
	// PassTop is over the stage's front layers: the explods with ontop and the
	// hit sparks.
	PassTop
)

// Drawn is one thing the match draws with a sprite. Slot is the fighter whose
// sprites and animations draw it (a spark's attacker, an explod's owner) and
// Index its place in Match.Helpers(Slot), Match.Projectiles(Slot),
// Match.Explods(Slot) or Match.Sparks.Live. A helper and a projectile also
// carry what draws them: the place in the common space, the way they face,
// the size and the animation; a fighter's are read from its context, an
// explod's and a spark's from the camera and their space.
type Drawn struct {
	Kind        DrawKind
	Pass        DrawPass
	Slot, Index int
	Pos         match.Position
	Facing      match.Facing
	Scale       [2]float64
	Anim        int
	AnimTime    int

	priority int
	rank     int
}

// sprPriorityOfProjectile is a projectile's sprpriority when it is thrown
// (char.go:2748).
// shortcut: the Projectile controller's projsprpriority and layerno are not
// given by the engine, so every projectile keeps 3; upgrade when Projectile
// carries them.
const sprPriorityOfProjectile = 3

// DrawOrder puts into dst everything the match draws with a sprite, in the
// order Ikemen GO draws it, bottom of the picture first, and returns it. It is
// the one place that order is decided, for both builds: the stage's layers and
// the shadows are drawn by their own rules, around the passes.
//
// Ikemen GO adds the sprites to one list in this order: the projectiles (by
// player), then the fighters and helpers in their run order, then the explods
// by age (system.go:2821-2837, char.go:13492). It draws each pass sorted by
// ascending sprpriority, and among equals the sprite added first over the ones
// added later (anim.go:1523-1540). So at one priority a projectile is over a
// fighter, a fighter over an explod, player 1 over player 2 and an older explod
// over a newer one; the explods with ontop are the other way round among
// themselves (system.go:3153-3166). A hit spark is an explod of the last pass
// with the lowest priority (char.go:11399-11411).
// shortcut: no afterimage (the ghosts are drawn by their fighter), no layerno
// (the Explod and SprPriority controllers', not given by the engine), no
// explod `under`, no depth (the z axis), and a helper's place in the run order
// among another player's helpers is its slot's then its own number (Ikemen GO
// takes its creation order); upgrade as the engine gives them.
func (m *Match) DrawOrder(dst []Drawn) []Drawn {
	dst = dst[:0]
	rank := 0
	add := func(d Drawn) {
		d.rank = rank
		rank++
		dst = append(dst, d)
	}
	for slot := range match.MaxPlayers {
		if !m.OnField(slot) {
			continue
		}
		for i, p := range m.Projectiles(slot) {
			add(Drawn{Kind: DrawProjectile, Pass: PassMain, Slot: slot, Index: i, priority: sprPriorityOfProjectile,
				Pos: CommonPosition(p.Position, p.LocalScl()), Facing: p.Facing, Scale: p.DrawScale(), Anim: p.Anim, AnimTime: p.AnimTime})
		}
	}
	for _, c := range m.charsInRunOrder() {
		d := Drawn{Pass: PassMain, Slot: c.slot, Index: c.helper, priority: c.ctx.SprPriority}
		if c.ctx.Asserted.Has("drawunder") {
			d.Pass = PassUnder
		}
		if c.helper < 0 {
			d.Kind = DrawFighter
			d.Index = 0
		} else {
			ctx := c.ctx
			d.Kind = DrawHelper
			d.Pos, d.Facing, d.Scale = CommonPosition(ctx.Position, ctx.Scl()), ctx.Facing, DrawScale(ctx)
			d.Anim, d.AnimTime = ctx.Anim, ctx.AnimElapsed
		}
		add(d)
	}
	for _, e := range m.explodsInDrawOrder() {
		d := Drawn{Pass: PassMain, Kind: e.kind, Slot: e.slot, Index: e.index, priority: e.priority}
		if e.onTop || e.kind == DrawSpark {
			d.Pass = PassTop
		}
		add(d)
	}
	slices.SortFunc(dst, func(a, b Drawn) int {
		if a.Pass != b.Pass {
			return int(a.Pass) - int(b.Pass)
		}
		if a.priority != b.priority {
			if a.priority < b.priority {
				return -1
			}
			return 1
		}
		return b.rank - a.rank
	})
	return dst
}

// runChar is a fighter (helper -1) or a helper in the run order.
type runChar struct {
	slot, helper int
	ctx          *evaluator.Context
	class        int
}

// charsInRunOrder lists the fighters and helpers on the field the way Ikemen GO
// runs them: runfirst, the attacking ones, the idle players, the other
// players, the idle helpers, the other helpers, runlast; a tie going to the
// first made (updateRunOrder, char.go:14012-14063).
func (m *Match) charsInRunOrder() []runChar {
	m.runBuf = m.runBuf[:0]
	for slot := range match.MaxPlayers {
		if m.OnField(slot) {
			ctx := m.FighterContext(slot)
			m.runBuf = append(m.runBuf, runChar{slot: slot, helper: -1, ctx: ctx, class: runClass(ctx, false)})
		}
	}
	for slot := range match.MaxPlayers {
		if !m.OnField(slot) {
			continue
		}
		helpers := m.Helpers(slot)
		for i := range helpers {
			ctx := &helpers[i].Context
			m.runBuf = append(m.runBuf, runChar{slot: slot, helper: i, ctx: ctx, class: runClass(ctx, true)})
		}
	}
	slices.SortStableFunc(m.runBuf, func(a, b runChar) int { return b.class - a.class })
	return m.runBuf
}

// runClass is the priority Ikemen GO gives a character to run (getPriority,
// char.go:14014-14040).
func runClass(ctx *evaluator.Context, helper bool) int {
	first, last := ctx.Asserted.Has("runfirst"), ctx.Asserted.Has("runlast")
	if first && !last {
		return 100
	}
	if last && !first {
		return -100
	}
	switch {
	case ctx.MoveType == 'A':
		return 5
	case helper && ctx.MoveType == 'I':
		return 2
	case helper:
		return 1
	case ctx.MoveType == 'I':
		return 4
	}
	return 3
}

// drawnExplod is an explod or a spark waiting to be put in order.
type drawnExplod struct {
	kind        DrawKind
	slot, index int
	age         int
	onTop       bool
	priority    int
	order       int
}

// explodsInDrawOrder lists the explods and sparks the way Ikemen GO queues
// them (explodCueDraw, system.go:3129-3175): the ones with ontop first, the
// newest first; then the others, the oldest first, a tie going to the lower
// player then the earlier explod.
func (m *Match) explodsInDrawOrder() []drawnExplod {
	m.explodBuf = m.explodBuf[:0]
	for slot := range match.MaxPlayers {
		if !m.OnField(slot) {
			continue
		}
		for i, e := range m.Explods(slot) {
			priority := e.SprPriority
			if e.OnTop {
				priority = 0
			}
			m.explodBuf = append(m.explodBuf, drawnExplod{kind: DrawExplod, slot: slot, index: i, age: e.Time, onTop: e.OnTop, priority: priority, order: len(m.explodBuf)})
		}
	}
	for i, s := range m.Sparks.Live {
		m.explodBuf = append(m.explodBuf, drawnExplod{kind: DrawSpark, slot: s.Slot, index: i, age: s.Age, priority: math.MinInt32, order: len(m.explodBuf)})
	}
	slices.SortStableFunc(m.explodBuf, func(a, b drawnExplod) int {
		if a.onTop != b.onTop {
			if a.onTop {
				return -1
			}
			return 1
		}
		if a.onTop && a.age != b.age {
			return a.age - b.age
		}
		if a.onTop {
			return b.order - a.order
		}
		return b.age - a.age
	})
	return m.explodBuf
}
