package game

import (
	"bytes"
	"errors"
	"fmt"
	"image/color"
	"io/fs"
	"log"
	"math"
	"path"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"
	"unsafe"

	"github.com/openkakutou/character"
	"github.com/openkakutou/character/storyboard"
	"github.com/openkakutou/game/native/internal/bmfont"
)

// A storyboard's text layers are a port of Ikemen GO's TextSprite as the
// storyboard drives it (font.go:823-1580, storyboard.go:706-723, 802-819 and
// 1000-1023, iniutils.go:2221-2395 @ 54d4148a). A text lives in game pixels,
// the 320x240 space Ikemen GO places text in, and reaches the view in pixels
// of the storyboard's own localcoord.

// storyboardFont is a font of the storyboard: a bitmap one or a TrueType one.
type storyboardFont struct {
	bitmap *bmfont.Font
	ttf    *bmfont.TrueType
}

// StoryboardGlyph is one glyph of a text, its image's box in view pixels.
type StoryboardGlyph struct {
	Rune       rune
	X, Y, W, H float32
	// Pivot is where its line starts, which a turned text turns about.
	Pivot [2]float32
}

// StoryboardText is a text layer to draw: Glyphs of the font number Font of
// the storyboard (see Glyph), at Variant (a bitmap font's bank, a TrueType
// font's raster size), multiplied by Color and the opacity Alpha (0 to 1),
// cut to Window (x, y, width, height) when HasWindow. After is how many of the
// view's Layers draw before it: the text of a layer draws over the layer's own
// sprite (LayerProperties.draw, storyboard.go:1112-1195).
type StoryboardText struct {
	LayerNo, After int
	Font, Variant  int
	Color          [3]uint8
	Alpha          float32
	// Smooth is whether the glyphs are TrueType ones, filtered linearly.
	Smooth bool
	// Angle, XAngle, YAngle (degrees), XShear and FocalLength (view pixels,
	// a TrueType text's from the 720 high reference screen, ADR 048) turn and
	// shear the glyphs of the text about their Pivot; Projection is as StoryboardLayer's.
	Angle, XAngle, YAngle, XShear, FocalLength float32
	Projection                                 int
	Window                                     [4]float32
	HasWindow                                  bool
	Glyphs                                     []StoryboardGlyph
}

// Turned is whether the text has an angle, which makes Ikemen GO's DrawText
// and DrawTtf place its glyphs from the pivot (Rotation.IsZero, render.go:222,
// DrawText font.go:683 @ 54d4148a).
func (t *StoryboardText) Turned() bool {
	return t.Angle != 0 || t.XAngle != 0 || t.YAngle != 0
}

// textLayer is the text of one layer: Ikemen GO's TextSprite and the typing
// state of its LayerProperties.
type textLayer struct {
	layer *storyboard.Layer
	// font is the index in the player's fonts, -1 when the layer's font is
	// not there: the text is not drawn, but the layer still takes its turn in
	// the dialogue (the queue holds layers with text, storyboard.go:739-742).
	font int
	// x, y, xscl and yscl are the TextSprite's, in game pixels; left and right
	// are its window's edges for wrapping (getLineLength, font.go:1105-1138).
	x, y, xscl, yscl float64
	left, right      float64
	spacing          int
	wrap, wrapChars  bool
	size, variant    int
	// typed, delay and full are typedLen, charDelayCounter and
	// lineFullyRendered; runes is the text's length in runes.
	typed, runes int
	delay        int32
	full         bool
	// wrapped is the typed length the shown text was made for, -1 for none;
	// laidAt is the shift its glyphs were laid out at.
	wrapped int
	laidAt  [2]float32
	// motion is TextSprite's vel, xvel, accel and friction (updateVel, font.go:
	// 1424-1470): it moves by the layer's velocity while the layer's window is
	// open, as an animation's does.
	motion layerMotion
	// shown is ts.text; visible is it as draw reads it: tabs as four spaces
	// and escaped line breaks as such.
	shown, visible []byte
	// scratch of wrapText, kept so a tick allocates nothing.
	result, line, spaces, candidate []byte
	glyphs                          []StoryboardGlyph
	ttfPlaced                       []bmfont.TruePlaced
	bitPlaced                       []bmfont.Placed
}

