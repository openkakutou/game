package game

import (
	"slices"
	"testing"
	"testing/fstest"

	"github.com/openkakutou/character"
	"github.com/openkakutou/character/air"
	"github.com/openkakutou/character/storyboard"
)

// The expected values below are derived by hand from Ikemen GO's storyboard
// step (src/storyboard.go:832-1078 @ 54d4148a), not by running the player: a
// tick is runStoryboard (step, then draw with the counter step has just
// incremented) followed by the motif fade's draw and step (script.go:5908-5928).

// sbFile wraps scenes into the file a character carries.
func sbFile(def storyboard.SceneDef, anims []air.Animation, scenes ...storyboard.Scene) *character.StoryboardFile {
	if def.SkipKeys == nil {
		def.SkipKeys = []string{"s"}
	}
	if def.CancelKeys == nil {
		def.CancelKeys = []string{"a", "b", "c", "x", "y", "z", "m"}
	}
	return &character.StoryboardFile{
		File:       "intro.def",
		Dir:        ".",
		Storyboard: storyboard.Storyboard{SceneDef: def, Scenes: scenes, Animations: anims},
	}
}

// sbScene is a scene of the given length with the layers, no fade and no clear
// color.
func sbScene(endTime int, layers ...storyboard.Layer) storyboard.Scene {
	return storyboard.Scene{
		EndTime: endTime, Layers: layers, ClearColor: [3]int{-1, 0, 0},
		FadeIn: storyboard.Fade{Anim: -1}, FadeOut: storyboard.Fade{Anim: -1},
	}
}

// sbSprite is a layer showing the still sprite (group, 0) from tick start on.
func sbSprite(group int) storyboard.Layer {
	return storyboard.Layer{Anim: -1, Spr: [2]int{group, 0}, Facing: 1, Scale: [2]float32{1, 1}}
}

func newSB(file *character.StoryboardFile) *StoryboardPlayer {
	return NewStoryboardPlayer(file, character.StoryboardFiles{}, fstest.MapFS{}, func(n int) int { return n - 1 })
}

// groups ticks the player until it ends (at most limit ticks) and returns the
// sprite group of the first layer after each tick it was still playing, and
// the tick it ended at (0 when it was still playing after limit ticks).
func groups(p *StoryboardPlayer, limit int) (shown []int, endedAt int) {
	for tick := 1; tick <= limit; tick++ {
		p.Tick()
		if !p.Active() {
			return shown, tick
		}
		shown = append(shown, p.View().Layers[0].Group)
	}
	return shown, 0
}

func TestStoryboardPlayer_PlaysTheScenesInOrderFromStartScene(t *testing.T) {
	file := sbFile(storyboard.SceneDef{StartScene: 1}, nil,
		sbScene(2, sbSprite(10)), sbScene(2, sbSprite(11)), sbScene(2, sbSprite(12)))
	shown, endedAt := groups(newSB(file), 20)
	// Scene 1 shows after tick 1; its second step ends it (end.time 2, no
	// fade-out: it starts at end.time-1) and scene 2 shows at its counter 0,
	// then at counter 1, before its second step ends the storyboard on tick 4.
	if want := []int{11, 12, 12}; !slices.Equal(shown, want) || endedAt != 4 {
		t.Errorf("shown groups %v, ended at tick %d; want %v, 4", shown, endedAt, want)
	}
}

func TestStoryboardPlayer_JumpGoesToTheNamedSceneInsteadOfTheNext(t *testing.T) {
	first := sbScene(2, sbSprite(10))
	jump := 2
	first.Jump = &jump
	file := sbFile(storyboard.SceneDef{}, nil, first, sbScene(2, sbSprite(11)), sbScene(2, sbSprite(12)))
	shown, endedAt := groups(newSB(file), 20)
	if want := []int{10, 12, 12}; !slices.Equal(shown, want) || endedAt != 4 {
		t.Errorf("shown groups %v, ended at tick %d; want %v, 4", shown, endedAt, want)
	}
}

