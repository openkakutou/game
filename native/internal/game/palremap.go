package game

import (
	"io"
	"io/fs"
	"slices"

	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/sff"
)

// maxRemapTables bounds the tables a sheet keeps, one per different list of
// remaps asked for. A character that remaps to one of 12 palettes at random
// (Saibamen) asks for a few dozen lists at most.
const maxRemapTables = 64

// SheetPalettes is what a fighter's sprite sheet says of its palettes, for the
// remaps the engine keeps as state (evaluator.PalRemaps): the palettes by
// number, their colour counts, the sprite each one draws, and the table of
// palettes a list of remaps gives, resolved once per list. It is Ikemen GO's
// PaletteList and PalFX.remap (image.go:477-610, char.go:9606-9740) in the
// words of docs/palremap.md of the engine.
//
// shortcut: an SFF v1 sheet has the .act palettes (1, n) alone, and a sprite
// with a palette of its own is not remapped; upgrade when a character needs
// the sheet's own palettes remapped.
type SheetPalettes struct {
	// numbers is the (group, item) of each palette, index by palette index.
	numbers [][2]int
	index   map[[2]int]int
	depth   []int
	// dups are the palettes that hold the same data as a palette (SFF v2).
	dups [][]int
	// base is the table before a remap: the palette each one is drawn with in v1.0.0. With an SFF v2 sheet it is
	// each sprite's own (system.go:2524-2530: only a v1 sheet gets the selected one at the start), and drawn is
	// not, so until a RemapPal a sprite of the first palette is remapped back to its own.
	base []int
	// drawn is the palette each one is drawn with when ResolveSprite draws it: the selected one for the sprites of
	// the first palette, as the common state 5900 remaps them (RemapPal to PalNo) in nearly every fighter. The
	// texture is loaded so, and the rare sprite that is not remapped pays for a second one.
	drawn []int
	// spritePalette is the palette of a sprite; a sprite not in it keeps its own.
	spritePalette map[[2]int]int
	tables        []remapTable
	// length is the length of the palette list of Ikemen GO, which is not that of numbers: see the readers.
	length int
}

type remapTable struct {
	remaps evaluator.PalRemaps
	table  []int
}

// SheetPalettes reads the palettes of the sheet r, whose sprites f draws.
func (f *Fighter) SheetPalettes(r io.ReaderAt) *SheetPalettes {
	s := &SheetPalettes{index: map[[2]int]int{}, spritePalette: map[[2]int]int{}}
	table, err := sff.ParseV2(r)
	if err != nil {
		f.readV1Palettes(s, r)
	} else {
		f.readV2Palettes(s, table)
	}
	return s
}

func (s *SheetPalettes) add(group, item, depth int) int {
	n := [2]int{group, item}
	i, found := s.index[n]
	if found {
		return i
	}
	i = len(s.numbers)
	s.numbers = append(s.numbers, n)
	s.depth = append(s.depth, depth)
	s.dups = append(s.dups, nil)
	s.index[n] = i
	return i
}

// readV1Palettes: the palettes are the .act files (1, n), and (1, 1) is the
// sheet's own first palette when there is no first .act.
func (f *Fighter) readV1Palettes(s *SheetPalettes, r io.ReaderAt) {
	s.add(1, 1, 256)
	for n := 2; n <= PaletteMax; n++ {
		if f.Acts[n-1] != nil {
			s.add(1, n, 256)
		}
	}
	s.length = len(s.numbers)
	table, err := sff.ParseV1(r)
	if err == nil {
		for i, e := range table.Sprites {
			if table.RecolouredByPaletteFile(i) {
				s.spritePalette[[2]int{e.Group, e.Image}] = 0
			}
		}
		s.length = embeddedPalettesV1(table) + f.actCount()
	}
	s.base = identity(len(s.numbers))
	s.drawn = identity(len(s.numbers))
	s.drawn[0] = s.index[[2]int{1, f.selectedNumberV1()}]
}

