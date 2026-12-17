package audio

import (
	"encoding/binary"
	"os"
	"slices"
	"strings"
	"sync"
	"testing"
	"testing/fstest"
	"time"

	"github.com/openkakutou/character"
	"github.com/openkakutou/character/storyboard"
	"github.com/openkakutou/game/native/internal/game"
	"github.com/veandco/go-sdl2/mix"
)

// storyboardFlow is the title flow showing a storyboard whose one scene plays
// the stage fixture's music file at the given volume and a sound of the
// storyboard's own sound file on its first tick. The player is not ticked yet.
func storyboardFlow(t *testing.T, musicVolume, soundVolume int) *game.Flow {
	t.Helper()
	f := titleFlow(t)
	scene := storyboard.Scene{
		EndTime: 100, ClearColor: [3]int{-1, 0, 0},
		FadeIn: storyboard.Fade{Anim: -1}, FadeOut: storyboard.Fade{Anim: -1},
		Music:  []storyboard.Track{{File: "arena.wav", Loop: 1, Volume: musicVolume}},
		Sounds: []storyboard.Sound{{Value: [2]int{5, 0}, VolumeScale: soundVolume}},
	}
	file := &character.StoryboardFile{File: "intro.def", Dir: "stages", Storyboard: storyboard.Storyboard{Scenes: []storyboard.Scene{scene}}}
	files := character.StoryboardFiles{Sounds: []character.SoundGroup{{Index: 5, Sounds: []character.Sound{sine()}}}}
	f.Storyboard = game.NewStoryboardPlayer(file, files, os.DirFS(content), func(int) int { return 0 })
	f.Screen = game.ScreenStoryboard
	return f
}

func TestUpdate_AStoryboardPlaysItsMusicAtTheTracksVolumeAndItsSoundAtTheSoundsVolume(t *testing.T) {
	p, warns := newPlayer(t)
	p.SetVolumes(game.Audio{Master: 100, Music: 100, Effects: 100})
	f := storyboardFlow(t, 50, 25)
	f.Storyboard.Tick()
	p.Update(f)
	if !mix.PlayingMusic() {
		t.Fatalf("the storyboard's music is not playing; warnings %v", *warns)
	}
	// 128 x 100% x 100% x the track's 50%.
	if got := mix.VolumeMusic(-1); got != 64 {
		t.Errorf("music volume = %d, want 64", got)
	}
	if n := mix.Playing(-1); n != 1 {
		t.Fatalf("playing channels = %d, want the storyboard's one sound; warnings %v", n, *warns)
	}
	chunk := p.chunks[chunkKey{sheet: storyboardSheet, group: 5, sample: 0}]
	if chunk == nil {
		t.Fatal("the decoded sound must be cached")
	}
	// 128 x the sound's 25%.
	if got := chunk.Volume(-1); got != 32 {
		t.Errorf("sound volume = %d, want 32", got)
	}
}

// endedStoryboardFlow plays the storyboard of storyboardFlow to its end and
// shows the title again, the player having been heard once while it played.
func endedStoryboardFlow(t *testing.T, p *Player, stopMusic bool) *game.Flow {
	t.Helper()
	f := storyboardFlow(t, 100, 100)
	scene := &f.Storyboard.File.Storyboard.Scenes[0]
	scene.EndTime = 1
	f.Storyboard.File.Storyboard.SceneDef.StopMusic = stopMusic
	f.Storyboard.Tick()
	p.Update(f)
	for f.Storyboard.Active() {
		f.Storyboard.Tick()
	}
	f.Storyboard, f.Screen = nil, game.ScreenTitle
	p.Update(f)
	return f
}

func TestUpdate_AStoryboardThatEndedFreesItsSoundsAndLeavesItsMusicWhenStopmusicIsOff(t *testing.T) {
	p, _ := newPlayer(t)
	endedStoryboardFlow(t, p, false)
	if !mix.PlayingMusic() {
		t.Error("the storyboard's music stopped with it, though stopmusic is 0 (storyboard.go:1038 and 1062 @ 54d4148a stop it only with stopmusic)")
	}
	if len(p.chunks) != 0 {
		t.Errorf("%d sounds kept after the storyboard ended, want none", len(p.chunks))
	}
}

