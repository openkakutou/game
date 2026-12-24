package game

import (
	"bytes"
	"image/color"
	"os"
	"path"
	"regexp"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/openkakutou/sff"
)

// kfmWithAct is the reference kfm with "pal1 = kfm1.act" in its [Files],
// whose palette index 5 is (1, 2, 3).
func kfmWithAct(t *testing.T, act []byte) fstest.MapFS {
	t.Helper()
	fsys := fstest.MapFS{}
	dir := reference + "/chars/kfm"
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		raw, err := os.ReadFile(path.Join(dir, e.Name()))
		if err != nil {
			t.Fatal(err)
		}
		fsys["chars/kfm/"+e.Name()] = &fstest.MapFile{Data: raw}
	}
	def := string(fsys["chars/kfm/kfm.def"].Data)
	def = regexp.MustCompile(`(?i)\[Files\]`).ReplaceAllString(def, "[Files]\npal1 = kfm1.act")
	fsys["chars/kfm/kfm.def"] = &fstest.MapFile{Data: []byte(def)}
	if act != nil {
		fsys["chars/kfm/kfm1.act"] = &fstest.MapFile{Data: act}
	}
	return fsys
}

// char.go:4743-4800 (Ikemen GO 54d4148a): a character's first .act is its
// default palette.
func TestLoadFighter_ReadsTheFirstActPalette(t *testing.T) {
	act := make([]byte, 768)
	act[(255-5)*3], act[(255-5)*3+1], act[(255-5)*3+2] = 1, 2, 3 // .act triplets are stored in reverse
	f, err := LoadFighter(kfmWithAct(t, act), "chars/kfm/kfm.def")
	if err != nil {
		t.Fatal(err)
	}
	if f.Acts[0] == nil || f.Acts[0][5] != (color.RGBA{R: 1, G: 2, B: 3, A: 255}) {
		t.Fatalf("pal1 = %v, want index 5 = 1,2,3", f.Acts[0])
	}
}

func TestLoadFighter_AMissingOrBrokenActLeavesTheSpritesPalettes(t *testing.T) {
	for name, act := range map[string][]byte{"missing": nil, "too short": make([]byte, 10)} {
		f, err := LoadFighter(kfmWithAct(t, act), "chars/kfm/kfm.def")
		if err != nil {
			t.Fatal(err)
		}
		if f.Acts[0] != nil {
			t.Errorf("%s act: pal1 %v, want none", name, f.Acts[0])
		}
	}
}

// v2Sheet is an SFF v2 sheet of four 1x1 sprites, each pixel index 5, drawn
// with the banks (1,1), (1,2), (2,1) and (1,1) again: sprite (0,n) is the
// n-th. Index 5 is red 10 in (1,1), green 20 in (1,2), blue 30 in (2,1).
func v2Sheet(t *testing.T, banks []sff.V2WritePalette) *bytes.Reader {
	t.Helper()
	var sprites []sff.V2WriteSprite
	for image, bank := range []int{0, 1, 2, 0} {
		sprites = append(sprites, sff.V2WriteSprite{
			Group: 0, Image: image, Width: 1, Height: 1, Format: sff.V2FormatRaw, ColorDepth: 8,
			PaletteIndex: bank, PixelData: []byte{5},
		})
	}
	var buf bytes.Buffer
	if err := sff.SerializeV2(&buf, [4]byte{0, 1, 0, 2}, sprites, banks); err != nil {
		t.Fatal(err)
	}
	return bytes.NewReader(buf.Bytes())
}

func bank(group, number int, r, g, b byte) sff.V2WritePalette {
	data := make([]byte, 256*4)
	data[5*4], data[5*4+1], data[5*4+2], data[5*4+3] = r, g, b, 255
	return sff.V2WritePalette{Group: group, Number: number, ColorCount: 256, ColorData: data}
}

func act(r, g, b byte) *sff.Palette {
	var p sff.Palette
	p[5] = color.RGBA{R: r, G: g, B: b, A: 255}
	return &p
}

func pixel(t *testing.T, f *Fighter, sheet *bytes.Reader, image int) color.RGBA {
	t.Helper()
	px, _, _, err := f.ResolveSprite(sheet, 0, image)
	if err != nil {
		t.Fatal(err)
	}
	return px[0]
}

func threeBanks(t *testing.T) *bytes.Reader {
	return v2Sheet(t, []sff.V2WritePalette{bank(1, 1, 10, 0, 0), bank(1, 2, 0, 20, 0), bank(2, 1, 0, 0, 30)})
}

