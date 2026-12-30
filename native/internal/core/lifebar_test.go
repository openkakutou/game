package core

import (
	"bytes"
	"encoding/json"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/game/native/internal/game"
	"github.com/openkakutou/game/native/internal/lifebarhud"
	"github.com/openkakutou/lifebar"
	"github.com/openkakutou/sff"
)

// lifebarReply is the "lifebar" value of a frame.
type lifebarReply struct {
	Sheet string   `json:"sheet"`
	Calls bool     `json:"calls"`
	Faces []int    `json:"faces"`
	Ops   [][]any  `json:"ops"`
	Texts []string `json:"texts"`
}

func lifebarOf(t *testing.T, c *Core) *lifebarReply {
	t.Helper()
	var f struct {
		Lifebar *lifebarReply `json:"lifebar"`
	}
	if err := json.Unmarshal([]byte(c.Frame(`{}`)), &f); err != nil {
		t.Fatal(err)
	}
	return f.Lifebar
}

func nums(op []any) []float64 {
	out := make([]float64, len(op))
	for i, v := range op {
		out[i] = v.(float64)
	}
	return out
}

func equalNums(t *testing.T, got []float64, want ...float64) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("got %v, want %v", got, want)
		}
	}
}

// The fixture lifebar (lifebars/default of the test content) puts its life bar
// background, sprite 1,0 (132x12), at 8,8 in a 320x240 view, and names the
// fighters in the built-in font, the first at 8,35.
func TestFrame_CarriesTheLifebarOfAMatch(t *testing.T) {
	c, _ := matchOn(t, "stages/arena.def")
	lb := lifebarOf(t, c)
	if lb == nil {
		t.Fatal("lifebar is null in a match")
	}
	if lb.Sheet != "lifebars/default/fight.sff" || lb.Calls {
		t.Errorf("sheet %q, calls %v; want lifebars/default/fight.sff, false", lb.Sheet, lb.Calls)
	}
	equalNums(t, nums(lb.Ops[0]), 0, 1, 0, 8, 8, 132, 12, 0)
	equalNums(t, nums(lb.Ops[1]), 4, 10, 0, 0, 240) // p1's red fill, empty at full life
	equalNums(t, nums(lb.Ops[2]), 4, 10, 0, 0, 240) // p1's trailing fill, empty at full life
	equalNums(t, nums(lb.Ops[6]), 5)
	// The round's first tick is under the fade in: a fill over everything, last.
	equalNums(t, nums(lb.Ops[len(lb.Ops)-1]), 11, 0, 0, 320, 240, 0, 0, 0, 255)
	last := lb.Ops[len(lb.Ops)-4 : len(lb.Ops)-1]
	equalNums(t, nums(last[0]), 3, 0, 8, 35)
	equalNums(t, nums(last[2]), 3, 2, 154, 15)
	if strings.Join(lb.Texts, "|") != "fighter|fighter|99" {
		t.Errorf("texts = %q, want both names (the fighter picked twice) and the timer", lb.Texts)
	}
}

func TestFrame_CarriesNoLifebarOutsideAMatch(t *testing.T) {
	c := startedFlow(t)
	if lb := lifebarOf(t, c); lb != nil {
		t.Errorf("lifebar on the title = %+v, want null", lb)
	}
}

func TestFrame_CarriesNoLifebarWhenTheFlowHidesThem(t *testing.T) {
	c, _ := matchOn(t, "stages/arena.def")
	c.flow.flow.HideLifebars = true
	if lb := lifebarOf(t, c); lb != nil {
		t.Errorf("lifebar with HideLifebars = %+v, want null", lb)
	}
}

func TestFrame_CarriesNoLifebarWhenNoneIsInstalled(t *testing.T) {
	c, _ := matchOn(t, "stages/arena.def")
	c.flow.flow.Lifebar = nil
	if lb := lifebarOf(t, c); lb != nil {
		t.Errorf("lifebar without an installed one = %+v, want null", lb)
	}
}

