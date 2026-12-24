package game

import (
	"bytes"
	"io/fs"
	"slices"

	"github.com/openkakutou/sff"
)

// AvailablePalettes are the numbers of the palettes the fighter can wear,
// rising: each of 1 to PaletteMax with an .act the .def names or, in an SFF
// v2 sheet, a palette (1, n) (Select.preloadChar, system.go:5188-5214); an SFF
// v1 sheet has the .def's .act ones, else palette 1. An unreadable sheet, or
// none (a nil fsys), leaves the .act ones.
//
// A character of a 3D model has one for each material variant "palN" its model
// has (OpenKakutou's extension, no sprite sheet to read).
func (f *Fighter) AvailablePalettes(fsys fs.FS) []int {
	if f.Model != nil {
		return f.modelPalettes()
	}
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

// modelPalettes are the palette slots, rising, the model has a material
// variant for; the first when it has none.
func (f *Fighter) modelPalettes() []int {
	var out []int
	for n := 1; n <= PaletteMax; n++ {
		if f.Model.HasVariant(n) {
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

// pickPaletteByButton is the palette of a fighter whose player pressed button
// (1 to 12: a, b, c, x, y, z, then start with them) to confirm the character
// on the select screen, with the screenpack's paletteselect 0 (the default of
// Ikemen GO's base screenpack, the rule this game's select screen follows):
// the palette the character's keymap gives the button, the next of its cycle
// when another fighter of the character wears it (start.f_selectPal,
// start.lua:542-624), then the next free one it has (resolvePalConflict,
// start.lua:3624-3653). worn is what the fighters already picked wear.
func pickPaletteByButton(button int, keymap [PaletteMax]int, defaults, available []int, worn map[int]bool) int {
	pal := keymapped(button, keymap)
	if worn[pal] {
		pal = nextOfCycle(pal, defaults, available, worn)
	}
	return resolveWorn(pal, available, worn)
}

// keymapped is the palette the keymap gives a button, the button's own number
// when the .def writes none (start.f_keyPalMap, start.lua:537).
func keymapped(button int, keymap [PaletteMax]int) int {
	if button < 1 || button > PaletteMax || keymap[button-1] == 0 {
		return button
	}
	return keymap[button-1]
}

// nextOfCycle is the first palette after pal in the cycle that the character
// has and nobody wears, pal when there is none (start.lua:565-614). The cycle
// is 1 to 6 with the defaults above 6 added, in number order; 1 to 12 when pal
// is above 6 and the defaults add nothing.
func nextOfCycle(pal int, defaults, available []int, worn map[int]bool) int {
	cycle := []int{1, 2, 3, 4, 5, 6}
	custom := false
	for _, n := range defaults {
		if n > 6 && !slices.Contains(cycle, n) {
			cycle = append(cycle, n)
			custom = true
		}
	}
	if custom {
		slices.Sort(cycle)
	}
	if pal > 6 && !custom {
		cycle = []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12}
	}
	start := max(slices.Index(cycle, pal), 0)
	for i := 1; i <= len(cycle); i++ {
		next := cycle[(start+i)%len(cycle)]
		if slices.Contains(available, next) && !worn[next] {
			return next
		}
	}
	return pal
}

// resolveWorn is the palette the character has that is nearest pal and that
// nobody wears: pal itself made one the character has, else the next free of
// pal+1 to PaletteMax, else the first free of 1 to pal-1, else pal.
func resolveWorn(pal int, available []int, worn map[int]bool) int {
	pal = validPalette(pal, available)
	if !worn[pal] {
		return pal
	}
	for n := pal + 1; n <= PaletteMax; n++ {
		if candidate := validPalette(n, available); !worn[candidate] {
			return candidate
		}
	}
	for n := 1; n < pal; n++ {
		if candidate := validPalette(n, available); !worn[candidate] {
			return candidate
		}
	}
	return pal
}

// validPalette is n when the character has it, else the next one it has, else
// its first (Select.ValidatePalette, system.go:5322-5342).
func validPalette(n int, available []int) int {
	for _, have := range available {
		if have == n {
			return n
		}
	}
	for _, have := range available {
		if have > n {
			return have
		}
	}
	return available[0]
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

// pickByButton is the palette of fighter, a character of def whose player
// confirmed it with button (1 to 12), and records it as worn.
func (t *paletteTable) pickByButton(def string, fighter *Fighter, button int) int {
	available := fighter.AvailablePalettes(t.fsys)
	defaults := defaultPalettes(fighter.PalDefaults, len(available))
	n := pickPaletteByButton(button, fighter.PalKeymap, defaults, available, t.worn[def])
	t.wear(def, n)
	return n
}

// pick is the palette of fighter, a character of def nobody chose one for.
func (t *paletteTable) pick(def string, fighter *Fighter) int {
	available := fighter.AvailablePalettes(t.fsys)
	n := pickPalette(defaultPalettes(fighter.PalDefaults, len(available)), available, t.worn[def], t.rnd)
	t.wear(def, n)
	return n
}
