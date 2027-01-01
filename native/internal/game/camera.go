package game

import (
	"math"

	"github.com/openkakutou/stage"
)

// CameraTension is the stage's [Camera] tension in stage units, as the stage
// library gives it: Ikemen GO's default 50 when the key is absent, and a
// written 0 (or a negative value, which Ikemen GO reads as 0) is followed.
func CameraTension(st *stage.Stage) int {
	return max(0, st.BGdef.Tension)
}

// ElementScale is the scale element e is drawn at with the camera camY
// stage units down: its scalestart (an unset one, 0, draws at normal size, as
// stage.Parse's default of 1 does), its y grown by scaledelta with the
// camera's height and the element's delta (stage.go:671-672).
// shortcut: scaledelta x is not applied with the camera's x, nor yscaledelta
// (the stage library does not read it), and xscale only matters for parallax
// elements, which are not drawn as parallax yet (stage.go, commit 54d4148a).
func ElementScale(e stage.BGElement, camY float64) (x, y float64) {
	x, y = e.ScaleStartX, e.ScaleStartY
	if x == 0 {
		x = 1
	}
	if y == 0 {
		y = 1
	}
	return x, y + e.ScaleDeltaY*camY*e.DeltaY
}

// GroundLine is the view row of the fighters' ground: the stage's resolved
// zoffset scaled to the view under the stage's bottom alignment, or fallback
// for a stage that declares none.
func GroundLine(st *stage.Stage, scale, shift, fallback float64) float64 {
	if st.BGdef.ResolvedZOffset <= 0 {
		return fallback
	}
	return shift + scale*float64(st.BGdef.ResolvedZOffset)
}

// The virtual screen every screen and the match are laid out in (the native
// renderer's, scaled to its window), the width of the fighters' space the
// match's camera and positions are in, and the screen row of the floor of a
// stage that declares no zoffset.
const (
	ViewW         = 320
	ViewH         = 240
	FighterSpace  = 320
	DefaultGround = 220
)

// ViewCamX is the camera the match is drawn with, in view pixels.
func ViewCamX(m *Match) float64 { return m.DrawnCamera().X * ViewW / FighterSpace }

// ViewCamY is the height of the camera the match is drawn with, in view pixels, down positive, before
// the zoom scales it (Ikemen GO's Pos[1] divided by the scale, camera.go:291,
// system.go:932): the height the stage and the fighters are placed with when
// the zoom then scales their picture about the ground line.
func ViewCamY(m *Match) float64 {
	camera := m.DrawnCamera()
	return camera.Y / camera.Scale * ViewW / FighterSpace
}

// driftOfOne is how far from 1 the scale of a camera that does not zoom goes under Ikemen GO's float32
// count (0.9999995 after a few ticks of walking, 5e-7 off): what is drawn takes it for no zoom, so that
// a sprite is not shifted by a ten-thousandth of a pixel, which turns a texel of its edge.
const driftOfOne = 1e-5

// Unzoomed reports a drawn scale that is 1 but for the rounding of Ikemen GO's camera.
func Unzoomed(scale float64) bool { return math.Abs(scale-1) < driftOfOne }

// ZoomPoint is v scaled by zoom about the point pivot.
func ZoomPoint(v, pivot, zoom float64) float64 {
	if Unzoomed(zoom) {
		return v
	}
	return pivot + zoom*(v-pivot)
}

// CameraGround is the view row of the fighters' ground with the camera camY
// view pixels down: a raised camera (negative) lowers it (char.go:186).
func CameraGround(ground, camY float64) float64 { return ground - camY }

// mugenLocalWidth is the localcoord width of a stage that declares none.
const mugenLocalWidth = 320

// StageScale is how many view pixels one stage unit spans: the view width
// over the stage's localcoord width (Ikemen GO stage.go:1772).
func StageScale(st *stage.Stage, viewW float64) float64 {
	w := st.BGdef.LocalCoordWidth
	if w <= 0 {
		w = mugenLocalWidth
	}
	return viewW / float64(w)
}

// StageGroundShift is how far down the stage is drawn when its scaled
// localcoord is shorter than the view: Ikemen GO bottom-aligns it, less the
// stage's overdrawlow, up to half the gap (camera.go:149, aspectcorrection).
// shortcut: a taller stage is not cropped (cuthigh, cutlow), shift 0; no stage
// of the quick-versus collection is taller than the 4:3 view.
func StageGroundShift(st *stage.Stage, scale, viewH float64) float64 {
	h := float64(st.BGdef.LocalCoordHeight) * scale
	if h <= 0 || h >= viewH {
		return 0
	}
	gap := viewH - h
	return gap - math.Min(gap/2, float64(st.BGdef.OverdrawLow)*scale)
}

