package core

import (
	"strconv"

	"github.com/openkakutou/engine/v2/match"
	"github.com/openkakutou/engine/v2/round"
	"github.com/openkakutou/game/native/internal/game"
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
	b = append(b, `],"cues":[`...)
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
	b = append(b, `],"layers":[`...)
	for i, e := range s.stage.Elements {
		if i > 0 {
			b = append(b, ',')
		}
		b = appendLayer(b, s.stage, e, m.Ticks())
	}
	return append(b, `]}`...)
}

// appendLayer writes element e's layer: [group, image] it shows ([-1, -1] when
// it shows nothing, the stage library's blank sprite), 1 when palette index 0
// is transparent, then a [shade, blend, weight] triple per drawing pass
// (game.LayerBlend).
func appendLayer(b []byte, st *stage.Stage, e stage.BGElement, ticks int) []byte {
	ref, ok := game.LayerSprite(st, e, ticks)
	if !ok {
		ref = stage.SpriteRef{Group: -1, Image: -1}
	}
	blend := game.LayerBlendOf(st, e, ticks)
	b = append(b, '[')
	b = strconv.AppendInt(b, int64(ref.Group), 10)
	b = append(b, ',')
	b = strconv.AppendInt(b, int64(ref.Image), 10)
	b = append(b, ',')
	masked := 0
	if blend.Masked {
		masked = 1
	}
	b = strconv.AppendInt(b, int64(masked), 10)
	for _, pass := range blend.Passes[:blend.Count] {
		b = append(b, ',')
		b = strconv.AppendInt(b, int64(pass.Shade), 10)
		b = append(b, ',')
		b = strconv.AppendInt(b, int64(pass.Blend), 10)
		b = append(b, ',')
		b = strconv.AppendFloat(b, float64(pass.Weight), 'g', -1, 32)
	}
	return append(b, ']')
}

// appendFighter writes the fighter in slot: its side and slot are
// 0 and 1 in a one-on-one match and tell the members of a team apart; sheet
// is the member whose character it is (Match.SheetOf), standby a Tag partner
// that waits out of the fight.
func (s *session) appendFighter(b []byte, i int) []byte {
	f := s.match.FighterState(i)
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
	b = appendFloat(b, f.Position.X)
	b = append(b, `,"y":`...)
	b = appendFloat(b, f.Position.Y)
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
