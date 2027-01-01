package game

import (
	"math"
	"testing"

	"github.com/openkakutou/engine/v2"
	"github.com/openkakutou/engine/v2/match"
	"github.com/openkakutou/stage"
)

// trainingStage carries the values of Training.def (quick-versus-bootstrap):
// localcoord 1280,720, boundleft/boundright -1420/1420, zoomout 0.5.
func trainingStage() *stage.Stage {
	return &stage.Stage{
		BGdef:        stage.BGdef{LocalCoordWidth: 1280, LocalCoordHeight: 720, ZoomOut: 0.5, ZoomIn: 0.8},
		CameraBounds: stage.CameraBounds{Left: -1420, Right: 1420},
	}
}

// trainingTension is Training.def's [Camera] tension.
const trainingTension = 400

// cameraHeight is what a match's camera keeps of its height: Y, Free and the
// last Highest.
func cameraHeight(m *Match) CameraState {
	s := m.camState
	return CameraState{Y: s.Y, Free: s.Free, Highest: s.Highest}
}

// setX and setY put the fighter of slot at x or y (up) where the engine says it
// stands and where the camera sees it (the interpolated position, which the
// engine keeps in the context).
func setX(m *Match, slot int, x float64) {
	m.fighterState(slot).Position.X = x
	m.runtime(slot).Context.InterPos.X = x
}

func setY(m *Match, slot int, y float64) {
	m.fighterState(slot).Position.Y = y
	m.runtime(slot).Context.InterPos.Y = y
}

func near(a, b float64) bool { return math.Abs(a-b) < 1e-6 }

// near32 is a float32 result of the camera against the value worked out by hand, within what a float32
// holds of it: a few units of its last place.
func near32(got float32, want float64) bool {
	return math.Abs(float64(got)-want) <= 1e-6*math.Max(1, math.Abs(want))
}

// followX is the camera's x after one step from x at zoom 1 with the
// fighters' extremes given.
func followX(c StageCamera, x, leftest, rightest float32, snap bool) float32 {
	s := CameraState{X: x, Scale: 1}
	return c.Step(s, CameraTargets{Leftest: leftest, Rightest: rightest, HasX: true}, snap).X
}

// followY is the camera's state after one step from s with the highest
// fighter's height, if there is one.
func followY(c StageCamera, s CameraState, highest float32, found, snap bool) CameraState {
	if s.Scale == 0 {
		s.Scale = 1
	}
	return c.Step(s, CameraTargets{Highest: highest, Lowest: highest, HasY: found}, snap)
}

func TestStageScale_LocalcoordWidthMapsOntoTheView(t *testing.T) {
	if s := StageScale(trainingStage(), 320); !near(s, 0.25) {
		t.Fatalf("scale = %v, want 0.25 (320/1280)", s)
	}
	if s := StageScale(&stage.Stage{}, 320); !near(s, 1) {
		t.Fatalf("scale without localcoord = %v, want 1 (MUGEN default 320)", s)
	}
}

func TestStageGroundShift_ShorterStageIsBottomAligned(t *testing.T) {
	// 720*0.25 = 180 rows of stage for a 240-row view: 60 rows below the top.
	if d := StageGroundShift(trainingStage(), 0.25, 240); !near(d, 60) {
		t.Fatalf("shift = %v, want 60", d)
	}
}

func TestLayerOrigin_SpriteAxisSitsOnTheStartPoint(t *testing.T) {
	// [BG BG]: start 0,0, delta 0,0, sprite 2,0 axis 364,361. Its left edge
	// lies left of the screen centre, not on it (the black left half).
	bg := stage.BGElement{StartX: 0, StartY: 0}
	x, y := LayerOrigin(bg, 364, 361, 0, 0, 0.25, 320, 60)
	if !near(x, 160-91) || !near(y, 60-90.25) {
		t.Fatalf("origin = %v,%v, want 69,-30.25", x, y)
	}
}

func TestLayerOrigin_ScrollsAgainstTheCameraByDelta(t *testing.T) {
	// [BG Back]: start 0,412, delta 0.307; camera 100 game px = 400 stage units.
	back := stage.BGElement{StartY: 412, DeltaX: 0.307, DeltaY: 1}
	x, y := LayerOrigin(back, 364, 361, 100, 0, 0.25, 320, 60)
	if !near(x, 160+0.25*(-400*0.307-364)) || !near(y, 60+0.25*(412-361)) {
		t.Fatalf("origin = %v,%v", x, y)
	}
}

func TestTileRun_InfiniteTileCoversTheView(t *testing.T) {
	first, n := TileRun(69, 182.25, 320, 1)
	if !near(first, 69-182.25) || n != 3 {
		t.Fatalf("run = %v x%d, want -113.25 x3", first, n)
	}
}

func TestTileRun_NoTileIsOneCopyAndCountedTileRepeats(t *testing.T) {
	if first, n := TileRun(69, 182.25, 320, 0); first != 69 || n != 1 {
		t.Fatalf("no tile = %v x%d", first, n)
	}
	if first, n := TileRun(69, 182.25, 320, 2); first != 69 || n != 2 {
		t.Fatalf("tile 2 = %v x%d", first, n)
	}
}

func TestStageCamera_StartsAtStartXAndHoldsWhenFightersStayCentred(t *testing.T) {
	c := NewStageCamera(trainingStage(), trainingTension, 0.25, 320)
	if c.Start(CameraState{}).X != 0 {
		t.Fatalf("start = %v", c.Start(CameraState{}).X)
	}
	// p1startx/p2startx -280/280 stage units = -70/70 game px.
	if x := followX(c, 0, -70, 70, true); !near32(x, 0) {
		t.Fatalf("x = %v, want 0", x)
	}
}

func TestStageCamera_SnapKeepsTheLeadingFighterATensionFromTheEdge(t *testing.T) {
	c := NewStageCamera(trainingStage(), trainingTension, 0.25, 320)
	// tension 400*0.25 = 100: rightest 240 pulls the right edge to 340.
	if x := followX(c, 0, 100, 240, true); !near32(x, 170) {
		t.Fatalf("x = %v, want 170", x)
	}
}

func TestStageCamera_SmoothedStepEasesTowardTheTarget(t *testing.T) {
	c := NewStageCamera(trainingStage(), trainingTension, 0.25, 320)
	// Three easing passes of camera.go's tension smoothing, by hand.
	if x := followX(c, 0, 100, 240, false); !near32(x, (-136.89475+185.95775)/2) {
		t.Fatalf("x = %v, want 24.5315", x)
	}
}

func TestStageCamera_StopsAtTheStageBound(t *testing.T) {
	c := NewStageCamera(trainingStage(), trainingTension, 0.25, 320)
	// boundright 1420*0.25 = 355, widened by halfWidth/zoomout - halfWidth = 160.
	if x := followX(c, 0, 600, 700, true); !near32(x, 515) {
		t.Fatalf("x = %v, want 515", x)
	}
	if x := followX(c, 0, -700, -600, true); !near32(x, -515) {
		t.Fatalf("x = %v, want -515", x)
	}
}

// camera.go:85, stage.go:1384: the library gives 50 for an absent key; a written
// 0 is followed, and a negative one is 0 (camera.go:340, Max(0, tension*localscl)).
func TestCameraTension_FollowsAWrittenZero(t *testing.T) {
	st := trainingStage()
	for _, c := range []struct{ written, want int }{{trainingTension, trainingTension}, {0, 0}, {-30, 0}, {50, 50}} {
		st.BGdef.Tension = c.written
		if got := CameraTension(st); got != c.want {
			t.Errorf("tension %d reads %d, want %d", c.written, got, c.want)
		}
	}
}