func TestStoryboardPlayer_EndTimeEndsTheSceneOnceItsFadeOutHasRun(t *testing.T) {
	scene := sbScene(10, sbSprite(10))
	scene.FadeOut = storyboard.Fade{Time: 4, Color: [3]int{1, 2, 3}, Anim: -1}
	p := newSB(sbFile(storyboard.SceneDef{}, nil, scene))
	// The fade-out starts at end.time - 4 = 6, on tick 7, and ends the scene
	// 4 ticks later at 10, on tick 11. Its alpha is 255*elapsed/4 rounded down.
	alphas := map[int]float64{7: 0, 8: 63, 9: 127, 10: 191}
	for tick := 1; tick <= 10; tick++ {
		p.Tick()
		if !p.Active() {
			t.Fatalf("ended on tick %d, want 11", tick)
		}
		v := p.View()
		want := alphas[tick] / 255
		if v.FadeAlpha != want {
			t.Errorf("tick %d: fade alpha %v, want %v", tick, v.FadeAlpha, want)
		}
		if tick >= 7 && v.FadeColor != [3]int{1, 2, 3} {
			t.Errorf("tick %d: fade color %v, want [1 2 3]", tick, v.FadeColor)
		}
	}
	p.Tick()
	if p.Active() {
		t.Error("still playing on tick 11")
	}
}

func TestStoryboardPlayer_FadeInStartsOpaqueAndClearsAfterItsTime(t *testing.T) {
	scene := sbScene(30, sbSprite(10))
	scene.FadeIn = storyboard.Fade{Time: 4, Color: [3]int{9, 8, 7}, Anim: -1}
	p := newSB(sbFile(storyboard.SceneDef{}, nil, scene))
	// Alpha is 255 - 255*(elapsed-1)/4 rounded down, at most 255: tick 1 and
	// 2 have elapsed 0 and 1 (255), then 191, 127, 63, and the fade is over.
	want := []float64{255, 255, 191, 127, 63, 0}
	for i, w := range want {
		p.Tick()
		if got := p.View().FadeAlpha; got != w/255 {
			t.Errorf("tick %d: fade alpha %v, want %v", i+1, got, w/255)
		}
	}
}

func TestStoryboardPlayer_ClearColorShowsOnlyWhenSet(t *testing.T) {
	plain := sbScene(5, sbSprite(10))
	painted := sbScene(5, sbSprite(11))
	painted.ClearColor = [3]int{10, 20, 30}
	p := newSB(sbFile(storyboard.SceneDef{}, nil, plain, painted))
	p.Tick()
	if v := p.View(); v.Clear {
		t.Errorf("scene without clearcolor clears with %v", v.ClearColor)
	}
	for range 5 {
		p.Tick()
	}
	if v := p.View(); !v.Clear || v.ClearColor != [3]int{10, 20, 30} {
		t.Errorf("scene 2 clear = %v %v, want true [10 20 30]", v.Clear, v.ClearColor)
	}
}

// twoFrames is animation 5: sprite (5,0) for 2 ticks, then (5,1) for 2, looping.
var twoFrames = []air.Animation{{Number: 5, Frames: []air.Frame{
	{Group: 5, Image: 0, Time: 2, X: 3, Y: 4, Flip: air.FlipH, Blend: "A"},
	{Group: 5, Image: 1, Time: 2},
}}}

