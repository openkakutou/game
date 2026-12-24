// Package pixfont is the built-in 5x7 bitmap font both builds draw a text with
// when a lifebar has no font of its own, and the round's banner with: a table
// the native painter fills rectangles from and the web hands to its canvas.
package pixfont

import (
	"strings"
	"unicode"

	"github.com/openkakutou/lifebar/view"
)

// glyphs is a 5x7 bitmap font; each glyph is 7 rows of 5 columns, '#' lit.
// Lowercase text is drawn with the uppercase glyphs.
var glyphs = map[rune]string{
	'A':  ".###. #...# #...# ##### #...# #...# #...#",
	'B':  "####. #...# #...# ####. #...# #...# ####.",
	'C':  ".#### #.... #.... #.... #.... #.... .####",
	'D':  "####. #...# #...# #...# #...# #...# ####.",
	'E':  "##### #.... #.... ####. #.... #.... #####",
	'F':  "##### #.... #.... ####. #.... #.... #....",
	'G':  ".#### #.... #.... #..## #...# #...# .###.",
	'H':  "#...# #...# #...# ##### #...# #...# #...#",
	'I':  "##### ..#.. ..#.. ..#.. ..#.. ..#.. #####",
	'J':  "..### ...#. ...#. ...#. ...#. #..#. .##..",
	'K':  "#...# #..#. #.#.. ##... #.#.. #..#. #...#",
	'L':  "#.... #.... #.... #.... #.... #.... #####",
	'M':  "#...# ##.## #.#.# #.#.# #...# #...# #...#",
	'N':  "#...# ##..# #.#.# #..## #...# #...# #...#",
	'O':  ".###. #...# #...# #...# #...# #...# .###.",
	'P':  "####. #...# #...# ####. #.... #.... #....",
	'Q':  ".###. #...# #...# #...# #.#.# #..#. .##.#",
	'R':  "####. #...# #...# ####. #.#.. #..#. #...#",
	'S':  ".#### #.... #.... .###. ....# ....# ####.",
	'T':  "##### ..#.. ..#.. ..#.. ..#.. ..#.. ..#..",
	'U':  "#...# #...# #...# #...# #...# #...# .###.",
	'V':  "#...# #...# #...# #...# #...# .#.#. ..#..",
	'W':  "#...# #...# #...# #.#.# #.#.# ##.## #...#",
	'X':  "#...# #...# .#.#. ..#.. .#.#. #...# #...#",
	'Y':  "#...# #...# .#.#. ..#.. ..#.. ..#.. ..#..",
	'Z':  "##### ....# ...#. ..#.. .#... #.... #####",
	'0':  ".###. #...# #..## #.#.# ##..# #...# .###.",
	'1':  "..#.. .##.. ..#.. ..#.. ..#.. ..#.. .###.",
	'2':  ".###. #...# ....# ...#. ..#.. .#... #####",
	'3':  "####. ....# ....# .###. ....# ....# ####.",
	'4':  "...#. ..##. .#.#. #..#. ##### ...#. ...#.",
	'5':  "##### #.... ####. ....# ....# #...# .###.",
	'6':  ".###. #.... #.... ####. #...# #...# .###.",
	'7':  "##### ....# ...#. ..#.. .#... .#... .#...",
	'8':  ".###. #...# #...# .###. #...# #...# .###.",
	'9':  ".###. #...# #...# .#### ....# ....# .###.",
	'.':  "..... ..... ..... ..... ..... .##.. .##..",
	',':  "..... ..... ..... ..... .##.. ..#.. .#...",
	':':  "..... .##.. .##.. ..... .##.. .##.. .....",
	'-':  "..... ..... ..... ##### ..... ..... .....",
	'_':  "..... ..... ..... ..... ..... ..... #####",
	'!':  "..#.. ..#.. ..#.. ..#.. ..#.. ..... ..#..",
	'?':  ".###. #...# ....# ...#. ..#.. ..... ..#..",
	'/':  "....# ....# ...#. ..#.. .#... #.... #....",
	'\'': "..#.. ..#.. .#... ..... ..... ..... .....",
	'"':  ".#.#. .#.#. ..... ..... ..... ..... .....",
	'+':  "..... ..#.. ..#.. ##### ..#.. ..#.. .....",
	'<':  "...#. ..#.. .#... #.... .#... ..#.. ...#.",
	'>':  ".#... ..#.. ...#. ....# ...#. ..#.. .#...",
	'(':  "...#. ..#.. .#... .#... .#... ..#.. ...#.",
	')':  ".#... ..#.. ...#. ...#. ...#. ..#.. .#...",
	'=':  "..... ..... ##### ..... ##### ..... .....",
	'%':  "##..# ##..# ...#. ..#.. .#... #..## #..##",
}

// glyphRows holds each glyph decoded to a 7-row bitmask (bit 4 = leftmost column).
var rows = func() map[rune][7]uint8 {
	out := make(map[rune][7]uint8, len(glyphs))
	for r, s := range glyphs {
		var rows [7]uint8
		for i, row := range strings.Fields(s) {
			for c, ch := range row {
				if ch == '#' {
					rows[i] |= 1 << (4 - c)
				}
			}
		}
		out[r] = rows
	}
	return out
}()

// Rows is the glyph of r (lowercase takes the uppercase glyph): 7 rows, bit 4
// of each the leftmost of 5 columns. False for a character the font has not.
func Rows(r rune) ([7]uint8, bool) {
	glyph, ok := rows[unicode.ToUpper(r)]
	return glyph, ok
}

// Table is every glyph, by character, as 7 row bitmasks, for a host that draws
// it itself.
func Table() map[rune][7]uint8 { return rows }

// GlyphWidth is the advance in font pixels of one character (5 columns + 1 spacing).
const GlyphWidth = view.BuiltInGlyphWidth

// TextWidth returns the width in font pixels of s at scale 1.
func TextWidth(s string) int { return len([]rune(s)) * GlyphWidth }