func TestStageCamera_StartsAtTheStagesStartX(t *testing.T) {
	st := trainingStage()
	st.BGdef.CameraStartX = 200 // stage units, 50 game px
	c := NewStageCamera(st, trainingTension, 0.25, 320)
	if c.Start(CameraState{}).X != 50 {
		t.Fatalf("start = %v, want 50", c.Start(CameraState{}).X)
	}
}

func TestLayerOrigin_ScaleStartScalesTheSpriteAxis(t *testing.T) {
	// Training's scalestart 2.4: the axis offset grows with the drawn size.
	bg := stage.BGElement{StartX: 0, StartY: 0, ScaleStartX: 2.4, ScaleStartY: 2.4}
	x, y := LayerOrigin(bg, 100, 50, 0, 0, 0.25, 320, 60)
	if !near(x, 160-0.25*100*2.4) || !near(y, 60-0.25*50*2.4) {
		t.Fatalf("origin = %v,%v, want 100,30", x, y)
	}
}

func TestElementScale_AnUnsetScaleDrawsAtNormalSize(t *testing.T) {
	sx, sy := ElementScale(stage.BGElement{}, 0)
	if sx != 1 || sy != 1 {
		t.Fatalf("scale = %v,%v, want 1,1", sx, sy)
	}
	sx, sy = ElementScale(stage.BGElement{ScaleStartX: 2.4, ScaleStartY: 3}, 0)
	if sx != 2.4 || sy != 3 {
		t.Fatalf("scale = %v,%v, want 2.4,3", sx, sy)
	}
}

func TestGroundLine_FollowsTheResolvedZOffsetScaledAndShifted(t *testing.T) {
	st := trainingStage()
	st.BGdef.ResolvedZOffset = 600
	if got := GroundLine(st, 0.25, 60, 220); !near(got, 60+150) {
		t.Fatalf("ground = %v, want 210", got)
	}
	st.BGdef.ResolvedZOffset = 0
	if got := GroundLine(st, 0.25, 60, 220); got != 220 {
		t.Fatalf("ground without zoffset = %v, want the default 220", got)
	}
}

// verticalStage is a 320x240 stage with the vertical settings of its
// [Camera] section: verticalfollow (nil when the key is absent), floortension,
// boundhigh and boundlow.
func verticalStage(follow *float64, floorTension, high, low int) *stage.Stage {
	return &stage.Stage{
		BGdef:        stage.BGdef{LocalCoordWidth: 320, LocalCoordHeight: 240, VerticalFollow: follow, FloorTension: floorTension},
		CameraBounds: stage.CameraBounds{High: high, Low: low},
	}
}

func follow(v float64) *float64 { return &v }

// camera.go:483, 711-718 (Ikemen GO @ 54d4148a): on a round's first frame the
// camera is at (highest + floortension) * verticalfollow, within boundhigh and
// the larger of boundhigh and boundlow. highest is in Ikemen GO's y, negative
// up.
func TestStageCamera_SnapsToTheHighestFighterTimesVerticalFollow(t *testing.T) {
	for _, c := range []struct {
		name       string
		st         *stage.Stage
		highest    float32
		wantHeight float64
	}{
		{"a stage without verticalfollow follows at 0.2", verticalStage(nil, 0, -150, 0), -100, -20},
		{"verticalfollow 0 holds the camera", verticalStage(follow(0), 0, -150, 0), -100, 0},
		{"floortension is added before verticalfollow", verticalStage(follow(.95), 20, -150, 0), -100, -76},
		{"floortension pushes the camera below the ground", verticalStage(follow(.95), 30, -150, 40), 0, 28.5},
		{"the camera stops at boundhigh", verticalStage(follow(.95), 0, -25, 0), -400, -25},
		{"the camera stops at boundlow", verticalStage(follow(.95), 100, -25, 40), 0, 40},
		{"a boundlow under boundhigh is raised to it", verticalStage(follow(1), 0, 10, 0), 0, 10},
	} {
		t.Run(c.name, func(t *testing.T) {
			cam := NewStageCamera(c.st, 50, 1, 320)
			got := followY(cam, CameraState{}, c.highest, true, true)
			if !near32(got.Y, c.wantHeight) {
				t.Fatalf("y = %v, want %v", got.Y, c.wantHeight)
			}
		})
	}
}

// stage.go: a stage's values are scaled by its localscl, 320 over its
// localcoord width: 0.25 for a 1280-wide one.
func TestStageCamera_AStageInAnotherLocalcoordScalesItsHeightValues(t *testing.T) {
	st := trainingStage()
	st.BGdef.VerticalFollow, st.BGdef.FloorTension = follow(.5), 40
	st.CameraBounds.High, st.CameraBounds.Low = -100, 0
	st.BGdef.ZoomOut, st.BGdef.ZoomIn = 1, 1 // the height alone, not scaled by a zoom
	cam := NewStageCamera(st, 50, 0.25, 320)
	// highest -80: (-80 + 40*0.25) * .5 = -35, bounded at -100*0.25 = -25.
	if got := followY(cam, CameraState{}, -80, true, true); !near32(got.Y, -25) {
		t.Fatalf("y = %v, want -25", got.Y)
	}
	// highest -40: (-40 + 10) * .5 = -15, inside the bounds.
	if got := followY(cam, CameraState{}, -40, true, true); !near32(got.Y, -15) {
		t.Fatalf("y = %v, want -15", got.Y)
	}
}

// camera.go:489-503: three passes a tick, the free value at .85/.15 of the
// target, the camera within 5.5 of it, else half a unit and verticalfollow/10.
func TestStageCamera_EasesTowardTheTargetInThreePasses(t *testing.T) {
	near5 := NewStageCamera(verticalStage(nil, 0, -150, 0), 50, 1, 320)
	// target -20: free -3, -5.55, -7.7175, the camera on it each pass.
	got := followY(near5, CameraState{}, -100, true, false)
	if !near32(got.Y, -7.7175) || !near32(got.Free, -7.7175) {
		t.Fatalf("near the target: y %v free %v, want -7.7175", got.Y, got.Free)
	}
	far := NewStageCamera(verticalStage(follow(.95), 0, -500, 0), 50, 1, 320)
	// target -380: the free value -57, -105.45, -146.6325 pulls the camera in
	// steps of 0.5 + (gap * .95 / 10): -5.8675, -15.7803, -28.66379...
	got = followY(far, CameraState{}, -400, true, false)
	if !near32(got.Y, -28.6637929375) || !near32(got.Free, -146.6325) {
		t.Fatalf("far from the target: y %v free %v, want -28.6637929375, -146.6325", got.Y, got.Free)
	}
}

// camera.go:491: the free value lands on its target once it is within one
// screen pixel of it, and the recorded run has 3 pixels to a view pixel
// (docs/differential.md): 0.43 of a view pixel away is not within one, 0.325
// is.
func TestStageCamera_TheFreeValueLandsWithinAScreenPixelOfItsTarget(t *testing.T) {
	cam := NewStageCamera(verticalStage(nil, 0, -150, 0), 50, 1, 320)
	// target -20. From 0.7 away the three passes leave 0.7*.85^3 = 0.43 of it.
	got := followY(cam, CameraState{Y: -19.3, Free: -19.3, Highest: -100}, 0, false, false)
	if !near32(got.Free, -20+0.7*0.614125) {
		t.Fatalf("free = %v, want -19.5702125 (not yet within a pixel)", got.Free)
	}
	// From 0.45 away the second pass leaves 0.325, which is within a pixel.
	got = followY(cam, CameraState{Y: -19.55, Free: -19.55, Highest: -100}, 0, false, false)
	if got.Free != -20 {
		t.Fatalf("free = %v, want it landed on -20", got.Free)
	}
}