func TestFrame_CarriesTheLifebarMeterDrainingWithLife(t *testing.T) {
	c, _ := matchOn(t, "stages/arena.def")
	lifebarOf(t, c)
	c.flow.flow.Match.State.Fighters[0].Health = 500 // half of 1000
	var f struct {
		Lifebar *lifebarReply `json:"lifebar"`
	}
	if err := json.Unmarshal([]byte(c.Frame(`{"elapsedMs":16.7}`)), &f); err != nil { // one tick
		t.Fatal(err)
	}
	// One tick eases the front fill halfway to the new life: 1 -> 0.75 of its
	// 128 px range, the bar draining leftward, so it keeps 96 px from x=10+32.
	equalNums(t, nums(f.Lifebar.Ops[4]), 4, 42, 0, 96, 240)
}

// The page's picture is 640x480 here: the front fill is cut at one of its pixels. At 0.746 of its 128 px range, 190.98 of
// them, it keeps 191, half a pixel of the view.
func TestFrame_CutsTheBarsAtThePixelsOfThePage(t *testing.T) {
	c, _ := matchOn(t, "stages/arena.def")
	lifebarOf(t, c)
	c.flow.flow.Match.State.Fighters[0].Health = 492
	var f struct {
		Lifebar *lifebarReply `json:"lifebar"`
	}
	if err := json.Unmarshal([]byte(c.Frame(`{"elapsedMs":16.7}`)), &f); err != nil { // one tick
		t.Fatal(err)
	}
	equalNums(t, nums(f.Lifebar.Ops[4]), 4, 42.5, 0, 95.5, 240)
}

func TestFrame_ShowsTheSampleLifebarWhileTheLifebarRowIsHighlighted(t *testing.T) {
	c := startedFlow(t)
	enterEntry(t, c, "options")            // Options
	press(t, c, "down", "down", "confirm") // Appearance
	if lb := lifebarOf(t, c); lb != nil {
		t.Fatalf("lifebar on the screenpack row = %+v, want null", lb)
	}
	press(t, c, "down") // the Lifebar row
	lb := lifebarOf(t, c)
	if lb == nil {
		t.Fatal("no sample lifebar on the Lifebar row")
	}
	// The sample is shifted 120 px down: the life bar background lands at 8,128.
	equalNums(t, nums(lb.Ops[0]), 0, 1, 0, 8, 128, 132, 12, 0)
	if strings.Join(lb.Texts, "|") != "Player 1|Player 2|99" {
		t.Errorf("texts = %q, want the sample's", lb.Texts)
	}
}

func TestLifebarGlyph_DecodesAGlyphOfTheLifebarFont(t *testing.T) {
	c := matchOnFullLifebar(t) // its font 1 is num1.fnt
	lifebarOf(t, c)
	got := c.LifebarGlyph(1, 0, '0')
	if got.Err != "" || got.Width != 9 || got.Height != 13 || len(got.Pixels) != 9*13*4 {
		t.Errorf("glyph 0 = %dx%d, %d bytes, err %q; want 9x13, 468 bytes", got.Width, got.Height, len(got.Pixels), got.Err)
	}
}

func TestLifebarGlyph_ReportsMissingOnes(t *testing.T) {
	c := matchOnFullLifebar(t)
	lifebarOf(t, c)
	if got := c.LifebarGlyph(7, 0, '0'); !strings.Contains(got.Err, "no glyph") || got.Pixels != nil {
		t.Errorf("unknown font: %+v, want an error", got)
	}
	if got := c.LifebarGlyph(1, 0, 'Z'); !strings.Contains(got.Err, "no glyph") {
		t.Errorf("unknown rune: %+v, want an error", got)
	}
	if got := New().LifebarGlyph(1, 0, '0'); got.Err == "" {
		t.Error("LifebarGlyph before startFlow: want an error")
	}
	if got := startedFlow(t).LifebarGlyph(1, 0, '0'); got.Err == "" {
		t.Error("LifebarGlyph with no lifebar shown: want an error")
	}
}

