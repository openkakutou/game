package game

import (
	"bytes"
	"log"
	"os"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/openkakutou/character"
	"github.com/openkakutou/character/storyboard"
	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/game/native/internal/bmfont"
	"golang.org/x/image/font/gofont/goregular"
)

// Expected values are worked out from Ikemen GO's source (storyboard.go and
// font.go @ 54d4148a, cited at each test), and from glyph advances read off
// the font, not from the player.

const testFontDef = "[Def]\nType = truetype\nSize = 20,20\nSpacing = 0,2\nOffset = 0,0\nFile = Font.ttf\n"

// textFS is a content tree holding a TrueType font (Go Regular, 20 px).
func textFS() fstest.MapFS {
	return fstest.MapFS{"Font.def": {Data: []byte(testFontDef)}, "Font.ttf": {Data: goregular.TTF}}
}

// textLayerOf is a layer showing text with font 0, left aligned, white.
func textLayerOf(key, text string, start int) storyboard.Layer {
	l := sbSprite(-1)
	l.Key, l.Text, l.StartTime = key, text, start
	l.Font = [8]int{0, 0, 1, 255, 255, 255, 255, -1}
	l.TextDelay, l.TextWrap, l.LayerNo = 2, "w", 2
	return l
}

func textStoryboard(fsys fstest.MapFS, scene storyboard.Scene) *StoryboardPlayer {
	def := storyboard.SceneDef{Fonts: []storyboard.Font{{Number: 0, File: "Font.def", Height: -1}}}
	file := sbFile(def, nil, scene)
	return NewStoryboardPlayer(file, character.StoryboardFiles{}, fsys, func(n int) int { return 0 })
}

func tickN(p *StoryboardPlayer, n int) {
	for range n {
		p.Tick()
	}
}

// StepTypewriter (font.go:1381-1420): a character on the first step and every
// int(delay) steps after; a delay of 0 or less shows everything at once; an
// empty text is done.
func TestStepTypewriter_TypesACharacterEveryDelayTicks(t *testing.T) {
	cases := []struct {
		delay float32
		want  []int
	}{
		{1, []int{1, 2, 3, 4, 5, 5}},
		{2, []int{1, 1, 2, 2, 3, 3}},
		{2.5, []int{1, 1, 2, 2, 3, 3}},
		{0, []int{5, 5, 5, 5, 5, 5}},
		{-1, []int{5, 5, 5, 5, 5, 5}},
	}
	for _, c := range cases {
		l := &textLayer{runes: 5}
		var got []int
		for range c.want {
			l.stepTypewriter(c.delay)
			got = append(got, l.typed)
		}
		if !slices.Equal(got, c.want) {
			t.Errorf("delay %v typed %v, want %v", c.delay, got, c.want)
		}
	}
	empty := &textLayer{}
	empty.stepTypewriter(3)
	if empty.typed != 0 || !empty.full {
		t.Errorf("an empty text is typed = %d, full = %v; want 0, true", empty.typed, empty.full)
	}
}

func TestStepTypewriter_StaysFullOnceTheTextIsTyped(t *testing.T) {
	l := &textLayer{runes: 2}
	for range 6 {
		l.stepTypewriter(1)
	}
	if l.typed != 2 || !l.full {
		t.Errorf("typed %d full %v, want 2 true", l.typed, l.full)
	}
}

func TestTextWrapMode_NoneWordsAndCharacters(t *testing.T) {
	cases := map[string][2]bool{"": {false, false}, "0": {false, false}, "n": {false, false}, "No": {false, false}, "w": {true, false}, "word": {true, false}, " C ": {true, true}, "1": {true, false}}
	for mode, want := range cases {
		wrap, chars := textWrapMode(mode)
		if wrap != want[0] || chars != want[1] {
			t.Errorf("mode %q = %v, %v; want %v", mode, wrap, chars, want)
		}
	}
}

// advance is the width a string takes at 20 px by the advances of its glyphs.
func advance(t *testing.T, s string) int {
	t.Helper()
	f, err := bmfont.LoadTrueType(textFS(), "Font.def", -1, nil)
	if err != nil {
		t.Fatal(err)
	}
	w := 0
	for _, r := range s {
		w += f.Glyph(20, r).Advance >> 6
	}
	return w
}

// wrapped is the text a layer shows, typed characters in, for a textwindow of
// width room.
func wrapped(t *testing.T, text, mode string, room, typed int) string {
	t.Helper()
	l := textLayerOf("layer0", text, 0)
	l.TextWrap = mode
	l.TextWindow = [4]int{0, 0, room, 100}
	p := textStoryboard(textFS(), sbScene(100, l))
	tl := p.texts[0][0]
	tl.typed = typed
	p.wrapText(tl, p.fontOf(tl))
	return string(tl.shown)
}

// getLineLength and wrapText (font.go:1105-1138 and 1301-1379): a word that
// does not fit goes to the next line, with the spaces before it dropped.
func TestWrapText_BreaksBetweenWordsWhenTheNextWordDoesNotFit(t *testing.T) {
	room := advance(t, "WWW WWW") + 1
	if got := wrapped(t, "WWW WWW WWW", "w", room, 11); got != "WWW WWW\nWWW" {
		t.Errorf("wrapped = %q", got)
	}
	if got := wrapped(t, "WWW WWW WWW", "w", room-2, 11); got != "WWW\nWWW\nWWW" {
		t.Errorf("a window one pixel short of two words: %q", got)
	}
}

func TestWrapText_ALongWordIsNotBrokenButByCharacterWrap(t *testing.T) {
	room := advance(t, "WW") + 1
	if got := wrapped(t, "WWWWW WW", "w", room, 8); got != "WWWWW\nWW" {
		t.Errorf("word wrap kept the word whole? %q", got)
	}
	if got := wrapped(t, "WWWWW", "c", room, 5); got != "WW\nWW\nW" {
		t.Errorf("character wrap = %q", got)
	}
}