// LayerOrigin is the view top-left of element e's sprite whose axis is
// axisX,axisY, with the camera at camX,camY view pixels. The axis sits on the
// element's start point, scrolled against the camera by delta, around the
// view's horizontal centre (Ikemen GO stage.go:645-650, 665 and 810,
// system.go:3702, anim.go:1095). The sprite is drawn at the element's
// scalestart, so its axis offset grows with it.
func LayerOrigin(e stage.BGElement, axisX, axisY int, camX, camY, scale, viewW, shift float64) (x, y float64) {
	sclX, sclY := ElementScale(e, camY/scale)
	sx := float64(e.StartX) - camX/scale*e.DeltaX
	x = viewW/2 + scale*(sx-float64(axisX)*sclX)
	sy := float64(e.StartY) - camY/scale*e.DeltaY
	y = shift + scale*(sy-float64(axisY)*sclY)
	return x, y
}

// TileRun is where the copies of a sprite placed at pos, step apart, start
// along one axis and how many are drawn: tile 0 draws one, tile 1 repeats
// across the whole view, more repeats that many times from pos.
func TileRun(pos, step, view float64, tile int) (first float64, n int) {
	if tile == 0 || step <= 0 {
		return pos, 1
	}
	if tile > 1 {
		return pos, tile
	}
	first = pos - math.Ceil(pos/step)*step
	n = int(math.Ceil((view - first) / step))
	return first, n
}

// The virtual screen's height in the camera's units (Ikemen GO sys.gameHeight).
const cameraViewHeight = 240

// StageCamera follows the fighters as Ikemen GO's camera does (camera.go:280-
// 603): one step moves x, height and zoom together, as they depend on each
// other. Its numbers are in fighter units (a stage unit times the stage's
// localcoord scale).
//
// Ikemen GO's camera counts in float32, so every number of it is one, and each
// line of Step and its helpers keeps the order of operations of its source, on
// amd64 and wasm (arm64 may fuse a product and a sum: the engine's backlog item
// "The Same Fight on Every Processor" is where that is settled): the
// zoom of a stage that does not zoom drifts under rounding (0.9999995 after a
// few ticks of walking), and the edges the fighters are stopped by follow it.
// The functions that only draw (ElementScale, LayerOrigin, TileRun) count in
// float64; the camera's numbers change type once, where they leave it
// (CameraView, Screen, EngineCamera) or enter it (CameraTargets).
type StageCamera struct {
	halfWidth, tension, startX, startY float32
	// minLeft and maxRight bound the view's edges, boundLeft and boundRight
	// the camera's centre at full zoom out (camera.go:193-194, 350-360).
	minLeft, maxRight, boundLeft, boundRight float32
	// viewLimits is how far a projectile takes the view's edges to go (viewLimits).
	viewLimits [2]float32
	// stageEdges are the ends of where a fighter can go: the nearer of the stage's bound and of the farthest
	// screen edge, less its margin (stageFrontEdgeDist, stageBackEdgeDist, v1.0.0, char.go:6155-6181).
	stageEdges [2]float32
	// minScale is the smallest scale a Zoom draws at, viewBounds what it keeps the camera's centre
	// between at a scale of 1 (Camera.MinScale, boundL and boundR, v1.0.0, camera.go:112-119, 148-176).
	// shortcut: an autozoom stage's minScale does not count its height.
	minScale   float32
	viewBounds [2]float32
	// zoomIn and zoomOut are the camera's scale range, zoomIn raised to
	// zoomOut (camera.go:135).
	zoomIn, zoomOut float32
	// startZoom is the zoom at a round's start; zoomInDelay the ticks the zoom
	// in waits, zoomInSpeed and zoomOutSpeed damp it (a value under 0 or from 1
	// up applies none, camera.go:626-640); boundHighZoomDelta says how the
	// top bound follows the zoom (camera.go:712).
	startZoom, zoomInDelay, zoomInSpeed, zoomOutSpeed, boundHighZoomDelta float32
	// verticalFollowZoomDelta adds to verticalfollow as the zoom grows
	// (camera.go:468); tensionVel scales the edges' easing (clamped to 0-20,
	// camera.go:133); autoCenter keeps the fighters centred (camera.go:378).
	verticalFollowZoomDelta, tensionVel float32
	autoCenter                          bool
	// screenLeft and screenRight are the fighters' margins to the screen's
	// edges (stage.screenleft and screenright).
	screenLeft, screenRight float32
	// field is the stage's field scale (StageDepth.Field), which the depths
	// take as it is; baseScale is the same number as the camera counts it
	// (Camera.BaseScale, ztopscale). It widens or narrows what the screen's
	// edges hold, not what the camera aims at (camera.go:246, system.go:2906-2907).
	field     float64
	baseScale float32
	// verticalFollow is the stage's [Camera] value as written (negative ones
	// follow by tension), floorTension and the bounds in fighter units,
	// boundLow raised to boundHigh.
	verticalFollow, floorTension, boundHigh, boundLow float32
	// tensionFollow is Ikemen GO's ytensionenable: tensionlow written or a
	// negative verticalfollow. tensionLow and tensionHigh are in fighter
	// units, tensionLowRaw as written (lowestcap uses it unscaled,
	// camera.go:356).
	tensionFollow                          bool
	tensionLow, tensionHigh, tensionLowRaw float32
	yScrollSpeed                           float32
	lowestCap                              bool
	// aspect is Ikemen GO's aspectcorrection, how far the stage's alignment
	// raises the ground (0 or less); zoff the ground's own row, zoffset times
	// the stage's scale, which a step makes the camera's once it has run
	// (camera.go:276-284, 331 GroundLevel).
	aspect, zoff float32
}

