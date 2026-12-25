package game

import (
	"math"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/openkakutou/engine/v2"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/match"
)

// wideFighters is kfm twice, the first written in a 640 by 480 localcoord
// (the common space is 320 wide: its ratio is 0.5).
func wideFighters(t *testing.T) (*Fighter, *Fighter) {
	t.Helper()
	a, b := kfmPair(t)
	a.Program = a.Program.WithLocalcoord(640, 480)
	return a, b
}

// engine v2.90.0 docs/localcoord.md: StartX is the start in the fighter's own
// space for a stage that gives it in the common one; the stage starts player 1
// at -70 (common), a 640-wide fighter stands at -140.
func TestMatch_AFighterOfAnotherLocalcoordStartsInItsOwnSpace(t *testing.T) {
	a, b := wideFighters(t)
	m, err := NewMatch(a, b, wideStage(), Setup{Rounds: 1})
	if err != nil {
		t.Fatal(err)
	}
	if got := m.FighterState(0).Position.X; got != -140 {
		t.Errorf("640-wide player 1 starts at x %v, want -140", got)
	}
	if got := m.FighterState(1).Position.X; got != 70 {
		t.Errorf("320-wide player 2 starts at x %v, want 70", got)
	}
}

// docs/localcoord.md: a position times the ratio is where it stands in the
// common space, the camera's; the sprite is drawn with the animation's ratio.
func TestMatch_FighterSpotIsInTheCommonSpace(t *testing.T) {
	a, b := wideFighters(t)
	m, err := NewMatch(a, b, wideStage(), Setup{Rounds: 1})
	if err != nil {
		t.Fatal(err)
	}
	m.FighterContext(0).HeldPos = match.Position{X: -140, Y: 40}
	m.FighterContext(0).DrawOffset = [2]float64{10, -6}
	pos, off, scale := m.FighterSpot(0)
	if pos != (match.Position{X: -70, Y: 20}) || off != [2]float64{5, -3} || scale != [2]float64{0.5, 0.5} {
		t.Errorf("spot = %v %v %v, want -70,20 offset 5,-3 ratio 0.5", pos, off, scale)
	}
	pos, off, scale = m.FighterSpot(1)
	if pos != m.FighterState(1).Position || off != [2]float64{} || scale != [2]float64{1, 1} {
		t.Errorf("a 320-wide fighter's spot = %v %v %v, want its position, no offset, ratio 1", pos, off, scale)
	}
}

// docs/localcoord.md: the camera is in the common space, a 640-wide fighter
// at x 100 gives it 50.
func TestMatch_CameraTargetsAreInTheCommonSpace(t *testing.T) {
	m := &Match{}
	setX(m, 0, 100)
	setX(m, 1, 80)
	m.runtimes[0].Context.LocalScl = 0.5
	m.runtimes[0].Context.Velocity.X = 4
	m.runtimes[0].Context.MoveCamera = [2]bool{true, true}
	m.runtimes[1].Context.MoveCamera = [2]bool{true, true}
	got := m.cameraTargets()
	if got.Leftest != 50 || got.LeftVel != 2 || got.Rightest != 80 {
		t.Errorf("targets = %+v, want leftest 50 going 2, rightest 80", got)
	}
}

// Engine 2.106.0: the camera follows the body, not the point: the front and
// back Width edges of a fighter count (char.go:12826-12835). A fighter facing
// right with a front edge of 20 and a back edge of 10 at x 100 stands from 90
// to 120 for the camera; one facing left at x 60 with the same edges, from 40
// to 70.
func TestMatch_CameraTargetsAreTheEdgesOfTheBodyNotThePoint(t *testing.T) {
	m := &Match{}
	setX(m, 0, 100)
	setX(m, 1, 60)
	for slot, facing := range [2]match.Facing{match.FacingRight, match.FacingLeft} {
		ctx := &m.runtimes[slot].Context
		ctx.MoveCamera = [2]bool{true, true}
		ctx.Facing = facing
		ctx.WidthEdge = [2]float64{20, 10}
	}

	got := m.cameraTargets()

	if got.Leftest != 40 || got.Rightest != 120 {
		t.Errorf("targets = %+v, want leftest 40 (the left-facing one's back edge) and rightest 120", got)
	}
}

// engine TickConfig.FollowCamera: the targets the engine gives, in the common
// space, move the camera and the edges it returns are the camera's. The same
// two heights as TestMatch_CameraFollowsTheHigherOfTwoFighters.
func TestMatch_FollowTargetsMoveTheCameraAndGiveItsEdges(t *testing.T) {
	m := &Match{cam: NewStageCamera(verticalStage(nil, 0, -150, 0), 50, 1, 320)}
	m.camState = m.cam.Start(CameraState{})
	var targets [match.MaxPlayers]engine.CameraTarget
	targets[0] = engine.CameraTarget{Present: true, InterPos: match.Position{Y: 30}, MoveCamera: [2]bool{true, true}}
	targets[1] = engine.CameraTarget{Present: true, InterPos: match.Position{Y: 80}, MoveCamera: [2]bool{true, true}}
	edges := m.followTargets(targets)
	if !near(m.CameraY(), -6.174) {
		t.Errorf("camera y = %v, want -6.174", m.CameraY())
	}
	if edges != m.Screen() {
		t.Errorf("edges = %v, want the camera's %v", edges, m.Screen())
	}
}

