package game

import (
	"github.com/openkakutou/stage"
	"math"
	"testing"

	"github.com/openkakutou/engine/v2/evaluator"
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

// system.go:2986-2997 and 2651-2693: the KO slow motion counts slow.time in
// simulation ticks (the speed is chosen on the frame a tick ends), not in
// frames, so its 40 ticks at 0.25 easing back over the last 30 last 90 frames.
// The ticks are the ones Ikemen GO shows at the same frames of a recorded KO
// (SFZ3's lifebar, kung fu man mirror, KO decided by tick 405, one dump per
// drawn frame): 406 at the frame 405, 416 at 445, 432 at 485, 468 at 525.
func TestMatch_KOSlowMotionCountsItsTimeInTicks(t *testing.T) {
	m := &Match{Setup: Setup{Slow: SlowMotion{Time: 40, FadeTime: 30, Speed: 0.25}}}
	ticks := 0
	atFrame := map[int]int{}
	for frame := range 526 {
		if m.Advances() {
			ticks++
			if ticks == 405 {
				m.slowLeft = 40 // the KO is decided by this tick
			}
		}
		atFrame[frame] = ticks
	}
	want := map[int]int{405: 406, 445: 416, 485: 432, 525: 468}
	for frame, tick := range want {
		if got := atFrame[frame]; got != tick {
			t.Errorf("frame %d: tick %d, want %d", frame, got, tick)
		}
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
