package core

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/openkakutou/character"
	"github.com/openkakutou/character/storyboard"
	"github.com/openkakutou/game/native/internal/game"
	"github.com/openkakutou/game/native/internal/storyboardview"
	"github.com/openkakutou/sff"
	"golang.org/x/image/font/gofont/goregular"
)

// storyboardReply is the "storyboard" value of a frame.
type storyboardReply struct {
	ID     int         `json:"id"`
	Width  float64     `json:"width"`
	Height float64     `json:"height"`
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

// wavOfRate is the header of a WAVE file of that sample rate.
func wavOfRate(rate uint32) []byte {
	data := []byte("RIFF\x00\x00\x00\x00WAVEfmt \x10\x00\x00\x00\x01\x00\x02\x00")
	return binary.LittleEndian.AppendUint32(data, rate)
}

// showStoryboard makes the flow of c show a storyboard of one scene: a clear
// color, one still layer of the fixture fighter's sprite at 10,20, a fade-out
// from the second tick on and the music story/music.wav at 50%, looping.
// The player has ticked once.
func showStoryboard(t *testing.T, c *Core) (group, image int) {
	t.Helper()
	return showStoryboardAt(t, c, [2]int{})
}

// showStoryboardAt is showStoryboard for a storyboard of that localcoord.
func showStoryboardAt(t *testing.T, c *Core, localcoord [2]int) (group, image int) {
	t.Helper()
	group, image, _, _ = fighterSprite(t)
	sheet, err := os.ReadFile(filepath.Join(content, "chars", "fighter", "fighter.sff"))
	if err != nil {
		t.Fatal(err)
	}
	c.Mount("story/story.sff", sheet)
	c.Mount("story/music.wav", wavOfRate(22050))
	scene := storyboard.Scene{
		EndTime: 30, ClearColor: [3]int{1, 2, 3}, ClearTrans: "default", ClearAlpha: [2]int{255, 0},
		FadeIn: storyboard.Fade{Anim: -1}, FadeOut: storyboard.Fade{Anim: -1},
		Layers: []storyboard.Layer{{Anim: -1, Spr: [2]int{group, image}, Offset: [2]float32{10, 20}, Facing: 1, Scale: [2]float32{1, 1}}},
		Music:  []storyboard.Track{{File: "music.wav", Loop: 1, Volume: 50, LoopStart: 100, LoopEnd: 900, StartPosition: 50, FreqMul: 1.5, LoopCount: 3}},
		Sounds: []storyboard.Sound{{Value: [2]int{3, 1}, VolumeScale: 80, Pan: -160, StartPosition: 7}},
	}
	file := &character.StoryboardFile{File: "story.def", Dir: "story", Storyboard: storyboard.Storyboard{
		Info:     storyboard.Info{Localcoord: localcoord},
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
		t.Errorf("id %d, view %vx%v; want 1, 320x240", sb.ID, sb.Width, sb.Height)
	}
	if len(sb.Ops) != 2 {
		t.Fatalf("ops = %v, want the clear color then the layer", sb.Ops)
	}
	equalNums(t, nums(sb.Ops[0]), 0, 0, 0, 320, 240, 1, 2, 3, 1, 0, 0)
	sprite := nums(sb.Ops[1])
	if sprite[0] != 1 || sprite[1] != float64(group) || sprite[2] != float64(image) || sprite[5] != float64(width) || sprite[6] != float64(height) || len(sprite) != 11 {
		t.Errorf("sprite op = %v, want [1,%d,%d,x,y,%d,%d,flipX,flipY,blend,alpha]", sprite, group, image, width, height)
	}
	want := []any{1.0, "story/music.wav", 1.0, 50.0, 100.0, 900.0, 50.0, 1.5, 3.0, 22050.0}
	if len(sb.Music) != 1 || !slices.Equal(sb.Music[0], want) {
		t.Errorf("music = %v, want [%v]", sb.Music, want)
	}
	if len(sb.Sounds) != 1 {
		t.Fatalf("sounds = %v, want the sound at tick 0", sb.Sounds)
	}
	equalNums(t, sb.Sounds[0], 3, 1, 80, -0.3, 7)
	// The commands went out once.
	if again := storyboardOf(t, c).Storyboard; len(again.Music) != 0 || len(again.Sounds) != 0 {
		t.Errorf("music %v and sounds %v again, want none", again.Music, again.Sounds)
	}
}

// The view of a storyboard wider than 4:3 is the 4:3 canvas holding its 16:9
// picture (storyboardview.View.Size), so its size is fractional: 224*16/9 and
// 224*4/3 for a 384x224 one. The clear color covers the picture only.
func TestFrame_AWideStoryboardCarriesItsFractionalCanvasSize(t *testing.T) {
	cases := []struct {
		name          string
		localcoord    [2]int
		width, height float64
	}{
		{"384x224", [2]int{384, 224}, 398.2222, 298.6667},
		{"1280x720", [2]int{1280, 720}, 1280, 960},
		{"640x480", [2]int{640, 480}, 640, 480},
	}
	for _, tc := range cases {
		core := startedFlow(t)
		showStoryboardAt(t, core, tc.localcoord)
		sb := storyboardOf(t, core).Storyboard
		if sb == nil || math.Abs(sb.Width-tc.width) > 1e-3 || math.Abs(sb.Height-tc.height) > 1e-3 {
			t.Errorf("%s: storyboard %+v, want view %vx%v", tc.name, sb, tc.width, tc.height)
			continue
		}
		clearRect := nums(sb.Ops[0])
		wantH := float64(tc.localcoord[1])
		if clearRect[1] != 0 || math.Abs(clearRect[2]-(sb.Height-wantH)/2) > 1e-3 || math.Abs(clearRect[4]-wantH) > 1e-3 {
			t.Errorf("%s: clearRect rectangle %v, want it over the picture, %v high and centered", tc.name, clearRect, wantH)
		}
	}
}

// screenAfter is the screen of the frame req gives to a storyboard shown with
// key.cancel = a and no key.skip, whose only end is its 30 ticks.
func screenAfter(t *testing.T, req string) string {
	t.Helper()
	c := startedFlow(t)
	showStoryboard(t, c)
	def := &c.flow.flow.Storyboard.File.Storyboard.SceneDef
	def.SkipKeys, def.CancelKeys = []string{}, []string{"a"}
	var f storyboardFrameReply
	if err := json.Unmarshal([]byte(c.Frame(req)), &f); err != nil {
		t.Fatal(err)
	}
	return f.Screen
}

// A button of the request is checked by its name against key.cancel
// (storyboard.go:857-865 @ 54d4148a), whoever's device it came from.
func TestFrame_AStoryboardButtonCancelsOnlyWhenKeyCancelNamesIt(t *testing.T) {
	if got := screenAfter(t, `{"storyboardButtons":["a"],"elapsedMs":17}`); got == "storyboard" {
		t.Error("a, listed by key.cancel, did not cancel")
	}
	for _, req := range []string{
		`{"storyboardButtons":["b","x","s"],"elapsedMs":17}`,
		`{"storyboardButtons":[],"elapsedMs":17}`,
		`{"elapsedMs":17}`,
	} {
		if got := screenAfter(t, req); got != "storyboard" {
			t.Errorf("%s: screen %q, want the storyboard to go on", req, got)
		}
	}
}

func TestFrame_AStoryboardButtonIsNotKeptForTheNextFrame(t *testing.T) {
	c := startedFlow(t)
	showStoryboard(t, c)
	def := &c.flow.flow.Storyboard.File.Storyboard.SceneDef
	def.SkipKeys, def.CancelKeys = []string{}, []string{"a"}
	c.Frame(`{"storyboardButtons":["b"],"elapsedMs":17}`)
	c.flow.flow.Storyboard.File.Storyboard.SceneDef.CancelKeys = []string{"b"}
	if got := storyboardOf(t, c); got.Screen != "storyboard" {
		t.Errorf("screen %q: b of the frame before was pressed again", got.Screen)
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

// A sprite op is [1,group,image,x,y,w,h,flipX,flipY,blend,alpha], then the
// clip x,y,w,h when it has one, then the quad's eight numbers when it has one.
func TestAppendStoryboardOp_AddsTheClipThenTheQuadToASprite(t *testing.T) {
	sprite := storyboardview.Op{Kind: storyboardview.OpSprite, Group: 2, Image: 3, X: 10, Y: 20, W: 30, H: 40, FlipY: true, Blend: game.BlendAdd, Alpha: 0.5}
	clipped, quaded, both := sprite, sprite, sprite
	clipped.HasClip, clipped.Clip = true, [4]float32{1, 2, 3, 4}
	quaded.HasQuad, quaded.Quad = true, [8]float32{1, 2, 3, 4, 5, 6, 7, 8.5}
	both.HasClip, both.Clip, both.HasQuad, both.Quad = true, clipped.Clip, true, quaded.Quad
	tests := []struct {
		name string
		op   storyboardview.Op
		want string
	}{
		{"plain", sprite, `[1,2,3,10,20,30,40,0,1,1,0.5]`},
		{"clipped", clipped, `[1,2,3,10,20,30,40,0,1,1,0.5,1,2,3,4]`},
		{"quad", quaded, `[1,2,3,10,20,30,40,0,1,1,0.5,1,2,3,4,5,6,7,8.5]`},
		{"clipped quad", both, `[1,2,3,10,20,30,40,0,1,1,0.5,1,2,3,4,1,2,3,4,5,6,7,8.5]`},
	}
	for _, tc := range tests {
		if got := string(appendStoryboardOp(nil, &tc.op)); got != tc.want {
			t.Errorf("%s: op = %s, want %s", tc.name, got, tc.want)
		}
	}
}

func TestAppendStoryboardOp_NeverAddsAClipToARectangle(t *testing.T) {
	rect := storyboardview.Op{Kind: storyboardview.OpRect, W: 320, H: 240, R: 1, G: 2, B: 3, Alpha: 1, HasClip: true, Clip: [4]float32{1, 2, 3, 4}}
	if got, want := string(appendStoryboardOp(nil, &rect)), `[0,0,0,320,240,1,2,3,1,0,0]`; got != want {
		t.Errorf("op = %s, want %s", got, want)
	}
}

// A rectangle ends with its blend and the weight of what is behind it.
func TestAppendStoryboardOp_AddsTheBlendAndDestinationToARectangle(t *testing.T) {
	rect := storyboardview.Op{Kind: storyboardview.OpRect, W: 320, H: 240, R: 1, G: 2, B: 3, Alpha: 0.5, Blend: game.BlendSub, Dst: 0.25}
	if got, want := string(appendStoryboardOp(nil, &rect)), `[0,0,0,320,240,1,2,3,0.5,2,0.25]`; got != want {
		t.Errorf("op = %s, want %s", got, want)
	}
}

func TestAppendStoryboardMusic_ATrackWithoutFrequencyMultiplierPlaysAtSpeedOne(t *testing.T) {
	m := game.StoryboardMusic{Path: "a.ogg", Track: storyboard.Track{Loop: 1, Volume: 100, LoopCount: -1}}
	var got []any
	if err := json.Unmarshal(appendStoryboardMusic(nil, &m), &got); err != nil {
		t.Fatal(err)
	}
	if got[7] != 1.0 {
		t.Errorf("music command %v, want a frequency multiplier of 1 at index 7", got)
	}
}

// showText makes the flow of c show a one-scene storyboard whose one layer
// types text ("AB", textwindow when asked) in the font Font.def (Go Regular, 20
// px) mounted beside it. The player has ticked once.
func showText(t *testing.T, c *Core, window [4]int) {
	t.Helper()
	showTurnedText(t, c, window, 0)
}

// showTurnedText is showText with the text turned angle degrees.
func showTurnedText(t *testing.T, c *Core, window [4]int, angle float32) {
	t.Helper()
	c.Mount("story/Font.def", []byte("[Def]\nType = truetype\nSize = 20,20\nFile = Font.ttf\n"))
	c.Mount("story/Font.ttf", goregular.TTF)
	layer := storyboard.Layer{
		Key: "layer0", Anim: -1, Spr: [2]int{-1, 0}, Offset: [2]float32{10, 30}, Facing: 1, Scale: [2]float32{1, 1},
		LayerNo: 2, Angle: angle, Text: "AB", Font: [8]int{0, 0, 1, 255, 128, 0, 255, -1}, TextWrap: "w", TextWindow: window,
	}
	scene := storyboard.Scene{
		EndTime: 30, ClearColor: [3]int{-1, 0, 0}, ClearTrans: "default", ClearAlpha: [2]int{255, 0},
		FadeIn: storyboard.Fade{Anim: -1}, FadeOut: storyboard.Fade{Anim: -1}, Layers: []storyboard.Layer{layer},
	}
	file := &character.StoryboardFile{File: "story.def", Dir: "story", Storyboard: storyboard.Storyboard{
		SceneDef: storyboard.SceneDef{Fonts: []storyboard.Font{{Number: 0, File: "Font.def", Height: -1}}},
		Scenes:   []storyboard.Scene{scene},
	}}
	flow := c.flow.flow
	flow.Storyboard = game.NewStoryboardPlayer(file, character.StoryboardFiles{}, c.flow.files, func(int) int { return 0 })
	flow.Screen = game.ScreenStoryboard
	flow.Storyboard.Tick()
}

func TestFrame_ATextLayerIsOneGlyphOpEachWithItsFontColorAndClip(t *testing.T) {
	c := startedFlow(t)
	showText(t, c, [4]int{5, 6, 60, 90})
	sb := storyboardOf(t, c).Storyboard
	if sb == nil || len(sb.Ops) != 2 {
		t.Fatalf("ops = %+v, want the glyphs of AB (no textdelay)", sb)
	}
	op := nums(sb.Ops[0])
	if len(op) != 17 || op[0] != 2 || op[1] != 0 || op[2] != 20 || op[3] != 'A' {
		t.Fatalf("op = %v, want [2,0,20,65,x,y,w,h,r,g,b,alpha,smooth,clip x4]", op)
	}
	if op[8] != 255 || op[9] != 128 || op[10] != 0 || op[11] != 1 {
		t.Errorf("color and alpha = %v, want 255,128,0,1", op[8:12])
	}
	if op[12] != 1 {
		t.Errorf("smooth = %v, want 1 for a TrueType glyph", op[12])
	}
	equalNums(t, op[13:], 5, 6, 55, 84)
}

func TestFrame_AGlyphWithoutAWindowHasThirteenNumbers(t *testing.T) {
	c := startedFlow(t)
	showText(t, c, [4]int{})
	if op := nums(storyboardOf(t, c).Storyboard.Ops[0]); len(op) != 13 {
		t.Errorf("op = %v, want 13 numbers", op)
	}
}

func TestStoryboardGlyph_ReturnsTheWhitePixelsOfAGlyphOpAndFailsForWhatNoOpNames(t *testing.T) {
	c := startedFlow(t)
	showText(t, c, [4]int{})
	op := nums(storyboardOf(t, c).Storyboard.Ops[0])
	got := c.StoryboardGlyph(int(op[1]), int(op[2]), rune(op[3]))
	if got.Err != "" || got.Width < 10 || got.Height < 10 || len(got.Pixels) != got.Width*got.Height*4 {
		t.Fatalf("glyph = %q %dx%d, %d bytes", got.Err, got.Width, got.Height, len(got.Pixels))
	}
	lit := false
	for i := 0; i < len(got.Pixels); i += 4 {
		if got.Pixels[i+3] != 0 {
			lit = true
			if got.Pixels[i] != 255 || got.Pixels[i+1] != 255 || got.Pixels[i+2] != 255 {
				t.Fatalf("pixel %d is not white", i/4)
			}
		}
	}
	if !lit {
		t.Error("the glyph has no coverage")
	}
	for name, g := range map[string]SpritePixels{
		"a font number out of range": c.StoryboardGlyph(7, 20, 'A'),
		"a size no text has":         c.StoryboardGlyph(0, 0, 'A'),
		"a blank glyph":              c.StoryboardGlyph(0, 20, ' '),
	} {
		if g.Err == "" {
			t.Errorf("%s: no error", name)
		}
	}
}

func TestStoryboardGlyph_FailsWhenNoStoryboardIsShown(t *testing.T) {
	if got := startedFlow(t).StoryboardGlyph(0, 20, 'A'); got.Err == "" {
		t.Error("no error without a storyboard")
	}
}

// A turned text's glyph ends with its clip, then with the eight numbers of its
// quad, as a sprite's does.
func TestFrame_ATurnedGlyphEndsWithItsQuad(t *testing.T) {
	c := startedFlow(t)
	showTurnedText(t, c, [4]int{5, 6, 60, 90}, 90)
	op := nums(storyboardOf(t, c).Storyboard.Ops[0])
	if len(op) != 25 {
		t.Fatalf("op = %v, want 25 numbers: 13, the clip, the quad", op)
	}
	equalNums(t, op[13:17], 5, 6, 55, 84)
	// 90 degrees about the line start 10,30: the top left corner dx right of
	// and dy below it goes to (10+dy, 30-dx).
	x, y := op[4], op[5]
	equalNums(t, op[17:19], 10+(y-30), 30-(x-10))
}

func TestFrame_ATurnedGlyphWithoutAWindowHasTwentyOneNumbers(t *testing.T) {
	c := startedFlow(t)
	showTurnedText(t, c, [4]int{}, 90)
	if op := nums(storyboardOf(t, c).Storyboard.Ops[0]); len(op) != 21 {
		t.Errorf("op = %v, want 21 numbers", op)
	}
}
