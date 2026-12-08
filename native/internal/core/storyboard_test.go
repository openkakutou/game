package core

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/openkakutou/character"
	"github.com/openkakutou/character/storyboard"
	"github.com/openkakutou/game/native/internal/game"
	"github.com/openkakutou/sff"
)

// storyboardReply is the "storyboard" value of a frame.
type storyboardReply struct {
	ID     int         `json:"id"`
	Width  int         `json:"width"`
	Height int         `json:"height"`
	Ops    [][]any     `json:"ops"`
	Music  [][]any     `json:"music"`
	Sounds [][]float64 `json:"sounds"`
}

type storyboardFrameReply struct {
	Screen     string           `json:"screen"`
	Storyboard *storyboardReply `json:"storyboard"`
}

func storyboardOf(t *testing.T, c *Core) storyboardFrameReply {
	t.Helper()
	var f storyboardFrameReply
	if err := json.Unmarshal([]byte(c.Frame(`{}`)), &f); err != nil {
		t.Fatal(err)
	}
	return f
}

// fighterSprite is a sprite of the fixture fighter's sheet and its size.
func fighterSprite(t *testing.T) (group, image, width, height int) {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(content, "chars", "fighter", "fighter.sff"))
	if err != nil {
		t.Fatal(err)
	}
	groups, err := sff.Load(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	for _, g := range groups {
		for _, sp := range g.Sprites {
			if sp.Width > 0 && sp.Height > 0 {
				return sp.Group, sp.Image, sp.Width, sp.Height
			}
		}
	}
	t.Fatal("the fixture sheet has no sprite")
	return 0, 0, 0, 0
}

// showStoryboard makes the flow of c show a storyboard of one scene: a clear
// color, one still layer of the fixture fighter's sprite at 10,20, a fade-out
// from the second tick on and the music story/music.wav at 50%, looping.
// The player has ticked once.
func showStoryboard(t *testing.T, c *Core) (group, image int) {
	t.Helper()
	group, image, _, _ = fighterSprite(t)
	sheet, err := os.ReadFile(filepath.Join(content, "chars", "fighter", "fighter.sff"))
	if err != nil {
		t.Fatal(err)
	}
	c.Mount("story/story.sff", sheet)
	c.Mount("story/music.wav", []byte("RIFF"))
	scene := storyboard.Scene{
		EndTime: 30, ClearColor: [3]int{1, 2, 3},
		FadeIn: storyboard.Fade{Anim: -1}, FadeOut: storyboard.Fade{Anim: -1},
		Layers: []storyboard.Layer{{Anim: -1, Spr: [2]int{group, image}, Offset: [2]float32{10, 20}, Facing: 1, Scale: [2]float32{1, 1}}},
		Music:  []storyboard.Track{{File: "music.wav", Loop: 1, Volume: 50}},
		Sounds: []storyboard.Sound{{Value: [2]int{3, 1}, VolumeScale: 80}},
	}
	file := &character.StoryboardFile{File: "story.def", Dir: "story", Storyboard: storyboard.Storyboard{
		SceneDef: storyboard.SceneDef{SpriteFile: "story.sff"}, Scenes: []storyboard.Scene{scene},
	}}
	fsys := c.flow.files
	files, err := game.LoadStoryboardAssets(fsys, file)
	if err != nil {
		t.Fatal(err)
	}
	files.Sounds = []character.SoundGroup{{Index: 3, Sounds: []character.Sound{{Group: 3, Sample: 1, SampleRate: 11025, Channels: 1, BitsPerSample: 16, PCM: []int16{1, -2, 3}}}}}
	flow := c.flow.flow
	flow.Storyboard = game.NewStoryboardPlayer(file, files, fsys, func(int) int { return 0 })
	flow.Screen = game.ScreenStoryboard
	flow.Storyboard.Tick()
	return group, image
}

func TestFrame_CarriesTheStoryboardPlayingAsAScreenWithItsOpsMusicAndSounds(t *testing.T) {
	c := startedFlow(t)
	group, image := showStoryboard(t, c)
	_, _, width, height := fighterSprite(t)
	got := storyboardOf(t, c)
	if got.Screen != "storyboard" {
		t.Errorf("screen = %q, want storyboard", got.Screen)
	}
	sb := got.Storyboard
	if sb == nil {
		t.Fatal("storyboard is null while one plays")
	}
	if sb.ID != 1 || sb.Width != 320 || sb.Height != 240 {
		t.Errorf("id %d, view %dx%d; want 1, 320x240", sb.ID, sb.Width, sb.Height)
	}
	if len(sb.Ops) != 2 {
		t.Fatalf("ops = %v, want the clear color then the layer", sb.Ops)
	}
	equalNums(t, nums(sb.Ops[0]), 0, 0, 0, 320, 240, 1, 2, 3, 1)
	sprite := nums(sb.Ops[1])
	if sprite[0] != 1 || sprite[1] != float64(group) || sprite[2] != float64(image) || sprite[5] != float64(width) || sprite[6] != float64(height) || len(sprite) != 11 {
		t.Errorf("sprite op = %v, want [1,%d,%d,x,y,%d,%d,flipX,flipY,blend,alpha]", sprite, group, image, width, height)
	}
	if len(sb.Music) != 1 || sb.Music[0][0] != 1.0 || sb.Music[0][1] != "story/music.wav" || sb.Music[0][2] != 1.0 || sb.Music[0][3] != 50.0 {
		t.Errorf("music = %v, want [[1,\"story/music.wav\",1,50]]", sb.Music)
	}
	if len(sb.Sounds) != 1 {
		t.Fatalf("sounds = %v, want the sound at tick 0", sb.Sounds)
	}
	equalNums(t, sb.Sounds[0], 3, 1, 80)
	// The commands went out once.
	if again := storyboardOf(t, c).Storyboard; len(again.Music) != 0 || len(again.Sounds) != 0 {
		t.Errorf("music %v and sounds %v again, want none", again.Music, again.Sounds)
	}
}

