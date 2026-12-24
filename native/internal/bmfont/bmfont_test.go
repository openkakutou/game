package bmfont

import (
	"os"
	"testing"
	"testing/fstest"
)

const fonts = "../../testdata/reference/fonts"

func load(t *testing.T, name string) *Font {
	t.Helper()
	f, err := Load(os.DirFS(fonts), name)
	if err != nil {
		t.Fatal(err)
	}
	return f
}

// lit counts the opaque pixels of a glyph.
func lit(g *Glyph) int {
	n := 0
	for _, p := range g.Pixels {
		if p.A != 0 {
			n++
		}
	}
	return n
}

func TestLoad_V1NumberFontWidthsAndSpacing(t *testing.T) {
	f := load(t, "num1.fnt")
	// num1.fnt: Size 9,13, Spacing 1,1, '1' and '0' 9 wide, 'o' 14 wide.
	if got := f.Measure("10", 0, 0); got != 19 {
		t.Errorf("width of 10 = %d, want 9+1+9", got)
	}
	if got := f.Measure("o", 0, 0); got != 14 {
		t.Errorf("width of o = %d, want 14", got)
	}
	if got := f.Measure("", 0, 0); got != 0 {
		t.Errorf("width of empty text = %d, want 0", got)
	}
}

func TestLoad_V1GlyphIsCutFromTheStripWithTransparentIndexZero(t *testing.T) {
	f := load(t, "num1.fnt")
	g := f.Glyph(0, '1')
	if g == nil || g.W != 9 || g.H != 13 || len(g.Pixels) != 9*13 {
		t.Fatalf("glyph 1 = %+v, want 9x13", g)
	}
	if n := lit(g); n == 0 || n == len(g.Pixels) {
		t.Fatalf("glyph 1 has %d opaque pixels of %d: want a shape, not empty nor a full block", n, len(g.Pixels))
	}
}

func TestLoad_V1BanksRecolorTheSameShape(t *testing.T) {
	f := load(t, "num1.fnt")
	a, b := f.Glyph(0, '8'), f.Glyph(1, '8')
	if a == nil || b == nil || lit(a) != lit(b) {
		t.Fatalf("banks 0 and 1 must draw the same shape")
	}
	same := true
	for i := range a.Pixels {
		if a.Pixels[i] != b.Pixels[i] {
			same = false
		}
	}
	if same {
		t.Fatal("bank 1 has the colors of bank 0: palette banks are not applied")
	}
	if f.Glyph(99, '8') == nil {
		t.Fatal("an out-of-range bank falls back to bank 0, as Ikemen GO")
	}
}

func TestLoad_V2PaletteFont(t *testing.T) {
	f := load(t, "num1.def")
	if got := f.Measure("10", 0, 0); got != 19 {
		t.Errorf("width of 10 = %d, want 19", got)
	}
	a, b := f.Glyph(0, '8'), f.Glyph(1, '8')
	if a == nil || b == nil || a.W != 9 || lit(a) == 0 || lit(a) != lit(b) {
		t.Fatalf("glyph 8 banks 0/1 = %+v / %+v", a, b)
	}
	if a.Pixels[firstLit(a)] == b.Pixels[firstLit(a)] {
		t.Fatal("v2 bank 1 must use the sff's palette 0,1")
	}
}

func firstLit(g *Glyph) int {
	for i, p := range g.Pixels {
		if p.A != 0 {
			return i
		}
	}
	return 0
}

func TestLayoutScaled_AlignmentAndOffsetFollowIkemenGO(t *testing.T) {
	f := load(t, "num1.fnt")
	left := f.LayoutScaled("10", 0, 1, 100, 50, 1, 1, 0, nil)
	if len(left) != 2 || left[0].X != 100 || left[1].X != 110 {
		t.Fatalf("left aligned = %+v, want x 100 then 110", left)
	}
	// DrawText: y += offset.y - size.y + 1, so a 13 high font starts 12 above.
	if left[0].Y != 38 {
		t.Errorf("top = %v, want 50-13+1", left[0].Y)
	}
	center := f.LayoutScaled("10", 0, 0, 100, 50, 1, 1, 0, nil)
	if center[0].X != 90.5 {
		t.Errorf("centered start = %v, want 100-19/2", center[0].X)
	}
	right := f.LayoutScaled("10", 0, -1, 100, 50, 2, 2, 0, nil)
	if right[0].X != 62 || right[1].X != 82 {
		t.Errorf("right aligned at scale 2 = %+v, want 100-38 then +20", right)
	}
}