func TestStoryboardPlayer_LayerShowsOnlyInItsWindowAndItsAnimationStartsThere(t *testing.T) {
	layer := storyboard.Layer{Anim: 5, Spr: [2]int{-1, 0}, Facing: 1, Scale: [2]float32{1, 1}, StartTime: 3, EndTime: 6}
	// The layer shows while the counter step left is in [3, 6): ticks 3 to 5.
	// Its animation is updated by steps at counter 3 to 5 (ticks 4 to 6) and
	// once when the storyboard starts, so tick 3 still shows its first frame
	// (animation time 0) and tick 5 the second (time 2). Playing from the
	// scene start would show image 1 on tick 3. Value -1: no layer shown.
	wantImage := map[int]int{1: -1, 2: -1, 3: 0, 4: 0, 5: 1, 6: -1}
	for tick, want := range wantImage {
		p := newSB(sbFile(storyboard.SceneDef{}, twoFrames, sbScene(20, layer)))
		for range tick {
			p.Tick()
		}
		layers := p.View().Layers
		if want < 0 {
			if len(layers) != 0 {
				t.Errorf("tick %d: layers %+v, want none", tick, layers)
			}
			continue
		}
		if len(layers) != 1 || layers[0].Image != want {
			t.Errorf("tick %d: layers %+v, want one showing image %d", tick, layers, want)
		}
	}
}

func TestStoryboardPlayer_LayerPositionAddsLayerallPosAndTheFrameOffset(t *testing.T) {
	layer := storyboard.Layer{Anim: 5, Spr: [2]int{-1, 0}, Offset: [2]float32{10, 20}, Facing: 1, Scale: [2]float32{2, 3}}
	scene := sbScene(20, layer)
	scene.LayerAllPos = [2]float32{100, 200}
	p := newSB(sbFile(storyboard.SceneDef{}, twoFrames, scene))
	p.Tick()
	got := p.View().Layers[0]
	want := StoryboardLayer{Group: 5, Image: 0, X: 113, Y: 224, Flip: air.FlipH, Blend: "A", Facing: 1, Scale: [2]float32{2, 3}}
	if got != want {
		t.Errorf("layer = %+v, want %+v", got, want)
	}
}

// A layer facing left draws its animation frame's x offset negated: the
// animation's x scale is negated by the facing (anim.go:2606-2609 @ 54d4148a)
// and the offset is multiplied by it (anim.go:1092); y is not.
func TestStoryboardPlayer_ALayerFacingLeftNegatesTheFrameXOffset(t *testing.T) {
	layer := storyboard.Layer{Anim: 5, Spr: [2]int{-1, 0}, Offset: [2]float32{10, 20}, Facing: -1, Scale: [2]float32{2, 3}}
	scene := sbScene(20, layer)
	scene.LayerAllPos = [2]float32{100, 200}
	p := newSB(sbFile(storyboard.SceneDef{}, twoFrames, scene))
	p.Tick()
	got := p.View().Layers[0]
	if got.X != 107 || got.Y != 224 {
		t.Errorf("layer at %v,%v, want 107,224 (frame offset 3,4 with x negated)", got.X, got.Y)
	}
}

func TestStoryboardPlayer_LayersAreListedByLayerNumberAndBlankFramesAreLeftOut(t *testing.T) {
	blank := []air.Animation{{Number: 7, Frames: []air.Frame{{Group: -1, Image: -1, Time: -1}}}}
	hidden := storyboard.Layer{Anim: 7, Spr: [2]int{-1, 0}, Facing: 1, Scale: [2]float32{1, 1}}
	p := newSB(sbFile(storyboard.SceneDef{}, blank, sbScene(20, sbSprite(1), hidden, sbSprite(3))))
	p.Tick()
	var got []int
	for _, l := range p.View().Layers {
		got = append(got, l.Group)
	}
	if !slices.Equal(got, []int{1, 3}) {
		t.Errorf("layer groups %v, want [1 3]", got)
	}
}

func TestStoryboardPlayer_ViewNamesTheSceneBackgroundAndHowLongItHasRun(t *testing.T) {
	scene := sbScene(20, sbSprite(1))
	scene.BackgroundName = "sky"
	p := newSB(sbFile(storyboard.SceneDef{}, nil, scene))
	for range 3 {
		p.Tick()
	}
	if v := p.View(); v.Background != "sky" || v.BackgroundTicks != 3 {
		t.Errorf("background = %q for %d ticks, want sky for 3", v.Background, v.BackgroundTicks)
	}
}