// camera.go:241-246: with no fighter followed the camera keeps the highest of
// the last tick.
func TestStageCamera_KeepsTheLastHighestWhenNoFighterIsFollowed(t *testing.T) {
	cam := NewStageCamera(verticalStage(nil, 0, -150, 0), 50, 1, 320)
	got := followY(cam, CameraState{Highest: -100}, 0, false, true)
	if !near32(got.Y, -20) || got.Highest != -100 {
		t.Fatalf("y %v highest %v, want -20 and -100", got.Y, got.Highest)
	}
	got = followY(cam, got, -50, true, true)
	if got.Highest != -50 {
		t.Fatalf("highest = %v, want the one followed, -50", got.Highest)
	}
}

// A layer's y follows the camera's by its delta (stage.go:647-650), the camera
// in stage units (system.go:3702).
func TestLayerOrigin_ScrollsAgainstTheCameraHeightByDeltaY(t *testing.T) {
	// Camera 20 view px up (-20), 80 stage units at 0.25; delta y 0.5.
	e := stage.BGElement{StartY: 412, DeltaY: 0.5}
	_, y := LayerOrigin(e, 0, 361, 0, -20, 0.25, 320, 60)
	if !near(y, 60+0.25*(412-(-80)*0.5-361)) {
		t.Fatalf("y = %v, want 82.75", y)
	}
	pinned := stage.BGElement{StartY: 412}
	_, y = LayerOrigin(pinned, 0, 361, 0, -20, 0.25, 320, 60)
	if !near(y, 60+0.25*(412-361)) {
		t.Fatalf("a delta 0 layer moved: y = %v, want 72.75", y)
	}
}

// stage.go:671-672: the layer's y scale grows with the camera's height by
// scaledelta and delta.
func TestElementScale_ScaleDeltaYFollowsTheCameraHeight(t *testing.T) {
	e := stage.BGElement{ScaleStartY: 1, ScaleDeltaY: 0.01, DeltaY: 0.5}
	_, sy := ElementScale(e, -80)
	if !near(sy, 1+0.01*-80*0.5) {
		t.Fatalf("scale y = %v, want 0.6", sy)
	}
}

// heightMatch is a match whose camera is stage's and whose fighters stand at
// the heights the engine reports (y up), both followed on both axes.
func heightMatch(stage *stage.Stage, heights [2]float64) *Match {
	m := &Match{cam: NewStageCamera(stage, 50, 1, 320)}
	m.camState = m.cam.Start(CameraState{})
	for i, h := range heights {
		setY(m, i, h)
		m.runtimes[i].Context.MoveCamera = [2]bool{true, true}
	}
	return m
}

// char.go:12863-12866: the camera follows the highest fighter, whatever side
// it is on.
func TestMatch_CameraFollowsTheHigherOfTwoFighters(t *testing.T) {
	for _, heights := range [][2]float64{{30, 80}, {80, 30}} {
		m := heightMatch(verticalStage(nil, 0, -150, 0), [2]float64{heights[0], heights[1]})
		m.followCamera()
		// highest -80: target -16, free -2.4, -4.44, -6.174, the camera on it.
		if got := m.CameraY(); !near(got, -6.174) {
			t.Fatalf("heights %v: camera y = %v, want -6.174", heights, got)
		}
	}
}

// char.go:12863: a fighter with movecamera y off does not count.
func TestMatch_CameraIgnoresAFighterWithMoveCameraYOff(t *testing.T) {
	m := heightMatch(verticalStage(nil, 0, -150, 0), [2]float64{30, 80})
	m.runtimes[1].Context.MoveCamera[1] = false
	m.followCamera()
	// highest -30: target -6, free -.9, -1.665, -2.315...
	if got := m.CameraY(); !near(got, -2.31525) {
		t.Fatalf("camera y = %v, want -2.31525 (the lower fighter alone)", got)
	}
	m.runtimes[0].Context.MoveCamera[1] = false
	setY(m, 0, 200)
	m.followCamera()
	// Nobody followed: the last highest, -30, goes on pulling it.
	if got := m.CameraY(); got >= -2.31525 {
		t.Fatalf("camera y = %v, want it to go on toward -6", got)
	}
}

// system.go:2512, camera.go:210-215: a round starts with the camera at the
// fighters' start, whatever height the last round left it at.
func TestMatch_CameraHeightStartsAgainWithTheRound(t *testing.T) {
	m := teamMatchFlow(t, [2]Team{simul2, simul2}, true).Match
	m.cam = NewStageCamera(verticalStage(nil, 0, -150, 0), 50, 1, 320)
	m.camState = CameraState{Y: -20, Free: -20, Highest: -100, Scale: 1}
	m.startRound()
	if got := m.CameraY(); got != 0 {
		t.Fatalf("camera y after a round start = %v, want 0 (the fighters on the ground)", got)
	}
}

// char.go:186: a camera 20 view pixels up (-20) puts the ground 20 rows lower.
func TestCameraGround_ALowerCameraRaisesTheGroundAndARaisedOneLowersIt(t *testing.T) {
	if got := CameraGround(185, -20); got != 205 {
		t.Errorf("ground 185 under a camera at -20 = %v, want 205", got)
	}
	if got := CameraGround(185, 12); got != 173 {
		t.Errorf("ground 185 under a camera at 12 = %v, want 173", got)
	}
}

// anim.go:1579-1587, engine Explod.Space: a screen-space explod is placed on the
// view, unmoved by the camera and not zoomed, whatever its postype (left, right,
// front and back stand for the left or right edge, p1 for a space parameter of
// screen): x counts from the view's centre, y up from the ground line 190. With
// the ground level 190 the engine gives an edge explod y = 190 - posy.
func TestExplodViewPos_AScreenExplodStaysWhereItIsPlacedAtAnyZoom(t *testing.T) {
	for _, c := range []struct {
		name         string
		x, y         float64
		wantX, wantY float64
	}{
		{"left, pos x 20 y 50", -160 + 20, 190 - 50, 20, 50},
		{"right, pos x -20 y 50", 160 - 20, 190 - 50, 300, 50},
		{"p1 with space screen, pos x 30 y 50", -160 + 30, 190 - 50, 30, 50},
	} {
		for _, zoom := range []float64{1, 0.5} {
			// The camera is at x 40 and raised 20 view pixels: neither moves it.
			x, y := ExplodViewPos("screen", c.x, c.y, 190, 40, -20, zoom)
			if x != c.wantX || y != c.wantY {
				t.Errorf("%s at zoom %v: view %v,%v, want %v,%v", c.name, zoom, x, y, c.wantX, c.wantY)
			}
		}
	}
}