func TestLayoutScaled_UnknownCharacterIsASpace(t *testing.T) {
	f := load(t, "num1.fnt")
	got := f.LayoutScaled("1Z1", 0, 1, 0, 0, 1, 1, 0, nil)
	if len(got) != 2 || got[1].X != 9+1+9+1 {
		t.Fatalf("1Z1 = %+v, want Z drawn as a 9 wide space", got)
	}
}

func TestLoad_MissingOrBrokenFontIsAnError(t *testing.T) {
	if _, err := Load(os.DirFS(fonts), "nope.fnt"); err == nil {
		t.Error("missing font: want an error")
	}
	bad := fstest.MapFS{"bad.fnt": {Data: []byte("not a font")}}
	if _, err := Load(bad, "bad.fnt"); err == nil {
		t.Error("broken v1 font: want an error")
	}
	noSff := fstest.MapFS{"x.def": {Data: []byte("[Def]\nType = bitmap\nSize = 8,8\nFile = gone.sff\n")}}
	if _, err := Load(noSff, "x.def"); err == nil {
		t.Error("v2 font whose sff is missing: want an error")
	}
}

// synthetic is a font with a size, spacing and offset of its own and one glyph
// a, 6x7 with its axis at 1,2.
func synthetic() *Font {
	return &Font{
		Size: [2]int{8, 10}, Spacing: [2]int{2, 3}, Offset: [2]int{4, 5},
		banks: []map[rune]*Glyph{{'a': {W: 6, H: 7, OffX: 1, OffY: 2}}},
	}
}

// TextWidth with a spacing added: a glyph counts its width, and what follows
// the spacing plus the added one, unless the glyph, spacing and added spacing
// sum to 0 or less (Fnt.TextWidth, font.go:529-558 @ 54d4148a). A character
// the font lacks is 0 wide there.
func TestMeasure_AddsTheSpacingBetweenGlyphsAndSkipsWhatSumsToNothing(t *testing.T) {
	f := synthetic()
	if got := f.Measure("aa", 0, 1); got != 6+6+2+1 {
		t.Errorf("width = %d, want 15", got)
	}
	if got := f.Measure("aa", 0, -8); got != 0 {
		t.Errorf("width with 6+2-8 = 0 per glyph = %d, want 0", got)
	}
	if got := f.Measure("az", 0, 0); got != 6+2 {
		t.Errorf("width of a glyph and an unknown one = %d, want 8 (the unknown one is 0 wide)", got)
	}
	if got := f.Measure("a a", 0, 0); got != 6+2+8+2+6 {
		t.Errorf("width with a space = %d, want 24 (a space is Size[0] wide)", got)
	}
}

// DrawText (font.go:654-762): x += offset.x*xscl, y += (offset.y-size.y+1)*yscl,
// a glyph's image at the position minus its axis scaled, then x advances by
// the glyph's width times xscl plus xscl*(spacing+added spacing).
func TestLayoutScaled_ScalesEachAxisAndAddsSpacing(t *testing.T) {
	got := synthetic().LayoutScaled("aa", 0, 1, 100, 50, 2, 3, 1, nil)
	// x0 = 100+4*2 = 108, y0 = 50+(5-10+1)*3 = 38; first at 108-1*2, 38-2*3;
	// then x = 108 + 6*2 + 2*(2+1) = 126.
	want := [][2]float64{{106, 32}, {124, 32}}
	if len(got) != 2 {
		t.Fatalf("placed %d glyphs", len(got))
	}
	for i, w := range want {
		if got[i].X != w[0] || got[i].Y != w[1] {
			t.Errorf("glyph %d at %v,%v, want %v", i, got[i].X, got[i].Y, w)
		}
	}
}

func TestLayoutScaled_CentersByTheMeasuredWidthTimesTheXScale(t *testing.T) {
	got := synthetic().LayoutScaled("aa", 0, 0, 100, 50, 2, 3, 1, nil)
	// The width 15 at scale 2, halved: 15 to the left of 108.
	if got[0].X != 108-15-2 {
		t.Errorf("x = %v, want 91", got[0].X)
	}
}

// An unknown character is a space: it advances by Size[0] and draws nothing.
func TestLayoutScaled_AnUnknownCharacterAdvancesLikeASpace(t *testing.T) {
	got := synthetic().LayoutScaled("za", 0, 1, 0, 0, 1, 1, 0, nil)
	if len(got) != 1 || got[0].X != 4+8+2-1 {
		t.Errorf("placed %+v, want one glyph at x 13", got)
	}
}