// longScenes is a storyboard of two 100-tick scenes, the first with a fade-out.
func longScenes(def storyboard.SceneDef) *StoryboardPlayer {
	first := sbScene(100, sbSprite(10))
	first.FadeOut = storyboard.Fade{Time: 10, Anim: -1}
	return newSB(sbFile(def, nil, first, sbScene(100, sbSprite(11))))
}

func TestStoryboardPlayer_SkipLeavesTheSceneAtOnceWithoutItsFadeOut(t *testing.T) {
	p := longScenes(storyboard.SceneDef{})
	p.Tick()
	p.Tick()
	p.Press(NavPause) // start: Ikemen GO's "s"
	p.Tick()
	// A user interruption cuts the fade-out (FadeStop, storyboard.go:896-901
	// and rect.go:192-206), so scene 2 shows at once, with no fade.
	if g := p.View().Layers[0].Group; g != 11 || p.View().FadeAlpha != 0 {
		t.Errorf("group %d, fade %v after skip; want scene 2 and no fade", g, p.View().FadeAlpha)
	}
	p.Tick()
	if g := p.View().Layers[0].Group; g != 11 {
		t.Errorf("group %d on the next tick, want scene 2 to go on", g)
	}
}

func TestStoryboardPlayer_SkipIsIgnoredWithoutTheKeyOrWhileLoading(t *testing.T) {
	for name, def := range map[string]storyboard.SceneDef{
		"skip key is a":  {SkipKeys: []string{"a"}},
		"waitforloading": {WaitForLoading: true},
	} {
		p := longScenes(def)
		p.Tick()
		p.Press(NavPause)
		p.Tick()
		if g := p.View().Layers[0].Group; g != 10 {
			t.Errorf("%s: group %d after start, want scene 1 to go on", name, g)
		}
	}
}

func TestStoryboardPlayer_AnAttackButtonSkipsWhenTheSkipKeysNameOne(t *testing.T) {
	p := longScenes(storyboard.SceneDef{SkipKeys: []string{"a"}, CancelKeys: []string{"s"}})
	p.Tick()
	p.Press(NavConfirm)
	p.Tick()
	if g := p.View().Layers[0].Group; g != 11 {
		t.Errorf("group %d after an attack button, want scene 2", g)
	}
}

func TestStoryboardPlayer_CancelEndsTheWholeStoryboard(t *testing.T) {
	for _, n := range []Nav{NavCancel, NavConfirm} {
		p := longScenes(storyboard.SceneDef{})
		p.Tick()
		p.Press(n)
		p.Tick()
		if p.Active() {
			t.Errorf("still playing after nav %d", n)
		}
	}
}

func TestStoryboardPlayer_CancelIsIgnoredWithDisableCancel(t *testing.T) {
	p := longScenes(storyboard.SceneDef{DisableCancel: true})
	p.Tick()
	p.Press(NavCancel)
	p.Tick()
	if !p.Active() || p.View().Layers[0].Group != 10 {
		t.Error("the storyboard left its first scene though cancel is disabled")
	}
}

func TestStoryboardPlayer_ANavThatNamesNoKeyChangesNothing(t *testing.T) {
	p := longScenes(storyboard.SceneDef{CancelKeys: []string{"s"}})
	p.Tick()
	p.Press(NavConfirm) // an attack button: not in key.cancel
	p.Press(NavUp)
	p.Tick()
	if !p.Active() || p.View().Layers[0].Group != 10 {
		t.Error("an unrelated input skipped or cancelled the storyboard")
	}
}

