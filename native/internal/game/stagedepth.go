package game

import (
	"github.com/openkakutou/engine/v2/match"
	"github.com/openkakutou/stage"
)

// StageDepth is how a stage draws what stands at one depth (Ikemen GO's z).
type StageDepth struct {
	// Scale is the size of the sprites at the depth, 1 at a stage that says
	// nothing.
	Scale float64
	// Field is the size of the whole field, the stage's topscale whatever the
	// depth: Ikemen GO multiplies its camera's scale by it for all but the
	// stage's layers (camera.go:279, 332, system.go:3743-3840), on top of Scale.
	Field float64
	// Drop is how far down the view the depth is, in fighter units.
	Drop float64
	// Open is whether the stage's depth bounds are apart. Only then does the
	// depth move what stands there: down by Drop, and towards the camera's
	// middle by Scale. Otherwise Scale is about each thing's own feet.
	Open bool
}

// Plain reports a depth that changes nothing.
func (d StageDepth) Plain() bool { return d == StageDepth{Scale: 1, Field: 1} }

// OfEffect is the depth of an explod or a hit spark, which Scale sizes only on
// an open stage (char.go:2430-2433).
func (d StageDepth) OfEffect() StageDepth {
	if !d.Open {
		d.Scale = 1
	}
	return d
}

// Place is where the depth draws the point x, y of the view that belongs to a
// thing whose feet are at feet, the fighters' ground at the row ground.
func (d StageDepth) Place(x, y float64, feet [2]float64, ground float64) (float64, float64) {
	if d.Open {
		feet = [2]float64{ViewW / 2, ground}
	}
	x = feet[0] + (x-feet[0])*d.Scale
	y = feet[1] + (y-feet[1])*d.Scale + d.Drop
	return ViewW/2 + (x-ViewW/2)*d.Field, ground + (y-ground)*d.Field
}

// StageDepths is the depth each slot fights at: its [PlayerInfo] pNstartz
// between topbound and botbound (char.go:7753, 10351-10365 @ 54d4148a), drawn
// by the [Scaling] in effect (system.go:2114-2146), field being the camera's.
// shortcut: a fighter keeps its start's depth, the engine having no z axis; it
// neither walks in depth nor misses a blow by it.
func StageDepths(st *stage.Stage, z stage.PlayerStartZ, field float64) [match.MaxPlayers]StageDepth {
	scaling := st.Scaling
	unit := FighterScale(st)
	top, bottom := st.StageBoundaries.TopBound*unit, st.StageBoundaries.BottomBound*unit
	var depths [match.MaxPlayers]StageDepth
	for slot, start := range [match.MaxPlayers]int{z.P1, z.P2, z.P3, z.P4, z.P5, z.P6, z.P7, z.P8} {
		at := min(max(float64(start)*unit, top), bottom)
		depths[slot] = StageDepth{Scale: depthScale(scaling, at), Field: field}
		if top != bottom {
			depths[slot].Open, depths[slot].Drop = true, at*scaling.DepthToScreen
		}
	}
	return depths
}

// fieldScale is topscale. shortcut: 0 or less, which Ikemen GO divides by, is
// read as 1; no real stage writes it.
func fieldScale(s stage.Scaling) float64 {
	if s.TopScale <= 0 {
		return 1
	}
	return s.TopScale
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