// A stage explod follows the camera's x and height and is zoomed about the view's
// middle and the ground line: a p1 explod at x 100, 10 up with the camera at x 40,
// raised 20 (the ground at row 210), zoom 0.5, is at view x 160 + 0.5 * (220 - 160) = 190, y 190 + 0.5 * (200 - 190) = 195. One placed from
// the left edge by the engine in the stage (camera left -280 + 20 / 0.5 = -240) lands
// 20 from the edge, as it would at zoom 1.
func TestExplodViewPos_AStageExplodFollowsTheCameraAndItsZoom(t *testing.T) {
	x, y := ExplodViewPos("stage", 100, 10, 190, 40, -20, 0.5)
	if x != 190 || y != 195 {
		t.Errorf("p1 explod at %v,%v, want 190,195", x, y)
	}
	x, _ = ExplodViewPos("stage", -240, 0, 190, 40, -20, 0.5)
	if x != 20 {
		t.Errorf("left-edge explod in the stage at %v, want 20", x)
	}
	x, y = ExplodViewPos("stage", 100, 10, 190, 40, -20, 1)
	if x != 220 || y != 200 {
		t.Errorf("p1 explod at zoom 1 at %v,%v, want 220,200", x, y)
	}
}

// stage.go:647-650, 671-672, 3702 with the axis not on the top edge and a
// stage scale of 0.25: the camera 20 view px up is 80 stage units, the layer's
// y scale 1 + 0.01*-80*0.5 = 0.6, its start 100 - (-80*0.5) = 140.
func TestLayerOrigin_ScaleDeltaYShrinksTheAxisOffsetWithTheCameraHeight(t *testing.T) {
	e := stage.BGElement{StartY: 100, DeltaY: 0.5, ScaleStartY: 1, ScaleDeltaY: 0.01}
	_, y := LayerOrigin(e, 0, 40, 0, -20, 0.25, 320, 60)
	if !near(y, 60+0.25*(140-40*0.6)) {
		t.Fatalf("y = %v, want 89", y)
	}
}

// camera.go:169-171, 508-543: a negative verticalfollow makes the camera
// follow by tension, tensionlow and tensionhigh 0: the highest fighter sits at
// the top of the view, the ground's row being 0 until the first step has set
// zoffset (-100 + 0 - 0).
func TestStageCamera_ANegativeVerticalFollowFollowsByTension(t *testing.T) {
	cam := NewStageCamera(verticalStage(follow(-1), 0, -150, 0), 50, 1, 320)
	if got := followY(cam, CameraState{}, -100, true, true); got.Y != -100 {
		t.Fatalf("y = %v, want -100", got.Y)
	}
}

// system.go:2543, camera.go:200-216, 485, 549: a round starts with the camera
// at its start, not snapped; the first action after it snaps, on the heights
// and positions of that tick, so a fighter in the air on its first tick is
// followed at once. The camera's last highest is kept (camera.go:58, 245).
func TestMatch_RoundStartLeavesTheSnapToTheFirstFollow(t *testing.T) {
	m := teamMatchFlow(t, [2]Team{simul2, simul2}, true).Match
	st := verticalStage(nil, 0, -150, 0)
	st.BGdef.CameraStartY = -40
	m.stage = st
	m.camState = CameraState{X: 33, Y: -20, Free: -20, Highest: -100, Scale: 1}

	m.startRound()

	if cameraHeight(m) != (CameraState{Y: -40, Free: -40, Highest: -100}) || m.CameraX() != 0 {
		t.Fatalf("at the round start: camera x %v, y %+v, want 0 and {-40 -40 -100}", m.CameraX(), cameraHeight(m))
	}
	for slot := range match.MaxPlayers {
		setY(m, slot, 0)
	}
	setY(m, 0, 150)
	m.followCamera()
	if cameraHeight(m) != (CameraState{Y: -30, Free: -30, Highest: -150}) {
		t.Fatalf("first follow: %+v, want the snap {-30 -30 -150}", cameraHeight(m))
	}
	setY(m, 0, 0)
	m.followCamera()
	// highest 0: target 0, free -25.5, -21.675, -18.42375, the camera on it.
	if got := m.CameraY(); !near32(float32(got), -18.42375) {
		t.Fatalf("second follow: y %v, want it eased to -18.42375", got)
	}
}

// pause.go: Reset Positions in training starts the round again, camera included.
func TestTraining_ResetPositionsLeavesTheSnapToTheNextFollow(t *testing.T) {
	m := trainingMatch(t, true)
	m.stage = verticalStage(nil, 0, -150, 0)
	m.camState = CameraState{Y: -20, Free: -20, Highest: -100, Scale: 1}
	if err := m.ResetPositions(); err != nil {
		t.Fatal(err)
	}
	setY(m, 0, 100)
	m.followCamera()
	if cameraHeight(m) != (CameraState{Y: -20, Free: -20, Highest: -100}) {
		t.Fatalf("camera after a reset and a first follow = %+v, want the snap {-20 -20 -100}", cameraHeight(m))
	}
}

// camera.go:346-348: the camera holds, and keeps its pending snap, while any
// fighter or helper asserts camerafreeze (sys.gsf).
func TestMatch_CameraHoldsWhileAFighterOrHelperAssertsCameraFreeze(t *testing.T) {
	m := heightMatch(verticalStage(nil, 0, -150, 0), [2]float64{100, 0})
	m.camSnap = true
	m.runtimes[1].Context.Asserted.Set("camerafreeze", true)
	m.followCamera()
	if cameraHeight(m) != (CameraState{}) || !m.camSnap {
		t.Fatalf("a fighter asserting it: camera %+v snap %v, want it held with the snap pending", cameraHeight(m), m.camSnap)
	}
	m.runtimes[1].Context.Asserted.Set("camerafreeze", false)
	m.runtimes[0].Helpers = []engine.Helper{{}}
	m.runtimes[0].Helpers[0].Context.Asserted.Set("camerafreeze", true)
	m.followCamera()
	if cameraHeight(m) != (CameraState{}) {
		t.Fatalf("a helper asserting it: camera %+v, want it held", cameraHeight(m))
	}
	m.runtimes[0].Helpers = nil
	m.followCamera()
	if cameraHeight(m) != (CameraState{Y: -20, Free: -20, Highest: -100}) {
		t.Fatalf("after the flag: camera %+v, want the pending snap {-20 -20 -100}", cameraHeight(m))
	}
}

// system.go:2850-2961, 4174: Ikemen GO's camera acts on every displayed frame,
// the slowed ones between two ticks included (camera.go:340).
func TestMatch_AHeldFrameStillMovesTheCamera(t *testing.T) {
	m := heightMatch(verticalStage(nil, 0, -150, 0), [2]float64{100, 0})
	m.HoldFrame()
	// target -20: three passes, as a step does.
	if got := m.CameraY(); !near(got, -7.7175) {
		t.Fatalf("camera y after a held frame = %v, want -7.7175", got)
	}
}

// The engine moves the camera once for each frame of a slowed tick as it plays the tick; each frame
// shows its own place, and the next tick starts from the last one, shown or not.
func TestMatch_EachFrameOfASlowedTickShowsItsOwnCamera(t *testing.T) {
	m := heightMatch(verticalStage(nil, 0, -150, 0), [2]float64{100, 0})
	var targets [match.MaxPlayers]engine.CameraTarget
	targets[0] = engine.CameraTarget{Present: true, InterPos: match.Position{Y: 100}, MoveCamera: [2]bool{true, true}}
	var places []float64
	for range 3 {
		m.followTargets(targets)
		places = append(places, m.CameraY())
	}
	if places[0] == places[1] || places[1] == places[2] {
		t.Fatalf("the camera did not move on every frame: %v", places)
	}
	m.nextCameraFrame()
	for i, want := range places {
		if got := m.CameraY(); got != want {
			t.Errorf("frame %d: camera y %v, want %v", i+1, got, want)
		}
		if i < len(places)-1 {
			m.HoldFrame()
		}
	}
}