// char.go:4827-4855, 4913 (Ikemen GO 54d4148a)
func TestFighterResolveSprite_V2ActPaletteReplacesTheFirstPaletteSprites(t *testing.T) {
	f := &Fighter{}
	f.Acts[0] = act(1, 2, 3)
	sheet := threeBanks(t)
	want := color.RGBA{R: 1, G: 2, B: 3, A: 255}
	for _, image := range []int{0, 3} {
		if got := pixel(t, f, sheet, image); got != want {
			t.Errorf("sprite %d = %v, want %v", image, got, want)
		}
	}
}

func TestFighterResolveSprite_V2SpritesOfOtherPalettesKeepTheirs(t *testing.T) {
	f := &Fighter{}
	f.Acts[0] = act(1, 2, 3)
	sheet := threeBanks(t)
	if got, want := pixel(t, f, sheet, 1), (color.RGBA{G: 20, A: 255}); got != want {
		t.Errorf("sprite of (1,2) = %v, want %v", got, want)
	}
	if got, want := pixel(t, f, sheet, 2), (color.RGBA{B: 30, A: 255}); got != want {
		t.Errorf("sprite of (2,1) = %v, want %v", got, want)
	}
}

func TestFighterResolveSprite_V2ActReplacesTheSheetPaletteOfItsNumber(t *testing.T) {
	f := &Fighter{}
	f.Acts[1] = act(4, 5, 6)
	if got, want := pixel(t, f, threeBanks(t), 1), (color.RGBA{R: 4, G: 5, B: 6, A: 255}); got != want {
		t.Errorf("sprite of (1,2) = %v, want %v", got, want)
	}
}

func TestFighterResolveSprite_V2WithoutActKeepsTheSheetPalettes(t *testing.T) {
	f := &Fighter{}
	if got, want := pixel(t, f, threeBanks(t), 0), (color.RGBA{R: 10, A: 255}); got != want {
		t.Errorf("sprite of (1,1) = %v, want %v", got, want)
	}
}

func TestFighterResolveSprite_V2SelectedPaletteDrawsTheFirstPaletteSprites(t *testing.T) {
	f := &Fighter{PaletteNo: 2}
	if got, want := pixel(t, f, threeBanks(t), 0), (color.RGBA{G: 20, A: 255}); got != want {
		t.Errorf("sprite of (1,1) with palette 2 = %v, want %v", got, want)
	}
}

func TestFighterResolveSprite_V2MissingSelectedPaletteRollsOverToTheFirstExisting(t *testing.T) {
	for _, no := range []int{7, 13, -2} {
		f := &Fighter{PaletteNo: no}
		f.Acts[0] = act(1, 2, 3)
		f.Acts[2] = act(7, 8, 9)
		if got, want := pixel(t, f, threeBanks(t), 0), (color.RGBA{R: 1, G: 2, B: 3, A: 255}); got != want {
			t.Errorf("palette %d: sprite of (1,1) = %v, want pal1 %v", no, got, want)
		}
	}
}

func TestFighterResolveSprite_V2ExistingLaterActIsNotRolledOver(t *testing.T) {
	f := &Fighter{PaletteNo: 3}
	f.Acts[0] = act(1, 2, 3)
	f.Acts[2] = act(7, 8, 9)
	if got, want := pixel(t, f, threeBanks(t), 0), (color.RGBA{R: 7, G: 8, B: 9, A: 255}); got != want {
		t.Errorf("sprite of (1,1) = %v, want pal3 %v", got, want)
	}
}

func TestFighterResolveSprite_V2SelectedActDrawsTheFirstPaletteSpritesOnly(t *testing.T) {
	f := &Fighter{PaletteNo: 2}
	f.Acts[1] = act(4, 5, 6)
	sheet := threeBanks(t)
	if got, want := pixel(t, f, sheet, 0), (color.RGBA{R: 4, G: 5, B: 6, A: 255}); got != want {
		t.Errorf("sprite of (1,1) = %v, want %v", got, want)
	}
	if got, want := pixel(t, f, sheet, 2), (color.RGBA{B: 30, A: 255}); got != want {
		t.Errorf("sprite of (2,1) = %v, want %v", got, want)
	}
}

// image.go:2280-2283, char.go:9675-9680: a bank linked to (1,1) is remapped too.
func TestFighterResolveSprite_V2SpriteOfABankLinkedToTheFirstPaletteTakesTheSelectedOne(t *testing.T) {
	linked := sff.V2WritePalette{Group: 1, Number: 3, ColorCount: 256, LinkedIndex: 0}
	sheet := v2Sheet(t, []sff.V2WritePalette{bank(1, 1, 10, 0, 0), linked, bank(2, 1, 0, 0, 30)})
	f := &Fighter{}
	f.Acts[0] = act(1, 2, 3)
	if got, want := pixel(t, f, sheet, 1), (color.RGBA{R: 1, G: 2, B: 3, A: 255}); got != want {
		t.Errorf("sprite of the bank linked to (1,1) = %v, want %v", got, want)
	}
}

