package core

import (
	"bytes"
	"io/fs"
	"strconv"

	"github.com/openkakutou/character/air"
	"github.com/openkakutou/engine/v2/match"
	"github.com/openkakutou/engine/v2/round"
	"github.com/openkakutou/game/native/internal/game"
	"github.com/openkakutou/sff"
	"github.com/openkakutou/stage"
)

// appendSnapshot appends the match state to draw to b as a JSON object: a
// non-zero id adds it, and hud adds the once-per-match HUD values.
func (s *session) appendSnapshot(b []byte, id int, hud bool) []byte {
	m := s.match
	b = append(b, `{"ok":true`...)
	if id != 0 {
		b = appendInt(b, "id", id)
	}
	if hud {
		b = appendInt(b, "roundTimerTicks", s.roundTimerTicks)
		b = append(b, `,"roundsToWin":[`...)
		b = strconv.AppendInt(b, int64(s.roundsToWin[0]), 10)
		b = append(b, ',')
		b = strconv.AppendInt(b, int64(s.roundsToWin[1]), 10)
		b = append(b, ']')
		b = append(b, `,"stageScale":`...)
		b = appendFloat(b, s.scale)
		b = append(b, `,"stageShift":`...)
		b = appendFloat(b, s.shift)
		b = append(b, `,"groundY":`...)
		b = appendFloat(b, s.ground)
		b = appendInt(b, "matchGen", s.gen)
		b = append(b, `,"paused":`...)
		b = strconv.AppendBool(b, s.paused)
		b = append(b, `,"demo":`...)
		b = strconv.AppendBool(b, s.demo)
		b = append(b, `,"barsHidden":`...)
		b = strconv.AppendBool(b, s.barsHidden)
	}
	b = appendInt(b, "tick", m.Ticks())
	b = appendInt(b, "round", m.State.Round)
	b = appendInt(b, "timer", m.State.RoundTimer)
	b = append(b, `,"roundEnded":`...)
	b = strconv.AppendBool(b, m.RoundEnded())
	b = append(b, `,"outcome":"`...)
	b = append(b, outcomeName(m.LastRound.Outcome)...)
	// Who won the round just ended; -1 while fighting and for a draw.
	roundWinner := -1
	if m.LastRound.Outcome == round.OutcomeKO || m.LastRound.Outcome == round.OutcomeTimeout {
		roundWinner = int(m.LastRound.Winner)
	}
	b = append(b, `","over":`...)
	b = strconv.AppendBool(b, m.Over)
	winner := -1
	if m.Over {
		winner = int(m.Winner)
	}
	b = appendInt(b, "winner", winner)
	b = appendInt(b, "roundWinner", roundWinner)
	b = append(b, `,"wins":[`...)
	b = strconv.AppendInt(b, int64(m.Progress.Wins[0]), 10)
	b = append(b, ',')
	b = strconv.AppendInt(b, int64(m.Progress.Wins[1]), 10)
	b = append(b, `],"camX":`...)
	b = appendFloat(b, s.camX)
	b = append(b, `,"camY":`...)
	b = appendFloat(b, s.camY)
	b = append(b, `,"zoom":`...)
	b = appendFloat(b, s.zoom)
	b = append(b, `,"fighters":[`...)
	first := true
	for slot := range match.MaxPlayers {
		if !m.Present(slot) {
			continue
		}
		if !first {
			b = append(b, ',')
		}
		first = false
		b = s.appendFighter(b, slot)
	}
	b = append(b, `],"drawn":`...)
	b = s.appendDrawnList(b)
	b = append(b, `,"casts":`...)
	b = s.appendCasts(b)
	b = append(b, `,"cues":[`...)
	s.cues = m.DrainCues(s.cues)
	for i, cue := range s.cues {
		if i > 0 {
			b = append(b, ',')
		}
		b = append(b, '{')
		b = appendKey(b, "slot")
		b = strconv.AppendInt(b, int64(cue.Slot), 10)
		b = appendInt(b, "group", cue.Group)
		b = appendInt(b, "sample", cue.Sample)
		b = appendInt(b, "channel", cue.Channel)
		b = appendBool(b, "common", cue.Common)
		b = appendBool(b, "stop", cue.Stop)
		b = appendBool(b, "lowPriority", cue.LowPriority)
		b = appendBool(b, "lifebar", cue.Lifebar)
		b = append(b, '}')
	}
	b = append(b, `],"layers":{"behind":`...)
	b = s.appendLayers(b, false)
	b = append(b, `,"front":`...)
	b = s.appendLayers(b, true)
	return append(b, `}}`...)
}

