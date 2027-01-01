package game

import (
	"bytes"
	"testing"
	"testing/fstest"

	"github.com/openkakutou/engine/v2"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/sff"
)

// borrowingMatch is two different characters, the palette lists of their sheets of different lengths: player 1 in
// palette 1 and player 2, the borrower, in palette 2.
func borrowingMatch(t *testing.T) *Match {
	t.Helper()
	p1, p2 := v1KfmPair(t, [2]int{1, 2})
	p2.Acts[2] = act(1, 2, 3)
	m, err := NewMatch(p1, p2, wideStage(), Setup{Rounds: 1})
	if err != nil {
		t.Fatal(err)
	}
	return m
}

// animSpriteSetup applies the owner's drawPal to the sprites a player borrows, and SwapPalMap ignores the borrower's map
// when the two palette lists are not of the same length (v1.0.0, char.go:7420-7436, image.go:558-564).
func TestFighterDrawnRemaps_WithAnotherPlayersSpritesWearThatPlayersPalette(t *testing.T) {
	m := borrowingMatch(t)
	want := remapList(nil, [4]int{1, 1, 1, 1})
	if got := m.FighterDrawnRemaps(1, 0); !equalRemaps(got, want) {
		t.Errorf("remaps = %v, want the owner's %v, not the borrower's palette 2", got, want)
	}
}

func TestFighterDrawnRemaps_FollowTheOwnersRemapPal(t *testing.T) {
	m := borrowingMatch(t)
	m.runtimes[0].Context.PalRemaps = remapList(nil, [4]int{1, 1, 1, 2})
	if got, want := m.FighterDrawnRemaps(1, 0), remapList(nil, [4]int{1, 1, 1, 2}); !equalRemaps(got, want) {
		t.Errorf("remaps = %v, want %v", got, want)
	}
}

// Palette lists of the same length (a mirror match): the borrower's own map is used (SwapPalMap, image.go:558-564).
func TestFighterDrawnRemaps_OfTheSameSheetLengthKeepTheBorrowersOwn(t *testing.T) {
	p1, p2 := v1KfmPair(t, [2]int{1, 2})
	m, err := NewMatch(p1, p2, wideStage(), Setup{Rounds: 1})
	if err != nil {
		t.Fatal(err)
	}
	want := remapList(nil, [4]int{1, 1, 1, 2})
	if got := m.FighterDrawnRemaps(1, 0); !equalRemaps(got, want) {
		t.Errorf("remaps = %v, want the borrower's %v", got, want)
	}
}

func TestFighterDrawnRemaps_WithItsOwnSpritesAreItsOwn(t *testing.T) {
	m := borrowingMatch(t)
	want := remapList(nil, [4]int{1, 1, 1, 2})
	if got := m.FighterDrawnRemaps(1, 1); !equalRemaps(got, want) {
		t.Errorf("remaps = %v, want %v", got, want)
	}
}

// A helper without ownpal does not get the drawPal step (char.go:6889, 7426): with another sheet's length its borrowed
// sprites show the sheet's first palette, with ownpal they take the owner's.
func TestHelperDrawnRemaps_WithoutOwnpalWearTheSheetsFirstPalette(t *testing.T) {
	m := borrowingMatch(t)
	m.runtimes[0].Context.PalRemaps = remapList(nil, [4]int{1, 1, 1, 2})
	m.runtimes[1].Helpers = []engine.Helper{{Serial: 1}, {Serial: 2, OwnPal: true}}
	want := remapList(nil, [4]int{1, 1, 1, 1})
	if got := m.HelperDrawnRemaps(1, 0, 0); !equalRemaps(got, want) {
		t.Errorf("without ownpal: remaps = %v, want %v", got, want)
	}
	if got, want := m.HelperDrawnRemaps(1, 1, 0), remapList(nil, [4]int{1, 1, 1, 2}); !equalRemaps(got, want) {
		t.Errorf("with ownpal: remaps = %v, want the owner's %v", got, want)
	}
}

// An afterimage keeps the colours the fighter was drawn with.
func TestMatch_AnAfterImageOfBorrowedSpritesKeepsTheOwnersPalette(t *testing.T) {
	m := borrowingMatch(t)
	untilFight(t, m)
	trail := &m.AfterImages[1]
	trail.Start(aiEvent("AfterImage", map[string][]float64{"time": {-1}}), true)
	m.runtimes[1].Context.AnimSource = evaluator.AnimSource{Sprites: 1}
	if err := m.Step([2]input.TickInput{}); err != nil {
		t.Fatal(err)
	}
	want := remapList(nil, [4]int{1, 1, 1, 1})
	if got := m.DrawnAnim(1).SpriteOwner; got != 0 {
		t.Fatalf("sprites of %d, want 0", got)
	}
	last := trail.ring[(trail.idx-1+len(trail.ring))%len(trail.ring)]
	if !equalRemaps(last.Remaps, want) {
		t.Errorf("ghost remaps = %v, want %v", last.Remaps, want)
	}
}

// A shadow and a reflection are cast from the body as it is drawn.
func TestCasters_OfBorrowedSpritesCarryTheOwnersPalette(t *testing.T) {
	m := borrowingMatch(t)
	m.runtimes[1].Context.AnimSource = evaluator.AnimSource{Sprites: 1}
	m.runtimes[1].Context.DrawAnim()
	m.syncAnim()
	want := remapList(nil, [4]int{1, 1, 1, 1})
	for _, c := range m.casters(1) {
		if !equalRemaps(c.remaps, want) {
			t.Errorf("caster remaps = %v, want %v", c.remaps, want)
		}
	}
}

