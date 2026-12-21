package game

import (
	"math"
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
	// The frame offset 3,4 is multiplied by the layer scale 2,3 (anim.go:1092 @ 54d4148a).
	want := StoryboardLayer{Group: 5, Image: 0, X: 116, Y: 232, Flip: air.FlipH, Blend: "A", Facing: 1, Scale: [2]float32{2, 3}, Frame: [2]float32{6, 12}}
	if got != want {
		t.Errorf("layer = %+v, want %+v", got, want)
	}
}

// A layer facing left draws its animation frame's x offset negated: the
// animation's x scale is negated by the facing (anim.go:2606-2609 @ 54d4148a)
// and the offset is multiplied by it (anim.go:1092); y is not negated.
func TestStoryboardPlayer_ALayerFacingLeftNegatesTheFrameXOffset(t *testing.T) {
	layer := storyboard.Layer{Anim: 5, Spr: [2]int{-1, 0}, Offset: [2]float32{10, 20}, Facing: -1, Scale: [2]float32{2, 3}}
	scene := sbScene(20, layer)
	scene.LayerAllPos = [2]float32{100, 200}
	p := newSB(sbFile(storyboard.SceneDef{}, twoFrames, scene))
	p.Tick()
	got := p.View().Layers[0]
	if got.X != 104 || got.Y != 232 {
		t.Errorf("layer at %v,%v, want 104,232 (frame offset 3,4 scaled by 2,3, x negated)", got.X, got.Y)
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
	p.PressButton("s")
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
		p.PressButton("s")
		p.Tick()
		if g := p.View().Layers[0].Group; g != 10 {
			t.Errorf("%s: group %d after start, want scene 1 to go on", name, g)
		}
	}
}

// waitingStoryboard is a waitforloading storyboard of two scenes whose first has
// the fade-in and fade-out of those ticks.
func waitingStoryboard(fadeIn, fadeOut int) *StoryboardPlayer {
	def := storyboard.SceneDef{WaitForLoading: true}
	first := sbScene(100, sbSprite(10))
	first.FadeIn = storyboard.Fade{Time: fadeIn, Anim: -1}
	first.FadeOut = storyboard.Fade{Time: fadeOut, Anim: -1}
	return newSB(sbFile(def, nil, first, sbScene(100, sbSprite(11))))
}

// With waitforloading the storyboard ends once nothing loads: Ikemen GO starts
// the current scene's fade-out and, when it is over, leaves the whole
// storyboard (storyboard.go:930-951 and 1036-1048 @ 54d4148a). The game loads
// nothing while a storyboard plays, so that is the first step. The fade-out of 4
// ticks starts on tick 1, the scene's own counter being 0, and ends the
// storyboard when the counter reaches 4, on tick 5.
func TestStoryboardPlayer_WaitForLoadingFadesTheFirstSceneOutAtOnceAndEndsTheStoryboard(t *testing.T) {
	shown, endedAt := groups(waitingStoryboard(0, 4), 20)
	if want := []int{10, 10, 10, 10}; !slices.Equal(shown, want) || endedAt != 5 {
		t.Errorf("groups %v, ended at tick %d; want %v, 5 (no second scene)", shown, endedAt, want)
	}
}

func TestStoryboardPlayer_WaitForLoadingEndsOnTheFirstTickWhenTheSceneHasNoFadeOut(t *testing.T) {
	shown, endedAt := groups(waitingStoryboard(0, 0), 20)
	if len(shown) != 0 || endedAt != 1 {
		t.Errorf("groups %v, ended at tick %d; want none, 1", shown, endedAt)
	}
}

// The fade-out starts before the scene's fade-in does (storyboard.go:930-951
// come before the scene start), so the fade-in does not cut it short.
func TestStoryboardPlayer_WaitForLoadingFadeOutIsNotCutShortByTheFadeIn(t *testing.T) {
	_, endedAt := groups(waitingStoryboard(3, 4), 20)
	if endedAt != 5 {
		t.Errorf("ended at tick %d, want 5", endedAt)
	}
}

