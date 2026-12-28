package game

import (
	"encoding/binary"
	"time"

	"github.com/openkakutou/character"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/match"
	sharedlifebar "github.com/openkakutou/lifebar"
)

// Cue is one sound effect the engine asked a fighter to play (PlaySnd).
type Cue struct {
	// Slot is the fighter that plays it: its side in a
	// one-on-one match, else 2*member+side.
	Slot          int
	Group, Sample int
	// Common is true for an F-prefixed PlaySnd: the sample is read from
	// common/common.snd, not from the character's own sounds.
	Common bool
	// Channel is PlaySnd's channel, -1 when absent; LowPriority keeps a busy
	// channel playing instead of cutting it (see RequestSlot).
	Channel     int
	LowPriority bool
	// Lifebar is a lifebar call's sound, read from its fight.snd.
	Lifebar bool
	// Stop is a StopSnd: halt Slot's sound on Channel, every fighter sound
	// for a Channel of -1, instead of playing one.
	Stop bool
}

// queueStops queues the StopSnd of the tick, before its sounds: the engine leaves out those a later StopSnd stopped, so
// the ones it tells all play (a voice that is cut for another one, in one tick).
func (m *Match) queueStops() {
	for slot := range match.MaxPlayers {
		if !m.Present(slot) {
			continue
		}
		for _, e := range m.runtime(slot).Context.Events {
			if e.Type == "StopSnd" {
				m.queueStop(slot, e)
			}
		}
	}
}

// queueStop queues a StopSnd of slot (channel, -1 for every fighter sound).
func (m *Match) queueStop(slot int, e evaluator.ControllerEvent) {
	channel := -1
	if v := e.Param("channel").Values; len(v) > 0 {
		channel = int(v[0])
	}
	m.cues = append(m.cues, Cue{Slot: slot, Channel: channel, Stop: true})
}

// QueueLifebarSound queues a lifebar call's sound (group, sample).
func (m *Match) QueueLifebarSound(ref sharedlifebar.SoundRef) {
	m.cues = append(m.cues, Cue{Group: ref.Group, Sample: ref.Number, Channel: -1, Lifebar: true})
}

// queueCues appends one tick's PlaySnd events, slot 0 first.
func (m *Match) queueCues(sounds [match.MaxPlayers][]evaluator.SoundEvent) {
	for slot, evs := range sounds {
		for _, e := range evs {
			m.cues = append(m.cues, Cue{Slot: slot, Group: e.Group, Sample: e.Sample, Common: e.Common, Channel: e.Channel, LowPriority: e.LowPriority})
		}
	}
}

// DrainCues returns dst truncated to length 0 followed by every pending cue,
// in the order they were produced, and empties the queue. It reuses dst's and
// the queue's capacity, so it does not allocate when nothing is pending.
func (m *Match) DrainCues(dst []Cue) []Cue {
	dst = append(dst[:0], m.cues...)
	m.cues = m.cues[:0]
	return dst
}

type soundKey struct{ group, sample int }

// soundTable indexes the sounds of groups by (group, sample).
func soundTable(groups []character.SoundGroup) map[soundKey]character.Sound {
	table := map[soundKey]character.Sound{}
	for _, g := range groups {
		for _, s := range g.Sounds {
			table[soundKey{s.Group, s.Sample}] = s
		}
	}
	return table
}

// playableSound returns the decoded sample of the table for (group, sample).
// It reports false for an unknown key, an empty PCM, or a sound that failed to
// decode.
func playableSound(table map[soundKey]character.Sound, group, sample int) (character.Sound, bool) {
	s, ok := table[soundKey{group, sample}]
	if !ok || len(s.PCM) == 0 || s.Error != "" {
		return character.Sound{}, false
	}
	return s, true
}

// FindSound returns the decoded sample for a PlaySnd (group, sample). It
// reports false for an unknown key, an empty PCM, or a sound that failed to
// decode. The character's sounds are decoded the first time they are asked
// for (character.LoadFSLazySounds), so the first play of a sound pays for it.
func (f *Fighter) FindSound(group, sample int) (character.Sound, bool) {
	key := soundKey{group, sample}
	if s, asked := f.sounds[key]; asked {
		return playableSound(map[soundKey]character.Sound{key: s}, group, sample)
	}
	if f.Char == nil {
		return character.Sound{}, false
	}
	s, _ := f.Char.Sound(group, sample)
	if f.sounds == nil {
		f.sounds = map[soundKey]character.Sound{}
	}
	f.sounds[key] = s
	return playableSound(f.sounds, group, sample)
}

