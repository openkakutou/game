package bmfont

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"image"
	"image/color"
	"io/fs"
	"math"

	"github.com/golang/freetype"
	"github.com/golang/freetype/truetype"
	"github.com/openkakutou/fnt"
	"golang.org/x/image/font"
	"golang.org/x/image/math/fixed"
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
	// glyphPadding surrounds each glyph, so its edge is not cropped
	// (font_gl33.go:476-478).
	glyphPadding = 2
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

	font *truetype.Font
	sets map[int]*glyphSet
}

// TrueGlyph is a rasterized glyph. Pixels are white, the alpha being the
// glyph's coverage; they are nil for a glyph with nothing to draw. W and H
// include the padding; Advance, BearingH and BearingV are in pixels at the
// glyph's raster size.
type TrueGlyph struct {
	Pixels             []color.RGBA
	W, H               int
	Advance            int
	BearingH, BearingV int
}

// TruePlaced is one glyph to draw: the box of its image in the units of the
// layout's x and y.
type TruePlaced struct {
	Glyph      *TrueGlyph
	Rune       rune
	X, Y, W, H float64
}

// glyphSet is the glyphs of a font at one pixel size.
type glyphSet struct {
	size   int
	face   font.Face
	glyphs map[rune]*TrueGlyph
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
	parsed, err := parseFont(data)
	if err != nil {
		return nil, fmt.Errorf("bmfont: %s: %w", head.File, err)
	}
	if height == -1 {
		height = head.Size.Y
	}
	if height <= 0 {
		return nil, fmt.Errorf("bmfont: %s has no height", name)
	}
	t := &TrueType{
		Height: height, Spacing: pt(head.Spacing), Offset: pt(head.Offset),
		font: parsed, sets: map[int]*glyphSet{},
	}
	t.sets[height] = t.newSet(height)
	return t, nil
}

// parseFont parses a TrueType file, blanking a malformed kern table when that
// is all golang/freetype objects to (LoadTrueTypeFont, font_gl33.go:610-617).
func parseFont(data []byte) (*truetype.Font, error) {
	parsed, err := truetype.Parse(data)
	if err != nil && err.Error() == "freetype: invalid TrueType format: bad kern table length" {
		parsed, err = truetype.Parse(stripKernTable(data))
	}
	return parsed, err
}

// stripKernTable is a copy of a font whose kern table is empty, a workaround
// for golang/freetype issue 8 (font.go:140-173 @ 54d4148a). The directory of a
// collection's first font is used. A font too short to have a directory is
// returned as it is.
func stripKernTable(ttf []byte) []byte {
	if len(ttf) < 12 {
		return ttf
	}
	offset := 0
	if string(ttf[:4]) == "ttcf" {
		if len(ttf) < 16 {
			return ttf
		}
		offset = int(binary.BigEndian.Uint32(ttf[12:16]))
		if offset < 0 || len(ttf)-offset < 12 {
			return ttf
		}
	}
	numTables := int(binary.BigEndian.Uint16(ttf[offset+4 : offset+6]))
	tableDir := offset + 12
	if len(ttf) < tableDir+16*numTables {
		return ttf
	}
	out := bytes.Clone(ttf)
	for i := 0; i < numTables; i++ {
		p := tableDir + 16*i
		if string(out[p:p+4]) == "kern" {
			// The directory entry stays, its table is empty.
			binary.BigEndian.PutUint32(out[p+12:p+16], 0)
			break
		}
	}
	return out
}

func (t *TrueType) newSet(size int) *glyphSet {
	face := truetype.NewFace(t.font, &truetype.Options{Size: float64(size), DPI: 72, Hinting: font.HintingFull})
	return &glyphSet{size: size, face: face, glyphs: map[rune]*TrueGlyph{}}
}

