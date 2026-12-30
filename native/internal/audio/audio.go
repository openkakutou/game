// Package audio plays what the game package describes: the stage music, the
// fighters' PlaySnd effects, and the screenpack's menu music and sounds,
// through SDL2_mixer. Any audio failure means
// silence plus one logged warning, never a crash or a stall.
package audio

import (
	"fmt"
	"io"
	"io/fs"
	"log"
	"runtime"
	"sync/atomic"

	"github.com/openkakutou/character"
	"github.com/openkakutou/game/native/internal/game"
	"github.com/openkakutou/game/native/internal/musicloop"
	"github.com/openkakutou/game/native/internal/ui"
	"github.com/veandco/go-sdl2/mix"
	"github.com/veandco/go-sdl2/sdl"
)

const (
	sampleRate   = 44100
	mixChannels  = game.WavChannels // maximum simultaneous fighter effects, Ikemen GO's default: voices
	menuChannels = 4                // maximum simultaneous menu sounds: the mixer's channels
	// storyboardSheet is the sampleKey sheet of a storyboard's sounds, and
	// storyboardSlot the fighter a storyboard's sound plays for on the
	// fighters' channels: no match has either.
	storyboardSheet = -1
	storyboardSlot  = -1
)

// sampleKey identifies one character sample, or one common sample when
// common is true (sheet is then ignored); sheet is the member of the match
// the sample is from (see game.Match.SheetOf).
type sampleKey struct {
	sheet                 int
	group, sample         int
	common, goFx, lifebar bool
}

// Player owns the mixer. The zero value and a nil *Player are silent no-ops,
// as is a Player whose mixer could not be opened.
type Player struct {
	open  bool
	warnf func(format string, a ...any)
	// infof logs what loaded for the first time (menu music and sounds).
	infof func(format string, a ...any)
	// pack names the menu music and sounds; nil plays none.
	pack    *ui.Pack
	volumes game.Audio
	// menuMusic is what the menu music is, while menuPlaying: the screens
	// naming the same file keep it playing.
	menuMusic   ui.MenuMusic
	menuPlaying bool
	// menuFailed is a menu music that could not be loaded: it is not tried
	// again (nor warned about) until a match has come and gone.
	menuFailed   ui.Asset
	menuFailedOK bool
	// menuChunks are the pack's menu sounds, loaded on first use (a nil chunk
	// records a failed load, warned once); menuCues is the drained queue.
	menuChunks map[ui.Asset]*mix.Chunk
	menuCues   []game.MenuCue
	owner      *game.Match
	// storyboard is the storyboard whose music and sounds play, nil for none;
	// storyboardMusic is whether the music playing is its own, at the volume
	// storyboardVolume (0 to 1) of its track. The two slices are the drained
	// commands.
	storyboard       *game.StoryboardPlayer
	storyboardMusic  bool
	storyboardVolume float32
	storyboardTracks []game.StoryboardMusic
	storyboardSounds []game.StoryboardSound
	// demo is the title's demo match whose effects play, owner of no music.
	demo  *game.Match
	music *mix.Music
	// looped is whether the music playing is musicVoice's.
	looped     bool
	musicVoice voice
	// musicData is the music file's bytes, which the mixer streams from.
	musicData []byte
	samples   map[sampleKey]*sample // a nil sample records a failed load (warned once)
	cues      []game.Cue
	dropped   int // cues refused for lack of a free channel
	// slots mirrors the fighter channels 0..mixChannels-1 for RequestSlot;
	// started numbers the effects in play order.
	slots []game.SoundSlot
	// voices are what the fighter channels play, by channel.
	voices  [mixChannels]voice
	started int64
	// held is whether the voices wait for the pause menu.
	held atomic.Bool
	// sum and frames are mixVoices's, reused from one call to the next.
	sum    []float32
	frames []byte
	// loopRestarts counts the menu track's restarts from its loopStartMs.
	loopRestarts int
	// paused is set while the music and effects are held for the pause menu.
	paused bool
	// NoMusic keeps the stage music off (-nomusic); effects still play.
	NoMusic bool
}

// openAudio opens the mixer, replaceable so tests can exercise the failure path. No change of the format is allowed: SDL
// converts for a device of another rate or number of channels, as the voices count 44100 stereo frames a second.
var openAudio = func() error { return mix.OpenAudioDevice(sampleRate, mix.DEFAULT_FORMAT, 2, 2048, "", 0) }

