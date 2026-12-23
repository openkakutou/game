package lifebarhud

import (
	"image/color"
	"os"
	"strings"
	"testing"

	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/game/native/internal/game"
	"github.com/openkakutou/lifebar"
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
	got, err := LoadFace(faceFlow(t), 1, game.Remap{})
	if err != nil {
		t.Fatal(err)
	}
	if got.Size != [2]int{57, 103} || got.Axis != [2]int{25, 99} || len(got.Pixels) != 57*103 {
		t.Errorf("face = size %v axis %v, %d pixels; want 57x103, axis 25,99, 5871 pixels", got.Size, got.Axis, len(got.Pixels))
	}
}

func TestLoadFace_ReportsWhyThereIsNoFace(t *testing.T) {
	missing := faceFlow(t)
	missing.Lifebar = fullHUD(t)
	missing.Lifebar.Face[0].FaceSprite = lifebar.SpriteRef{Group: 9999}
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
		want     string
	}{
		{"sheet without a fighter", faceFlow(t), 2, "no fighter 2"},
		{"portrait out of range", faceFlow(t), 16, "no portrait 16"},
		{"negative portrait", faceFlow(t), -1, "no portrait -1"},
		{"no lifebar", noLifebar, 0, "no lifebar"},
		{"face.spr not named", noSpr, 0, "no face sprite"},
		{"sprite not in the sheet", missing, 0, ""},
		{"fighter sheet missing", noSheet, 0, ""},
	} {
		got, err := LoadFace(c.f, c.portrait, game.Remap{})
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

// The face is drawn again with the fighter's last remap (Ikemen GO's face
// step, fightscreen.go:1924-1927): a RemapPal of 1,1 to 1,2 shows the
// portrait in the second palette, a RemapPal of 1,1 to itself in the first.
func TestFaceRemap_FollowsTheFightersRemapOfItsPalette(t *testing.T) {
	f := twoPaletteMatch(t)
	f.Lifebar.Face[0].FaceSprite = lifebar.SpriteRef{Group: 0, Image: 0}
	var cache PaletteCache
	if got := cache.FaceRemap(f, 0); got != (game.Remap{}) {
		t.Fatalf("remap before any RemapPal = %+v, want none", got)
	}
	ctx := f.Match.FighterContext(0)
	ctx.PalRemaps = evaluator.PalRemaps(nil).AfterRemapPal([2]int{1, 1}, [2]int{1, 2})
	want := game.Remap{On: true, Group: 1, Item: 2}
	if got := cache.FaceRemap(f, 0); got != want {
		t.Fatalf("remap after 1,1 to 1,2 = %+v, want %+v", got, want)
	}
}

// A portrait remapped to the palette 1,2 of an SFF v1 sheet is drawn with the
// second .act, the plain one with the first.
func TestLoadFace_DrawsThePortraitInTheRemappedPalette(t *testing.T) {
	f := faceFlow(t)
	fighter := f.Fighters[0]
	fighter.SheetV1 = true
	fighter.Acts[0] = colourful(color.RGBA{R: 200, A: 255})
	fighter.Acts[1] = colourful(color.RGBA{G: 100, A: 255})
	plain, err := LoadFace(f, 0, game.Remap{})
	if err != nil {
		t.Fatal(err)
	}
	remapped, err := LoadFace(f, 0, game.Remap{On: true, Group: 1, Item: 2})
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