// With no wrap the text is cut at the typed length, a "\n" stays as written for
// draw to decode, and a backslash before a pending n is held back
// (font.go:1262-1275).
func TestWrapText_WithoutWrapCutsAtTheTypedLengthAndHoldsBackAPendingEscape(t *testing.T) {
	if got := wrapped(t, `AB\nCD`, "n", 1000, 3); got != "AB" {
		t.Errorf("cut inside the escape = %q, want AB", got)
	}
	if got := wrapped(t, `AB\nCD`, "n", 1000, 4); got != `AB\n` {
		t.Errorf("cut after the escape = %q", got)
	}
	if got := wrapped(t, "AB", "n", 1000, 0); got != "" {
		t.Errorf("nothing typed shows %q", got)
	}
}

// An escaped "\n" or a real one is a line break that costs the typing of its
// characters (font.go:1186-1200 and 1316-1330).
func TestWrapText_AnExplicitBreakIsTypedLikeCharacters(t *testing.T) {
	if got := wrapped(t, `AB\nCD`, "w", 1000, 3); got != "AB" {
		t.Errorf("break half typed: %q", got)
	}
	if got := wrapped(t, `AB\nCD`, "w", 1000, 5); got != "AB\nC" {
		t.Errorf("after the break: %q", got)
	}
	if got := wrapped(t, "AB\nCD", "w", 1000, 4); got != "AB\nC" {
		t.Errorf("real break: %q", got)
	}
}

// Spaces before a wrapped word are typed but not shown (font.go:1341-1352); a
// space typed when the word's line starts does show, from the flush after
// the loop (font.go:1367-1371), and spaces at the end of the text stay.
func TestWrapText_SpacesBeforeAWrappedWordAreTypedButHidden(t *testing.T) {
	room := advance(t, "WW") + 1
	if got := wrapped(t, "WW  WW", "w", room, 3); got != "WW\n " {
		t.Errorf("typing the spaces: %q", got)
	}
	if got := wrapped(t, "WW  WW", "w", room, 5); got != "WW\nW" {
		t.Errorf("after the spaces: %q", got)
	}
	if got := wrapped(t, "WW  ", "w", room, 4); got != "WW  " {
		t.Errorf("trailing spaces: %q", got)
	}
}

func TestWrapText_AlignmentChangesTheRoomALineHas(t *testing.T) {
	cases := []struct {
		align, x, want int
	}{
		{1, 30, 70},  // round(right - x), font.go:1129-1130
		{0, 30, 60},  // min(x-left, right-x)*2
		{0, 80, 40},  // the right side is the nearer
		{-1, 30, 30}, // round(x - left)
	}
	for _, c := range cases {
		l := textLayerOf("layer0", "A", 0)
		l.Font[2], l.Offset[0], l.TextWindow = c.align, float32(c.x), [4]int{0, 0, 100, 10}
		tl := textStoryboard(textFS(), sbScene(10, l)).texts[0][0]
		if got := tl.lineLength(); got != c.want {
			t.Errorf("align %d at x %d: %d, want %d", c.align, c.x, got, c.want)
		}
	}
}

// Typing starts on the first tick the next counter is in the layer's window
// and shows a character every textdelay ticks (storyboard.go:1010-1023).
func TestStoryboardText_TypesItsGlyphsOneDelayAtATime(t *testing.T) {
	l := textLayerOf("layer0", "ABC", 0)
	l.TextDelay = 2
	p := textStoryboard(textFS(), sbScene(100, l))
	var counts []int
	for range 6 {
		p.Tick()
		counts = append(counts, len(p.View().Texts[0].Glyphs))
	}
	if want := []int{1, 1, 2, 2, 3, 3}; !slices.Equal(counts, want) {
		t.Errorf("glyphs after each tick = %v, want %v", counts, want)
	}
}

func TestStoryboardText_ShowsEverythingAtOnceWithoutADelay(t *testing.T) {
	l := textLayerOf("layer0", "ABC", 0)
	l.TextDelay = 0
	p := textStoryboard(textFS(), sbScene(100, l))
	p.Tick()
	if got := len(p.View().Texts[0].Glyphs); got != 3 {
		t.Errorf("glyphs = %d, want 3", got)
	}
}

// A layer starting at 5 types from the tick whose next counter is 5 and shows
// from counter 5 (storyboard.go:1010-1015 and 1104-1109).
func TestStoryboardText_ShowsOnlyInItsTimeWindow(t *testing.T) {
	l := textLayerOf("layer0", "AB", 5)
	l.EndTime = 8
	p := textStoryboard(textFS(), sbScene(100, l))
	var shown []bool
	for range 10 {
		p.Tick()
		shown = append(shown, len(p.View().Texts) > 0)
	}
	// After tick n the counter is n: shown for counters 5, 6, 7.
	want := []bool{false, false, false, false, true, true, true, false, false, false}
	if !slices.Equal(shown, want) {
		t.Errorf("shown = %v, want %v", shown, want)
	}
}

// The layer's offset plus layerall.pos is the baseline of the first line; a
// glyph's image sits at x + bearingH and y - (height - bearingV)
// (font_gl33.go:299-312); lines are Size+Spacing apart (font.go:1540).
func TestStoryboardText_PlacesGlyphsFromTheBaselineAndLinesApart(t *testing.T) {
	l := textLayerOf("layer0", `A\nA`, 0)
	l.TextDelay, l.Offset = 0, [2]float32{10, 20}
	scene := sbScene(100, l)
	scene.LayerAllPos = [2]float32{5, 7}
	p := textStoryboard(textFS(), scene)
	p.Tick()
	f, _ := bmfont.LoadTrueType(textFS(), "Font.def", -1, nil)
	a := f.Glyph(20, 'A')
	got := p.View().Texts[0].Glyphs
	if len(got) != 2 {
		t.Fatalf("glyphs = %v", got)
	}
	x, y := float32(15+a.BearingH), float32(27-(a.H-a.BearingV))
	if got[0].X != x || got[0].Y != y || got[0].W != float32(a.W) || got[0].H != float32(a.H) {
		t.Errorf("first glyph %+v, want x %v y %v %dx%d", got[0], x, y, a.W, a.H)
	}
	// Size 20 + spacing 2 below the first line.
	if got[1].Y != y+22 {
		t.Errorf("second line at %v, want %v", got[1].Y, y+22)
	}
}