// CameraState is the camera's state between two steps, in Ikemen GO's names:
// X, Y (Pos[0], Pos[1], the height already times the zoom, down positive) and
// Scale; Free is the height it eases toward before the bounds
// (ywithoutbound); Leftest, Rightest, Highest and Lowest are the last
// extremes of the fighters it followed (camera.go:239-275), kept for a tick
// that follows nobody. All float32, as Ikemen GO's camera is.
type CameraState struct {
	// Scale is Ikemen GO's cam.Scale, the zoom times the stage's base scale (camera.go:246): a round's first
	// tick has the startzoom alone in it (Camera.Init, camera.go:184).
	X, Y, Scale, Free                  float32
	Leftest, Rightest, Highest, Lowest float32
	// ZoomWait is the ticks left before the zoom in goes on (zoomindelaytime).
	ZoomWait float32
	// Base is the base scale the next step takes out of Scale: that of the tick's start (system.go:2799). A
	// state built without it (0) takes the camera's own.
	Base float32
	// Ground is the ground's row the camera worked from at the last step, which
	// the next one works from: Ikemen GO sets its ground level's zoff at a
	// step's end (Camera.Update, camera.go:245-247 @ v1.0.0), so the first
	// step's ground is the alignment alone. Rounds keep it.
	Ground float32
}

// CameraView is the camera as it is drawn, in float64: the match's own, as a
// Zoom changes it.
type CameraView struct {
	X, Y, Scale float64
}

// CameraTargets are what the fighters the camera follows give it for a tick:
// the leftmost and rightmost x when HasX, the highest and lowest height
// (negative up) when HasY.
type CameraTargets struct {
	Leftest, Rightest, Highest, Lowest float32
	// LeftVel and RightVel are the horizontal velocities of the leftmost and
	// rightmost fighter, in screen direction.
	LeftVel, RightVel float32
	HasX, HasY        bool
}