// The lifebar's Layout is LayoutScaled with one scale and no added spacing.
func TestLayoutScaled_IsLayoutScaledWithOneScale(t *testing.T) {
	f := synthetic()
	a := f.LayoutScaled("aa", 0, 0, 10, 20, 2, 2, 0, nil)
	b := f.LayoutScaled("aa", 0, 0, 10, 20, 2, 2, 0, nil)
	if len(a) != 2 || a[0].X != b[0].X || a[1].X != b[1].X || a[0].Y != b[0].Y {
		t.Errorf("Layout %+v != LayoutScaled %+v", a, b)
	}
}

// DrawText of a turned text starts at |xscl|*offset.x, |yscl|*offset.y from the
// pivot (font.go:692-693 @ 54d4148a) and drawChar subtracts the glyph's axis
// 8-1*2, 15-2*(-3); the second 6*2+2*(2+1) further. A negative yscl negates
// the offset from the pivot (render.go:896-905): y is -21.
// 8-1*2, 15-2*(-3); the second 6*2+2*(2+1) further.
func TestLayoutTurned_StartsAtTheAbsoluteScaledOffsetAndSubtractsTheScaledAxis(t *testing.T) {
	got := synthetic().LayoutTurned("aa", 0, 1, 2, -3, 1, nil)
	want := [][2]float64{{6, -21}, {24, -21}}
	if len(got) != 2 {
		t.Fatalf("placed %d glyphs", len(got))
	}
	for i, w := range want {
		if got[i].X != w[0] || got[i].Y != w[1] {
			t.Errorf("glyph %d at %v,%v, want %v", i, got[i].X, got[i].Y, w)
		}
	}
}

// DrawText of a font with BankType sprite aligns a text in bank bt > 0 by its
// width in bank 0 (bt, bank = bank, 0 at font.go:662-665; TextWidth(txt, bank,
// ...) at font.go:696-699, counting each char by bank 0, font.go:529-547 @
// 54d4148a) while its glyphs and advances are the bank bt's. Bank 0's a is 6
// wide, bank 1's 10: "aa" is 6+2+6 = 14 wide in bank 0, so centered at 100 it
// starts at 100-7 = 93, then the second glyph at 93+10+2 = 105; right aligned
// it starts at 100-14 = 86, then 98.
func TestLayoutScaled_ASpriteBankTextIsAlignedByItsWidthInBankZero(t *testing.T) {
	f := &Font{
		Size: [2]int{8, 10}, Spacing: [2]int{2, 3}, spriteBanks: true,
		banks: []map[rune]*Glyph{{'a': {W: 6, H: 7}}, {'a': {W: 10, H: 7}}},
	}
	cases := []struct {
		align int
		want  [2]float64
	}{{0, [2]float64{93, 105}}, {-1, [2]float64{86, 98}}}
	for _, c := range cases {
		got := f.LayoutScaled("aa", 1, c.align, 100, 0, 1, 1, 0, nil)
		if len(got) != 2 || got[0].X != c.want[0] || got[1].X != c.want[1] {
			t.Errorf("align %d placed %+v, want x %v", c.align, got, c.want)
		}
	}
}

// Without sprite banks the width is that of the bank drawn (font.go:662-667):
// bank 1's "aa" is 10+2+10 = 22 wide, centered at 100 from 89.
func TestLayoutScaled_APaletteBankTextIsAlignedByItsOwnBank(t *testing.T) {
	f := &Font{
		Size: [2]int{8, 10}, Spacing: [2]int{2, 3},
		banks: []map[rune]*Glyph{{'a': {W: 6, H: 7}}, {'a': {W: 10, H: 7}}},
	}
	got := f.LayoutScaled("aa", 1, 0, 100, 0, 1, 1, 0, nil)
	if len(got) != 2 || got[0].X != 89 {
		t.Errorf("placed %+v, want the first at 89", got)
	}
}