func TestFrame_CarriesNoStoryboardOutsideOne(t *testing.T) {
	c := startedFlow(t)
	if got := storyboardOf(t, c); got.Storyboard != nil || got.Screen != "title" {
		t.Errorf("screen %q storyboard %+v, want the title and null", got.Screen, got.Storyboard)
	}
}

func TestFrame_TheLastMusicStopOfAStoryboardThatEndedStillGoesOutOnTheNextScreen(t *testing.T) {
	c := startedFlow(t)
	showStoryboard(t, c)
	storyboardOf(t, c)
	flow := c.flow.flow
	flow.Storyboard.File.Storyboard.SceneDef.StopMusic = true
	for flow.Storyboard.Active() {
		flow.Storyboard.Tick()
	}
	flow.Storyboard, flow.Screen = nil, game.ScreenTitle
	got := storyboardOf(t, c)
	if got.Screen != "title" || got.Storyboard == nil {
		t.Fatalf("screen %q storyboard %+v, want the title carrying the last commands", got.Screen, got.Storyboard)
	}
	if len(got.Storyboard.Music) != 1 || got.Storyboard.Music[0][0] != 0.0 || len(got.Storyboard.Ops) != 0 {
		t.Errorf("music %v ops %v, want [[0]] (stop) and no ops", got.Storyboard.Music, got.Storyboard.Ops)
	}
	if again := storyboardOf(t, c); again.Storyboard != nil {
		t.Errorf("storyboard %+v the frame after, want null", again.Storyboard)
	}
}

func TestFrame_AStoryboardThatEndedWithMusicOnLeavesNoCommandBehind(t *testing.T) {
	c := startedFlow(t)
	showStoryboard(t, c)
	storyboardOf(t, c)
	flow := c.flow.flow
	for flow.Storyboard.Active() {
		flow.Storyboard.Tick()
	}
	flow.Storyboard, flow.Screen = nil, game.ScreenTitle
	if got := storyboardOf(t, c); got.Storyboard != nil {
		t.Errorf("storyboard %+v, want null: stopmusic is off, the music goes on", got.Storyboard)
	}
}

func TestStoryboardSprite_DecodesASpriteOfTheShownStoryboardsSheet(t *testing.T) {
	c := startedFlow(t)
	group, image := showStoryboard(t, c)
	_, _, width, height := fighterSprite(t)
	storyboardOf(t, c)
	got := c.StoryboardSprite(group, image)
	if got.Err != "" || got.Width != width || got.Height != height || len(got.Pixels) != width*height*4 {
		t.Errorf("sprite %dx%d with %d bytes, error %q; want %dx%d", got.Width, got.Height, len(got.Pixels), got.Err, width, height)
	}
	if missing := c.StoryboardSprite(9999, 9999); missing.Err == "" {
		t.Error("an absent sprite decoded")
	}
}

func TestStoryboardSprite_FailsWhenNoStoryboardIsShown(t *testing.T) {
	c := startedFlow(t)
	storyboardOf(t, c)
	if got := c.StoryboardSprite(0, 0); got.Err == "" {
		t.Error("a sprite decoded with no storyboard shown")
	}
}

func TestStoryboardSound_ReturnsThePCMOfTheShownStoryboardsSample(t *testing.T) {
	c := startedFlow(t)
	showStoryboard(t, c)
	storyboardOf(t, c)
	var got struct {
		OK    bool            `json:"ok"`
		Sound character.Sound `json:"sound"`
	}
	if err := json.Unmarshal([]byte(c.StoryboardSound(3, 1)), &got); err != nil {
		t.Fatal(err)
	}
	if !got.OK || got.Sound.SampleRate != 11025 || len(got.Sound.PCM) != 3 || got.Sound.PCM[1] != -2 {
		t.Errorf("sound = %+v, want the 3 samples at 11025 Hz", got)
	}
	if reply := decode(t, c.StoryboardSound(3, 2)); reply["ok"] != false {
		t.Errorf("an absent sample replied %v, want a failure", reply)
	}
}

func TestStoryboardMusic_ReadsAMountedFileAndNothingElse(t *testing.T) {
	c := startedFlow(t)
	c.Mount("story/music.wav", []byte("RIFFdata"))
	data, err := c.StoryboardMusic("story/music.wav")
	if err != nil || string(data) != "RIFFdata" {
		t.Errorf("music = %q, %v; want the mounted bytes", data, err)
	}
	if _, err := c.StoryboardMusic("story/absent.wav"); err == nil {
		t.Error("an unmounted file read without an error")
	}
}