// v1SheetOf is an SFF v1 sheet of n sprites, each with a palette of its own.
func v1SheetOf(t *testing.T, n int) []byte {
	t.Helper()
	pcx, err := sff.EncodePCX(&sff.PCXImage{Width: 1, Height: 1, Pixels: []byte{5}})
	if err != nil {
		t.Fatal(err)
	}
	var sprites []sff.V1WriteSprite
	for image := range n {
		sprites = append(sprites, sff.V1WriteSprite{Group: 0, Image: image, PixelData: pcx, Palette: make([]byte, 768)})
	}
	var buf bytes.Buffer
	if err := sff.SerializeV1(&buf, [4]byte{1, 0, 0, 1}, true, sprites); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// wearSheet makes the sprite file of f the sheet data, with an .act for each of the first acts palettes.
func wearSheet(f *Fighter, data []byte, acts int) {
	f.SffPath = "sheet.sff"
	f.Program.Sheet = &sheetReads{fighter: f, fsys: fstest.MapFS{"sheet.sff": {Data: data}}}
	f.Acts = [PaletteMax]*sff.Palette{}
	for i := range acts {
		f.Acts[i] = act(1, 2, 3)
	}
}

func sheetMatch(t *testing.T, ownerPalettes, borrowerPalettes, acts int) *Match {
	t.Helper()
	p1, p2 := v1KfmPair(t, [2]int{1, 2})
	wearSheet(p1, v1SheetOf(t, ownerPalettes), acts)
	wearSheet(p2, v1SheetOf(t, borrowerPalettes), acts)
	m, err := NewMatch(p1, p2, wideStage(), Setup{Rounds: 1})
	if err != nil {
		t.Fatal(err)
	}
	return m
}

// SwapPalMap compares the whole length of the lists: the palettes a v1 sheet holds count, not only its .act files
// (v1.0.0, image.go:558-564, 1081-1089, char.go:4408-4416).
func TestFighterDrawnRemaps_V1SheetsWithTheSameActsButOtherEmbeddedPalettesAreNotTheSameLength(t *testing.T) {
	m := sheetMatch(t, 2, 3, 12)
	want := remapList(nil, [4]int{1, 1, 1, 1})
	if got := m.FighterDrawnRemaps(1, 0); !equalRemaps(got, want) {
		t.Errorf("remaps = %v, want the owner's %v", got, want)
	}
}

func TestFighterDrawnRemaps_V1SheetsOfTheSameRealLengthKeepTheBorrowersOwn(t *testing.T) {
	m := sheetMatch(t, 2, 2, 12)
	want := remapList(nil, [4]int{1, 1, 1, 2})
	if got := m.FighterDrawnRemaps(1, 0); !equalRemaps(got, want) {
		t.Errorf("remaps = %v, want the borrower's %v", got, want)
	}
}

func TestSheetPalettes_LengthOfAV1SheetCountsItsEmbeddedPalettesAndItsActs(t *testing.T) {
	f := &Fighter{}
	f.Acts[0] = act(1, 2, 3)
	f.Acts[2] = act(1, 2, 3)
	if got := f.SheetPalettes(v1Sheet(t)).length; got != 4 {
		t.Errorf("length = %d, want 2 embedded palettes and 2 .act files", got)
	}
}

func TestSheetPalettes_LengthOfAV2SheetCountsEveryHeaderEntryAndTheActsItDoesNotHave(t *testing.T) {
	banks := []sff.V2WritePalette{bank(1, 1, 10, 0, 0), bank(1, 1, 0, 20, 0), bank(2, 1, 0, 0, 30)}
	f := &Fighter{}
	if got := f.SheetPalettes(v2Sheet(t, banks)).length; got != 3 {
		t.Errorf("length = %d, want 3 entries though (1, 1) is there twice", got)
	}
	f.Acts[0] = act(1, 2, 3) // overwrites (1, 1)
	f.Acts[4] = act(1, 2, 3) // a new palette
	if got := f.SheetPalettes(v2Sheet(t, banks)).length; got != 4 {
		t.Errorf("length = %d, want 4: the .act of (1, 1) overwrites, the one of (1, 5) adds", got)
	}
}

// In a v1 sheet index 0 is redirected to the first .act found when that one is not number 1 (char.go:4419-4424).
func TestHelperDrawnRemaps_V1OwnerWithoutFirstActShowsTheFirstActFound(t *testing.T) {
	p1, p2 := v1KfmPair(t, [2]int{1, 2})
	p1.Acts = [PaletteMax]*sff.Palette{}
	p1.Acts[1], p1.Acts[2] = act(1, 2, 3), act(1, 2, 3)
	p2.Acts = [PaletteMax]*sff.Palette{}
	p2.Acts[2], p2.Acts[3], p2.Acts[4] = act(1, 2, 3), act(1, 2, 3), act(1, 2, 3)
	p2.PaletteNo = 3
	m, err := NewMatch(p1, p2, wideStage(), Setup{Rounds: 1})
	if err != nil {
		t.Fatal(err)
	}
	m.runtimes[1].Helpers = []engine.Helper{{Serial: 1}}
	want := remapList(nil, [4]int{1, 1, 1, 2})
	if got := m.HelperDrawnRemaps(1, 0, 0); !equalRemaps(got, want) {
		t.Errorf("remaps = %v, want %v", got, want)
	}
}
