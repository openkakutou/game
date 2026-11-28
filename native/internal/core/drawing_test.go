package core

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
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

func TestLoadCharacter_ReturnsTheFixtureNameAnimationsAndSprites(t *testing.T) {
	c := loaded(t)
	out := decode(t, c.LoadCharacter("chars/fighter/fighter.def"))
	if out["ok"] != true {
		t.Fatal(out)
	}
	char := objectAt(t, out, "character")
	if char["name"] != "fighter" {
		t.Errorf("name = %v", char["name"])
	}
	// fighter.air declares actions 0 (1 frame, held forever) and 200 (1 frame, 100 ticks).
	if got := len(char["animations"].([]any)); got != 2 {
		t.Fatalf("%d animations, want 2", got)
	}
	attack := objectAt(t, char, "animations", 1)
	frame := objectAt(t, attack, "frames", 0)
	if attack["number"] != 200.0 || frame["time"] != 100.0 || frame["group"] != 0.0 || frame["image"] != 0.0 {
		t.Errorf("attack animation = %v", attack)
	}
	if box := objectAt(t, frame, "clsn1", 0); box["left"] != -8.0 || box["bottom"] != 0.0 {
		t.Errorf("clsn1 = %v", box)
	}
	// 57x103 with its axis at (25,99): the sprite file's own header, also what the old WASM read.
	spr := objectAt(t, char, "sprites", 0, "sprites", 0)
	if spr["width"] != 57.0 || spr["height"] != 103.0 || spr["axisX"] != 25.0 || spr["axisY"] != 99.0 {
		t.Errorf("sprite = %v", spr)
	}
	// Lists are [] when empty, never null: the web iterates them.
	if idle := objectAt(t, char, "animations", 0, "frames", 0); idle["clsn1"] == nil || len(idle["clsn1"].([]any)) != 0 {
		t.Errorf("clsn1 of a frame with no attack box = %v, want []", idle["clsn1"])
	}
	if sounds, ok := char["sounds"].([]any); !ok || len(sounds) != 0 {
		t.Errorf("sounds of a character with no sound file = %v, want []", char["sounds"])
	}
	if _, has := char["stateDefs"]; has {
		t.Error("the state table is not part of the drawing data")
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
	if char["name"] != "Kung Fu Man" || len(char["animations"].([]any)) != 117 || len(char["sprites"].([]any)) != 60 {
		t.Errorf("kfm: %v animations, %v sprites groups", len(char["animations"].([]any)), len(char["sprites"].([]any)))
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
	c := loaded(t)
	id, _ := start(t, c, startReq)
	shown := objectAt(t, decode(t, c.LoadStage("stages/close.def")), "stage")["elements"].([]any)
	played := c.matches[id].stage.Elements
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

func layersOf(t *testing.T, out map[string]any) [][2]int {
	t.Helper()
	var pairs [][2]int
	for _, p := range out["layers"].([]any) {
		pair := p.([]any)
		pairs = append(pairs, [2]int{int(pair[0].(float64)), int(pair[1].(float64))})
	}
	return pairs
}

func TestSnapshot_CarriesOneLayerSpritePerStageElementFollowingTheTicks(t *testing.T) {
	c := loaded(t)
	id, first := start(t, c, startReq)
	// sky 0,0 and cloud 1,0 are fixed; torch (action 200) shows 2,0 for 10 ticks, then 2,1 for 5, and loops.
	if got := layersOf(t, first); len(got) != 3 || got[0] != [2]int{0, 0} || got[1] != [2]int{1, 0} || got[2] != [2]int{2, 0} {
		t.Fatalf("layers at tick 0 = %v", got)
	}
	for tickNo := 1; tickNo <= 31; tickNo++ {
		out := decode(t, c.Tick(id, idle))
		if out["ok"] != true || out["tick"] != float64(tickNo) {
			t.Fatalf("tick %d: %v", tickNo, out)
		}
		torchImage := 0
		if tickNo%15 >= 10 {
			torchImage = 1
		}
		got := layersOf(t, out)
		if len(got) != 3 || got[0] != [2]int{0, 0} || got[1] != [2]int{1, 0} || got[2] != [2]int{2, torchImage} {
			t.Fatalf("layers at tick %d = %v, want torch image %d", tickNo, got, torchImage)
		}
	}
}

func TestSnapshot_WritesTheBlankSentinelForNothingToDraw(t *testing.T) {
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
spriteno = 3,4
[Begin Action 5]
-1,0, 0,0, 10
`))
	id, first := start(t, c, strings.Replace(startReq, "stages/close.def", "stages/blank.def", 1))
	want := [][2]int{{-1, -1}, {-1, -1}, {-1, -1}, {3, 4}}
	if got := layersOf(t, first); len(got) != 4 || got[0] != want[0] || got[1] != want[1] || got[2] != want[2] || got[3] != want[3] {
		t.Errorf("layers = %v, want %v", got, want)
	}
	if got := layersOf(t, decode(t, c.Tick(id, idle))); got[0] != want[0] || got[2] != want[2] {
		t.Errorf("layers after a tick = %v", got)
	}
}

func TestSnapshot_LayersOfAStageWithNoElementAreEmpty(t *testing.T) {
	c := loaded(t)
	c.Mount("stages/bare.def", []byte("[Info]\nname = Bare\n[PlayerInfo]\nleftbound = -6\nrightbound = 6\n"))
	_, first := start(t, c, strings.Replace(startReq, "stages/close.def", "stages/bare.def", 1))
	if got, ok := first["layers"].([]any); !ok || len(got) != 0 {
		t.Errorf("layers = %v, want []", first["layers"])
	}
}

func TestNextRound_RestartsTheLayerAnimation(t *testing.T) {
	c := loaded(t)
	id, _ := start(t, c, strings.Replace(startReq, `"timeLimitSeconds":60`, `"timeLimitSeconds":1`, 1))
	var out map[string]any
	for i := 0; i < 2000 && (out == nil || out["roundEnded"] != true); i++ {
		out = decode(t, c.Tick(id, idle))
	}
	if got := layersOf(t, out); got[2] != [2]int{2, int(out["tick"].(float64)) % 15 / 10} {
		t.Fatalf("layers at the round end (tick %v) = %v", out["tick"], got)
	}
	next := decode(t, c.NextRound(id))
	if got := layersOf(t, next); next["tick"] != 0.0 || got[2] != [2]int{2, 0} {
		t.Errorf("after nextRound: tick %v, layers %v; want the torch back on 2,0", next["tick"], got)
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
	air, err := os.ReadFile(filepath.Join(kfmDir, "kfm.air"))
	if err != nil {
		t.Fatal(err)
	}
	c.Mount("chars/kfm/kfm.air", append(air, []byte("\n[Begin Action 9999]\n")...))
	c.Mount("chars/kfm/kfm.snd", brokenSnd())

	reply := c.LoadCharacter("chars/kfm/kfm.def")
	if strings.Contains(reply, "null") {
		t.Fatalf("the reply carries a null: %s", reply)
	}
	out := decode(t, reply)
	char := objectAt(t, out, "character")
	anims := char["animations"].([]any)
	empty := objectAt(t, anims, len(anims)-1)
	if empty["number"] != 9999.0 || len(empty["frames"].([]any)) != 0 {
		t.Errorf("empty action = %v", empty)
	}
	snd := objectAt(t, char["sounds"], 0, "sounds", 0)
	if snd["group"] != 1.0 || len(snd["pcm"].([]any)) != 0 {
		t.Errorf("undecodable sound = %v", snd)
	}
}