// textFonts holds the fonts a storyboard's text layers use and the glyph
// pixels each gives to the painters.
type textFonts struct {
	fonts []*storyboardFont
	byNo  map[int]int
	// byFile is the index of each font by its file and height, -1 for one
	// that failed (registerFontIndex and ensureFontIndex, iniutils.go:3128-
	// 3173): layers naming the same file and height share it.
	byFile map[string]int
}

// storyboardFontNames are the names a font .def or .fnt of the storyboard may
// have, in the order the player looks for them: each folder of
// storyboardRoots, itself then its font/ folder (LoadFile with the "font/"
// prefix, storyboard.go:628-647 and SearchFile, common.go:646-756 @ 54d4148a).
func storyboardFontNames(file *character.StoryboardFile, name string) []string {
	return storyboardNames(file, name, "", "font")
}

// fontFileRoots are the folders the file a font .def names is looked for in:
// the .def's own, then the content root and data/ (LoadFntTtf and LoadFntSff,
// util_desktop.go:34-37 and font.go:454-455).
func fontFileRoots(def string) []string {
	return append([]string{path.Dir(def)}, storyboardSearchDirs...)
}

// StoryboardFontFiles are the names of the files the fonts of file's
// storyboard may have: for each font .def that fsys holds, the places the
// glyph or TrueType file it names may be, which the probe asks for once the
// .def is mounted. Inline fonts are included.
func StoryboardFontFiles(fsys fs.FS, file *character.StoryboardFile) []string {
	var names []string
	for _, font := range storyboardFontFiles(file) {
		for _, def := range storyboardFontNames(file, font) {
			if _, err := fs.Stat(fsys, def); err != nil {
				continue
			}
			companion := bmfont.CompanionFile(fsys, def)
			if companion == "" {
				continue
			}
			if dir := path.Dir(def); dir != "." {
				companion = strings.TrimPrefix(companion, dir+"/")
			}
			for _, root := range fontFileRoots(def) {
				for _, sub := range []string{"", "font"} {
					names = appendUnique(names, path.Join(root, sub, companion))
				}
			}
		}
	}
	return names
}

func appendUnique(names []string, name string) []string {
	if slices.Contains(names, name) {
		return names
	}
	return append(names, name)
}

// storyboardFontFiles are the font files the storyboard names: its fontN
// declarations and the inline fonts of its layers.
func storyboardFontFiles(file *character.StoryboardFile) []string {
	var files []string
	for _, font := range file.Storyboard.SceneDef.Fonts {
		files = appendUnique(files, font.File)
	}
	for _, scene := range file.Storyboard.Scenes {
		for _, layer := range scene.Layers {
			if layer.Text != "" && layer.FontFile != "" {
				files = appendUnique(files, layer.FontFile)
			}
		}
	}
	return files
}

// loadFonts reads the fonts the storyboard declares (storyboard.go:628-647).
// One that fails is logged and left out, and a layer that uses it plays
// without its text.
func (p *StoryboardPlayer) loadFonts() {
	p.fonts.byNo = map[int]int{}
	p.fonts.byFile = map[string]int{}
	for _, decl := range p.File.Storyboard.SceneDef.Fonts {
		index := p.fontAt(decl.File, decl.Height)
		if index >= 0 {
			p.fonts.byNo[decl.Number] = index
		}
	}
}

// fontAt is the index of the font of file at height (-1 for the .def's own),
// loaded the first time it is asked for; -1 when it cannot be loaded, which
// is logged once.
func (p *StoryboardPlayer) fontAt(file string, height int) int {
	name := p.find(file, "", "font")
	key := fmt.Sprintf("%s|%d", strings.ToLower(name), height)
	if index, ok := p.fonts.byFile[key]; ok {
		return index
	}
	font, err := p.loadFont(name, height)
	if err != nil {
		log.Printf("storyboard %s: font %s: %v", p.File.File, file, err)
		p.fonts.byFile[key] = -1
		return -1
	}
	p.fonts.fonts = append(p.fonts.fonts, font)
	p.fonts.byFile[key] = len(p.fonts.fonts) - 1
	return len(p.fonts.fonts) - 1
}

