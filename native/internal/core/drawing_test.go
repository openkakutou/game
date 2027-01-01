package core

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/game/native/internal/matchview"
	"github.com/openkakutou/sff"
	"image/color"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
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

func TestLoadCharacter_ReturnsTheFixtureNameAndSounds(t *testing.T) {
	c := loaded(t)
	out := decode(t, c.LoadCharacter("chars/fighter/fighter.def"))
	if out["ok"] != true {
		t.Fatal(out)
	}
	char := objectAt(t, out, "character")
	if char["name"] != "fighter" {
		t.Errorf("name = %v", char["name"])
	}
	// Lists are [] when empty, never null: the web iterates them.
	if sounds, ok := char["sounds"].([]any); !ok || len(sounds) != 0 {
		t.Errorf("sounds of a character with no sound file = %v, want []", char["sounds"])
	}
	for _, key := range []string{"stateDefs", "animations", "sprites"} {
		if _, has := char[key]; has {
			t.Errorf("%s is not part of the drawing data", key)
		}
	}
}

func TestLoadCharacter_ListsTheSoundsAndSoundDataDecodesOneWhenAsked(t *testing.T) {
	c := New()
	withKFM(t, c)
	out := decode(t, c.LoadCharacter("chars/kfm/kfm.def"))
	if out["ok"] != true {
		t.Fatal(out)
	}
	char := objectAt(t, out, "character")
	if char["name"] != "Kung Fu Man" {
		t.Errorf("kfm: name %v", char["name"])
	}
	groups := char["sounds"].([]any)
	if len(groups) != 8 {
		t.Fatalf("%d sound groups, want 8", len(groups))
	}
	snd := objectAt(t, groups, 1, "sounds", 0)
	if snd["group"] != 1.0 || snd["sample"] != 1.0 || len(snd) != 2 {
		t.Errorf("sound (1,1) = %v, want only its group and sample: the rest comes with SoundData", snd)
	}

	data := c.SoundData("chars/kfm/kfm.def", 1, 1)

	if data.Err != "" || data.SampleRate != 11025 || data.Channels != 1 || data.BitsPerSample != 8 {
		t.Fatalf("sound data = %+v", data)
	}
	if len(data.PCM) != 2733*2 {
		t.Fatalf("%d bytes, want 2733 samples", len(data.PCM))
	}
	sample := func(i int) int16 { return int16(binary.LittleEndian.Uint16(data.PCM[i*2:])) }
	if sample(1000) != -3072 || sample(1001) != -4096 || sample(1002) != -768 || sample(1003) != -512 {
		t.Errorf("samples [1000:1004] = %d %d %d %d", sample(1000), sample(1001), sample(1002), sample(1003))
	}
	if missing := c.SoundData("chars/kfm/kfm.def", 99, 99); missing.Err == "" {
		t.Error("an unknown sound has no error")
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

func TestLoadStage_ReturnsTheNameMusicAndSheetOfTheStage(t *testing.T) {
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
	for _, key := range []string{"stageBoundaries", "author", "elements", "animations"} {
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
}

func TestLoadStage_RefusesADefThatIsNoStage(t *testing.T) {
	c := loaded(t)
	c.Mount("stages/notes.def", []byte("; [BGDef]\n[Info]\nname = Notes\n"))
	if got := c.LoadStage("stages/notes.def"); !strings.Contains(got, "no [BGdef] section") {
		t.Errorf("reply %s, want a refusal that says why", got)
	}
}

// The page asks about a .def of the visitor's folder before it mounts anything.
func TestReadStageFile(t *testing.T) {
	c := loaded(t)
	read := func(text string) string {
		return fmt.Sprint(objectAt(t, decode(t, c.ReadStageFile("stages/x.def", []byte(text))), "file"))
	}
	if got := read("[BGDef]; x\nspr = art\\x.sff\n"); got != "map[isStage:true spriteFile:art\\x.sff spriteFiles:[stages/art/x.sff art/x.sff]]" {
		t.Errorf("a stage: %s", got)
	}
	if got := read("[BGDef]\nspr = ../../x.sff\n"); got != "map[isStage:true spriteFile:../../x.sff spriteFiles:[]]" {
		t.Errorf("a stage with a sheet out of the game's folder: %s", got)
	}
	if got := read("; [BGDef]\n[Files]\nsprite = x.sff\n"); got != "map[isStage:false spriteFile: spriteFiles:[]]" {
		t.Errorf("a character: %s", got)
	}
	if reply := decode(t, c.ReadStageFile("../x.def", nil)); reply["ok"] != false {
		t.Errorf("a name out of the game's folder: %v, want a refusal", reply)
	}
}

// The web has no folder to look in: it fetches the files the core names, in
// the order the game looks for them (beside the .def, then from the content
// root, game.StageFileCandidates).
func TestLoadStage_NamesWhereToFindTheSheetAndTheMusic(t *testing.T) {
	c := loaded(t)
	c.Mount("stages/lake/lake.def", []byte("[Info]\nname = Lake\n\n[BGDef]\nspr = art\\lake.sff\n\n[Music]\nbgmusic = sound/lake.mp3\n"))

	st := objectAt(t, decode(t, c.LoadStage("stages/lake/lake.def")), "stage")

	if got := fmt.Sprint(st["spriteFiles"]); got != "[stages/lake/art/lake.sff art/lake.sff]" {
		t.Errorf("spriteFiles = %s", got)
	}
	if got := fmt.Sprint(st["musicFiles"]); got != "[stages/lake/sound/lake.mp3 sound/lake.mp3]" {
		t.Errorf("musicFiles = %s", got)
	}
}

func TestLoadStage_NamesNoFileForAnEscapingReference(t *testing.T) {
	c := loaded(t)
	c.Mount("stages/bad.def", []byte("[Info]\nname = Bad\n\n[BGDef]\nspr = ../../x.sff\n\n[Music]\nbgmusic = /etc/x.mp3\n"))

	st := objectAt(t, decode(t, c.LoadStage("stages/bad.def")), "stage")

	if got := fmt.Sprint(st["spriteFiles"], st["musicFiles"]); got != "[] []" {
		t.Errorf("files = %s, want none (the game rejects both)", got)
	}
}

func TestLoadStage_ReportsAMissingStageAsAnError(t *testing.T) {
	c := loaded(t)
	if got := reason(t, c.LoadStage("stages/ghost.def")); !strings.Contains(got, "stages/ghost.def") {
		t.Errorf("reason = %q", got)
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
	if snd["group"] != 1.0 {
		t.Errorf("listed sound = %v", snd)
	}
	// The creator's broken sound shows when it is first played.
	if data := c.SoundData("chars/kfm/kfm.def", 1, 1); data.Err == "" || len(data.PCM) != 0 {
		t.Errorf("sound data of the undecodable sound = %+v, want its error", data)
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

// redecode makes the match's view decode again every sprite it draws, as it
// does for a new match, and returns what it handed over by key.
func redecode(t *testing.T, c *Core) map[matchview.Key]MatchSprite {
	t.Helper()
	s := &c.flow.match
	s.pending = nil
	s.view = matchview.New()
	s.view.LoadLazy(c.flow.flow, s.upload, s.uploadRemap)
	frame(t, c, `{}`)
	for c.MatchLoad(time.Hour) > 0 {
	}
	out := map[matchview.Key]MatchSprite{}
	for _, sp := range c.TakeMatchSprites() {
		out[sp.Key] = sp
	}
	return out
}

// A fighter's sprites reach the page in the fighter's .act palette, as its
// lifebar face does; a stage's keep their own.
func TestTakeMatchSprites_DrawsAFighterWithItsPaletteAndAStageWithItsOwn(t *testing.T) {
	c, _ := matchOn(t, "stages/arena.def")
	var pal sff.Palette
	for i := range pal {
		pal[i] = color.RGBA{R: 1, G: 2, B: 3, A: 255}
	}
	c.flow.flow.Match.Member(0).Acts[0] = &pal

	at1010 := (10*57 + 10) * 4
	sprites := redecode(t, c)
	fighter := sprites[matchview.Key{Sheet: 0, Group: 0, Image: 0}]
	if got := fighter.Pixels[at1010 : at1010+4]; got[0] != 1 || got[1] != 2 || got[2] != 3 || got[3] != 255 {
		t.Errorf("fighter pixel (10,10) = %v, want the act colour 1,2,3,255", got)
	}
	stage := sprites[matchview.Key{Sheet: matchview.SheetStage, Group: 2, Image: 0}]
	if len(stage.Pixels) == 0 {
		t.Fatalf("the stage's sprite 2,0 was not handed over: %d sprites", len(sprites))
	}
	if stage.Pixels[0] != 240 || stage.Pixels[1] != 130 || stage.Pixels[2] != 30 {
		t.Errorf("stage first pixel = %v, want its own 240,130,30", stage.Pixels[:4])
	}
}

// Two fighters of one character share a sprite file and wear their own
// palettes (item 148): each is handed the colours of its own selected .act.
func TestTakeMatchSprites_GivesTwoFightersOfOneFileTheirOwnPalette(t *testing.T) {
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
	// The palettes are given after the match began: its fighters start with the
	// remaps the palettes they wear ask for.
	m.FighterContext(0).PalRemaps = first.StartRemaps()
	m.FighterContext(1).PalRemaps = second.StartRemaps()

	at1010 := (10*57 + 10) * 4
	sprites := redecode(t, c)
	one := sprites[matchview.Key{Sheet: 0, Group: 0, Image: 0}].Pixels[at1010 : at1010+4]
	two := sprites[matchview.Key{Sheet: 1, Group: 0, Image: 0}].Pixels[at1010 : at1010+4]
	if one[0] != 200 || one[2] != 0 || one[3] != 255 {
		t.Errorf("player 1 pixel (10,10) = %v, want its palette 1, red", one)
	}
	if two[0] != 0 || two[2] != 200 || two[3] != 255 {
		t.Errorf("player 2 pixel (10,10) = %v, want its palette 2, blue", two)
	}
	plain := c.ResolveSprites(first.SffPath, [][2]int{{0, 0}})[0].Pixels[at1010 : at1010+4]
	if plain[0] != 128 || plain[1] != 128 || plain[2] != 104 {
		t.Errorf("a plain request pixel (10,10) = %v, want the sheet's own 128,128,104", plain)
	}
}

// A mirror versus match of Kung Fu Man whose players confirm with the buttons a
// and a (frame requests' storyboardButtons, which the character select takes
// as the confirming button) wear his palettes 4 and 5, and the sprites asked
// with each fighter's slot are drawn in them once the common state 5900 has
// remapped the first palette to PalNo (Kung Fu Man is an SFF v2, and the session has no common states to run
// it): three different pictures, the plain sheet's included.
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

	for slot := range 2 {
		palNo := m.Member(slot).PalNo()
		m.FighterContext(slot).PalRemaps = evaluator.PalRemaps(nil).AfterRemapPal([2]int{1, 1}, [2]int{1, palNo})
	}

	sheet, refs := m.Member(0).SffPath, [][2]int{{0, 0}}
	sprites := redecode(t, c)
	one := sprites[matchview.Key{Sheet: 0, Group: 0, Image: 0}]
	two := sprites[matchview.Key{Sheet: 1, Group: 0, Image: 0}]
	plain := c.ResolveSprites(sheet, refs)[0]
	if len(one.Pixels) == 0 || len(two.Pixels) == 0 || plain.Err != "" {
		t.Fatalf("sprites: %d %d bytes, plain error %q", len(one.Pixels), len(two.Pixels), plain.Err)
	}
	if sha(one.Pixels) == sha(two.Pixels) || sha(one.Pixels) == sha(plain.Pixels) || sha(two.Pixels) == sha(plain.Pixels) {
		t.Errorf("player 1, player 2 and the plain sheet draw alike: palettes 4 and 5 must differ from each other and from 1")
	}
}

func TestPixelFont_GivesTheBuiltInGlyphsTheNativeBuildDrawsWith(t *testing.T) {
	out := decode(t, New().PixelFont())

	font := objectAt(t, out, "font")
	glyphs := font["glyphs"].(map[string]any)
	// 'A' is ".###. #...# #...# ##### #...# #...# #...#"
	want := []any{14.0, 17.0, 17.0, 31.0, 17.0, 17.0, 17.0}
	if font["width"] != 6.0 || font["height"] != 7.0 || fmt.Sprint(glyphs["A"]) != fmt.Sprint(want) {
		t.Errorf("font = width %v height %v, A %v; want 6, 7 and %v", font["width"], font["height"], glyphs["A"], want)
	}
}

// A hit's sound with no prefix is in the common file (common/common.snd), which
// the page asks for apart from the characters': the mannequin's jab is 5,0.
func TestSharedSound_DecodesACommonSound(t *testing.T) {
	c := mannequinOnTheArena(t)
	if data := c.SharedSound("common", 5, 0); data.Err == "" {
		t.Error("a common sound with no common.snd mounted: no error")
	}

	c = loaded(t)
	withMannequin(t, c)
	withTheWebsCommon(t, c)
	if data := c.SharedSound("common", 5, 0); data.Err == "" {
		t.Error("a common sound before a flow is started: no error")
	}
	if got := decode(t, c.StartFlow(flowReq)); got["ok"] != true {
		t.Fatalf("startFlow: %v", got)
	}
	data := c.SharedSound("common", 5, 0)
	if data.Err != "" || len(data.PCM) == 0 || data.SampleRate == 0 {
		t.Errorf("sound 5,0: %q, %d bytes at %d Hz", data.Err, len(data.PCM), data.SampleRate)
	}
	if missing := c.SharedSound("common", 5, 999); missing.Err == "" {
		t.Error("a sample the file lacks: no error")
	}
	if lifebar := c.SharedSound("lifebar", 5, 999); lifebar.Err == "" {
		t.Error("a sample the lifebar's file lacks: no error")
	}
	if unknown := c.SharedSound("other", 5, 0); unknown.Err == "" {
		t.Error("a file that is not one of the shared: no error")
	}
}
