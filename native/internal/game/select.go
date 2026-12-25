package game

import (
	"bytes"
	"errors"
	"image/color"
	"io/fs"
	"slices"
	"sort"
	"strings"

	"github.com/openkakutou/character"
	chardef "github.com/openkakutou/character/def"
	"github.com/openkakutou/engine/v2/match"
	"github.com/openkakutou/sff"
)

// selectName is the name the select screens show: displayname when the .def
// sets one, else its name, else fallback (the folder or file name). MUGEN's
// .def has displayname for the select screens and name for the character's
// identity; real characters such as Kung Fu Man set both
// (testdata/reference/chars/kfm), and roadmap decision 034 takes the screens'
// name from [Info] name/displayname. The folder fallback is OpenKakutou's, for
// a .def that names nothing.
func selectName(info chardef.CharacterInfo, fallback string) string {
	if info.DisplayName != "" {
		return info.DisplayName
	}
	if info.Name != "" {
		return info.Name
	}
	return fallback
}

// lifebarName is the name the fight's lifebar shows, as Ikemen GO's
// loadDef reads it (char.go:4247-4255): lifebarname, else displayname, else
// name; empty when the .def names nothing.
func lifebarName(c *character.Character) string {
	if c.LifebarName != "" {
		return c.LifebarName
	}
	return displayName(c)
}

// displayName is a character's displayname, else its name (loadDef,
// char.go:4247-4251).
func displayName(c *character.Character) string {
	if c.DisplayName != "" {
		return c.DisplayName
	}
	return c.Name
}

// buttonPalettes is a .def's [Palette Keymap] by button number minus one (a, b,
// c, x, y, z, then start with them): 0 where it writes none, and palette 1 for a
// number that is no palette (char.go:4302-4306 @ 54d4148a).
func buttonPalettes(keymap map[string]int) [PaletteMax]int {
	var palettes [PaletteMax]int
	for i, key := range chardef.PaletteKeys {
		pal, written := keymap[key]
		if !written {
			continue
		}
		if pal < 1 || pal > PaletteMax {
			pal = 1
		}
		palettes[i] = pal
	}
	return palettes
}

// SortEntries orders a roster by the screenpack's sort rule: by "folder"
// (the entry's folder or file name), "displayName" or "author", ignoring
// case, ties by exact name so the order is the same on every file system.
func SortEntries(es []Entry, by string, descending bool) {
	key := func(e Entry) string {
		switch by {
		case "displayName":
			return strings.ToLower(e.Display)
		case "author":
			return strings.ToLower(e.Author)
		}
		return strings.ToLower(e.Name)
	}
	sort.SliceStable(es, func(i, j int) bool {
		a, b := key(es[i]), key(es[j])
		if a == b {
			a, b = es[i].Name, es[j].Name
		}
		if descending {
			return a > b
		}
		return a < b
	})
}

// gridMove is the cell reached from cursor by an arrow in a grid of n cells,
// columns to a row (0 or more than n: one row). Left and right stay in the
// cursor's row and wrap inside it; up and down stay in its column and wrap
// over the rows that have a cell in that column (the last row may be short).
func gridMove(cursor int, nav Nav, columns, n int) int {
	if n == 0 {
		return cursor
	}
	if columns <= 0 || columns > n {
		columns = n
	}
	row, col := cursor/columns, cursor%columns
	switch nav {
	case NavLeft, NavRight:
		start := row * columns
		length := min(columns, n-start)
		step := 1
		if nav == NavLeft {
			step = -1
		}
		return start + wrap(col, step, length)
	case NavUp, NavDown:
		rows := (n + columns - 1) / columns
		step := 1
		if nav == NavUp {
			step = -1
		}
		for range rows {
			row = wrap(row, step, rows)
			if row*columns+col < n {
				return row*columns + col
			}
		}
	}
	return cursor
}

// The portraits of a character are sprites of its own sprite file, in the
// MUGEN / Ikemen GO convention: group 9000, image 0 is the small one (the
// select grid) and image 1 the large one. Kung Fu Man's own sprite file,
// testdata/reference/chars/kfm/kfm.sff, holds both (25x25 and 120x140).
const (
	portraitGroup      = 9000
	portraitImageSmall = 0
	portraitImageLarge = 1
)

