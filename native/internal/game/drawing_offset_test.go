package game

import (
	"os"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/openkakutou/engine/v2"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/engine/v2/match"
	"github.com/openkakutou/game/native/internal/testchar"
	"github.com/openkakutou/stage"
)

// kfmWith is the reference kfm with drawOffset as its draw.offset ("" keeps
// it), and states, read before its own.
func kfmWith(t *testing.T, drawOffset, states string) *Fighter {
	t.Helper()
	fsys := testchar.V1Kfm(t, reference)
	if drawOffset != "" {
		constants := string(fsys["chars/kfm/kfm.cns"].Data)
		constants = strings.Replace(constants, "draw.offset = 0,0", "draw.offset = "+drawOffset, 1)
		fsys["chars/kfm/kfm.cns"].Data = []byte(constants)
	}
	def := string(fsys[testchar.Def].Data)
	def = strings.Replace(def, "[Files]", "[Files]\nst = added.cns", 1)
	def = strings.Replace(def, "st      = kfm.cns", "st0     = kfm.cns", 1)
	fsys[testchar.Def].Data = []byte(def)
	fsys["chars/kfm/added.cns"] = &fstest.MapFile{Data: []byte(states)}
	f, err := LoadFighter(fsys, testchar.Def, "common")
	if err != nil {
		t.Fatal(err)
	}
	return f
}

// v1.0.0, char.go:10141-10147: a fighter is drawn at its position moved by its
// size.draw.offset, x toward its facing, and by its Offset controller, x not
// turned.
func TestFighterSpot_CountsTheDrawOffsetOfTheCharacter(t *testing.T) {
	m := drawnMatch(t)
	ctx := m.FighterContext(0)
	ctx.Consts = sizeScales(t, "draw.offset = -3, 5\n")
	ctx.DrawOffset = [2]float64{10, 1}
	for facing, want := range map[match.Facing][2]float64{match.FacingRight: {7, 6}, match.FacingLeft: {13, 6}} {
		ctx.Facing = facing
		if _, off, _ := m.FighterSpot(0); off != want {
			t.Errorf("facing %v: offset %v, want %v", facing, off, want)
		}
	}
}

// offsetHelper is a helper at 40,10 whose size.draw.offset is -3,5.
func offsetHelper(t *testing.T) engine.Helper {
	h := engine.Helper{Serial: 1}
	h.Context.HeldPos = match.Position{X: 40, Y: 10}
	h.Context.Facing = match.FacingLeft
	h.Context.Consts = sizeScales(t, "draw.offset = -3, 5\n")
	h.Context.Drawn = evaluator.DrawnAnim{No: 0, Time: 1}
	return h
}

// A helper is drawn as a fighter is, its shake when hit included
// (Char.cueDraw, v1.0.0, char.go:12887, 12983).
func TestDrawOrder_AHelperCountsItsDrawOffset(t *testing.T) {
	m := drawnMatch(t)
	h := offsetHelper(t)
	placeOf := func() match.Position {
		m.runtimes[0].Helpers = []engine.Helper{h}
		for _, d := range m.DrawOrder(nil) {
			if d.Kind == DrawHelper {
				return d.Pos
			}
		}
		t.Fatal("no helper drawn")
		return match.Position{}
	}
	if got, want := placeOf(), (match.Position{X: 43, Y: 5}); got != want {
		t.Errorf("drawn at %v, want %v", got, want)
	}
	h.Context.GetHit.HitShakeTime, h.Context.Time = 3, 1
	if got, want := placeOf(), (match.Position{X: 44, Y: 5}); got != want {
		t.Errorf("being hit: drawn at %v, want %v", got, want)
	}
}

// v1.0.0, char.go:13062-13064: a shadow starts from the place the body is drawn
// at, but its height is counted without the offset: it fades no sooner.
func TestCasts_TheDrawOffsetMovesTheShadowButNotItsHeight(t *testing.T) {
	st := shadowStage(stage.FighterImage{Intensity: 96, XScale: 1, YScale: 0.5, YDelta: 1, FadeBegin: -10, FadeEnd: -50}, stage.Reflection{})
	m := castMatch(t, st)
	h := offsetHelper(t)
	h.Context.Consts = sizeScales(t, "")
	m.runtimes[0].Helpers = []engine.Helper{h}
	castOfHelper := func() Cast {
		for _, c := range m.Casts(nil) {
			if c.Helper {
				return c
			}
		}
		t.Fatal("the helper casts nothing")
		return Cast{}
	}
	plain := castOfHelper()
	m.runtimes[0].Helpers[0].Context.Consts = sizeScales(t, "draw.offset = -3, 5\n")
	moved := castOfHelper()
	if !near(moved.Anchor[0]-plain.Anchor[0], 3) || !near(moved.Anchor[1]-plain.Anchor[1], -2.5) {
		t.Errorf("anchor went from %v to %v, want 3 right and 2.5 (half of 5) up", plain.Anchor, moved.Anchor)
	}
	if !near(moved.Weight, plain.Weight) {
		t.Errorf("weight went from %v to %v, want the same", plain.Weight, moved.Weight)
	}
}

