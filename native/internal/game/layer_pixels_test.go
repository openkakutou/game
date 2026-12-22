package game

import (
	"bytes"
	"image/color"
	"reflect"
	"testing"

	"github.com/openkakutou/sff"
)

// A palette whose colour 0 is (7, 8, 9) and colour 5 is (10, 0, 0).
func unmaskedV1Sheet(t *testing.T) *bytes.Reader {
	t.Helper()
	palette := make([]byte, 768)
	palette[0], palette[1], palette[2] = 7, 8, 9
	palette[15], palette[16], palette[17] = 10, 0, 0
	pcx, err := sff.EncodePCX(&sff.PCXImage{Width: 2, Height: 1, Pixels: []byte{0, 5}})
	if err != nil {
		t.Fatal(err)
	}
	sprites := []sff.V1WriteSprite{{Group: 0, Image: 0, PixelData: pcx, Palette: palette}}
	var buf bytes.Buffer
	if err := sff.SerializeV1(&buf, [4]byte{1, 0, 0, 1}, true, sprites); err != nil {
		t.Fatal(err)
	}
	return bytes.NewReader(buf.Bytes())
}

func unmaskedV2Sheet(t *testing.T) *bytes.Reader {
	t.Helper()
	data := make([]byte, 256*4)
	data[0], data[1], data[2], data[3] = 7, 8, 9, 0
	data[5*4], data[5*4+1], data[5*4+2], data[5*4+3] = 10, 0, 0, 255
	banks := []sff.V2WritePalette{{Group: 1, Number: 1, ColorCount: 256, ColorData: data}}
	sprites := []sff.V2WriteSprite{{
		Group: 0, Image: 0, Width: 2, Height: 1, Format: sff.V2FormatRaw, ColorDepth: 8,
		PaletteIndex: 0, PixelData: []byte{0, 5},
	}}
	var buf bytes.Buffer
	if err := sff.SerializeV2(&buf, [4]byte{0, 1, 0, 2}, sprites, banks); err != nil {
		t.Fatal(err)
	}
	return bytes.NewReader(buf.Bytes())
}

// Ikemen GO draws a layer with mask -1 opaque, palette index 0 in its own
// colour (sprite_lib.frag.glsl:126-133 @ 54d4148a); the plain decoding gives
// that index (0, 0, 0, 0).
func TestUnmaskedSpritePixels_KeepsThePaletteColourOfIndexZeroOpaque(t *testing.T) {
	want := []color.RGBA{{R: 7, G: 8, B: 9, A: 255}, {R: 10, A: 255}}
	for name, sheet := range map[string]*bytes.Reader{"SFF v1": unmaskedV1Sheet(t), "SFF v2": unmaskedV2Sheet(t)} {
		got, w, h, err := UnmaskedSpritePixels(sheet, 0, 0)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if w != 2 || h != 1 || !reflect.DeepEqual(got, want) {
			t.Errorf("%s: got %dx%d %v, want 2x1 %v", name, w, h, got, want)
		}
	}
}

func TestUnmaskedSpritePixels_ReportsAMissingSprite(t *testing.T) {
	if _, _, _, err := UnmaskedSpritePixels(unmaskedV1Sheet(t), 9, 9); err == nil {
		t.Error("a sprite the sheet lacks gave no error")
	}
}
