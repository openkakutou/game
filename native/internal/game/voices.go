package game

import (
	"slices"

	"github.com/openkakutou/character"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/match"
)

// voice is a fighter's sound that may still play: the match does not know when one ends, only what cuts it.
type voice struct {
	id    int64
	owner int // soundOwner of the char whose channel it plays on
	// channel is its PlaySnd channel, -1 for none.
	channel int
	mix     evaluator.SoundMix
	// place is the char its side follows, x where it was last, in the common space: it may be gone.
	place evaluator.TargetRef
	x     float64
	// played is where it is.
	played soundPosition
	// asked is how it was asked for: a SndPan changes mix and place.
	asked askedSound
}

type askedSound struct {
	sample soundSample
	mix    evaluator.SoundMix
	place  evaluator.TargetRef
}

// unmodified is a without what a ModifySnd changes: the volume, the speed and the priority.
func (a askedSound) unmodified() askedSound {
	a.mix.Volume, a.mix.FreqMul, a.mix.Priority = 0, 0, 0
	return a
}

// soundSample is a sound of one of the files a fighter plays from.
type soundSample struct {
	group, sample int
	common, goFx  bool
}

// VoiceGain is how the sound of the cue ID plays now: how loud on each side, 1 as it is in its file, 0 to 2, and the
// speed and the priority a ModifySnd may have changed (Cue.FreqMul, Cue.Priority).
type VoiceGain struct {
	ID          int64
	Left, Right float32
	FreqMul     float64
	Priority    int
}

// soundOwner tells apart the chars whose sounds have channels of their own: the player of a slot (helper 0) and each of
// its helpers.
func soundOwner(slot, helper int) int { return slot + match.MaxPlayers*helper }

// startVoice follows the sound e of the fighter in slot, and returns its cue.
func (m *Match) startVoice(slot int, e evaluator.SoundEvent) Cue {
	channel := e.Channel
	if channel < 0 || channel >= WavChannels {
		channel = -1
	}
	v := voice{owner: soundOwner(slot, e.From), channel: channel, mix: e.Mix, place: evaluator.TargetRef{Slot: slot, Serial: e.From}, x: e.X}
	if e.AtOther {
		v.place = e.At
	}
	v.asked = askedSound{sample: soundSample{e.Group, e.Sample, e.Common, e.GoFx}, mix: v.mix, place: v.place}
	v = m.follow(v, e)
	gain := m.gainOf(&v)
	return Cue{
		ID: v.id, Slot: slot, Owner: v.owner, Group: e.Group, Sample: e.Sample, Common: e.Common, GoFx: e.GoFx, Channel: channel, LowPriority: e.LowPriority,
		Priority: e.Mix.Priority, FreqMul: e.Mix.FreqMul, Plays: e.Mix.Plays, LoopStart: e.Mix.LoopStart, LoopEnd: e.Mix.LoopEnd, StartPosition: e.Mix.StartPosition,
		Left: gain.Left, Right: gain.Right,
	}
}

// follow gives v its id and adds it to the voices. The match does not know what the player still plays, so a sound asked
// for on a channel whose sound it may not cut is followed beside it; the same sound asked for again and again, as a
// state does at each tick, is the same voice. It takes the mix it is asked with when that changes: the engine gives a
// sound the ModifySnd of its tick (the fading birds of common/dizzy.zss).
// shortcut: asked for with the same mix, it keeps what an earlier ModifySnd made of it, even when it plays anew.
func (m *Match) follow(v voice, e evaluator.SoundEvent) voice {
	if v.channel >= 0 && e.LowPriority {
		same := slices.IndexFunc(m.voices, func(o voice) bool {
			return o.owner == v.owner && o.channel == v.channel && o.asked.unmodified() == v.asked.unmodified()
		})
		if same >= 0 {
			followed := &m.voices[same]
			if followed.played.over {
				followed.played = m.startOf(v)
			}
			if followed.asked != v.asked {
				v.id, v.played = followed.id, followed.played
				*followed = v
			}
			return *followed
		}
	}
	m.lastVoice++
	v.id = m.lastVoice
	if !m.hasSound(e, v) {
		return v
	}
	if v.channel >= 0 && !e.LowPriority {
		m.voices = slices.DeleteFunc(m.voices, func(o voice) bool {
			return o.owner == v.owner && o.channel == v.channel && v.mix.Priority >= o.mix.Priority
		})
	}
	v.played = m.startOf(v)
	if len(m.voices) >= WavChannels {
		m.forgetOne()
	}
	m.voices = append(m.voices, v)
	return v
}