// In a 640x480 storyboard a game pixel is two of its own: the text keeps the
// font's pixel size at the layer's scale in view pixels (TextSprite.SetLocalcoord,
// font.go:930-941).
func TestStoryboardText_KeepsTheFontSizeInTheStoryboardsOwnPixels(t *testing.T) {
	l := textLayerOf("layer0", "A", 0)
	l.TextDelay, l.Offset = 0, [2]float32{40, 100}
	file := textStoryboard(textFS(), sbScene(100, l))
	file.File.Storyboard.Info.Localcoord = [2]int{640, 480}
	p := NewStoryboardPlayer(file.File, character.StoryboardFiles{}, textFS(), func(int) int { return 0 })
	p.Tick()
	f, _ := bmfont.LoadTrueType(textFS(), "Font.def", -1, nil)
	a := f.Glyph(20, 'A')
	got := p.View().Texts[0]
	if got.Variant != 20 {
		t.Errorf("raster size %d, want 20", got.Variant)
	}
	g := got.Glyphs[0]
	if g.X != float32(40+a.BearingH) || g.Y != float32(100-(a.H-a.BearingV)) || g.W != float32(a.W) {
		t.Errorf("glyph %+v, want x %d y %d w %d", g, 40+a.BearingH, 100-(a.H-a.BearingV), a.W)
	}
}

// SetColor(font[3..6]) after reset (storyboard.go:720-722).
func TestStoryboardText_TakesItsColorAndAlphaFromTheFontTuple(t *testing.T) {
	l := textLayerOf("layer0", "A", 0)
	l.Font = [8]int{0, 0, 1, 255, 128, 0, 51, -1}
	p := textStoryboard(textFS(), sbScene(100, l))
	p.Tick()
	got := p.View().Texts[0]
	if got.Color != [3]uint8{255, 128, 0} || got.Alpha != 0.2 || got.Font != 0 {
		t.Errorf("text = %+v", got)
	}
}

func TestStoryboardText_TheTextWindowCutsItAndRidesTheOp(t *testing.T) {
	l := textLayerOf("layer0", "A", 0)
	l.TextWindow = [4]int{10, 20, 110, 70}
	p := textStoryboard(textFS(), sbScene(100, l))
	p.Tick()
	got := p.View().Texts[0]
	if !got.HasWindow || got.Window != [4]float32{10, 20, 100, 50} {
		t.Errorf("window %v %v, want 10,20,100,50", got.HasWindow, got.Window)
	}
}

func TestStoryboardText_ADrawnTextFollowsItsOwnLayersSprite(t *testing.T) {
	sprite := sbSprite(10)
	sprite.LayerNo = 2
	text := textLayerOf("layer1", "A", 0)
	other := sbSprite(11)
	p := textStoryboard(textFS(), sbScene(100, sprite, text, other))
	p.Tick()
	if got := p.View().Texts[0].After; got != 1 {
		t.Errorf("text draws after %d sprite layers, want 1", got)
	}
}

// Cursor of the skip: the layers are walked by start time, then by the number
// of their key (buildDialogueQueue, storyboard.go:734-780).
func TestDialogue_IsOrderedByStartTimeThenLayerNumber(t *testing.T) {
	scene := sbScene(1000,
		textLayerOf("layer10", "A", 10),
		textLayerOf("layer2", "B", 10),
		textLayerOf("layer0", "C", 30),
		textLayerOf("layer1", "D", 5),
	)
	p := textStoryboard(textFS(), scene)
	p.Tick()
	// layer1 (5), layer2 (10), layer10 (10), layer0 (30): indices 3, 1, 0, 2.
	if want := []int{3, 1, 0, 2}; !slices.Equal(p.dialogue, want) {
		t.Errorf("dialogue = %v, want %v", p.dialogue, want)
	}
}

func TestDialogue_LeavesOutLayersWithoutText(t *testing.T) {
	p := textStoryboard(textFS(), sbScene(1000, sbSprite(1), textLayerOf("layer1", "A", 0)))
	p.Tick()
	if want := []int{1}; !slices.Equal(p.dialogue, want) {
		t.Errorf("dialogue = %v, want %v", p.dialogue, want)
	}
}

func skipTick(p *StoryboardPlayer) {
	p.PressButton("s")
	p.Tick()
}

// A skip before the layer starts brings the scene to the tick before its
// start; a second finishes its typing; a third moves on and, with nothing
// left, advances the scene (storyboard.go:882-910).
func TestDialogue_SkipBringsTheLayerInFinishesItThenAdvancesTheScene(t *testing.T) {
	l := textLayerOf("layer0", "ABCDEFGH", 50)
	l.TextDelay = 100
	scene := sbScene(1000, l)
	file := sbFile(storyboard.SceneDef{Fonts: []storyboard.Font{{Number: 0, File: "Font.def", Height: -1}}}, nil, scene, sbScene(1000, sbSprite(7)))
	p := NewStoryboardPlayer(file, character.StoryboardFiles{}, textFS(), func(int) int { return 0 })
	p.Tick()
	skipTick(p)
	// The counter was set to 49, then incremented by the step: the layer shows.
	if p.counter != 50 || len(p.View().Texts) != 1 || len(p.View().Texts[0].Glyphs) != 1 {
		t.Fatalf("after the first skip: counter %d, texts %d", p.counter, len(p.View().Texts))
	}
	skipTick(p)
	if got := len(p.View().Texts[0].Glyphs); got != 8 {
		t.Fatalf("after the second skip: %d glyphs, want all 8", got)
	}
	if p.scene != 0 {
		t.Fatalf("the scene advanced at the second skip")
	}
	skipTick(p)
	if p.scene != 1 {
		t.Errorf("after the third skip the scene is %d, want 1", p.scene)
	}
}