// subwayStage carries the [Camera] and [StageInfo] values of Dengeki_Subway.def
// (quick-versus collection, localcoord 320x240): it zooms out to 0.8 and
// follows the height by tensionlow 20 and tensionhigh 90.
func subwayStage() *stage.Stage {
	low, follow := 20, 0.9
	return &stage.Stage{
		BGdef: stage.BGdef{
			LocalCoordWidth: 320, LocalCoordHeight: 240, ResolvedZOffset: 200,
			Tension: 60, VerticalFollow: &follow, FloorTension: 90,
			TensionLow: &low, TensionHigh: 90, ZoomOut: 0.8, ZoomIn: 1,
		},
		CameraBounds: stage.CameraBounds{Left: -600, Right: 600, High: -550, Low: -24},
	}
}

// Recorded in Ikemen GO (kfm against kfm on Dengeki_Subway, cameraPosY and
// cameraZoom): the first tick puts the camera at -90, the ground's row still
// being 0 as zoffset is not set until that tick's Update ends, and the second
// tick, with the ground at 200, at the lower bound -24.
func TestStageCamera_TensionLowFollowsFromTheFirstTickWithTheGroundNotSetYet(t *testing.T) {
	cam := NewStageCamera(subwayStage(), 60, 1, 320)
	targets := CameraTargets{Leftest: -70, Rightest: 70, Highest: 0, Lowest: 0, HasX: true, HasY: true}

	first := cam.Step(cam.Start(CameraState{}), targets, true)
	if first.Y != -90 || first.Scale != 1 {
		t.Fatalf("first tick: y %v scale %v, Ikemen GO -90 and 1", first.Y, first.Scale)
	}
	second := cam.Step(first, targets, false)
	if second.Y != -24 || second.Scale != 1 {
		t.Fatalf("second tick: y %v scale %v, Ikemen GO -24 and 1", second.Y, second.Scale)
	}
}

// Recorded tick 244, the first one where a fighter (x -100.8) crosses the
// tension zone (60 from the edge at -160): the edges follow the fighters'
// speed of 2.2 at least, so the view widens to the target 2 * (100.8 + 60) =
// 321.6, a zoom of 320 / 321.6, Ikemen GO's cameraZoom 0.99503.
func TestStageCamera_ZoomsOutAsFastAsTheFightersLeaveTheTensionZone(t *testing.T) {
	cam := NewStageCamera(subwayStage(), 60, 1, 320)
	s := CameraState{Scale: 1, Y: -24, Free: 110, Ground: cam.zoff}
	targets := CameraTargets{Leftest: -100.8, Rightest: 100.8, LeftVel: -2.2, RightVel: 2.2, HasX: true}

	got := cam.Step(s, targets, false)

	if math.Abs(float64(got.Scale)-320/321.6) > 1e-6 {
		t.Fatalf("scale %v, want %v", got.Scale, 320/321.6)
	}
	if got.X != 0 {
		t.Fatalf("x %v, want 0", got.X)
	}
}

// Recorded from tick 263: the fighters stand 185 from the middle, the screen
// edges, and the camera is held at 0.8, its height at the lower bound -24
// times the zoom.
func TestStageCamera_StaysAtZoomOutWithTheFightersAtTheScreenEdges(t *testing.T) {
	cam := NewStageCamera(subwayStage(), 60, 1, 320)
	s := CameraState{Scale: 0.8, Y: -19.2, Free: 160, Ground: cam.zoff}
	targets := CameraTargets{Leftest: -185, Rightest: 185, HasX: true, HasY: true}

	got := cam.Step(s, targets, false)

	if got.Scale != 0.8 || got.X != 0 || !near32(got.Y, -19.2) {
		t.Fatalf("x %v y %v scale %v, want 0, -19.2 and 0.8", got.X, got.Y, got.Scale)
	}
	if edges := cam.Screen(got); !near(edges[0], -185) || !near(edges[1], 185) {
		t.Fatalf("screen edges %v, want [-185 185]: 400 wide at 0.8 less the 15 margins", edges)
	}
}

func TestStageCamera_AStageWithoutZoomStaysAtExactlyScaleOne(t *testing.T) {
	cam := NewStageCamera(verticalStage(nil, 0, -150, 0), 50, 1, 320)
	// Two fighters 289 apart: the view's target is 390 wide, narrowed back to 320.
	s := followY(cam, CameraState{}, 0, true, true)
	got := cam.Step(s, CameraTargets{Leftest: -145.3, Rightest: 143.7, HasX: true}, false)
	if got.Scale != 1 {
		t.Fatalf("scale = %v, want exactly 1", got.Scale)
	}
}

// Otherworldly Forest writes zoomin 0.8 and zoomout 0.4: the camera never
// zooms in beyond 0.8.
func TestStageCamera_ZoomInStopsAtZoomIn(t *testing.T) {
	st := verticalStage(nil, 0, -150, 0)
	st.BGdef.ZoomIn, st.BGdef.ZoomOut = 0.8, 0.4
	cam := NewStageCamera(st, 50, 1, 320)
	got := cam.Step(CameraState{Scale: 1}, CameraTargets{Leftest: -10, Rightest: 10, HasX: true}, true)
	if !near32(got.Scale, 0.8) {
		t.Fatalf("scale = %v, want 0.8", got.Scale)
	}
}

func TestZoomPoint_ScalesAboutThePivotAndLeavesNoZoomExact(t *testing.T) {
	if got := ZoomPoint(100, 160, 0.5); got != 130 {
		t.Fatalf("100 scaled by 0.5 about 160 = %v, want 130", got)
	}
	if got := ZoomPoint(0.1, 0.3, 1); got != 0.1 {
		t.Fatalf("a zoom of 1 moved the point to %v", got)
	}
}

// Ikemen GO's camera leaves a stage that does not zoom at 0.9999995 after a walk: drawn, that is no zoom, but
// 0.99 is one.
func TestUnzoomed_IsAScaleOfOneButForTheCamerasRounding(t *testing.T) {
	drifted := float64(float32(0.9999995231628418))
	if !Unzoomed(1) || !Unzoomed(drifted) || Unzoomed(0.99) || Unzoomed(1.01) {
		t.Errorf("unzoomed: 1 %v, %v %v, 0.99 %v, 1.01 %v, want true, true, false, false", Unzoomed(1), drifted, Unzoomed(drifted), Unzoomed(0.99), Unzoomed(1.01))
	}
	if got := ZoomPoint(100, 160, drifted); got != 100 {
		t.Errorf("100 scaled by %v about 160 = %v, want it left at 100", drifted, got)
	}
}

// ViewCamY is the height the picture is placed with before the zoom scales it
// about the ground line: Ikemen GO's Pos[1] over the scale (camera.go:291, system.go:932).
func TestViewCamY_IsTheCameraHeightBeforeTheZoom(t *testing.T) {
	m := &Match{cam: StageCamera{baseScale: 1}, camState: CameraState{Y: -16, Scale: 0.8}}
	if got := ViewCamY(m); !near(got, -20) {
		t.Fatalf("view camera height = %v, want -20", got)
	}
}

// system.go:2871-2876: the screen edges the fighters meet are the view at the
// camera's zoom, less the stage's margins.
func TestMatch_ScreenFollowsTheCameraZoom(t *testing.T) {
	m := &Match{cam: NewStageCamera(subwayStage(), 60, 1, 320)}
	m.camState = CameraState{X: 30, Scale: 0.8}
	if got := m.Screen(); !near(got[0], 30-200+15) || !near(got[1], 30+200-15) {
		t.Fatalf("screen = %v, want [-155 215]", got)
	}
	m.camState.Scale = 1
	if got := m.Screen(); !near(got[0], 30-160+15) || !near(got[1], 30+160-15) {
		t.Fatalf("screen at zoom 1 = %v, want [-115 175]", got)
	}
}

