package lifebarhud

import (
	"image/color"
	"os"
	"strings"
	"testing"

	"github.com/openkakutou/character/cns"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/engine/v2/statemachine"
	"github.com/openkakutou/game/native/internal/game"
	"github.com/openkakutou/lifebar"
	"github.com/openkakutou/lifebar/view"
	"github.com/openkakutou/sff"
)

// faceFlow is a flow of the test content's two fighters under the full
// lifebar, whose face.spr names 0,0, the 57x103 sprite of both fighters' sheets
// with its axis at 25,99.
func faceFlow(t *testing.T) *game.Flow {
	t.Helper()
	sheet := &game.Fighter{SffPath: "chars/fighter/fighter.sff"}
	return &game.Flow{FS: os.DirFS(content), Lifebar: fullHUD(t), Fighters: [2]*game.Fighter{sheet, sheet}}
}

func TestLoadFace_ReturnsThePixelsSizeAndAxisOfTheFaceSprite(t *testing.T) {
	got, err := LoadFace(faceFlow(t), 1, FaceLook{})
	if err != nil {
		t.Fatal(err)
	}
	if got.Size != [2]int{57, 103} || got.Axis != [2]int{25, 99} || len(got.Pixels) != 57*103 {
		t.Errorf("face = size %v axis %v, %d pixels; want 57x103, axis 25,99, 5871 pixels", got.Size, got.Axis, len(got.Pixels))
	}
}

func TestLoadFace_ReportsWhyThereIsNoFace(t *testing.T) {
	noSheet := faceFlow(t)
	noSheet.Fighters[0] = &game.Fighter{SffPath: "chars/gone/gone.sff"}
	noSpr := faceFlow(t)
	noSpr.Lifebar = plainHUD(t) // lifebars/default names no face.spr
	noLifebar := faceFlow(t)
	noLifebar.Lifebar = nil
	for _, c := range []struct {
		name     string
		f        *game.Flow
		portrait int
		look     FaceLook
		want     string
	}{
		{"sheet without a fighter", faceFlow(t), 2, FaceLook{}, "no fighter 2"},
		{"portrait out of range", faceFlow(t), 16, FaceLook{}, "no portrait 16"},
		{"negative portrait", faceFlow(t), -1, FaceLook{}, "no portrait -1"},
		{"no lifebar", noLifebar, 0, FaceLook{}, "no lifebar"},
		{"face.spr not named", noSpr, 0, FaceLook{}, "no face sprite"},
		{"sprite not in the sheet", faceFlow(t), 0, FaceLook{Sprite: lifebar.SpriteRef{Group: 9999}}, ""},
		{"fighter sheet missing", noSheet, 0, FaceLook{}, ""},
	} {
		got, err := LoadFace(c.f, c.portrait, c.look)
		if err == nil || got.Pixels != nil {
			t.Errorf("%s: got %+v, err %v; want an error", c.name, got, err)
			continue
		}
		if !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: error %q, want it to hold %q", c.name, err, c.want)
		}
	}
}

// colourful is a palette whose colours are all c.
func colourful(c color.RGBA) *sff.Palette {
	var p sff.Palette
	for i := range p {
		p[i] = c
	}
	return &p
}

// A fighter of an SFF v1 sheet with the palettes 1 (red) and 2 (green).
func twoPaletteMatch(t *testing.T) *game.Flow {
	t.Helper()
	f := actionMatch(t)
	for _, fighter := range f.Fighters {
		fighter.Acts[0] = colourful(color.RGBA{R: 200, A: 255})
		fighter.Acts[1] = colourful(color.RGBA{G: 100, A: 255})
	}
	return f
}

func opaque(px []color.RGBA) color.RGBA {
	for _, p := range px {
		if p.A == 255 {
			return p
		}
	}
	return color.RGBA{}
}

