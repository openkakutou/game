package game

import (
	"github.com/openkakutou/engine/v2/match"
	"github.com/openkakutou/stage"
)

// StageDepth is how a stage draws what stands at one depth (Ikemen GO's z).
type StageDepth struct {
	// Scale is the size of the sprites, 1 at a stage that says nothing.
	Scale float64
	// Drop is how far down the view the depth is, in fighter units.
	Drop float64
	// Open is whether the stage's depth bounds are apart. Only then does the
	// depth move what stands there: down by Drop, and towards the camera's
	// middle by Scale. Otherwise Scale is about each thing's own feet.
	Open bool
}

// Plain reports a depth that changes nothing.
func (d StageDepth) Plain() bool { return d.Scale == 1 && !d.Open }

// StageDepths is the depth each slot fights at: its [PlayerInfo] pNstartz
// between topbound and botbound (char.go:7753, 10351-10365 @ 54d4148a), drawn
// by the [Scaling] in effect (system.go:2114-2146).
// shortcut: a fighter keeps its start's depth, the engine having no z axis; it
// neither walks in depth nor misses a blow by it.
func StageDepths(st *stage.Stage) [match.MaxPlayers]StageDepth {
	scaling := stage.ResolveScaling(*st)
	unit := FighterScale(st)
	top, bottom := st.StageBoundaries.TopBound*unit, st.StageBoundaries.BottomBound*unit
	z := st.PlayerStartZ
	var depths [match.MaxPlayers]StageDepth
	for slot, start := range [match.MaxPlayers]int{z.P1, z.P2, z.P3, z.P4, z.P5, z.P6, z.P7, z.P8} {
		at := min(max(float64(start)*unit, top), bottom)
		depths[slot] = StageDepth{Scale: depthScale(scaling, at)}
		if top != bottom {
			depths[slot].Open, depths[slot].Drop = true, at*scaling.DepthToScreen
		}
	}
	return depths
}

// depthScale is the size at the depth z: topscale at topz and botscale at botz,
// carried on past them, 0 at the least (system.go:2114-2131).
func depthScale(s stage.Scaling, z float64) float64 {
	if s.TopZ == s.BottomZ {
		return 1
	}
	along := (z - s.TopZ) / (s.BottomZ - s.TopZ)
	return max(0, s.TopScale+along*(s.BottomScale-s.TopScale))
}
