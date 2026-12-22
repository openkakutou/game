package game

import (
	"math"
	"testing"

	"github.com/openkakutou/engine/v2"
	"github.com/openkakutou/engine/v2/match"
)

// drawnMatch is a kfm against kfm whose runtimes the test fills with what it
// wants drawn.
func drawnMatch(t *testing.T) *Match {
	t.Helper()
	return castMatch(t, wideStage())
}

// names writes a draw order as one word per item, bottom of the picture first.
func drawnNames(list []Drawn) []string {
	var out []string
	for _, d := range list {
		switch d.Kind {
		case DrawFighter:
			out = append(out, "f"+string(rune('0'+d.Slot)))
		case DrawHelper:
			out = append(out, "h"+string(rune('0'+d.Slot))+string(rune('0'+d.Index)))
		case DrawProjectile:
			out = append(out, "p"+string(rune('0'+d.Slot))+string(rune('0'+d.Index)))
		case DrawExplod:
			out = append(out, "e"+string(rune('0'+d.Slot))+string(rune('0'+d.Index)))
		case DrawSpark:
			out = append(out, "s"+string(rune('0'+d.Index)))
		}
	}
	return out
}

func sameNames(t *testing.T, got []Drawn, want ...string) {
	t.Helper()
	g := drawnNames(got)
	if len(g) != len(want) {
		t.Fatalf("order = %v, want %v", g, want)
	}
	for i := range g {
		if g[i] != want[i] {
			t.Fatalf("order = %v, want %v", g, want)
		}
	}
}

// Ikemen GO sorts its sprites by sprpriority and, among equals, draws the one
// added first on top (anim.go:1523-1540): player 1's fighter is over player 2's.
func TestDrawOrder_AtTheSamePriorityTheFirstFighterIsOnTop(t *testing.T) {
	m := drawnMatch(t)
	sameNames(t, m.DrawOrder(nil), "f1", "f0")
}

func TestDrawOrder_AHigherSprpriorityIsDrawnLaterWhateverTheKind(t *testing.T) {
	m := drawnMatch(t)
	m.runtimes[0].Context.SprPriority = 1
	m.runtimes[0].Explods = []engine.Explod{{SprPriority: -1}, {SprPriority: 2}}
	sameNames(t, m.DrawOrder(nil), "e00", "f1", "f0", "e01")
}

// Among equal priorities the projectiles are added first (on top), then the
// fighters and helpers, then the explods (system.go:2821-2837).
func TestDrawOrder_AtTheSamePriorityProjectilesAreOverFightersOverExplods(t *testing.T) {
	m := drawnMatch(t)
	m.runtimes[0].Context.SprPriority = 3
	m.runtimes[1].Context.SprPriority = 3
	m.runtimes[1].Explods = []engine.Explod{{SprPriority: 3}}
	m.runtimes[1].Projectiles = []engine.Projectile{{}}
	m.runtimes[0].Helpers = []engine.Helper{{}}
	m.runtimes[0].Helpers[0].Context.SprPriority = 3
	sameNames(t, m.DrawOrder(nil), "e10", "h00", "f1", "f0", "p10")
}

// An older explod is over a newer one of the same priority, wherever their
// owners are (explodCueDraw, system.go:3129-3174), and a spark made by a hit
// is under every explod of its layer.
func TestDrawOrder_AnOlderExplodIsOverANewerOne(t *testing.T) {
	m := drawnMatch(t)
	m.runtimes[0].Explods = []engine.Explod{{Time: 2}, {Time: 9}}
	m.runtimes[1].Explods = []engine.Explod{{Time: 5}}
	m.runtimes[0].Context.SprPriority = 10
	m.runtimes[1].Context.SprPriority = 10
	sameNames(t, m.DrawOrder(nil), "e00", "e10", "e01", "f1", "f0")
}

// An explod with ontop is in the layer over the stage's front layer, the
// newer one over the older (system.go:3153-3166), and the hit sparks, which
// Ikemen GO makes explods of the same layer with the lowest priority, are
// under them.
func TestDrawOrder_OntopExplodsAreInTheLastPassNewestOverOldestAndSparksUnderThem(t *testing.T) {
	m := drawnMatch(t)
	m.runtimes[0].Explods = []engine.Explod{{OnTop: true, Time: 9}, {OnTop: true, Time: 2}}
	m.Sparks.Live = []HitSpark{{Slot: 1, Age: 1}}
	list := m.DrawOrder(nil)
	sameNames(t, list, "f1", "f0", "s0", "e00", "e01")
	for i, want := range []DrawPass{PassMain, PassMain, PassTop, PassTop, PassTop} {
		if list[i].Pass != want {
			t.Errorf("item %d (%v) in pass %v, want %v", i, drawnNames(list)[i], list[i].Pass, want)
		}
	}
}

func TestDrawOrder_AFighterAssertingDrawunderIsInThePassBeforeTheShadows(t *testing.T) {
	m := drawnMatch(t)
	m.runtimes[1].Context.Asserted.Set("drawunder", true)
	list := m.DrawOrder(nil)
	sameNames(t, list, "f1", "f0")
	if list[0].Pass != PassUnder || list[1].Pass != PassMain {
		t.Errorf("passes = %v %v, want under then main", list[0].Pass, list[1].Pass)
	}
}

// The characters are in their run order: the attacking ones first (over),
// then the idle players, then the others.
func TestDrawOrder_AnAttackingFighterIsOverAnIdleOne(t *testing.T) {
	m := drawnMatch(t)
	m.runtimes[1].Context.MoveType = 'A'
	sameNames(t, m.DrawOrder(nil), "f0", "f1")
}

// What the web draws without computing: a helper's place and size, a
// projectile's size with its projscale, both in the common space.
func TestDrawOrder_HelpersAndProjectilesComeWithTheirPlaceAndSize(t *testing.T) {
	m := drawnMatch(t)
	helper := engine.Helper{}
	helper.Context.Position = match.Position{X: 40, Y: 10}
	helper.Context.Facing = match.FacingLeft
	helper.Context.Anim, helper.Context.AnimElapsed = 7, 3
	helper.Context.Consts = sizeScales(t, "xscale = 0.6\nyscale = 0.7\n")
	m.runtimes[0].Helpers = []engine.Helper{helper}
	m.runtimes[1].Projectiles = []engine.Projectile{{Scl: 0.5, Scale: [2]float64{2, 3}, Position: match.Position{X: 10, Y: 4}, Facing: match.FacingRight, Anim: 9, AnimTime: 2}}
	var h, p Drawn
	for _, d := range m.DrawOrder(nil) {
		switch d.Kind {
		case DrawHelper:
			h = d
		case DrawProjectile:
			p = d
		}
	}
	if h.Pos != (match.Position{X: 40, Y: 10}) || h.Facing != match.FacingLeft || h.Anim != 7 || h.AnimTime != 3 || math.Abs(h.Scale[0]-0.6) > 1e-6 || math.Abs(h.Scale[1]-0.7) > 1e-6 {
		t.Errorf("helper = %+v, want place 40,10 facing left, anim 7 at 3, size 0.6 by 0.7", h)
	}
	if p.Pos != (match.Position{X: 5, Y: 2}) || p.Scale != [2]float64{1, 1.5} || p.Anim != 9 || p.AnimTime != 2 {
		t.Errorf("projectile = %+v, want place 5,2 (its ratio 0.5), size 1 by 1.5, anim 9 at 2", p)
	}
}