// An unturned text with a negative scale is printed from the line's start
// (LineStart) with each glyph's offset from it signed: DrawText negates x when
// xscl < 0 (font.go:683-690) and RenderSprite keeps rp.x = -x for xts < 0
// (render.go:896-905 @ 54d4148a), so glyphs stay in reading order. xscl -2,
// yscl 3, spacing 1: the line starts at x = 100+4*-2 = 92, y = 50+(5-10+1)*3 =
// 38; from 0 the glyphs are at -1*-2 = 2 and 2 + (6*-2 + -2*(2+1)) = -16, so
// 92-2 = 90 and 92+16 = 108; y is 38 + (0 - 2*3) = 32.
func TestLayoutUnturned_ANegativeXScaleKeepsTheGlyphsInReadingOrder(t *testing.T) {
	got := synthetic().LayoutUnturned("aa", 0, 1, 100, 50, -2, 3, 1, nil)
	want := [][2]float64{{90, 32}, {108, 32}}
	if len(got) != 2 {
		t.Fatalf("placed %d glyphs", len(got))
	}
	for i, w := range want {
		if got[i].X != w[0] || got[i].Y != w[1] {
			t.Errorf("glyph %d at %v,%v, want %v", i, got[i].X, got[i].Y, w)
		}
	}
}

// xscl 2, yscl -3, spacing 1: the line starts at x = 100+4*2 = 108, y =
// 50+(5-10+1)*-3 = 62; the glyphs' local y is 0 - 2*-3 = 6, which a negative
// yscl subtracts from the start: 62-6 = 56; x is 108-2 = 106 then 108+16 = 124.
func TestLayoutUnturned_ANegativeYScaleHangsTheGlyphOffsetFromTheStart(t *testing.T) {
	got := synthetic().LayoutUnturned("aa", 0, 1, 100, 50, 2, -3, 1, nil)
	want := [][2]float64{{106, 56}, {124, 56}}
	if len(got) != 2 {
		t.Fatalf("placed %d glyphs", len(got))
	}
	for i, w := range want {
		if got[i].X != w[0] || got[i].Y != w[1] {
			t.Errorf("glyph %d at %v,%v, want %v", i, got[i].X, got[i].Y, w)
		}
	}
}

// With positive scales the placement is LayoutScaled's.
func TestLayoutUnturned_PositiveScalesPlaceAsLayoutScaled(t *testing.T) {
	got := synthetic().LayoutUnturned("aa", 0, 1, 100, 50, 2, 3, 1, nil)
	want := [][2]float64{{106, 32}, {124, 32}}
	if len(got) != 2 {
		t.Fatalf("placed %d glyphs", len(got))
	}
	for i, w := range want {
		if got[i].X != w[0] || got[i].Y != w[1] {
			t.Errorf("glyph %d at %v,%v, want %v", i, got[i].X, got[i].Y, w)
		}
	}
}

// spriteGroups is a font of sprite banks with groups 0 and 1 only.
func spriteGroups() *Font {
	return &Font{
		Size: [2]int{8, 10}, Spacing: [2]int{2, 3}, spriteBanks: true,
		banks: []map[rune]*Glyph{{'a': {W: 6, H: 7}}, {'a': {W: 10, H: 7}}},
	}
}

// A sprite group the font lacks has no images, so DrawText turns every
// character into a space of Size[0] (font.go:662-676 @ 54d4148a); the groups
// beyond the last and the negative ones are as missing (font.go:463-468).
func TestLayoutScaled_AMissingSpriteBankDrawsNothingAndAdvancesAsSpaces(t *testing.T) {
	f := spriteGroups()
	for _, b := range []int{2, -1} {
		if got := f.LayoutScaled("aa", b, 1, 0, 0, 1, 1, 0, nil); len(got) != 0 {
			t.Errorf("bank %d drew %+v, want no glyph", b, got)
		}
		if g := f.Glyph(b, 'a'); g != nil {
			t.Errorf("bank %d has a glyph for a: %+v", b, g)
		}
	}
}

// CharWidth gives a space Size[0] and a missing character 0 (font.go:515-524).
func TestMeasure_AMissingSpriteBankHasOnlySpacesWide(t *testing.T) {
	f := spriteGroups()
	if got := f.Measure("a", 2, 0); got != 0 {
		t.Errorf("a in bank 2 = %d, want 0", got)
	}
	if got := f.Measure("a a", 2, 0); got != 8+2+0+2+0 {
		t.Errorf("a a in bank 2 = %d, want 12 (a 0, a space 8, a 0, spacing 2 twice)", got)
	}
	if got := f.Measure("a", -1, 0); got != 0 {
		t.Errorf("a in bank -1 = %d, want 0", got)
	}
	if got := f.Measure("a", 1, 0); got != 10 {
		t.Errorf("a in bank 1 = %d, want 10", got)
	}
}

