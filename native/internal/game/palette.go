package game

import (
	"io"
	"io/fs"

	"github.com/openkakutou/sff"
	"image/color"
)

// PaletteMax is how many palettes a character has at most: pal1 to pal12
// (Ikemen GO's PaletteMax, 12 by default).
const PaletteMax = 12

// readActPalettes reads the .act palettes the .def names. An unreadable one
// stays nil, as Ikemen GO skips it (char.go:4744-4760).
//
// shortcut: palettes is the .def's list in palette number order without the
// numbers, so a gap (pal1 and pal3 only) shifts the numbers; upgrade when
// character exposes them.
func readActPalettes(fsys fs.FS, dir string, palettes []string) [PaletteMax]*sff.Palette {
	var acts [PaletteMax]*sff.Palette
	for i, name := range palettes {
		if i >= PaletteMax {
			break
		}
		raw, err := fs.ReadFile(fsys, joinResolved(fsys, []string{dir}, name))
		if err != nil {
			continue
		}
		pal, err := sff.DecodeExternalPalette(raw)
		if err != nil {
			continue
		}
		acts[i] = &pal
	}
	return acts
}

// ResolveSprite is the sprite (group, image) of the fighter's sheet r with the
// selected palette, as Ikemen GO draws it (loadPalettes, char.go:4744-4914,
// commit 54d4148a). It is the one place the palette rule lives.
//
// SFF v1: the selected .act replaces the first palette, see
// sff.ResolveCharacterSpritePixels.
//
// SFF v2: a .act pal(n) replaces the sheet's palette (1, n) (char.go:4827-4855),
// then a sprite drawn with the palette (1, 1) takes the selected one (1, palno)
// instead (RemapPal, char.go:4913); any other sprite keeps its palette.
func (f *Fighter) ResolveSprite(r io.ReaderAt, group, image int) ([]color.RGBA, int, int, error) {
	table, err := sff.ParseV2(r)
	if err != nil {
		return sff.ResolveCharacterSpritePixels(r, group, image, f.selectedActV1())
	}
	i, ok := table.Index(group, image)
	if !ok {
		return sff.ResolveSpritePixels(r, group, image, nil)
	}
	bank := table.Palettes
	index := table.Sprites[i].PaletteIndex
	if index < 0 || index >= len(bank) {
		return sff.ResolveSpritePixels(r, group, image, nil)
	}
	g, n := bank[index].Group, bank[index].Number
	if drawsWithFirstPalette(table, index) {
		g, n = 1, f.selectedNumberV2(table)
	}
	return sff.ResolveSpritePixels(r, group, image, f.paletteOverride(table, r, g, n))
}

// drawsWithFirstPalette tells if palette bank index is the sheet's (1, 1) or
// shares its colours (a linked bank), as Ikemen GO remaps duplicates too
// (image.go:2280-2283, char.go:9675-9680).
func drawsWithFirstPalette(table *sff.V2SpriteTable, index int) bool {
	first := sheetPaletteIndex(table, 1, 1)
	if first < 0 {
		return false
	}
	return physicalBank(table, index) == physicalBank(table, first)
}

// physicalBank follows the links of palette bank index to the bank that holds
// the colours. A link out of range or cycling ends the chain where it is.
func physicalBank(table *sff.V2SpriteTable, index int) int {
	for steps := 0; steps < len(table.Palettes); steps++ {
		e := table.Palettes[index]
		if e.Length > 0 || e.LinkedIndex < 0 || e.LinkedIndex >= len(table.Palettes) {
			return index
		}
		index = e.LinkedIndex
	}
	return index
}

// selected is the palette number asked for.
func (f *Fighter) selected() int {
	if f.PaletteNo < 1 {
		return 1
	}
	return f.PaletteNo
}

// selectedActV1 is the .act of the selected palette, rolling over to the first
// one read when it was not (char.go:4888-4908); nil without any.
func (f *Fighter) selectedActV1() *sff.Palette {
	n := f.selected()
	if n <= PaletteMax && f.Acts[n-1] != nil {
		return f.Acts[n-1]
	}
	for _, act := range f.Acts {
		if act != nil {
			return act
		}
	}
	return nil
}

// selectedNumberV2 is the selected palette number (1, n) once it rolled over
// to the first existing palette when it does not exist (char.go:4888-4908).
func (f *Fighter) selectedNumberV2(table *sff.V2SpriteTable) int {
	return f.rolledOver(func(n int) bool { return f.paletteExists(table, n) })
}