// camera.go:690-699: a yscrollspeed under 1 moves the camera's height that
// share of the way from its last (scaled) height to the new one: with
// verticalfollow .2 the camera would go to -7.7175 in a step (3 passes toward
// -20), half of it is -3.85875.
func TestStageCamera_YScrollSpeedDampsTheHeightsMove(t *testing.T) {
	st := verticalStage(nil, 0, -150, 0)
	half := 0.5
	st.BGdef.YScrollSpeed = &half
	cam := NewStageCamera(st, 50, 1, 320)

	got := followY(cam, CameraState{}, -100, true, false)

	if !near32(got.Y, -3.85875) {
		t.Fatalf("y = %v, want -3.85875", got.Y)
	}
}

// camera.go:356-358: lowestcap raises the lowest fighter's height to what the
// stage's boundhigh allows, so that fighters flung far above it do not zoom
// the camera in past it: boundhigh -550, ground 200, tensionlow 20 (as written,
// not scaled), zoomout .5 give -550 - (240 - 200 - 20) / .5 = -590, and the
// zoom 240 / ((-590 + 20) - (-700 - 90)) = 240 / 220 instead of the zoomin 1.5.
func TestStageCamera_LowestCapKeepsTheZoomFromGoingInOnFightersFarAbove(t *testing.T) {
	zoomIn := func(capped bool) float64 {
		st := subwayStage()
		st.BGdef.ZoomOut, st.BGdef.ZoomIn, st.BGdef.LowestCap = 0.5, 1.5, capped
		cam := NewStageCamera(st, 60, 1, 320)
		s := CameraState{Scale: 1, Ground: cam.zoff}
		targets := CameraTargets{Leftest: -10, Rightest: 10, Highest: -700, Lowest: -700, HasX: true, HasY: true}
		return float64(cam.Step(s, targets, true).Scale)
	}

	if got := zoomIn(true); !near(got, 240.0/220) {
		t.Fatalf("capped zoom %v, want %v", got, 240.0/220)
	}
	if got := zoomIn(false); !near(got, 1.5) {
		t.Fatalf("uncapped zoom %v, want the zoomin 1.5", got)
	}
}

// The camera steps every tick, and again on every held frame of the KO slow
// motion: it allocates nothing, in any of the two ways of following the height.
func TestStageCamera_StepAllocatesNothing(t *testing.T) {
	targets := CameraTargets{Leftest: -120, Rightest: 120, LeftVel: -2, RightVel: 2, Highest: -40, Lowest: 0, HasX: true, HasY: true}
	for name, st := range map[string]*stage.Stage{"by verticalfollow": trainingStage(), "by tension": subwayStage()} {
		t.Run(name, func(t *testing.T) {
			cam := NewStageCamera(st, 60, 1, 320)
			s := cam.Start(CameraState{})
			if n := testing.AllocsPerRun(100, func() { s = cam.Step(s, targets, false) }); n != 0 {
				t.Fatalf("%v allocations per step, want 0", n)
			}
		})
	}
}

// system.go:2957-2960: on a stage that does not zoom, Ikemen GO rounds the
// camera's x up to a quarter after each action, ceil(x * 4 - 0.5) / 4. A snap
// to fighters at 200 and 211.3 puts the view's right edge at 211.3 + 50 and
// the middle at 101.3, which becomes 101.25; a stage that zooms keeps it.
func TestMatch_ACameraWithoutZoomRoundsItsXToAQuarter(t *testing.T) {
	for _, c := range []struct {
		name string
		zoom float64
		want float64
	}{
		{"a stage that does not zoom", 1, 101.25},
		{"a stage that zooms", 0.9, 101.3},
	} {
		t.Run(c.name, func(t *testing.T) {
			st := verticalStage(nil, 0, -150, 0)
			st.CameraBounds.Left, st.CameraBounds.Right = -500, 500
			st.BGdef.ZoomOut = c.zoom
			m := heightMatch(st, [2]float64{0, 0})
			setX(m, 0, 200)
			setX(m, 1, 211.3)
			m.camSnap = true

			m.followCamera()

			if got := m.CameraX(); math.Abs(got-c.want) > 5e-5 {
				t.Fatalf("x = %v, want %v", got, c.want)
			}
		})
	}
}

// With the camera 20 up the ground row of the view is 240 (220 + 20), and at
// zoom 0.5 about the ground line 220 the feet stand on 220 + 0.5 * 20 = 230:
// the row a stage with no art splits its sky and floor at.
func TestFeetRow_IsTheCameraMovedGroundZoomedAboutTheGroundLine(t *testing.T) {
	if got := FeetRow(220, -20, 0.5); got != 230 {
		t.Fatalf("feet row = %v, want 230", got)
	}
	if got := FeetRow(220, -20, 1); got != 240 {
		t.Fatalf("feet row without zoom = %v, want 240", got)
	}
}

// zoomingStage is a 320x240 stage that starts zoomed out to 0.9 and zooms
// between 0.8 and 1, tension 50, wide bounds.
func zoomingStage() *stage.Stage {
	start := 0.9
	return &stage.Stage{
		BGdef:        stage.BGdef{LocalCoordWidth: 320, LocalCoordHeight: 240, StartZoom: &start, ZoomOut: 0.8, ZoomIn: 1},
		CameraBounds: stage.CameraBounds{Left: -600, Right: 600, High: -150},
	}
}

var bothAt70 = CameraTargets{Leftest: -70, Rightest: 70, HasX: true}

// camera.go:200, 405-440: a round starts at the stage's startzoom, and the
// zoom in goes from it: 0.9 on a view 355.6 wide whose edges (+-177.8) move
// toward +-160 by 5% twice over and 0.1 a pass: 177.78 -> 174.957, a scale of
// 320 / 349.914 (hand-run, three passes).
func TestStageCamera_StartsAtItsStartZoomAndZoomsInFromIt(t *testing.T) {
	cam := NewStageCamera(zoomingStage(), 50, 1, 320)
	s := cam.Start(CameraState{})
	if s.Scale != 0.9 {
		t.Fatalf("start scale %v, want 0.9", s.Scale)
	}

	got := cam.Step(s, bothAt70, false)

	if math.Abs(float64(got.Scale)-0.9145105677570563) > 1e-6 || got.X != 0 {
		t.Fatalf("scale %v x %v, want 0.91451 and 0", got.Scale, got.X)
	}
}

// camera.go:626-701: a zoominspeed of 0.5 holds the zoom half way between the
// old scale 0.9 and the new 0.91451: 0.90725, the edges widening to match.
func TestStageCamera_ZoomInSpeedGoesHalfWayToTheNewScale(t *testing.T) {
	st := zoomingStage()
	half := 0.5
	st.BGdef.ZoomInSpeed = &half
	cam := NewStageCamera(st, 50, 1, 320)

	got := cam.Step(cam.Start(CameraState{}), bothAt70, false)

	if math.Abs(float64(got.Scale)-0.9072552838785283) > 1e-6 {
		t.Fatalf("scale %v, want 0.90726", got.Scale)
	}
}