func TestLayoutScaled_ASpriteBankAfterAGapStillDraws(t *testing.T) {
	f := &Font{
		Size: [2]int{8, 10}, Spacing: [2]int{2, 3}, spriteBanks: true,
		banks: []map[rune]*Glyph{{'a': {W: 6, H: 7}}, {'a': {W: 10, H: 7}}, nil, {'a': {W: 4, H: 7}}},
	}
	// Bank 2 is a gap between groups 1 and 3: no sprites, no glyph.
	if got := f.LayoutScaled("a", 2, 1, 0, 0, 1, 1, 0, nil); len(got) != 0 {
		t.Errorf("gap bank drew %+v", got)
	}
	// A group after the gap still draws, right aligned by bank 0's "aa": 6+2+6 = 14,
	// from 86, then its own advance 4+2.
	got := f.LayoutScaled("aa", 3, -1, 100, 0, 1, 1, 0, nil)
	if len(got) != 2 || got[0].X != 86 || got[1].X != 92 {
		t.Errorf("bank 3 placed %+v", got)
	}
}

// A palette font draws a bank it lacks with bank 0 (font.go:666-668, 540-542).
func TestLayoutScaled_AMissingPaletteBankFallsBackToBankZero(t *testing.T) {
	f := &Font{
		Size: [2]int{8, 10}, Spacing: [2]int{2, 3},
		banks: []map[rune]*Glyph{{'a': {W: 6, H: 7}}, {'a': {W: 10, H: 7}}},
	}
	for _, b := range []int{5, -1} {
		got := f.LayoutScaled("a", b, 1, 0, 0, 1, 1, 0, nil)
		if len(got) != 1 || got[0].Glyph.W != 6 {
			t.Errorf("bank %d placed %+v, want the glyph of bank 0", b, got)
		}
		if w := f.Measure("a", b, 0); w != 6 {
			t.Errorf("bank %d measures %d, want 6", b, w)
		}
	}
}

// DrawText turns each character missing from the bank's images into a space,
// then aligns by the bank 0 width of that text (font.go:670-675, 696-699 @
// 54d4148a). Bank 1 lacks b, which bank 0 has 20 wide: "ab" is 6+2+8 = 16 wide,
// so centered at 100 it starts at 92 and right aligned at 84.
func TestLayoutScaled_ACharacterMissingFromASpriteBankIsAlignedAsASpace(t *testing.T) {
	f := &Font{
		Size: [2]int{8, 10}, Spacing: [2]int{2, 3}, spriteBanks: true,
		banks: []map[rune]*Glyph{{'a': {W: 6, H: 7}, 'b': {W: 20, H: 7}}, {'a': {W: 10, H: 7}}},
	}
	cases := []struct {
		align int
		want  float64
	}{{0, 92}, {-1, 84}}
	for _, c := range cases {
		got := f.LayoutScaled("ab", 1, c.align, 100, 0, 1, 1, 0, nil)
		if len(got) != 1 || got[0].X != c.want {
			t.Errorf("align %d placed %+v, want the glyph at x %v", c.align, got, c.want)
		}
	}
}

// In a missing bank every character is a space: "aa" is 8+2+8 = 18 wide by
// bank 0 (font.go:670-675, 696-699), not the 6+2+6 of bank 0's own glyphs.
func TestPlace_AMissingSpriteBankIsAlignedAsSpaces(t *testing.T) {
	f := spriteGroups()
	if got := f.measure("aa", f.banks[0], f.bank(2), 0); got != 18 {
		t.Errorf("width = %d, want 18", got)
	}
}

// A definition may name several sprite files (Ikemen GO loads each [Def]
// section's File, loadDefInfo): the glyphs of the later sheet replace those of
// the earlier, the earlier ones the later lacks stay.
func TestLoad_ADefinitionOfSeveralSheetsLoadsThemAll(t *testing.T) {
	def, err := os.ReadFile(fonts + "/num1.def")
	if err != nil {
		t.Fatal(err)
	}
	sheet, err := os.ReadFile(fonts + "/num1.sff")
	if err != nil {
		t.Fatal(err)
	}
	text := string(def) + "\n[Def]\nFile = num2.sff\n"
	fsys := fstest.MapFS{
		"two.def":  {Data: []byte(text)},
		"num1.sff": {Data: sheet},
		"num2.sff": {Data: sheet},
	}
	f, err := Load(fsys, "two.def")
	if err != nil {
		t.Fatalf("a definition of two sheets: %v", err)
	}
	one := load(t, "num1.def")
	if g, want := f.Glyph(0, '1'), one.Glyph(0, '1'); g == nil || want == nil || len(g.Pixels) != len(want.Pixels) {
		t.Errorf("glyph 1 = %+v, want the one of the single sheet", g)
	}
}
