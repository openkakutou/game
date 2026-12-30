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

// ShownFrame is a frame as it is drawn at a tick: what the optional fields of its line and the Interpolate lines of its
// action make of it (Animation.UpdateSprite and UpdateInterpolation, v1.0.0, anim.go:706-782).
type ShownFrame struct {
	air.Frame
	// Offset is its X and Y.
	Offset [2]float64
	// Scale is its size, on top of the one of what shows it, and Angle its turn in degrees counter-clockwise, the
	// other way for one that faces left.
	Scale [2]float64
	Angle float64
	// Trans and Alpha are the trans type its blend stands for (FrameTrans) and its alphas.
	Trans string
	Alpha [2]int
	// blendMoves tells that Alpha is between two frames' alphas: the Blend written is no longer it. movingDst is then its
	// destination alpha before it is cut to a whole number.
	blendMoves bool
	movingDst  float64
}

// ShownFrameOf is CurrentFrame as it is drawn.
func ShownFrameOf(anims []air.Animation, animNo, animTime int) (ShownFrame, bool) {
	for i := range anims {
		a := &anims[i]
		if a.Number != animNo || len(a.Frames) == 0 {
			continue
		}
		elem, ticks := evaluator.ElementAt(*a, animTime)
		return shownAt(a, elem, ticks), true
	}
	return ShownFrame{}, false
}

// shownAt is the frame elem of a, ticks after it started to show.
// shortcut: a frame that subtracts (S) keeps its full weight when its blend moves, as SpriteBlend has no weight for it.
func shownAt(a *air.Animation, elem, ticks int) ShownFrame {
	fr := stillFrame(a.Frames[elem])
	if len(a.InterpolateOffset)+len(a.InterpolateScale)+len(a.InterpolateAngle)+len(a.InterpolateBlend) == 0 {
		return fr
	}
	moved := air.Interpolate(*a, elem, ticks)
	// Ikemen GO holds the offset of a frame with a flip negated, and draws it with a negative size.
	mirror := MirrorOf(match.FacingRight, fr.Flip)
	if mirror.H {
		moved.OffsetX = -moved.OffsetX
	}
	if mirror.V {
		moved.OffsetY = -moved.OffsetY
	}
	fr.Offset[0] += moved.OffsetX
	fr.Offset[1] += moved.OffsetY
	fr.Scale[0] += moved.ScaleX
	fr.Scale[1] += moved.ScaleY
	fr.Angle += moved.Angle
	src, dst, _ := fr.Alphas()
	if moved.Blended && (moved.SrcAlpha != float64(src) || moved.DstAlpha != float64(dst)) {
		fr.blendMoves, fr.movingDst = true, moved.DstAlpha
		fr.Alpha = [2]int{int(moved.SrcAlpha), int(moved.DstAlpha)}
		if fr.Trans == "" {
			fr.Trans = "addalpha"
		}
	}
	return fr
}

// stillFrame is fr with nothing that moves it.
func stillFrame(fr air.Frame) ShownFrame {
	shown := ShownFrame{Frame: fr, Offset: [2]float64{float64(fr.X), float64(fr.Y)}, Scale: [2]float64{1, 1}}
	if fr.XScale != nil {
		shown.Scale[0] = *fr.XScale
	}
	if fr.YScale != nil {
		shown.Scale[1] = *fr.YScale
	}
	if fr.Angle != nil {
		shown.Angle = *fr.Angle
	}
	shown.Trans, shown.Alpha = FrameTrans(string(fr.Blend))
	return shown
}

// shadowAlpha is how opaque its shadow is, 0 to 255: what its destination alpha leaves, cut to a whole number after the
// subtraction, in single precision (v1.0.0, anim.go:1575-1577).
func (f ShownFrame) shadowAlpha() int {
	if f.blendMoves {
		return int(255 - float32(f.movingDst))
	}
	return 255 - evaluator.FrameDstAlpha(f.Blend)
}

// Placement is where a sprite goes about the anchor of what shows it, in single precision as Ikemen GO places it, y down.
type Placement struct {
	// X and Y are its top left corner, W and H its size, below 0 for one turned over.
	X, Y, W, H float32
	// PivotX and PivotY are what it turns about: its axis (Animation.Draw, v1.0.0, anim.go:1016-1019), Angle degrees
	// counter-clockwise.
	PivotX, PivotY, Angle float32
	Mirror                Mirror
}

// SpriteSize is what placing a sprite needs of it: its size, the width its axis is mirrored in and its axis.
type SpriteSize struct {
	W, H, MirrorW, AxisX, AxisY int
}

// Place places the sprite of the frame, size, shown facing facing at the size scale and turned angle degrees; its offset is
// times offsetFix (AnimOffsetFix) and takes scale alone, not the frame's own scale (anim.go:950-951).
func (f ShownFrame) Place(size SpriteSize, facing match.Facing, scale [2]float64, angle float64, offsetFix [2]float64) Placement {
	turn := f.Angle
	pivotX := FrameOffset(f.Offset[0], offsetFix[0])
	if facing == match.FacingLeft {
		pivotX, turn = -pivotX, -turn
	}
	p := Placement{Angle: float32(angle + turn), Mirror: MirrorOf(facing, f.Flip)}
	p.PivotX = pivotX * float32(scale[0])
	p.PivotY = FrameOffset(f.Offset[1], offsetFix[1]) * float32(scale[1])
	if f.Scale[0] == 0 || f.Scale[1] == 0 {
		p.X, p.Y = p.PivotX, p.PivotY
		return p
	}
	kx, ky := float32(scale[0]*f.Scale[0]), float32(scale[1]*f.Scale[1])
	p.X = SpriteOffsetX(FrameOffset(f.Offset[0]/f.Scale[0], offsetFix[0]), size.MirrorW, size.AxisX, facing, p.Mirror) * kx
	p.Y = SpriteOffsetY(FrameOffset(f.Offset[1]/f.Scale[1], offsetFix[1]), size.H, size.AxisY, p.Mirror) * ky
	p.W, p.H = float32(size.W)*kx, float32(size.H)*ky
	return p
}

// AnimFrame is the frame a fighter's animation shows: a thrown fighter may
// show its thrower's animation, so it is looked up among the animations of
// a.Owner's character. It reports false when that character has none such.
func (m *Match) AnimFrame(a Anim) (ShownFrame, bool) {
	fr, ok := ShownFrameOf(m.fighterAnims[a.Owner], a.No, a.Time)
	fr.Group, fr.Image = a.Sprites.Shown(fr.Group, fr.Image)
	return fr, ok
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
	return Anim{No: ctx.Drawn.No, Time: ctx.Drawn.Time, Owner: owner, Sprites: ctx.SpriteRemaps}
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