// New opens the mixer. On failure it logs one warning and returns a silent Player.
func New() *Player {
	p := &Player{warnf: log.Printf, infof: log.Printf, samples: map[sampleKey]*sample{}, menuChunks: map[ui.Asset]*mix.Chunk{}}
	if err := mix.Init(mix.INIT_OGG | mix.INIT_MP3 | mix.INIT_FLAC); err != nil {
		p.warnf("audio: some music decoders are unavailable: %v", err)
	}
	hookVoices()
	if err := openAudio(); err != nil {
		p.warnf("audio: cannot open the mixer, playing without sound: %v", err)
		mix.Quit()
		return p
	}
	mix.AllocateChannels(menuChannels)
	p.setEffectsVolume(mix.MAX_VOLUME)
	p.musicVoice.volume.set(1)
	p.open = true
	heard.Store(p)
	return p
}

// SetPack gives the player the screenpack whose menu music and sounds it plays.
// Another pack than the one in use releases the old one's loaded sounds and
// stops its music (the next screen starts the new pack's).
func (p *Player) SetPack(pack *ui.Pack) {
	if p == nil || pack == p.pack {
		return
	}
	p.pack = pack
	p.freeMenuChunks()
	p.menuFailedOK = false
	if p.menuPlaying {
		p.stopMusic()
	}
}

// freeMenuChunks releases every loaded menu sound.
func (p *Player) freeMenuChunks() {
	for k, c := range p.menuChunks {
		if c != nil {
			c.Free()
		}
		delete(p.menuChunks, k)
	}
}

// SetVolumes applies the settings' volumes: the master multiplies the music
// and the effects volume, the menu sounds' among them.
func (p *Player) SetVolumes(a game.Audio) {
	if p == nil || !p.open {
		return
	}
	p.volumes = a
	p.setEffectsVolume(mixerVolume(a.Master, a.Effects))
	p.applyMusicVolume()
}

// setEffectsVolume sets the volume (0 to 128) of the menu sounds and of the fighters' voices.
func (p *Player) setEffectsVolume(v int) {
	mix.Volume(-1, v)
	for i := range p.voices {
		p.voices[i].volume.set(float32(v) / mix.MAX_VOLUME)
	}
}

// applyMusicVolume sets the music volume: master times music, and for the
// menu music times the screenpack's own volume for it.
func (p *Player) applyMusicVolume() {
	v := mixerVolume(p.volumes.Master, p.volumes.Music)
	if p.menuPlaying {
		v = int(float32(v) * p.menuMusic.Volume)
	}
	if p.storyboardMusic {
		v = int(float32(v) * p.storyboardVolume)
	}
	v = min(max(v, 0), mix.MAX_VOLUME)
	mix.VolumeMusic(v)
	p.musicVoice.volume.set(float32(v) / mix.MAX_VOLUME)
}

// mixerVolume is the mixer's 0 to 128 volume of two percentages multiplied.
func mixerVolume(master, part int) int {
	return mix.MAX_VOLUME * master * part / 10000
}

// Driver names the SDL audio driver in use, or "off" when the mixer is not open.
func (p *Player) Driver() string {
	if p == nil || !p.open {
		return "off"
	}
	return sdl.GetCurrentAudioDriver()
}

// Update applies one frame: it starts or stops the music when the match owner
// changes, then plays the owner's pending effects.
func (p *Player) Update(f *game.Flow) {
	if p == nil || !p.open {
		return
	}
	next, path, changed := game.MusicChange(p.owner, f)
	if changed {
		p.stopAll()
		p.menuFailedOK = false
		p.owner = next
		if path != "" && !p.NoMusic {
			p.startMusic(f.FS, path)
		}
	}
	p.playMenuCues(f)
	if demo := f.DemoMatch(); demo != p.demo {
		// Another demo, or none: like a match of its own, it leaves no effect
		// playing nor sound cached for the next one's fighters.
		p.endVoices()
		p.freeSamples()
		p.demo = demo
	}
	if p.owner == nil {
		p.playStoryboard(f)
		// A storyboard leaves the music to its own commands: stopmusic and
		// its scenes' bgm (storyboard.go:674-677 @ 54d4148a).
		if f.Screen != game.ScreenStoryboard {
			_, _, menu := f.Music()
			p.syncMenuMusic(menu)
		}
		// A demo's fight is heard without its music (fight.playbgm = 0).
		if m := f.DemoMatch(); m != nil {
			p.playCues(f, m)
		}
		return
	}
	p.holdForPause(f.Paused)
	p.playCues(f, p.owner)
}

// playCues plays the pending effects of m.
func (p *Player) playCues(f *game.Flow, m *game.Match) {
	p.cues = m.DrainCues(p.cues)
	for _, c := range p.cues {
		if c.Stop {
			p.stopCue(c)
			continue
		}
		p.playCue(f, c)
	}
	p.stepVoices(m)
}