// embeddedPalettesV1 is the number of palettes the sheet holds: one for each sprite that does not share that of
// another, which is NewPal in v1.0.0 (image.go:1081-1089). Sprites with the same owner share one, and the table says
// it without reading a pixel.
func embeddedPalettesV1(table *sff.V1SpriteTable) int {
	owners := map[int]bool{}
	for i := range table.Sprites {
		owner := table.PaletteOwner(i)
		if owner >= 0 {
			owners[owner] = true
		}
	}
	return len(owners)
}

// actCount is the number of .act files the fighter has.
func (f *Fighter) actCount() int {
	count := 0
	for _, act := range f.Acts {
		if act != nil {
			count++
		}
	}
	return count
}

func (f *Fighter) readV2Palettes(s *SheetPalettes, table *sff.V2SpriteTable) {
	// paletteOf is the palette each bank of the sheet is.
	paletteOf := make([]int, len(table.Palettes))
	for i, p := range table.Palettes {
		depth := p.ColorCount
		if p.Group == 1 && p.Number >= 1 && p.Number <= PaletteMax && f.Acts[p.Number-1] != nil {
			depth = 256
		}
		paletteOf[i] = s.add(p.Group, p.Number, depth)
	}
	// Every entry of the header is in the list of v1.0.0, a repeated (group, number) too (image.go:2121), and an .act
	// whose number the sheet has no palette for is a palette of its own, one it has overwritten (char.go:4462-4492).
	s.length = len(table.Palettes)
	for n := 1; n <= PaletteMax; n++ {
		if f.Acts[n-1] == nil {
			continue
		}
		_, inSheet := s.index[[2]int{1, n}]
		if !inSheet {
			s.length++
		}
		s.add(1, n, 256)
	}
	s.drawn = identity(len(s.numbers))
	selected, selectedFound := s.index[[2]int{1, f.selectedNumberV2(table)}]
	for i := range table.Palettes {
		for j := range table.Palettes {
			if i != j && physicalBank(table, i) == physicalBank(table, j) {
				s.dups[paletteOf[i]] = append(s.dups[paletteOf[i]], paletteOf[j])
			}
		}
		if selectedFound && drawsWithFirstPalette(table, i) {
			s.drawn[paletteOf[i]] = selected
		}
	}
	s.base = identity(len(s.numbers))
	for _, sp := range table.Sprites {
		if sp.PaletteIndex >= 0 && sp.PaletteIndex < len(table.Palettes) {
			s.spritePalette[[2]int{sp.Group, sp.Image}] = paletteOf[sp.PaletteIndex]
		}
	}
}

func identity(n int) []int {
	out := make([]int, n)
	for i := range out {
		out[i] = i
	}
	return out
}

// Drawn is the palette the sprite (group, image) is drawn with under remaps:
// the zero Remap when it is the one ResolveSprite draws it with, so a fighter
// that remaps nothing costs nothing.
func (s *SheetPalettes) Drawn(remaps evaluator.PalRemaps, group, image int) Remap {
	p, found := s.spritePalette[[2]int{group, image}]
	if !found {
		return Remap{}
	}
	dest := s.base[p]
	if len(remaps) > 0 {
		dest = s.tableOf(remaps)[p]
	}
	if dest == s.drawn[p] {
		return Remap{}
	}
	n := s.numbers[dest]
	return Remap{On: true, Group: n[0], Item: n[1]}
}

// DrawPal is the number of the palette the sprite is drawn with, as the DrawPal trigger reads it: without a remap the
// sprite's own, whatever palette the fighter wears, and 0, 0 for a sprite whose palette the file does not number
// (drawPal, v1.0.0, char.go:9506-9525).
func (s *SheetPalettes) DrawPal(remaps evaluator.PalRemaps, group, image int) [2]int {
	p, found := s.spritePalette[[2]int{group, image}]
	if !found {
		return [2]int{}
	}
	if len(remaps) > 0 {
		p = s.tableOf(remaps)[p]
	}
	return s.numbers[p]
}

// FirstDrawPal is the palette the file's first one is drawn with, 0, 0 without a remap.
func (s *SheetPalettes) FirstDrawPal(remaps evaluator.PalRemaps) [2]int {
	if len(remaps) == 0 || len(s.numbers) == 0 {
		return [2]int{}
	}
	return s.numbers[s.tableOf(remaps)[0]]
}

