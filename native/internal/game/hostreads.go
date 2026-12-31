package game

import (
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/match"
	"github.com/openkakutou/engine/v2/round"
	"github.com/openkakutou/lifebar/view"
)

// Around is what the match does not know by itself of the screens around it, for the characters that read it.
type Around struct {
	// Demo is a match of the attract mode, Endless one of a run whose rounds go on from fight to fight.
	Demo, Endless bool
	// LifebarCoord is the lifebar's own space.
	LifebarCoord [2]int
	// CallFightTime is the lifebar's callfight.time.
	CallFightTime int
	// Shows tells the calls of the lifebar on the screen.
	Shows struct{ Round, Fight, Finish, Win bool }
}

// tellAround gives the match what its characters read of the screens around it.
func (f *Flow) tellAround() {
	a := Around{Demo: f.inDemo, Endless: f.isEndless()}
	if f.Lifebar != nil {
		a.LifebarCoord, a.CallFightTime = f.Lifebar.Localcoord, f.Lifebar.Round.CallFightTime
	}
	for _, shown := range f.announcer.Calls() {
		switch shown.Call {
		case view.CallNone:
		case view.CallRound:
			a.Shows.Round = true
		case view.CallFight:
			a.Shows.Fight = true
		case view.CallKO, view.CallDKO, view.CallTO:
			a.Shows.Finish = true
		default:
			a.Shows.Win = true
		}
	}
	f.Match.Around = a
}

// hostReads is the match as the characters' triggers read it (evaluator.HostReads), its values in v1.0.0,
// bytecode.go:3586-3630, 3700-3798 and 4050-4106.
type hostReads struct{ m *Match }

// Number is 0 for what the game has nothing of.
// shortcut: these stay 0: the sticks of a pad (Analog), the music's length, position, volume and loop
// points, which only the audio knows, IsHost, for a game not played online, the motif's own settings (MotifVar), and the life and the music kept from fight to fight; upgrade when a
// character needs one.
func (h hostReads) Number(trigger, variable string, _ evaluator.TargetRef) evaluator.Value {
	switch trigger {
	case "introstate":
		return h.clockNumber(func() int { return h.m.clock().IntroState() })
	case "outrostate":
		return h.clockNumber(func() int { return h.m.clock().OutroState() })
	case "gamevar":
		return h.gameVar(variable)
	case "fightscreenvar":
		return hostInt(h.fightScreenVar(variable))
	case "fightscreenstate":
		return hostBool(h.shows(variable))
	case "motifstate":
		return hostBool(variable == "demo" && h.m.Around.Demo || variable == "dialogue" && h.m.dialogueActive())
	case "bgmvar":
		return hostInt(h.musicVar(variable))
	case "debugmode":
		if variable == "accel" {
			return hostFloat(1)
		}
	}
	return hostInt(0)
}

// clockNumber is read, 0 in training, which has no clock.
func (h hostReads) clockNumber(read func() int) evaluator.Value {
	if h.m.clock() == nil {
		return hostInt(0)
	}
	return hostInt(read())
}

func (h hostReads) gameVar(variable string) evaluator.Value {
	switch variable {
	case "introtime":
		return h.clockNumber(func() int { return max(h.m.clock().Intro(), 0) })
	case "outrotime":
		return h.clockNumber(func() int { return max(-h.m.clock().Intro(), 0) })
	case "slowtime":
		return hostInt(h.m.slowTime())
	case "persistrounds":
		return hostBool(h.m.Around.Endless)
	case "hidebars":
		return hostBool(h.m.BarsHidden())
	}
	return hostInt(0)
}

func (h hostReads) fightScreenVar(variable string) int {
	t := h.m.timings
	switch variable {
	case "info.localcoord.x":
		return h.m.Around.LifebarCoord[0]
	case "info.localcoord.y":
		return h.m.Around.LifebarCoord[1]
	case "round.ctrl.time":
		return t.CtrlTime
	case "round.over.hittime":
		if t.OverHitTime == 0 {
			return round.DefaultOverHitTime
		}
		return t.OverHitTime
	case "round.over.time":
		return t.OverTime
	case "round.over.waittime":
		return t.OverWaitTime
	case "round.over.wintime":
		return t.OverWinTime
	case "round.slow.time":
		return t.Slow.Time
	case "round.start.waittime":
		return t.StartWaitTime
	case "round.callfight.time":
		return h.m.Around.CallFightTime
	case "time.framespercount":
		return h.m.Setup.TicksPerCount()
	}
	return 0
}

