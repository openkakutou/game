package game

import (
	"strings"

	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/match"
	"github.com/openkakutou/stage"
)

// settledStage is st with the rules Ikemen GO applies once, as it reads the file: a character that changes a setting
// later is not held to them.
func settledStage(st stage.Stage) stage.Stage {
	st.BGdef.ZoomOut = stage.ResolveCameraZoom(st.BGdef).ZoomOut
	st.Scaling = stage.ResolveScaling(st)
	return st
}

// cameraZoom is the zoom of a settled stage.
func cameraZoom(st *stage.Stage) stage.CameraZoom {
	zoom := stage.ResolveCameraZoom(st.BGdef)
	zoom.ZoomOut = st.BGdef.ZoomOut
	return zoom
}

// changeStage is evaluator.MatchInfo.ChangeStage: settings of the match's own stage, by the names StageVar gives them
// and in the stage's units (ModifyStageVar, v1.0.0, bytecode.go:14234-14463). What StageVar reads follows at once;
// nothing puts it back at the next round. The camera takes them once all are written.
func (m *Match) changeStage(changes []evaluator.StageChange) {
	resetsCamera := false
	for _, change := range changes {
		m.changeSetting(change.Name, change.Values)
		section, _, _ := strings.Cut(change.Name, ".")
		if section == "camera" || section == "bound" || change.Name == "stageinfo.zoffset" {
			resetsCamera = true
		}
	}
	addSettings(m.stageInfo.Numbers, m.stage)
	k := FighterScale(m.stage)
	m.stageInfo.Numbers["camera.ytension.enable"] = yesNo(m.byTension)
	m.stageInfo.Numbers["playerinfo.leftbound"], m.stageInfo.Numbers["playerinfo.rightbound"] = m.limits[0]/k, m.limits[1]/k
	if resetsCamera {
		m.camTopScale = m.stage.Scaling.TopScale
		m.forgetCamera()
	}
	m.cam = m.stageCamera()
	m.depths = StageDepths(m.stage, m.startZ, m.cam.field)
}

func (m *Match) changeSetting(name string, values []float64) {
	section, _, _ := strings.Cut(name, ".")
	switch section {
	case "camera":
		if name == "camera.ytension.enable" {
			m.byTension = values[0] != 0
		}
		changeCamera(m.stage, name, values[0])
	case "playerinfo", "bound", "scaling":
		changePlaces(m.stage, name, values[0])
		m.changeLimits(name, values[0])
		m.placeStarts()
	case "stageinfo":
		changeDrawing(&m.stage.BGdef, name, values[0])
		if name == "stageinfo.zoffset" {
			m.groundSet = true
		}
	case "shadow":
		changeImage(&m.stage.Shadow, strings.TrimPrefix(name, "shadow."), values)
	case "reflection":
		changeImage(&m.stage.Reflection.FighterImage, strings.TrimPrefix(name, "reflection."), values)
	}
}

// changeLimits moves an end of the stage, as it is written: with its decimals, and even past the other one.
func (m *Match) changeLimits(name string, v float64) {
	k := FighterScale(m.stage)
	switch name {
	case "playerinfo.leftbound":
		m.limits[0] = v * k
	case "playerinfo.rightbound":
		m.limits[1] = v * k
	}
	m.Bounds = scaleBounds(m.stage.StageBoundaries, k)
}

// placeStarts puts the two leaders' starts, which the next round reads, where the stage now has them.
// shortcut: in a team match the next round keeps the stage's first starts; no file of the collections changes them.
func (m *Match) placeStarts() {
	if m.team != nil {
		return
	}
	for i, start := range StartingFighters(m.stage) {
		placed := startedBy(start, m.members[i][0].Program)
		m.starting[i].Position, m.starting[i].Facing = placed.Position, placed.Facing
		if m.runner != nil {
			m.runner.PlaceStart(match.Side(i), placed.Position, placed.Facing)
		}
	}
}

// stageCamera is the camera of the match's stage, its topscale apart, which it reads again only when it is reset.
func (m *Match) stageCamera() StageCamera {
	st := *m.stage
	st.Scaling.TopScale = m.camTopScale
	k := FighterScale(&st)
	cam := NewStageCamera(&st, CameraTension(&st), k, mugenLocalWidth)
	cam.zoff = cameraZoff(&st, float32(k), cam.aspect, m.groundSet)
	cam.stageEdges = cam.edgesWithin(m.limits)
	cam.tensionFollow = cam.verticalFollow < 0 || m.byTension
	return cam
}

// GroundLine is the view row of the fighters' ground, at scale under the shift of the stage's bottom alignment. Once a
// character has set it, it is what was written, 0 and less included.
func (m *Match) GroundLine(scale, shift float64) float64 {
	if m.groundSet {
		return shift + scale*float64(m.stage.BGdef.ResolvedZOffset)
	}
	return GroundLine(m.stage, scale, shift, DefaultGround)
}