func TestStoryboardPlayer_MusicStartsAtTheSceneStartAndStopsAtTheEnd(t *testing.T) {
	fsys := fstest.MapFS{"chars/k/sound/theme.ogg": {}, "chars/k/other.ogg": {}}
	first := sbScene(2, sbSprite(1))
	first.Music = []storyboard.Track{{File: "theme.ogg", Loop: 1, Volume: 80}}
	second := sbScene(2, sbSprite(2)) // no music: the first scene's goes on
	def := storyboard.SceneDef{StopMusic: true}
	file := sbFile(def, nil, first, second)
	file.Dir = "chars/k"
	p := NewStoryboardPlayer(file, character.StoryboardFiles{}, fsys, func(n int) int { return 0 })
	var cues []StoryboardMusic
	var got [][]StoryboardMusic
	for p.Active() {
		p.Tick()
		cues = p.DrainMusic(cues)
		got = append(got, slices.Clone(cues))
	}
	// Tick 1 stops the music playing (stopmusic) and starts the scene's, found
	// in its sound/ folder; the last tick, which ends the storyboard, stops it.
	want := StoryboardMusic{Path: "chars/k/sound/theme.ogg", Track: first.Music[0]}
	if len(got[0]) != 2 || !got[0][0].Stop || got[0][1] != want {
		t.Errorf("tick 1 music cues %+v, want a stop then %+v", got[0], want)
	}
	last := got[len(got)-1]
	if len(last) != 1 || !last[0].Stop {
		t.Errorf("last tick music cues %+v, want one stop", last)
	}
	for i := 1; i < len(got)-1; i++ {
		if len(got[i]) != 0 {
			t.Errorf("tick %d music cues %+v, want none", i+1, got[i])
		}
	}
}

func TestStoryboardPlayer_MusicStaysOnWhenStopMusicIsOff(t *testing.T) {
	fsys := fstest.MapFS{"theme.ogg": {}}
	scene := sbScene(2, sbSprite(1))
	scene.Music = []storyboard.Track{{File: "theme.ogg"}}
	p := NewStoryboardPlayer(sbFile(storyboard.SceneDef{}, nil, scene), character.StoryboardFiles{}, fsys, func(n int) int { return 0 })
	var cues []StoryboardMusic
	for p.Active() {
		p.Tick()
		cues = p.DrainMusic(cues)
		for _, c := range cues {
			if c.Stop {
				t.Fatal("the storyboard stopped the music though stopmusic is off")
			}
		}
	}
}

func TestStoryboardPlayer_SceneMusicPicksOneCandidateAndSkipsAFileNobodyHas(t *testing.T) {
	fsys := fstest.MapFS{"b.ogg": {}}
	scene := sbScene(5, sbSprite(1))
	scene.Music = []storyboard.Track{{File: "missing.ogg"}, {File: "b.ogg"}}
	picked := func(i int) []StoryboardMusic {
		p := NewStoryboardPlayer(sbFile(storyboard.SceneDef{}, nil, scene), character.StoryboardFiles{}, fsys, func(n int) int { return i })
		p.Tick()
		return p.DrainMusic(nil)
	}
	if got := picked(0); len(got) != 0 {
		t.Errorf("a missing file started %+v", got)
	}
	if got := picked(1); len(got) != 1 || got[0].Path != "b.ogg" {
		t.Errorf("second candidate started %+v, want b.ogg", got)
	}
}

