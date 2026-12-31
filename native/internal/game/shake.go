package game

import (
	"math"

	"github.com/openkakutou/engine/v2/evaluator"
)

// Shake is the screen shake of EnvShake (Ikemen GO v1.0.0, system.go:6670-
// 6764): Time ticks of a sine of Ampl at Freq degrees a tick from Phase, its
// amplitude multiplied by Mul each cycle and, with a Decay, by the share of the time left to
// that power (1 for the shake of a hit).
// shortcut: Dir is only kept for EnvShakeVar, and diradd is not read: the shake is vertical.
type Shake struct {
	Time, left             int
	Freq, Ampl, Phase, Mul float64
	Dir                    float64
	Decay                  float64
	offset                 float64
}

// Start begins the shake an EnvShake event asks for: time, freq (60), ampl
// (-4), phase (90 from a freq of 90, else 0), mul (1) and decay (0).
func (s *Shake) Start(e evaluator.ControllerEvent) {
	v := func(name string, def float64) float64 {
		if vs := e.Param(name).Values; len(vs) > 0 {
			return vs[0]
		}
		return def
	}
	*s = Shake{Time: int(v("time", 0)), Freq: v("freq", evaluator.NoShake.Freq), Ampl: v("ampl", evaluator.NoShake.Ampl), Mul: v("mul", 1), Decay: v("decay", 0), Dir: v("dir", 0)}
	s.Phase = 0
	if s.Freq >= 90 {
		s.Phase = 90
	}
	s.Phase = v("phase", s.Phase)
	s.left = s.Time
}

// StartNextTick begins a shake whose first offset is the next tick's: this tick keeps the one it has.
func (s *Shake) StartNextTick(e evaluator.ControllerEvent) {
	current := s.offset
	s.Start(e)
	s.offset = current
}

// state is what EnvShakeVar reads of the shake, which an EnvShake controller changes at once.
func (s *Shake) state() *evaluator.ShakeState {
	if s.Time <= 0 {
		still := evaluator.NoShake
		return &still
	}
	return &evaluator.ShakeState{Time: s.left, Freq: s.Freq, Ampl: s.Ampl, Dir: s.Dir}
}

// Step computes this tick's offset and counts the shake down (update).
func (s *Shake) Step() {
	if s.left <= 0 {
		*s = Shake{}
		return
	}
	elapsed := float64(s.Time - s.left)
	ampl := s.Ampl
	if s.Mul != 0 && s.Mul != 1 {
		ampl *= math.Pow(s.Mul, math.Floor(s.Freq*elapsed/360))
	}
	if s.Decay != 0 {
		ampl *= math.Pow(float64(s.left)/float64(s.Time), s.Decay)
	}
	s.offset = ampl * math.Sin((s.Phase+s.Freq*elapsed)*math.Pi/180)
	s.left--
}

// Offset is this tick's shake in stage units: the screen is drawn that far
// up (Ikemen GO subtracts it from the y of what it draws).
func (s *Shake) Offset() float64 { return s.offset }