// The cursor moves to the next layer, brought to its start, and a layer whose
// window is over is passed (syncDialoguePosToTime, storyboard.go:782-800).
func TestDialogue_SkipWalksTheLayersInOrder(t *testing.T) {
	first := textLayerOf("layer1", "AB", 20)
	second := textLayerOf("layer0", "CD", 60)
	first.TextDelay, second.TextDelay = 100, 100
	p := textStoryboard(textFS(), sbScene(1000, first, second))
	p.Tick()
	skipTick(p) // brings layer1 in
	skipTick(p) // finishes layer1
	if p.counter != 21 {
		t.Fatalf("counter = %d, want 21", p.counter)
	}
	skipTick(p) // layer1 is typed: on to layer0, brought to its start
	if p.counter != 60 || p.dialoguePos != 1 {
		t.Errorf("counter %d, cursor %d; want 60, 1", p.counter, p.dialoguePos)
	}
}

func TestDialogue_ALayerWhoseWindowIsOverIsPassedBySkip(t *testing.T) {
	over := textLayerOf("layer0", "AB", 0)
	over.EndTime = 5
	next := textLayerOf("layer1", "CD", 40)
	p := textStoryboard(textFS(), sbScene(1000, over, next))
	tickN(p, 10)
	skipTick(p)
	if p.dialoguePos != 1 || p.counter != 40 {
		t.Errorf("cursor %d counter %d, want 1 and 40", p.dialoguePos, p.counter)
	}
}

func TestDialogue_WaitForLoadingIgnoresSkip(t *testing.T) {
	l := textLayerOf("layer0", "AB", 50)
	def := storyboard.SceneDef{WaitForLoading: true, Fonts: []storyboard.Font{{Number: 0, File: "Font.def", Height: -1}}}
	p := NewStoryboardPlayer(sbFile(def, nil, sbScene(1000, l)), character.StoryboardFiles{}, textFS(), func(int) int { return 0 })
	p.Tick()
	skipTick(p)
	if p.counter > 5 {
		t.Errorf("the counter jumped to %d", p.counter)
	}
}

func captureLog(t *testing.T) *bytes.Buffer {
	t.Helper()
	var buf bytes.Buffer
	log.SetOutput(&buf)
	t.Cleanup(func() { log.SetOutput(log.Writer()) })
	return &buf
}

// A font that is missing, unreadable or not declared plays the layer without
// its text, logged once, and the dialogue still counts the layer.
func TestStoryboardText_AFontThatCannotLoadLeavesTheLayerWithoutTextAndLogsOnce(t *testing.T) {
	cases := map[string]struct {
		fsys  fstest.MapFS
		fonts []storyboard.Font
	}{
		"file missing":  {fstest.MapFS{}, []storyboard.Font{{Number: 0, File: "Font.def", Height: -1}}},
		"ttf missing":   {fstest.MapFS{"Font.def": {Data: []byte(testFontDef)}}, []storyboard.Font{{Number: 0, File: "Font.def", Height: -1}}},
		"not declared":  {textFS(), nil},
		"other number":  {textFS(), []storyboard.Font{{Number: 3, File: "Font.def", Height: -1}}},
		"not a ttf def": {fstest.MapFS{"Font.def": {Data: []byte(testFontDef)}, "Font.ttf": {Data: []byte("x")}}, []storyboard.Font{{Number: 0, File: "Font.def", Height: -1}}},
	}
	for name, c := range cases {
		buf := captureLog(t)
		a, b := textLayerOf("layer0", "AB", 0), textLayerOf("layer1", "CD", 0)
		a.TextDelay, b.TextDelay = 100, 100
		file := sbFile(storyboard.SceneDef{Fonts: c.fonts}, nil, sbScene(1000, a, b), sbScene(1000, sbSprite(7)))
		p := NewStoryboardPlayer(file, character.StoryboardFiles{}, c.fsys, func(int) int { return 0 })
		tickN(p, 5)
		if len(p.View().Texts) != 0 {
			t.Errorf("%s: a text is drawn", name)
		}
		if n := strings.Count(buf.String(), "\n"); n != 1 {
			t.Errorf("%s: %d log lines, want 1: %q", name, n, buf.String())
		}
		// The scene and the skip still work: two presses a layer, then the scene ends.
		for range 4 {
			skipTick(p)
		}
		if p.scene != 1 {
			t.Errorf("%s: scene %d after skips, want 1", name, p.scene)
		}
	}
}

// A tick of a typing scene allocates nothing once the glyphs are rasterized
// and the buffers have grown.
func TestStoryboardText_TypingAllocatesNothingPerTick(t *testing.T) {
	l := textLayerOf("layer0", strings.Repeat("Hello wide world ", 8), 0)
	l.TextDelay, l.TextWindow = 1, [4]int{0, 0, 200, 200}
	p := textStoryboard(textFS(), sbScene(100000, l))
	tl := p.texts[0][0]
	retype := func() { tl.typed, tl.full, tl.delay, tl.wrapped = 0, false, 0, -1 }
	tickN(p, 200)
	retype()
	if allocs := testing.AllocsPerRun(100, func() { p.Tick() }); allocs != 0 {
		t.Errorf("a typing tick allocates %v times", allocs)
	}
}

