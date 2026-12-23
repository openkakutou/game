package core

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"github.com/openkakutou/game/native/internal/game"
	"github.com/openkakutou/sff"
	"image/color"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const kfmDir = "../../testdata/reference/chars/kfm"

// withKFM mounts the reference Kung Fu Man (it has sounds, unlike the fixtures).
func withKFM(t *testing.T, c *Core) {
	t.Helper()
	entries, err := os.ReadDir(kfmDir)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		data, err := os.ReadFile(filepath.Join(kfmDir, e.Name()))
		if err != nil {
			t.Fatal(err)
		}
		c.Mount("chars/kfm/"+e.Name(), data)
	}
}

func objectAt(t *testing.T, v any, path ...any) map[string]any {
	t.Helper()
	m, ok := at(t, v, path...).(map[string]any)
	if !ok {
		t.Fatalf("%v is not an object in %v", path, v)
	}
	return m
}

// at walks a decoded JSON value by object keys and array indexes.
func at(t *testing.T, v any, path ...any) any {
	t.Helper()
	for _, p := range path {
		switch k := p.(type) {
		case string:
			m, ok := v.(map[string]any)
			if !ok {
				t.Fatalf("no key %q: %v", k, v)
			}
			v = m[k]
		case int:
			a, ok := v.([]any)
			if !ok || k >= len(a) {
				t.Fatalf("no index %d: %v", k, v)
			}
			v = a[k]
		}
	}
	return v
}

func TestLoadCharacter_ReturnsTheFixtureNameAndSprites(t *testing.T) {
	c := loaded(t)
	out := decode(t, c.LoadCharacter("chars/fighter/fighter.def"))
	if out["ok"] != true {
		t.Fatal(out)
	}
	char := objectAt(t, out, "character")
	if char["name"] != "fighter" {
		t.Errorf("name = %v", char["name"])
	}
	// 57x103 with its axis at (25,99): the sprite file's own header, also what the old WASM read.
	spr := objectAt(t, char, "sprites", 0, "sprites", 0)
	if spr["width"] != 57.0 || spr["height"] != 103.0 || spr["axisX"] != 25.0 || spr["axisY"] != 99.0 {
		t.Errorf("sprite = %v", spr)
	}
	// Lists are [] when empty, never null: the web iterates them.
	if sounds, ok := char["sounds"].([]any); !ok || len(sounds) != 0 {
		t.Errorf("sounds of a character with no sound file = %v, want []", char["sounds"])
	}
	for _, key := range []string{"stateDefs", "animations"} {
		if _, has := char[key]; has {
			t.Errorf("%s is not part of the drawing data", key)
		}
	}
}

func TestLoadCharacter_CarriesDecodedSoundsAsNumberArrays(t *testing.T) {
	c := New()
	withKFM(t, c)
	out := decode(t, c.LoadCharacter("chars/kfm/kfm.def"))
	if out["ok"] != true {
		t.Fatal(out)
	}
	char := objectAt(t, out, "character")
	if char["name"] != "Kung Fu Man" || len(char["sprites"].([]any)) != 60 {
		t.Errorf("kfm: name %v, %v sprites groups", char["name"], len(char["sprites"].([]any)))
	}
	groups := char["sounds"].([]any)
	if len(groups) != 8 {
		t.Fatalf("%d sound groups, want 8", len(groups))
	}
	snd := objectAt(t, groups, 1, "sounds", 0)
	if snd["group"] != 1.0 || snd["sample"] != 1.0 || snd["sampleRate"] != 11025.0 || snd["channels"] != 1.0 || snd["bitsPerSample"] != 8.0 {
		t.Errorf("sound (1,1) = %v", snd)
	}
	pcm := snd["pcm"].([]any)
	if len(pcm) != 2733 || pcm[1000] != -3072.0 || pcm[1001] != -4096.0 || pcm[1002] != -768.0 || pcm[1003] != -512.0 {
		t.Errorf("pcm: %d samples, [1000:1004] = %v", len(pcm), pcm[1000:1004])
	}
}

func TestLoadCharacter_ReportsAMissingOrBrokenDefAsAnError(t *testing.T) {
	c := loaded(t)
	c.Mount("chars/broken/broken.def", []byte("[Files]\nsprite = nothing.sff\nanim = nothing.air\n"))
	for _, def := range []string{"chars/ghost/ghost.def", "chars/broken/broken.def", ""} {
		if got := reason(t, c.LoadCharacter(def)); got == "" {
			t.Errorf("%q: empty reason", def)
		}
	}
}

