package game

import (
	"github.com/openkakutou/character/air"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/match"
	"github.com/openkakutou/game/native/internal/model3d"
)

// CurrentFrame is the frame of animation animNo showing animTime ticks after
// it started, picked as the match logic picks it (evaluator.ElementAt, Ikemen
// GO's rules). It reports false when no animation with frames has that number.
func CurrentFrame(anims []air.Animation, animNo, animTime int) (air.Frame, bool) {
	for _, a := range anims {
		if a.Number != animNo || len(a.Frames) == 0 {
			continue
		}
		elem, _ := evaluator.ElementAt(a, animTime)
		return a.Frames[elem], true
	}
	return air.Frame{}, false
}

// AnimFrame is the frame a fighter's animation shows: a thrown fighter may
// show its thrower's animation, so it is looked up among the animations of
// a.Owner's character. It reports false when that character has none such.
func (m *Match) AnimFrame(a Anim) (air.Frame, bool) {
	return CurrentFrame(m.fighterAnims[a.Owner], a.No, a.Time)
}

// ShownTime is the time of the animation of a projectile the tick draws, given
// the time its counter reads at the tick's end: Ikemen GO sets the draw index, then steps the
// element (Animation.Action, anim.go:923-932), so what is drawn is the element
// of the tick before the step; one that has not stepped yet shows its first.
func ShownTime(elapsed int) int { return max(elapsed-1, 0) }

// DrawnAnim is the animation the fighter of slot is drawn with (the engine's
// Context.Drawn). The 3D body keeps the one it plays, Anim.
func (m *Match) DrawnAnim(slot int) Anim {
	return m.drawnAnim(slot, m.FighterContext(slot))
}

// drawnAnim is the animation the fighter or helper of ctx, on slot's side, is
// drawn with.
func (m *Match) drawnAnim(slot int, ctx *evaluator.Context) Anim {
	owner := slot
	if ctx.Drawn.FromOpponent {
		owner = m.opponentSlot(slot)
	}
	return Anim{No: ctx.Drawn.No, Time: ctx.Drawn.Time, Owner: owner}
}

// BodyKind is how a fighter's body is drawn this tick.
type BodyKind int

const (
	// BodySprite: a sprite frame, or no frame: drawn from the owner's sprites.
	BodySprite BodyKind = iota
	// BodyModel: a 3D frame, drawn from the owner's model with Body.Skin.
	BodyModel
	// BodyPlaceholder: a 3D frame the owner's model cannot show (no model, or
	// no such clip): the renderer draws its placeholder body.
	BodyPlaceholder
)

// Body is what a fighter's body is drawn from. Skin is the owner's skin
// matrices (model3d.Pose.Skin) and is reused by the next call that poses
// the same model.
type Body struct {
	Kind  BodyKind
	Model *model3d.Model
	Skin  []float32
}

// BodyOf is the body the fighter of slot shows: its frame's owner decides the
// model, as it decides the sprites (see AnimFrame). A 3D frame samples the
// owner's pose, allocating nothing.
func (m *Match) BodyOf(slot int) Body {
	anim := m.Anim[slot]
	fr, ok := m.AnimFrame(anim)
	if !ok || fr.Pose == nil {
		return Body{Kind: BodySprite}
	}
	owner := m.Fighter(anim.Owner)
	if owner == nil || owner.Model == nil {
		return Body{Kind: BodyPlaceholder}
	}
	clip, ok := owner.Model.Clip(fr.Pose.Clip)
	if !ok {
		return Body{Kind: BodyPlaceholder}
	}
	owner.pose.Sample(clip, fr.Pose.Tick)
	return Body{Kind: BodyModel, Model: owner.Model, Skin: owner.pose.Skin()}
}

// BodyPlacement is the matrix that puts body's model on the fighter of slot
// in the view (see model3d.Model.Placement): the fighter's position less the
// camera camX, over the ground line groundY, shifted by its Offset as sprites
// are, turned about the vertical axis when it faces left. Models are not
// scaled by [Size] nor by the ratio of a localcoord, as sprites are not by [Size]. The camera's zoom scales it as it
// scales a sprite: its place about the view's middle and the ground line
// pivotY the camera's height does not move, and its size. The stage's depth
// sizes and moves it before the camera does.
func (m *Match) BodyPlacement(slot int, body Body, groundY, camX, pivotY float64) [16]float32 {
	pos, off, _ := m.FighterSpot(slot)
	facing := 1
	if m.FighterState(slot).Facing == match.FacingLeft {
		facing = -1
	}
	x := ViewW/2 + pos.X + off[0] - camX
	y := groundY - pos.Y + off[1]
	depth := m.DepthOf(slot)
	x, y = depth.Place(x, y, [2]float64{x, y}, groundY)
	zoom := m.CameraZoom()
	return body.Model.PlacementZoomed(facing, ZoomPoint(x, ViewW/2, zoom), ZoomPoint(y, pivotY, zoom), zoom*depth.Scale*depth.Field)
}