// loadFont reads the font file name, a .fnt or a .def, found by find.
func (p *StoryboardPlayer) loadFont(name string, height int) (*storyboardFont, error) {
	if name == "" {
		return nil, errors.New("file not found")
	}
	find := func(file string) string {
		return p.findFrom(fontFileRoots(name), file, "", "font")
	}
	bitmap, err := bmfont.LoadFinding(p.fsys, name, find)
	if err == nil {
		return &storyboardFont{bitmap: bitmap}, nil
	}
	if !errors.Is(err, bmfont.ErrTrueType) {
		return nil, err
	}
	ttf, err := bmfont.LoadTrueType(p.fsys, name, height, find)
	if err != nil {
		return nil, err
	}
	return &storyboardFont{ttf: ttf}, nil
}

// Glyph is the pixels of the glyph of r in the font number font of the
// storyboard (StoryboardText.Font) at variant: straight-alpha RGBA, a
// TrueType glyph white. ok is false when the font has no such glyph.
func (p *StoryboardPlayer) Glyph(font, variant int, r rune) (pixels []color.RGBA, width, height int, ok bool) {
	if font < 0 || font >= len(p.fonts.fonts) {
		return nil, 0, 0, false
	}
	f := p.fonts.fonts[font]
	if f.ttf != nil {
		g := f.ttf.Glyph(variant, r)
		if g == nil || g.Pixels == nil {
			return nil, 0, 0, false
		}
		return g.Pixels, g.W, g.H, true
	}
	g := f.bitmap.Glyph(variant, r)
	if g == nil {
		return nil, 0, 0, false
	}
	return g.Pixels, g.W, g.H, true
}

// newTextLayers makes the text of every layer with text: its TextSprite as
// SetTextSprite builds it and the storyboard resets it (iniutils.go:2354-2393,
// storyboard.go:706-723).
func (p *StoryboardPlayer) newTextLayers() {
	sb := &p.File.Storyboard
	p.texts = make([][]*textLayer, len(sb.Scenes))
	logged := map[int]bool{}
	for i := range sb.Scenes {
		scene := &sb.Scenes[i]
		p.texts[i] = make([]*textLayer, len(scene.Layers))
		for j := range scene.Layers {
			layer := &scene.Layers[j]
			if layer.Text == "" {
				continue
			}
			t := p.newTextLayer(layer, scene)
			if t.font < 0 && layer.FontFile == "" && !p.declaresFont(layer.Font[0]) && !logged[layer.Font[0]] {
				logged[layer.Font[0]] = true
				log.Printf("storyboard %s: %s uses font %d, which the storyboard does not declare: no text", p.File.File, layer.Key, layer.Font[0])
			}
			p.texts[i][j] = t
		}
	}
}

// declaresFont is whether the storyboard has a fontN for number no; a declared
// font that failed to load was logged when it did.
func (p *StoryboardPlayer) declaresFont(no int) bool {
	return slices.ContainsFunc(p.File.Storyboard.SceneDef.Fonts, func(f storyboard.Font) bool { return f.Number == no })
}

// fontOfLayer is the index of the font a layer's font key names: a declared
// font by its number, or the file the key names itself with the height it
// gives (resolveInlineFonts, iniutils.go:3176-3230); -1 for none.
func (p *StoryboardPlayer) fontOfLayer(layer *storyboard.Layer) int {
	if layer.FontFile != "" {
		return p.fontAt(layer.FontFile, layer.Font[7])
	}
	if index, ok := p.fonts.byNo[layer.Font[0]]; ok {
		return index
	}
	return -1
}