// A cancel before the loading ends is a user interruption: no fade-out
// (storyboard.go:965-968, FadePolicy FadeStop set at 731).
func TestStoryboardPlayer_WaitForLoadingStillCancelsWithoutTheFadeOut(t *testing.T) {
	p := waitingStoryboard(0, 4)
	p.Press(NavCancel)
	p.Tick()
	if p.Active() {
		t.Error("still playing after a cancel on the first tick")
	}
}

func TestStoryboardPlayer_WaitForLoadingStopsTheMusicItStartedWhenItEnds(t *testing.T) {
	fsys := fstest.MapFS{"theme.ogg": {}}
	first := sbScene(100, sbSprite(10))
	first.FadeOut = storyboard.Fade{Time: 2, Anim: -1}
	first.Music = []storyboard.Track{{File: "theme.ogg", Loop: 1, Volume: 80}}
	def := storyboard.SceneDef{WaitForLoading: true, StopMusic: true}
	p := NewStoryboardPlayer(sbFile(def, nil, first), character.StoryboardFiles{}, fsys, func(n int) int { return 0 })
	var cues []StoryboardMusic
	var got [][]StoryboardMusic
	for tick := 0; p.Active() && tick < 20; tick++ {
		p.Tick()
		cues = p.DrainMusic(cues)
		got = append(got, slices.Clone(cues))
	}
	// Tick 1 stops the music playing and starts the scene's; the fade-out of 2
	// ticks ends the storyboard on tick 3, which stops it when stopmusic is set
	// (storyboard.go:1036-1048 @ 54d4148a).
	if len(got) != 3 || len(got[0]) != 2 || len(got[1]) != 0 || len(got[2]) != 1 || !got[2][0].Stop {
		t.Errorf("music cues by tick %+v, want a stop then the track on tick 1 and a stop on tick 3", got)
	}
}

func TestStoryboardPlayer_AnAttackButtonSkipsWhenTheSkipKeysNameOne(t *testing.T) {
	p := longScenes(storyboard.SceneDef{SkipKeys: []string{"a"}, CancelKeys: []string{"s"}})
	p.Tick()
	p.PressButton("a")
	p.Tick()
	if g := p.View().Layers[0].Group; g != 11 {
		t.Errorf("group %d after an attack button, want scene 2", g)
	}
}