// NewStageCamera is st's camera, tension in stage units, scale the fighter
// units per stage unit and viewW the view's width.
func NewStageCamera(st *stage.Stage, tension int, scale, viewW float64) StageCamera {
	k := float32(scale)
	zoom := cameraZoom(st)
	zoomOut := float32(zoom.ZoomOut)
	if zoomOut <= 0 {
		zoomOut = 1
	}
	zoomIn := max(float32(zoom.ZoomIn), zoomOut)
	startZoom := float32(zoom.StartZoom)
	if startZoom <= 0 {
		startZoom = 1
	}
	var tensionVel float32 = 1
	if st.BGdef.TensionVel != nil {
		tensionVel = max(min(float32(*st.BGdef.TensionVel), 20), 0)
	}
	half := float32(viewW) / 2
	follow := float32(stage.DefaultVerticalFollow)
	if st.BGdef.VerticalFollow != nil {
		follow = float32(*st.BGdef.VerticalFollow)
	}
	high := float32(st.CameraBounds.High)
	low := float32(max(st.CameraBounds.High, st.CameraBounds.Low))
	margins := screenMargins(st, stageWidth(st))
	aspect := aspectCorrection(st, k, cameraViewHeight)
	c := StageCamera{
		halfWidth: half, tension: max(0, float32(tension)*k),
		startX: float32(st.BGdef.CameraStartX) * k, startY: float32(st.BGdef.CameraStartY) * k,
		// minLeft/maxRight (camera.go:193-194).
		minLeft: float32(st.CameraBounds.Left)*k - half/zoomOut, maxRight: float32(st.CameraBounds.Right)*k + half/zoomOut,
		boundLeft: float32(st.CameraBounds.Left) * k, boundRight: float32(st.CameraBounds.Right) * k,
		zoomIn: zoomIn, zoomOut: zoomOut, startZoom: startZoom,
		zoomInDelay: float32(zoom.InDelay), zoomInSpeed: float32(zoom.InSpeed), zoomOutSpeed: float32(zoom.OutSpeed), boundHighZoomDelta: float32(zoom.BoundHighZoomDelta),
		verticalFollowZoomDelta: float32(st.BGdef.VerticalFollowZoomDelta), tensionVel: tensionVel, autoCenter: st.BGdef.AutoCenter,
		screenLeft: float32(margins[0]) * k, screenRight: float32(margins[1]) * k,
		verticalFollow: follow, floorTension: float32(st.BGdef.FloorTension) * k, boundHigh: high * k, boundLow: low * k,
		yScrollSpeed: float32(stage.DefaultYScrollSpeed), lowestCap: st.BGdef.LowestCap,
		aspect: aspect, zoff: cameraZoff(st, k, aspect, false), field: fieldScale(st.Scaling),
	}
	c.baseScale = float32(c.field)
	c.viewBounds = viewBounds(st, zoomOut, k)
	halfField := half / c.baseScale
	c.viewLimits = [2]float32{c.viewBounds[0] - halfField, c.viewBounds[1] + halfField}
	c.stageEdges = c.edgesWithin([2]float64{float64(st.StageBoundaries.Left) * scale, float64(st.StageBoundaries.Right) * scale})
	c.minScale = max(zoomOut, min(zoomIn, float32(viewW)/(float32(viewW)-c.viewBounds[0]+c.viewBounds[1])))
	if st.BGdef.YScrollSpeed != nil {
		c.yScrollSpeed = float32(*st.BGdef.YScrollSpeed)
	}
	c.tensionFollow = follow < 0 || st.BGdef.TensionLow != nil
	if st.BGdef.TensionLow != nil {
		c.tensionLowRaw = float32(*st.BGdef.TensionLow)
		c.tensionLow = c.tensionLowRaw * k
	}
	c.tensionHigh = float32(st.BGdef.TensionHigh) * k
	return c
}

// aspectCorrection is Ikemen GO's aspectcorrection for a stage shorter than the
// view: its bottom alignment, less the stage's overdrawlow, up to half the gap
// (camera.go:149). StageGroundShift is the same for what draws.
// shortcut: a taller stage is not cropped (cuthigh, cutlow), 0.
func aspectCorrection(st *stage.Stage, k, viewH float32) float32 {
	h := float32(st.BGdef.LocalCoordHeight) * k
	if h <= 0 || h >= viewH {
		return 0
	}
	return min(0, (h-viewH)+min((viewH-h)/2, float32(st.BGdef.OverdrawLow)*k))
}

// cameraZoff is the ground's row of the camera: the stage's zoffset times its
// scale, or the stage's default when it declares none and no character has set
// one (GroundLine).
func cameraZoff(st *stage.Stage, k, aspect float32, groundSet bool) float32 {
	zoffset := st.BGdef.ResolvedZOffset
	if zoffset <= 0 && !groundSet {
		return DefaultGround + aspect
	}
	return float32(zoffset) * k
}

// edgesWithin is how far a fighter goes on a stage of these limits: to them, or to the last edge of the screen.
func (c StageCamera) edgesWithin(limits [2]float64) [2]float32 {
	return [2]float32{
		max(c.viewLimits[0]+c.startX+c.screenLeft, float32(limits[0])),
		min(c.viewLimits[1]+c.startX-c.screenRight, float32(limits[1])),
	}
}

// viewBounds is Ikemen GO's sys.cam.boundL and boundR (v1.0.0, camera.go:112-119). Half a view farther are
// XMin and XMax, which a projectile's projstagebound is counted from (camera.go:121-123). They are not
// the edges the camera keeps to (minLeft, maxRight): a stage that zooms out without autozoom has
// them wider by a rule of its own, and a stage in depth reads its topscale.
func viewBounds(st *stage.Stage, zoomOut, scale float32) [2]float32 {
	left := float32(st.CameraBounds.Left-st.BGdef.CameraStartX) * scale
	right := float32(st.CameraBounds.Right-st.BGdef.CameraStartX) * scale
	if !st.BGdef.AutoZoom {
		extra := (1 - zoomOut) * 100 * zoomOut * (1 / zoomOut) * (1 / zoomOut) * 1.6
		left -= extra
		right += extra
	}
	return [2]float32{left, right}
}

// boundX keeps x, the centre of a camera drawn at scale, within the stage (Camera.XBound).
func (c StageCamera) boundX(scale, x float64) float64 {
	half := float64(c.halfWidth)
	room := half - half/scale
	return within(x, float64(c.viewBounds[0])-room, float64(c.viewBounds[1])+room)
}

