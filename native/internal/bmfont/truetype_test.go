package bmfont

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"

	"golang.org/x/image/font/gofont/goregular"
)

const ttfDef = "[FNT v2]\nfntversion = 2,00\n\n[Def]\nType = truetype\nSize = 40,40\nSpacing = 1,1\nOffset = 0,5\nFile = Font.ttf\n"

func ttfFS(def string) fstest.MapFS {
	return fstest.MapFS{
		"sb/Font.def": {Data: []byte(def)},
		"sb/Font.ttf": {Data: goregular.TTF},
	}
}

func loadTTF(t *testing.T, height int) *TrueType {
	t.Helper()
	f, err := LoadTrueType(ttfFS(ttfDef), "sb/Font.def", height, nil)
	if err != nil {
		t.Fatal(err)
	}
	return f
}

func TestLoad_ATrueTypeDefIsReportedForLoadTrueType(t *testing.T) {
	_, err := Load(ttfFS(ttfDef), "sb/Font.def")
	if !errors.Is(err, ErrTrueType) {
		t.Errorf("Load error = %v, want ErrTrueType", err)
	}
}

func TestLoadTrueType_HeightIsTheDefsUnlessAsked(t *testing.T) {
	if got := loadTTF(t, -1); got.Height != 40 || got.Spacing != [2]int{1, 1} || got.Offset != [2]int{0, 5} {
		t.Errorf("def font = %+v, want height 40 spacing 1,1 offset 0,5", got)
	}
	// LoadFntTtf: an asked height replaces Size[1] (util_desktop.go:47-51 @ 54d4148a).
	if got := loadTTF(t, 24); got.Height != 24 {
		t.Errorf("height = %d, want 24", got.Height)
	}
}