// RasterSize is the pixel size the glyphs of text drawn at the scale yscl have
// when a game pixel measures heightScale screen pixels (ttfRasterSize and
// ttfPickRasterSize, font.go:50-87): the height times the scale, held from 1 to
// the larger of half an atlas page and the height. Past the sizes the font may
// keep, the closest kept one stands in, the larger on a tie.
func (t *TrueType) RasterSize(yscl, heightScale float64) int {
	size := t.wantedSize(yscl, heightScale)
	if _, kept := t.sets[size]; kept || len(t.sets) <= ttfMaxRasterSizes {
		return size
	}
	best := -1
	for kept := range t.sets {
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
	set := t.set(size)
	if set == nil {
		return nil
	}
	g, ok := set.glyphs[r]
	if !ok {
		g = t.rasterize(set, r)
		set.glyphs[r] = g
	}
	return g
}

// set is the glyphs of size, created when the size is a possible one.
func (t *TrueType) set(size int) *glyphSet {
	if size < 1 || size > max(ttfAtlasSize/2, t.Height) {
		return nil
	}
	set, ok := t.sets[size]
	if !ok {
		set = t.newSet(size)
		t.sets[size] = set
	}
	return set
}

// rasterize is GenerateGlyphs for one rune (font_gl33.go:456-604): the glyph
// drawn with the padding around it, from its bounds; one that has no bounds
// is invisible, and one that has no size takes the font's.
func (t *TrueType) rasterize(set *glyphSet, r rune) *TrueGlyph {
	bounds, advance, ok := set.face.GlyphBounds(r)
	if !ok {
		advance, _ = set.face.GlyphAdvance(r)
		bounds = t.font.Bounds(fixed.Int26_6(set.size))
	}
	w, h := int((bounds.Max.X-bounds.Min.X)>>6), int((bounds.Max.Y-bounds.Min.Y)>>6)
	if w == 0 || h == 0 {
		bounds = t.font.Bounds(fixed.Int26_6(set.size))
		w, h = int((bounds.Max.X-bounds.Min.X)>>6), int((bounds.Max.Y-bounds.Min.Y)>>6)
		// A font under 48 points can yield 0; 1 is the least.
		if w == 0 || h == 0 {
			w, h = 1, 1
		}
	}
	ascent, descent := int(-bounds.Min.Y)>>6, int(bounds.Max.Y)>>6
	g := &TrueGlyph{
		W: w + 2*glyphPadding, H: h + 2*glyphPadding, Advance: int(advance),
		BearingV: descent, BearingH: int(bounds.Min.X)>>6 - glyphPadding,
	}
	if !ok {
		return g
	}
	dot := freetype.Pt(glyphPadding-int(bounds.Min.X)>>6, glyphPadding+ascent)
	img := image.NewRGBA(image.Rect(0, 0, g.W, g.H))
	if !t.draw(img, r, dot, font.HintingFull, set.size) {
		// A font with broken hinting bytecode draws that glyph unhinted.
		if !t.draw(img, r, dot, font.HintingNone, set.size) {
			return g
		}
	}
	g.Pixels = coverage(img)
	return g
}

// draw draws r on img as a freetype context does, reporting whether it could.
func (t *TrueType) draw(img *image.RGBA, r rune, dot fixed.Point26_6, hinting font.Hinting, size int) bool {
	c := freetype.NewContext()
	c.SetDPI(72)
	c.SetFont(t.font)
	c.SetFontSize(float64(size))
	c.SetHinting(hinting)
	c.SetClip(img.Bounds())
	c.SetDst(img)
	c.SetSrc(image.White)
	_, err := c.DrawString(string(r), dot)
	return err == nil
}

// coverage is the white pixels of the glyph's coverage, nil when it has none.
func coverage(img *image.RGBA) []color.RGBA {
	out := make([]color.RGBA, img.Rect.Dx()*img.Rect.Dy())
	any := false
	for i := range out {
		a := img.Pix[4*i+3]
		if a != 0 {
			any = true
		}
		out[i] = color.RGBA{255, 255, 255, a}
	}
	if !any {
		return nil
	}
	return out
}

// Width is the width of text at the glyph size size, in the units of the font's
// height, with spacing added between glyphs (Font_GL33.Width and widthRunes,
// font_gl33.go:350-391 and 422-430).
func (t *TrueType) Width(text string, size int, spacing float64) float64 {
	set := t.set(size)
	if set == nil {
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
	if text == "" || t.set(size) == nil {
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