func TestFighterResolveSprite_V2UnknownSpriteIsReportedAsNotFound(t *testing.T) {
	f := &Fighter{}
	_, _, _, err := f.ResolveSprite(threeBanks(t), 9, 9)
	if err == nil || !strings.HasPrefix(err.Error(), "sprite not found: ") {
		t.Fatalf("err = %v, want a sprite not found error", err)
	}
}

// A palette bank the table does not have is the first bank, as Ikemen GO's
// PaletteList.Get gives it (sff v0.12.0): the sprite is drawn, not refused.
func TestFighterResolveSprite_V2BankOutOfTheTableIsDrawnWithTheFirstBank(t *testing.T) {
	// Two banks only: sprite (0,2) names bank 2.
	f := &Fighter{PaletteNo: 13}
	f.Acts[0] = act(1, 2, 3)
	sheet := v2Sheet(t, []sff.V2WritePalette{bank(1, 1, 10, 0, 0), bank(1, 2, 0, 20, 0)})
	got, _, _, err := f.ResolveSprite(sheet, 0, 2)
	if err != nil {
		t.Fatalf("a sprite whose palette bank does not exist: %v", err)
	}
	if got[0].R != 10 {
		t.Errorf("pixel = %v, want the first bank's red 10", got[0])
	}
}

func TestReadActPalettes_KeepTheNumberOfEachPaletteAndTheFirstTwelve(t *testing.T) {
	good := make([]byte, 768)
	fsys := fstest.MapFS{"c/broken.act": {Data: make([]byte, 10)}}
	names := []string{"broken.act"}
	for i := 1; i <= 13; i++ {
		name := "p" + string(rune('a'+i)) + ".act"
		fsys["c/"+name] = &fstest.MapFile{Data: good}
		names = append(names, name)
	}
	acts := readActPalettes(fsys, "c", names)
	if acts[0] != nil {
		t.Error("the broken pal1 must stay empty")
	}
	for i := 1; i < PaletteMax; i++ {
		if acts[i] == nil {
			t.Errorf("pal%d was not read", i+1)
		}
	}
}

// v1Sheet is an SFF v1 sheet of 1x1 sprites of pixel index 5: (0,0) owns the
// first palette (red 10 at index 5), (0,1) shares it, (1,0) owns a second one
// (blue 30).
func v1Sheet(t *testing.T) *bytes.Reader {
	t.Helper()
	palette := func(r, g, b byte) []byte {
		p := make([]byte, 768)
		p[15], p[16], p[17] = r, g, b
		return p
	}
	pcx, err := sff.EncodePCX(&sff.PCXImage{Width: 1, Height: 1, Pixels: []byte{5}})
	if err != nil {
		t.Fatal(err)
	}
	sprites := []sff.V1WriteSprite{
		{Group: 0, Image: 0, PixelData: pcx, Palette: palette(10, 0, 0)},
		{Group: 0, Image: 1, PixelData: pcx, SharedPalette: true},
		{Group: 1, Image: 0, PixelData: pcx, Palette: palette(0, 0, 30)},
	}
	var buf bytes.Buffer
	if err := sff.SerializeV1(&buf, [4]byte{1, 0, 0, 1}, true, sprites); err != nil {
		t.Fatal(err)
	}
	return bytes.NewReader(buf.Bytes())
}

func pixelAt(t *testing.T, f *Fighter, sheet *bytes.Reader, group, image int) color.RGBA {
	t.Helper()
	px, _, _, err := f.ResolveSprite(sheet, group, image)
	if err != nil {
		t.Fatal(err)
	}
	return px[0]
}

// char.go:4762-4806 (Ikemen GO 54d4148a)
func TestFighterResolveSprite_V1ActReplacesTheFirstPaletteSprites(t *testing.T) {
	f := &Fighter{}
	f.Acts[0] = act(1, 2, 3)
	want := color.RGBA{R: 1, G: 2, B: 3, A: 255}
	for _, image := range []int{0, 1} {
		if got := pixelAt(t, f, v1Sheet(t), 0, image); got != want {
			t.Errorf("sprite (0,%d) = %v, want %v", image, got, want)
		}
	}
	if got, want := pixelAt(t, f, v1Sheet(t), 1, 0), (color.RGBA{B: 30, A: 255}); got != want {
		t.Errorf("sprite with its own palette = %v, want %v", got, want)
	}
}

// char.go:4888-4908: with palette 1 not read, the first one read is selected.
func TestFighterResolveSprite_V1MissingSelectedActRollsOverToTheFirstRead(t *testing.T) {
	f := &Fighter{PaletteNo: 1}
	f.Acts[1] = act(4, 5, 6)
	f.Acts[2] = act(7, 8, 9)
	if got, want := pixelAt(t, f, v1Sheet(t), 0, 0), (color.RGBA{R: 4, G: 5, B: 6, A: 255}); got != want {
		t.Errorf("sprite (0,0) = %v, want %v", got, want)
	}
}