func TestLoadTrueType_FailsOnMissingFileBadDefAndNoHeight(t *testing.T) {
	cases := map[string]fstest.MapFS{
		"no ttf":      {"sb/Font.def": {Data: []byte(ttfDef)}},
		"not ttf":     {"sb/Font.def": {Data: []byte(ttfDef)}, "sb/Font.ttf": {Data: []byte("nope")}},
		"no height":   ttfFS("[Def]\nType = truetype\nFile = Font.ttf\n"),
		"no file key": ttfFS("[Def]\nType = truetype\nSize = 40,40\n"),
		"bitmap def":  ttfFS("[Def]\nType = bitmap\nSize = 8,8\nFile = Font.sff\n"),
	}
	for name, fsys := range cases {
		if _, err := LoadTrueType(fsys, "sb/Font.def", -1, nil); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
	if _, err := LoadTrueType(ttfFS(ttfDef), "sb/Missing.def", -1, nil); err == nil {
		t.Error("missing .def: no error")
	}
}

// ttfRasterSize (font.go:50-58 @ 54d4148a): nominal * |yscl| * heightScale,
// rounded, from 1 to the larger of half an atlas page (256) and the nominal.
func TestRasterSize_IsTheHeightTimesScaleClamped(t *testing.T) {
	f := loadTTF(t, 40)
	cases := []struct {
		yscl, heightScale float64
		want              int
	}{
		{0.5, 2, 40},
		{1, 1.5, 60},
		{-0.5, 2, 40},
		{0.0001, 1, 1},
		{100, 1, 256},
		{0, 2, 40},
	}
	for _, c := range cases {
		if got := f.RasterSize(c.yscl, c.heightScale); got != c.want {
			t.Errorf("RasterSize(%v, %v) = %d, want %d", c.yscl, c.heightScale, got, c.want)
		}
	}
}

// ttfPickRasterSize (font.go:76-87): at most 8 sizes besides the nominal; the
// closest kept one stands in, the larger on a tie.
func TestRasterSize_ReusesTheClosestKeptSizePastTheLimit(t *testing.T) {
	f := loadTTF(t, 40)
	for size := 100; size < 108; size++ {
		f.Glyph(f.RasterSize(float64(size)/40, 1), 'A')
	}
	if got := f.RasterSize(110.0/40, 1); got != 107 {
		t.Errorf("size 110 = %d, want the closest kept 107", got)
	}
	if got := f.RasterSize(50.0/40, 1); got != 100 {
		t.Errorf("size 50 = %d, want the closest kept 100", got)
	}
	if got := f.RasterSize(104.0/40, 1); got != 104 {
		t.Errorf("a kept size = %d, want itself", got)
	}
}

func TestGlyph_AHasPaddedWhiteCoverageAndASpaceHasNone(t *testing.T) {
	f := loadTTF(t, 40)
	a := f.Glyph(40, 'A')
	if a == nil || a.Pixels == nil || len(a.Pixels) != a.W*a.H {
		t.Fatalf("glyph A = %+v", a)
	}
	// The padding keeps the edge rows and columns clear (font_gl33.go:476-478).
	for x := 0; x < a.W; x++ {
		if a.Pixels[x].A != 0 || a.Pixels[(a.H-1)*a.W+x].A != 0 {
			t.Fatalf("padding row not clear at column %d", x)
		}
	}
	lit := 0
	for _, p := range a.Pixels {
		if p.A != 0 {
			lit++
			if p.R != 255 || p.G != 255 || p.B != 255 {
				t.Fatalf("pixel %+v is not white", p)
			}
		}
	}
	if lit == 0 {
		t.Error("glyph A has no coverage")
	}
	if a.Advance>>6 < 20 || a.Advance>>6 > 40 {
		t.Errorf("advance of A = %d px at 40, want 20..40", a.Advance>>6)
	}
	if sp := f.Glyph(40, ' '); sp == nil || sp.Pixels != nil || sp.Advance == 0 {
		t.Errorf("space = %+v, want no pixels and an advance", sp)
	}
}

func TestGlyph_IsRasterizedOnceAndASizeNoTextHasIsNil(t *testing.T) {
	f := loadTTF(t, 40)
	if f.Glyph(40, 'B') != f.Glyph(40, 'B') {
		t.Error("a glyph is rasterized again on each ask")
	}
	if f.Glyph(0, 'B') != nil || f.Glyph(257, 'B') != nil {
		t.Error("a size of 0 or over half an atlas page has glyphs")
	}
}

func TestWidth_SumsAdvancesAtTheNominalSizeAndSpacesBetweenGlyphs(t *testing.T) {
	f := loadTTF(t, 40)
	a, b := f.Glyph(40, 'A'), f.Glyph(40, 'B')
	want := float64(a.Advance>>6+b.Advance>>6) + 3
	if got := f.Width("AB", 40, 3); got != want {
		t.Errorf("width = %v, want %v", got, want)
	}
	// Half the raster size doubles the units: k = Height/size (font_gl33.go:422-430).
	half := f.Glyph(20, 'A')
	if got, want := f.Width("A", 20, 0), float64(half.Advance>>6)*2; got != want {
		t.Errorf("width at 20 = %v, want %v", got, want)
	}
	if f.Width("", 40, 3) != 0 {
		t.Error("width of nothing is not 0")
	}
}

// Printf places the image at xpos = x + bearingH*gxscl, ypos = y -
// (height-bearingV)*gyscl (font_gl33.go:299-312).
func TestLayout_PlacesImagesFromTheBaselineAndAdvancesWithSpacing(t *testing.T) {
	f := loadTTF(t, 40)
	a, b := f.Glyph(40, 'A'), f.Glyph(40, 'B')
	got := f.Layout("A B", 40, 1, 10, 100, 2, 3, 4, nil)
	if len(got) != 2 {
		t.Fatalf("placed %d glyphs, want A and B (the space only advances)", len(got))
	}
	if got[0].X != 10+float64(a.BearingH)*2 || got[0].Y != 100-float64(a.H-a.BearingV)*3 || got[0].W != float64(a.W)*2 || got[0].H != float64(a.H)*3 {
		t.Errorf("A placed %+v", got[0])
	}
	space := f.Glyph(40, ' ')
	x := 10 + float64(a.Advance>>6)*2 + 4*2 + float64(space.Advance>>6)*2 + 4*2
	if got[1].X != x+float64(b.BearingH)*2 {
		t.Errorf("B x = %v, want %v", got[1].X, x+float64(b.BearingH)*2)
	}
}

func TestLayout_AlignsCenterAndRightByTheWidthTimesScale(t *testing.T) {
	f := loadTTF(t, 40)
	left := f.Layout("AB", 40, 1, 100, 50, 0.5, 0.5, 2, nil)
	width := f.Width("AB", 40, 2) * 0.5
	for align, shift := range map[int]float64{0: width / 2, -1: width} {
		got := f.Layout("AB", 40, align, 100, 50, 0.5, 0.5, 2, nil)
		if got[0].X != left[0].X-shift {
			t.Errorf("align %d: x = %v, want %v", align, got[0].X, left[0].X-shift)
		}
	}
	if len(f.Layout("", 40, 1, 0, 0, 1, 1, 0, nil)) != 0 || len(f.Layout("A", 0, 1, 0, 0, 1, 1, 0, nil)) != 0 {
		t.Error("an empty text or an unknown size places glyphs")
	}
}

// The corpus font of the Scarlet Witch ending, when the corpus is present.
func TestLoadTrueType_ReadsTheCorpusFont(t *testing.T) {
	dir := filepath.Join(os.Getenv("HOME"), "workspace/ikemen-quick-versus/chars/Marvel/Scarlet Witch")
	if _, err := os.Stat(filepath.Join(dir, "Font.def")); err != nil {
		t.Skip("corpus absent")
	}
	f, err := LoadTrueType(os.DirFS(dir), "Font.def", -1, nil)
	if err != nil {
		t.Fatal(err)
	}
	if g := f.Glyph(40, 'T'); g == nil || g.Pixels == nil {
		t.Errorf("glyph T = %+v", g)
	}
}

// Go Regular at 40 px, worked out from the font: the capital A is about 0.71
// em tall (28 or 29 px at 40), starts at its origin and has no descent; the g
// hangs about 0.2 em (8 px) below the baseline. Each glyph image is padded by
// 2 px on every side and its left bearing is the bounds' minus the padding
// (font_gl33.go:476-478 and 520-530 @ 54d4148a).
func TestGlyph_ImageIsPaddedByTwoPixelsAroundItsBounds(t *testing.T) {
	f := loadTTF(t, 40)
	cases := []struct {
		r                        rune
		w, h, bearingH, bearingV int
	}{
		{'A', 31, 33, -2, 0},
		{'g', 23, 34, -1, 8},
	}
	for _, c := range cases {
		g := f.Glyph(40, c.r)
		if g.W != c.w || g.H != c.h || g.BearingH != c.bearingH || g.BearingV != c.bearingV {
			t.Errorf("%c: %dx%d bearings %d,%d; want %dx%d bearings %d,%d", c.r, g.W, g.H, g.BearingH, g.BearingV, c.w, c.h, c.bearingH, c.bearingV)
		}
	}
}

func TestLoadTrueType_TheFinderSaysWhereTheFileTheDefNamesIs(t *testing.T) {
	fsys := fstest.MapFS{"sb/Font.def": {Data: []byte(ttfDef)}, "elsewhere/F.ttf": {Data: goregular.TTF}}
	asked := ""
	find := func(file string) string { asked = file; return "elsewhere/F.ttf" }
	if _, err := LoadTrueType(fsys, "sb/Font.def", -1, find); err != nil || asked != "Font.ttf" {
		t.Errorf("err %v, finder asked for %q; want the font file named by the def, loaded", err, asked)
	}
	if _, err := LoadTrueType(fsys, "sb/Font.def", -1, nil); err == nil {
		t.Error("without a finder the file is looked for beside the def only")
	}
}

// A finder that finds nothing says which file the .def names is missing,
// instead of opening an empty name.
func TestLoadTrueType_AFileTheFinderDoesNotFindIsNamedInTheError(t *testing.T) {
	fsys := fstest.MapFS{"sb/Font.def": {Data: []byte(ttfDef)}}
	_, err := LoadTrueType(fsys, "sb/Font.def", -1, func(string) string { return "" })
	if err == nil || err.Error() != "bmfont: sb/Font.def: Font.ttf not found" {
		t.Errorf("error = %v, want %q", err, "bmfont: sb/Font.def: Font.ttf not found")
	}
}

func TestLoadFinding_ASpriteFileTheFinderDoesNotFindIsNamedInTheError(t *testing.T) {
	def := "[Def]\nType = bitmap\nSize = 8,8\nFile = Glyphs.sff\n"
	fsys := fstest.MapFS{"sb/Font.def": {Data: []byte(def)}}
	_, err := LoadFinding(fsys, "sb/Font.def", func(string) string { return "" })
	if err == nil || err.Error() != "bmfont: sb/Font.def: Glyphs.sff not found" {
		t.Errorf("error = %v", err)
	}
}