func TestStoryboardPlayer_CancelEndsTheWholeStoryboard(t *testing.T) {
	p := longScenes(storyboard.SceneDef{})
	p.Tick()
	p.Press(NavCancel)
	p.Tick()
	if p.Active() {
		t.Error("still playing after the cancel nav")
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
	p := longScenes(storyboard.SceneDef{SkipKeys: []string{"a", "s"}, CancelKeys: []string{"a", "s"}})
	p.Tick()
	p.Press(NavConfirm) // a menu input is no storyboard button, even when key.skip and key.cancel list "a" and "s"
	p.Press(NavPause)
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
		{Value: [2]int{1, 2}, StartTime: 3, VolumeScale: 70, Pan: -160, StartPosition: 9},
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
	// The pan is 2*-160/320 = -1 of the view, at 30% of the full pan at the edge.
	if cues[0].Group != 1 || cues[0].Sample != 2 || cues[0].VolumeScale != 70 || cues[0].Pan != -0.3 || cues[0].StartPosition != 9 {
		t.Errorf("cue = %+v, want sound 1,2 at volume 70, pan -0.3 from sample 9", cues[0])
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

// movingLayer is a still sprite layer with the motion of layerN.velocity,
// accel and friction (LayerProperties, storyboard.go:25-45 @ 54d4148a).
func movingLayer(velocity, accel, friction [2]float32) storyboard.Layer {
	layer := sbSprite(1)
	layer.Velocity, layer.Accel, layer.Friction = velocity, accel, friction
	return layer
}

// shifts ticks the player n times and returns the layer's X after each tick.
func shifts(p *StoryboardPlayer, n int) []float32 {
	var xs []float32
	for range n {
		p.Tick()
		xs = append(xs, p.View().Layers[0].X)
	}
	return xs
}

// A layer's Anim moves by its velocity each update (SetVelocity iniutils.go:
// 2189, Anim.updateVel anim.go:2527-2573, drawn at a.x+a.vel[0] anim.go:2612).
// The storyboard reset updates it once (storyboard.go:689-703) and the first
// step's update is the same frame's, so tick 1 shows one velocity.
func TestStoryboardPlayer_ALayerMovesByItsVelocityEachTick(t *testing.T) {
	layer := movingLayer([2]float32{3, 0}, [2]float32{}, [2]float32{1, 1})
	got := shifts(newSB(sbFile(storyboard.SceneDef{}, nil, sbScene(20, layer))), 3)
	if want := []float32{3, 6, 9}; !slices.Equal(got, want) {
		t.Errorf("X after ticks 1..3 = %v, want %v", got, want)
	}
}

// Friction multiplies the speed after each move (anim.go:2556-2562); a speed
// under 0.1 with a friction under 1 stops the layer.
func TestStoryboardPlayer_FrictionSlowsALayerUntilItStops(t *testing.T) {
	layer := movingLayer([2]float32{4, 0}, [2]float32{}, [2]float32{0.5, 1})
	got := shifts(newSB(sbFile(storyboard.SceneDef{}, nil, sbScene(20, layer))), 7)
	if want := []float32{4, 6, 7, 7.5, 7.75, 7.875, 7.875}; !slices.Equal(got, want) {
		t.Errorf("X after ticks 1..7 = %v, want %v", got, want)
	}
}

// With friction 1 a slow speed is kept: the stop needs |friction| < 1.
func TestStoryboardPlayer_FrictionOneKeepsASlowVelocity(t *testing.T) {
	layer := movingLayer([2]float32{0.0625, 0}, [2]float32{}, [2]float32{1, 1})
	got := shifts(newSB(sbFile(storyboard.SceneDef{}, nil, sbScene(40, layer))), 33)
	if want := float32(0.0625 * 33); got[32] != want {
		t.Errorf("X after tick 33 = %v, want %v", got[32], want)
	}
}

// Accel is added to the speed after each move (anim.go:2557).
func TestStoryboardPlayer_AccelSpeedsALayerUp(t *testing.T) {
	layer := movingLayer([2]float32{}, [2]float32{1, 0}, [2]float32{1, 1})
	got := shifts(newSB(sbFile(storyboard.SceneDef{}, nil, sbScene(20, layer))), 4)
	if want := []float32{0, 1, 3, 6}; !slices.Equal(got, want) {
		t.Errorf("X after ticks 1..4 = %v, want %v", got, want)
	}
}

// A layer is updated only while it shows (storyboard.go:1003-1008), so a
// layer starting at tick 3 has moved by the start's update and the ticks since.
func TestStoryboardPlayer_ALayerMovesOnlyWhileItShows(t *testing.T) {
	layer := movingLayer([2]float32{1, 0}, [2]float32{}, [2]float32{1, 1})
	layer.StartTime = 3
	p := newSB(sbFile(storyboard.SceneDef{}, nil, sbScene(20, layer)))
	var got []float32
	for tick := 1; tick <= 5; tick++ {
		p.Tick()
		if layers := p.View().Layers; len(layers) > 0 {
			got = append(got, layers[0].X)
		}
	}
	if want := []float32{1, 2, 3}; !slices.Equal(got, want) {
		t.Errorf("X while showing = %v, want %v", got, want)
	}
}

// The speed is kept in Ikemen's 320-wide units: the stop threshold 0.1 is
// compared to speed/localScale (SetVelocity anim.go:2509-2515, SetLocalcoord
// anim.go:2447-2457). At localcoord 640x480 a speed of 0.15 is 0.075 there.
func TestStoryboardPlayer_TheStopThresholdFollowsTheLocalcoordScale(t *testing.T) {
	layer := movingLayer([2]float32{0.15, 0}, [2]float32{}, [2]float32{0.9, 1})
	file := sbFile(storyboard.SceneDef{}, nil, sbScene(20, layer))
	file.Storyboard.Info.Localcoord = [2]int{640, 480}
	got := shifts(newSB(file), 3)
	// Start update: shift 0.15, speed 0.15*0.9 = 0.135 -> 0.0675 there: stopped.
	if want := []float32{0.15, 0.15, 0.15}; !slices.Equal(got, want) {
		t.Errorf("X after ticks 1..3 = %v, want %v", got, want)
	}
}

func TestStoryboardPlayer_TheLayerCarriesItsTransformAndWindow(t *testing.T) {
	layer := sbSprite(1)
	layer.Angle, layer.XAngle, layer.YAngle, layer.XShear = 10, 20, 30, 0.5
	layer.FocalLength, layer.Projection = 500, "Perspective2"
	layer.Window = [4]int{50, 60, 10, 20}
	p := newSB(sbFile(storyboard.SceneDef{}, nil, sbScene(20, layer)))
	p.Tick()
	got := p.View().Layers[0]
	// An inverted window is put in order (SetWindow, anim.go:2478-2494).
	if got.Angle != 10 || got.XAngle != 20 || got.YAngle != 30 || got.XShear != 0.5 || got.FocalLength != 500 ||
		got.Projection != 2 || got.Window != [4]float32{10, 20, 50, 60} {
		t.Errorf("layer = %+v, want angle 10 20 30, shear 0.5, focal length 500, projection 2, window 10,20,50,60", got)
	}
}

func TestStoryboardPlayer_NoWindowAndNoProjectionMeanNone(t *testing.T) {
	p := newSB(sbFile(storyboard.SceneDef{}, nil, sbScene(20, sbSprite(1))))
	p.Tick()
	got := p.View().Layers[0]
	if got.Window != [4]float32{} || got.Projection != 0 {
		t.Errorf("window %v projection %d, want none and 0", got.Window, got.Projection)
	}
}

// A layer's palfx is never shown: storyboard.reset copies it into the Anim's
// PalFX and calls clear(), which overwrites time, add, mul... with the
// defaults (storyboard.go:693-702, image.go:81-88), and refresh disables a
// PalFX of time 0 (image.go:287-291 @ 54d4148a). A layer with a palfx plays
// exactly as one without.
func TestStoryboardPlayer_ALayerPalFxIsClearedAtResetAndChangesNothing(t *testing.T) {
	plain := sbSprite(1)
	fx := sbSprite(1)
	fx.PalFx = storyboard.PalFx{Time: -1, Color: 0, Hue: 128, Add: [3]int{255, 0, 0}, Mul: [3]int{0, 256, 256}, InvertAll: true}
	a := newSB(sbFile(storyboard.SceneDef{}, nil, sbScene(20, plain)))
	b := newSB(sbFile(storyboard.SceneDef{}, nil, sbScene(20, fx)))
	for tick := 1; tick <= 5; tick++ {
		a.Tick()
		b.Tick()
		if got, want := b.View().Layers[0], a.View().Layers[0]; got != want {
			t.Fatalf("tick %d: layer with palfx %+v, want %+v", tick, got, want)
		}
	}
}

// fadeAnims are animation 7, of length 5 (3 and 2 ticks) with a frame offset,
// and animation 8, of length 3.
var fadeAnims = []air.Animation{
	{Number: 7, Frames: []air.Frame{{Group: 30, Image: 0, X: 5, Y: 6, Time: 3}, {Group: 31, Image: 1, Time: 2}}},
	{Number: 8, Frames: []air.Frame{{Group: 40, Image: 0, Time: 3}}},
}

// fadeAnimGroups ticks the player n times and returns the group of the fade's
// animation after each tick, -1 when none shows.
func fadeAnimGroups(p *StoryboardPlayer, n int) []int {
	var shown []int
	for range n {
		p.Tick()
		if !p.Active() {
			break
		}
		group := -1
		if p.View().HasFadeAnim {
			group = p.View().FadeAnim.Group
		}
		shown = append(shown, group)
	}
	return shown
}

func TestStoryboardPlayer_AFadeOutAnimationLongerThanItsTimeSetsTheFadeLengthAndDrawsNoRectangle(t *testing.T) {
	scene := sbScene(10, sbSprite(10))
	scene.FadeOut = storyboard.Fade{Time: 2, Color: [3]int{1, 2, 3}, Anim: 7}
	p := newSB(sbFile(storyboard.SceneDef{}, fadeAnims, scene))
	// The fade lasts the animation's 5 ticks (rect.go:34-69 @ 54d4148a), so
	// it starts at end.time - 5 = 5, on tick 6, and the scene ends on tick 11.
	// The animation shows time 0 on its first two ticks (the first step's
	// update is dropped, anim.go:2579-2582), then 1, 2 and 3: the second
	// frame, which starts at time 3, shows on the last tick.
	got := fadeAnimGroups(p, 10)
	want := []int{-1, -1, -1, -1, -1, 30, 30, 30, 30, 31}
	if !slices.Equal(got, want) {
		t.Errorf("fade animation groups %v, want %v", got, want)
	}
	if p.View().FadeAlpha != 0 {
		t.Errorf("fade alpha %v, want no rectangle with an animation", p.View().FadeAlpha)
	}
	if p.Tick(); p.Active() {
		t.Error("still playing on tick 11")
	}
}

func TestStoryboardPlayer_AFadeAnimationShorterThanItsTimeReplacesTheColorFade(t *testing.T) {
	scene := sbScene(30, sbSprite(10))
	scene.FadeIn = storyboard.Fade{Time: 8, Color: [3]int{9, 8, 7}, Anim: 8}
	p := newSB(sbFile(storyboard.SceneDef{}, fadeAnims, scene))
	// The animation lasts 3 ticks: the fade has 3 steps and is drawn once
	// more, as every fade is (remaining 3, 2, 1, 0), with no color.
	got := fadeAnimGroups(p, 5)
	if want := []int{40, 40, 40, 40, -1}; !slices.Equal(got, want) {
		t.Errorf("fade animation groups %v, want %v", got, want)
	}
	if p.View().FadeAlpha != 0 {
		t.Errorf("fade alpha %v, want 0", p.View().FadeAlpha)
	}
}

func TestStoryboardPlayer_AFadeAnimationDrawsAtTheFramesOffset(t *testing.T) {
	scene := sbScene(30, sbSprite(10))
	scene.FadeIn = storyboard.Fade{Anim: 7}
	p := newSB(sbFile(storyboard.SceneDef{}, fadeAnims, scene))
	p.Tick()
	if a := p.View().FadeAnim; a.X != 5 || a.Y != 6 || a.Scale != [2]float32{1, 1} || a.Facing != 1 {
		t.Errorf("fade animation %+v, want the frame's offset 5,6 at scale 1 facing right", a)
	}
}

func TestStoryboardPlayer_AFadeAnimationIsScaledFromItsLocalcoordToTheStoryboards(t *testing.T) {
	// The fade's Anim is set up by SetAnim with the fade's localcoord, else the
	// storyboard's (iniutils.go:2760-2767, 2166), offset 0, scale 1 and facing
	// 1 (the scene has none of those fields, 2168-2170); SetLocalcoord makes
	// localScale width/320 (anim.go:2455) and SetScale divides the scale by it
	// (anim.go:2474-2475); Draw puts the frame's offset times that scale
	// (anim.go:1092) in the 320 space, which the storyboard's view holds
	// multiplied by its own localScale.
	cases := []struct {
		name         string
		view, fade   [2]int
		wantScale    float32
		wantX, wantY float32
	}{
		{"fade in the storyboard's localcoord", [2]int{640, 480}, [2]int{0, 0}, 1, 5, 6},
		{"fade in a coarser localcoord", [2]int{640, 480}, [2]int{320, 240}, 2, 10, 12},
		{"fade in a finer localcoord", [2]int{640, 480}, [2]int{1280, 960}, 0.5, 2.5, 3},
	}
	for _, c := range cases {
		scene := sbScene(30, sbSprite(10))
		scene.FadeIn = storyboard.Fade{Anim: 7, Localcoord: c.fade}
		file := sbFile(storyboard.SceneDef{}, fadeAnims, scene)
		file.Storyboard.Info.Localcoord = c.view
		p := newSB(file)
		p.Tick()
		a := p.View().FadeAnim
		if a.Scale != [2]float32{c.wantScale, c.wantScale} || a.X != c.wantX || a.Y != c.wantY || a.Frame != [2]float32{c.wantX, c.wantY} {
			t.Errorf("%s: fade animation %+v, want scale %v at %v,%v", c.name, a, c.wantScale, c.wantX, c.wantY)
		}
	}
}

// The fade animation is placed from its own localcoord's left edge: Anim.SetPos
// adds offsetX of the fade's localcoord (anim.go:2447-2463 @ 54d4148a), and the
// storyboard's view holds the storyboard's offsetX less, in its own pixels
// (localcoordOffsetX, common.go:2010-2012). Worked by hand: a 384x224
// storyboard has localScale 298.667/320 = 0.9333 and offsetX -(384*320/298.667
// - 320)/2 = -45.714; a 320x240 fade has localScale 1 and offsetX 0, so it is
// 45.714*0.9333 = 42.667 to the right and its frame offset 5,6 is times 0.9333.
func TestStoryboardPlayer_AFadeAnimationIsPlacedFromItsLocalcoordsLeftEdge(t *testing.T) {
	cases := []struct {
		name         string
		view, fade   [2]int
		wantX, wantY float32
	}{
		{"narrower fade in a wide storyboard", [2]int{384, 224}, [2]int{320, 240}, 47.3333, 5.6},
		{"fade of the storyboard's own localcoord", [2]int{384, 224}, [2]int{384, 224}, 5, 6},
		{"fade without a localcoord", [2]int{384, 224}, [2]int{0, 0}, 5, 6},
		{"wide fade in a 4:3 storyboard", [2]int{320, 240}, [2]int{384, 224}, -40.3571, 6.4286},
		{"fade with an unusable localcoord", [2]int{384, 224}, [2]int{-5, -5}, 47.3333, 5.6},
		{"fade with a zero height", [2]int{384, 224}, [2]int{320, 0}, 47.3333, 5.6},
	}
	for _, c := range cases {
		scene := sbScene(30, sbSprite(10))
		scene.FadeIn = storyboard.Fade{Anim: 7, Localcoord: c.fade}
		file := sbFile(storyboard.SceneDef{}, fadeAnims, scene)
		file.Storyboard.Info.Localcoord = c.view
		p := newSB(file)
		p.Tick()
		a := p.View().FadeAnim
		if math.Abs(float64(a.X-c.wantX)) > 1e-3 || math.Abs(float64(a.Y-c.wantY)) > 1e-3 {
			t.Errorf("%s: fade animation at %v,%v, want %v,%v", c.name, a.X, a.Y, c.wantX, c.wantY)
		}
	}
}

func TestStoryboardPlayer_AFadeWithoutAnimationOrWithAnUnknownOneIsAColorFadeOnly(t *testing.T) {
	for _, anim := range []int{-1, 99} {
		scene := sbScene(30, sbSprite(10))
		scene.FadeIn = storyboard.Fade{Time: 4, Color: [3]int{9, 8, 7}, Anim: anim}
		p := newSB(sbFile(storyboard.SceneDef{}, fadeAnims, scene))
		p.Tick()
		if p.View().HasFadeAnim || p.View().FadeAlpha != 1 {
			t.Errorf("anim %d: has animation %v, alpha %v; want a color fade at 1", anim, p.View().HasFadeAnim, p.View().FadeAlpha)
		}
	}
}

// Ikemen GO plays a fade's sound from the motif's sound file, sys.motif.Snd
// (Fade.step, rect.go:107-114 @ 54d4148a), which the game does not have: the
// storyboard's own sound file is never asked, whatever the fade names (ADR 050).
func TestStoryboardPlayer_AFadePlaysNoSoundEvenWhenTheStoryboardsFileHasIt(t *testing.T) {
	files := character.StoryboardFiles{Sounds: []character.SoundGroup{{Index: 1, Sounds: []character.Sound{{Group: 1, Sample: 2, SampleRate: 22050, Channels: 1, PCM: []int16{1, 2}}}}}}
	for _, sound := range [][2]int{{1, 2}, {1, 3}, {-1, 2}, {1, -1}} {
		scene := sbScene(10, sbSprite(10))
		scene.FadeIn = storyboard.Fade{Time: 4, Anim: -1, Sound: sound}
		scene.FadeOut = storyboard.Fade{Time: 4, Anim: -1, Sound: sound}
		p := NewStoryboardPlayer(sbFile(storyboard.SceneDef{}, nil, scene), files, fstest.MapFS{}, func(n int) int { return 0 })
		var cues []StoryboardSound
		for p.Active() {
			p.Tick()
			cues = p.DrainSounds(cues)
			if len(cues) != 0 {
				t.Errorf("sound %v: cues %+v, want none", sound, cues)
			}
		}
	}
}

func TestStoryboardPlayer_MusicCommandCarriesTheFileRateOnlyWhenTheTrackCountsSamples(t *testing.T) {
	rate := func(track storyboard.Track, data []byte) int {
		scene := sbScene(5, sbSprite(1))
		scene.Music = []storyboard.Track{track}
		p := NewStoryboardPlayer(sbFile(storyboard.SceneDef{}, nil, scene), character.StoryboardFiles{}, fstest.MapFS{"t.ogg": {Data: data}}, func(n int) int { return 0 })
		p.Tick()
		cues := p.DrainMusic(nil)
		if len(cues) != 1 {
			t.Fatalf("music cues %+v, want one", cues)
		}
		return cues[0].SampleRate
	}
	ogg := oggHeader(48000)
	track := storyboard.Track{File: "t.ogg", Loop: 1, Volume: 100, FreqMul: 1, LoopCount: -1}
	if got := rate(track, ogg); got != 0 {
		t.Errorf("a track with no sample count carries rate %d, want 0", got)
	}
	track.LoopStart = 1000
	if got := rate(track, ogg); got != 48000 {
		t.Errorf("a track with loopstart carries rate %d, want the file's 48000", got)
	}
	track.LoopStart, track.StartPosition = 0, 5
	if got := rate(track, ogg); got != 48000 {
		t.Errorf("a track with startposition carries rate %d, want 48000", got)
	}
	if got := rate(track, []byte("not a known format")); got != 0 {
		t.Errorf("a file of an unknown format carries rate %d, want 0 (plays whole)", got)
	}
}

func TestStoryboardPlayer_SoundPanFollowsTheGameWidthAndIsHeldToTheFullPan(t *testing.T) {
	// Pan in game pixels from the center, balance 2*x/gameWidth at 30%
	// (SoundEffect.updatePan, sound.go:1013-1026; soundPanView.width is
	// sys.gameWidth, sound.go:1131-1141, system.go:965-966 @ 54d4148a),
	// whatever the storyboard's localcoord: the game's view is 320 wide.
	cases := []struct {
		name  string
		pan   float32
		width int
		want  float32
	}{
		{"centered", 0, 320, 0},
		{"edge of a 320 view", 160, 320, 0.3},
		{"half of a 640 storyboard", 160, 640, 0.3},
		{"left of a 640 storyboard", -80, 640, -0.15},
		{"far past the edge to the right", 100000, 320, 1},
		{"far past the edge to the left", -100000, 320, -1},
	}
	files := character.StoryboardFiles{Sounds: []character.SoundGroup{{Index: 1, Sounds: []character.Sound{{Group: 1, Sample: 2, SampleRate: 22050, Channels: 1, PCM: []int16{1, 2}}}}}}
	for _, c := range cases {
		file := sbFile(storyboard.SceneDef{}, nil, sbScene(5, sbSprite(1)))
		file.Storyboard.Info.Localcoord = [2]int{c.width, c.width * 3 / 4}
		file.Storyboard.Scenes[0].Sounds = []storyboard.Sound{{Value: [2]int{1, 2}, Pan: c.pan, VolumeScale: 100}}
		p := NewStoryboardPlayer(file, files, fstest.MapFS{}, func(n int) int { return 0 })
		p.Tick()
		cues := p.DrainSounds(nil)
		if len(cues) != 1 || cues[0].Pan != c.want {
			t.Errorf("%s: cues %+v, want one panned %v", c.name, cues, c.want)
		}
	}
}

// pressedScene is the scene a storyboard shows after name was pressed on its
// second tick, and whether it still plays.
func pressedScene(def storyboard.SceneDef, name string) (group int, active bool) {
	p := longScenes(def)
	p.Tick()
	p.PressButton(name)
	p.Tick()
	if !p.Active() {
		return 0, false
	}
	return p.View().Layers[0].Group, true
}

// key.skip and key.cancel are checked against the button pressed
// (storyboard.go:857-865 @ 54d4148a: uiRawInput(Key.Skip, -1), Key.Cancel).
func TestStoryboardPlayer_PressButtonChecksTheNameAgainstSkipAndCancelKeys(t *testing.T) {
	def := storyboard.SceneDef{SkipKeys: []string{"x"}, CancelKeys: []string{"a"}}
	if g, active := pressedScene(def, "x"); !active || g != 11 {
		t.Errorf("x: group %d active %v, want scene 2 and still playing (skip only)", g, active)
	}
	if _, active := pressedScene(def, "a"); active {
		t.Error("a did not cancel the storyboard")
	}
	if g, active := pressedScene(def, "b"); !active || g != 10 {
		t.Errorf("b: group %d active %v, want nothing to change", g, active)
	}
}

func TestStoryboardPlayer_PressButtonKeepsTheDefaultKeys(t *testing.T) {
	// defaultStoryboard.ini:2-3 @ 54d4148a: key.skip = s, key.cancel = a, b, c, x, y, z, m.
	if g, active := pressedScene(storyboard.SceneDef{}, "s"); !active || g != 11 {
		t.Errorf("s: group %d active %v, want scene 2", g, active)
	}
	for _, name := range []string{"a", "b", "c", "x", "y", "z"} {
		if _, active := pressedScene(storyboard.SceneDef{}, name); active {
			t.Errorf("%s did not cancel by default", name)
		}
	}
}

func TestStoryboardPlayer_PressButtonIgnoresANameTheGameHasNoButtonFor(t *testing.T) {
	def := storyboard.SceneDef{SkipKeys: []string{"d", "w", "m"}, CancelKeys: []string{"d", "w", "m"}}
	for _, name := range []string{"d", "w", "m", "", "start", "A"} {
		if g, active := pressedScene(def, name); !active || g != 10 {
			t.Errorf("%q: group %d active %v, want nothing to change", name, g, active)
		}
	}
}

func TestStoryboardPlayer_PressButtonOfTwoButtonsInOneTickSkipsAndCancels(t *testing.T) {
	p := longScenes(storyboard.SceneDef{SkipKeys: []string{"x"}, CancelKeys: []string{"a"}})
	p.Tick()
	p.PressButton("x")
	p.PressButton("a")
	p.Tick()
	if p.Active() {
		t.Error("a cancel and a skip in one tick left the storyboard playing")
	}
}