func TestFighterResolveSprite_V1SelectedActDrawsTheFirstPaletteSprites(t *testing.T) {
	f := &Fighter{PaletteNo: 3}
	f.Acts[0] = act(1, 2, 3)
	f.Acts[2] = act(7, 8, 9)
	if got, want := pixelAt(t, f, v1Sheet(t), 0, 0), (color.RGBA{R: 7, G: 8, B: 9, A: 255}); got != want {
		t.Errorf("sprite (0,0) = %v, want %v", got, want)
	}
}

func TestFighterResolveSprite_V1WithoutActKeepsTheSheetPalettes(t *testing.T) {
	if got, want := pixelAt(t, &Fighter{}, v1Sheet(t), 0, 1), (color.RGBA{R: 10, A: 255}); got != want {
		t.Errorf("sprite (0,1) = %v, want %v", got, want)
	}
}

// The reference kfm is an SFF v2 character.
func TestLoadFighter_ActPaletteDrawsAV2CharacterSprite(t *testing.T) {
	act := bytes.Repeat([]byte{1, 2, 3}, 256) // every colour (1,2,3)
	fsys := kfmWithAct(t, act)
	f, err := LoadFighter(fsys, "chars/kfm/kfm.def")
	if err != nil {
		t.Fatal(err)
	}
	got, _, _, err := f.ResolveSprite(bytes.NewReader(fsys["chars/kfm/kfm.sff"].Data), 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	opaque := 0
	for _, c := range got {
		if c.A == 0 {
			continue
		}
		opaque++
		if c != (color.RGBA{R: 1, G: 2, B: 3, A: 255}) {
			t.Fatalf("pixel %v, want 1,2,3 opaque", c)
		}
	}
	if opaque == 0 {
		t.Fatal("the sprite has no opaque pixel")
	}
}

func samePixels(a, b []color.RGBA) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func remapped(t *testing.T, f *Fighter, sheet *bytes.Reader, image int, dst Remap) color.RGBA {
	t.Helper()
	px, _, _, err := f.ResolveSpriteRemapped(sheet, 0, image, dst)
	if err != nil {
		t.Fatal(err)
	}
	return px[0]
}

// RemapPal gives every sprite the palette (group, item) of the sheet
// (forceRemapPal, char.go:9698-9740).
func TestFighterResolveSpriteRemapped_V2EverySpriteTakesTheNamedPalette(t *testing.T) {
	f := &Fighter{}
	sheet := threeBanks(t)
	want := color.RGBA{G: 20, A: 255}
	for image := range 4 {
		if got := remapped(t, f, sheet, image, Remap{On: true, Group: 1, Item: 2}); got != want {
			t.Errorf("sprite %d = %v, want %v", image, got, want)
		}
	}
	if got, want := remapped(t, f, sheet, 0, Remap{On: true, Group: 2, Item: 1}), (color.RGBA{B: 30, A: 255}); got != want {
		t.Errorf("sprite 0 with palette (2,1) = %v, want %v", got, want)
	}
}

// The palette (1, n) is the .act of that number when the character has one.
func TestFighterResolveSpriteRemapped_V2ThePaletteOneOfAnActIsTheAct(t *testing.T) {
	f := &Fighter{}
	f.Acts[1] = act(7, 8, 9)
	if got, want := remapped(t, f, threeBanks(t), 2, Remap{On: true, Group: 1, Item: 2}), (color.RGBA{R: 7, G: 8, B: 9, A: 255}); got != want {
		t.Errorf("sprite = %v, want the act %v", got, want)
	}
}

// A palette the sheet does not have, or of another colour count, remaps
// nothing: the sprite keeps the palette it is drawn with.
func TestFighterResolveSpriteRemapped_V2UnknownOrOtherDepthPaletteKeepsTheSprite(t *testing.T) {
	f := &Fighter{}
	sheet := threeBanks(t)
	if got, want := remapped(t, f, sheet, 0, Remap{On: true, Group: 9, Item: 9}), (color.RGBA{R: 10, A: 255}); got != want {
		t.Errorf("unknown palette: sprite = %v, want its own %v", got, want)
	}
	short := bank(1, 2, 0, 20, 0)
	short.ColorCount = 16
	sheet = v2Sheet(t, []sff.V2WritePalette{bank(1, 1, 10, 0, 0), short, bank(2, 1, 0, 0, 30)})
	if got, want := remapped(t, f, sheet, 0, Remap{On: true, Group: 1, Item: 2}), (color.RGBA{R: 10, A: 255}); got != want {
		t.Errorf("16-colour palette: sprite = %v, want its own %v", got, want)
	}
}