// appendDrawnList writes what the page draws over the shadows, in the order
// the game core decides for both builds (game.Match.DrawOrder): the fighters,
// each as {"fighter":slot}, and the helpers and projectiles, each drawn like a
// fighter (appendDrawn).
// shortcut: the web draws no explod and no hit spark, which need the common
// fightfx sheet, a blend and a palette effect it does not have (item 098), and
// what is drawn before the shadows is drawn with the rest.
func (s *session) appendDrawnList(b []byte) []byte {
	s.drawn = s.match.DrawOrder(s.drawn)
	b = append(b, '[')
	first := true
	for _, d := range s.drawn {
		if d.Kind == game.DrawExplod || d.Kind == game.DrawSpark || d.Kind == game.DrawGhost {
			continue
		}
		if !first {
			b = append(b, ',')
		}
		first = false
		b = s.appendDrawn(b, d)
	}
	return append(b, ']')
}

// appendDrawn writes one thing drawn: {"fighter":slot}, or for a helper or a
// projectile the sheet whose sprites draw it, where it stands in the common
// space ("x" and "y"), the size its sprite is drawn at ("scale"), the way it
// faces and the frame its animation shows now (null when the sheet has no such
// animation).
func (s *session) appendDrawn(b []byte, d game.Drawn) []byte {
	if d.Kind == game.DrawFighter {
		b = append(b, `{"fighter":`...)
		b = strconv.AppendInt(b, int64(d.Slot), 10)
		return append(b, '}')
	}
	facing := 1
	if d.Facing == match.FacingLeft {
		facing = -1
	}
	b = append(b, `{"sheet":`...)
	b = strconv.AppendInt(b, int64(s.match.SheetOf(d.Slot)), 10)
	b = append(b, `,"x":`...)
	b = appendFloat(b, d.Pos.X)
	b = append(b, `,"y":`...)
	b = appendFloat(b, d.Pos.Y)
	b = append(b, `,"scale":[`...)
	b = appendFloat(b, d.Scale[0])
	b = append(b, ',')
	b = appendFloat(b, d.Scale[1])
	b = append(b, ']')
	b = appendInt(b, "facing", facing)
	fr, ok := s.match.AnimFrame(game.Anim{No: d.Anim, Time: d.AnimTime, Owner: d.Slot})
	b = appendFrame(b, fr, ok)
	return append(b, '}')
}

// appendCasts writes the shadows and reflections of the fighters in drawing
// order (game.Match.Casts): each is the array [kind, sheet, group, image, x0,
// y0, x1, y1, x2, y2, x3, y3, weight, red, green, blue, flags]. The kind is 0
// for a shadow and 1 for a reflection; the sheet, group and image give the
// sprite; the corners are where the texture's top left, top right, bottom
// right and bottom left corners land (x in the camera's space, y down from
// the fighters' ground line); the weight is a shadow's darkening or a
// reflection's opacity (0 to 1) and the colour the shadow's tint or the
// reflection's multiplier (0 to 1); the flags are 1 when a shadow's colour is
// also subtracted and 2 for a reflection drawn additively. A helper's is not
// written: the web draws no helper.
// shortcut: a reflection takes no PalFX on the web, which draws none.
func (s *session) appendCasts(b []byte) []byte {
	s.casts = s.match.Casts(s.casts)
	b = append(b, '[')
	first := true
	for _, c := range s.casts {
		if c.Helper {
			continue
		}
		if !first {
			b = append(b, ',')
		}
		first = false
		b = appendCast(b, s.match.SheetOf(c.Owner), c)
	}
	return append(b, ']')
}

func appendCast(b []byte, sheet int, c game.Cast) []byte {
	b = strconv.AppendInt(append(b, '['), int64(c.Kind), 10)
	b = appendCount(b, sheet)
	b = appendCount(b, c.Group)
	b = appendCount(b, c.Image)
	for _, p := range c.Corners {
		for _, v := range p {
			b = append(b, ',')
			b = appendFloat(b, v)
		}
	}
	b = append(b, ',')
	b = appendFloat(b, c.Weight)
	for _, v := range c.Colour {
		b = append(b, ',')
		b = appendFloat(b, v)
	}
	flags := 0
	if c.Subtracts {
		flags |= 1
	}
	if c.Additive {
		flags |= 2
	}
	b = appendCount(b, flags)
	return append(b, ']')
}

