package game

import (
	"testing"

	"github.com/openkakutou/character"
	engine "github.com/openkakutou/engine/v2"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/round"
)

func hostNumber(t *testing.T, m *Match, trigger, variable string) float64 {
	t.Helper()
	return hostReads{m}.Number(trigger, variable, evaluator.TargetRef{}).Number
}

func TestShake_WhatTheCharactersReadOfIt(t *testing.T) {
	var s Shake
	if got := *s.state(); got != evaluator.NoShake {
		t.Errorf("a still screen = %+v, want %+v", got, evaluator.NoShake)
	}
	s.Start(evaluator.ControllerEvent{Params: []evaluator.EventParam{{Name: "time", Values: []float64{2}}, {Name: "ampl", Values: []float64{9}}, {Name: "dir", Values: []float64{30}}}})
	s.Step()
	if got, want := *s.state(), (evaluator.ShakeState{Time: 1, Freq: 60, Ampl: 9, Dir: 30}); got != want {
		t.Errorf("a shake of 2 ticks after one = %+v, want %+v", got, want)
	}
	s.Step()
	s.Step()
	if got := *s.state(); got != evaluator.NoShake {
		t.Errorf("once it is over = %+v, want %+v", got, evaluator.NoShake)
	}
}

func TestHostReads_TheScreensAround(t *testing.T) {
	m := &Match{Setup: Setup{FramesPerCount: 30}, timings: round.Timings{CtrlTime: 40, OverTime: 210, CallTime: 80}}
	m.Around = Around{Demo: true, Endless: true, LifebarCoord: [2]int{640, 480}, CallFightTime: 60}
	m.Around.Shows.Fight = true
	for _, c := range []struct {
		trigger, variable string
		want              float64
	}{
		{"fightscreenvar", "round.ctrl.time", 40}, {"fightscreenvar", "round.over.time", 210}, {"fightscreenvar", "round.over.hittime", 10},
		{"fightscreenvar", "round.callfight.time", 60}, {"fightscreenvar", "time.framespercount", 30}, {"fightscreenvar", "info.localcoord.x", 640}, {"fightscreenvar", "info.localcoord.y", 480},
		{"fightscreenstate", "fightdisplay", 1}, {"fightscreenstate", "rounddisplay", 0}, {"fightscreenstate", "kodisplay", 0},
		{"motifstate", "demo", 1}, {"motifstate", "dialogue", 0}, {"motifstate", "menu", 0},
		{"gamevar", "persistrounds", 1}, {"gamevar", "introtime", 0}, {"introstate", "", 0}, {"debugmode", "accel", 1}, {"ishost", "", 0},
	} {
		if got := hostNumber(t, m, c.trigger, c.variable); got != c.want {
			t.Errorf("%s(%s) = %v, want %v", c.trigger, c.variable, got, c.want)
		}
	}
}

// A sound of 100 samples at 600 a second lasts ten ticks.
func soundingMatch(t *testing.T, mix evaluator.SoundMix) (*Match, *Fighter) {
	t.Helper()
	f := &Fighter{sounds: map[soundKey]character.Sound{{5, 1}: {Group: 5, Sample: 1, SampleRate: 600, Channels: 1, PCM: make([]int16, 100)}}}
	m := &Match{Setup: Setup{}}
	m.members[0] = []*Fighter{f}
	v := voice{channel: 2, mix: mix, asked: askedSound{sample: soundSample{group: 5, sample: 1}}}
	v.played = m.startOf(v)
	m.voices = append(m.voices, v)
	return m, f
}

func TestHostReads_ASoundPlaysForItsLength(t *testing.T) {
	m, _ := soundingMatch(t, evaluator.SoundMix{Volume: 256, FreqMul: 1})
	host := hostReads{m}
	step := func(n int) {
		for range n {
			m.voices[0].played.step(&m.voices[0].mix)
		}
	}
	step(9)
	position, plays := host.Sound(evaluator.TargetRef{}, 2, "position")
	if !plays || position.Number != 90 {
		t.Errorf("after 9 ticks: position %v, plays %v, want 90, true", position.Number, plays)
	}
	if v, _ := host.Sound(evaluator.TargetRef{}, -1, "group"); v.Number != 5 {
		t.Errorf("any channel: group %v, want 5", v.Number)
	}
	if _, other := host.Sound(evaluator.TargetRef{}, 3, "group"); other {
		t.Error("channel 3 plays something")
	}
	step(1)
	if _, still := host.Sound(evaluator.TargetRef{}, 2, "position"); still {
		t.Error("it still plays after its 10 ticks")
	}
}