func (p *StoryboardPlayer) newTextLayer(layer *storyboard.Layer, scene *storyboard.Scene) *textLayer {
	// Ikemen GO's TextSprite.localScale and offsetX (font.go:930-941).
	ls := 1 / float64(p.localScale)
	offsetX := p.textOffsetX()
	t := &textLayer{
		layer: layer, font: -1, wrapped: -1,
		runes: utf8.RuneCountInString(layer.Text),
		x:     float64(layer.Offset[0])*ls + offsetX + float64(scene.LayerAllPos[0])*ls,
		y:     float64(layer.Offset[1])*ls + float64(scene.LayerAllPos[1])*ls,
		xscl:  float64(layer.Scale[0]) * ls, yscl: float64(layer.Scale[1]) * ls,
		spacing: int(math.Round(float64(layer.TextSpacing[0]))),
		variant: layer.Font[1],
	}
	t.font = p.fontOfLayer(layer)
	t.motion = newLayerMotion(layer, true, p.localScale)
	t.wrap, t.wrapChars = textWrapMode(layer.TextWrap)
	t.left, t.right = p.lineEdges(layer, ls, offsetX)
	if f := p.fontOf(t); f != nil && f.ttf != nil {
		t.size = f.ttf.RasterSize(t.yscl, p.heightScale)
		t.variant = t.size
	}
	return t
}

// textOffsetX is TextSprite.offsetX of the storyboard's localcoord (font.go:
// 930-941, localcoordOffsetX, common.go:2010).
func (p *StoryboardPlayer) textOffsetX() float64 {
	return localcoordOffsetX(float64(p.width), float64(p.viewHeight))
}

// localcoordOffsetX is the left edge of a localcoord lx x ly in game pixels:
// 0 without a usable one (Anim.SetLocalcoord, anim.go:2447-2457,
// localcoordOffsetX, common.go:2010).
func localcoordOffsetX(lx, ly float64) float64 {
	if lx <= 0 || ly <= 0 {
		return 0
	}
	width, _ := FourThirdsWidth(lx, ly)
	return -(lx*320/width - 320) / 2
}

// lineEdges are the left and right edges a text wraps between, in game
// pixels: its textwindow's, or the whole width of the view (getLineLength,
// font.go:1105-1138; the motif's localcoord is the storyboard's here).
func (p *StoryboardPlayer) lineEdges(layer *storyboard.Layer, ls, offsetX float64) (left, right float64) {
	if layer.TextWindow != [4]int{} {
		return float64(layer.TextWindow[0])*ls + offsetX, float64(layer.TextWindow[2])*ls + offsetX
	}
	return offsetX, offsetX + float64(p.width)*ls
}

func (p *StoryboardPlayer) fontOf(t *textLayer) *storyboardFont {
	if t.font < 0 {
		return nil
	}
	return p.fonts.fonts[t.font]
}

// textWrapMode is SetTextWrap (font.go:1055-1059): empty, "0" and a name
// starting with n do not wrap, one starting with c wraps at any character,
// any other between words.
func textWrapMode(mode string) (wrap, chars bool) {
	mode = strings.ToLower(strings.TrimSpace(mode))
	wrap = mode != "" && mode != "0" && mode[0] != 'n'
	return wrap, wrap && mode[0] == 'c'
}

// stepTypewriter is StepTypewriter (font.go:1381-1420): one tick of the
// typing of a text of runes runes.
func (t *textLayer) stepTypewriter(delay float32) {
	if t.runes == 0 {
		t.typed, t.full, t.delay = 0, true, 0
		return
	}
	if delay <= 0 {
		t.typed, t.delay, t.full = t.runes, 0, true
		return
	}
	t.typed = min(t.typed, t.runes)
	if t.full {
		return
	}
	if t.delay <= 0 {
		t.typed++
		t.delay = max(int32(delay), 1) - 1
	} else {
		t.delay--
	}
	if t.typed >= t.runes {
		t.typed, t.full = t.runes, true
	}
}

// stepTexts types the text layers whose window the next tick is in
// (storyboard.go:1010-1023).
func (p *StoryboardPlayer) stepTexts(scene *storyboard.Scene) {
	next := p.counter + 1
	for i, t := range p.texts[p.scene] {
		if t == nil {
			continue
		}
		layer := &scene.Layers[i]
		if next < layer.StartTime || (layer.EndTime > 0 && next >= layer.EndTime) {
			continue
		}
		if !t.full {
			t.stepTypewriter(layer.TextDelay)
			t.typed = min(t.typed, t.runes)
			t.full = t.full || t.typed >= t.runes
		}
		t.motion.update()
		p.showText(t)
	}
}