func TestStoryboardFontFiles_NamesTheFileOfAMountedDef(t *testing.T) {
	file := sbFile(storyboard.SceneDef{Fonts: []storyboard.Font{{Number: 0, File: "Font.def"}}}, nil)
	got := StoryboardFontFiles(textFS(), file)
	if !slices.Contains(got, "Font.ttf") {
		t.Errorf("files = %v, want Font.ttf", got)
	}
	if got := StoryboardFontFiles(fstest.MapFS{}, file); len(got) != 0 {
		t.Errorf("without the def: %v", got)
	}
}

// A font is found with SearchFile's order (storyboard.go:628-647 LoadFile with "font/",
// common.go:646-756 @ 54d4148a): beside the storyboard, at the content root,
// in data/, each in the folder itself then its font/ folder, whatever the case
// of the names; the file its .def names is searched from the .def's folder,
// then the root and data/ (LoadFntTtf, util_desktop.go:34-37).
func TestStoryboardFonts_AreFoundInTheFolderOrderOfSearchFile(t *testing.T) {
	layer := textLayerOf("layer0", "A", 0)
	cases := map[string]fstest.MapFS{
		"def in font/ beside the storyboard": {"font/Font.def": {Data: []byte(testFontDef)}, "font/Font.ttf": {Data: goregular.TTF}},
		"def in data/ font/":                 {"data/font/Font.def": {Data: []byte(testFontDef)}, "data/font/Font.ttf": {Data: goregular.TTF}},
		"other case of def and ttf":          {"font.DEF": {Data: []byte(testFontDef)}, "FONT.ttf": {Data: goregular.TTF}},
		"ttf at the root, def in data/":      {"data/Font.def": {Data: []byte(testFontDef)}, "Font.ttf": {Data: goregular.TTF}},
		"ttf in the font/ of the def":        {"data/Font.def": {Data: []byte(testFontDef)}, "data/font/Font.ttf": {Data: goregular.TTF}},
	}
	for name, fsys := range cases {
		p := textStoryboard(fsys, sbScene(100, layer))
		p.Tick()
		if len(p.View().Texts) != 1 {
			t.Errorf("%s: no text", name)
		}
	}
}

// The folder of the storyboard comes before the content root: the first .def
// found is the one used (SearchFile tries each root's folder first).
func TestStoryboardFonts_TheFirstDefFoundWins(t *testing.T) {
	small := strings.Replace(testFontDef, "Size = 20,20", "Size = 10,10", 1)
	fsys := textFS()
	fsys["font/Font.def"] = &fstest.MapFile{Data: []byte(small)}
	fsys["font/Font.ttf"] = &fstest.MapFile{Data: goregular.TTF}
	p := textStoryboard(fsys, sbScene(100, textLayerOf("layer0", "A", 0)))
	p.Tick()
	// The storyboard sits at the content root: "Font.def" there is tried before "font/Font.def".
	if got := p.View().Texts[0].Variant; got != 20 {
		t.Errorf("raster size %d, want 20 from the def in the storyboard's own folder", got)
	}
}

// An inline font, "layerN.font = file.def,...", is loaded as the storyboard's
// own font, once for each file and height (resolveInlineFonts and
// ensureFontIndex, iniutils.go:3141-3230).
func inlineLayer(key, file string, height int) storyboard.Layer {
	l := textLayerOf(key, "A", 0)
	l.Font[0], l.Font[7], l.FontFile = -1, height, file
	return l
}

func TestStoryboardFonts_ALayerNamingItsOwnFontFileShowsText(t *testing.T) {
	file := sbFile(storyboard.SceneDef{}, nil, sbScene(100, inlineLayer("layer0", "Font.def", -1)))
	p := NewStoryboardPlayer(file, character.StoryboardFiles{}, textFS(), func(int) int { return 0 })
	p.Tick()
	if len(p.View().Texts) != 1 || p.View().Texts[0].Variant != 20 {
		t.Errorf("texts = %+v, want one at the def's size 20", p.View().Texts)
	}
}

func TestStoryboardFonts_InlineLayersShareAFontOfTheSameFileAndHeight(t *testing.T) {
	scene := sbScene(100, inlineLayer("layer0", "Font.def", -1), inlineLayer("layer1", "font.def", -1), inlineLayer("layer2", "Font.def", 30))
	p := NewStoryboardPlayer(sbFile(storyboard.SceneDef{}, nil, scene), character.StoryboardFiles{}, textFS(), func(int) int { return 0 })
	p.Tick()
	if len(p.fonts.fonts) != 2 {
		t.Fatalf("%d fonts, want 2 (heights -1 and 30)", len(p.fonts.fonts))
	}
	texts := p.View().Texts
	if len(texts) != 3 || texts[0].Font != texts[1].Font || texts[0].Font == texts[2].Font || texts[2].Variant != 30 {
		t.Errorf("texts = %+v", texts)
	}
}

func TestStoryboardFonts_AnInlineFontThatCannotLoadPlaysWithoutTextAndLogsOnce(t *testing.T) {
	buf := captureLog(t)
	scene := sbScene(100, inlineLayer("layer0", "Nope.def", -1), inlineLayer("layer1", "Nope.def", -1))
	p := NewStoryboardPlayer(sbFile(storyboard.SceneDef{}, nil, scene), character.StoryboardFiles{}, fstest.MapFS{}, func(int) int { return 0 })
	tickN(p, 3)
	if len(p.View().Texts) != 0 {
		t.Error("a text is drawn")
	}
	if n := strings.Count(buf.String(), "\n"); n != 1 {
		t.Errorf("%d log lines, want 1: %q", n, buf.String())
	}
}