// startBase is the base scale the step divides s.Scale by.
func (c StageCamera) startBase(s CameraState) float32 {
	if s.Base == 0 {
		return c.baseScale
	}
	return s.Base
}

// zoom is the camera's zoom without the stage's base scale, what Ikemen GO's action works with (system.go:2799).
func (c StageCamera) zoom(s CameraState) float32 { return s.Scale / c.baseScale }

// Zooms reports whether the stage zooms at all (camera.go:721): its zoomin or
// zoomout is not 1.
func (c StageCamera) Zooms() bool { return c.zoomIn != 1 || c.zoomOut != 1 }

// Start is the camera at a round's start: the stage's [Camera] startx and
// starty at its startzoom, keeping the fighters' last extremes of prev.
func (c StageCamera) Start(prev CameraState) CameraState {
	prev.X, prev.Y, prev.Free, prev.Scale, prev.ZoomWait = c.startX, c.startY, c.startY, c.startZoom, c.zoomInDelay
	prev.Base = c.baseScale // the first action divides the startzoom by it, though the startzoom does not hold it
	return prev
}

// Screen is the left and right edges the fighters stay between with the
// camera at s: its view less the stage's margins (Ikemen GO sys.xmin and
// sys.xmax, system.go:2815-2826, 2906-2917), the edges of the camera's own
// bounds kept when within 0.0001 of them.
// shortcut: the offset of the stage's background animation (Camera.Offset) is
// not added, as the game applies none.
func (c StageCamera) Screen(s CameraState) [2]float64 {
	screenPos := s.X - c.halfWidth/s.Scale
	left := screenPos + c.screenLeft
	right := screenPos + c.halfWidth*2/s.Scale - c.screenRight
	if left > right {
		left = (left + right) / 2
		right = left
	}
	if abs32(c.maxRight-right) < 0.0001 {
		right = c.maxRight
	}
	if abs32(c.minLeft-left) < 0.0001 {
		left = c.minLeft
	}
	return [2]float64{float64(left), float64(right)}
}

// abs32 is the absolute value of a float32.
func abs32(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}

// Step is the camera's next state: Ikemen GO's Camera.action in the fighting
// view (camera.go:280-603) followed by Update. snap jumps straight to the
// target, as on a round's first frame.
// shortcut: the Z axis is not applied, nor the keys the stage library does not
// read (zoomindelay, zoominspeed, zoomoutspeed, zoomanchor, boundhighzoomdelta,
// verticalfollowzoomdelta, tensionvel, autocenter, startzoom) nor autozoom,
// which it reads: no stage of the quick-versus collection writes autozoom, the
// others only matter once the library reads them (docs/differential.md).
// Ikemen GO keeps its ground level (zoff) from the match before, the game
// from none: the first step of a match has the ground at the stage's alignment alone.
func (c StageCamera) Step(s CameraState, t CameraTargets, snap bool) CameraState {
	s.Scale = s.Scale / c.startBase(s) // the action's zoom, without the base scale (system.go:2799)
	if t.HasX {
		s.Leftest, s.Rightest = t.Leftest, t.Rightest
	}
	if t.HasY {
		s.Highest, s.Lowest = t.Highest, t.Lowest
	}
	ground := s.Ground - c.aspect
	lowest := s.Lowest
	if c.lowestCap {
		lowest = max(lowest, c.boundHigh-(cameraViewHeight-ground-c.tensionLowRaw)/c.zoomOut)
	}
	half := c.halfWidth
	oldLeft, oldRight := s.X-half/s.Scale, s.X+half/s.Scale
	oldY := s.Y / s.Scale
	targetLeft, targetRight := oldLeft, oldRight
	if c.autoCenter {
		targetLeft = min(max((s.Leftest+s.Rightest)/2-half/s.Scale, c.minLeft), c.maxRight-2*half/s.Scale)
		targetRight = targetLeft + 2*half/s.Scale
	}
	targetLeft, targetRight = c.followEdges(oldLeft, oldRight, targetLeft, targetRight, s)
	targetLeft, targetRight = c.zoomOutEdges(targetLeft, targetRight, s)

	maxScale := c.zoomIn
	if c.tensionFollow {
		span := (lowest + c.tensionLow) - (s.Highest - c.tensionHigh)
		maxScale = min(max(cameraViewHeight/span, c.zoomOut), maxScale)
	}
	targetLeft, targetRight = c.zoomInEdges(targetLeft, targetRight, &s, maxScale)
	targetX := (targetLeft + targetRight) / 2
	targetScale := min(half*2/(targetRight-targetLeft), maxScale)

	var free, newY float32
	if c.tensionFollow {
		targetScale = min(maxScale, targetScale)
		wide := half * (1/c.zoomOut - 1/targetScale)
		targetX = min(max(targetX, c.boundLeft-wide), c.boundRight+wide)
		targetLeft, targetRight = targetX-half/targetScale, targetX+half/targetScale
		free, newY = c.followHeightByTension(s, ground, targetScale, snap)
	} else {
		free, newY = c.followHeight(s, oldY, (targetScale-c.zoomOut)*max(c.verticalFollowZoomDelta, 0), snap)
	}

	newLeft, newRight := targetLeft, targetRight
	if !snap {
		newLeft, newRight = c.easeEdges(oldLeft, oldRight, targetLeft, targetRight, t.LeftVel, t.RightVel)
	}
	newScale := min(half*2/(newRight-newLeft), c.zoomIn)
	newLeft, newRight, newScale = c.slowZoom(newLeft, newRight, newScale, oldLeft, oldRight, s)
	newY = c.scrollSlowly(newY, s.Y)
	newY = c.boundY(newY, newScale, ground)
	s.X, s.Y, s.Scale, s.Free, s.Ground = (newLeft+newRight)/2, newY, c.baseScale*newScale, free, c.zoff
	s.Base = c.baseScale
	return s
}

