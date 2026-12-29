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
// Context.Drawn).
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

// Posed is a character's 3D model in a pose: the slot of the character whose model it is, the clip and the tick of the
// pose, and whether it is seen from behind, as a character facing left is.
type Posed struct {
	Owner      int
	Model      *model3d.Model
	Clip, Tick int
	Behind     bool
}

// Posed is what the 3D frame fr of an animation of owner's character shows, facing facing: the frame's owner decides the
// model, as it decides the frame. It reports false for a sprite frame, and for one the owner's model cannot show (no model,
// or no such clip).
func (m *Match) Posed(owner int, fr air.Frame, facing match.Facing) (Posed, bool) {
	fighter := m.Fighter(owner)
	if fr.Pose == nil || fighter == nil || fighter.Model == nil {
		return Posed{}, false
	}
	clip, known := fighter.Model.Clip(fr.Pose.Clip)
	if !known {
		return Posed{}, false
	}
	return Posed{Owner: owner, Model: fighter.Model, Clip: clip, Tick: fr.Pose.Tick, Behind: facing == match.FacingLeft}, true
}

// Skin is the joint matrices of p (model3d.Pose.Skin), reused by the next call for the same character: it allocates
// nothing.
func (m *Match) Skin(p Posed) []float32 {
	pose := m.Fighter(p.Owner).pose
	pose.Sample(p.Clip, p.Tick)
	return pose.Skin()
}

// ShowsBody reports a frame that has something to show: a sprite or a 3D pose.
func ShowsBody(fr air.Frame) bool { return fr.Pose != nil || !fr.IsBlank() }