// rolledOver is the selected palette number, or the first of 1 to PaletteMax that exists when it does not (char.go:4528-4550);
// 1 when none does. Drawing and PalNo both ask it, so they cannot differ.
func (f *Fighter) rolledOver(exists func(n int) bool) int {
	n := f.selected()
	if exists(n) {
		return n
	}
	for n := 1; n <= PaletteMax; n++ {
		if exists(n) {
			return n
		}
	}
	return 1
}

// paletteExists tells if palette (1, n) has a .act or is in the sheet.
func (f *Fighter) paletteExists(table *sff.V2SpriteTable, n int) bool {
	if n < 1 || n > PaletteMax {
		return false
	}
	return f.Acts[n-1] != nil || sheetPaletteIndex(table, 1, n) >= 0
}

// paletteOverride is the palette to draw a sprite with instead of its own
// bank: the .act of (1, n) when there is one, else the sheet's (g, n) bank,
// nil when that is the sprite's own.
func (f *Fighter) paletteOverride(table *sff.V2SpriteTable, r io.ReaderAt, g, n int) *sff.Palette {
	if g == 1 && n >= 1 && n <= PaletteMax && f.Acts[n-1] != nil {
		return f.Acts[n-1]
	}
	index := sheetPaletteIndex(table, g, n)
	if index < 0 {
		return nil
	}
	pal, err := sff.ResolveV2Palette(table, r, index, nil)
	if err != nil {
		return nil
	}
	return &pal
}

// sheetPaletteIndex is the index of the sheet's palette bank (g, n), -1 when
// it has none.
func sheetPaletteIndex(table *sff.V2SpriteTable, g, n int) int {
	for i, p := range table.Palettes {
		if p.Group == g && p.Number == n {
			return i
		}
	}
	return -1
}

// ResolveSpriteRemapped is ResolveSprite for a sprite drawn with the palette
// dst names, the sheet's palette (group, item), instead of its own: what RemapPal
// does to an explod or a helper with ownpal (forceRemapPal, char.go:9698-9740).
// A palette the sheet does not have, or one with another colour count than the
// sprite's own, leaves the sprite as ResolveSprite draws it.
// The palette a sprite is remapped to comes from SheetPalettes.Drawn.
func (f *Fighter) ResolveSpriteRemapped(r io.ReaderAt, group, image int, dst Remap) ([]color.RGBA, int, int, error) {
	table, err := sff.ParseV2(r)
	if err != nil {
		return f.resolveV1Remapped(r, group, image, dst)
	}
	i, ok := table.Index(group, image)
	if !ok {
		return f.ResolveSprite(r, group, image)
	}
	index := table.Sprites[i].PaletteIndex
	if index < 0 || index >= len(table.Palettes) {
		return f.ResolveSprite(r, group, image)
	}
	pal := f.paletteOverride(table, r, dst.Group, dst.Item)
	if pal == nil || f.paletteDepth(table, dst) != table.Palettes[index].ColorCount {
		return f.ResolveSprite(r, group, image)
	}
	return sff.ResolveSpritePixels(r, group, image, pal)
}

// paletteDepth is the colour count of the palette dst of the v2 sheet: 256 for
// an .act.
func (f *Fighter) paletteDepth(table *sff.V2SpriteTable, dst Remap) int {
	if dst.Group == 1 && dst.Item >= 1 && dst.Item <= PaletteMax && f.Acts[dst.Item-1] != nil {
		return 256
	}
	return table.Palettes[sheetPaletteIndex(table, dst.Group, dst.Item)].ColorCount
}

// resolveV1Remapped is ResolveSpriteRemapped for an SFF v1 sheet, which has the
// .act palettes (1, n) and, without a first .act, the sheet's own palette as
// (1, 1).
func (f *Fighter) resolveV1Remapped(r io.ReaderAt, group, image int, dst Remap) ([]color.RGBA, int, int, error) {
	if dst.Group != 1 || dst.Item < 1 || dst.Item > PaletteMax {
		return f.ResolveSprite(r, group, image)
	}
	act := f.Acts[dst.Item-1]
	if act == nil && dst.Item != 1 {
		return f.ResolveSprite(r, group, image)
	}
	return sff.ResolveCharacterSpritePixels(r, group, image, act)
}
