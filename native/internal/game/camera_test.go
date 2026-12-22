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

func near(a, b float64) bool { return math.Abs(a-b) < 1e-6 }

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
	if c.Start() != 0 {
		t.Fatalf("start = %v", c.Start())
	}
	// p1startx/p2startx -280/280 stage units = -70/70 game px.
	if x := c.Follow(0, -70, 70, true); !near(x, 0) {
		t.Fatalf("x = %v, want 0", x)
	}
}

func TestStageCamera_SnapKeepsTheLeadingFighterATensionFromTheEdge(t *testing.T) {
	c := NewStageCamera(trainingStage(), trainingTension, 0.25, 320)
	// tension 400*0.25 = 100: rightest 240 pulls the right edge to 340.
	if x := c.Follow(0, 100, 240, true); !near(x, 170) {
		t.Fatalf("x = %v, want 170", x)
	}
}

func TestStageCamera_SmoothedStepEasesTowardTheTarget(t *testing.T) {
	c := NewStageCamera(trainingStage(), trainingTension, 0.25, 320)
	// Three easing passes of camera.go's tension smoothing, by hand.
	if x := c.Follow(0, 100, 240, false); !near(x, (-136.89475+185.95775)/2) {
		t.Fatalf("x = %v, want 24.5315", x)
	}
}

func TestStageCamera_StopsAtTheStageBound(t *testing.T) {
	c := NewStageCamera(trainingStage(), trainingTension, 0.25, 320)
	// boundright 1420*0.25 = 355, widened by halfWidth/zoomout - halfWidth = 160.
	if x := c.Follow(0, 600, 700, true); !near(x, 515) {
		t.Fatalf("x = %v, want 515", x)
	}
	if x := c.Follow(0, -700, -600, true); !near(x, -515) {
		t.Fatalf("x = %v, want -515", x)
	}
}

func TestCameraTension_UsesTheStagesAndFallsBackToIkemenGOsDefault(t *testing.T) {
	if got := CameraTension(trainingStage()); got != DefaultCameraTension {
		t.Fatalf("tension without [Camera] = %d, want %d", got, DefaultCameraTension)
	}
	st := trainingStage()
	st.BGdef.Tension = trainingTension
	if got := CameraTension(st); got != trainingTension {
		t.Fatalf("tension = %d, want %d", got, trainingTension)
	}
}

