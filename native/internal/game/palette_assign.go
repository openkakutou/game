package game

import (
	"bytes"
	"io/fs"

	"github.com/openkakutou/sff"
)

// AvailablePalettes are the numbers of the palettes the fighter can wear,
// rising: each of 1 to PaletteMax with an .act the .def names or, in an SFF
// v2 sheet, a palette (1, n) (Select.preloadChar, system.go:5188-5214); an SFF
// v1 sheet has the .def's .act ones, else palette 1. An unreadable sheet, or
// none (a nil fsys), leaves the .act ones.
func (f *Fighter) AvailablePalettes(fsys fs.FS) []int {
	var table *sff.V2SpriteTable
	if fsys != nil {
		if data, err := fs.ReadFile(fsys, f.SffPath); err == nil {
			table, _ = sff.ParseV2(bytes.NewReader(data))
		}
	}
	var out []int
	for n := 1; n <= PaletteMax; n++ {
		if f.Acts[n-1] != nil || (table != nil && sheetPaletteIndex(table, 1, n) >= 0) {
			out = append(out, n)
		}
	}
	if len(out) == 0 {
		return []int{1}
	}
	return out
}

// defaultPalettes are the palettes a character's [Info] pal.defaults offers: the
// positive ones within the count of palettes it has, in the order written;
// palette 1 when none is left (getCharInfo, script.go:3475-3486).
func defaultPalettes(written []int, count int) []int {
	var out []int
	for _, n := range written {
		if n > 0 && n <= count {
			out = append(out, n)
		}
	}
	if len(out) == 0 {
		return []int{1}
	}
	return out
}

// pickPalette is the palette of a fighter nobody chose one for (start.
// f_selectPal, start.lua:631-651): the first of defaults that no other
// fighter of the character wears (worn); else a random one of available
// still free, drawn by rnd(n) in [0, n); else, when all are worn, a random
// one of available.
func pickPalette(defaults, available []int, worn map[int]bool, rnd func(n int) int) int {
	for _, n := range defaults {
		if !worn[n] {
			return n
		}
	}
	var free []int
	for _, n := range available {
		if !worn[n] {
			free = append(free, n)
		}
	}
	if len(free) > 0 {
		return free[rnd(len(free))]
	}
	return available[rnd(len(available))]
}

// commandLinePalettes are the palettes of quick versus players 1 and 2 for
// the names as typed (main.f_commandLine, main.lua:1056-1066): -pN.color
// when given (colors, 0 when not), else 1, or, when an earlier player has
// the same name, the first of 1 to 12 that player does not wear. Ikemen GO
// reads the players in the order of a Go map, so it gives either player the
// second palette; here player 1 is first (decision 056).
func commandLinePalettes(decls [2]string, colors [2]int) [2]int {
	worn := map[string]map[int]bool{}
	var out [2]int
	for i, decl := range decls {
		pal := 1
		switch {
		case colors[i] > 0:
			pal = colors[i]
		case worn[decl] != nil:
			pal = firstFreePalette(worn[decl])
		}
		if worn[decl] == nil {
			worn[decl] = map[int]bool{}
		}
		worn[decl][pal] = true
		out[i] = pal
	}
	return out
}

// firstFreePalette is the first of 1 to 12 not in worn, 1 when all are.
func firstFreePalette(worn map[int]bool) int {
	for n := 1; n <= PaletteMax; n++ {
		if !worn[n] {
			return n
		}
	}
	return 1
}

// paletteTable keeps which palettes the fighters of a match start wear, by
// character .def, as start.f_setAssignedPal does (start.lua:526).
type paletteTable struct {
	fsys fs.FS
	rnd  func(n int) int
	worn map[string]map[int]bool
}

func newPaletteTable(fsys fs.FS, rnd func(n int) int) *paletteTable {
	if rnd == nil {
		rnd = func(int) int { return 0 }
	}
	return &paletteTable{fsys: fsys, rnd: rnd, worn: map[string]map[int]bool{}}
}

// wear records that a fighter of def wears palette n.
func (t *paletteTable) wear(def string, n int) {
	if t.worn[def] == nil {
		t.worn[def] = map[int]bool{}
	}
	t.worn[def][n] = true
}

// pick is the palette of fighter, a character of def nobody chose one for.
func (t *paletteTable) pick(def string, fighter *Fighter) int {
	available := fighter.AvailablePalettes(t.fsys)
	n := pickPalette(defaultPalettes(fighter.PalDefaults, len(available)), available, t.worn[def], t.rnd)
	t.wear(def, n)
	return n
}