func TestCharacterName_RepliesTheNameOnly(t *testing.T) {
	c := New()
	withKFM(t, c)
	out := decode(t, c.CharacterName("chars/kfm/kfm.def"))
	if out["ok"] != true || out["name"] != "Kung Fu Man" || len(out) != 2 {
		t.Errorf("reply = %v", out)
	}
}

func TestCharacterName_StillFailsOnACharacterTheLoadRejects(t *testing.T) {
	c := loaded(t)
	c.Mount("chars/broken/broken.def", []byte("[Files]\nsprite = nothing.sff\nanim = nothing.air\n"))
	for _, def := range []string{"chars/ghost/ghost.def", "chars/broken/broken.def"} {
		if got := reason(t, c.CharacterName(def)); !strings.Contains(got, def) {
			t.Errorf("reason %q does not name %q", got, def)
		}
	}
}

func TestLoadStage_ReturnsTheDrawingFieldsInDefOrder(t *testing.T) {
	c := loaded(t)
	out := decode(t, c.LoadStage("stages/arena.def"))
	if out["ok"] != true {
		t.Fatal(out)
	}
	st := objectAt(t, out, "stage")
	if st["name"] != "Training Room" || st["musicFile"] != "arena.wav" {
		t.Errorf("name/music = %v / %v", st["name"], st["musicFile"])
	}
	bg := objectAt(t, st, "bgDef")
	if bg["spriteFile"] != "stage0.sff" || bg["localCoordWidth"] != 320.0 || bg["localCoordHeight"] != 240.0 ||
		bg["zOffset"] != 220.0 || bg["zoomOut"] != 0.75 || bg["zoomIn"] != 1.5 || bg["xScale"] != 1.0 || bg["yScale"] != 1.0 || bg["modelFile"] != "" {
		t.Errorf("bgDef = %v", bg)
	}
	elements := st["elements"].([]any)
	if len(elements) != 3 {
		t.Fatalf("%d elements, want 3", len(elements))
	}
	cloud := objectAt(t, elements, 1)
	if cloud["name"] != "cloud" || cloud["type"] != "parallax" || cloud["deltaX"] != 0.5 || cloud["deltaY"] != 0.8 ||
		cloud["startX"] != 10.0 || cloud["startY"] != 20.0 || at(t, cloud, "sprite", "group") != 1.0 {
		t.Errorf("cloud = %v", cloud)
	}
	torch := objectAt(t, elements, 2)
	if torch["type"] != "anim" || torch["actionNumber"] != 200.0 {
		t.Errorf("torch = %v", torch)
	}
	// Action 200: sprite 2,0 for 10 ticks then 2,1 for 5, looping from frame 0; keyed by action number.
	anim := objectAt(t, st, "animations", "200")
	if anim["loopStart"] != 0.0 || at(t, anim, "frames", 1, "time") != 5.0 || at(t, anim, "frames", 1, "sprite", "image") != 1.0 {
		t.Errorf("animation 200 = %v", anim)
	}
	for _, key := range []string{"stageBoundaries", "author"} {
		if _, has := st[key]; has {
			t.Errorf("%q is not drawing data", key)
		}
	}
}

func TestLoadStage_MusicFileIsEmptyWithoutAMusicSection(t *testing.T) {
	c := loaded(t)
	c.Mount("stages/quiet.def", []byte("[Info]\nname = Quiet\n\n[BGDef]\nspr = quiet.sff\n"))
	st := objectAt(t, decode(t, c.LoadStage("stages/quiet.def")), "stage")
	if st["name"] != "Quiet" || st["musicFile"] != "" {
		t.Errorf("stage = %v", st)
	}
	if got := st["elements"]; got != nil && len(got.([]any)) != 0 {
		t.Errorf("elements = %v, want none", got)
	}
}

func TestLoadStage_ReportsAMissingStageAsAnError(t *testing.T) {
	c := loaded(t)
	if got := reason(t, c.LoadStage("stages/ghost.def")); !strings.Contains(got, "stages/ghost.def") {
		t.Errorf("reason = %q", got)
	}
}

func TestLoadStage_ElementsLineUpWithTheMatchStage(t *testing.T) {
	c, _ := matchOn(t, "stages/close.def")
	shown := objectAt(t, decode(t, c.LoadStage("stages/close.def")), "stage")["elements"].([]any)
	played := c.flow.flow.Stage.Elements
	if len(shown) != len(played) {
		t.Fatalf("%d elements for the web, %d in the match", len(shown), len(played))
	}
	for i, e := range played {
		if shown[i].(map[string]any)["name"] != e.Name {
			t.Errorf("element %d: %v, the match has %q", i, shown[i].(map[string]any)["name"], e.Name)
		}
	}
}