func TestStageCamera_StartsAtTheStagesStartX(t *testing.T) {
	st := trainingStage()
	st.BGdef.CameraStartX = 200 // stage units, 50 game px
	c := NewStageCamera(st, trainingTension, 0.25, 320)
	if c.Start() != 50 {
		t.Fatalf("start = %v, want 50", c.Start())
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
		name                string
		st                  *stage.Stage
		highest, wantHeight float64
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
			got := cam.FollowY(CameraY{}, c.highest, true, true)
			if !near(got.Y, c.wantHeight) {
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
	cam := NewStageCamera(st, 50, 0.25, 320)
	// highest -80: (-80 + 40*0.25) * .5 = -35, bounded at -100*0.25 = -25.
	if got := cam.FollowY(CameraY{}, -80, true, true); !near(got.Y, -25) {
		t.Fatalf("y = %v, want -25", got.Y)
	}
	// highest -40: (-40 + 10) * .5 = -15, inside the bounds.
	if got := cam.FollowY(CameraY{}, -40, true, true); !near(got.Y, -15) {
		t.Fatalf("y = %v, want -15", got.Y)
	}
}

// camera.go:489-503: three passes a tick, the free value at .85/.15 of the
// target, the camera within 5.5 of it, else half a unit and verticalfollow/10.
func TestStageCamera_EasesTowardTheTargetInThreePasses(t *testing.T) {
	near5 := NewStageCamera(verticalStage(nil, 0, -150, 0), 50, 1, 320)
	// target -20: free -3, -5.55, -7.7175, the camera on it each pass.
	got := near5.FollowY(CameraY{}, -100, true, false)
	if !near(got.Y, -7.7175) || !near(got.Free, -7.7175) {
		t.Fatalf("near the target: y %v free %v, want -7.7175", got.Y, got.Free)
	}
	far := NewStageCamera(verticalStage(follow(.95), 0, -500, 0), 50, 1, 320)
	// target -380: the free value -57, -105.45, -146.6325 pulls the camera in
	// steps of 0.5 + (gap * .95 / 10): -5.8675, -15.7803, -28.66379...
	got = far.FollowY(CameraY{}, -400, true, false)
	if !near(got.Y, -28.6637929375) || !near(got.Free, -146.6325) {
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
	got := cam.FollowY(CameraY{Y: -19.3, Free: -19.3, Highest: -100}, 0, false, false)
	if !near(got.Free, -20+0.7*0.614125) {
		t.Fatalf("free = %v, want -19.5702125 (not yet within a pixel)", got.Free)
	}
	// From 0.45 away the second pass leaves 0.325, which is within a pixel.
	got = cam.FollowY(CameraY{Y: -19.55, Free: -19.55, Highest: -100}, 0, false, false)
	if got.Free != -20 {
		t.Fatalf("free = %v, want it landed on -20", got.Free)
	}
}

// camera.go:241-246: with no fighter followed the camera keeps the highest of
// the last tick.
func TestStageCamera_KeepsTheLastHighestWhenNoFighterIsFollowed(t *testing.T) {
	cam := NewStageCamera(verticalStage(nil, 0, -150, 0), 50, 1, 320)
	got := cam.FollowY(CameraY{Highest: -100}, 0, false, true)
	if !near(got.Y, -20) || got.Highest != -100 {
		t.Fatalf("y %v highest %v, want -20 and -100", got.Y, got.Highest)
	}
	got = cam.FollowY(got, -50, true, true)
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
	for i, h := range heights {
		m.State.Fighters[i].Position.Y = h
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
	m.State.Fighters[0].Position.Y = 200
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
	m.camY = CameraY{Y: -20, Free: -20, Highest: -100}
	m.startRound()
	if got := m.CameraY(); got != 0 {
		t.Fatalf("camera y after a round start = %v, want 0 (the fighters on the ground)", got)
	}
}

// char.go:1996-2003, 2468 and anim.go:1580-1587: an explod placed by the
// screen's edge (postype left, right, front or back) is in screen space, which
// the camera's height does not move; p1, p2 and none are in the stage's.
func TestExplodOnScreen_OnlyTheScreenEdgePosTypesAreFixedToTheScreen(t *testing.T) {
	for posType, want := range map[string]bool{"left": true, "right": true, "front": true, "back": true, "p1": false, "p2": false, "": false} {
		if got := ExplodOnScreen(posType); got != want {
			t.Errorf("postype %q: on the screen = %v, want %v", posType, got, want)
		}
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

// An explod in screen space keeps the ground it was placed over, any other
// follows the camera's height (char.go:1996-2003, anim.go:1580-1587).
func TestExplodGround_ScreenSpaceKeepsTheGroundTheOthersFollowTheCamera(t *testing.T) {
	for posType, want := range map[string]float64{"left": 220, "right": 220, "front": 220, "back": 220, "p1": 240, "p2": 240, "": 240} {
		if got := ExplodGround(posType, 220, -20); got != want {
			t.Errorf("postype %q over ground 220, camera -20: %v, want %v", posType, got, want)
		}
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

// camera.go:477, 483: a negative verticalfollow is Ikemen GO's zoom to the
// fighters' height, which this game reads as 0: the camera does not rise.
func TestStageCamera_ANegativeVerticalFollowHoldsTheCamera(t *testing.T) {
	cam := NewStageCamera(verticalStage(follow(-1), 0, -150, 0), 50, 1, 320)
	if got := cam.FollowY(CameraY{}, -100, true, true); got.Y != 0 {
		t.Fatalf("y = %v, want 0", got.Y)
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
	m.cam = NewStageCamera(st, 50, 1, 320)
	m.camX, m.camY = 33, CameraY{Y: -20, Free: -20, Highest: -100}

	m.startRound()

	if m.camY != (CameraY{Y: -40, Free: -40, Highest: -100}) || m.CameraX() != 0 {
		t.Fatalf("at the round start: camera x %v, y %+v, want 0 and {-40 -40 -100}", m.CameraX(), m.camY)
	}
	for slot := range match.MaxPlayers {
		m.fighterState(slot).Position.Y = 0
	}
	m.fighterState(0).Position.Y = 150
	m.followCamera()
	if m.camY != (CameraY{Y: -30, Free: -30, Highest: -150}) {
		t.Fatalf("first follow: %+v, want the snap {-30 -30 -150}", m.camY)
	}
	m.fighterState(0).Position.Y = 0
	m.followCamera()
	// highest 0: target 0, free -25.5, -21.675, -18.42375, the camera on it.
	if got := m.CameraY(); !near(got, -18.42375) {
		t.Fatalf("second follow: y %v, want it eased to -18.42375", got)
	}
}

// pause.go: Reset Positions in training starts the round again, camera included.
func TestTraining_ResetPositionsLeavesTheSnapToTheNextFollow(t *testing.T) {
	m := trainingMatch(t, true)
	m.cam = NewStageCamera(verticalStage(nil, 0, -150, 0), 50, 1, 320)
	m.camY = CameraY{Y: -20, Free: -20, Highest: -100}
	if err := m.ResetPositions(); err != nil {
		t.Fatal(err)
	}
	m.fighterState(0).Position.Y = 100
	m.followCamera()
	if m.camY != (CameraY{Y: -20, Free: -20, Highest: -100}) {
		t.Fatalf("camera after a reset and a first follow = %+v, want the snap {-20 -20 -100}", m.camY)
	}
}

// camera.go:346-348: the camera holds, and keeps its pending snap, while any
// fighter or helper asserts camerafreeze (sys.gsf).
func TestMatch_CameraHoldsWhileAFighterOrHelperAssertsCameraFreeze(t *testing.T) {
	m := heightMatch(verticalStage(nil, 0, -150, 0), [2]float64{100, 0})
	m.camSnap = true
	m.runtimes[1].Context.Asserted.Set("camerafreeze", true)
	m.followCamera()
	if m.camY != (CameraY{}) || !m.camSnap {
		t.Fatalf("a fighter asserting it: camera %+v snap %v, want it held with the snap pending", m.camY, m.camSnap)
	}
	m.runtimes[1].Context.Asserted.Set("camerafreeze", false)
	m.runtimes[0].Helpers = []engine.Helper{{}}
	m.runtimes[0].Helpers[0].Context.Asserted.Set("camerafreeze", true)
	m.followCamera()
	if m.camY != (CameraY{}) {
		t.Fatalf("a helper asserting it: camera %+v, want it held", m.camY)
	}
	m.runtimes[0].Helpers = nil
	m.followCamera()
	if m.camY != (CameraY{Y: -20, Free: -20, Highest: -100}) {
		t.Fatalf("after the flag: camera %+v, want the pending snap {-20 -20 -100}", m.camY)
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
