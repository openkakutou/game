package game

import (
	"strings"

	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/lifebar/view"
)

// LifebarMessage converts a LifebarAction event of the engine (a fighter loaded
// with LoadActionFighterProgramFS ran Ikemen GO's lifebarAction controller)
// into the message the lifebar library shows, with the index of the side it is
// for (0 or 1). tick is the lifebar's tick the controller ran at. ok is false
// for another event and for a message that shows nothing: no text, no sprite
// and no animation of the lifebar (a sound alone, or an F-prefixed animation of
// the common effects, which the engine leaves without values).
func LifebarMessage(e evaluator.ControllerEvent, tick int) (side int, msg view.Message, ok bool) {
	if e.Type != "LifebarAction" {
		return 0, view.Message{}, false
	}
	sideValues := e.Param("side").Values
	if len(sideValues) != 1 {
		return 0, view.Message{}, false
	}
	side = int(sideValues[0]) - 1
	msg.Start = tick
	msg.Text = strings.Trim(strings.TrimSpace(e.Param("text").Raw), `"`)
	spr := e.Param("spr").Values
	if len(spr) == 2 {
		msg.HasSprite = true
		msg.Sprite = [2]int{int(spr[0]), int(spr[1])}
	}
	anim := e.Param("anim").Values
	if len(anim) == 1 {
		msg.HasAnim = true
		msg.Anim = int(anim[0])
	}
	if msg.Text == "" && !msg.HasSprite && !msg.HasAnim {
		return 0, view.Message{}, false
	}
	top := e.Param("top").Values
	if len(top) == 1 && top[0] == 0 {
		msg.NotTop = true
	}
	time := e.Param("time").Values
	if len(time) == 1 {
		msg.Time = int(time[0])
	}
	timeMul := e.Param("timemul").Values
	if len(timeMul) == 1 {
		msg.TimeMul = timeMul[0]
	}
	msg.Refresh = refreshOf(e.Param("refreshtype").Values)
	return side, msg, true
}

// refreshOf is the controller's refreshtype: 0 adds another, 1 takes the new
// time where it is, 2 (the default when not written) comes in again.
func refreshOf(values []float64) view.Refresh {
	if len(values) != 1 {
		return view.RefreshReappear
	}
	switch values[0] {
	case 0:
		return view.RefreshNone
	case 1:
		return view.RefreshTimer
	}
	return view.RefreshReappear
}

// addMessage keeps a LifebarAction event of this tick for the side it is for.
func (m *Match) addMessage(e evaluator.ControllerEvent) {
	side, msg, ok := LifebarMessage(e, m.tick)
	if !ok || side < 0 || side > 1 {
		return
	}
	m.messages[side] = append(m.messages[side], msg)
}

// Messages are the lifebar's action messages side has shown this round, in the
// order they came (view.State.Messages): the lists start empty with each round.
func (m *Match) Messages(side int) []view.Message { return m.messages[side] }
