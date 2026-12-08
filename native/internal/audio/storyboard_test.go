package audio

import (
	"os"
	"testing"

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