// The ghosts are recorded where the fighter is drawn, without its shake
// (recAndCue before the hitshake, v1.0.0, char.go:12971-12984).
func TestAfterImage_AGhostIsWhereTheFighterWasDrawn(t *testing.T) {
	a, b := kfmWith(t, "-3, 5", ""), kfmWith(t, "", "")
	m, err := NewMatch(a, b, wideStage(), Setup{Rounds: 1})
	if err != nil {
		t.Fatal(err)
	}
	m.AfterImages[0].Start(aiEvent("AfterImage", map[string][]float64{"time": {-1}, "length": {8}, "framegap": {1}}), true)
	for range 3 {
		if err := m.Step([2]input.TickInput{}); err != nil {
			t.Fatal(err)
		}
	}
	ghosts := m.Ghosts(0, nil)
	if len(ghosts) == 0 {
		t.Fatal("no ghost")
	}
	at := m.FighterState(0).Position
	if want := (match.Position{X: at.X - 3, Y: at.Y - 5}); ghosts[0].Position != want {
		t.Errorf("ghost at %v, want %v", ghosts[0].Position, want)
	}
}

// A spark faces as the one that hits does, a helper as well as a fighter: the engine's event says it.
func TestSparks_FaceTheWayTheEventSays(t *testing.T) {
	var s Sparks
	turned := sparkEvent("2", 10, 30)
	turned.Params[3].Values = []float64{-1}
	s.Add([match.MaxPlayers][]evaluator.ControllerEvent{{turned, sparkEvent("2", 10, 30)}}, [match.MaxPlayers]SparkSource{})
	if s.Live[0].Facing != match.FacingLeft || s.Live[1].Facing != match.FacingRight {
		t.Errorf("sparks face %v and %v, want left and right", s.Live[0].Facing, s.Live[1].Facing)
	}
}

// The engine gives the place of a spark with the drawing offset of the one that hits (Explod.setPos, v1.0.0,
// char.go:1768-1777): the match shows it there, and adds nothing of the fighter's own.
func TestMatch_ASparkIsShownAtThePlaceOfItsEvent(t *testing.T) {
	m, err := NewMatch(kfmWith(t, "-3,5", ""), kfmWith(t, "", ""), wideStage(), Setup{Rounds: 1, Effects: LoadCommonEffects(os.DirFS("../../.."), nil)})
	if err != nil {
		t.Fatal(err)
	}
	untilFight(t, m)
	m.State.Fighters[1].Position.X = m.State.Fighters[0].Position.X + 40
	m.runtimes[1].Context.Position.X = m.State.Fighters[1].Position.X
	for i := range 40 {
		in := [2]input.TickInput{}
		if i == 0 {
			in[0] = input.TickInput{Buttons: map[string]bool{"a": true}}
		}
		if err := m.Step(in); err != nil {
			t.Fatal(err)
		}
		if len(m.Sparks.Live) == 0 {
			continue
		}
		for _, e := range m.FighterContext(0).Events {
			if e.Type != "HitSpark" {
				continue
			}
			got := m.Sparks.Live[0]
			if x, y := e.Param("x").Values[0], e.Param("y").Values[0]; got.X != x || got.Y != y {
				t.Errorf("spark at %v, %v, want %v, %v", got.X, got.Y, x, y)
			}
			return
		}
	}
	t.Fatal("the light kick never showed a spark")
}

// What the engine places on a fighter is right on its sprite: an explod bound at
// 0,0 with its draw.offset, a helper bound to it, pushed or not.
func TestMatch_WhatIsBoundToAFighterIsDrawnOnIt(t *testing.T) {
	const binds = `
[Statedef -2]
[State -2, explod]
type = Explod
trigger1 = numexplod(77) = 0
id = 77
anim = 0
postype = p1
pos = 0, 0
bindtime = -1
removetime = -1

[State -2, helper]
type = Helper
trigger1 = !ishelper
trigger1 = numhelper(78) = 0
id = 78
stateno = 7800
postype = p1
pos = 0, 0

[Statedef 7800]
type = S
physics = N
anim = 0
[State 7800, bind]
type = BindToRoot
trigger1 = 1
time = 1
pos = 0, 0
`
	m, err := NewMatch(kfmWith(t, "-3, 5", binds), kfmWith(t, "", ""), closeStage(), Setup{Rounds: 1})
	if err != nil {
		t.Fatal(err)
	}
	drawn := 0
	for tick := range 400 {
		if err := m.Step([2]input.TickInput{{Right: tick%60 < 40}, {}}); err != nil {
			t.Fatal(err)
		}
		pos, off, _ := m.FighterSpot(0)
		body := movedBy(pos, off)
		for _, d := range m.DrawOrder(nil) {
			if d.Slot != 0 || tick < 2 {
				continue
			}
			var at match.Position
			switch d.Kind {
			case DrawHelper:
				at = d.Pos
			case DrawExplod:
				e := m.Explods(0)[d.Index]
				if e.ID != 77 {
					continue
				}
				at = CommonPosition(e.Position, e.LocalScl())
			default:
				continue
			}
			drawn++
			if !near(at.X, body.X) || !near(at.Y, body.Y) {
				t.Fatalf("tick %d: kind %v at %v, the fighter at %v", tick, d.Kind, at, body)
			}
		}
	}
	if drawn < 700 {
		t.Errorf("%d bound things drawn in 400 ticks, want about 800", drawn)
	}
}