// holdForPause pauses the music and every playing effect when the pause menu
// opens, and resumes them where they were when it closes.
func (p *Player) holdForPause(paused bool) {
	if paused == p.paused {
		return
	}
	p.paused = paused
	p.held.Store(paused)
	if paused {
		mix.PauseMusic()
		mix.Pause(-1)
		return
	}
	mix.ResumeMusic()
	mix.Resume(-1)
}

func (p *Player) stopAll() {
	p.holdForPause(false)
	p.stopMusic()
	p.endVoices()
	p.freeSamples()
}

// stopMusic halts and frees the music, whoever owns it; effects play on.
func (p *Player) stopMusic() {
	p.menuPlaying = false
	p.storyboardMusic = false
	p.looped = false
	p.musicVoice.stop()
	p.applyMusicVolume()
	mix.HaltMusic()
	if p.music != nil {
		p.music.Free()
		p.music = nil
		p.musicData = nil
	}
}

func (p *Player) freeSamples() { clear(p.samples) }

func (p *Player) startMusic(fsys fs.FS, path string) {
	data, err := fs.ReadFile(fsys, path)
	if err != nil {
		p.warnf("audio: cannot load music %q: %v", path, err)
		return
	}
	p.playMusic(path, data, -1)
}

// playMusic loads a music file's bytes and plays it loops times (-1 for
// ever); any failure is one warning and silence.
func (p *Player) playMusic(path string, data []byte, loops int) {
	rw, err := sdl.RWFromMem(data)
	if err != nil {
		p.warnf("audio: cannot load music %q: %v", path, err)
		return
	}
	m, err := mix.LoadMUSRW(rw, 1) // the mixer frees rw with the music
	if err != nil {
		p.warnf("audio: cannot load music %q: %v", path, err)
		return
	}
	if err := m.Play(loops); err != nil {
		m.Free()
		p.warnf("audio: cannot play music %q: %v", path, err)
		return
	}
	p.music = m
	p.musicData = data
}

// syncMenuMusic makes the music the one the pack gives the menu screen: it
// starts a track when none plays or the screen names another file, lets a
// track go on when the new screen names the same file, and stops it when the
// screen has no music (music null) or there is no screen.
// A track with loopStartMs plays once, and restartLoop starts it again from
// that position each time it ends.
func (p *Player) syncMenuMusic(screen string) {
	want, ok := ui.MenuMusic{}, false
	if p.pack != nil && screen != "" && !p.NoMusic {
		want, ok = p.pack.Music(screen)
	}
	if !ok {
		if p.menuPlaying {
			p.stopMusic()
		}
		return
	}
	if p.menuFailedOK && p.menuFailed == want.Asset {
		return
	}
	if p.menuPlaying && p.menuMusic.Asset == want.Asset {
		if p.menuMusic != want {
			p.menuMusic = want
			p.applyMusicVolume()
		}
		p.restartLoop()
		return
	}
	p.stopMusic()
	data, err := p.readAsset(want.Asset)
	if err != nil {
		p.warnf("audio: cannot load music %q: %v", want.Asset.Path, err)
		p.menuFailed, p.menuFailedOK = want.Asset, true
		return
	}
	loops := -1
	if want.LoopStartMs > 0 {
		loops = 1 // restartLoop plays it again from loopStartMs
	}
	p.playMusic(want.Asset.Path, data, loops)
	if p.music == nil {
		p.menuFailed, p.menuFailedOK = want.Asset, true
		return
	}
	p.menuPlaying, p.menuMusic = true, want
	p.applyMusicVolume()
	p.infof("audio: menu music loaded: %s", want.Asset.Path)
}

// restartLoop plays the menu track again from its loopStartMs once it has
// ended (the format's loop point, screenpack docs/format.md "music").
func (p *Player) restartLoop() {
	if p.menuMusic.LoopStartMs <= 0 || p.music == nil || mix.PlayingMusic() {
		return
	}
	if err := p.music.FadeInPos(1, 0, float64(p.menuMusic.LoopStartMs)/1000); err != nil {
		p.warnf("audio: cannot loop music %q: %v", p.menuMusic.Asset.Path, err)
		p.menuMusic.LoopStartMs = 0 // warned once; the track stays silent
		return
	}
	p.loopRestarts++
}

// readAsset reads a pack file.
func (p *Player) readAsset(a ui.Asset) ([]byte, error) {
	file, err := p.pack.Open(a)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	return io.ReadAll(file)
}