func sha(b []byte) string {
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}

// The expected sizes, pixels and hashes were read from the previous
// character and stage WASM builds on the same files.
func TestResolveSprites_DecodesFighterAndStageSheets(t *testing.T) {
	c := loaded(t)
	fighter := c.ResolveSprites("chars/fighter/fighter.sff", [][2]int{{0, 0}})[0]
	if fighter.Err != "" || fighter.Width != 57 || fighter.Height != 103 || len(fighter.Pixels) != 57*103*4 {
		t.Fatalf("fighter 0,0 = %dx%d, %d bytes, err %q", fighter.Width, fighter.Height, len(fighter.Pixels), fighter.Err)
	}
	if sha(fighter.Pixels) != "447230c4ca030fbb13bada85a3266391ff6cc5989c02097a1dfe9c158f52740c" {
		t.Errorf("fighter pixels hash %s", sha(fighter.Pixels))
	}
	at1010 := (10*57 + 10) * 4
	if got := fighter.Pixels[at1010 : at1010+4]; got[0] != 128 || got[1] != 128 || got[2] != 104 || got[3] != 255 {
		t.Errorf("pixel (10,10) = %v, want 128,128,104,255", got)
	}
	if fighter.Pixels[3] != 0 {
		t.Errorf("the corner is transparent, alpha = %d", fighter.Pixels[3])
	}

	torch := c.ResolveSprites("stages/stage0.sff", [][2]int{{2, 0}, {2, 1}, {0, 0}})
	want := []struct {
		w, h int
		rgb  [3]byte
	}{{12, 20, [3]byte{240, 130, 30}}, {12, 20, [3]byte{255, 230, 70}}, {320, 160, [3]byte{90, 150, 230}}}
	for i, w := range want {
		r := torch[i]
		if r.Err != "" || r.Width != w.w || r.Height != w.h || len(r.Pixels) != w.w*w.h*4 {
			t.Fatalf("stage sprite %d = %dx%d, %d bytes, err %q", i, r.Width, r.Height, len(r.Pixels), r.Err)
		}
		if r.Pixels[0] != w.rgb[0] || r.Pixels[1] != w.rgb[1] || r.Pixels[2] != w.rgb[2] || r.Pixels[3] != 255 {
			t.Errorf("stage sprite %d first pixel = %v, want %v opaque", i, r.Pixels[:4], w.rgb)
		}
	}
}

func TestResolveSprites_ReportsAMissingSpriteOnItsOwnRequest(t *testing.T) {
	c := loaded(t)
	got := c.ResolveSprites("chars/fighter/fighter.sff", [][2]int{{9, 9}, {0, 0}, {-1, -1}})
	if len(got) != 3 {
		t.Fatalf("%d results for 3 requests", len(got))
	}
	if !strings.Contains(got[0].Err, "group 9, image 9") || got[0].Pixels != nil || got[0].Width != 0 {
		t.Errorf("missing sprite = %+v", got[0])
	}
	if got[1].Err != "" || got[1].Width != 57 {
		t.Errorf("the next request is unaffected: %+v", got[1])
	}
	if got[2].Err == "" {
		t.Error("the blank sentinel -1,-1 resolves to no pixels")
	}
}

func TestResolveSprites_ReportsAMissingOrUnreadableSheetOnEveryRequest(t *testing.T) {
	c := loaded(t)
	c.Mount("chars/fighter/garbage.sff", []byte("not a sprite file"))
	got := c.ResolveSprites("chars/ghost/ghost.sff", [][2]int{{0, 0}, {1, 1}})
	for i, r := range got {
		if r.Err != "no file chars/ghost/ghost.sff mounted" || r.Pixels != nil {
			t.Errorf("result %d = %+v", i, r)
		}
	}
	for i, r := range c.ResolveSprites("chars/fighter/garbage.sff", [][2]int{{0, 0}, {1, 1}}) {
		if r.Err == "" || strings.Contains(r.Err, "mounted") {
			t.Errorf("garbage sheet, result %d err = %q, want a decode error", i, r.Err)
		}
	}
	if got := c.ResolveSprites("chars/fighter/fighter.sff", nil); len(got) != 0 {
		t.Errorf("no request, got %d results", len(got))
	}
}

func TestResolveSprites_ReadsTheSheetMountedLast(t *testing.T) {
	c := loaded(t)
	before := c.ResolveSprites("chars/fighter/fighter.sff", [][2]int{{0, 0}})[0]
	rival, err := os.ReadFile(filepath.Join(content, "stages", "stage0.sff"))
	if err != nil {
		t.Fatal(err)
	}
	c.Mount("chars/fighter/fighter.sff", rival)
	after := c.ResolveSprites("chars/fighter/fighter.sff", [][2]int{{0, 0}})[0]
	if before.Width != 57 || after.Width != 320 || after.Height != 160 {
		t.Errorf("before %dx%d, after re-mount %dx%d; want 57x103 then 320x160", before.Width, before.Height, after.Width, after.Height)
	}
}