// showText wraps the layer's text for what is typed and lays its glyphs out,
// unless they were for that and the layer's place already.
func (p *StoryboardPlayer) showText(t *textLayer) {
	f := p.fontOf(t)
	if f == nil || (t.wrapped == t.typed && t.laidAt == t.motion.shift) {
		return
	}
	if t.wrapped != t.typed {
		p.wrapText(t, f)
		t.expand()
	}
	t.wrapped, t.laidAt = t.typed, t.motion.shift
	p.layoutText(t, f)
}

// revealText types the whole text at once (revealTextLayer, storyboard.go:
// 802-819).
func (p *StoryboardPlayer) revealText(t *textLayer) {
	t.typed, t.full, t.delay = t.runes, true, 0
	p.showText(t)
}

// measure is TextSprite.TextWidth (font.go:1093-1103) of text, in the units of
// the font's own size.
func (p *StoryboardPlayer) measure(t *textLayer, f *storyboardFont, text string) float64 {
	if f.ttf != nil && text != "" {
		return f.ttf.Width(text, t.size, float64(t.spacing))
	}
	if f.bitmap != nil {
		return float64(f.bitmap.Measure(text, t.layer.Font[1], t.spacing))
	}
	return 0
}

// bytesString views b as a string without copying it; b must not change while
// the string is used.
func bytesString(b []byte) string {
	if len(b) == 0 {
		return ""
	}
	return unsafe.String(&b[0], len(b))
}

// runePrefixEnd is the byte index in s after its first n runes.
func runePrefixEnd(s string, n int) int {
	if n <= 0 {
		return 0
	}
	count := 0
	for i := range s {
		if count == n {
			return i
		}
		count++
	}
	return len(s)
}

type wrapKind int

const (
	wrapWord wrapKind = iota
	wrapSpaces
	wrapNewline
)

// wrapToken is a piece of the source text: a word, spaces, or a line break,
// src[start:end] and the runes it takes to type.
type wrapToken struct {
	kind       wrapKind
	start, end int
	runes      int
}

// nextToken is wrapText's tokenizer (font.go:1186-1245): the source text keeps
// its spaces, a "\n" of two characters or a real one is a break, and a word
// ends at a space, a break, or after one character when wrapping by characters.
func (t *textLayer) nextToken(s string, i int) wrapToken {
	if strings.HasPrefix(s[i:], `\n`) {
		return wrapToken{kind: wrapNewline, start: i, end: i + 2, runes: 2}
	}
	r, size := utf8.DecodeRuneInString(s[i:])
	if r == '\n' {
		return wrapToken{kind: wrapNewline, start: i, end: i + size, runes: 1}
	}
	tok := wrapToken{kind: wrapWord, start: i, end: i}
	if r == ' ' || r == '\t' {
		tok.kind = wrapSpaces
	}
	for tok.end < len(s) {
		if strings.HasPrefix(s[tok.end:], `\n`) {
			break
		}
		rr, ss := utf8.DecodeRuneInString(s[tok.end:])
		if tok.kind == wrapSpaces && rr != ' ' && rr != '\t' {
			break
		}
		if tok.kind == wrapWord && (rr == '\n' || rr == ' ' || rr == '\t' || t.wrapChars && tok.runes > 0) {
			break
		}
		tok.end += ss
		tok.runes++
	}
	return tok
}

