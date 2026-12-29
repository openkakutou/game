package audio

import (
	"io/fs"
	"maps"

	"github.com/openkakutou/character/storyboard"
	"github.com/openkakutou/game/native/internal/game"
	"github.com/openkakutou/game/native/internal/musicloop"
)

// playStoryboard plays what the storyboard of f has asked for since the last
// frame: its music commands, then its sounds. When the storyboard that played
// has ended, its last music commands are carried out (the stop of a storyboard
// with stopmusic, storyboard.go:1038 and 1062 @ 54d4148a) and its sounds are
// forgotten, though the one that plays goes on, as in Ikemen GO; its music otherwise goes on until the next screen's own takes over,
// as a menu's does. The music a storyboard starts plays as its track says:
// looped, with its loop points, start position and speed.
func (p *Player) playStoryboard(f *game.Flow) {
	if f.Storyboard != p.storyboard {
		p.endStoryboard(f)
		p.storyboard = f.Storyboard
	}
	if p.storyboard == nil {
		return
	}
	p.playStoryboardCommands(f)
	p.storyboardSounds = p.storyboard.DrainSounds(p.storyboardSounds)
	for _, sound := range p.storyboardSounds {
		p.playStoryboardSound(sound)
	}
}

// playStoryboardCommands carries out the music commands of the storyboard
// that were not carried out yet.
func (p *Player) playStoryboardCommands(f *game.Flow) {
	if p.storyboard == nil {
		return
	}
	p.storyboardTracks = p.storyboard.DrainMusic(p.storyboardTracks)
	for _, track := range p.storyboardTracks {
		p.playStoryboardMusic(f.FS, track)
	}
}

// endStoryboard carries out the last music commands of the storyboard that
// played, which Update would otherwise drop with it, and forgets its sounds,
// which a match's or the next storyboard's would not.
func (p *Player) endStoryboard(f *game.Flow) {
	p.playStoryboardCommands(f)
	maps.DeleteFunc(p.samples, func(k sampleKey, _ *sample) bool { return k.sheet == storyboardSheet })
}

// playStoryboardMusic stops the music and, unless the command only stops it
// or the music is off, plays the track's file as the track says. A file the
// mixer cannot decode plays without the track's loop points, start position
// and speed.
func (p *Player) playStoryboardMusic(fsys fs.FS, m game.StoryboardMusic) {
	p.stopMusic()
	if m.Stop || p.NoMusic {
		return
	}
	data, err := fs.ReadFile(fsys, m.Path)
	if err != nil {
		p.warnf("audio: cannot load music %q: %v", m.Path, err)
		return
	}
	if !needsLooper(m) || !p.playLooped(m, data) {
		p.playMusic(m.Path, data, plainLoops(m.Track))
	}
	if p.music == nil && !p.looped {
		return
	}
	p.storyboardMusic, p.storyboardVolume = true, float32(m.Track.Volume)/100
	p.applyMusicVolume()
}

// plainLoops is how many times the mixer plays a track that has no loop point,
// start position or speed (-1 for ever): the first play and the repeats of its
// loop count (Bgm.Open, sound.go:410-420 @ 54d4148a).
func plainLoops(t storyboard.Track) int {
	if t.Loop == 0 {
		return 1
	}
	if t.LoopCount < 0 {
		return -1
	}
	return max(t.LoopCount, 1)
}

// needsLooper is whether the track has what the mixer's own music player
// cannot do: a loop point or start position, which count samples of a file
// whose rate is known, or a speed.
func needsLooper(m game.StoryboardMusic) bool {
	t := m.Track
	counts := m.SampleRate > 0 && (t.LoopStart != 0 || t.LoopEnd != 0 || t.StartPosition != 0)
	return counts || (t.FreqMul > 0 && t.FreqMul != 1)
}

// playLooped decodes the track and plays it on the music channel's voice (the
// mixer's music player cannot loop between sample positions). It reports false,
// after a warning, when the mixer cannot decode the file.
func (p *Player) playLooped(m game.StoryboardMusic, data []byte) bool {
	decoded, err := chunkFromWAV(data)
	if err != nil {
		p.warnf("audio: cannot decode music %q, playing it without its loop points: %v", m.Path, err)
		return false
	}
	pcm := chunkPCM(decoded)
	decoded.Free()
	t := m.Track
	looper := musicloop.New(pcm, sampleRate, musicloop.Options{
		Loop: t.Loop != 0, LoopCount: t.LoopCount, LoopStart: t.LoopStart, LoopEnd: t.LoopEnd,
		StartPosition: t.StartPosition, SourceRate: m.SampleRate, FreqMul: t.FreqMul,
	})
	p.musicVoice.play(0, looper, 1, 1)
	p.looped = true
	return true
}

// playStoryboardSound plays a sound of the storyboard's sound file on the
// fighters' channels, at the volume the sound's volumescale gives, panned and
// started at the sample the cue says.
func (p *Player) playStoryboardSound(s game.StoryboardSound) {
	key := sampleKey{sheet: storyboardSheet, group: s.Group, sample: s.Sample}
	found, seen := p.samples[key]
	if !seen {
		found = p.loadStoryboardSample(s)
		p.samples[key] = found
	}
	if found == nil {
		return
	}
	channel := p.requestChannel(game.Cue{Owner: storyboardSlot, Channel: -1})
	if channel < 0 {
		p.dropped++
		return
	}
	looper := musicloop.New(found.pcm, sampleRate, musicloop.Options{StartPosition: s.StartPosition, SourceRate: found.rate})
	left, right := panGains(s.VolumeScale, s.Pan)
	p.voices[channel].play(0, looper, left, right)
	p.started++
	p.slots[channel] = game.SoundSlot{Owner: storyboardSlot, ChannelNo: -1, Playing: true, Started: p.started}
}

// panGains is how loud each side is of a sound at volumescale percent balanced
// by pan: Ikemen GO weighs the left by 1-pan and the right by 1+pan
// (soundPanner.Stream, sound.go:964-975 @ 54d4148a).
func panGains(volumeScale int, pan float32) (left, right float32) {
	volume := float32(volumeScale) / 100
	return volume * (1 - pan), volume * (1 + pan)
}

// loadStoryboardSample is the storyboard's sound s, nil (and one warning) when
// it cannot be played.
func (p *Player) loadStoryboardSample(s game.StoryboardSound) *sample {
	snd, ok := p.storyboard.FindSound(s.Group, s.Sample)
	if !ok {
		p.warnf("audio: skipping storyboard sound %d,%d: not in its sound file", s.Group, s.Sample)
		return nil
	}
	found, err := sampleOf(snd)
	if err != nil {
		p.warnf("audio: skipping storyboard sound %d,%d: %v", s.Group, s.Sample, err)
	}
	return found
}