// Each result owns its pixels: the web hands every sprite to its own texture.
func TestResolveSprites_GivesEachSpriteItsOwnBuffer(t *testing.T) {
	c := loaded(t)
	got := c.ResolveSprites("stages/stage0.sff", [][2]int{{2, 0}, {2, 0}})
	got[0].Pixels[0] = 7
	if got[1].Pixels[0] == 7 {
		t.Error("two results share one buffer")
	}
}

// drawnLayers are the layers the snapshot draws, behind the fighters then in
// front of them, each as its array of numbers.
func drawnLayers(t *testing.T, match map[string]any) [][]float64 {
	t.Helper()
	lists := match["layers"].(map[string]any)
	var out [][]float64
	for _, key := range []string{"behind", "front"} {
		for _, raw := range lists[key].([]any) {
			out = append(out, nums(raw.([]any)))
		}
	}
	return out
}

// layersOf are the [group, image] of the drawn layers.
func layersOf(t *testing.T, match map[string]any) [][2]int {
	t.Helper()
	var pairs [][2]int
	for _, layer := range drawnLayers(t, match) {
		pairs = append(pairs, [2]int{int(layer[0]), int(layer[1])})
	}
	return pairs
}

func TestSnapshot_CarriesOneLayerSpritePerStageElementFollowingTheTicks(t *testing.T) {
	c, f := matchOn(t, "stages/close.def")
	// sky 0,0 and cloud 1,0 are fixed; torch (action 200) shows 2,0 for 10 ticks, then 2,1 for 5, and loops.
	for i := 0; i < 40; i++ {
		tickNo := int(f.Match["tick"].(float64))
		torchImage := 0
		if tickNo%15 >= 10 {
			torchImage = 1
		}
		got := layersOf(t, f.Match)
		if len(got) != 3 || got[0] != [2]int{0, 0} || got[1] != [2]int{1, 0} || got[2] != [2]int{2, torchImage} {
			t.Fatalf("layers at tick %d = %v, want torch image %d", tickNo, got, torchImage)
		}
		f = frame(t, c, `{"elapsedMs":17}`)
	}
}

func TestSnapshot_LeavesOutTheLayersWithNothingToDraw(t *testing.T) {
	c := loaded(t)
	c.Mount("stages/blank.def", []byte(`[Info]
name = Blank
[BGDef]
spr = stage0.sff
[StageInfo]
localcoord = 320,240
[PlayerInfo]
leftbound = -6
rightbound = 6
[BG void]
type = normal
spriteno = -1,-1
[BG lost]
type = anim
actionno = 999
[BG empty]
type = anim
actionno = 5
[BG shown]
type = normal
spriteno = 1,0
[Begin Action 5]
-1,0, 0,0, 10
`))
	_, f := matchOnMounted(t, c, "stages/blank.def")
	// A blank sprite, an action the stage lacks and an action whose frame is blank draw nothing.
	if got := layersOf(t, f.Match); len(got) != 1 || got[0] != [2]int{1, 0} {
		t.Errorf("layers = %v, want only (1, 0)", got)
	}
}

func TestSnapshot_LayersOfAStageWithNoElementAreEmpty(t *testing.T) {
	c := loaded(t)
	c.Mount("stages/bare.def", []byte("[Info]\nname = Bare\n[PlayerInfo]\nleftbound = -6\nrightbound = 6\n"))
	_, f := matchOnMounted(t, c, "stages/bare.def")
	if got := drawnLayers(t, f.Match); len(got) != 0 {
		t.Errorf("layers = %v, want none", got)
	}
}

// brokenSnd is a v1 .snd of one entry, (1,1), whose payload is not a WAV.
func brokenSnd() []byte {
	payload := []byte("not a wav at all")
	buf := make([]byte, 24+16, 24+16+len(payload))
	copy(buf, "ElecbyteSnd\x00")
	buf[12], buf[14] = 1, 1
	binary.LittleEndian.PutUint32(buf[16:], 1)
	binary.LittleEndian.PutUint32(buf[20:], 24)
	binary.LittleEndian.PutUint32(buf[28:], uint32(len(payload)))
	binary.LittleEndian.PutUint32(buf[32:], 1)
	binary.LittleEndian.PutUint32(buf[36:], 1)
	return append(buf, payload...)
}