// wrapText sets shown to the text typed so far, cut into lines as the layer's
// wrap and window say (TextSprite.wrapText, font.go:1145-1379).
func (p *StoryboardPlayer) wrapText(t *textLayer, f *storyboardFont) {
	full := t.layer.Text
	t.shown = t.shown[:0]
	if t.typed <= 0 {
		return
	}
	if !t.wrap {
		end := runePrefixEnd(full, t.typed)
		// A backslash before a pending "n" is not shown alone.
		if end > 0 && end < len(full) && full[end-1] == '\\' && full[end] == 'n' {
			end--
		}
		t.shown = append(t.shown, full[:end]...)
		return
	}
	lineLen := t.lineLength()
	t.result, t.line, t.spaces = t.result[:0], t.line[:0], t.spaces[:0]
	spacesRunes := 0
	remaining := t.typed
	// flush shows the pending spaces as far as is typed, reporting whether all.
	flush := func() bool {
		if spacesRunes <= 0 {
			return true
		}
		show := min(remaining, spacesRunes)
		if show > 0 {
			t.line = append(t.line, t.spaces[:runePrefixEnd(bytesString(t.spaces), show)]...)
			remaining -= show
		}
		if show < spacesRunes {
			return false
		}
		t.spaces, spacesRunes = t.spaces[:0], 0
		return true
	}
loop:
	for i := 0; i < len(full) && remaining > 0; {
		tok := t.nextToken(full, i)
		i = tok.end
		text := full[tok.start:tok.end]
		switch tok.kind {
		case wrapSpaces:
			t.spaces = append(t.spaces, text...)
			spacesRunes += tok.runes
		case wrapNewline:
			// Spaces before an explicit break are typed characters.
			if !flush() || remaining < tok.runes {
				break loop
			}
			t.result = append(append(t.result, t.line...), '\n')
			t.line = t.line[:0]
			remaining -= tok.runes
		case wrapWord:
			if len(t.line) > 0 && p.candidateWidth(t, f, text) > lineLen {
				t.result = append(append(t.result, t.line...), '\n')
				t.line = t.line[:0]
				// Spaces before a wrapped word stay invisible but are typed.
				if spacesRunes > 0 {
					if remaining < spacesRunes {
						break loop
					}
					remaining -= spacesRunes
					t.spaces, spacesRunes = t.spaces[:0], 0
				}
			}
			if !flush() {
				break loop
			}
			show := min(remaining, tok.runes)
			if show > 0 {
				t.line = append(t.line, text[:runePrefixEnd(text, show)]...)
				remaining -= show
			}
			if show < tok.runes {
				break loop
			}
		}
	}
	// Trailing spaces at the end of the text stay.
	if remaining > 0 && spacesRunes > 0 {
		flush()
	}
	t.result = append(t.result, t.line...)
	t.shown = append(t.shown, bytes.TrimRight(t.result, "\n")...)
}

// candidateWidth is wrapText's measureWidth of the current line, the pending
// spaces and word: tabs count four spaces, as draw expands them, and the
// width is rounded in game pixels (font.go:1301-1305).
func (p *StoryboardPlayer) candidateWidth(t *textLayer, f *storyboardFont, word string) int {
	t.candidate = append(append(append(t.candidate[:0], t.line...), t.spaces...), word...)
	text := t.candidate
	if bytes.IndexByte(text, '\t') >= 0 {
		text = bytes.ReplaceAll(text, []byte{'\t'}, []byte("    "))
	}
	return int(math.Round(p.measure(t, f, bytesString(text)) * t.xscl))
}

// lineLength is the room a line has (getLineLength with a window wrap, font.go:
// 1105-1138), in game pixels, by the text's alignment.
func (t *textLayer) lineLength() int {
	switch t.layer.Font[2] {
	case 1:
		return int(math.Round(t.right - t.x))
	case 0:
		return int(math.Round(math.Min(t.x-t.left, t.right-t.x) * 2))
	}
	return int(math.Round(t.x - t.left))
}

// expand sets visible from shown as draw reads it (TextSprite.draw, font.go:
// 1507-1511): a tab is four spaces and a two-character "\n" is a line break.
func (t *textLayer) expand() {
	t.visible = t.visible[:0]
	for i := 0; i < len(t.shown); i++ {
		switch {
		case t.shown[i] == '\t':
			t.visible = append(t.visible, "    "...)
		case t.shown[i] == '\\' && i+1 < len(t.shown) && t.shown[i+1] == 'n':
			t.visible = append(t.visible, '\n')
			i++
		default:
			t.visible = append(t.visible, t.shown[i])
		}
	}
}