// A roster entry knows the ratio of its character's localcoord, which sizes
// its portraits (Ikemen GO char.go:4261-4264): 854 wide is 320/854, a .def with
// no localcoord or an unreadable one is 1.
func TestCharacterEntryOf_GivesTheRatioOfTheLocalcoord(t *testing.T) {
	fsys := fstest.MapFS{
		"chars/ash/ash.def":       {Data: []byte("[Info]\nname = \"Ash\"\nlocalcoord = 854, 480 ; wide\n[Files]\nsprite = ash.sff\n")},
		"chars/kfm/kfm.def":       {Data: []byte("[Info]\nname = \"Kfm\"\n[Files]\nsprite = kfm.sff\n")},
		"chars/solo/solo.def":     {Data: []byte("[Info]\nlocalcoord = 640\n")},
		"chars/broken/broken.def": {Data: []byte("[Info]\nlocalcoord = 0, 0\n")},
	}
	for name, want := range map[string]float64{"ash": 320.0 / 854, "kfm": 1, "solo": 0.5, "broken": 1} {
		got := CharacterEntryOf(fsys, name, "chars/"+name+"/"+name+".def").PortraitScale()
		if math.Abs(got-want) > 1e-9 {
			t.Errorf("%s: ratio %v, want %v", name, got, want)
		}
	}
}

func sizeScales(t *testing.T, size string) *evaluator.Constants {
	t.Helper()
	c, err := evaluator.ParseConstants(strings.NewReader("[Size]\n" + size))
	if err != nil {
		t.Fatal(err)
	}
	return c
}

// Ikemen GO draws a fighter at baselocalscl x size.xscale by baselocalscl x
// size.yscale (char.go:13508-13520): Rock Lee's .6 and .7 in a 320-wide space.
func TestDrawScale_IsTheCharactersSizeScaleTimesItsLocalcoordRatio(t *testing.T) {
	ctx := &evaluator.Context{Consts: sizeScales(t, "xscale = 0.6\nyscale = 0.7\n")}
	// The constants are float32: exact to 1e-6.
	if got := DrawScale(ctx); math.Abs(got[0]-0.6) > 1e-6 || math.Abs(got[1]-0.7) > 1e-6 {
		t.Errorf("320-wide: %v, want 0.6 0.7", got)
	}
	ctx.Consts = evaluator.DefaultConstantsAt(640, 480)
	if got := DrawScale(ctx); got != [2]float64{0.5, 0.5} {
		t.Errorf("640-wide without a size scale: %v, want 0.5 0.5", got)
	}
}

// Ikemen GO draws a fighter at its interPos (char.go:13501-13503), the position it
// held on the tick after another pushed it: Kira's foot, 8 units off in a film.
func TestFighterSpot_IsThePositionAPushedFighterHeld(t *testing.T) {
	m := drawnMatch(t)
	ctx := m.FighterContext(0)
	ctx.HeldPos = match.Position{X: ctx.Position.X - 8, Y: 0}
	if pos, _, _ := m.FighterSpot(0); pos != CommonPosition(ctx.HeldPos, ctx.Scl()) {
		t.Errorf("drawn at %v, want the held position %v", pos, ctx.HeldPos)
	}
}

// A helper held on its root (Dark Phoenix's wings, bound again on every tick) is drawn
// with it: at the position its bind gave, moved with a root drawn where it was held. One
// the bind has let go is drawn where it stands, one never bound where it was held.
func TestHelperPosition_FollowsTheOneThatHoldsIt(t *testing.T) {
	m := drawnMatch(t)
	root := m.FighterContext(0)
	root.Position, m.State.Fighters[0].Position = match.Position{X: 40}, match.Position{X: 40}
	bind := evaluator.HelperBind{Root: true, Pos: [2]float64{-5, -30}, Facing: 1}
	never := evaluator.HelperBind{}
	for name, c := range map[string]struct {
		rootHeld, x float64
		bind        evaluator.HelperBind
		wantX       float64
	}{
		"bound":                           {40, 35, bind, 35},
		"bound to a root that was pushed": {32, 35, bind, 27},
		"let go":                          {32, 90, bind, 90},
		"never bound":                     {40, 35, never, 28},
	} {
		root.HeldPos.X = c.rootHeld
		h := engine.Helper{}
		h.Context.Position, h.Context.Bind = match.Position{X: c.x, Y: 30}, c.bind
		h.Context.HeldPos = match.Position{X: c.x - 7, Y: 30} // as the engine leaves it: a tick behind
		if got, want := m.helperPosition(0, &h), (match.Position{X: c.wantX, Y: 30}); got != want {
			t.Errorf("%s: drawn at %v, want %v", name, got, want)
		}
	}
}
