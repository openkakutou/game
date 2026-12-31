package game

import (
	"math"
	"slices"
	"testing"

	"github.com/openkakutou/engine/v2"
	"github.com/openkakutou/engine/v2/evaluator"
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
		case DrawGhost:
			out = append(out, "a"+string(rune('0'+d.Slot))+string(rune('0'+d.Index)))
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
	m.runtimes[1].Projectiles = []engine.Projectile{{SprPriority: 3}}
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
	m.runtimes[0].Explods = []engine.Explod{{OnTop: true, LayerNo: 1, Time: 9}, {OnTop: true, LayerNo: 1, Time: 2}}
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

// What the web draws without computing: a helper's place and size, a
// projectile's size with its projscale, both in the common space.
func TestDrawOrder_HelpersAndProjectilesComeWithTheirPlaceAndSize(t *testing.T) {
	m := drawnMatch(t)
	helper := engine.Helper{}
	helper.Context.HeldPos = match.Position{X: 40, Y: 10}
	helper.Context.Facing = match.FacingLeft
	helper.Context.Drawn = evaluator.DrawnAnim{No: 7, Time: 2}
	helper.Context.Consts = sizeScales(t, "xscale = 0.6\nyscale = 0.7\n")
	m.runtimes[0].Helpers = []engine.Helper{helper}
	m.runtimes[1].Projectiles = []engine.Projectile{{Scl: 0.5, Scale: [2]float64{2, 3}, Position: match.Position{X: 10, Y: 4}, Facing: match.FacingRight, Anim: 9, AnimTime: 2}}
	m.runtimes[1].Projectiles[0].Angle = 30
	var h, p Drawn
	for _, d := range m.DrawOrder(nil) {
		switch d.Kind {
		case DrawHelper:
			h = d
		case DrawProjectile:
			p = d
		}
	}
	if h.Pos != (match.Position{X: 40, Y: 10}) || h.Facing != match.FacingLeft || h.Anim != 7 || h.AnimTime != 2 || math.Abs(h.Scale[0]-0.6) > 1e-6 || math.Abs(h.Scale[1]-0.7) > 1e-6 {
		t.Errorf("helper = %+v, want place 40,10 facing left, anim 7 drawn at 2 (3 less the tick's step), size 0.6 by 0.7", h)
	}
	if p.Pos != (match.Position{X: 5, Y: 2}) || p.Scale != [2]float64{1, 1.5} || p.Anim != 9 || p.AnimTime != 1 || p.Angle != 30 {
		t.Errorf("projectile = %+v, want place 5,2 (its ratio 0.5), size 1 by 1.5, anim 9 drawn at 1 (2 less the tick's step), turned by 30", p)
	}
}

func palFXOf(add int) evaluator.PalFX {
	p := evaluator.NewPalFX(0)
	p.Time = -1
	p.Add = [3]int{add, 0, 0}
	return p
}

func addOf(t Tint) float32 { return t.Add[0] * 255 }

// A fighter is drawn with its own PalFX; an explod without ownpal with the one
// of the fighter that holds its colours: the player (0) or the helper with that
// serial; with ownpal with its own; one whose holder is gone with none.
func TestTints_AnExplodTakesItsOwnPalFXOrItsHolders(t *testing.T) {
	m := drawnMatch(t)
	m.runtimes[0].Context.PalFX = palFXOf(10)
	helper := engine.Helper{Serial: 7}
	helper.Context.PalFX = palFXOf(20)
	m.runtimes[0].Helpers = []engine.Helper{helper}
	cases := []struct {
		name  string
		e     engine.Explod
		wantA float32
		on    bool
	}{
		{"the player's", engine.Explod{}, 10, true},
		{"a helper's", engine.Explod{PalFXOwner: 7}, 20, true},
		{"its own", engine.Explod{OwnPal: true, PalFX: palFXOf(30), PalFXOwner: 7}, 30, true},
		{"a helper gone", engine.Explod{PalFXOwner: 99}, 0, false},
	}
	for _, c := range cases {
		got := m.ExplodTint(0, c.e)
		if got.On != c.on || addOf(got) != c.wantA {
			t.Errorf("%s: tint = %+v, want on %v add %v", c.name, got, c.on, c.wantA)
		}
	}
	if got := m.FighterTint(0); addOf(got) != 10 {
		t.Errorf("fighter tint = %+v, want add 10", got)
	}
	if got := m.ProjectileTint(0); addOf(got) != 10 {
		t.Errorf("projectile tint = %+v, want its thrower's, add 10", got)
	}
}

func TestTints_AHelperWithOwnpalIsTintedAndRemappedByItself(t *testing.T) {
	m := drawnMatch(t)
	m.runtimes[0].Context.PalFX = palFXOf(10)
	m.runtimes[0].Context.PalRemaps = remapList(nil, [4]int{1, 1, 1, 5})
	own := engine.Helper{Serial: 1, OwnPal: true}
	own.Context.PalFX = palFXOf(20)
	own.Context.PalRemaps = remapList(nil, [4]int{1, 1, 1, 3})
	shared := engine.Helper{Serial: 2, PalFXOwner: 0}
	shared.Context.PalFX = palFXOf(40) // its controller changes nothing
	m.runtimes[0].Helpers = []engine.Helper{own, shared}
	if got := m.HelperTint(0, 0); addOf(got) != 20 {
		t.Errorf("own helper tint = %+v, want add 20", got)
	}
	if got := m.HelperTint(0, 1); addOf(got) != 10 {
		t.Errorf("sharing helper tint = %+v, want the player's add 10", got)
	}
	if got, want := m.HelperRemaps(0, 0), remapList(nil, [4]int{1, 1, 1, 3}); !equalRemaps(got, want) {
		t.Errorf("own helper remaps = %v, want %v", got, want)
	}
	if got, want := m.HelperRemaps(0, 1), m.FighterRemaps(0); !equalRemaps(got, want) || len(got) != 1 {
		t.Errorf("sharing helper remaps = %v, want the player's %v", got, want)
	}
}

// A helper without ownpal made by a helper shares the remaps of that helper
// (the PalFX its maker holds), and one whose holder is gone has none.
func TestTints_AHelperWithoutOwnpalSharesTheRemapsOfTheHelperThatHoldsThem(t *testing.T) {
	m := drawnMatch(t)
	holder := engine.Helper{Serial: 7, OwnPal: true}
	holder.Context.PalRemaps = remapList(nil, [4]int{1, 1, 1, 4})
	m.runtimes[0].Helpers = []engine.Helper{holder, {Serial: 8, PalFXOwner: 7}, {Serial: 9, PalFXOwner: 6}}
	if got, want := m.HelperRemaps(0, 1), remapList(nil, [4]int{1, 1, 1, 4}); !equalRemaps(got, want) {
		t.Errorf("helper sharing the helper 7's colours: remaps = %v, want %v", got, want)
	}
	if got := m.HelperRemaps(0, 2); len(got) != 0 {
		t.Errorf("helper whose holder is gone: remaps = %v, want none", got)
	}
}

func TestTints_AnExplodIsRemappedByItsOwnListOrByTheOneItsHolderKeeps(t *testing.T) {
	m := drawnMatch(t)
	m.runtimes[0].Context.PalRemaps = remapList(nil, [4]int{1, 1, 1, 5})
	mine := remapList(nil, [4]int{1, 1, 1, 2})
	for _, c := range []struct {
		name string
		e    engine.Explod
		want evaluator.PalRemaps
	}{
		{"ownpal", engine.Explod{OwnPal: true, PalRemaps: mine}, mine},
		{"without ownpal", engine.Explod{PalRemaps: mine}, m.runtimes[0].Context.PalRemaps},
		{"common fightfx", engine.Explod{OwnPal: true, Common: true, PalRemaps: mine}, nil},
	} {
		if got := m.ExplodRemaps(0, c.e); !equalRemaps(got, c.want) {
			t.Errorf("%s: remaps = %v, want %v", c.name, got, c.want)
		}
	}
}

// An AllPalFX is on everything, over the effect a thing has of its own, which stays under it
// (getSynFx, v1.0.0, image.go:95-121).
func TestTints_AnAllPalFXIsOverTheEffectOfEachThing(t *testing.T) {
	m := drawnMatch(t)
	m.AllPalFX = stagePalFX(evaluator.ControllerEvent{Params: []evaluator.EventParam{
		{Name: "time", Values: []float64{-1}}, {Name: "add", Values: []float64{51, 0, 0}}, {Name: "mul", Values: []float64{128, 256, 256}}, {Name: "color", Values: []float64{128}}}})
	if got := m.FighterTint(1); !got.On || got.Add[0] != 0.2 || got.Mul[0] != 0.5 || got.Gray != 0.5 {
		t.Errorf("fighter tint = %+v, want add 51/255, mul 1/2 and half its colour", got)
	}
	m.runtimes[1].Context.PalFX = palFXOf(10)
	if got := m.FighterTint(1); addOf(got) != 61 || got.Mul[0] != 0.5 {
		t.Errorf("fighter tint = %+v, want its own add 10 and the 51, and mul 1/2", got)
	}
}

// A BGPalFX is on the stage alone, with the AllPalFX over it (withStacked, v1.0.0, stage.go:744).
func TestStageTint_IsTheBGPalFXWithTheAllPalFXOverIt(t *testing.T) {
	m := drawnMatch(t)
	m.BGPalFX = evaluator.NewPalFX(0)
	m.BGPalFX.Time, m.BGPalFX.Mul = 3, [3]int{64, 64, 64}
	if m.FighterTint(0).On || m.FillTint().On {
		t.Error("a BGPalFX is on a fighter or on what fills the screen")
	}
	m.AllPalFX = evaluator.NewPalFX(0)
	m.AllPalFX.Time, m.AllPalFX.Mul = 5, [3]int{128, 128, 128}
	if got := m.StageTint(); got.Mul[0] != 0.125 {
		t.Errorf("stage tint = %+v, want mul 1/8", got)
	}
	m.BGPalFX.Age, m.AllPalFX.Age = 3, 3
	if got := m.StageTint(); got.Mul[0] != 0.5 {
		t.Errorf("stage tint = %+v, want mul 1/2 once the BGPalFX is over", got)
	}
}

// The order the fighters ran in, not what they do once they have (match kakou-gadgets, tick 499:
// a fighter that starts to attack in the tick is drawn under the one that attacked before).
func TestDrawOrder_AFighterThatStartsToAttackKeepsItsPlaceForTheTick(t *testing.T) {
	m := drawnMatch(t)
	for slot := range 2 {
		m.runtimes[slot].Context.MoveType = 'A'
		m.runtimes[slot].Context.RunOrder = 2 - slot
	}
	var fighters []int
	for _, d := range m.DrawOrder(nil) {
		if d.Kind == DrawFighter {
			fighters = append(fighters, d.Slot)
		}
	}
	if len(fighters) != 2 || fighters[1] != 1 {
		t.Errorf("fighters drawn = %v, want player 2, who ran first, over player 1", fighters)
	}
}

func passes(list []Drawn) []DrawPass {
	var out []DrawPass
	for _, d := range list {
		out = append(out, d.Pass)
	}
	return out
}

// Ikemen GO draws the sprites of layer -1 before the stage's layer 0, those of
// layer 0 under the shadows when they are `under` and over them otherwise, and
// those of layer 1 over the stage's front layer (system.go:3743-3840); a
// layerno is the explod's, the projectile's (projlayerno) or the fighter's
// (SprPriority controller).
func TestDrawOrder_TheLayerPutsAnythingInItsPass(t *testing.T) {
	m := drawnMatch(t)
	m.runtimes[0].Context.LayerNo = -1
	m.runtimes[1].Context.LayerNo = 1
	m.runtimes[0].Explods = []engine.Explod{{LayerNo: -1}, {LayerNo: 0, Under: true}, {LayerNo: 0}, {LayerNo: 1}}
	m.runtimes[1].Projectiles = []engine.Projectile{{LayerNo: 1, SprPriority: 3}}
	list := m.DrawOrder(nil)
	want := []DrawPass{PassBack, PassBack, PassUnder, PassMain, PassTop, PassTop, PassTop}
	if got := passes(list); len(got) != len(want) {
		t.Fatalf("passes = %v (%v), want %v", got, drawnNames(list), want)
	}
	for i, p := range passes(list) {
		if p != want[i] {
			t.Fatalf("passes = %v (%v), want %v", passes(list), drawnNames(list), want)
		}
	}
	// Each pass keeps the rule: a fighter of layer -1 is with the explod of layer -1, the older explod over the newer.
	sameNames(t, list, "e00", "f0", "e01", "e02", "e03", "f1", "p10")
}

func TestDrawOrder_AnExplodsPriorityBeatsItsOwnersAndAProjectileTakesItsOwn(t *testing.T) {
	m := drawnMatch(t)
	m.runtimes[1].Projectiles = []engine.Projectile{{SprPriority: -4}}
	m.runtimes[0].Explods = []engine.Explod{{SprPriority: 1}}
	sameNames(t, m.DrawOrder(nil), "p10", "f1", "f0", "e00")
}

// A ghost of the afterimage is drawn at the priority its fighter had when it
// was recorded, or the fighter's less 2 when that is not lower, and one lower
// for each step back (recAndCue, char.go:1747-1773), so it is under the
// fighter and over what has a lower priority than it.
func TestDrawOrder_AGhostIsDrawnAtItsFightersPriorityLessTwoAndAStep(t *testing.T) {
	m := drawnMatch(t)
	m.AfterImages[0].Start(aiEvent("AfterImage", map[string][]float64{"time": {-1}, "length": {8}, "framegap": {2}}), true)
	for range 10 {
		m.AfterImages[0].Record(Ghost{}, false)
	}
	m.runtimes[0].Explods = []engine.Explod{{SprPriority: -3}}
	list := m.DrawOrder(nil)
	// 4 ghosts, at -2, -3, -4 and -5. The explod at -3 ties with the ghost of step 1 and, added after it, is under it.
	sameNames(t, list, "a03", "a02", "e00", "a01", "a00", "f1", "f0")
}

func TestDrawOrder_AGhostRecordedAtALowerPriorityKeepsIt(t *testing.T) {
	m := drawnMatch(t)
	m.runtimes[0].Context.SprPriority = 5
	m.AfterImages[0].Start(aiEvent("AfterImage", map[string][]float64{"time": {-1}, "length": {5}, "framegap": {2}}), true)
	for range 6 {
		m.AfterImages[0].Record(Ghost{Priority: -10}, false)
	}
	var priorities []int
	for _, d := range m.DrawOrder(nil) {
		if d.Kind == DrawGhost {
			priorities = append(priorities, d.priority)
		}
	}
	if len(priorities) != 2 || priorities[0] != -11 || priorities[1] != -10 {
		t.Errorf("ghost priorities = %v, want -11 then -10 (recorded -10 less the step, bottom first)", priorities)
	}
}

// The character's priority falls by 1 between two images a step apart: both are at the same one, and the newest, which
// Ikemen GO adds first, is over the older (tick 842 of the match brakk-throws).
func TestDrawOrder_OfTwoGhostsAtOnePriorityTheNewestIsOnTop(t *testing.T) {
	m := drawnMatch(t)
	m.runtimes[0].Context.SprPriority = 5
	m.AfterImages[0].Start(aiEvent("AfterImage", map[string][]float64{"time": {-1}, "length": {2}, "framegap": {1}}), true)
	for _, priority := range []int{0, -1, -1} {
		m.AfterImages[0].Record(Ghost{Priority: priority}, false)
	}
	var steps []int
	for _, d := range m.DrawOrder(nil) {
		if d.Kind == DrawGhost {
			steps = append(steps, m.GhostOf(d).Step)
		}
	}
	if !slices.Equal(steps, []int{1, 0}) {
		t.Errorf("steps from the bottom up = %v, want 1 then 0", steps)
	}
}

// A frame with a trail, a helper, a projectile and explods asks for their
// order, tints and remaps without allocating once the buffers are warm.
func TestDrawOrder_AndTheTintsDoNotAllocateOnceWarm(t *testing.T) {
	m := drawnMatch(t)
	m.AfterImages[0].Start(aiEvent("AfterImage", map[string][]float64{"time": {-1}, "length": {8}, "framegap": {2}}), true)
	for range 10 {
		m.AfterImages[0].Record(Ghost{}, false)
	}
	m.runtimes[0].Context.PalFX = palFXOf(10)
	m.runtimes[0].Helpers = []engine.Helper{{Serial: 3}}
	m.runtimes[1].Projectiles = []engine.Projectile{{SprPriority: 3}}
	m.runtimes[0].Explods = []engine.Explod{{OwnPal: true, PalFX: palFXOf(5), PalRemaps: remapList(nil, [4]int{1, 1, 1, 2})}, {PalFXOwner: 3}}
	buf := m.DrawOrder(nil)
	allocs := testing.AllocsPerRun(50, func() {
		buf = m.DrawOrder(buf)
		for _, e := range m.Explods(0) {
			m.ExplodTint(0, e)
			m.ExplodRemaps(0, e)
		}
		m.FighterTint(0)
		m.HelperTint(0, 0)
		m.HelperRemaps(0, 0)
		m.ProjectileTint(1)
	})
	if allocs != 0 {
		t.Errorf("allocations per frame = %v, want 0", allocs)
	}
}
