package game

import (
	"bytes"
	"image/color"
	"testing"
	"testing/fstest"

	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/sff"
)

// remapList plays RemapPal controllers in order on a list, as a character does.
func remapList(list evaluator.PalRemaps, pairs ...[4]int) evaluator.PalRemaps {
	for _, p := range pairs {
		list = list.AfterRemapPal([2]int{p[0], p[1]}, [2]int{p[2], p[3]})
	}
	return list
}

// v1Fighter wears palette selected of an SFF v1 sheet and has the .act files
// 1 (1,2,3), 2 (7,8,9) and 3 (4,5,6).
func v1Fighter(selected int) *Fighter {
	f := &Fighter{SheetV1: true, PaletteNo: selected}
	f.Acts[0] = act(1, 2, 3)
	f.Acts[1] = act(7, 8, 9)
	f.Acts[2] = act(4, 5, 6)
	return f
}

// At the start of a match an SFF v1 fighter remaps its first palette to the
// selected one (system.go:2572-2575): the palette ResolveSprite draws, so no
// sprite is drawn in another one.
func TestSheetPalettes_V1TheStartRemapDrawsTheSelectedPaletteAsResolveSpriteDoes(t *testing.T) {
	f := v1Fighter(2)
	start := f.StartRemaps()
	if want := (evaluator.PalRemaps{{Source: [2]int{1, 1}, Dest: [2]int{1, 2}}}); !equalRemaps(start, want) {
		t.Fatalf("StartRemaps = %v, want %v", start, want)
	}
	palettes := f.SheetPalettes(v1Sheet(t))
	if got := palettes.Drawn(start, 0, 0); got != (Remap{}) {
		t.Errorf("sprite (0,0) with the start remap = %+v, want none", got)
	}
}

