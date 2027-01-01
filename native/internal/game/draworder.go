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
	// DrawGhost is one ghost of a fighter's afterimage: Slot is its fighter
	// and Index its place in the fighter's ghosts (Match.GhostOf).
	DrawGhost
)

// DrawPass is the moment of the picture a Drawn is drawn at: Ikemen GO draws
// its sprite list in passes, one per layer (system.go:3743-3840).
type DrawPass int

const (
	// PassBack is layer -1, before the stage's elements of layer 0.
	PassBack DrawPass = iota
	// PassUnder is before the shadows: layer 0, a fighter or helper asserting
	// drawunder, an explod with under.
	PassUnder
	// PassMain is over the shadows and under the stage's front layers.
	PassMain
	// PassTop is layer 1, over the stage's front layers: the fighters, helpers,
	// projectiles and explods of layer 1 (ontop is one), and the hit sparks.
	PassTop
)

// Drawn is one thing the match draws with a sprite. Slot is the fighter whose
// sprites and animations draw it (a spark's attacker, an explod's owner) and
// Index its place in Match.Helpers(Slot), Match.Projectiles(Slot),
// Match.Explods(Slot) or Match.Sparks.Live. A helper and a projectile also
// carry what draws them: the place in the common space (a helper's with its
// drawing offset), the way they face,
// the size and the animation; a fighter's are read from its context, an
// explod's and a spark's from the camera and their space.
//
// Anim and AnimTime say which element is drawn, at the time Ikemen GO draws it
// (see DrawnAnim and ShownTime): a fighter's, a helper's and a projectile's are
// the tick before their step, an explod's is its own. Sprites are the
// ones shown in place of those (Anim.Sprites). AnimOwner is the slot whose animations
// give the frames and SpriteOwner the slot whose sprites draw them (and whose palette, Match.drawnRemaps)
// (the engine's AnimSource); OffsetFix is what the frames'
// AIR offsets are multiplied by then (AnimOffsetFix).
type Drawn struct {
	Kind        DrawKind
	Pass        DrawPass
	Slot, Index int
	Pos         match.Position
	Facing      match.Facing
	Scale       [2]float64
	Anim        int
	AnimTime    int
	AnimOwner   int
	SpriteOwner int
	Sprites     *evaluator.SpriteRemaps
	OffsetFix   [2]float64
	// Angle is the turn of a projectile's sprite, in degrees counter-clockwise.
	Angle float64
	// Trans and TransAlpha are the fighter's or helper's Trans controller: the
	// type ("" for its frame's own blend) and alpha it is drawn with. Hidden is
	// set while it asserts invisible: it casts no sprite (char.go:13590-13617).
	Trans      string
	TransAlpha [2]int
	Hidden     bool

	priority int
	rank     int
}