// hasSound is whether the character has the sound e: one it has not cuts nothing.
// shortcut: a sound of the common file is taken to be there, the match does not hold that file.
func (m *Match) hasSound(e evaluator.SoundEvent, v voice) bool {
	if e.Common {
		return true
	}
	_, found := m.soundOf(v)
	return found
}

// soundOf is the sound v plays, false for one the match does not hold: a common one, or one that is not in its file.
func (m *Match) soundOf(v voice) (character.Sound, bool) {
	sample := v.asked.sample
	if sample.common {
		return character.Sound{}, false
	}
	if sample.goFx {
		return m.GoFx().FindSound(sample.group, sample.sample)
	}
	fighter := m.Fighter(v.owner % match.MaxPlayers)
	if fighter == nil {
		return character.Sound{}, false
	}
	return fighter.FindSound(sample.group, sample.sample)
}

// forgetOne forgets the oldest sound that ends by itself, or the oldest of all.
func (m *Match) forgetOne() {
	oldest := slices.IndexFunc(m.voices, func(v voice) bool { return v.mix.Plays >= 0 })
	if oldest < 0 {
		oldest = 0
	}
	m.voices = slices.Delete(m.voices, oldest, oldest+1)
}

// silence ends every sound, as Ikemen GO does when a round is over (clearAllSound, v1.0.0, system.go:4362).
func (m *Match) silence() {
	m.voices, m.voiceGains = m.voices[:0], m.voiceGains[:0]
	m.cues = m.cues[:0]
	if m.tick > 0 {
		m.cues = append(m.cues, Cue{Owner: noFighter, Channel: -1, Stop: true})
	}
}

// VoiceGains is how loud each sound that may still play is on each side, after the last tick. The slice is the match's.
func (m *Match) VoiceGains() []VoiceGain { return m.voiceGains }

// stepVoices finds the gains again: the fighters and the camera have moved.
func (m *Match) stepVoices() {
	m.voiceGains = m.voiceGains[:0]
	for i := range m.voices {
		m.voices[i].played.step(&m.voices[i].mix)
		m.voiceGains = append(m.voiceGains, m.gainOf(&m.voices[i]))
	}
}

// gainOf is SoundEffect.Stream's volumes (v1.0.0, sound.go:930-965): a sound's place on the screen, or its distance to
// the middle with an abspan, gives a side more of it.
func (m *Match) gainOf(v *voice) VoiceGain {
	if x, there := m.soundPlace(v.place); there {
		v.x = x
	}
	width := 2 * float64(m.cam.halfWidth) / float64(m.camState.Scale)
	fromRight := 0.5
	if width > 0 {
		if v.mix.AbsPan {
			fromRight = 0.5 - v.mix.Pan/width
		} else {
			fromRight = 0.5 + (float64(m.camState.X)-v.x-v.mix.Pan)/width
		}
	}
	volume := float64(v.mix.Volume) / 256
	side := func(share float64) float32 {
		panned := (share*panningRange + (100-panningRange)/2.0) / 100
		gain := volume * 2 * panned
		return float32(min(max(gain, 0), 2))
	}
	return VoiceGain{ID: v.id, Left: side(fromRight), Right: side(1 - fromRight), FreqMul: v.mix.FreqMul, Priority: v.mix.Priority}
}

// soundPlace is where the char at stands, in the common space; false once it is gone.
func (m *Match) soundPlace(at evaluator.TargetRef) (float64, bool) {
	if !m.Present(at.Slot) {
		return 0, false
	}
	rt := m.runtime(at.Slot)
	if at.Serial == 0 {
		return match.ToCommon(rt.Context.Position.X, rt.Context.Scl()), true
	}
	for i := range rt.Helpers {
		if h := &rt.Helpers[i]; h.Serial == at.Serial {
			return match.ToCommon(h.Context.Position.X, h.Context.Scl()), true
		}
	}
	return 0, false
}