// camera.go:442-452: the zoom in waits zoomindelay ticks, one less each tick.
func TestStageCamera_ZoomInWaitsForItsDelay(t *testing.T) {
	st := zoomingStage()
	delay := 3.0
	st.BGdef.ZoomInDelay = &delay
	cam := NewStageCamera(st, 50, 1, 320)
	s := cam.Start(CameraState{})
	if s.ZoomWait != 3 {
		t.Fatalf("wait at the start %v, want 3", s.ZoomWait)
	}

	got := cam.Step(s, bothAt70, false)

	if got.Scale != 0.9 || got.ZoomWait != 2 {
		t.Fatalf("scale %v wait %v, want 0.9 and 2", got.Scale, got.ZoomWait)
	}
}

// camera.go:552-583: tensionvel 2 doubles the edges' easing: the same three
// passes with 10% and 0.2 give 172.418 from 177.78.
func TestStageCamera_TensionVelScalesTheEdgesEasing(t *testing.T) {
	st := zoomingStage()
	two := 2.0
	st.BGdef.TensionVel = &two
	cam := NewStageCamera(st, 50, 1, 320)

	got := cam.Step(cam.Start(CameraState{}), bothAt70, false)

	if math.Abs(float64(got.Scale)-320/(2*172.418)) > 1e-6 {
		t.Fatalf("scale %v, want %v", got.Scale, 320/(2*172.418))
	}
}

// camera.go:705-712: with a boundhighzoomdelta of 1 the top bound follows the
// zoom: -100 - (200 / 0.5) + 200 / 0.8 ... the bound at scale 0.8 is -250, so a
// height of -400 stops there and is scaled: -200.
func TestStageCamera_BoundHighZoomDeltaMovesTheTopBoundWithTheZoom(t *testing.T) {
	st := verticalStage(nil, 0, -100, 0)
	one := 1.0
	st.BGdef.BoundHighZoomDelta = &one
	st.BGdef.ZoomOut = 0.5
	cam := NewStageCamera(st, 50, 1, 320)

	if got := cam.boundY(-400, 0.8, 200); !near32(got, -200) {
		t.Fatalf("bounded height %v, want -200", got)
	}
}

// camera.go:468: verticalfollow grows with the zoom by verticalfollowzoomdelta:
// 0.2 + (0.8 - 0.5) * 0.5 = 0.35, so highest -100 gives -35, scaled by 0.8.
func TestStageCamera_VerticalFollowZoomDeltaAddsToTheFollow(t *testing.T) {
	st := verticalStage(nil, 0, -150, 0)
	st.BGdef.ZoomOut, st.BGdef.ZoomIn = 0.5, 0.8
	st.BGdef.VerticalFollowZoomDelta = 0.5
	cam := NewStageCamera(st, 50, 1, 320)

	got := cam.Step(CameraState{Scale: 1}, CameraTargets{Leftest: -10, Rightest: 10, Highest: -100, Lowest: -100, HasX: true, HasY: true}, true)

	if !near32(got.Y, -28) {
		t.Fatalf("y = %v, want -28", got.Y)
	}
}

// camera.go:378-382: autocenter aims the view at the middle of the fighters:
// 100 and 150 give a centre of 125; without it the right edge 160 is within the
// tension 50 of 150 and moves to 200, the view -120 to 200, centred at 40.
func TestStageCamera_AutoCenterAimsAtTheMiddleOfTheFighters(t *testing.T) {
	for name, c := range map[string]struct {
		auto bool
		want float64
	}{"with autocenter": {true, 125}, "without it": {false, 40}} {
		t.Run(name, func(t *testing.T) {
			st := verticalStage(nil, 0, -150, 0)
			st.CameraBounds.Left, st.CameraBounds.Right = -500, 500
			st.BGdef.AutoCenter = c.auto
			cam := NewStageCamera(st, 50, 1, 320)

			got := cam.Step(CameraState{Scale: 1}, CameraTargets{Leftest: 100, Rightest: 150, HasX: true}, true)

			if !near32(got.X, c.want) {
				t.Fatalf("x = %v, want %v", got.X, c.want)
			}
		})
	}
}

// char.go:12864-12865: the camera follows the interpolated position the engine
// keeps for each fighter (a pushed fighter's is its old one), not where it
// stands: a fighter at 100 up that the camera still sees at 30 gives -30, so
// verticalfollow .2 aims at -6 (three passes: -0.9, -1.665, -2.31525).
func TestMatch_CameraFollowsTheEnginesInterpolatedPosition(t *testing.T) {
	m := heightMatch(verticalStage(nil, 0, -150, 0), [2]float64{100, 100})
	setY(m, 0, 100)
	m.runtime(0).Context.InterPos.Y = 30
	m.runtime(1).Context.InterPos.Y = 30

	m.followCamera()

	if got := m.CameraY(); !near(got, -2.31525) {
		t.Fatalf("camera y = %v, want -2.31525 (following height 30, not 100)", got)
	}
}

// bytecode.go:2539, camera.go:336-338: the engine's camera is the match's position
// and zoom, the screen row of the ground (the stage's alignment alone, 60 on a
// 1280x720 stage, until the first step has set zoff, then with its zoffset 600 *
// 0.25 = 150) and aspectcorrection, -60.
func TestMatch_TheEngineSeesTheCameraWithItsGroundAndAspectCorrection(t *testing.T) {
	st := trainingStage()
	st.BGdef.ZOffset, st.BGdef.ResolvedZOffset = 600, 600
	m := &Match{cam: NewStageCamera(st, 400, 0.25, 320)}
	m.camState = CameraState{X: 30, Y: -8, Scale: 0.8}

	before := m.EngineCamera()
	m.camState.Ground = m.cam.zoff
	after := m.EngineCamera()

	if before.GroundLevel != 60 || after.GroundLevel != 210 {
		t.Errorf("ground level %v then %v, want 60 then 210", before.GroundLevel, after.GroundLevel)
	}
	if after.Pos != [2]float64{30, -8} || after.Zoom != float64(float32(0.8)) || after.YCorrection != -60 {
		t.Errorf("camera %+v, want pos 30,-8 zoom 0.8 (as a float32, Ikemen GO's) correction -60", after)
	}
}

// Ikemen GO v1.0.0, camera.go:112-123: with a zoomout of .8 and no autozoom the bounds are
// 40 farther (.2 x 100 x .8, over .8 twice, times 1.6), then half a view farther; startx moves both.
func TestStageCamera_ViewLimitsAreTheBoundsHalfAViewFarther(t *testing.T) {
	cases := map[string]struct {
		change func(*stage.Stage)
		want   [2]float64
	}{
		"no zoom":              {func(*stage.Stage) {}, [2]float64{-260, 280}},
		"startx":               {func(st *stage.Stage) { st.BGdef.CameraStartX = 20 }, [2]float64{-280, 260}},
		"zoomout":              {func(st *stage.Stage) { st.BGdef.ZoomOut = 0.8 }, [2]float64{-300, 320}},
		"zoomout, autozoom on": {func(st *stage.Stage) { st.BGdef.ZoomOut, st.BGdef.AutoZoom = 0.8, true }, [2]float64{-260, 280}},
	}
	for name, c := range cases {
		st := verticalStage(nil, 0, -150, 0)
		st.CameraBounds.Left, st.CameraBounds.Right = -100, 120
		c.change(st)
		got := NewStageCamera(st, 50, 1, 320).viewLimits
		if !near32(got[0], c.want[0]) || !near32(got[1], c.want[1]) {
			t.Errorf("%s: limits %v, want %v", name, got, c.want)
		}
	}
}

