package bmfont

import (
	"errors"
	"fmt"
	"io/fs"
	"math"

	"github.com/openkakutou/fnt"
	"github.com/openkakutou/fnt/ttf"
)

// ErrTrueType is what Load answers for a v2 .def of a TrueType font, which
// LoadTrueType reads.
var ErrTrueType = errors.New("bmfont: TrueType font")

// Ikemen GO draws a TrueType font at the pixel size the text has on screen,
// and keeps at most ttfMaxRasterSizes sizes besides the .def's own, then
// reuses the closest (font.go:48-49 and 76-87 @ 54d4148a). Its glyph atlas
// pages hold ttfAtlasSize pixels a side by default
// (defaultConfig.ini:271), and a size is at most half a page.
const (
	ttfMaxRasterSizes = 8
	ttfAtlasSize      = 512
)

// TrueType is a TrueType font as Ikemen GO draws it (font.go and
// font_gl33.go @ 54d4148a): glyphs rasterized by golang/freetype at 72 DPI
// with full hinting, a rune at a time, once for each pixel size.
type TrueType struct {
	// Height is the font's size in pixels: the "fontN.height" asked, else the
	// .def's Size height. Spacing is the .def's, of which Ikemen GO's text
	// uses the height only.
	Height  int
	Spacing [2]int
	// Offset is the .def's Offset.
	Offset [2]int

	font *ttf.Font
	// sizes are the pixel sizes glyphs were asked at.
	sizes map[int]bool
}

// TrueGlyph is a rasterized glyph.
type TrueGlyph = ttf.Glyph

// TruePlaced is one glyph to draw: the box of its image in the units of the
// layout's x and y.
type TruePlaced struct {
	Glyph      *TrueGlyph
	Rune       rune
	X, Y, W, H float64
}

// LoadTrueType reads the TrueType .def name in fsys and the .ttf it names
// where find says (LoadFntTtf, util_desktop.go:34-63 @ 54d4148a), beside the
// .def when find is nil. height is the font's pixel size, -1 for the .def's
// Size height.
func LoadTrueType(fsys fs.FS, name string, height int, find Finder) (*TrueType, error) {
	def, err := fs.ReadFile(fsys, name)
	if err != nil {
		return nil, err
	}
	head, err := fnt.ParseV2(def, nil)
	if err != nil {
		return nil, err
	}
	if head.Type != "truetype" {
		return nil, fmt.Errorf("bmfont: %s is not a TrueType font", name)
	}
	if head.File == "" {
		return nil, fmt.Errorf("bmfont: %s names no TrueType file", name)
	}
	if find == nil {
		find = beside(name)
	}
	found := find(head.File)
	if found == "" {
		return nil, fmt.Errorf("bmfont: %s: %s not found", name, head.File)
	}
	data, err := fs.ReadFile(fsys, found)
	if err != nil {
		return nil, fmt.Errorf("bmfont: file of %s: %w", name, err)
	}
	parsed, err := ttf.Parse(data)
	if err != nil {
		return nil, fmt.Errorf("bmfont: %s: %w", head.File, err)
	}
	if height == -1 {
		height = head.Size.Y
	}
	if height <= 0 {
		return nil, fmt.Errorf("bmfont: %s has no height", name)
	}
	return &TrueType{
		Height: height, Spacing: pt(head.Spacing), Offset: pt(head.Offset),
		font: parsed, sizes: map[int]bool{height: true},
	}, nil
}

// RasterSize is the pixel size the glyphs of text drawn at the scale yscl have
// when a game pixel measures heightScale screen pixels (ttfRasterSize and
// ttfPickRasterSize, font.go:50-87): the height times the scale, held from 1 to
// the larger of half an atlas page and the height. Past the sizes the font may
// keep, the closest kept one stands in, the larger on a tie.
func (t *TrueType) RasterSize(yscl, heightScale float64) int {
	size := t.wantedSize(yscl, heightScale)
	if t.sizes[size] || len(t.sizes) <= ttfMaxRasterSizes {
		return size
	}
	best := -1
	for kept := range t.sizes {
		if kept == t.Height {
			continue
		}
		gap, bestGap := abs(kept-size), abs(best-size)
		if best < 0 || gap < bestGap || (gap == bestGap && kept > best) {
			best = kept
		}
	}
	return best
}

func (t *TrueType) wantedSize(yscl, heightScale float64) int {
	px := float64(t.Height) * math.Abs(yscl) * heightScale
	if px <= 0 || math.IsNaN(px) || math.IsInf(px, 0) {
		return t.Height
	}
	limit := max(ttfAtlasSize/2, t.Height)
	return min(max(int(math.Round(px)), 1), limit)
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

// Glyph is the glyph of r at the pixel size size, rasterized the first time it
// is asked for and kept; nil for a size no text has.
func (t *TrueType) Glyph(size int, r rune) *TrueGlyph {
	if !t.hasSize(size) {
		return nil
	}
	t.sizes[size] = true
	return t.font.Glyph(size, r)
}

// hasSize reports whether size is one a text can have.
func (t *TrueType) hasSize(size int) bool {
	return size >= 1 && size <= max(ttfAtlasSize/2, t.Height)
}

// Width is the width of text at the glyph size size, in the units of the font's
// height, with spacing added between glyphs (Font_GL33.Width and widthRunes,
// font_gl33.go:350-391 and 422-430).
func (t *TrueType) Width(text string, size int, spacing float64) float64 {
	if !t.hasSize(size) {
		return 0
	}
	k := float64(t.Height) / float64(size)
	width, n := 0.0, 0
	for _, r := range text {
		width += float64(t.Glyph(size, r).Advance>>6) * k
		n++
	}
	if n > 1 {
		width += spacing * float64(n-1)
	}
	return width
}

// Layout appends to dst the glyphs of the line text with its baseline
// starting at x, y, at the scales xscl and yscl, as Font_GL33.Printf places
// them (font_gl33.go:142-348 @ 54d4148a): align 1 is left, 0 centered and
// -1 right; spacing is the text's added spacing in font units, between glyphs it is times xscl. Glyphs with nothing
// to draw only advance. size is the glyph size RasterSize chose.
func (t *TrueType) Layout(text string, size, align int, x, y, xscl, yscl, spacing float64, dst []TruePlaced) []TruePlaced {
	dst = dst[:0]
	if text == "" || !t.hasSize(size) {
		return dst
	}
	k := float64(t.Height) / float64(size)
	gx, gy := xscl*k, yscl*k
	alignScale := xscl
	if alignScale == 0 {
		alignScale = yscl
	}
	switch {
	case align == 0:
		x -= t.Width(text, size, spacing) * alignScale * 0.5
	case align < 0:
		x -= t.Width(text, size, spacing) * alignScale
	}
	first := true
	for _, r := range text {
		g := t.Glyph(size, r)
		if !first {
			x += spacing * xscl
		}
		first = false
		if g.Pixels != nil {
			dst = append(dst, TruePlaced{
				Glyph: g, Rune: r,
				X: x + float64(g.BearingH)*gx, Y: y - float64(g.H-g.BearingV)*gy,
				W: float64(g.W) * gx, H: float64(g.H) * gy,
			})
		}
		x += float64(g.Advance>>6) * gx
	}
	return dst
}