// The probe asks for each place the .def and the file it names may be.
func TestStoryboardFontFiles_AsksForEveryPlaceTheFontFileMayBe(t *testing.T) {
	file := sbFile(storyboard.SceneDef{Fonts: []storyboard.Font{{Number: 0, File: "Font.def"}}}, nil)
	file.Dir = "story"
	fsys := fstest.MapFS{"story/font/Font.def": {Data: []byte(testFontDef)}}
	got := StoryboardFontFiles(fsys, file)
	for _, want := range []string{"story/font/Font.ttf", "story/font/font/Font.ttf", "Font.ttf", "font/Font.ttf", "data/Font.ttf", "data/font/Font.ttf"} {
		if !slices.Contains(got, want) {
			t.Errorf("files = %v, want %q", got, want)
		}
	}
	if slices.Contains(got, "story/Font.ttf") {
		t.Errorf("files = %v: the .def is in story/font/, the font file is not asked for in story/", got)
	}
}

// A bitmap font draws at the layer's x and y scales apart and adds the layer's
// textspacing x between glyphs (Fnt.DrawText, font.go:654-762 @ 54d4148a); its
// glyphs are filtered nearest. num1.fnt: size 9,13, spacing 1,1, no offset.
func TestStoryboardText_ABitmapFontScalesEachAxisAndAddsTheTextSpacing(t *testing.T) {
	fsys := fstest.MapFS{}
	data, err := os.ReadFile("../../testdata/reference/fonts/num1.fnt")
	if err != nil {
		t.Fatal(err)
	}
	fsys["num1.fnt"] = &fstest.MapFile{Data: data}
	l := textLayerOf("layer0", "10", 0)
	l.TextDelay, l.Offset, l.Scale, l.TextSpacing = 0, [2]float32{50, 80}, [2]float32{2, 3}, [2]float32{2, 0}
	def := storyboard.SceneDef{Fonts: []storyboard.Font{{Number: 0, File: "num1.fnt", Height: -1}}}
	p := NewStoryboardPlayer(sbFile(def, nil, sbScene(100, l)), character.StoryboardFiles{}, fsys, func(int) int { return 0 })
	p.Tick()
	text := p.View().Texts[0]
	if text.Smooth || text.Variant != 0 || len(text.Glyphs) != 2 {
		t.Fatalf("text = %+v", text)
	}
	a, b := text.Glyphs[0], text.Glyphs[1]
	if a.W != 18 || a.H != 39 || a.X != 50 || a.Y != 80-36 {
		t.Errorf("first glyph %+v, want 18x39 at 50,44", a)
	}
	if b.X-a.X != 18+2*(1+2) {
		t.Errorf("glyphs %v apart, want 24 (width 9*2, spacing 1 plus 2, times 2)", b.X-a.X)
	}
}

func TestStoryboardText_ATrueTypeTextIsSmooth(t *testing.T) {
	p := textStoryboard(textFS(), sbScene(100, textLayerOf("layer0", "A", 0)))
	p.Tick()
	if !p.View().Texts[0].Smooth {
		t.Error("a TrueType text is not smooth")
	}
}

// firstX is the x of the first glyph of the text layer after each of n ticks.
func firstX(p *StoryboardPlayer, n int) []float32 {
	var xs []float32
	for range n {
		p.Tick()
		xs = append(xs, p.View().Texts[0].Glyphs[0].X)
	}
	return xs
}

// TextSprite.Update steps updateVel when the next counter is in the layer's
// window (storyboard.go:1022-1023, font.go:1424-1492), and the text is drawn
// at x + vel (font.go:1556-1557): with velocity 2 the text has moved 2 after
// the first tick, 4 after the second.
func TestStoryboardText_MovesByItsVelocityEachTick(t *testing.T) {
	still := textStoryboard(textFS(), sbScene(100, textLayerOf("layer0", "A", 0)))
	still.Tick()
	x0 := still.View().Texts[0].Glyphs[0].X
	l := textLayerOf("layer0", "A", 0)
	l.Velocity, l.Friction = [2]float32{2, 0}, [2]float32{1, 1}
	got := firstX(textStoryboard(textFS(), sbScene(100, l)), 3)
	if want := []float32{x0 + 2, x0 + 4, x0 + 6}; !slices.Equal(got, want) {
		t.Errorf("x = %v, want %v", got, want)
	}
}

// updateVel: vel += xvel, then xvel = xvel*friction + accel, and a speed under
// 0.1 stops when the friction is under 1 (font.go:1424-1470): accel 1 from
// rest gives vel 0, 1, 3; friction 0.5 from 4 gives 4, 6, 7.
func TestStoryboardText_AcceleratesAndSlowsAsUpdateVelSays(t *testing.T) {
	ref := textStoryboard(textFS(), sbScene(100, textLayerOf("layer0", "A", 0)))
	ref.Tick()
	x0 := ref.View().Texts[0].Glyphs[0].X
	cases := []struct {
		velocity, accel, friction [2]float32
		want                      []float32
	}{
		{[2]float32{0, 0}, [2]float32{1, 0}, [2]float32{1, 1}, []float32{0, 1, 3}},
		{[2]float32{4, 0}, [2]float32{0, 0}, [2]float32{0.5, 1}, []float32{4, 6, 7}},
	}
	for _, c := range cases {
		l := textLayerOf("layer0", "A", 0)
		l.Velocity, l.Accel, l.Friction = c.velocity, c.accel, c.friction
		got := firstX(textStoryboard(textFS(), sbScene(100, l)), 3)
		for i := range got {
			if got[i] != x0+c.want[i] {
				t.Errorf("accel %v friction %v: x = %v, want shifts %v from %v", c.accel, c.friction, got, c.want, x0)
				break
			}
		}
	}
}

func TestStoryboardText_OnlyMovesWhileItsWindowIsOpen(t *testing.T) {
	l := textLayerOf("layer0", "A", 3)
	l.Velocity, l.Friction = [2]float32{5, 0}, [2]float32{1, 1}
	p := textStoryboard(textFS(), sbScene(100, l))
	tickN(p, 2)
	// Counter 3 is the first shown; its first update came in the tick before.
	p.Tick()
	x3 := p.View().Texts[0].Glyphs[0].X
	p.Tick()
	if got := p.View().Texts[0].Glyphs[0].X; got != x3+5 {
		t.Errorf("x moved %v in a tick, want 5", got-x3)
	}
}

