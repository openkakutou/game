package core

import (
	"bytes"
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/openkakutou/game/native/internal/bmfont"
	"github.com/openkakutou/lifebar"
	"github.com/openkakutou/sff"
)

// lifebarReply is the "lifebar" value of a frame.
type lifebarReply struct {
	Sheet string   `json:"sheet"`
	Calls bool     `json:"calls"`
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
	equalNums(t, nums(lb.Ops[1]), 4, 10, 0, 0, 240) // p1's trailing fill, empty at full life
	equalNums(t, nums(lb.Ops[5]), 5)
	last := lb.Ops[len(lb.Ops)-3:]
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
	equalNums(t, nums(f.Lifebar.Ops[3]), 4, 42, 0, 96, 240)
}

func TestFrame_ShowsTheSampleLifebarWhileTheLifebarRowIsHighlighted(t *testing.T) {
	c := startedFlow(t)
	press(t, c, "confirm", "down", "down", "down", "down", "down", "down", "confirm") // Options
	press(t, c, "down", "down", "confirm")                                            // Appearance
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
	c, _ := matchOn(t, "stages/arena.def")
	font, err := bmfont.Load(os.DirFS("../../testdata/reference/fonts"), "num1.fnt")
	if err != nil {
		t.Fatal(err)
	}
	c.flow.flow.Lifebar.Fonts = map[int]*bmfont.Font{1: font}
	lifebarOf(t, c)
	got := c.LifebarGlyph(1, 0, '0')
	if got.Err != "" || got.Width != 9 || got.Height != 13 || len(got.Pixels) != 9*13*4 {
		t.Errorf("glyph 0 = %dx%d, %d bytes, err %q; want 9x13, 468 bytes", got.Width, got.Height, len(got.Pixels), got.Err)
	}
}

func TestLifebarGlyph_ReportsMissingOnes(t *testing.T) {
	c, _ := matchOn(t, "stages/arena.def")
	lifebarOf(t, c)
	if got := c.LifebarGlyph(7, 0, '0'); !strings.Contains(got.Err, "no lifebar font 7") || got.Pixels != nil {
		t.Errorf("unknown font: %+v, want an error", got)
	}
	font, err := bmfont.Load(os.DirFS("../../testdata/reference/fonts"), "num1.fnt")
	if err != nil {
		t.Fatal(err)
	}
	c.flow.flow.Lifebar.Fonts = map[int]*bmfont.Font{1: font}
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
	for _, side := range []int{-1, 2} {
		if got := c.LifebarFace(side); !strings.Contains(got.Err, "no fighter") {
			t.Errorf("LifebarFace(%d) = %+v, want no fighter", side, got)
		}
	}
	if got := New().LifebarFace(0); got.Err == "" {
		t.Error("LifebarFace before startFlow: want an error")
	}
}
