package game

import (
	"io/fs"
	"math"

	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/stage"
)

// stageInfoOf is what the characters read of the stage with StageVar and StageConst, in the stage's units (v1.0.0,
// bytecode.go:2755-2921, stage.go:980-1010 and camera.go:67-78 for the defaults).
func stageInfoOf(st *stage.Stage) *evaluator.StageInfo {
	info := &evaluator.StageInfo{Name: st.Name, DisplayName: st.DisplayName, Author: st.Author, LocalScl: FighterScale(st), Constants: st.Constants}
	if info.DisplayName == "" {
		info.DisplayName = info.Name
	}
	info.Numbers = map[string]float64{}
	mugen, ikemen := st.Versions()
	addVersions(info.Numbers, mugen, ikemen)
	addSettings(info.Numbers, st)
	return info
}

func addSettings(n map[string]float64, st *stage.Stage) {
	addCamera(n, st)
	addPlaces(n, st)
	addDrawing(n, st)
}

// ReadStageFiles completes what the match knows of its stage with its files: the versions they make it, and the shadow
// a MUGEN 1.1 stage has black. defPath is the stage's .def in fsys.
func (m *Match) ReadStageFiles(fsys fs.FS, defPath string) {
	mugen, ikemen := stageVersions(fsys, defPath, m.stage)
	addVersions(m.stageInfo.Numbers, mugen, ikemen)
	if Mugen11Stage(fsys, defPath, m.stage) {
		m.stage.Shadow.Color = stage.RGB{}
		addSettings(m.stageInfo.Numbers, m.stage)
	}
}

func addVersions(n map[string]float64, mugen [2]int, ikemen [3]int) {
	n["info.mugenversion.major"], n["info.mugenversion.minor"] = float64(mugen[0]), float64(mugen[1])
	n["info.ikemenversion.major"], n["info.ikemenversion.minor"], n["info.ikemenversion.patch"] = float64(ikemen[0]), float64(ikemen[1]), float64(ikemen[2])
}

func addCamera(n map[string]float64, st *stage.Stage) {
	b, zoom := st.BGdef, cameraZoom(st)
	n["camera.boundleft"], n["camera.boundright"] = float64(st.CameraBounds.Left), float64(st.CameraBounds.Right)
	n["camera.boundhigh"], n["camera.boundlow"] = float64(st.CameraBounds.High), float64(st.CameraBounds.Low)
	n["camera.autocenter"], n["camera.lowestcap"] = yesNo(b.AutoCenter), yesNo(b.LowestCap)
	n["camera.floortension"], n["camera.tension"] = float64(b.FloorTension), float64(b.Tension)
	n["camera.tensionvel"] = orDefault(b.TensionVel, 1)
	n["camera.verticalfollow"] = orDefault(b.VerticalFollow, stage.DefaultVerticalFollow)
	n["camera.yscrollspeed"] = orDefault(b.YScrollSpeed, stage.DefaultYScrollSpeed)
	n["camera.cuthigh"] = float64(b.CutHigh)
	n["camera.cutlow"] = math.MinInt32 // none: the camera works one out for itself
	if b.CutLow != nil {
		n["camera.cutlow"] = float64(*b.CutLow)
	}
	n["camera.ytension.enable"] = yesNo(b.TensionLow != nil)
	n["camera.tensionlow"], n["camera.tensionhigh"] = 0, float64(b.TensionHigh)
	if b.TensionLow != nil {
		n["camera.tensionlow"] = float64(*b.TensionLow)
	}
	n["camera.startzoom"], n["camera.zoomin"], n["camera.zoomout"] = zoom.StartZoom, zoom.ZoomIn, zoom.ZoomOut
	n["camera.zoomindelay"], n["camera.zoominspeed"], n["camera.zoomoutspeed"] = zoom.InDelay, zoom.InSpeed, zoom.OutSpeed
	scaling := st.Scaling
	n["scaling.topz"], n["scaling.botz"] = scaling.TopZ, scaling.BottomZ
	n["scaling.topscale"], n["scaling.botscale"] = scaling.TopScale, scaling.BottomScale
}

func addPlaces(n map[string]float64, st *stage.Stage) {
	bounds, starts := st.StageBoundaries, st.PlayerStarts.Players
	n["playerinfo.leftbound"], n["playerinfo.rightbound"] = float64(bounds.Left), float64(bounds.Right)
	n["playerinfo.topbound"], n["playerinfo.botbound"] = bounds.TopBound, bounds.BottomBound
	n["playerinfo.p1startx"], n["playerinfo.p1starty"] = float64(starts[0].X), float64(starts[0].Y)
	n["playerinfo.p2startx"], n["playerinfo.p2starty"] = float64(starts[1].X), float64(starts[1].Y)
	n["playerinfo.p1startz"], n["playerinfo.p2startz"] = float64(st.PlayerStartZ.P1), float64(st.PlayerStartZ.P2)
	n["playerinfo.p1facing"], n["playerinfo.p2facing"] = float64(starts[0].Facing), float64(starts[1].Facing)
	margins := screenMargins(st, stageWidth(st))
	n["bound.screenleft"], n["bound.screenright"] = margins[0], margins[1]
}

func addDrawing(n map[string]float64, st *stage.Stage) {
	b := st.BGdef
	n["stageinfo.autoturn"] = yesNo(b.AutoTurn == nil || *b.AutoTurn)
	n["stageinfo.resetbg"] = yesNo(b.ResetBG == nil || *b.ResetBG)
	n["stageinfo.localcoord.x"], n["stageinfo.localcoord.y"] = float64(b.LocalCoordWidth), float64(b.LocalCoordHeight)
	n["stageinfo.xscale"], n["stageinfo.yscale"] = b.DrawScale()
	n["stageinfo.zoffset"] = float64(b.ResolvedZOffset)
	n["stageinfo.zoffsetlink"] = -1
	if b.ZOffsetLink != nil {
		n["stageinfo.zoffsetlink"] = float64(*b.ZOffsetLink)
	}
	addImage(n, "shadow", st.Shadow)
	addImage(n, "reflection", st.Reflection.FighterImage)
}

func addImage(n map[string]float64, section string, image stage.FighterImage) {
	n[section+".intensity"] = float64(image.Intensity)
	n[section+".color.r"], n[section+".color.g"], n[section+".color.b"] = float64(image.Color.R), float64(image.Color.G), float64(image.Color.B)
	n[section+".yscale"], n[section+".ydelta"], n[section+".xshear"] = image.YScale, image.YDelta, image.XShear
	n[section+".fade.range.begin"], n[section+".fade.range.end"] = float64(image.FadeBegin), float64(image.FadeEnd)
	n[section+".offset.x"], n[section+".offset.y"] = image.OffsetX, image.OffsetY
}

func yesNo(yes bool) float64 {
	if yes {
		return 1
	}
	return 0
}

func orDefault(written *float64, absent float64) float64 {
	if written != nil {
		return *written
	}
	return absent
}