func TestLifebarFace_DecodesTheSpriteTheLifebarNames(t *testing.T) {
	c, _ := matchOn(t, "stages/arena.def")
	data, err := os.ReadFile("../../testdata/content/chars/fighter/fighter.sff")
	if err != nil {
		t.Fatal(err)
	}
	groups, err := sff.Load(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	sp := groups[0].Sprites[0] // the first sprite of the sheet, header sizes
	c.flow.flow.Lifebar.Face[0].FaceSprite = lifebar.SpriteRef{Group: sp.Group, Image: sp.Image}
	got := c.LifebarFace(0)
	if got.Err != "" || got.Width != sp.Width || got.Height != sp.Height || len(got.Pixels) != sp.Width*sp.Height*4 {
		t.Errorf("face = %dx%d, %d bytes, err %q; want %dx%d", got.Width, got.Height, len(got.Pixels), got.Err, sp.Width, sp.Height)
	}
	lifebarOf(t, c)
}

func TestLifebarFace_ReportsMissingOnes(t *testing.T) {
	c, _ := matchOn(t, "stages/arena.def")
	if got := c.LifebarFace(0); !strings.Contains(got.Err, "no face sprite") {
		t.Errorf("a lifebar without face.spr: %+v, want an error", got)
	}
	c.flow.flow.Lifebar.Face[1].FaceSprite = lifebar.SpriteRef{Group: 9999, Image: 9999}
	if got := c.LifebarFace(1); got.Err == "" || got.Pixels != nil {
		t.Errorf("a fighter without the sprite: %+v, want an error", got)
	}
	for portrait, want := range map[int]string{-1: "no portrait", 2: "no fighter", 16: "no portrait"} {
		if got := c.LifebarFace(portrait); !strings.Contains(got.Err, want) {
			t.Errorf("LifebarFace(%d) = %+v, want %q", portrait, got, want)
		}
	}
	if got := New().LifebarFace(0); got.Err == "" {
		t.Error("LifebarFace before startFlow: want an error")
	}
}

// matchOnFullLifebar is a match whose lifebar is lifebars/full of the test
// content, chosen as the appearance setting does (config/appearance.json), the
// lifebar that carries every kind of element.
func matchOnFullLifebar(t *testing.T) *Core { return matchOnFullLifebarAt(t, "stages/arena.def") }

func matchOnFullLifebarAt(t *testing.T, stageDef string) *Core {
	t.Helper()
	c := loaded(t)
	if got := decode(t, c.Mount("config/appearance.json", []byte(`{"screenpack":"default","lifebar":"full"}`))); got["ok"] != true {
		t.Fatalf("mount appearance: %v", got)
	}
	c, _ = matchOnMounted(t, c, stageDef)
	return c
}

// opsOfCode are the ops of the frame that start with code.
func opsOfCode(lb *lifebarReply, code float64) [][]float64 {
	var out [][]float64
	for _, op := range lb.Ops {
		if op[0].(float64) == code {
			out = append(out, nums(op))
		}
	}
	return out
}

// One match frame of the full lifebar carries all six op kinds, each with the
// field order the web reads. Values are derived from fight.def and the sheets
// at scale 1: the face sprite of the characters (0,0: 57x103, axis 25,99) at
// the p1 [Face] pos 30,110 lands at 30-25,110-99; the timer "99" is centered at
// 160,22 in num1.fnt (9x13 glyphs, 1 px spacing, top 12 above the baseline),
// its first glyph at 160-19/2.
func TestFrame_CarriesEveryOpKindWithTheFieldOrderTheWebReads(t *testing.T) {
	lb := lifebarOf(t, matchOnFullLifebar(t))
	if lb == nil {
		t.Fatal("lifebar is null in a match")
	}
	if lb.Sheet != "lifebars/full/fight.sff" || !lb.Calls {
		t.Errorf("sheet %q, calls %v; want lifebars/full/fight.sff, true", lb.Sheet, lb.Calls)
	}
	for code, name := range []string{"sprite", "face", "glyph", "text", "clip", "noclip"} {
		if len(opsOfCode(lb, float64(code))) == 0 {
			t.Errorf("no %s op (code %d) in the frame", name, code)
		}
	}
	faces := opsOfCode(lb, 1)
	equalNums(t, faces[0], 1, 0, 5, 11, 57, 103, 0)
	equalNums(t, faces[1], 1, 1, 265, 11, 57, 103, 0)
	glyphs := opsOfCode(lb, 2)
	equalNums(t, glyphs[0], 2, 1, 0, 57, 150.5, 10, 9, 13)
	equalNums(t, glyphs[1], 2, 1, 0, 57, 160.5, 10, 9, 13)
}

// The frame tells, for each portrait, the palette its fighter's last remap
// draws it with (1 + group * 65536 + item), 0 for its own, so the page draws a
// portrait again when it changes.
func TestFrame_TellsEachPortraitsRemappedPalette(t *testing.T) {
	c := matchOnFullLifebar(t)
	match := c.flow.flow.Match
	fighter := c.flow.flow.Fighters[0]
	var first, second sff.Palette
	fighter.Acts[0], fighter.Acts[1] = &first, &second
	c.flow.palettes = lifebarhud.PaletteCache{} // the frames of matchOn read the sheet before the palettes were set
	if lb := lifebarOf(t, c); len(lb.Faces) != 16 || lb.Faces[0] != 0 {
		t.Fatalf("faces before a remap = %v, want 16 zeros", lb.Faces)
	}
	match.FighterContext(0).PalRemaps = evaluator.PalRemaps(nil).AfterRemapPal([2]int{1, 1}, [2]int{1, 2})
	lb := lifebarOf(t, c)
	if lb.Faces[0] != 1+1*65536+2 || lb.Faces[1] != 0 {
		t.Errorf("faces after 1,1 to 1,2 on fighter 0 = %v, want [65539 0 ...]", lb.Faces)
	}
}

// A remap to the palette 0,0 is a remap: its key is not the key of no remap.
func TestFaceKey_ARemapToPaletteZeroIsNotNoRemap(t *testing.T) {
	none := faceKey(game.Remap{})
	zero := faceKey(game.Remap{On: true})
	other := faceKey(game.Remap{On: true, Group: 1, Item: 2})
	if none != 0 || zero == none || zero == other || other != 1+65536+2 {
		t.Errorf("keys none %d, palette 0,0 %d, palette 1,2 %d; want 0, a different one, 65539", none, zero, other)
	}
}

// textsUntil plays c, one tick a frame, with player 1's button a pressed every
// other frame when it attacks, until a frame shows text; it returns that
// frame's lifebar.
func textsUntil(t *testing.T, c *Core, attacks bool, text string) []string {
	t.Helper()
	for i := range 3000 {
		req := `{"elapsedMs":16.7}`
		if attacks && i%2 == 0 {
			req = `{"elapsedMs":16.7,"p1":{"buttons":{"a":true}}}`
		}
		var f struct {
			Lifebar *lifebarReply `json:"lifebar"`
		}
		if err := json.Unmarshal([]byte(c.Frame(req)), &f); err != nil {
			t.Fatal(err)
		}
		if f.Lifebar != nil && slices.Contains(f.Lifebar.Texts, text) {
			return f.Lifebar.Texts
		}
	}
	t.Fatalf("no frame shows %q", text)
	return nil
}

// The page gets the call that ends a round and how it was won, as the lifebar
// says it: a KO with no life lost, a time over with a lead, a draw.
func TestFrame_CarriesTheCallsThatEndARound(t *testing.T) {
	inFight := func(t *testing.T) *Core {
		c := matchOnFullLifebarAt(t, "stages/close.def")
		for range 300 {
			if c.flow.flow.Match.RoundState() == 2 {
				return c
			}
			frame(t, c, `{"elapsedMs":16.7}`)
		}
		t.Fatal("the fight does not start")
		return nil
	}
	t.Run("a perfect KO", func(t *testing.T) {
		c := inFight(t)
		c.flow.flow.Match.State.Fighters[1].Health = 1
		textsUntil(t, c, true, "K.O.")
		got := textsUntil(t, c, false, "fighter wins")
		if !slices.Contains(got, "normal") || !slices.Contains(got, "perfect") {
			t.Errorf("texts %q, want the win's, normal and perfect", got)
		}
	})
	t.Run("a time over with a lead", func(t *testing.T) {
		c := inFight(t)
		m := c.flow.flow.Match
		m.State.RoundTimer = 5
		m.State.Fighters[0].Health = 50
		m.State.Fighters[1].Health = 20
		textsUntil(t, c, false, "Time over")
		got := textsUntil(t, c, false, "fighter wins")
		if !slices.Contains(got, "time") || !slices.Contains(got, "clutch") {
			t.Errorf("texts %q, want the win's, time and clutch", got)
		}
	})
	t.Run("a draw", func(t *testing.T) {
		c := inFight(t)
		c.flow.flow.Match.State.RoundTimer = 5
		textsUntil(t, c, false, "Time over")
		got := textsUntil(t, c, false, "Draw game")
		if slices.Contains(got, "time") || slices.Contains(got, "fighter wins") {
			t.Errorf("texts %q, want no win", got)
		}
	})
}
