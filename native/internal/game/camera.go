package game

import (
	"math"

	"github.com/openkakutou/stage"
)

// DefaultCameraTension is Ikemen GO's [Camera] tension default (camera.go:85).
const DefaultCameraTension = 50

// CameraTension is the stage's [Camera] tension in stage units. A stage
// without a [Camera] section reads 0 and gets Ikemen GO's default.
func CameraTension(st *stage.Stage) int {
	if st.BGdef.Tension <= 0 {
		return DefaultCameraTension
	}
	return st.BGdef.Tension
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

// ViewCamX is the match's camera in view pixels.
func ViewCamX(m *Match) float64 { return m.CameraX() * ViewW / FighterSpace }

// ViewCamY is the match's camera height in view pixels, down positive.
func ViewCamY(m *Match) float64 { return m.CameraY() * ViewW / FighterSpace }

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
// localcoord is shorter than the view: Ikemen GO bottom-aligns it (camera.go:149,
// overdrawlow 0). shortcut: a taller stage is not cropped (cutlow), shift 0.
func StageGroundShift(st *stage.Stage, scale, viewH float64) float64 {
	h := float64(st.BGdef.LocalCoordHeight) * scale
	if h <= 0 || h >= viewH {
		return 0
	}
	return viewH - h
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

// StageCamera follows the fighters as Ikemen GO's camera does with zoom off
// (camera.go:340-590). Horizontally (Follow) it moves only once a fighter comes
// within tension of a view edge, eases there, and stays within the bounds;
// vertically (FollowY) it follows the highest fighter.
type StageCamera struct {
	halfWidth, tension, minX, maxX, startX float64
	// verticalFollow, floorTension, boundHigh and boundLow are the stage's
	// [Camera] values in fighter units, boundLow raised to boundHigh.
	verticalFollow, floorTension, boundHigh, boundLow, startY float64
}

// NewStageCamera is st's camera for a viewW-wide view, tension in stage units.
func NewStageCamera(st *stage.Stage, tension int, scale, viewW float64) StageCamera {
	zoomOut := st.BGdef.ZoomOut
	if zoomOut <= 0 {
		zoomOut = 1
	}
	half := viewW / 2
	// minLeft/maxRight (camera.go:193-194), then XBound (camera.go:314).
	minLeft := float64(st.CameraBounds.Left)*scale - half/zoomOut
	maxRight := float64(st.CameraBounds.Right)*scale + half/zoomOut
	follow := stage.DefaultVerticalFollow
	if st.BGdef.VerticalFollow != nil {
		follow = *st.BGdef.VerticalFollow
	}
	high := float64(st.CameraBounds.High)
	low := float64(max(st.CameraBounds.High, st.CameraBounds.Low))
	return StageCamera{
		halfWidth: half, tension: math.Max(0, float64(tension)*scale), minX: minLeft + half, maxX: maxRight - half, startX: float64(st.BGdef.CameraStartX) * scale,
		verticalFollow: follow, floorTension: float64(st.BGdef.FloorTension) * scale, boundHigh: high * scale, boundLow: low * scale, startY: float64(st.BGdef.CameraStartY) * scale,
	}
}

// Start is the camera position at round start: the stage's [Camera] startx.
func (c StageCamera) Start() float64 { return c.startX }

// StartY is the camera's height at round start: the stage's [Camera] starty.
func (c StageCamera) StartY() float64 { return c.startY }

// Follow is the camera's next position from x, given the leftmost and
// rightmost fighter positions; snap jumps straight to the target, as on a
// round's first frame.
func (c StageCamera) Follow(x, leftest, rightest float64, snap bool) float64 {
	minLeft, maxRight := c.minX-c.halfWidth, c.maxX+c.halfWidth
	oldLeft, oldRight := x-c.halfWidth, x+c.halfWidth
	targetLeft, targetRight := oldLeft, oldRight
	if leftest < targetLeft+c.tension {
		diff := targetLeft - math.Max(leftest-c.tension, minLeft)
		targetLeft = math.Max(leftest-c.tension, minLeft)
		targetRight = math.Max(oldRight-diff, math.Min(rightest+c.tension, maxRight))
	} else if rightest > targetRight-c.tension {
		diff := targetRight - math.Min(rightest+c.tension, maxRight)
		targetRight = math.Min(rightest+c.tension, maxRight)
		targetLeft = math.Min(oldLeft-diff, math.Max(leftest-c.tension, minLeft))
	}
	newLeft, newRight := targetLeft, targetRight
	if !snap {
		newLeft = ease(oldLeft, targetLeft, c.halfWidth*2)
		newRight = ease(oldRight, targetRight, c.halfWidth*2)
	}
	return math.Min(math.Max((newLeft+newRight)/2, c.minX), c.maxX)
}

// ease is Ikemen GO's three-pass edge smoothing at 60 fps, tensionvel 1
// (camera.go:552-583). shortcut: the fighters' velocity floor is not applied.
func ease(from, to, viewW float64) float64 {
	step := viewW / 3200
	v := from
	for range 3 {
		v += (to - v) * 0.05
		d := to - v
		if math.Abs(d) <= step {
			v = to
		} else if d > 0 {
			v += step
		} else {
			v -= step
		}
	}
	return v
}

// CameraY is the camera's height state, in Ikemen GO's y (down positive):
// Y its position, Free the value it eases toward before the bounds
// (ywithoutbound), Highest the last highest fighter seen (prevHighest).
type CameraY struct{ Y, Free, Highest float64 }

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

// FollowY is the camera's next height given the height of the highest fighter
// it follows (negative up), if there is one; snap jumps straight to the target,
// as on a round's first frame. It is Ikemen GO's camera with zoom off
// (camera.go:482-503) then boundY (camera.go:714-718).
// shortcut: a stage that writes tensionlow, or a negative verticalfollow, is
// followed another way by Ikemen GO (stage.go:1442-1445, camera.go:166-170,
// 508-543), not done here: backlog item 129. yscrollspeed, lowestcap and the z
// bounds are not read.
func (c StageCamera) FollowY(s CameraY, highest float64, found, snap bool) CameraY {
	if found {
		s.Highest = highest
	}
	follow := math.Max(c.verticalFollow, 0)
	target := (s.Highest + c.floorTension) * follow
	if snap {
		s.Free, s.Y = target, target
	} else {
		for range 3 {
			s.Free = s.Free*.85 + target*.15
			if math.Abs(target-s.Free)*heightScale < 1 {
				s.Free = target
			}
			s.Y = easeY(s.Y, s.Free, follow)
		}
	}
	s.Y = math.Min(math.Max(s.Y, c.boundHigh), c.boundLow)
	return s
}

// easeY is one pass of the camera's pull toward free (camera.go:494-503).
func easeY(y, free, follow float64) float64 {
	if math.Abs(y-free) < cameraYSnapWithin {
		return free
	}
	if y > free {
		y -= cameraYStep
		return y - (y-free)*follow/10
	}
	y += cameraYStep
	return y + (free-y)*follow/10
}

// ExplodOnScreen reports whether an explod of posType is in screen space,
// where the camera's height does not move it: the postypes placed by the
// screen's edge (char.go:1996-2003, 2468).
// shortcut: an explod's own space parameter wins over its postype
// (char.go:1996), which the engine does not report.
func ExplodOnScreen(posType string) bool {
	switch posType {
	case "left", "right", "front", "back":
		return true
	}
	return false
}

// ExplodGround is the view row of the ground an explod of posType is drawn
// over, ground being the row with the camera at 0 and camY its height.
func ExplodGround(posType string, ground, camY float64) float64 {
	if ExplodOnScreen(posType) {
		return ground
	}
	return CameraGround(ground, camY)
}