func TestLoadCharacter_RepliesEmptyListsNotNullForWhatTheLoaderLeavesNil(t *testing.T) {
	c := New()
	withKFM(t, c)
	c.Mount("chars/kfm/kfm.snd", brokenSnd())

	reply := c.LoadCharacter("chars/kfm/kfm.def")
	if strings.Contains(reply, "null") {
		t.Fatalf("the reply carries a null: %s", reply)
	}
	out := decode(t, reply)
	char := objectAt(t, out, "character")
	snd := objectAt(t, char["sounds"], 0, "sounds", 0)
	if snd["group"] != 1.0 || len(snd["pcm"].([]any)) != 0 {
		t.Errorf("undecodable sound = %v", snd)
	}
}

const wideStage = `[Info]
name = Wide
[BGDef]
spr = stage0.sff
[StageInfo]
localcoord = 1280,720
zoffset = 500
[PlayerInfo]
leftbound = -6
rightbound = 6
[BG sky]
type = normal
spriteno = 0,0
`

// The match view the web draws with is what the native renderer's own
// formulas give for a 320x240 view: the stage scaled by 320 over its
// localcoord, bottom-aligned, the ground line at its zoffset scaled and
// shifted, the camera in view pixels.
func TestSnapshot_GivesTheStageFitOfANativeView(t *testing.T) {
	c := loaded(t)
	c.Mount("stages/wide.def", []byte(wideStage))
	_, f := matchOnMounted(t, c, "stages/wide.def")

	// 320/1280 = 0.25; 720 rows at 0.25 are 180 of 240, so the stage sits 60 down;
	// the ground, 500 rows at 0.25, is 125 below that.
	want := map[string]float64{"stageScale": 0.25, "stageShift": 60, "groundY": 185}
	for k, v := range want {
		if f.Match[k] != v {
			t.Errorf("%s = %v, want %v", k, f.Match[k], v)
		}
	}
}

func TestSnapshot_GroundsAStageWithoutZoffsetOnTheNativeFallbackRow(t *testing.T) {
	c := loaded(t)
	c.Mount("stages/flat.def", []byte("[Info]\nname = Flat\n[PlayerInfo]\nleftbound = -6\nrightbound = 6\n"))
	_, f := matchOnMounted(t, c, "stages/flat.def")

	// No localcoord: 320 wide, scale 1, no height to align, the native ground row 220.
	want := map[string]float64{"stageScale": 1, "stageShift": 0, "groundY": 220}
	for k, v := range want {
		if f.Match[k] != v {
			t.Errorf("%s = %v, want %v", k, f.Match[k], v)
		}
	}
}

// The camera is sent in view pixels, the fighters' space (a 320 wide view is as
// wide as it): moved off the middle by both fighters standing on the right.
func TestSnapshot_GivesTheMovedCameraInViewPixels(t *testing.T) {
	c, f := matchOn(t, "stages/arena.def")
	m := c.flow.flow.Match
	m.State.Fighters[0].Position.X = 120
	m.State.Fighters[1].Position.X = 150
	for i := 0; i < 400 && m.CameraX() == 0; i++ {
		f = frame(t, c, `{"elapsedMs":83.4}`)
	}
	if m.CameraX() == 0 {
		t.Fatal("the camera never left the middle")
	}
	f = frame(t, c, `{}`)
	if got, want := f.Match["camX"], game.ViewCamX(m); got != want || got == 0.0 {
		t.Errorf("camX = %v, want %v (the match camera in view pixels, not 0)", got, want)
	}
}

// The camera's height is sent in view pixels like its x, down positive: both
// fighters in the air pull it up to the stage's boundhigh, -10 (a 320 wide
// stage: one view pixel a stage unit), where it stays whatever they do.
func TestSnapshot_GivesTheRaisedCameraAtItsBoundHighInViewPixels(t *testing.T) {
	c := loaded(t)
	c.Mount("stages/high.def", []byte("[Info]\nname = High\n[Camera]\nboundhigh = -10\nverticalfollow = 1\n[PlayerInfo]\nleftbound = -6\nrightbound = 6\n"))
	c, f := matchOnMounted(t, c, "stages/high.def")
	m := c.flow.flow.Match
	for i := 0; i < 400 && m.CameraY() != -10; i++ {
		m.State.Fighters[0].Position.Y = 60
		m.State.Fighters[1].Position.Y = 40
		f = frame(t, c, `{"elapsedMs":83.4}`)
	}
	if m.CameraY() != -10 {
		t.Fatalf("the camera's height = %v, want it up at the bound, -10", m.CameraY())
	}
	f = frame(t, c, `{}`)
	if got := f.Match["camY"]; got != -10.0 {
		t.Errorf("camY = %v, want -10 (up is negative)", got)
	}
}