// Follow is Step, then what Ikemen GO does to the x of a camera that does not zoom:
// it lowers its precision to prevent errors (system.go:2901-2903).
func (c StageCamera) Follow(s CameraState, t CameraTargets, snap bool) CameraState {
	return c.roundX(c.Step(s, t, snap))
}

// Hold is what a frozen camera still does: its action returns at once (camera.go:286-288), then the x is rounded
// as in Follow and Update runs: the ground takes the stage's zoff and the scale goes through the base scale
// and back, the base of the tick's start out and the camera's in (system.go:2799, 2901-2905, camera.go:243-250).
func (c StageCamera) Hold(s CameraState) CameraState {
	s.Scale = c.baseScale * (s.Scale / c.startBase(s))
	s.Base = c.baseScale
	s.Ground = c.zoff
	return c.roundX(s)
}

// roundX lowers the precision of the x of a camera that does not zoom to a quarter.
func (c StageCamera) roundX(s CameraState) CameraState {
	if !c.Zooms() {
		s.X = float32(math.Ceil(float64(s.X)*4-0.5) / 4)
	}
	return s
}

// followEdges is the view's target edges: moved once a fighter comes within
// tension of an edge, within the stage (camera.go:385-396).
func (c StageCamera) followEdges(oldLeft, oldRight, left, right float32, s CameraState) (float32, float32) {
	if s.Leftest < left+c.tension {
		diff := left - max(s.Leftest-c.tension, c.minLeft)
		left = max(s.Leftest-c.tension, c.minLeft)
		right = max(oldRight-diff, min(s.Rightest+c.tension, c.maxRight))
	} else if s.Rightest > right-c.tension {
		diff := right - min(s.Rightest+c.tension, c.maxRight)
		right = min(s.Rightest+c.tension, c.maxRight)
		left = min(oldLeft-diff, max(s.Leftest-c.tension, c.minLeft))
	}
	return left, right
}

// zoomOutEdges narrows edges wider than the zoom out allows, taking the
// excess from the side whose fighter is farther from its tension, then keeps
// the fighters their screen margins (camera.go:398-431).
func (c StageCamera) zoomOutEdges(left, right float32, s CameraState) (float32, float32) {
	half := c.halfWidth
	if half*2/(right-left) >= c.zoomOut {
		return left, right
	}
	rLeft := max(left+c.tension-s.Leftest, 0)
	rRight := max(s.Rightest-(right-c.tension), 0)
	diff := 2 * ((right-left)/2 - half/c.zoomOut)
	if rLeft > rRight {
		diff2 := rLeft - rRight
		right -= min(diff2, diff)
		diff -= min(diff2, diff)
	} else if rRight > rLeft {
		diff2 := rRight - rLeft
		left += min(diff2, diff)
		diff -= min(diff2, diff)
	}
	left += diff / 2
	right -= diff / 2
	if s.Leftest-left < c.screenLeft {
		diff := min(c.screenLeft-(s.Leftest-left), left-c.minLeft)
		if right-s.Rightest < c.screenRight {
			diff2 := min(c.screenRight-(right-s.Rightest), c.maxRight-right)
			diff -= diff2
		}
		left -= diff
		right -= diff
	} else if right-s.Rightest < c.screenRight {
		diff := min(c.screenRight-(right-s.Rightest), c.maxRight-right)
		left += diff
		right += diff
	}
	return left, right
}