// The camera follows a helper that a ScreenBound puts on it (Ikemen GO v1.0.0,
// char.go:12256-12310), here one far to the right of both fighters and above them.
func TestMatch_TheCameraFollowsAHelperThatAsksForIt(t *testing.T) {
	m := &Match{}
	setX(m, 0, 10)
	setX(m, 1, 60)
	for slot := range 2 {
		m.runtimes[slot].Context.MoveCamera = [2]bool{true, true}
	}
	helpers := make([]engine.Helper, 2)
	helpers[0].Context.InterPos = match.Position{X: 200, Y: 90}
	helpers[0].Context.MoveCamera = [2]bool{true, true}
	helpers[1].Context.InterPos = match.Position{X: 400, Y: 300}
	m.runtimes[0].Helpers = helpers

	got := m.cameraTargets()

	if got.Leftest != 10 || got.Rightest != 200 || got.Highest != -90 {
		t.Errorf("targets = %+v, want leftest 10, rightest 200 and highest -90", got)
	}
}

// Ikemen GO's zoom of a stage that does not zoom slides to 0.9999995 (1 - 2^-21) as its camera walks, and the
// edges follow in float32: from the recorded camera of probe-match-throws at tick 840 (x -81.5, zoom
// 0.9999995231628418), the left edge is -81.5 less 160 / zoom (160.00007629394531) plus the margin 15, the right
// edge that left edge less the margin plus 320 / zoom (320.00015258789062). A float64 count lands 3.6e-11 off.
func TestStageCamera_ScreenCountsTheEdgesInFloat32(t *testing.T) {
	cam := NewStageCamera(&stage.Stage{}, 50, 1, 320)
	s := CameraState{X: -81.5, Scale: float32(0.9999995231628418)}

	got := cam.Screen(s)

	if want := [2]float64{-226.5000762939453125, 63.5000762939453125}; got != want {
		t.Errorf("edges %v, want %v", got, want)
	}
}

// The edges of the view the camera keeps to count as the fighters' own within 0.0001 (system.go:2821-2826,
// 2912-2917): a fighter stopped by the screen stands on the stage's edge, not a hair from it.
func TestStageCamera_ScreenTakesTheStagesEdgeWithin0_0001(t *testing.T) {
	cam := NewStageCamera(&stage.Stage{}, 50, 1, 320)
	for _, c := range []struct {
		name string
		x    float32
		edge int
		want float64
	}{
		{"a left edge 0.00005 from the stage's", -14.99995, 0, -160},
		{"a right edge 0.00005 from the stage's", 14.99995, 1, 160},
		{"a left edge 0.0002 from the stage's", -14.9998, 0, -159.9998},
	} {
		t.Run(c.name, func(t *testing.T) {
			got := cam.Screen(CameraState{X: c.x, Scale: 1})

			if !near32(float32(got[c.edge]), c.want) || (c.want == -160 || c.want == 160) != (got[c.edge] == c.want) {
				t.Errorf("edges %v, want edge %d at %v, exactly only when the stage's", got, c.edge, c.want)
			}
		})
	}
}

// Ikemen GO keeps its camera's scale with the stage's base scale (topscale) in it (Camera.Update, camera.go:246),
// and takes it out at each tick (system.go:2799): a stage in depth steps as the flat one from the same zoom, and
// what it keeps is that scale times the base.
func TestStageCamera_AStageInDepthStepsAsTheFlatOneWithItsBaseScaleInTheScale(t *testing.T) {
	flat := NewStageCamera(zoomingStage(), 50, 1, 320)
	depth := zoomingStage()
	depth.Scaling.TopScale = 0.8
	deep := NewStageCamera(depth, 50, 1, 320)
	from := flat.Start(CameraState{})
	fromDeep := deep.Start(CameraState{})
	fromDeep.Scale = 0.8 * from.Scale

	want := flat.Step(from, bothAt70, false)
	got := deep.Step(fromDeep, bothAt70, false)

	if !near32(got.Scale, float64(0.8*want.Scale)) || got.X != want.X {
		t.Errorf("scale %v x %v, want %v (0.8 times the flat %v) and %v", got.Scale, got.X, 0.8*want.Scale, want.Scale, want.X)
	}
}

// Camera.Init gives the camera its startzoom without the base scale (camera.go:184, 195): the first tick's
// edges and zoom are those of the startzoom alone, the first step takes the base out of it, and the next tick
// has it (system.go:2799, camera.go:246).
func TestStageCamera_TheFirstTickOfAStageInDepthHasTheStartZoomAlone(t *testing.T) {
	st := layersStage(t, layersHead+"[Scaling]\ntopz = 0\nbotz = 50\ntopscale = .8\nbotscale = .8\n")
	cam := NewStageCamera(st, 50, 1, 320)
	start := cam.Start(CameraState{})

	first := cam.Screen(start)
	next := cam.Step(start, CameraTargets{Leftest: -10, Rightest: 10, HasX: true}, true)

	if start.Scale != 1 || first != [2]float64{float64(-160 + cam.screenLeft), float64(160 - cam.screenRight)} {
		t.Errorf("tick 1: scale %v edges %v, want 1 and 160 each way less the margins", start.Scale, first)
	}
	if next.Scale != 0.8 {
		t.Errorf("tick 2: scale %v, want the base scale 0.8 times the zoom 1", next.Scale)
	}
}

// camera.go:286-288: a frozen camera skips only its action; the x still loses its precision to a quarter and
// Update sets the ground and the scale (system.go:2901-2905).
func TestMatch_AFrozenCameraStillRoundsItsXAndTakesItsGround(t *testing.T) {
	m := heightMatch(verticalStage(nil, 0, -150, 0), [2]float64{0, 0})
	m.cam.zoff = 200
	m.camState.X = 33.3
	m.camSnap = true
	m.runtimes[1].Context.Asserted.Set("camerafreeze", true)

	m.followCamera()

	if m.camState.X != 33.25 || m.camState.Ground != 200 || !m.camSnap {
		t.Errorf("x %v ground %v snap %v, want 33.25, 200 and the snap pending", m.camState.X, m.camState.Ground, m.camSnap)
	}
}

// The camera counts the stage's alignment in float32 (aspectCorrection) and the drawing in float64
// (StageGroundShift): one cannot change without the other.
func TestAspectCorrection_IsTheStageGroundShiftNegated(t *testing.T) {
	for _, overdraw := range []int{0, 10, 60} {
		st := trainingStage()
		st.BGdef.OverdrawLow = overdraw
		got := float64(aspectCorrection(st, 0.25, cameraViewHeight))
		if want := -StageGroundShift(st, 0.25, cameraViewHeight); math.Abs(got-want) > 1e-4 {
			t.Errorf("overdrawlow %d: aspect %v, want %v", overdraw, got, want)
		}
	}
}

// probe-stage-changes, tick 1531: a topscale written during a tick leaves the action the zoom of the tick's start, taken out
// with the base scale of then (system.go:2799), and the new base scale goes in at its end (camera.go:246): 0.87
// over 1, times 0.9, and not the product of a division by the new base.
func TestStageCamera_TheBaseScaleOfTheTicksStartDividesAndTheNewOneMultiplies(t *testing.T) {
	cam := StageCamera{baseScale: 0.9, zoomIn: 1, zoomOut: 1}

	got := cam.Hold(CameraState{Scale: 0.87, Base: 1})

	if want := float32(0.9) * float32(0.87); got.Scale != want || got.Base != 0.9 {
		t.Errorf("scale %v base %v, want %v and 0.9", got.Scale, got.Base, want)
	}
	if start := cam.Start(CameraState{}); start.Base != 0.9 {
		t.Errorf("start base %v, want the base scale 0.9 the first step divides the startzoom by", start.Base)
	}
}