// The web draws the match bodies through ResolveSprites: a fighter's sheet
// takes the fighter's .act palette, as its lifebar face does; a stage's sheet
// keeps its own.
func TestResolveSprites_DrawsAFighterSheetWithItsPaletteAndAStageSheetWithItsOwn(t *testing.T) {
	c, _ := matchOn(t, "stages/arena.def")
	var pal sff.Palette
	for i := range pal {
		pal[i] = color.RGBA{R: 1, G: 2, B: 3, A: 255}
	}
	c.flow.flow.Match.Member(0).Acts[0] = &pal

	at1010 := (10*57 + 10) * 4
	fighter := c.ResolveFighterSprites(0, "chars/fighter/fighter.sff", [][2]int{{0, 0}})[0]
	if got := fighter.Pixels[at1010 : at1010+4]; got[0] != 1 || got[1] != 2 || got[2] != 3 || got[3] != 255 {
		t.Errorf("fighter pixel (10,10) = %v, want the act colour 1,2,3,255", got)
	}
	stage := c.ResolveSprites("stages/stage0.sff", [][2]int{{2, 0}})[0]
	if stage.Pixels[0] != 240 || stage.Pixels[1] != 130 || stage.Pixels[2] != 30 {
		t.Errorf("stage first pixel = %v, want its own 240,130,30", stage.Pixels[:4])
	}
}

// Two fighters of one character share a sprite file and wear their own
// palettes (item 148): a request names the fighter's sheet, so each gets the
// colours of its own selected .act, and a sheet of no fighter keeps its own.
func TestResolveFighterSprites_GivesTwoFightersOfOneFileTheirOwnPalette(t *testing.T) {
	c, _ := matchOn(t, "stages/arena.def")
	m := c.flow.flow.Match
	first, second := m.Member(0), m.Member(1)
	second.SffPath = first.SffPath
	var red, blue sff.Palette
	for i := range red {
		red[i] = color.RGBA{R: 200, A: 255}
		blue[i] = color.RGBA{B: 200, A: 255}
	}
	first.Acts[0], first.Acts[1], first.PaletteNo = &red, &blue, 1
	second.Acts[0], second.Acts[1], second.PaletteNo = &red, &blue, 2

	at1010 := (10*57 + 10) * 4
	refs := [][2]int{{0, 0}}
	one := c.ResolveFighterSprites(0, first.SffPath, refs)[0].Pixels[at1010 : at1010+4]
	two := c.ResolveFighterSprites(1, first.SffPath, refs)[0].Pixels[at1010 : at1010+4]
	if one[0] != 200 || one[2] != 0 || one[3] != 255 {
		t.Errorf("player 1 pixel (10,10) = %v, want its palette 1, red", one)
	}
	if two[0] != 0 || two[2] != 200 || two[3] != 255 {
		t.Errorf("player 2 pixel (10,10) = %v, want its palette 2, blue", two)
	}
	plain := c.ResolveSprites(first.SffPath, refs)[0].Pixels[at1010 : at1010+4]
	if plain[0] != 128 || plain[1] != 128 || plain[2] != 104 {
		t.Errorf("a plain request pixel (10,10) = %v, want the sheet's own 128,128,104", plain)
	}
}

func TestResolveFighterSprites_DecodesPlainWhenTheSlotHasNoFighter(t *testing.T) {
	c, _ := matchOn(t, "stages/arena.def")
	got := c.ResolveFighterSprites(5, "chars/fighter/fighter.sff", [][2]int{{0, 0}})[0]
	at1010 := (10*57 + 10) * 4
	if got.Err != "" || got.Pixels[at1010] != 128 {
		t.Errorf("slot 5 pixel (10,10) = %v err %q, want the sheet's own 128,128,104", got.Pixels[at1010:at1010+4], got.Err)
	}
}

// The indexes in a layer's array of numbers (see appendLayers).
const (
	layerX, layerY, layerWidth, layerHeight        = 3, 4, 5, 6
	layerBottomX, layerBottomWidth                 = 7, 8
	layerFirstX, layerCountX, layerStepX           = 9, 10, 11
	layerFirstY, layerCountY, layerStepY           = 13, 14, 15
	layerClipX, layerClipY, layerClipW, layerClipH = 16, 17, 18, 19
	layerPassesFrom                                = 20
)

