package game

import (
	"testing"

	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/lifebar/view"
)

// number is a parameter the engine evaluated.
func number(name string, values ...float64) evaluator.EventParam {
	return evaluator.EventParam{Name: name, Values: values}
}

func TestLifebarMessageOfFirstAttackIsForItsSideAtTheTickItCameAt(t *testing.T) {
	e := evaluator.ControllerEvent{Type: "LifebarAction", Params: []evaluator.EventParam{
		number("spr", 401, 0), number("top", 1), number("side", 2),
	}}
	side, msg, ok := LifebarMessage(e, 597)
	if !ok {
		t.Fatal("a message with a sprite was not converted")
	}
	if side != 1 {
		t.Errorf("side = %d, want index 1 (the event's side 2)", side)
	}
	want := view.Message{Start: 597, HasSprite: true, Sprite: [2]int{401, 0}, Refresh: view.RefreshReappear}
	if msg != want {
		t.Errorf("message = %+v, want %+v", msg, want)
	}
}

func TestLifebarMessageKeepsTheTextTimeAndRefreshOfTheController(t *testing.T) {
	e := evaluator.ControllerEvent{Type: "LifebarAction", Params: []evaluator.EventParam{
		{Name: "text", Raw: `"Round 1"`},
		number("time", 90), number("timemul", 2), number("top", 0), number("refreshtype", 1),
		number("anim", 7), number("side", 1),
	}}
	side, msg, ok := LifebarMessage(e, 10)
	if !ok || side != 0 {
		t.Fatalf("ok = %v side = %d, want true and 0", ok, side)
	}
	want := view.Message{
		Start: 10, Text: "Round 1", HasAnim: true, Anim: 7, NotTop: true,
		Time: 90, TimeMul: 2, Refresh: view.RefreshTimer,
	}
	if msg != want {
		t.Errorf("message = %+v, want %+v", msg, want)
	}
}

func TestLifebarMessageRefreshTypeZeroAddsAnother(t *testing.T) {
	e := evaluator.ControllerEvent{Type: "LifebarAction", Params: []evaluator.EventParam{
		number("spr", 402, 0), number("refreshtype", 0), number("side", 1),
	}}
	_, msg, _ := LifebarMessage(e, 0)
	if msg.Refresh != view.RefreshNone {
		t.Errorf("refresh = %v, want RefreshNone", msg.Refresh)
	}
}

func TestLifebarMessageIgnoresACommonAnimationAndOtherEvents(t *testing.T) {
	// An F-prefixed animation does not evaluate: it has no values, only its text.
	common := evaluator.ControllerEvent{Type: "LifebarAction", Params: []evaluator.EventParam{
		{Name: "anim", Raw: "F5"}, number("side", 1),
	}}
	if _, _, ok := LifebarMessage(common, 0); ok {
		t.Error("a message with only a common animation shows nothing, want not converted")
	}
	other := evaluator.ControllerEvent{Type: "EnvShake", Params: []evaluator.EventParam{number("side", 1)}}
	if _, _, ok := LifebarMessage(other, 0); ok {
		t.Error("an EnvShake was converted")
	}
}