// layoutText places the glyphs of the visible lines (TextSprite.draw, font.go:
// 1537-1563), in view pixels. A line takes the height of the font, its
// spacing and the layer's textspacing below the one above, and an empty line
// only that.
func (p *StoryboardPlayer) layoutText(t *textLayer, f *storyboardFont) {
	t.glyphs = t.glyphs[:0]
	ls := 1 / float64(p.localScale)
	lineHeight := f.lineHeight() + float64(t.layer.TextSpacing[1])
	// The text is drawn at its place plus how far it has moved (font.go:1556).
	x, y0 := t.x+float64(t.motion.shift[0]), t.y+float64(t.motion.shift[1])
	// A sheared text starts a line further right by the shear of the font's y
	// offset (xsoffset, font.go:1549-1552).
	x -= -float64(t.layer.XShear) * f.offsetY() * t.yscl
	if t.layer.Font[2] == -1 {
		// The "phantom pixel" of a right-aligned text (font.go:1531-1534).
		x += ls
	}
	visible := bytesString(t.visible)
	for i := 0; visible != ""; i++ {
		line, rest, _ := strings.Cut(visible, "\n")
		visible = rest
		if line == "" {
			continue
		}
		y := y0 + float64(i)*lineHeight*t.yscl
		p.layoutLine(t, f, line, x, y, ls)
	}
}

func (p *StoryboardPlayer) layoutLine(t *textLayer, f *storyboardFont, line string, x, y, ls float64) {
	offsetX := p.textOffsetX()
	if f.ttf != nil {
		// DrawTtf adds the .def's x offset (font.go:786).
		x += float64(f.ttf.Offset[0]) * t.xscl
		t.ttfPlaced = f.ttf.Layout(line, t.size, t.layer.Font[2], x, y, t.xscl, t.yscl, float64(t.spacing), t.ttfPlaced)
		pivot := [2]float32{float32((x - offsetX) / ls), float32(y / ls)}
		for _, g := range t.ttfPlaced {
			t.glyphs = append(t.glyphs, StoryboardGlyph{
				Rune: g.Rune, X: float32((g.X - offsetX) / ls), Y: float32(g.Y / ls), W: float32(g.W / ls), H: float32(g.H / ls),
				Pivot: pivot,
			})
		}
		return
	}
	if t.turned() {
		p.layoutTurnedLine(t, f.bitmap, line, x, y, ls)
		return
	}
	t.bitPlaced = f.bitmap.LayoutUnturned(line, t.layer.Font[1], t.layer.Font[2], x, y, t.xscl, t.yscl, t.spacing, t.bitPlaced)
	for _, g := range t.bitPlaced {
		t.glyphs = append(t.glyphs, StoryboardGlyph{
			Rune: g.Rune, X: float32((g.X - offsetX) / ls), Y: float32(g.Y / ls),
			W: float32(float64(g.Glyph.W) * t.xscl / ls), H: float32(float64(g.Glyph.H) * t.yscl / ls),
		})
	}
}

// layoutTurnedLine places the glyphs of a bitmap line that is turned: each is
// a sprite from the line's start, the pivot, which has the font's offset added
// before the glyphs have it again; with a negative scale a glyph's box is on
// the other side of the pivot (DrawText, font.go:692-693, and RenderSprite,
// render.go:896-905 @ 54d4148a).
func (p *StoryboardPlayer) layoutTurnedLine(t *textLayer, font *bmfont.Font, line string, x, y, ls float64) {
	pivotX, pivotY := font.LineStart(x, y, t.xscl, t.yscl)
	pivot := [2]float32{float32((pivotX - p.textOffsetX()) / ls), float32(pivotY / ls)}
	t.bitPlaced = font.LayoutTurned(line, t.layer.Font[1], t.layer.Font[2], t.xscl, t.yscl, t.spacing, t.bitPlaced)
	for _, g := range t.bitPlaced {
		t.glyphs = append(t.glyphs, StoryboardGlyph{
			Rune: g.Rune, X: pivot[0] + float32(g.X/ls), Y: pivot[1] + float32(g.Y/ls),
			W: float32(float64(g.Glyph.W) * t.xscl / ls), H: float32(float64(g.Glyph.H) * t.yscl / ls),
			Pivot: pivot,
		})
	}
}