// LoadPortrait decodes a character's small or large portrait from its sprite
// file (a name in fsys), as the match renders the character's sprites: the
// sprite's own palette. It is an error, never a panic, when the character has
// no sprite file or no such portrait.
func LoadPortrait(fsys fs.FS, spriteFile string, large bool) (px []color.RGBA, w, h int, err error) {
	if spriteFile == "" {
		return nil, 0, 0, errors.New("the character has no sprite file")
	}
	data, err := fs.ReadFile(fsys, spriteFile)
	if err != nil {
		return nil, 0, 0, err
	}
	image := portraitImageSmall
	if large {
		image = portraitImageLarge
	}
	return sff.ResolveSpritePixels(bytes.NewReader(data), portraitGroup, image, nil)
}

// SideCursor is one side's cursor on the character select.
type SideCursor struct {
	// Shown is false for a side that does not pick, or has yet to.
	Shown  bool
	Cursor int
	// Team is how many members of a team larger than one the side shows,
	// whose roster indexes are the first Team of Members, leader first: those
	// picked, then the hovered cell's character while the side picks. 0 for a
	// side of one member.
	Team    int
	Members [match.MaxTeamSize]int
}

// SelectCursors are the sides' cursors: the side picking is on the cursor
// (none while its team menu is open), a side that already picked stays on
// its pick, a side still to pick (or not listed by the step) has none.
func (f *Flow) SelectCursors() [2]SideCursor {
	var out [2]SideCursor
	for pos, name := range f.Mode.Flow[f.Step].Sides {
		side := sideIndex(name)
		switch {
		case pos < f.pickPos:
			out[side] = SideCursor{Shown: true, Cursor: viewPos(f.charView, f.Picks[side])}
			f.fillTeam(&out[side], side, f.Teams[side].Size)
		case pos == f.pickPos && !f.teamMenu:
			out[side] = SideCursor{Shown: true, Cursor: f.Cursor}
			f.fillTeam(&out[side], side, f.member)
			f.hoverMember(&out[side])
		}
	}
	return out
}

// fillTeam sets the members of a side's team picked so far, when the team has
// more than one.
func (f *Flow) fillTeam(c *SideCursor, side, picked int) {
	if f.Teams[side].Size < 2 {
		return
	}
	c.Team = picked
	for i := range picked {
		c.Members[i] = f.Member(side, i)
	}
}

// hoverMember adds the character under the cursor as the next member of a
// team being picked; the random cell shows none.
func (f *Flow) hoverMember(c *SideCursor) {
	if f.Teams[f.Picking].Size < 2 || f.Cursor >= len(f.charView) {
		return
	}
	c.Members[c.Team] = f.charView[f.Cursor]
	c.Team++
}

// SortRosters orders the character and stage lists by a screenpack's sort
// rules (see SortEntries) and moves the picks and the stage choice to the
// entries they named, so a pack applied from the pause menu leaves a match's
// fighters, and an arcade ladder's opponents, as they were.
func (f *Flow) SortRosters(charBy string, charDescending bool, stageBy string, stageDescending bool) {
	chars, stages := slices.Clone(f.Chars), slices.Clone(f.Stages)
	SortEntries(f.Chars, charBy, charDescending)
	SortEntries(f.Stages, stageBy, stageDescending)
	for i, pick := range f.Picks {
		f.Picks[i] = movedIndex(chars, f.Chars, pick)
		for m, mate := range f.mates[i] {
			f.mates[i][m] = movedIndex(chars, f.Chars, mate)
		}
	}
	for i, opponent := range f.ladder {
		f.ladder[i] = movedIndex(chars, f.Chars, opponent)
	}
	for i, bonus := range f.bonusMenu {
		f.bonusMenu[i] = movedIndex(chars, f.Chars, bonus)
	}
	f.StageNo = movedIndex(stages, f.Stages, f.StageNo)
	f.applyRoster()
}

// movedIndex is where the entry at index i of before sits in after, the same
// entries in another order; i itself when it points at no entry.
func movedIndex(before, after []Entry, i int) int {
	if i < 0 || i >= len(before) {
		return i
	}
	at := slices.Index(after, before[i])
	if at >= 0 {
		return at
	}
	return i
}