func TestUpdate_AStoryboardThatEndedStopsItsMusicWhenStopmusicIsOn(t *testing.T) {
	p, _ := newPlayer(t)
	endedStoryboardFlow(t, p, true)
	if mix.PlayingMusic() {
		t.Error("the storyboard's music goes on after it ended with stopmusic 1 (storyboard.go:1038 @ 54d4148a)")
	}
}

func TestUpdate_AStoryboardIsSilentWhenTheMusicIsOff(t *testing.T) {
	p, _ := newPlayer(t)
	p.NoMusic = true
	f := storyboardFlow(t, 100, 100)
	f.Storyboard.Tick()
	p.Update(f)
	if mix.PlayingMusic() {
		t.Error("music plays with -nomusic")
	}
	if mix.Playing(-1) != 1 {
		t.Error("the sound must still play with -nomusic")
	}
}

func TestUpdate_AStoryboardsTickWithNothingNewDoesNotAllocate(t *testing.T) {
	p, _ := newPlayer(t)
	f := storyboardFlow(t, 100, 100)
	f.Storyboard.Tick()
	p.Update(f)
	if n := testing.AllocsPerRun(50, func() { p.Update(f) }); n != 0 {
		t.Errorf("Update allocs = %v, want 0", n)
	}
}

func TestUpdate_AStoryboardWithoutStopmusicOrSceneMusicKeepsTheMenuMusic(t *testing.T) {
	p, _, _ := menuPlayer(t, builtInPack())
	p.Update(titleFlow(t))
	if !p.menuPlaying {
		t.Fatal("the menu music is not playing")
	}
	f := storyboardFlow(t, 100, 100)
	f.Storyboard.File.Storyboard.Scenes[0].Music = nil
	f.Storyboard.Tick()
	p.Update(f)
	if !mix.PlayingMusic() {
		t.Error("the menu music stopped when the storyboard started, though stopmusic is 0 and no scene plays music (storyboard.go:674-677 @ 54d4148a stops it only with stopmusic)")
	}
}

// recordMix records the frames the mixer outputs (the left sample of each),
// from now on. The mixer keeps the function once set, so it is replaced by a
// no-op when the test ends.
func recordMix(t *testing.T) func() []int16 {
	t.Helper()
	var mu sync.Mutex
	var left []int16
	mix.SetPostMix(func(stream []byte) {
		mu.Lock()
		defer mu.Unlock()
		for i := 0; i+4 <= len(stream); i += 4 {
			left = append(left, int16(binary.NativeEndian.Uint16(stream[i:])))
		}
	})
	t.Cleanup(func() { mix.SetPostMix(func([]byte) {}) })
	return func() []int16 {
		mu.Lock()
		defer mu.Unlock()
		return slices.Clone(left)
	}
}

// ramp is a stereo 44100 Hz WAV of n frames whose left and right samples are
// the frame's index plus one.
func ramp(n int) []byte {
	pcm := make([]int16, n*2)
	for i := range n {
		pcm[2*i], pcm[2*i+1] = int16(i+1), int16(i+1)
	}
	return game.WAVBytes(character.Sound{SampleRate: 44100, Channels: 2, PCM: pcm})
}