// newStageLayers places the elements of the flow's stage, whose sprites are
// the ones its sheet holds: a stage with no readable sheet draws no layer, as
// in the native game.
func newStageLayers(f *game.Flow) *game.StageLayers {
	layers := game.NewStageLayers(f.Stage)
	path := game.StageSpritePath(f.FS, f.StageDefPath, f.Stage)
	if path == "" {
		return layers
	}
	data, err := fs.ReadFile(f.FS, path)
	if err != nil {
		return layers
	}
	groups, err := sff.Load(bytes.NewReader(data))
	if err != nil {
		return layers
	}
	for _, g := range groups {
		for _, sp := range g.Sprites {
			layers.AddSprite(stage.SpriteRef{Group: sp.Group, Image: sp.Image}, sp.Width, sp.Height, sp.AxisX, sp.AxisY)
		}
	}
	return layers
}

// appendLayers writes the stage layers drawn behind the fighters, or in front
// of them, back to front, as the stage library places them at the match's tick
// (game.StageLayers): only the layers that are drawn. A layer is the array
// [group, image, masked, x, y, width, height, bottomX, bottomWidth, firstX,
// countX, stepX, bottomStepX, firstY, countY, stepY, clipX, clipY, clipW,
// clipH], then a [shade, blend, weight] triple per drawing pass. The sprite is
// the group and image of the stage's sheet and masked is 1 when palette index 0
// is transparent; shade is 0 sprite, 1 black, 2 grey and blend 0 normal, 1 add,
// 2 subtract (game.PassShade, game.Blend). The sprite is drawn countX times
// across and countY down from its first copy, one step further each; a negative
// width or height mirrors it, and a bottom edge that is not the top's makes a
// trapezoid (stage.BGPlacement).
func (s *session) appendLayers(b []byte, front bool) []byte {
	b = append(b, '[')
	if s.layers == nil {
		return append(b, ']')
	}
	indexes := s.layers.Behind()
	if front {
		indexes = s.layers.Front()
	}
	first := true
	for _, i := range indexes {
		ref, p, ok := s.layers.Placement(i)
		blend := s.layers.Blend(i)
		if !ok || blend.Count == 0 {
			continue
		}
		if !first {
			b = append(b, ',')
		}
		first = false
		b = appendLayer(b, ref, p, blend)
	}
	return append(b, ']')
}

func appendLayer(b []byte, ref stage.SpriteRef, p *stage.BGPlacement, blend game.LayerBlend) []byte {
	masked := 0
	if blend.Masked {
		masked = 1
	}
	b = append(b, '[')
	b = strconv.AppendInt(b, int64(ref.Group), 10)
	b = appendCount(b, ref.Image)
	b = appendCount(b, masked)
	for _, v := range [...]float64{p.X, p.Y, p.Width, p.Height, p.BottomX, p.BottomWidth} {
		b = append(b, ',')
		b = appendFloat(b, v)
	}
	b = appendCount(b, p.FirstX)
	b = appendCount(b, p.CountX)
	b = append(b, ',')
	b = appendFloat(b, p.StepX)
	b = append(b, ',')
	b = appendFloat(b, p.BottomStepX)
	b = appendCount(b, p.FirstY)
	b = appendCount(b, p.CountY)
	for _, v := range [...]float64{p.StepY, p.ClipX, p.ClipY, p.ClipW, p.ClipH} {
		b = append(b, ',')
		b = appendFloat(b, v)
	}
	for _, pass := range blend.Passes[:blend.Count] {
		b = appendCount(b, int(pass.Shade))
		b = appendCount(b, int(pass.Blend))
		b = append(b, ',')
		b = strconv.AppendFloat(b, float64(pass.Weight), 'g', -1, 32)
	}
	return append(b, ']')
}

