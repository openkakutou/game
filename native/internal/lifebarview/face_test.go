package lifebarview

import (
	"os"
	"strings"
	"testing"

	"github.com/openkakutou/game/native/internal/game"
	"github.com/openkakutou/lifebar"
)

// faceFlow is a flow of the test content's two fighters under the full
// lifebar, whose face.spr names 0,0, the 57x103 sprite of both fighters' sheets
// with its axis at 25,99.
func faceFlow(t *testing.T) *game.Flow {
	t.Helper()
	sheet := &game.Fighter{SffPath: "chars/fighter/fighter.sff"}
	return &game.Flow{FS: os.DirFS(content), Lifebar: fullView(t).hud, Fighters: [2]*game.Fighter{sheet, sheet}}
}

func TestLoadFace_ReturnsThePixelsSizeAndAxisOfTheFaceSprite(t *testing.T) {
	got, err := LoadFace(faceFlow(t), 1)
	if err != nil {
		t.Fatal(err)
	}
	if got.Size != [2]int{57, 103} || got.Axis != [2]int{25, 99} || len(got.Pixels) != 57*103 {
		t.Errorf("face = size %v axis %v, %d pixels; want 57x103, axis 25,99, 5871 pixels", got.Size, got.Axis, len(got.Pixels))
	}
}

func TestLoadFace_ReportsWhyThereIsNoFace(t *testing.T) {
	missing := faceFlow(t)
	missing.Lifebar = fullView(t).hud
	missing.Lifebar.Face[0].FaceSprite = lifebar.SpriteRef{Group: 9999}
	noSheet := faceFlow(t)
	noSheet.Fighters[0] = &game.Fighter{SffPath: "chars/gone/gone.sff"}
	noSpr := faceFlow(t)
	noSpr.Lifebar = fixtureHUD(t) // lifebars/default names no face.spr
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
		got, err := LoadFace(c.f, c.portrait)
		if err == nil || got.Pixels != nil {
			t.Errorf("%s: got %+v, err %v; want an error", c.name, got, err)
			continue
		}
		if !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: error %q, want it to hold %q", c.name, err, c.want)
		}
	}
}
