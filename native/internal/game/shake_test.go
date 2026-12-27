package game

import (
	"github.com/openkakutou/stage"
	"math"
	"testing"

	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/match"
)

func shakeEvent(params ...evaluator.EventParam) evaluator.ControllerEvent {
	return evaluator.ControllerEvent{Type: "EnvShake", Params: params}
}

func val(name string, v float64) evaluator.EventParam {
	return evaluator.EventParam{Name: name, Values: []float64{v}}
}

// system.go:7015-7058: ampl * sin(phase + freq * elapsed), for time ticks.
func TestShake_FollowsIkemenGOsSine(t *testing.T) {
	var s Shake
	s.Start(shakeEvent(val("time", 3), val("freq", 90), val("ampl", 4)))
	var got []float64
	for range 4 {
		s.Step()
		got = append(got, math.Round(s.Offset()*1000)/1000)
	}
	// freq 90 starts at phase 90: 4 sin(90), 4 sin(180), 4 sin(270), then over.
	want := []float64{4, 0, -4, 0}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("offsets = %v, want %v", got, want)
		}
	}
}

func TestShake_DefaultsAndMul(t *testing.T) {
	var s Shake
	s.Start(shakeEvent(val("time", 10)))
	if s.Freq != 60 || s.Ampl != -4 || s.Phase != 0 || s.Mul != 1 {
		t.Errorf("defaults = %+v", s)
	}
	s.Start(shakeEvent(val("time", 20), val("freq", 180), val("ampl", 8), val("mul", 0.5), val("phase", 90)))
	s.Step()
	s.Step()
	s.Step() // elapsed 2: one full cycle (360) passed, ampl halved
	if math.Abs(math.Abs(s.Offset())-4) > 1e-9 {
		t.Errorf("after a cycle offset = %v, want +-4", s.Offset())
	}
}

// envColor.Run (bytecode.go) and system.go:2888: an EnvColor fills the
// screen white for 1 tick unless told, then counts down; -1 holds.
func TestEnvColor_FillsForItsTime(t *testing.T) {
	var e EnvColor
	e.Start(evaluator.ControllerEvent{Type: "EnvColor"})
	if !e.Active() || e.Color != [3]int{255, 255, 255} || e.Under {
		t.Fatalf("default fill = %+v", e)
	}
	e.Step()
	if e.Active() {
		t.Error("a 1-tick fill still active")
	}
	e.Start(evaluator.ControllerEvent{Params: []evaluator.EventParam{{Name: "time", Values: []float64{-1}}, {Name: "value", Values: []float64{0, 0, 0}}, {Name: "under", Values: []float64{1}}}})
	for range 10 {
		e.Step()
	}
	if !e.Active() || !e.Under || e.Color != [3]int{} {
		t.Errorf("held black fill = %+v", e)
	}
}

// A 1280-wide stage's values are taken into the fighters' 320-wide space:
// its bounds shrink by 4 and the screen the fighters stay in is 320 wide
// less the margins, not 1280 (fighters off the view, found filming kfm on
// Training).
func TestNewMatch_AHighResolutionStageIsScaledToTheFighters(t *testing.T) {
	a, b := loadPair(t)
	st := closeStage()
	st.BGdef.LocalCoordWidth = 1280
	st.StageBoundaries = stage.StageBoundaries{Left: -1420, Right: 1420}
	m, err := NewMatch(a, b, st, Setup{Rounds: 1})
	if err != nil {
		t.Fatal(err)
	}
	if m.Bounds.Left != -355 || m.Bounds.Right != 355 {
		t.Errorf("bounds = %d..%d, want -355..355", m.Bounds.Left, m.Bounds.Right)
	}
	scr := m.Screen()
	if w := scr[1] - scr[0]; w > 320 || w < 280 {
		t.Errorf("screen width %v fighter units, want 320 less its margins", w)
	}
}

// EnvShake.update (v1.0.0, system.go:6728-6737): a decay multiplies the amplitude by the share of the time left,
// to that power.
func TestShake_DecayShrinksItWithTheTimeLeft(t *testing.T) {
	var s Shake
	s.Start(shakeEvent(val("time", 4), val("freq", 180), val("ampl", 8), val("phase", 90), val("decay", 1)))
	for i, want := range []float64{8, -6, 4, -2, 0} {
		s.Step()
		if math.Abs(s.Offset()-want) > 1e-9 {
			t.Errorf("tick %d: offset %v, want %v", i+1, s.Offset(), want)
		}
	}
}

// The shake of a hit is set after the tick's own is worked out (v1.0.0, system.go:2872, 2888): this tick keeps
// its offset, the next one has the first of the new shake.
func TestShake_AHitsShakeStartsOnTheNextTick(t *testing.T) {
	var s Shake
	s.Start(shakeEvent(val("time", 9), val("phase", 90), val("freq", 0), val("ampl", 3)))
	s.Step()
	s.StartNextTick(evaluator.ControllerEvent{Type: "HitEnvShake", Params: []evaluator.EventParam{val("time", 5), val("ampl", -6), val("freq", 90)}})
	if s.Offset() != 3 {
		t.Errorf("offset of the tick of the hit %v, want the 3 it had", s.Offset())
	}
	s.Step()
	if math.Abs(s.Offset()+6) > 1e-9 {
		t.Errorf("offset of the next tick %v, want -6", s.Offset())
	}
}

func TestMatch_AHitEnvShakeEventStartsAShake(t *testing.T) {
	m := &Match{}
	var events [match.MaxPlayers][]evaluator.ControllerEvent
	events[1] = []evaluator.ControllerEvent{{Type: "HitEnvShake", Params: []evaluator.EventParam{val("time", 5)}}}
	m.startHitShakes(events)
	if m.Shake.Time != 5 {
		t.Errorf("shake of %d ticks, want 5", m.Shake.Time)
	}
}