// queueStops queues what ends or moves the sounds that play, before the sounds of the tick: the engine has already told
// those of the tick what a later StopSnd or SndPan does to them.
func (m *Match) queueStops() {
	for slot := range match.MaxPlayers {
		if !m.Present(slot) {
			continue
		}
		rt := m.runtime(slot)
		rt.EachSoundCuts(func(serial int, cuts evaluator.SoundCuts) { m.cutVoices(soundOwner(slot, serial), cuts) })
		for _, e := range rt.Context.Events {
			switch e.Type {
			case "StopSnd":
				m.queueStop(slot, e)
			case "SndPan":
				m.panVoices(soundOwner(slot, e.From), e)
			case "ModifySnd":
				m.modifyVoices(soundOwner(slot, e.From), e)
			}
		}
	}
}

// cutVoices stops the owner's sounds that end when it is hit or changes state.
func (m *Match) cutVoices(owner int, cuts evaluator.SoundCuts) {
	if !cuts.GotHit && !cuts.ChangedState {
		return
	}
	m.voices = slices.DeleteFunc(m.voices, func(v voice) bool {
		cut := v.owner == owner && (cuts.GotHit && v.mix.StopOnGetHit || cuts.ChangedState && v.mix.StopOnChangeState)
		if cut {
			m.cues = append(m.cues, Cue{ID: v.id, Owner: owner, Channel: v.channel, Stop: true})
		}
		return cut
	})
}

// queueStop queues a StopSnd of slot.
func (m *Match) queueStop(slot int, e evaluator.ControllerEvent) {
	channel, owner := eventChannel(e), soundOwner(slot, e.From)
	stop := Cue{Slot: slot, Owner: owner, Channel: channel, Stop: true}
	m.voices = slices.DeleteFunc(m.voices, func(v voice) bool { return stop.Stops(v.id, SoundSlot{Owner: v.owner, ChannelNo: v.channel}) })
	m.cues = append(m.cues, stop)
}

// panVoices is a SndPan: the owner's sounds on its channel, all of them for -1, go to another side, from its own
// place whoever they were heard from.
func (m *Match) panVoices(owner int, e evaluator.ControllerEvent) {
	channel := eventChannel(e)
	pan, abs := e.Param("pan").Values, false
	if v := e.Param("abspan").Values; len(v) > 0 {
		pan, abs = v, true
	}
	if len(pan) == 0 {
		return
	}
	for i := range m.voices {
		v := &m.voices[i]
		if v.owner == owner && (channel < 0 || v.channel == channel) {
			v.mix.Pan, v.mix.AbsPan = pan[0], abs
			v.place = evaluator.TargetRef{Slot: owner % match.MaxPlayers, Serial: e.From}
		}
	}
}

// modifyVoices is a ModifySnd: the owner's sounds on its channel, all of them for -1, take the volume, the speed and
// the priority it names (modifySnd.Run, v1.0.0, bytecode.go:13217-13350).
func (m *Match) modifyVoices(owner int, e evaluator.ControllerEvent) {
	channel := eventChannel(e)
	volume, speed, priority := e.Param("volume").Values, e.Param("freqmul").Values, e.Param("priority").Values
	for i := range m.voices {
		v := &m.voices[i]
		if v.owner != owner || (channel >= 0 && v.channel != channel) {
			continue
		}
		if len(volume) > 0 {
			v.mix.Volume = int(volume[0])
		}
		if len(speed) > 0 {
			v.mix.FreqMul = speed[0]
		}
		if len(priority) > 0 {
			v.mix.Priority = int(priority[0])
		}
	}
}

// eventChannel is the channel a StopSnd, a SndPan or a ModifySnd names, -1 without one.
func eventChannel(e evaluator.ControllerEvent) int {
	if v := e.Param("channel").Values; len(v) > 0 {
		return int(v[0])
	}
	return -1
}
