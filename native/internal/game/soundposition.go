package game

import "github.com/openkakutou/engine/v2/evaluator"

// soundPosition is where a sound that plays is, counted by the ticks of the match and not by the audio: a replay and a
// match without sound read the same.
type soundPosition struct {
	// at and length are in samples of the sound, rate how many of them a second has; a length of 0 is a sound the match
	// does not hold.
	at           float64
	length, rate int
	// left is how many times it goes back to the loop's start, -1 for ever.
	left int
	over bool
}

// startOf is the place v starts at.
// shortcut: a sound of the common file is not held by the match, SoundVar reads it as over; upgrade when a character
// waits for the end of one.
func (m *Match) startOf(v voice) soundPosition {
	sound, found := m.soundOf(v)
	if !found || sound.Channels <= 0 {
		return soundPosition{over: true}
	}
	left := v.mix.Plays
	if left > 0 {
		left--
	}
	return soundPosition{at: float64(v.mix.StartPosition), length: len(sound.PCM) / sound.Channels, rate: sound.SampleRate, left: left}
}

// loopStart is the sample a loop goes back to, the first for one out of the sound (newStreamLooper, v1.0.0,
// sound.go:232-245).
func (p *soundPosition) loopStart(mix *evaluator.SoundMix) int {
	if mix.LoopStart < 0 || mix.LoopStart >= p.length {
		return 0
	}
	return mix.LoopStart
}

// loopEnd is the sample a loop ends at, the end of the sound for one out of it or before the start.
func (p *soundPosition) loopEnd(mix *evaluator.SoundMix) int {
	if mix.LoopEnd <= p.loopStart(mix) || mix.LoopEnd > p.length {
		return p.length
	}
	return mix.LoopEnd
}

// step moves the sound on by a tick.
func (p *soundPosition) step(mix *evaluator.SoundMix) {
	if p.over {
		return
	}
	// A speed of 0, which only ModifySnd gives, holds the sound (SetFreqMul, v1.0.0, sound.go:1082-1087).
	p.at += float64(p.rate) * mix.FreqMul / TickRateHz
	end := float64(p.loopEnd(mix))
	if p.left != 0 && p.at >= end {
		if p.left > 0 {
			p.left--
		}
		p.at = float64(p.loopStart(mix)) + p.at - end
	}
	p.over = p.at >= float64(p.length)
}