// forgetCamera is what a change of its settings does to the camera: v1.0.0 keeps the height it follows, the fighters it
// saw last and the wait of its zoom among the settings, and copies those of the stage over them (camera.go:8-65,
// bytecode.go:14459-14462). Its place and its zoom stay.
func (m *Match) forgetCamera() {
	s := &m.camState
	s.Free, s.ZoomWait = 0, 0
	s.Leftest, s.Rightest, s.Highest, s.Lowest = 0, 0, 0, 0
	m.camSnap = false
}

func changeCamera(st *stage.Stage, name string, v float64) {
	b, bounds := &st.BGdef, &st.CameraBounds
	whole := int(v)
	switch name {
	case "camera.autocenter":
		b.AutoCenter = v != 0
	case "camera.boundleft":
		bounds.Left = whole
	case "camera.boundright":
		bounds.Right = whole
	case "camera.boundhigh":
		bounds.High = whole
	case "camera.boundlow":
		bounds.Low = whole
	case "camera.verticalfollow":
		b.VerticalFollow = &v
	case "camera.floortension":
		b.FloorTension = whole
	case "camera.lowestcap":
		b.LowestCap = v != 0
	case "camera.tensionhigh":
		b.TensionHigh = whole
	case "camera.tensionlow":
		b.TensionLow = &whole
	case "camera.tension":
		b.Tension = whole
	case "camera.tensionvel":
		b.TensionVel = &v
	case "camera.cuthigh":
		b.CutHigh = whole
	case "camera.cutlow":
		b.CutLow = &whole
	case "camera.startzoom":
		b.StartZoom = &v
	case "camera.zoomout":
		b.ZoomOut = v
	case "camera.zoomin":
		b.ZoomIn = v
	case "camera.zoomindelay":
		b.ZoomInDelay = &v
	case "camera.zoominspeed":
		b.ZoomInSpeed = &v
	case "camera.zoomoutspeed":
		b.ZoomOutSpeed = &v
	case "camera.yscrollspeed":
		b.YScrollSpeed = &v
	}
}

func changePlaces(st *stage.Stage, name string, v float64) {
	bounds, starts, whole := &st.StageBoundaries, &st.PlayerStarts.Players, int(v)
	switch name {
	case "playerinfo.leftbound":
		bounds.Left = whole
	case "playerinfo.rightbound":
		bounds.Right = whole
	case "playerinfo.topbound":
		bounds.TopBound = v
	case "playerinfo.botbound":
		bounds.BottomBound = v
	case "playerinfo.p1startx":
		starts[0].X = whole
	case "playerinfo.p1starty":
		starts[0].Y = whole
	case "playerinfo.p2startx":
		starts[1].X = whole
	case "playerinfo.p2starty":
		starts[1].Y = whole
	case "playerinfo.p1startz":
		st.PlayerStartZ.P1 = whole
	case "playerinfo.p2startz":
		st.PlayerStartZ.P2 = whole
	case "playerinfo.p1facing":
		starts[0].Facing = whole
	case "playerinfo.p2facing":
		starts[1].Facing = whole
	case "bound.screenleft":
		bounds.ScreenLeft = &whole
	case "bound.screenright":
		bounds.ScreenRight = &whole
	case "scaling.topz":
		st.Scaling.TopZ = v
	case "scaling.botz":
		st.Scaling.BottomZ = v
	case "scaling.topscale":
		st.Scaling.TopScale = v
	case "scaling.botscale":
		st.Scaling.BottomScale = v
	}
}

func changeDrawing(b *stage.BGdef, name string, v float64) {
	yes, whole := v != 0, int(v)
	switch name {
	case "stageinfo.autoturn":
		b.AutoTurn = &yes
	case "stageinfo.resetbg":
		b.ResetBG = &yes
	case "stageinfo.xscale":
		b.XScale, b.XScaleZero, b.XScaleWritten = v, v == 0, false
	case "stageinfo.yscale":
		b.YScale, b.YScaleZero, b.YScaleWritten = v, v == 0, false
	case "stageinfo.zoffset":
		b.ZOffset, b.ResolvedZOffset = whole, whole
	case "stageinfo.zoffsetlink":
		b.ZOffsetLink = &whole
	}
}

func changeImage(image *stage.FighterImage, name string, values []float64) {
	v := values[0]
	switch name {
	case "intensity":
		image.Intensity = min(max(int(v), 0), 255)
	case "color":
		var channels [3]int
		for i := range values {
			channels[i] = min(max(int(values[i]), 0), 255)
		}
		image.Color = stage.RGB{R: channels[0], G: channels[1], B: channels[2]}
	case "yscale":
		image.YScale = v
	case "ydelta":
		image.YDelta = v
	case "xshear":
		image.XShear = v
	case "fade.range":
		image.FadeEnd = int(v)
		if len(values) > 1 {
			image.FadeBegin = int(values[1])
		}
	case "offset":
		image.OffsetX = v
		if len(values) > 1 {
			image.OffsetY = values[1]
		}
	}
}