// heard waits for the recorded output to hold the sound's first n frames, from
// the first one that is not silence, and returns them.
func heard(t *testing.T, recorded func() []int16, n int) []int16 {
	t.Helper()
	for range 200 {
		out := recorded()
		first := slices.IndexFunc(out, func(s int16) bool { return s != 0 })
		if first >= 0 && len(out)-first >= n {
			return out[first : first+n]
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("less than %d frames heard in 2 s", n)
	return nil
}

func sequence(from, to int) []int16 {
	var out []int16
	for i := from; i <= to; i++ {
		out = append(out, int16(i))
	}
	return out
}

func TestPlayStoryboardMusic_StartsAtTheStartPositionInSamplesOfTheFilesRate(t *testing.T) {
	p, warns := newPlayer(t)
	p.SetVolumes(game.Audio{Master: 100, Music: 100, Effects: 100})
	recorded := recordMix(t)
	track := storyboard.Track{Loop: 0, Volume: 100, FreqMul: 1, LoopCount: -1, StartPosition: 20}
	p.playStoryboardMusic(fstest.MapFS{"m.wav": {Data: ramp(100)}}, game.StoryboardMusic{Path: "m.wav", Track: track, SampleRate: 44100})
	if !p.looped {
		t.Fatalf("the track did not play through the looper; warnings %v", *warns)
	}
	// Frame 20 holds 21, and the track plays on to its end, frame 99 (100).
	if got, want := heard(t, recorded, 80), sequence(21, 100); !slices.Equal(got, want) {
		t.Errorf("heard %v, want %v", got, want)
	}
}

func TestPlayStoryboardMusic_LoopsBetweenItsLoopPointsForEver(t *testing.T) {
	p, warns := newPlayer(t)
	p.SetVolumes(game.Audio{Master: 100, Music: 100, Effects: 100})
	recorded := recordMix(t)
	track := storyboard.Track{Loop: 1, Volume: 100, FreqMul: 1, LoopCount: -1, LoopStart: 10, LoopEnd: 30}
	p.playStoryboardMusic(fstest.MapFS{"m.wav": {Data: ramp(100)}}, game.StoryboardMusic{Path: "m.wav", Track: track, SampleRate: 44100})
	if !p.looped {
		t.Fatalf("the track did not play through the looper; warnings %v", *warns)
	}
	want := append(sequence(1, 30), sequence(11, 30)...)
	want = append(want, sequence(11, 30)...)
	if got := heard(t, recorded, len(want)); !slices.Equal(got, want) {
		t.Errorf("heard %v, want %v", got, want)
	}
}

func TestPlayStoryboardMusic_ASpeedPlaysEveryOtherFrameAtTwo(t *testing.T) {
	p, _ := newPlayer(t)
	p.SetVolumes(game.Audio{Master: 100, Music: 100, Effects: 100})
	recorded := recordMix(t)
	track := storyboard.Track{Loop: 0, Volume: 100, FreqMul: 2, LoopCount: -1}
	p.playStoryboardMusic(fstest.MapFS{"m.wav": {Data: ramp(100)}}, game.StoryboardMusic{Path: "m.wav", Track: track})
	var want []int16
	for i := 1; i <= 99; i += 2 {
		want = append(want, int16(i))
	}
	if got := heard(t, recorded, 50); !slices.Equal(got, want) {
		t.Errorf("heard %v, want %v", got, want)
	}
}

func TestPlayStoryboardMusic_ATrackWithNoOptionPlaysThroughTheMixersOwnPlayer(t *testing.T) {
	p, _ := newPlayer(t)
	f := storyboardFlow(t, 100, 100)
	f.Storyboard.Tick()
	p.Update(f)
	if p.looped || !mix.PlayingMusic() {
		t.Errorf("looped %v, mixer music %v; want the mixer's own player", p.looped, mix.PlayingMusic())
	}
}

func TestPlayStoryboardMusic_AFileTheMixerCannotDecodeWarnsAndPlaysNothing(t *testing.T) {
	p, warns := newPlayer(t)
	track := storyboard.Track{Loop: 1, Volume: 100, FreqMul: 1, LoopCount: -1, StartPosition: 5}
	p.playStoryboardMusic(fstest.MapFS{"m.wav": {Data: []byte("not audio at all")}}, game.StoryboardMusic{Path: "m.wav", Track: track, SampleRate: 44100})
	if p.looped || mix.PlayingMusic() || mix.Playing(musicChannel) != 0 {
		t.Error("something plays for a file the mixer cannot decode")
	}
	if len(*warns) != 2 || !strings.Contains((*warns)[0], "cannot decode music") {
		t.Errorf("warnings %v, want the decoding failure then the plain player's", *warns)
	}
}

func TestPlayStoryboardMusic_AStopCommandEndsTheLoopedMusic(t *testing.T) {
	p, _ := newPlayer(t)
	track := storyboard.Track{Loop: 1, Volume: 100, FreqMul: 1, LoopCount: -1, LoopStart: 10}
	fsys := fstest.MapFS{"m.wav": {Data: ramp(100)}}
	p.playStoryboardMusic(fsys, game.StoryboardMusic{Path: "m.wav", Track: track, SampleRate: 44100})
	if mix.Playing(musicChannel) != 1 {
		t.Fatal("the looped music is not playing")
	}
	p.playStoryboardMusic(fsys, game.StoryboardMusic{Stop: true})
	if p.looped || p.feed.looper.Load() != nil || mix.Playing(musicChannel) != 0 {
		t.Errorf("looped %v, looper %v, playing %d; want everything stopped", p.looped, p.feed.looper.Load(), mix.Playing(musicChannel))
	}
}

func TestSetVolumes_MusicVolumeZeroSilencesALoopedTrack(t *testing.T) {
	p, _ := newPlayer(t)
	p.SetVolumes(game.Audio{Master: 100, Music: 100, Effects: 100})
	track := storyboard.Track{Loop: 1, Volume: 100, FreqMul: 1, LoopCount: -1, LoopStart: 10}
	p.playStoryboardMusic(fstest.MapFS{"m.wav": {Data: ramp(100)}}, game.StoryboardMusic{Path: "m.wav", Track: track, SampleRate: 44100})
	if !p.looped {
		t.Fatal("the track did not play through the looper")
	}
	p.SetVolumes(game.Audio{Master: 100, Music: 0, Effects: 100})
	if got := mix.Volume(musicChannel, -1); got != 0 {
		t.Errorf("looped music volume %d after a music volume of 0, want 0", got)
	}
}

func TestPanMix_WeighsTheLeftByOneMinusPanAndTheRightByOnePlusPan(t *testing.T) {
	cases := []struct {
		name        string
		scale       int
		pan         float32
		volume      int
		left, right uint8
	}{
		{"centered", 100, 0, 128, 255, 255},
		{"right of center", 100, 0.5, 128, 85, 255},
		{"left of center at half volume", 50, -0.5, 96, 255, 85},
		{"full right", 100, 1, 128, 0, 255},
		{"full left", 100, -1, 128, 255, 0},
		{"silent sound", 0, 0.3, 0, 137, 255},
	}
	for _, c := range cases {
		volume, left, right := panMix(c.scale, c.pan)
		if volume != c.volume || left != c.left || right != c.right {
			t.Errorf("%s: volume %d left %d right %d; want %d, %d, %d", c.name, volume, left, right, c.volume, c.left, c.right)
		}
	}
}

func TestPlayStoryboardSound_IsPannedAndStartsAtItsStartPosition(t *testing.T) {
	p, warns := newPlayer(t)
	recorded := recordMix(t)
	pcm := make([]int16, 400)
	for i := range pcm {
		pcm[i] = 1000
	}
	pcm[200] = 3000 // the sample the sound starts at
	snd := character.Sound{Group: 5, Sample: 1, SampleRate: 44100, Channels: 1, PCM: pcm}
	f := storyboardFlow(t, 100, 100)
	f.Storyboard = game.NewStoryboardPlayer(f.Storyboard.File, character.StoryboardFiles{Sounds: []character.SoundGroup{{Index: 5, Sounds: []character.Sound{snd}}}}, os.DirFS(content), func(int) int { return 0 })
	p.storyboard = f.Storyboard
	p.playStoryboardSound(game.StoryboardSound{Group: 5, Sample: 1, VolumeScale: 100, Pan: 0.5, StartPosition: 200})
	got := heard(t, recorded, 1)
	// The left is weighed 0.5 of 1.5, 85/255 of the sample.
	if got[0] != 3000*85/255 {
		t.Errorf("left sample %d, want %d (the sample at 200, weighed 85/255)", got[0], 3000*85/255)
	}
	if len(*warns) != 0 {
		t.Errorf("warnings %v", *warns)
	}
}