// DrawTtf is told where the text's line starts, the pivot of its turn
// (font.go:786-812), and draw shifts the line by the shear of the font's y
// offset: x - xshear*offset.y*yscl with xshear = -layer.xshear (font.go:1549-
// 1552). Font.def Offset 0,10 and xshear 0.5 move the line right by 5.
func TestStoryboardText_ShearShiftsTheLineByTheFontsYOffsetAndKeepsItsPivot(t *testing.T) {
	fsys := fstest.MapFS{"Font.def": {Data: []byte(strings.Replace(testFontDef, "Offset = 0,0", "Offset = 0,10", 1))}, "Font.ttf": {Data: goregular.TTF}}
	plain := textLayerOf("layer0", "A", 0)
	plain.Offset = [2]float32{100, 50}
	sheared := plain
	sheared.XShear, sheared.Angle, sheared.FocalLength = 0.5, 30, 1000
	a := textStoryboard(fsys, sbScene(100, plain))
	b := textStoryboard(fsys, sbScene(100, sheared))
	a.Tick()
	b.Tick()
	ga, gb := a.View().Texts[0].Glyphs[0], b.View().Texts[0].Glyphs[0]
	if gb.X-ga.X != 5 || gb.Y != ga.Y {
		t.Errorf("sheared glyph at %v,%v from %v,%v, want 5 to the right", gb.X, gb.Y, ga.X, ga.Y)
	}
	// The pivot is the line start before its alignment and the glyph's bearing.
	if gb.Pivot != [2]float32{105, 50} || ga.Pivot != [2]float32{100, 50} {
		t.Errorf("pivots %v and %v, want 105,50 and 100,50", gb.Pivot, ga.Pivot)
	}
	text := b.View().Texts[0]
	// The 320x240 view: a TrueType focal length of 1000 is 1000*240/720 view pixels.
	if text.Angle != 30 || text.XShear != 0.5 || text.FocalLength < 333.33 || text.FocalLength > 333.34 {
		t.Errorf("text transform = %v %v %v, want 30 0.5 333.33", text.Angle, text.XShear, text.FocalLength)
	}
}

// A font that cannot load is logged once for one play of a storyboard, with a
// message that says what is missing (decision I12).
func TestStoryboardText_ANamedFileThatIsMissingIsReportedByName(t *testing.T) {
	buf := captureLog(t)
	// The .def is there, the .ttf it names is not.
	fsys := fstest.MapFS{"chars/x/Font.def": {Data: []byte(testFontDef)}}
	file := sbFile(storyboard.SceneDef{Fonts: []storyboard.Font{{Number: 0, File: "Font.def", Height: -1}}}, nil,
		sbScene(100, textLayerOf("layer0", "A", 0)))
	file.Dir = "chars/x"
	NewStoryboardPlayer(file, character.StoryboardFiles{}, fsys, func(int) int { return 0 })
	if got := buf.String(); !strings.Contains(got, "Font.ttf not found") || strings.Contains(got, "open :") {
		t.Errorf("log = %q, want a line saying Font.ttf is not found", got)
	}
}

func TestIntro_AMissingFontIsLoggedOnceForOnePlay(t *testing.T) {
	buf := captureLog(t)
	file := sbFile(storyboard.SceneDef{Fonts: []storyboard.Font{{Number: 0, File: "Font.def", Height: -1}}}, nil,
		sbScene(3, textLayerOf("layer0", "A", 0)))
	f := arcadeWithStoryboards(t, map[string][2]*character.StoryboardFile{arcadeChars[0].DefPath: {file, nil}})
	f.FS = fstest.MapFS{"Font.def": {Data: []byte(testFontDef)}}
	pick(f, 0)
	for range 5 {
		f.Tick([2]input.TickInput{})
	}
	if n := strings.Count(buf.String(), "\n"); n != 1 {
		t.Errorf("%d log lines, want 1: %q", n, buf.String())
	}
}

// offsetFontFS holds num1.fnt (size 9,13, spacing 1,1, glyphs 9 wide with no
// axis) with its Offset set to 3,5.
func offsetFontFS(t *testing.T) fstest.MapFS {
	data, err := os.ReadFile("../../testdata/reference/fonts/num1.fnt")
	if err != nil {
		t.Fatal(err)
	}
	data = bytes.Replace(data, []byte("Offset = 0,0"), []byte("Offset = 3,5"), 1)
	return fstest.MapFS{"num1.fnt": {Data: data}}
}

// bitmapAt640 plays at tick 1 a one-glyph "1" of the offset font in a 640x480
// storyboard (a game pixel is 2 view pixels): layer offset 100,200 is game
// 50,100, and a layer scale of 2 is 1 in game pixels.
func bitmapAt640(t *testing.T, edit func(*storyboard.Layer)) StoryboardText {
	l := textLayerOf("layer0", "1", 0)
	l.TextDelay, l.Offset, l.Scale = 0, [2]float32{100, 200}, [2]float32{2, 2}
	edit(&l)
	def := storyboard.SceneDef{Fonts: []storyboard.Font{{Number: 0, File: "num1.fnt", Height: -1}}}
	file := sbFile(def, nil, sbScene(100, l))
	file.Storyboard.Info.Localcoord = [2]int{640, 480}
	p := NewStoryboardPlayer(file, character.StoryboardFiles{}, offsetFontFS(t), func(int) int { return 0 })
	p.Tick()
	return p.View().Texts[0]
}