// The stage library places each layer (its own tests pin Ikemen GO's
// formulas): the snapshot carries what it gives, the sprite's axis, its
// tiles, its window and its trapezoid included. The sheet's sprite (1, 0) is
// 64 x 24 with its axis at its top left corner.
func TestSnapshot_CarriesWhereEachLayerIsDrawn(t *testing.T) {
	c := loaded(t)
	c.Mount("stages/placed.def", []byte(`[Info]
name = Placed
[BGDef]
spr = stage0.sff
[StageInfo]
localcoord = 320,240
[PlayerInfo]
leftbound = -6
rightbound = 6
[BG fixed]
type = normal
spriteno = 1,0
start = 10,20
delta = 0,0
[BG tiled]
type = normal
spriteno = 1,0
start = 0,100
delta = 0,0
tile = 1,0
tilespacing = 6,0
[BG window]
type = normal
spriteno = 1,0
start = 0,0
delta = 0,0
window = 10,20,110,60
[BG floor]
type = parallax
spriteno = 1,0
start = 0,150
delta = 0,0
width = 100,40
[BG mirrored]
type = anim
actionno = 5
start = 0,0
delta = 0,0
[Begin Action 5]
1,0, 0,0, 10, H
`))
	_, f := matchOnMounted(t, c, "stages/placed.def")
	layers := drawnLayers(t, f.Match)
	if len(layers) != 5 {
		t.Fatalf("%d layers drawn, want 5: %v", len(layers), layers)
	}
	// The view's middle is 160: the sprite's axis lands on start.
	fixed := layers[0]
	equalNums(t, []float64{fixed[layerX], fixed[layerY], fixed[layerWidth], fixed[layerHeight], fixed[layerCountX], fixed[layerCountY]}, 170, 20, 64, 24, 1, 1)
	equalNums(t, []float64{fixed[layerClipX], fixed[layerClipY], fixed[layerClipW], fixed[layerClipH]}, 0, 0, 320, 240)
	if fixed[layerBottomX] != fixed[layerX] || fixed[layerBottomWidth] != fixed[layerWidth] {
		t.Errorf("a plain layer is a rectangle, got bottom x %v width %v", fixed[layerBottomX], fixed[layerBottomWidth])
	}
	// A tiled layer repeats across the view, each copy a sprite and its spacing further, and covers it.
	tiled := layers[1]
	if tiled[layerStepX] != 70 || tiled[layerCountY] != 1 {
		t.Errorf("tiled: step %v, %v rows, want a step of 70 and one row", tiled[layerStepX], tiled[layerCountY])
	}
	left := tiled[layerX] + tiled[layerFirstX]*tiled[layerStepX]
	right := tiled[layerX] + (tiled[layerFirstX]+tiled[layerCountX]-1)*tiled[layerStepX] + tiled[layerWidth]
	if left > 0 || right < 320 {
		t.Errorf("tiled copies cover x %v to %v, want the whole view 0 to 320", left, right)
	}
	// A window cuts the layer to the rectangle from (10, 20) to (110, 60), both corners included (Ikemen GO's x2-x1+1).
	window := layers[2]
	equalNums(t, []float64{window[layerClipX], window[layerClipY], window[layerClipW], window[layerClipH]}, 10, 20, 101, 41)
	// A parallax layer is a trapezoid: its bottom edge is the floor's width, its top the sprite's.
	floor := layers[3]
	if floor[layerBottomWidth] == floor[layerWidth] || floor[layerWidth] <= 0 || floor[layerBottomWidth] <= 0 {
		t.Errorf("parallax: top width %v, bottom width %v, want two different widths", floor[layerWidth], floor[layerBottomWidth])
	}
	// A frame flipped horizontally is a negative width.
	if mirrored := layers[4]; mirrored[layerWidth] != -64 {
		t.Errorf("mirrored width = %v, want -64", mirrored[layerWidth])
	}
}