// The face is drawn again with the sprite its fighter shows in place of
// face.spr and with its last remap of the palettes (FightScreenFace.step,
// v1.0.0, fightscreen.go:1801-1819).
func TestFaceLook_FollowsTheFightersRemaps(t *testing.T) {
	f := twoPaletteMatch(t)
	f.Lifebar.Face[0].FaceSprite = lifebar.SpriteRef{Group: 0, Image: 0}
	f.Lifebar.Face[0].Teammate.FaceSprite = lifebar.SpriteRef{Group: 0, Image: 0}
	var cache PaletteCache
	wantLook := func(when string, portrait int, want FaceLook) {
		t.Helper()
		if got := cache.FaceLook(f, portrait); got != want {
			t.Errorf("%s: %+v, want %+v", when, got, want)
		}
	}
	named := lifebar.SpriteRef{Group: 0, Image: 0}
	wantLook("before any remap", 0, FaceLook{Sprite: named})
	ctx := f.Match.FighterContext(0)
	ctx.PalRemaps = evaluator.PalRemaps(nil).AfterRemapPal([2]int{1, 1}, [2]int{1, 2})
	second := game.Remap{On: true, Group: 1, Item: 2}
	wantLook("RemapPal 1,1 to 1,2", 0, FaceLook{Sprite: named, Palette: second})
	ctx.SpriteRemaps = ctx.SpriteRemaps.With([2]int{0, 0}, [2]int{9999, 5})
	wantLook("RemapSprite to a sprite the sheet lacks", 0, FaceLook{Sprite: lifebar.SpriteRef{Group: 9999, Image: 5}})
	wantLook("the face of a teammate", view.Portrait(0, true), FaceLook{Sprite: named})
	wantLook("no portrait", 99, FaceLook{Sprite: lifebar.SpriteRef{Group: -1}})
}

// The second member of a Turns side fights in the slot of the first, with a portrait of its own: that one follows its
// remaps, the first one's no longer does.
func TestFaceLook_FollowsTheMemberOfATurnsSideOnTheField(t *testing.T) {
	f := teamOfTwoMatch(t, turns2, game.LoadTurnsFighter, 3)
	knockOutTheFirst(t, f.Match)
	if got := f.Match.SheetOf(0); got != 2 {
		t.Fatalf("slot 0 shows the sheet %d, want that of the second member, 2", got)
	}
	ctx := f.Match.FighterContext(0)
	ctx.SpriteRemaps = ctx.SpriteRemaps.With([2]int{0, 0}, [2]int{9, 9})
	var cache PaletteCache
	for portrait, want := range map[int]lifebar.SpriteRef{2: {Group: 9, Image: 9}, 0: {}, view.Portrait(0, true): {}, view.Portrait(2, true): {}} {
		if got := cache.FaceLook(f, portrait).Sprite; got != want {
			t.Errorf("portrait %d shows %v, want %v", portrait, got, want)
		}
	}
}

// knockOutTheFirst has the enemy take the life of the first member of side 1, and the next round begin.
func knockOutTheFirst(t *testing.T, m *game.Match) {
	t.Helper()
	deadly := cns.Controller{Type: "LifeAdd", Parameters: map[string]string{"value": "-9999", "absolute": "1"}}
	for range 5000 {
		if m.RoundEnded() {
			if err := m.NextRound(); err != nil {
				t.Fatal(err)
			}
			return
		}
		if _, err := statemachine.ApplyController(deadly, m.FighterContext(0), nil); err != nil {
			t.Fatal(err)
		}
		if err := m.Step([2]input.TickInput{}); err != nil {
			t.Fatal(err)
		}
	}
	t.Fatal("the round does not end")
}

// A portrait remapped to the palette 1,2 of an SFF v1 sheet is drawn with the
// second .act, the plain one with the first.
func TestLoadFace_DrawsThePortraitInTheRemappedPalette(t *testing.T) {
	f := faceFlow(t)
	fighter := f.Fighters[0]
	fighter.SheetV1 = true
	fighter.Acts[0] = colourful(color.RGBA{R: 200, A: 255})
	fighter.Acts[1] = colourful(color.RGBA{G: 100, A: 255})
	plain, err := LoadFace(f, 0, FaceLook{})
	if err != nil {
		t.Fatal(err)
	}
	remapped, err := LoadFace(f, 0, FaceLook{Palette: game.Remap{On: true, Group: 1, Item: 2}})
	if err != nil {
		t.Fatal(err)
	}
	if got := opaque(plain.Pixels); got.R != 200 || got.G != 0 {
		t.Errorf("portrait in its own palette = %+v, want the red one", got)
	}
	if got := opaque(remapped.Pixels); got.R != 0 || got.G != 100 {
		t.Errorf("portrait remapped to 1,2 = %+v, want the green one", got)
	}
}