// zoomInEdges narrows the edges toward the fighters, as far as maxScale
// allows, once the zoom in delay is over (camera.go:442-480).
func (c StageCamera) zoomInEdges(left, right float32, s *CameraState, maxScale float32) (float32, float32) {
	half := c.halfWidth
	if half*2/(right-left) >= maxScale {
		s.ZoomWait = c.zoomInDelay
		return left, right
	}
	if s.ZoomWait > 0 {
		s.ZoomWait--
		return left, right
	}
	diffLeft := max(s.Leftest-c.tension-left, 0)
	diffRight := min(s.Rightest+c.tension-right, 0)
	if half*2/((right+diffRight)-(left+diffLeft)) > maxScale {
		excess := (right + diffRight) - (left + diffLeft) - half*2/maxScale
		tmp := diffLeft / (diffLeft - diffRight) * excess
		tmp2 := diffRight / (diffLeft - diffRight) * excess
		diffLeft += tmp
		diffRight += tmp2
	}
	if half*2/((right+diffRight)-(left+diffLeft)) > s.Scale {
		return left + diffLeft, right + diffRight
	}
	s.ZoomWait = c.zoomInDelay
	return left, right
}

// slowZoom damps a change of zoom by zoominspeed or zoomoutspeed: the new
// scale is only that share of the way from the old one, the edges widening
// or narrowing to match, then kept on the fighters' screen margins and within
// the stage (camera.go:626-701).
func (c StageCamera) slowZoom(newLeft, newRight, newScale, oldLeft, oldRight float32, s CameraState) (float32, float32, float32) {
	const minBoundDiff, minScaleDiff float32 = 5e-5, 5e-4
	speed := c.zoomOutSpeed
	if newScale > s.Scale {
		speed = c.zoomInSpeed
	}
	if speed < 0 || speed >= 1 {
		return newLeft, newRight, newScale
	}
	scaleDiff := newScale - s.Scale
	leftDiff, rightDiff := abs32(newLeft-oldLeft), abs32(newRight-oldRight)
	if abs32(scaleDiff) < minScaleDiff || (leftDiff < minBoundDiff && rightDiff < minBoundDiff) {
		return newLeft, newRight, newScale
	}
	adjusted := s.Scale + speed*scaleDiff
	scaleFactor := adjusted / newScale
	width := newRight - newLeft
	widthDiff := width*(1.0/scaleFactor) - width
	total := leftDiff + rightDiff
	left := newLeft - widthDiff*leftDiff/total
	right := newRight + widthDiff*rightDiff/total

	// keepScreenEdge
	screenLeftest := s.Leftest - c.screenLeft
	if left > screenLeftest {
		right += screenLeftest - left
		left = screenLeftest
	}
	screenRightest := s.Rightest + c.screenRight
	if right < screenRightest {
		left += screenRightest - right
		right = screenRightest
	}
	// keepStageEdge
	if left < c.minLeft {
		right += c.minLeft - left
		left = c.minLeft
	}
	if right > c.maxRight {
		left += c.maxRight - right
		right = c.maxRight
	}
	// hardLimit
	left = max(left, c.minLeft)
	right = min(right, c.maxRight)
	scale := max(min(c.halfWidth*2/(right-left), c.zoomIn), c.zoomOut)
	return left, right, scale
}

// boundY keeps the height within the stage's bounds, times the zoom; with a
// boundhighzoomdelta the top bound follows the zoom (camera.go:705-717).
func (c StageCamera) boundY(y, scale, ground float32) float32 {
	if c.boundHighZoomDelta > 0 {
		topBound := c.boundHigh - ground/c.zoomOut
		high := c.boundHigh + ((topBound+ground/scale)-c.boundHigh)/c.boundHighZoomDelta
		return min(max(y, high), c.boundLow) * scale
	}
	return min(max(y, c.boundHigh), c.boundLow) * scale
}

// followHeight is the height that follows the highest fighter by
// verticalfollow, and the free value it eases toward (camera.go:482-503).
func (c StageCamera) followHeight(s CameraState, oldY, zoomFollow float32, snap bool) (free, y float32) {
	follow := max(c.verticalFollow, 0) + zoomFollow
	target := (s.Highest + c.floorTension) * follow
	if snap {
		return target, target
	}
	free, y = s.Free, oldY
	for range 3 {
		free = free*.85 + target*.15
		if abs32(target-free)*heightScale < 1 {
			free = target
		}
		y = easeY(y, free, follow)
	}
	return free, y
}

// followHeightByTension is the height that keeps the highest fighter
// tensionhigh from the view's top, at the zoom the step chose
// (camera.go:508-543).
func (c StageCamera) followHeightByTension(s CameraState, ground, scale float32, snap bool) (free, y float32) {
	target := ground/scale + (s.Highest - c.tensionHigh)
	if snap {
		return target, target
	}
	const step = 2.5
	y = s.Free
	for range 3 {
		y = (y + target) * .5
		if abs32(target-y) < step {
			y = target
			break
		}
		if target-y > step {
			y += step
		} else {
			y -= step
		}
	}
	return y, y
}