// A sheared bitmap line starts right by -xshear*offset.y*yscl (xsoffset,
// font.go:1549-1552 @ 54d4148a), the font's y offset 5, then DrawText adds
// offset.x*xscl (font.go:675): x = 50 + 0.5*5 + 3 = 55.5 game, 111 view;
// y = 100 + (5-13+1) = 93 game, 186 view.
func TestStoryboardText_ABitmapShearShiftsTheLineByTheFontsYOffset(t *testing.T) {
	text := bitmapAt640(t, func(l *storyboard.Layer) { l.XShear = 0.5 })
	g := text.Glyphs[0]
	if g.X != 111 || g.Y != 186 || g.W != 18 || g.H != 26 {
		t.Errorf("glyph %+v, want 18x26 at 111,186", g)
	}
}

// A turned bitmap line is from a pivot at the line's start with the font
// offset (x += offset.x*xscl, y += (offset.y-size.y+1)*yscl, font.go:675-676,
// rcx, rcy at 678-679): 50+3 = 53, 100-7 = 93 game, 106,186 view; its glyph is
// then |xscl|*offset.x = 3, |yscl|*offset.y = 5 from the pivot (font.go:
// 692-693): 6,10 in view pixels.
func TestStoryboardText_ATurnedBitmapLineStartsAtTheOffsetPivotPlusTheOffsetAgain(t *testing.T) {
	text := bitmapAt640(t, func(l *storyboard.Layer) { l.Angle, l.FocalLength = 30, 1000 })
	g := text.Glyphs[0]
	if g.Pivot != [2]float32{106, 186} || g.X != 112 || g.Y != 196 || g.W != 18 || g.H != 26 {
		t.Errorf("glyph %+v, want 18x26 at 112,196 about 106,186", g)
	}
}

// With a negative y scale of -1 game pixels the pivot is at y = 100 +
// (5-13+1)*-1 = 107 game, 214 view, and the glyph's box is on the other side
// of the pivot: 5 game pixels above it, 204 view, with a negative height
// (rp.ys < 0 negates the glyph's y, render.go:896-905 @ 54d4148a).
func TestStoryboardText_ATurnedBitmapLineWithANegativeYScaleHangsFromItsPivot(t *testing.T) {
	text := bitmapAt640(t, func(l *storyboard.Layer) { l.Angle, l.Scale[1] = 30, -2 })
	g := text.Glyphs[0]
	if g.Pivot != [2]float32{106, 214} || g.X != 112 || g.Y != 204 || g.W != 18 || g.H != -26 {
		t.Errorf("glyph %+v, want 18x-26 at 112,204 about 106,214", g)
	}
}

// A bitmap text's focal length is multiplied by the height scale (DrawText,
// fLength*sys.heightScale, font.go:756 @ 54d4148a), as a sprite layer's is by
// its localScale (2 here).
func TestStoryboardText_ABitmapFocalLengthFollowsTheLocalScale(t *testing.T) {
	bitmap := bitmapAt640(t, func(l *storyboard.Layer) { l.Angle, l.FocalLength = 30, 1000 })
	if bitmap.FocalLength != 2000 {
		t.Errorf("bitmap focal length %v, want 1000 times the local scale 2", bitmap.FocalLength)
	}
}

// A TrueType text's focal length is in the pixels of Ikemen GO's screen, 720
// high by default (DrawTtf passes it unscaled, font.go:811/819, to
// transformTextQuad, which works in scrrect pixels, render.go:495-539 @
// 54d4148a). At 720 high the game height is 240 and a game pixel is 3 screen
// pixels, and a view pixel is 320/v game pixels, v the localcoord width
// clamped to 4:3 (SetLocalcoord, font.go:934-938), so the focal length is
// f*v/960 view pixels (ADR 048): 640x480 gives 1000*640/960 = 666.67,
// 320x240 gives 2048*320/960 = 682.67, and 320x480 (v clamped to 320) gives
// 1000*320/960 = 333.33.
func TestStoryboardText_ATrueTypeFocalLengthIsInPixelsOfA720HighScreen(t *testing.T) {
	cases := []struct {
		localcoord [2]int
		focal      float32
		want       float32
	}{
		{[2]int{640, 480}, 1000, 666.667},
		{[2]int{320, 240}, 2048, 682.667},
		{[2]int{320, 480}, 1000, 333.333},
	}
	for _, c := range cases {
		l := textLayerOf("layer0", "A", 0)
		l.Angle, l.FocalLength = 30, c.focal
		file := textStoryboard(textFS(), sbScene(100, l)).File
		file.Storyboard.Info.Localcoord = c.localcoord
		p := NewStoryboardPlayer(file, character.StoryboardFiles{}, textFS(), func(int) int { return 0 })
		p.Tick()
		got := p.View().Texts[0].FocalLength
		if d := got - c.want; d > 0.01 || d < -0.01 {
			t.Errorf("localcoord %v: TrueType focal length %v, want %v", c.localcoord, got, c.want)
		}
	}
}

// An unturned bitmap line with a negative x scale of -1 game pixels (a layer
// scale of -2) stays in reading order, each glyph mirrored: the line starts at
// x = 50 + 3*-1 = 47, y = 93 game; "1" then "0" are at 0 and 9+1 = 10 game
// pixels from it, to the right (DrawText font.go:683-690, RenderSprite
// render.go:896-905 @ 54d4148a): 94 and 114 view, 18 wide mirrored.
func TestStoryboardText_AnUnturnedBitmapLineWithANegativeXScaleReadsInOrder(t *testing.T) {
	text := bitmapAt640(t, func(l *storyboard.Layer) { l.Text, l.Scale[0] = "10", -2 })
	if len(text.Glyphs) != 2 {
		t.Fatalf("glyphs = %+v", text.Glyphs)
	}
	a, b := text.Glyphs[0], text.Glyphs[1]
	if a.Rune != '1' || b.Rune != '0' || a.X != 94 || b.X != 114 || a.W != -18 || b.W != -18 || a.Y != 186 {
		t.Errorf("glyphs %+v %+v, want 1 then 0 at 94 and 114, 18 wide mirrored, y 186", a, b)
	}
}