func equalRemaps(a, b evaluator.PalRemaps) bool {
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

func TestStartRemaps_AnSFFV2SheetHasNone(t *testing.T) {
	f := &Fighter{PaletteNo: 2}
	if got := f.StartRemaps(); len(got) != 0 {
		t.Errorf("StartRemaps = %v, want none", got)
	}
}

// Dark Phoenix, palette 1: RemapPal 1,1 to 1,2 while var(16) is 2, 1,1 to 1,1
// before (Phoenix.cns 887-899). Her sprites are red once she transforms, and
// in their own colours again when she maps 1,1 to itself.
func TestSheetPalettes_V1ARemapOfTheFirstPaletteDrawsTheOtherActAndBack(t *testing.T) {
	f := v1Fighter(1)
	palettes := f.SheetPalettes(v1Sheet(t))
	list := remapList(f.StartRemaps(), [4]int{1, 1, 1, 1})
	if got := palettes.Drawn(list, 0, 0); got != (Remap{}) {
		t.Errorf("before the transformation: %+v, want none (the first act)", got)
	}
	list = remapList(list, [4]int{1, 1, 1, 2})
	for _, image := range []int{0, 1} {
		if got, want := palettes.Drawn(list, 0, image), (Remap{On: true, Group: 1, Item: 2}); got != want {
			t.Errorf("after the transformation sprite (0,%d) = %+v, want %+v", image, got, want)
		}
	}
	list = remapList(list, [4]int{1, 1, 1, 1})
	if got := palettes.Drawn(list, 0, 0); got != (Remap{}) {
		t.Errorf("after the remap back: %+v, want none", got)
	}
}

// The sprite with a palette of its own is not drawn from the palette table.
func TestSheetPalettes_V1ASpriteWithItsOwnPaletteIsNotRemapped(t *testing.T) {
	f := v1Fighter(1)
	palettes := f.SheetPalettes(v1Sheet(t))
	list := remapList(f.StartRemaps(), [4]int{1, 1, 1, 2})
	if got := palettes.Drawn(list, 1, 0); got != (Remap{}) {
		t.Errorf("sprite (1,0) = %+v, want none", got)
	}
}

// A remap that clears the list leaves palette 1,1: the sheet's first palette
// is the first act, not the selected one.
func TestSheetPalettes_V1ClearingTheRemapsDrawsTheFirstPalette(t *testing.T) {
	f := v1Fighter(2)
	palettes := f.SheetPalettes(v1Sheet(t))
	cleared := remapList(f.StartRemaps(), [4]int{-1, 0, -1, 0})
	if got, want := palettes.Drawn(cleared, 0, 0), (Remap{On: true, Group: 1, Item: 1}); got != want {
		t.Errorf("after a clear = %+v, want %+v", got, want)
	}
}

// 1,1 to 1,2 then 1,2 to 1,3 draws a sprite of 1,1 with 1,2: one lookup, not a
// chain (char.go:9671-9674).
func TestSheetPalettes_V1AChainIsOneLookup(t *testing.T) {
	f := v1Fighter(1)
	palettes := f.SheetPalettes(v1Sheet(t))
	list := remapList(nil, [4]int{1, 1, 1, 2}, [4]int{1, 2, 1, 3})
	if got, want := palettes.Drawn(list, 0, 0), (Remap{On: true, Group: 1, Item: 2}); got != want {
		t.Errorf("sprite of 1,1 = %+v, want %+v", got, want)
	}
}

// A palette the character has no file for leaves the earlier remap in force.
func TestSheetPalettes_V1APaletteThatDoesNotExistIsSkipped(t *testing.T) {
	f := v1Fighter(1)
	palettes := f.SheetPalettes(v1Sheet(t))
	list := remapList(nil, [4]int{1, 1, 1, 3}, [4]int{1, 1, 1, 9})
	if got, want := palettes.Drawn(list, 0, 0), (Remap{On: true, Group: 1, Item: 3}); got != want {
		t.Errorf("sprite of 1,1 = %+v, want %+v", got, want)
	}
}

func TestSheetPalettes_V1AForceDrawsEverySpriteWithTheDest(t *testing.T) {
	f := v1Fighter(2)
	palettes := f.SheetPalettes(v1Sheet(t))
	list := remapList(f.StartRemaps(), [4]int{-1, 0, 1, 3})
	if got, want := palettes.Drawn(list, 0, 1), (Remap{On: true, Group: 1, Item: 3}); got != want {
		t.Errorf("sprite (0,1) = %+v, want %+v", got, want)
	}
}

// An SFF v1 sheet without a first .act draws (1,1) with its own palette: a
// remap back to 1,1 gives the sheet's colours, not the selected act.
func TestFighterResolveSpriteRemapped_V1TheFirstPaletteWithoutActIsTheSheetsOwn(t *testing.T) {
	f := &Fighter{SheetV1: true, PaletteNo: 2}
	f.Acts[1] = act(7, 8, 9)
	px, _, _, err := f.ResolveSpriteRemapped(v1Sheet(t), 0, 0, Remap{On: true, Group: 1, Item: 1})
	if err != nil {
		t.Fatal(err)
	}
	if want := (color.RGBA{R: 10, A: 255}); px[0] != want {
		t.Errorf("pixel = %v, want the sheet's own %v", px[0], want)
	}
}

func TestSheetPalettes_V2TheSpritesOfTheSourcePaletteTakeTheDest(t *testing.T) {
	f := &Fighter{}
	palettes := f.SheetPalettes(threeBanks(t))
	list := remapList(nil, [4]int{1, 1, 1, 2})
	for _, image := range []int{0, 3} {
		if got, want := palettes.Drawn(list, 0, image), (Remap{On: true, Group: 1, Item: 2}); got != want {
			t.Errorf("sprite (0,%d) = %+v, want %+v", image, got, want)
		}
	}
	for _, image := range []int{1, 2} {
		if got := palettes.Drawn(list, 0, image); got != (Remap{}) {
			t.Errorf("sprite (0,%d) = %+v, want its own palette", image, got)
		}
	}
}

func TestSheetPalettes_V2APaletteOfOtherColourCountIsSkipped(t *testing.T) {
	short := bank(2, 1, 0, 0, 30)
	short.ColorCount = 16
	sheet := v2Sheet(t, []sff.V2WritePalette{bank(1, 1, 10, 0, 0), bank(1, 2, 0, 20, 0), short})
	palettes := (&Fighter{}).SheetPalettes(sheet)
	list := remapList(nil, [4]int{1, 1, 1, 2}, [4]int{1, 1, 2, 1})
	if got, want := palettes.Drawn(list, 0, 0), (Remap{On: true, Group: 1, Item: 2}); got != want {
		t.Errorf("sprite (0,0) = %+v, want %+v (the 16 colour dest is skipped)", got, want)
	}
}

// ResolveSprite loads the sprites of (1,1) in the selected palette, which the common state 5900 remaps them to; with
// an SFF v2 sheet they start in their own (system.go:2524-2530), so until a RemapPal, or after a clear, they are
// remapped back to it. A remap of another source leaves that, a force starts from the identity.
func TestSheetPalettes_V2ASpriteOfTheFirstPaletteStartsInItsOwnUntilItIsRemappedToTheSelected(t *testing.T) {
	f := &Fighter{PaletteNo: 2}
	palettes := f.SheetPalettes(threeBanks(t))
	own := Remap{On: true, Group: 1, Item: 1}
	if got := palettes.Drawn(nil, 0, 0); got != own {
		t.Errorf("no remap: %+v, want its own %+v", got, own)
	}
	other := remapList(nil, [4]int{2, 1, 1, 2})
	if got := palettes.Drawn(other, 0, 0); got != own {
		t.Errorf("remap of 2,1: sprite (0,0) = %+v, want its own %+v", got, own)
	}
	toSelected := remapList(nil, [4]int{1, 1, 1, 2})
	if got := palettes.Drawn(toSelected, 0, 0); got != (Remap{}) {
		t.Errorf("remap of 1,1 to the selected: sprite (0,0) = %+v, want none (the texture is in it)", got)
	}
	forced := remapList(nil, [4]int{-1, 0, 1, 1})
	if got := palettes.Drawn(forced, 0, 0); got != own {
		t.Errorf("force of 1,1: sprite (0,0) = %+v, want %+v", got, own)
	}
	if got := (&Fighter{}).SheetPalettes(threeBanks(t)).Drawn(nil, 0, 0); got != (Remap{}) {
		t.Errorf("palette 1 selected, no remap: %+v, want none", got)
	}
}

// char.go:9377-9467: a remap to a palette with another colour count is refused, so after 5900 the sprite keeps its own.
func TestSheetPalettes_V2TheSelectedPaletteOfOtherColourCountLeavesTheSpriteInItsOwn(t *testing.T) {
	short := bank(1, 2, 0, 20, 0)
	short.ColorCount = 16
	sheet := v2Sheet(t, []sff.V2WritePalette{bank(1, 1, 10, 0, 0), short, bank(2, 1, 0, 0, 30)})
	palettes := (&Fighter{PaletteNo: 2}).SheetPalettes(sheet)
	list := remapList(nil, [4]int{1, 1, 1, 2})
	if got, want := palettes.Drawn(list, 0, 0), (Remap{On: true, Group: 1, Item: 1}); got != want {
		t.Errorf("sprite (0,0) = %+v, want its own %+v", got, want)
	}
}

// A sprite of another palette than (1,1) is not drawn in the selected one.
func TestSheetPalettes_V2ASpriteOfAnotherPaletteStaysInItsOwn(t *testing.T) {
	palettes := (&Fighter{PaletteNo: 2}).SheetPalettes(threeBanks(t))
	list := remapList(nil, [4]int{1, 1, 1, 2})
	for _, remaps := range []evaluator.PalRemaps{nil, list} {
		if got := palettes.Drawn(remaps, 0, 2); got != (Remap{}) {
			t.Errorf("sprite (0,2) under %v = %+v, want none", remaps, got)
		}
	}
}

// The remap to (1,1) is the sprite's own colours: the sheet's, the .act 1 over it, a linked bank's.
func TestFighterResolveSpriteRemapped_V2TheFirstPaletteIsTheSpritesOwnWhateverIsSelected(t *testing.T) {
	to1 := Remap{On: true, Group: 1, Item: 1}
	f := &Fighter{PaletteNo: 2}
	px, _, _, err := f.ResolveSpriteRemapped(threeBanks(t), 0, 0, to1)
	if err != nil {
		t.Fatal(err)
	}
	if want := (color.RGBA{R: 10, A: 255}); px[0] != want {
		t.Errorf("sheet palette: %v, want %v", px[0], want)
	}
	f.Acts[0] = act(1, 2, 3)
	px, _, _, _ = f.ResolveSpriteRemapped(threeBanks(t), 0, 0, to1)
	if want := (color.RGBA{R: 1, G: 2, B: 3, A: 255}); px[0] != want {
		t.Errorf("with the .act 1: %v, want %v", px[0], want)
	}
	linked := sff.V2WritePalette{Group: 1, Number: 3, ColorCount: 256, LinkedIndex: 0}
	sheet := v2Sheet(t, []sff.V2WritePalette{bank(1, 1, 10, 0, 0), linked, bank(2, 1, 0, 0, 30)})
	px, _, _, _ = f.ResolveSpriteRemapped(sheet, 0, 1, to1)
	if want := (color.RGBA{R: 1, G: 2, B: 3, A: 255}); px[0] != want {
		t.Errorf("a sprite of a bank linked to (1,1): %v, want %v", px[0], want)
	}
}

// v2Fighter wears palette selected of the SFF v2 sheet threeBanks, (1,1) and (1,2), read as a match reads it.
func v2Fighter(t *testing.T, selected int) *Fighter {
	t.Helper()
	sheet := threeBanks(t)
	data := make([]byte, sheet.Len())
	if _, err := sheet.ReadAt(data, 0); err != nil {
		t.Fatal(err)
	}
	fsys := fstest.MapFS{"a.sff": {Data: data}}
	f := &Fighter{PaletteNo: selected, SffPath: "a.sff"}
	f.Program.Sheet = &sheetReads{fighter: f, fsys: fsys}
	return f
}

// char.go:4528-4550: a palette the sheet has no (1, n) for rolls over to the first it has, which PalNo says, so the
// RemapPal of the common state 5900 draws the palette ResolveSprite does.
func TestFighterPalNo_V2RollsOverToTheFirstExistingPalette(t *testing.T) {
	for selected, want := range map[int]int{7: 1, 13: 1, -2: 1, 2: 2, 1: 1} {
		if got := v2Fighter(t, selected).PalNo(); got != want {
			t.Errorf("palette %d: PalNo = %d, want %d", selected, got, want)
		}
	}
	f := v2Fighter(t, 7)
	f.Acts[2] = act(7, 8, 9)
	if got := f.PalNo(); got != 1 {
		t.Errorf("palette 7 with an .act 3: PalNo = %d, want 1", got)
	}
}

// A palette of a list is resolved once, and a character that asks for many
// different lists does not make the sheet keep them all.
func TestSheetPalettes_ATableIsResolvedOncePerListAndTheTablesAreBounded(t *testing.T) {
	palettes := (&Fighter{}).SheetPalettes(threeBanks(t))
	list := remapList(nil, [4]int{1, 1, 1, 2})
	first := palettes.tableOf(list)
	second := palettes.tableOf(remapList(nil, [4]int{1, 1, 1, 2}))
	if &first[0] != &second[0] {
		t.Error("the same list was resolved twice")
	}
	for i := range 3 * maxRemapTables {
		palettes.tableOf(remapList(nil, [4]int{1, 1, 1, 2}, [4]int{i, 7, 1, 1}))
	}
	if len(palettes.tables) > maxRemapTables {
		t.Errorf("%d tables kept, want at most %d", len(palettes.tables), maxRemapTables)
	}
}

func TestSheetPalettes_ADrawnPaletteAsksForNoAllocation(t *testing.T) {
	palettes := (&Fighter{}).SheetPalettes(threeBanks(t))
	list := remapList(nil, [4]int{1, 1, 1, 2})
	palettes.Drawn(list, 0, 0)
	if allocs := testing.AllocsPerRun(100, func() { palettes.Drawn(list, 0, 0) }); allocs != 0 {
		t.Errorf("%v allocations per call, want 0", allocs)
	}
}

// Ikemen GO's RemapPal of 1,1 also remaps whatever palettes sprites 0,0 and
// 9000,0 use (char.go): the portrait sprite 9000,0 and the sprites sharing its
// palette follow the .act as the body does, a sprite of another palette block
// does not.
func TestSheetPalettes_V1ThePortraitPaletteFollowsARemapOfTheFirstPalette(t *testing.T) {
	pcx, err := sff.EncodePCX(&sff.PCXImage{Width: 1, Height: 1, Pixels: []byte{5}})
	if err != nil {
		t.Fatal(err)
	}
	palette := func(r byte) []byte {
		p := make([]byte, 768)
		p[15] = r
		return p
	}
	sprites := []sff.V1WriteSprite{
		{Group: 0, Image: 0, PixelData: pcx, Palette: palette(10)},
		{Group: 0, Image: 1, PixelData: pcx, SharedPalette: true},
		{Group: 1, Image: 0, PixelData: pcx, Palette: palette(20)},
		{Group: 9000, Image: 0, PixelData: pcx, Palette: palette(30)},
		{Group: 9000, Image: 1, PixelData: pcx, SharedPalette: true},
	}
	var buf bytes.Buffer
	if err := sff.SerializeV1(&buf, [4]byte{1, 0, 0, 1}, true, sprites); err != nil {
		t.Fatal(err)
	}
	f := v1Fighter(1)
	palettes := f.SheetPalettes(bytes.NewReader(buf.Bytes()))
	list := remapList(f.StartRemaps(), [4]int{1, 1, 1, 2})
	want := Remap{On: true, Group: 1, Item: 2}
	for _, c := range []struct {
		group, image int
		remapped     bool
	}{{0, 0, true}, {0, 1, true}, {9000, 0, true}, {9000, 1, true}, {1, 0, false}} {
		got := palettes.Drawn(list, c.group, c.image)
		if c.remapped && got != want {
			t.Errorf("sprite (%d,%d) = %+v, want %+v", c.group, c.image, got, want)
		}
		if !c.remapped && got != (Remap{}) {
			t.Errorf("sprite (%d,%d) of another palette block = %+v, want none", c.group, c.image, got)
		}
	}
}