// scrollSlowly is the height damped by yscrollspeed (camera.go:690-699); old
// is the previous scaled height, as Ikemen GO passes it.
func (c StageCamera) scrollSlowly(y, old float32) float32 {
	const minDiff float32 = 5e-5
	diff := y - old
	if abs32(diff) < minDiff || c.yScrollSpeed < 0 || c.yScrollSpeed >= 1 {
		return y
	}
	return old + diff*c.yScrollSpeed
}

// easeEdges moves the view's edges toward their targets in Ikemen GO's three
// passes at 60 fps, tensionvel 1 (camera.go:552-583): a fifth of the way
// twice over, a tenth of a pixel at least, and never slower than the
// fighters the edges follow (leftVel, rightVel, camera.go:561-580).
func (c StageCamera) easeEdges(oldLeft, oldRight, targetLeft, targetRight, leftVel, rightVel float32) (left, right float32) {
	step := c.halfWidth * 2 / 3200 * c.tensionVel
	left, right = oldLeft, oldRight
	for range 3 {
		left += (targetLeft - left) * 0.05 * c.tensionVel
		right += (targetRight - right) * 0.05 * c.tensionVel
		left = easeStep(left, targetLeft, step)
		left = keepUp(left, oldLeft, targetLeft, leftVel, rightVel)
		right = easeStep(right, targetRight, step)
		right = keepUp(right, oldRight, targetRight, leftVel, rightVel)
	}
	return left, right
}

// easeStep moves v a step toward target, onto it when within a step.
func easeStep(v, target, step float32) float32 {
	d := target - v
	if abs32(d) <= step {
		return target
	}
	if d > 0 {
		return v + step
	}
	return v - step
}

// keepUp makes an edge that moved less than the fastest fighter on its side
// move as fast, up to its target.
func keepUp(v, old, target, leftVel, rightVel float32) float32 {
	moved := v - old
	if moved > 0 && moved < rightVel {
		return min(old+rightVel, target)
	}
	if moved < 0 && moved > leftVel {
		return max(old+leftVel, target)
	}
	return v
}

// Ikemen GO's constants of the camera's height at a 320x240 view
// (camera.go:491, 494-503): how close the camera sits on the free value, its
// step otherwise, and heightScale, the screen rows to a view row.
// shortcut: heightScale is 3, the 720-row window of the recording
// (docs/fidelity-videos.md; the only value tried that reproduces it), where
// Ikemen GO reads its window's.
const (
	cameraYSnapWithin = 5.5
	cameraYStep       = 0.5
	heightScale       = 3
)

// easeY is one pass of the camera's pull toward free (camera.go:494-503).
func easeY(y, free, follow float32) float32 {
	if abs32(y-free) < cameraYSnapWithin {
		return free
	}
	if y > free {
		y -= cameraYStep
		return y - (y-free)*follow/10
	}
	y += cameraYStep
	return y + (free-y)*follow/10
}

// FeetRow is the view row the fighters' feet stand on with the camera camY view
// pixels down (before the zoom) and zoomed: the ground the camera's height
// moves, then scaled about the ground line ground with the picture.
func FeetRow(ground, camY, zoom float64) float64 {
	return ZoomPoint(CameraGround(ground, camY), ground, zoom)
}

// ExplodFrame is what an explod of space is drawn against: the view row of its
// ground and the camera's x, and whether the camera's zoom scales it. A stage
// explod stands on the ground the camera's height moves and follows the
// camera and its zoom; a screen one is placed on the screen, unmoved by the
// camera and not zoomed (Ikemen GO draws it at camera scale 1, anim.go:1579-1582):
// its x counts from the view's centre and its y up from the ground line with the
// camera at 0, as the engine gives them (Explod.Space).
func ExplodFrame(space string, ground, camX, camY float64) (groundRow, cameraX float64, zoomed bool) {
	if space == "screen" {
		return ground, 0, false
	}
	return CameraGround(ground, camY), camX, true
}

// ExplodViewPos is the view position of an explod's origin at position x, y (y
// up) with the camera at camX, camY (before the zoom) zoomed by zoom, the ground
// line at row ground: where the renderer draws it.
func ExplodViewPos(space string, x, y, ground, camX, camY, zoom float64) (vx, vy float64) {
	groundRow, cameraX, zoomed := ExplodFrame(space, ground, camX, camY)
	vx, vy = ViewW/2+x-cameraX, groundRow-y
	if zoomed {
		vx, vy = ZoomPoint(vx, ViewW/2, zoom), ZoomPoint(vy, ground, zoom)
	}
	return vx, vy
}