func TestHostReads_ALoopingSoundGoesBack(t *testing.T) {
	m, _ := soundingMatch(t, evaluator.SoundMix{Volume: 256, FreqMul: 2, Plays: 2, LoopStart: 40})
	for range 5 {
		m.voices[0].played.step(&m.voices[0].mix)
	}
	host := hostReads{m}
	position, _ := host.Sound(evaluator.TargetRef{}, 2, "position")
	left, plays := host.Sound(evaluator.TargetRef{}, 2, "loopcount")
	if !plays || position.Number != 40 || left.Number != 0 {
		t.Errorf("after its first time: position %v, times left %v, plays %v, want 40, 0, true", position.Number, left.Number, plays)
	}
}

func TestHostReads_ALoopWithPointsOutOfTheSoundPlaysOn(t *testing.T) {
	for _, mix := range []evaluator.SoundMix{
		{Volume: 256, FreqMul: 1, Plays: -1, LoopStart: 60, LoopEnd: 30},
		{Volume: 256, FreqMul: 1, Plays: -1, LoopStart: 500},
	} {
		m, _ := soundingMatch(t, mix)
		for range 60 {
			m.voices[0].played.step(&m.voices[0].mix)
		}
		if _, plays := (hostReads{m}).Sound(evaluator.TargetRef{}, 2, "position"); !plays {
			t.Errorf("from %d to %d: over after 60 ticks", mix.LoopStart, mix.LoopEnd)
		}
	}
}

// A round of 3 ticks of wait and 2 of calls before the fight: v1.0.0, system.go:1839-1863.
func TestHostReads_TheStepsBeforeTheFight(t *testing.T) {
	clock := round.NewClock(round.Timings{StartWaitTime: 3, CtrlTime: 2})
	m := &Match{runner: &engine.RoundRunner{Clock: clock}}
	if before, left := hostNumber(t, m, "introstate", ""), hostNumber(t, m, "gamevar", "introtime"); before != round.IntroBefore || left != 6 {
		t.Errorf("as the round begins: step %v, %v ticks left, want %d and 6", before, left, round.IntroBefore)
	}
	if after, passed := hostNumber(t, m, "outrostate", ""), hostNumber(t, m, "gamevar", "outrotime"); after != round.OutroNone || passed != 0 {
		t.Errorf("as the round begins: step after the fight %v, %v ticks, want none", after, passed)
	}
}

// drawPal, v1.0.0, char.go:9506-9525.
func TestSheetPalettes_DrawPal(t *testing.T) {
	f := &Fighter{PaletteNo: 2}
	palettes := f.SheetPalettes(threeBanks(t))
	if first := palettes.FirstDrawPal(nil); first != [2]int{} {
		t.Errorf("the first palette without a remap = %v, want 0, 0", first)
	}
	remaps := evaluator.PalRemaps(nil).AfterRemapPal(palettes.numbers[0], palettes.numbers[1])
	if got := palettes.FirstDrawPal(remaps); got != palettes.numbers[1] {
		t.Errorf("the first palette remapped = %v, want %v", got, palettes.numbers[1])
	}
	for image, want := range [][2]int{{1, 1}, {1, 2}, {2, 1}} {
		if got := palettes.DrawPal(nil, 0, image); got != want {
			t.Errorf("sprite 0,%d without a remap = %v, want its own %v whatever the fighter wears", image, got, want)
		}
	}
	if got := palettes.DrawPal(nil, 9999, 0); got != [2]int{} {
		t.Errorf("a sprite the sheet has not = %v, want 0, 0", got)
	}
}
