package audio

import (
	"bytes"
	"io/fs"
	"runtime"
	"sync/atomic"
	"unsafe"

	"github.com/openkakutou/character"
	"github.com/openkakutou/character/storyboard"
	"github.com/openkakutou/game/native/internal/game"
	"github.com/openkakutou/game/native/internal/musicloop"
	"github.com/veandco/go-sdl2/mix"
	"github.com/veandco/go-sdl2/sdl"
)

// playStoryboard plays what the storyboard of f has asked for since the last
// frame: its music commands, then its sounds. When the storyboard that played
// has ended, its last music commands are carried out (the stop of a storyboard
// with stopmusic, storyboard.go:1038 and 1062 @ 54d4148a) and its sounds are
// freed; its music otherwise goes on until the next screen's own takes over,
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

// playLooped decodes the track and plays it through a Looper on the music
// channel: the channel plays a silent chunk for ever and an effect replaces
// what it plays with the looper's frames (the mixer's music player cannot loop
// between sample positions). It reports false, after a warning, when the mixer
// cannot decode the file.
func (p *Player) playLooped(m game.StoryboardMusic, data []byte) bool {
	rw, err := sdl.RWFromMem(data)
	if err != nil {
		p.warnf("audio: cannot load music %q: %v", m.Path, err)
		return false
	}
	decoded, err := mix.LoadWAVRW(rw, true)
	runtime.KeepAlive(data) // the RWops reads data until LoadWAVRW returns
	if err != nil {
		p.warnf("audio: cannot decode music %q, playing it without its loop points: %v", m.Path, err)
		return false
	}
	pcm := chunkPCM(decoded)
	decoded.Free()
	if p.silence == nil && !p.loadSilence() {
		return false
	}
	t := m.Track
	p.feed.looper.Store(musicloop.New(pcm, sampleRate, musicloop.Options{
		Loop: t.Loop != 0, LoopCount: t.LoopCount, LoopStart: t.LoopStart, LoopEnd: t.LoopEnd,
		StartPosition: t.StartPosition, SourceRate: m.SampleRate, FreqMul: t.FreqMul,
	}))
	if err := mix.RegisterEffect(musicChannel, p.feed.fill, func(int) {}); err != nil {
		p.warnf("audio: cannot play music %q: %v", m.Path, err)
		p.feed.looper.Store(nil)
		return false
	}
	if _, err := p.silence.Play(musicChannel, -1); err != nil {
		p.warnf("audio: cannot play music %q: %v", m.Path, err)
		p.feed.looper.Store(nil)
		mix.HaltChannel(musicChannel) // takes the effect off
		return false
	}
	p.looped = true
	return true
}

// loadSilence loads the chunk the music channel plays under the looper, a
// second of silence, once.
func (p *Player) loadSilence() bool {
	wav := game.WAVBytes(character.Sound{SampleRate: sampleRate, Channels: 2, PCM: make([]int16, sampleRate*2)})
	chunk, err := chunkFromWAV(wav)
	if err != nil {
		p.warnf("audio: cannot play music through its looper: %v", err)
		return false
	}
	p.silence = chunk
	return true
}

// musicFeed hands the audio thread the looper to play: the effect on the
// music channel is registered for every track but one function value is kept.
type musicFeed struct {
	looper atomic.Pointer[musicloop.Looper]
}

// fill is the mixer's effect on the music channel: it replaces the silence with
// the looper's frames, or keeps silence once the track was stopped.
func (f *musicFeed) fill(_ int, stream []byte) {
	if l := f.looper.Load(); l != nil {
		l.Fill(stream)
		return
	}
	clear(stream)
}

// mixChunk mirrors the C struct Mix_Chunk, whose fields go-sdl2 does not
// expose.
type mixChunk struct {
	allocated int32
	buf       *uint8
	length    uint32
	volume    uint8
}

// chunkPCM is a copy of the frames the mixer decoded a chunk to (16-bit stereo
// at the mixer's rate), so the chunk can be freed while they play.
func chunkPCM(c *mix.Chunk) []byte {
	m := (*mixChunk)(unsafe.Pointer(c))
	return bytes.Clone(unsafe.Slice(m.buf, m.length))
}

// playStoryboardSound plays a sound of the storyboard's sound file on the
// fighters' channels, at the volume the sound's volumescale gives, panned and
// started at the sample the cue says.
func (p *Player) playStoryboardSound(s game.StoryboardSound) {
	key := chunkKey{sheet: storyboardSheet, group: s.Group, sample: s.Sample, start: s.StartPosition}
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
	volume, left, right := panMix(s.VolumeScale, s.Pan)
	chunk.Volume(volume)
	if _, err := chunk.Play(channel, 0); err != nil {
		p.dropped++
		return
	}
	if s.Pan != 0 {
		if err := mix.SetPanning(channel, left, right); err != nil {
			p.warnf("audio: cannot pan storyboard sound %d,%d: %v", s.Group, s.Sample, err)
		}
	}
	p.started++
	p.slots[channel] = game.SoundSlot{Fighter: storyboardSlot, ChannelNo: -1, Playing: true, Started: p.started}
}

// panMix is the chunk volume (0 to 128) and the left and right weights (0 to
// 255) of a sound at volumescale percent balanced by pan. Ikemen GO weighs the
// left by 1-pan and the right by 1+pan, which can raise a side over the sound's
// volume (soundPanner.Stream, sound.go:964-975 @ 54d4148a).
// shortcut: the mixer cannot raise a channel over the chunk's full volume, so
// the louder side is held to it and the quieter keeps its ratio; upgrade by
// mixing the sound in the looper's way.
func panMix(volumeScale int, pan float32) (volume int, left, right uint8) {
	leftGain, rightGain := 1-pan, 1+pan
	peak := max(leftGain, rightGain)
	volume = min(int(float32(mix.MAX_VOLUME*volumeScale/100)*peak), mix.MAX_VOLUME)
	return volume, uint8(255 * leftGain / peak), uint8(255 * rightGain / peak)
}

// loadStoryboardChunk is the chunk of the storyboard's sound s from its start
// position, nil (and one warning) when it cannot be played.
func (p *Player) loadStoryboardChunk(s game.StoryboardSound) *mix.Chunk {
	snd, ok := p.storyboard.FindSound(s.Group, s.Sample)
	if !ok {
		p.warnf("audio: skipping storyboard sound %d,%d: not in its sound file", s.Group, s.Sample)
		return nil
	}
	snd.PCM = snd.PCM[min(s.StartPosition*max(snd.Channels, 1), len(snd.PCM)):]
	chunk, err := chunkOf(snd)
	if err != nil {
		p.warnf("audio: skipping storyboard sound %d,%d: %v", s.Group, s.Sample, err)
		return nil
	}
	return chunk
}