// appendFighter writes the fighter in slot, where it stands in the common
// space ("x" and "y", its position times its ratio) and the size its sprites are
// drawn at along x and y ("scale", the character's size.xscale and size.yscale
// included), as the engine gives them (docs/localcoord.md): the
// page computes nothing. Its side and slot are
// 0 and 1 in a one-on-one match and tell the members of a team apart; sheet
// is the member whose character it is (Match.SheetOf), standby a Tag partner
// that waits out of the fight.
func (s *session) appendFighter(b []byte, i int) []byte {
	f := s.match.FighterState(i)
	pos, _, scale := s.match.FighterSpot(i)
	facing := 1
	if f.Facing == match.FacingLeft {
		facing = -1
	}
	b = append(b, `{"slot":`...)
	b = strconv.AppendInt(b, int64(i), 10)
	b = appendInt(b, "side", game.SideOfSlot(i))
	b = appendInt(b, "sheet", s.match.SheetOf(i))
	b = appendBool(b, "standby", s.match.Standby(i))
	b = append(b, `,"x":`...)
	b = appendFloat(b, pos.X)
	b = append(b, `,"y":`...)
	b = appendFloat(b, pos.Y)
	b = append(b, `,"scale":[`...)
	b = appendFloat(b, scale[0])
	b = append(b, ',')
	b = appendFloat(b, scale[1])
	b = append(b, ']')
	b = appendInt(b, "facing", facing)
	b = appendInt(b, "animOwner", int(s.match.Anim[i].Owner))
	b = s.appendAnimFrame(b, i)
	b = appendInt(b, "stateNo", f.StateNo)
	b = appendInt(b, "health", f.Health)
	b = appendInt(b, "power", f.Power)
	b = appendInt(b, "lifeMax", s.match.LifeMaxOf(i))
	b = appendInt(b, "powerMax", s.match.PowerMaxOf(i))
	return append(b, '}')
}

// appendAnimFrame writes `,"frame":{...}`: the frame the fighter's animation shows,
// from its owner's animations (a thrown fighter may show its thrower's), or
// null when the owner has no such animation.
func (s *session) appendAnimFrame(b []byte, i int) []byte {
	fr, ok := s.match.AnimFrame(s.match.Anim[i])
	return appendFrame(b, fr, ok)
}

// appendFrame writes `,"frame":{...}` for fr, or null when ok is false.
func appendFrame(b []byte, fr air.Frame, ok bool) []byte {
	b = append(b, `,"frame":`...)
	if !ok {
		return append(b, `null`...)
	}
	b = append(b, `{"group":`...)
	b = strconv.AppendInt(b, int64(fr.Group), 10)
	b = appendInt(b, "image", fr.Image)
	b = appendInt(b, "x", fr.X)
	b = appendInt(b, "y", fr.Y)
	b = append(b, `,"flip":`...)
	b = appendString(b, game.FlipToken(fr.Flip))
	b = append(b, `,"blend":`...)
	b = appendString(b, string(fr.Blend))
	if fr.Pose != nil {
		b = append(b, `,"pose":{"clip":`...)
		b = appendString(b, fr.Pose.Clip)
		b = appendInt(b, "tick", fr.Pose.Tick)
		b = append(b, '}')
	}
	return append(b, '}')
}

// appendKey writes `"key":` with no leading comma.
func appendKey(b []byte, key string) []byte {
	b = append(b, '"')
	b = append(b, key...)
	return append(b, '"', ':')
}

// appendInt writes `,"key":v`.
func appendInt(b []byte, key string, v int) []byte {
	b = append(b, ',')
	b = appendKey(b, key)
	return strconv.AppendInt(b, int64(v), 10)
}

// appendBool writes `,"key":v`.
func appendBool(b []byte, key string, v bool) []byte {
	b = append(b, ',')
	b = appendKey(b, key)
	return strconv.AppendBool(b, v)
}

// appendFloat writes v as a JSON number; a non-finite value (which JSON
// cannot carry) is written as 0.
func appendFloat(b []byte, v float64) []byte {
	if v != v || v > 1.7976931348623157e308 || v < -1.7976931348623157e308 {
		v = 0
	}
	return strconv.AppendFloat(b, v, 'f', -1, 64)
}

func outcomeName(o round.Outcome) string {
	switch o {
	case round.OutcomeKO:
		return "ko"
	case round.OutcomeDoubleKO:
		return "doubleKo"
	case round.OutcomeTimeout:
		return "timeout"
	case round.OutcomeTimeoutDraw:
		return "draw"
	default:
		return "none"
	}
}