// passOf is the pass a thing of layer layer is drawn in; under is drawunder or
// an explod's under, which only layer 0 reads (anim.go:1493).
func passOf(layer int, under bool) DrawPass {
	switch {
	case layer < 0:
		return PassBack
	case layer > 0:
		return PassTop
	case under:
		return PassUnder
	}
	return PassMain
}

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
// The passes are the layers: -1, then 0 under the shadows (drawunder, an
// explod's under) and 0, then 1; a ghost of an afterimage is drawn with its
// fighter's priority less 2 and a step (recAndCue, char.go:1747-1773), in its
// fighter's pass, added just before it.
// shortcut: no depth (the z axis); a ghost takes its fighter's layer as it is
// now, where Ikemen GO records it; upgrade as the engine gives it.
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
			angle := p.Angle
			if p.Facing == match.FacingLeft {
				angle = -angle
			}
			add(Drawn{Kind: DrawProjectile, Angle: angle, Pass: passOf(p.LayerNo, false), Slot: slot, Index: i, priority: p.SprPriority,
				Pos: CommonPosition(p.Position, p.LocalScl()), Facing: p.Facing, Scale: p.DrawScale(), Anim: p.Anim, AnimTime: ShownTime(p.AnimTime), AnimOwner: slot, SpriteOwner: slot, OffsetFix: [2]float64{1, 1}})
		}
	}
	for _, c := range m.charsInRunOrder() {
		d := Drawn{Pass: passOf(c.ctx.LayerNo, c.ctx.Asserted.Has("drawunder")), Slot: c.slot, Index: c.helper, priority: c.ctx.SprPriority}
		if c.helper < 0 {
			m.addGhosts(c.slot, d, add)
			d.Kind = DrawFighter
			d.Index = 0
			shown := m.DrawnAnim(c.slot)
			d.Anim, d.AnimTime, d.AnimOwner, d.SpriteOwner, d.Sprites = shown.No, shown.Time, shown.Owner, shown.SpriteOwner, shown.Sprites
			d.OffsetFix = AnimOffsetFix(c.ctx)
			d.Trans, d.TransAlpha, d.Hidden = c.ctx.Trans, c.ctx.TransAlpha, c.ctx.Asserted.Has("invisible")
		} else {
			ctx := c.ctx
			d.Kind = DrawHelper
			shown := m.drawnAnim(c.slot, ctx)
			d.Pos, d.Facing, d.Scale = movedBy(drawnPosition(ctx), shakenOffset(ctx)), ctx.Facing, m.DrawnSize(ctx, shown)
			d.Anim, d.AnimTime, d.AnimOwner, d.SpriteOwner, d.Sprites = shown.No, shown.Time, shown.Owner, shown.SpriteOwner, shown.Sprites
			d.OffsetFix = AnimOffsetFix(ctx)
			d.Trans, d.TransAlpha, d.Hidden = ctx.Trans, ctx.TransAlpha, ctx.Asserted.Has("invisible")
		}
		add(d)
	}
	for _, e := range m.explodsInDrawOrder() {
		d := Drawn{Pass: e.pass, Kind: e.kind, Slot: e.slot, Index: e.index, priority: e.priority}
		if e.kind == DrawExplod {
			x := m.Explods(e.slot)[e.index]
			d.Anim, d.AnimTime, d.AnimOwner, d.SpriteOwner, d.OffsetFix = x.Anim, x.AnimTime, e.slot, e.slot, [2]float64{1, 1}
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
}

// charsInRunOrder lists the fighters and helpers on the field in the order they ran in
// the tick shown, which was decided before any of them acted: a fighter that starts to
// attack in the tick keeps its place until the next (CharList.action, v1.0.0, char.go:13376-13379).
func (m *Match) charsInRunOrder() []runChar {
	m.runBuf = m.runBuf[:0]
	for slot := range match.MaxPlayers {
		if m.OnField(slot) {
			ctx := m.FighterContext(slot)
			m.runBuf = append(m.runBuf, runChar{slot: slot, helper: -1, ctx: ctx})
		}
	}
	for slot := range match.MaxPlayers {
		if !m.OnField(slot) {
			continue
		}
		helpers := m.Helpers(slot)
		for i := range helpers {
			ctx := &helpers[i].Context
			m.runBuf = append(m.runBuf, runChar{slot: slot, helper: i, ctx: ctx})
		}
	}
	slices.SortStableFunc(m.runBuf, func(a, b runChar) int { return a.ctx.RunOrder - b.ctx.RunOrder })
	return m.runBuf
}

// drawnExplod is an explod or a spark waiting to be put in order.
type drawnExplod struct {
	kind        DrawKind
	slot, index int
	age         int
	onTop       bool
	pass        DrawPass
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
			pass := passOf(e.LayerNo, e.Under)
			m.explodBuf = append(m.explodBuf, drawnExplod{kind: DrawExplod, slot: slot, index: i, age: e.Time, onTop: e.OnTop, pass: pass, priority: priority, order: len(m.explodBuf)})
		}
	}
	for i, s := range m.Sparks.Live {
		m.explodBuf = append(m.explodBuf, drawnExplod{kind: DrawSpark, slot: s.Slot, index: i, age: s.Age, pass: PassTop, priority: math.MinInt32, order: len(m.explodBuf)})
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

// addGhosts adds the ghosts of slot's afterimage, the newest first, which is over an older one of its
// priority, just before its fighter d: each at the priority it was recorded at, or
// its fighter's less 2 when that is not lower, and a step lower for each step
// back (recAndCue, char.go:1747-1773).
// shortcut: Ikemen GO keeps the lowered priority in the trail, even when the fighter's rises again.
func (m *Match) addGhosts(slot int, d Drawn, add func(Drawn)) {
	m.ghostBuf[slot] = m.Ghosts(slot, m.ghostBuf[slot])
	ghosts := m.ghostBuf[slot]
	// shortcut: the hue, the share of colour and the inversion of an AllPalFX are not given to a ghost.
	if all := m.FillTint(); all.On {
		for i := range ghosts {
			for j := range 3 {
				ghosts[i].Mul[j] *= all.Mul[j]
				ghosts[i].Add[j] += all.Add[j]
			}
		}
	}
	for k := range ghosts {
		priority := ghosts[k].Priority
		if priority >= d.priority {
			priority = d.priority - 2
		}
		add(Drawn{Kind: DrawGhost, Pass: d.Pass, Slot: slot, Index: k, priority: priority - ghosts[k].Step})
	}
}

// GhostOf is the ghost a DrawGhost stands for, as DrawOrder last read it.
func (m *Match) GhostOf(d Drawn) GhostDraw { return m.ghostBuf[d.Slot][d.Index] }