func TestStoryboardPlayer_SoundPlaysOnTheTickItsStartTimeComes(t *testing.T) {
	file := sbFile(storyboard.SceneDef{}, nil, sbScene(20, sbSprite(1)))
	file.Storyboard.Scenes[0].Sounds = []storyboard.Sound{
		{Value: [2]int{1, 2}, StartTime: 3, VolumeScale: 70, Pan: -1},
		{Value: [2]int{9, 9}, StartTime: 3, VolumeScale: 100}, // not in the sound file
	}
	files := character.StoryboardFiles{Sounds: []character.SoundGroup{{Index: 1, Sounds: []character.Sound{{Group: 1, Sample: 2, SampleRate: 22050, Channels: 1, PCM: []int16{1, 2}}}}}}
	newPlayer := func() *StoryboardPlayer {
		return NewStoryboardPlayer(file, files, fstest.MapFS{}, func(n int) int { return n - 1 })
	}
	p := newPlayer()
	var cues []StoryboardSound
	for tick := 1; tick <= 6; tick++ {
		p.Tick()
		cues = p.DrainSounds(cues)
		// A step at counter 3 is tick 4.
		want := 0
		if tick == 4 {
			want = 1
		}
		if len(cues) != want {
			t.Fatalf("tick %d: %d sound cues, want %d", tick, len(cues), want)
		}
	}
	p = newPlayer()
	for range 4 {
		p.Tick()
	}
	cues = p.DrainSounds(cues)
	if cues[0].Group != 1 || cues[0].Sample != 2 || cues[0].VolumeScale != 70 || cues[0].Pan != -1 {
		t.Errorf("cue = %+v, want sound 1,2 at volume 70, pan -1", cues[0])
	}
	if s, ok := p.FindSound(1, 2); !ok || len(s.PCM) != 2 {
		t.Errorf("FindSound(1, 2) = %+v, %v; want the file's sound", s, ok)
	}
}

func TestStoryboardPlayer_ASceneWithoutEndTimeEndsOnItsFirstStep(t *testing.T) {
	// end.time 0: the end is reached at once (storyboard.go:926).
	p := newSB(sbFile(storyboard.SceneDef{}, nil, sbScene(0, sbSprite(1)), sbScene(0, sbSprite(2))))
	p.Tick()
	if g := p.View().Layers[0].Group; g != 2 {
		t.Errorf("group %d after tick 1, want scene 2 at once", g)
	}
	p.Tick()
	if p.Active() {
		t.Error("still playing after both scenes' first steps")
	}
}

func TestStoryboardPlayer_ALayerFromTheFirstTickShowsItsFirstFrameTwoTicksRunning(t *testing.T) {
	// The start updates every animation and the first step's update falls in
	// the same frame and is dropped (anim.go:2580), so tick 1 shows animation
	// time 0 and tick 2 time 1: the second frame comes on tick 3.
	layer := storyboard.Layer{Anim: 5, Spr: [2]int{-1, 0}, Facing: 1, Scale: [2]float32{1, 1}}
	p := newSB(sbFile(storyboard.SceneDef{}, twoFrames, sbScene(20, layer)))
	var images []int
	for range 4 {
		p.Tick()
		images = append(images, p.View().Layers[0].Image)
	}
	if want := []int{0, 0, 1, 1}; !slices.Equal(images, want) {
		t.Errorf("images %v, want %v", images, want)
	}
}

func TestStoryboardPlayer_TheMusicAlreadyPlayingIsNotStartedAgain(t *testing.T) {
	fsys := fstest.MapFS{"theme.ogg": {}}
	first, second := sbScene(2, sbSprite(1)), sbScene(2, sbSprite(2))
	first.Music = []storyboard.Track{{File: "theme.ogg"}}
	second.Music = first.Music
	p := NewStoryboardPlayer(sbFile(storyboard.SceneDef{}, nil, first, second), character.StoryboardFiles{}, fsys, func(n int) int { return 0 })
	starts := 0
	var cues []StoryboardMusic
	for p.Active() {
		p.Tick()
		cues = p.DrainMusic(cues)
		starts += len(cues)
	}
	if starts != 1 {
		t.Errorf("the music started %d times, want once", starts)
	}
}

func TestStoryboardPlayer_LayersOfTheSameAnimationShareItAndItRunsOncePerTick(t *testing.T) {
	layer := storyboard.Layer{Anim: 5, Spr: [2]int{-1, 0}, Facing: 1, Scale: [2]float32{1, 1}}
	p := newSB(sbFile(storyboard.SceneDef{}, twoFrames, sbScene(20, layer, layer)))
	for range 3 {
		p.Tick()
	}
	layers := p.View().Layers
	if len(layers) != 2 || layers[0].Image != 1 || layers[1].Image != 1 {
		t.Errorf("layers %+v on tick 3, want both on image 1, animation time 2", layers)
	}
}