// WarmSounds decodes some of the character's sounds that nothing has asked
// for yet, for about budget (at least one): the match calls it a little each
// tick, so a sound is already decoded when its first cue comes instead of
// being decoded in the tick that plays it. It returns how many are left.
func (f *Fighter) WarmSounds(budget time.Duration) int {
	if f.Char == nil {
		return 0
	}
	start := time.Now()
	for f.warmed < f.soundCount() {
		g, s := f.soundAt(f.warmed)
		f.warmed++
		f.Char.Sound(g, s)
		if time.Since(start) >= budget {
			break
		}
	}
	return f.soundCount() - f.warmed
}

// soundCount is how many sounds the character lists.
func (f *Fighter) soundCount() int {
	n := 0
	for _, g := range f.Char.Sounds {
		n += len(g.Sounds)
	}
	return n
}

// soundAt is the (group, sample) of the i-th sound the character lists.
func (f *Fighter) soundAt(i int) (group, sample int) {
	for _, g := range f.Char.Sounds {
		if i < len(g.Sounds) {
			return g.Sounds[i].Group, g.Sounds[i].Sample
		}
		i -= len(g.Sounds)
	}
	return 0, 0
}

// WAVBytes wraps a sound's 16-bit PCM in a canonical 44-byte RIFF/WAVE header.
// It returns nil when the sound has no PCM, no channel or no sample rate.
func WAVBytes(s character.Sound) []byte {
	if len(s.PCM) == 0 || s.Channels < 1 || s.SampleRate < 1 {
		return nil
	}
	dataLen := uint32(len(s.PCM) * 2)
	out := make([]byte, 44, 44+int(dataLen))
	le := binary.LittleEndian
	copy(out[0:], "RIFF")
	le.PutUint32(out[4:], 36+dataLen)
	copy(out[8:], "WAVEfmt ")
	le.PutUint32(out[16:], 16)
	le.PutUint16(out[20:], 1)
	le.PutUint16(out[22:], uint16(s.Channels))
	le.PutUint32(out[24:], uint32(s.SampleRate))
	le.PutUint32(out[28:], uint32(s.SampleRate*s.Channels*2))
	le.PutUint16(out[32:], uint16(s.Channels*2))
	le.PutUint16(out[34:], 16)
	copy(out[36:], "data")
	le.PutUint32(out[40:], dataLen)
	for _, v := range s.PCM {
		out = le.AppendUint16(out, uint16(v))
	}
	return out
}

// MatchOwnsMusic is true while the current match is the owner of the music, and
// so still on show: on the match and result screens, and under Options opened
// from the pause menu.
func (f *Flow) MatchOwnsMusic() bool {
	overPausedMatch := f.inOptions() && f.options.fromPause
	return (f.Screen == ScreenMatch || f.Screen == ScreenResult || overPausedMatch) && f.Match != nil
}

// Music reports who owns the music. The stage music belongs to the current
// match while the match or result screen is shown, or Options is open over
// the paused match: owner is the match and path the stage's music file
// (relative paths resolved beside the stage .def, then from the content root;
// "" when rejected or when there is none). On any other screen with a
// screenpack screen, menu names that screen, whose music (or silence) the
// pack decides; the error screen has none. Only one of owner and menu is set.
// While a storyboard plays (ScreenStoryboard) neither is: the storyboard owns
// the music through its own commands (StoryboardPlayer.DrainMusic), and the
// screens around it name theirs again when it ends.
func (f *Flow) Music() (path string, owner *Match, menu string) {
	if f.inDemo {
		// fight.playbgm = 0 and stopbgm = 0: no stage music, the title's goes on
		// (music.go:437 @ 54d4148a).
		return "", nil, "title"
	}
	if !f.MatchOwnsMusic() {
		if f.Screen == ScreenMatch || f.Screen == ScreenResult {
			return "", nil, ""
		}
		return "", nil, f.PackScreen()
	}
	if f.Stage == nil || f.Stage.MusicFile == "" {
		return "", f.Match, ""
	}
	// Memoized: Music runs every frame and path.Join allocates.
	if f.musicFrom != [2]string{f.StageDefPath, f.Stage.MusicFile} {
		f.musicFrom = [2]string{f.StageDefPath, f.Stage.MusicFile}
		f.musicPath = joinResolved(f.FS, stageBases(f.StageDefPath), f.Stage.MusicFile)
	}
	return f.musicPath, f.Match, ""
}

// MusicChange compares the current music owner with prev (pointer identity):
// changed means the player must stop and, if path is non-empty, start path.
func MusicChange(prev *Match, f *Flow) (next *Match, path string, changed bool) {
	path, next, _ = f.Music()
	return next, path, next != prev
}