// turned is whether the layer's text is Turned.
func (t *textLayer) turned() bool {
	l := t.layer
	return (&StoryboardText{Angle: l.Angle, XAngle: l.XAngle, YAngle: l.YAngle}).Turned()
}

// offsetY is the y offset of the font's .def or .fnt.
func (f *storyboardFont) offsetY() float64 {
	if f.ttf != nil {
		return float64(f.ttf.Offset[1])
	}
	return float64(f.bitmap.Offset[1])
}

// lineHeight is the font's Size height and Spacing height, which a text's
// lines are apart by before its textspacing (font.go:1540).
func (f *storyboardFont) lineHeight() float64 {
	if f.ttf != nil {
		return float64(f.ttf.Height + f.ttf.Spacing[1])
	}
	return float64(f.bitmap.Size[1] + f.bitmap.Spacing[1])
}

// ReferenceScreenWidth and ReferenceScreenHeight are the size in pixels of the
// screen a TrueType text's focal length is in, and of the picture of a wide
// storyboard: Ikemen GO's default game resolution, 1280x720
// (defaultConfig.ini:214-220 @ 54d4148a), ADR 048 and 049.
const (
	ReferenceScreenWidth  = 1280
	ReferenceScreenHeight = 720
)

// addText adds to the view the text of layer i of the scene, when it shows,
// after the layer's own sprite.
func (p *StoryboardPlayer) addText(scene *storyboard.Scene, i int) {
	t := p.texts[p.scene][i]
	if t == nil || len(t.glyphs) == 0 {
		return
	}
	layer := t.layer
	out := StoryboardText{
		LayerNo: layer.LayerNo, After: len(p.view.Layers), Font: t.font, Variant: t.variant,
		Color: [3]uint8{channel8(layer.Font[3]), channel8(layer.Font[4]), channel8(layer.Font[5])},
		Alpha: float32(min(max(layer.Font[6], 0), 255)) / 255, Glyphs: t.glyphs,
		Smooth: p.fonts.fonts[t.font].ttf != nil,
	}
	out.Angle, out.XAngle, out.YAngle, out.XShear = layer.Angle, layer.XAngle, layer.YAngle, layer.XShear
	out.FocalLength, out.Projection = layer.FocalLength, t.motion.projection
	if out.Smooth {
		// A TrueType font's is unscaled, in pixels of the screen (DrawTtf,
		// font.go:811/819, transformTextQuad, render.go:495-539). At the
		// reference screen height the game height is gameHeight and a game
		// pixel is ReferenceScreenHeight/gameHeight screen pixels, and a view
		// pixel is 1/localScale game pixels: ADR 048.
		out.FocalLength *= p.localScale * gameHeight / ReferenceScreenHeight
	} else {
		// A bitmap font's focal length is times the height scale (DrawText,
		// font.go:756 @ 54d4148a), as a sprite layer's is times the local
		// scale.
		out.FocalLength *= p.localScale
	}
	if w := layer.TextWindow; w != [4]int{} {
		out.Window = [4]float32{float32(w[0]), float32(w[1]), float32(w[2] - w[0]), float32(w[3] - w[1])}
		out.HasWindow = true
	}
	p.view.Texts = append(p.view.Texts, out)
}

func channel8(c int) uint8 { return uint8(min(max(c, 0), 255)) }

var layerIndexPattern = regexp.MustCompile(`\d+`)

// dialogueIndex is the number in a layer's key that orders layers of the same
// start time (parseLayerIndex, storyboard.go:741-749).
func dialogueIndex(key string) int {
	digits := layerIndexPattern.FindString(key)
	if digits == "" {
		return 1<<30 - 1
	}
	n := 0
	for _, d := range digits {
		n = n*10 + int(d-'0')
	}
	return n
}