// playMenuCues plays the menu sounds the flow queued, whatever screen is
// shown: each is the pack's file for that sound on that screen, loaded the
// first time it is heard.
func (p *Player) playMenuCues(f *game.Flow) {
	p.menuCues = f.DrainMenuCues(p.menuCues)
	if p.pack == nil {
		return
	}
	for _, c := range p.menuCues {
		asset, ok := p.pack.Sound(c.Screen, string(c.Sound))
		if !ok {
			continue
		}
		chunk, seen := p.menuChunks[asset]
		if !seen {
			chunk = p.loadMenuChunk(asset)
			p.menuChunks[asset] = chunk
		}
		if chunk == nil {
			continue
		}
		channel := mix.GroupAvailable(-1)
		if channel < 0 {
			channel = mix.GroupOldest(-1) // all busy: the oldest sound makes room
		}
		chunk.Play(channel, 0)
	}
}

func (p *Player) loadMenuChunk(asset ui.Asset) *mix.Chunk {
	data, err := p.readAsset(asset)
	if err != nil {
		p.warnf("audio: cannot load sound %q: %v", asset.Path, err)
		return nil
	}
	rw, err := sdl.RWFromMem(data)
	if err != nil {
		p.warnf("audio: cannot load sound %q: %v", asset.Path, err)
		return nil
	}
	chunk, err := mix.LoadWAVRW(rw, true)
	runtime.KeepAlive(data) // the RWops reads data until LoadWAVRW returns
	if err != nil {
		p.warnf("audio: cannot load sound %q: %v", asset.Path, err)
		return nil
	}
	p.infof("audio: menu sound loaded: %s", asset.Path)
	return chunk
}

func (p *Player) playCue(f *game.Flow, c game.Cue) {
	key := sampleKey{sheet: f.CueSheet(c), group: c.Group, sample: c.Sample, common: c.Common, goFx: c.GoFx, lifebar: c.Lifebar}
	if c.Common || c.GoFx {
		key.sheet = 0
	}
	found, seen := p.samples[key]
	if !seen {
		var err error
		found, err = loadSample(f, c)
		if err != nil {
			p.warnf("audio: skipping sound %d,%d of player %d: %v", c.Group, c.Sample, c.Slot+1, err)
		}
		p.samples[key] = found
	}
	if found == nil {
		return
	}
	channel := p.requestChannel(c)
	if channel < 0 {
		p.dropped++ // lowpriority on a busy channel, or nothing to cut
		return
	}
	looper := musicloop.New(found.pcm, sampleRate, musicloop.Options{
		Loop: c.Plays != 1, LoopCount: c.Plays, LoopStart: c.LoopStart, LoopEnd: c.LoopEnd,
		StartPosition: c.StartPosition, SourceRate: found.rate, FreqMul: float32(c.FreqMul),
	})
	p.voices[channel].play(c.ID, looper, c.Left, c.Right)
	p.started++
	p.slots[channel] = game.SoundSlot{Owner: c.Owner, ChannelNo: c.Channel, Playing: true, Priority: c.Priority, Started: p.started}
}

// stopCue ends the sounds the cue stops.
func (p *Player) stopCue(c game.Cue) {
	for i, s := range p.slots {
		if c.Stops(p.voices[i].id, s) {
			p.voices[i].stop()
		}
	}
}

// requestChannel returns the fighter channel the cue plays on, -1 to drop it
// (game.RequestSlot).
func (p *Player) requestChannel(c game.Cue) int {
	if p.slots == nil {
		p.slots = make([]game.SoundSlot, mixChannels)
		for i := range p.slots {
			p.slots[i].ChannelNo = -1
		}
	}
	for i := range p.slots {
		p.slots[i].Playing = p.voices[i].playing()
	}
	return game.RequestSlot(p.slots, c.Owner, c.Channel, c.Priority, c.LowPriority)
}

func loadSample(f *game.Flow, c game.Cue) (*sample, error) {
	snd, err := f.FindCueSound(c)
	if err != nil {
		return nil, err
	}
	return sampleOf(snd)
}

// chunkOf is the mixer chunk of a decoded sound.
func chunkOf(snd character.Sound) (*mix.Chunk, error) {
	wav := game.WAVBytes(snd)
	if wav == nil {
		return nil, fmt.Errorf("sample has no playable PCM")
	}
	return chunkFromWAV(wav)
}

// chunkFromWAV is the mixer chunk of a WAV file's bytes.
func chunkFromWAV(wav []byte) (*mix.Chunk, error) {
	rw, err := sdl.RWFromMem(wav)
	if err != nil {
		return nil, err
	}
	chunk, err := mix.LoadWAVRW(rw, true)
	runtime.KeepAlive(wav) // the RWops reads wav until LoadWAVRW returns
	return chunk, err
}

// Close stops everything and releases the mixer. It is safe to call twice.
func (p *Player) Close() {
	if p == nil || !p.open {
		return
	}
	p.stopAll()
	p.freeMenuChunks()
	mix.HaltChannel(-1)
	heard.CompareAndSwap(p, nil)
	p.owner = nil
	p.open = false
	mix.CloseAudio()
	mix.Quit()
}
