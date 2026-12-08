package audio

import (
	"io/fs"

	"github.com/openkakutou/game/native/internal/game"
	"github.com/veandco/go-sdl2/mix"
)

// playStoryboard plays what the storyboard of f has asked for since the last
// frame: its music commands, then its sounds. When the storyboard that played
// has ended, its last music commands are carried out (the stop of a storyboard
// with stopmusic, storyboard.go:1038 and 1062 @ 54d4148a) and its sounds are
// freed; its music otherwise goes on until the next screen's own takes over,
// as a menu's does. The music the storyboard started is looped for ever when
// its track loops, else played once; the track's own loop and start points are
// not applied.
// shortcut: loopstart, loopend, startposition and loopcount of a track, and
// the pan of a sound, are not applied; upgrade with the follow-up item.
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
// played, which Update would otherwise drop with it, and frees its sounds,
// which a match's or the next storyboard's would not.
func (p *Player) endStoryboard(f *game.Flow) {
	p.playStoryboardCommands(f)
	for k, c := range p.chunks {
		if k.sheet != storyboardSheet {
			continue
		}
		if c != nil {
			c.Free()
		}
		delete(p.chunks, k)
	}
}

// playStoryboardMusic stops the music and, unless the command only stops it
// or the music is off, plays the track's file.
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
	loops := 1
	if m.Track.Loop != 0 {
		loops = -1
	}
	p.playMusic(m.Path, data, loops)
	if p.music == nil {
		return
	}
	p.storyboardMusic, p.storyboardVolume = true, float32(m.Track.Volume)/100
	p.applyMusicVolume()
}

// playStoryboardSound plays a sound of the storyboard's sound file on the
// fighters' channels, at the volume the sound's volumescale gives.
func (p *Player) playStoryboardSound(s game.StoryboardSound) {
	key := chunkKey{sheet: storyboardSheet, group: s.Group, sample: s.Sample}
	chunk, seen := p.chunks[key]
	if !seen {
		chunk = p.loadStoryboardChunk(s)
		p.chunks[key] = chunk
	}
	if chunk == nil {
		return
	}
	channel := p.requestChannel(game.Cue{Slot: storyboardSlot, Channel: -1})
	if channel < 0 {
		p.dropped++
		return
	}
	mix.HaltChannel(channel)
	chunk.Volume(mix.MAX_VOLUME * s.VolumeScale / 100)
	if _, err := chunk.Play(channel, 0); err != nil {
		p.dropped++
		return
	}
	p.started++
	p.slots[channel] = game.SoundSlot{Fighter: storyboardSlot, ChannelNo: -1, Playing: true, Started: p.started}
}

// loadStoryboardChunk is the chunk of the storyboard's sound s, nil (and one
// warning) when it cannot be played.
func (p *Player) loadStoryboardChunk(s game.StoryboardSound) *mix.Chunk {
	snd, ok := p.storyboard.FindSound(s.Group, s.Sample)
	if !ok {
		p.warnf("audio: skipping storyboard sound %d,%d: not in its sound file", s.Group, s.Sample)
		return nil
	}
	chunk, err := chunkOf(snd)
	if err != nil {
		p.warnf("audio: skipping storyboard sound %d,%d: %v", s.Group, s.Sample, err)
		return nil
	}
	return chunk
}