// A layer is [group, image, masked, its placement (see appendLayers), then a
// [shade, blend, weight] triple per drawing pass]: shade 0 sprite, 1 black, 2
// grey; blend 0 normal, 1 add, 2 subtract (game.PassShade, game.Blend).
func TestSnapshot_CarriesEachLayersMaskAndDrawingPasses(t *testing.T) {
	c := loaded(t)
	c.Mount("stages/blended.def", []byte(`[Info]
name = Blended
[BGDef]
spr = stage0.sff
[StageInfo]
localcoord = 320,240
[PlayerInfo]
leftbound = -6
rightbound = 6
[BG plain]
type = normal
spriteno = 0,0
[BG masked]
type = normal
spriteno = 1,0
mask = 1
[BG fog]
type = normal
spriteno = 1,0
trans = add
alpha = 128,128
[BG grade]
type = normal
spriteno = 0,0
trans = subadd
[BG fade]
type = anim
actionno = 5
[Begin Action 5]
2,0, 0,0, 10, , S
`))
	_, f := matchOnMounted(t, c, "stages/blended.def")
	// alpha 128,128 adds up to 256: the destination is 127.
	want := [][]float64{
		{0, 0, 0, 0, 0, 1},
		{1, 0, 1, 0, 0, 1},
		{1, 0, 1, 1, 0, 128.0 / 255, 0, 1, 128.0 / 255},
		{0, 0, 1, 2, 2, 1, 0, 1, 1},
		{2, 0, 1, 0, 2, 1},
	}
	layers := drawnLayers(t, f.Match)
	if len(layers) != len(want) {
		t.Fatalf("layers = %v, want %d of them", layers, len(want))
	}
	for i, all := range layers {
		got := append(append([]float64{}, all[:3]...), all[layerPassesFrom:]...)
		if len(got) != len(want[i]) {
			t.Errorf("layer %d = %v, want %v", i, got, want[i])
			continue
		}
		for j := range got {
			if math.Abs(got[j]-want[i][j]) > 1e-6 {
				t.Errorf("layer %d = %v, want %v", i, got, want[i])
				break
			}
		}
	}
}

func TestResolveUnmaskedSprites_GivesTheSheetsOpaquePixels(t *testing.T) {
	c := loaded(t)
	plain := c.ResolveSprites("stages/stage0.sff", [][2]int{{2, 0}})[0]
	got := c.ResolveUnmaskedSprites("stages/stage0.sff", [][2]int{{2, 0}, {9, 9}})
	if got[0].Err != "" || got[0].Width != plain.Width || got[0].Height != plain.Height {
		t.Fatalf("sprite (2,0) = %+v, want %dx%d", got[0], plain.Width, plain.Height)
	}
	for i := 3; i < len(got[0].Pixels); i += 4 {
		if got[0].Pixels[i] != 255 {
			t.Fatalf("pixel %d has alpha %d, want 255", i/4, got[0].Pixels[i])
		}
	}
	if got[1].Err == "" {
		t.Error("a sprite the sheet lacks gave no error")
	}
	if got := c.ResolveUnmaskedSprites("stages/ghost.sff", [][2]int{{0, 0}}); got[0].Err == "" {
		t.Error("a sheet that is not mounted gave no error")
	}
}

// A mirror versus match of Kung Fu Man whose players confirm with the buttons a
// and a (frame requests' storyboardButtons, which the character select takes
// as the confirming button) wear his palettes 4 and 5, and the sprites asked
// with each fighter's slot are drawn in them: three different pictures, the
// plain sheet's included.
func TestFrame_TheButtonsConfirmingTheCharactersGiveTwoKungFuMenTheirOwnPalettes(t *testing.T) {
	c := mountedCore(t, sessionMounts(t), kfmFlowReq)
	opening := []string{`{}`, menuRequest("confirm")}
	for _, nav := range menuDowns(t, "versus") {
		opening = append(opening, menuRequest(nav))
	}
	opening = append(opening, menuRequest("confirm"), `{"storyboardButtons":["a"]}`, `{"storyboardButtons":["a"]}`,
		menuRequest("confirm"), menuRequest("confirm"))
	f := frameOf{}
	for _, req := range opening {
		f = frame(t, c, req)
	}
	for i := 0; f.Screen != "match" && i < 600; i++ {
		f = frame(t, c, `{"elapsedMs":16.7}`)
	}
	if f.Screen != "match" {
		t.Fatalf("screen %q, want the match", f.Screen)
	}
	m := c.flow.flow.Match
	if got := [2]int{m.Member(0).PaletteNo, m.Member(1).PaletteNo}; got != [2]int{4, 5} {
		t.Fatalf("palettes = %v, want 4 and 5", got)
	}

	sheet, refs := m.Member(0).SffPath, [][2]int{{0, 0}}
	one := c.ResolveFighterSprites(0, sheet, refs)[0]
	two := c.ResolveFighterSprites(1, sheet, refs)[0]
	plain := c.ResolveSprites(sheet, refs)[0]
	if one.Err != "" || two.Err != "" || plain.Err != "" {
		t.Fatalf("errors: %q %q %q", one.Err, two.Err, plain.Err)
	}
	if sha(one.Pixels) == sha(two.Pixels) || sha(one.Pixels) == sha(plain.Pixels) || sha(two.Pixels) == sha(plain.Pixels) {
		t.Errorf("player 1, player 2 and the plain sheet draw alike: palettes 4 and 5 must differ from each other and from 1")
	}
}