// tableOf is the table of the list, played on the sheet once (remapPal and
// forceRemapPal, char.go:9606-9733).
func (s *SheetPalettes) tableOf(remaps evaluator.PalRemaps) []int {
	for _, t := range s.tables {
		if slices.Equal(t.remaps, remaps) {
			return t.table
		}
	}
	table := slices.Clone(s.base)
	for _, r := range remaps {
		table = s.play(table, r)
	}
	if len(s.tables) == maxRemapTables {
		s.tables = s.tables[:0]
	}
	s.tables = append(s.tables, remapTable{remaps: slices.Clone(remaps), table: table})
	return table
}

// play is one remap of the list on table. Both-negative clears, which the
// engine did already (the list is emptied), so every request here has a
// source or dest.
func (s *SheetPalettes) play(table []int, r evaluator.PalRemap) []int {
	if r.Source[0] == -1 {
		return s.force(table, r.Dest)
	}
	si, found := s.index[r.Source]
	if !found {
		return table
	}
	di, found := s.index[r.Dest]
	if !found || s.depth[si] != s.depth[di] {
		return table
	}
	table[si] = di
	for _, duplicate := range s.dups[si] {
		table[duplicate] = di
	}
	return table
}

// force makes every palette of the colour count of dest draw with it, from
// the identity: what was remapped before is forgotten, a dest that is not in
// the sheet leaves the table as it is.
func (s *SheetPalettes) force(table []int, dest [2]int) []int {
	di, found := s.index[dest]
	if !found {
		return table
	}
	forced := identity(len(table))
	for i := range forced {
		if s.depth[i] == s.depth[di] {
			forced[i] = di
		}
	}
	return forced
}

// StartRemaps is the remap Ikemen GO makes of a fighter's first palette to the
// selected one at the start of a match, for an SFF v1 sheet (system.go:2524-2530);
// a v2 sheet has none: its sprites start in their own palette, and the common state 5900 remaps them.
func (f *Fighter) StartRemaps() evaluator.PalRemaps {
	if !f.SheetV1 {
		return nil
	}
	return evaluator.PalRemaps(nil).AfterRemapPal([2]int{1, 1}, [2]int{1, f.selectedNumberV1()})
}

// PalNo is the palette number the fighter wears, which its PalNo trigger and the
// common state 5900's RemapPal read (Ikemen GO gi().palno): the selected one, or
// for an SFF v1 sheet the first .act read when that one was not, and for a v2 the first palette of the sheet (or .act)
// when it has none of that number (char.go:4528-4550). The sheet is read the first time, when a match starts.
func (f *Fighter) PalNo() int {
	if f.Model != nil {
		// A 3D fighter has the palettes its model declares, the ones the palette picker offers (modelPalettes).
		return f.rolledOver(f.Model.HasVariant)
	}
	if f.SheetV1 {
		return f.selectedNumberV1()
	}
	sheet, found := f.Program.Sheet.(*sheetReads)
	if !found {
		return f.selected()
	}
	palettes := sheet.read()
	if len(palettes.index) == 0 {
		return f.selected()
	}
	return f.rolledOver(func(n int) bool {
		_, inSheet := palettes.index[[2]int{1, n}]
		return inSheet && n >= 1 && n <= PaletteMax
	})
}

// selectedNumberV1 is the number of the .act drawn with an SFF v1 sheet.
func (f *Fighter) selectedNumberV1() int {
	n := f.selected()
	if n <= PaletteMax && f.Acts[n-1] != nil {
		return n
	}
	for i, act := range f.Acts {
		if act != nil {
			return i + 1
		}
	}
	return 1
}

// spriteFileIsV1 tells if the sprite file name of fsys is an SFF v1: the first
// byte of its version, at offset 15, is 1.
func spriteFileIsV1(fsys fs.FS, name string) bool {
	file, err := fsys.Open(name)
	if err != nil {
		return false
	}
	defer file.Close()
	var header [16]byte
	if _, err := io.ReadFull(file, header[:]); err != nil {
		return false
	}
	return header[15] == 1
}