func (h hostReads) shows(variable string) bool {
	switch shows := h.m.Around.Shows; variable {
	case "rounddisplay":
		return shows.Round
	case "fightdisplay":
		return shows.Fight
	case "kodisplay":
		return shows.Finish
	case "windisplay":
		return shows.Win
	}
	return false
}

func (h hostReads) musicVar(variable string) int {
	if variable == "loop" && h.m.stage.MusicFile != "" {
		return 1
	}
	return 0
}

// Text is the music's file as the stage writes it.
// shortcut: v1.0.0 has the path it found the file at, and the lifebar's name and author, which the lifebar library does
// not read, are empty; upgrade when a character compares one.
func (h hostReads) Text(trigger, variable string) string {
	if trigger == "bgmvar" && variable == "filename" {
		return h.m.stage.MusicFile
	}
	return ""
}

// Sound is a variable of the sound of a channel of the fighter, or of the first of its player's that plays (soundVar,
// v1.0.0, char.go:5817-5915).
func (h hostReads) Sound(fighter evaluator.TargetRef, channel int, variable string) (evaluator.Value, bool) {
	v := h.m.voiceOn(fighter, channel)
	if v == nil {
		return evaluator.Value{}, false
	}
	return soundVars[variable](v), true
}

// slowTime is what is left of the slow motion of the KO.
func (m *Match) slowTime() int {
	if m.team != nil {
		return m.team.SlowTime()
	}
	if m.runner == nil {
		return 0
	}
	return m.runner.SlowTime()
}

func (m *Match) voiceOn(fighter evaluator.TargetRef, channel int) *voice {
	for i := range m.voices {
		v := &m.voices[i]
		if v.played.over {
			continue
		}
		if channel < 0 && v.owner%match.MaxPlayers == fighter.Slot {
			return v
		}
		if channel >= 0 && v.channel == channel && v.owner == soundOwner(fighter.Slot, fighter.Serial) {
			return v
		}
	}
	return nil
}

var soundVars = map[string]func(v *voice) evaluator.Value{
	"group":         func(v *voice) evaluator.Value { return hostInt(v.asked.sample.group) },
	"number":        func(v *voice) evaluator.Value { return hostInt(v.asked.sample.sample) },
	"freqmul":       func(v *voice) evaluator.Value { return hostFloat(v.mix.FreqMul) },
	"isplaying":     func(*voice) evaluator.Value { return hostBool(true) },
	"length":        func(v *voice) evaluator.Value { return hostInt(v.played.length) },
	"loopcount":     func(v *voice) evaluator.Value { return hostInt(v.played.left) },
	"loopstart":     func(v *voice) evaluator.Value { return hostInt(v.played.loopStart(&v.mix)) },
	"loopend":       func(v *voice) evaluator.Value { return hostInt(v.played.loopEnd(&v.mix)) },
	"pan":           func(v *voice) evaluator.Value { return hostFloat(v.mix.Pan) },
	"position":      func(v *voice) evaluator.Value { return hostInt(int(v.played.at)) },
	"priority":      func(v *voice) evaluator.Value { return hostInt(v.mix.Priority) },
	"startposition": func(v *voice) evaluator.Value { return hostInt(v.mix.StartPosition) },
	"volumescale":   func(v *voice) evaluator.Value { return hostFloat(float64(v.mix.Volume) / 256 * 100) },
}

func hostInt(n int) evaluator.Value {
	return evaluator.Value{Kind: evaluator.KindInt, Number: float64(n)}
}

func hostFloat(n float64) evaluator.Value {
	return evaluator.Value{Kind: evaluator.KindFloat, Number: n}
}

func hostBool(b bool) evaluator.Value {
	v := evaluator.Value{Kind: evaluator.KindBool}
	if b {
		v.Number = 1
	}
	return v
}
