// Package testchar builds characters for tests out of the reference kfm, with
// sprite sheets and palettes of the tests' own.
package testchar

import (
	"bytes"
	"os"
	"path"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/openkakutou/character"
	"github.com/openkakutou/sff"
)

// Def is the .def of the character V1Kfm builds.
const Def = "chars/kfm/kfm.def"

// ActColours are the colours of palette index 5 in the two .act files of
// V1Kfm: pal1 is red, pal2 is green.
var ActColours = [2][3]byte{{200, 0, 0}, {0, 200, 0}}

// V1Kfm is the reference kfm and the common folder (read from the folder reference) with an SFF v1 sprite file
// and two .act palettes, pal1 and pal2, fixtures of our own: every sprite its
// animations name is a 1x1 sprite of pixel index 5 sharing the first palette
// (blue 30 at index 5), so a sprite drawn with pal1 is red, with pal2 green.
func V1Kfm(t testing.TB, reference string) fstest.MapFS {
	t.Helper()
	fsys := fstest.MapFS{}
	for _, folder := range []string{"chars/kfm", "common"} {
		entries, err := os.ReadDir(path.Join(reference, folder))
		if err != nil {
			t.Fatal(err)
		}
		for _, e := range entries {
			if e.IsDir() {
				continue
			}
			raw, err := os.ReadFile(path.Join(reference, folder, e.Name()))
			if err != nil {
				t.Fatal(err)
			}
			fsys[path.Join(folder, e.Name())] = &fstest.MapFile{Data: raw}
		}
	}
	def := string(fsys[Def].Data)
	def = strings.Replace(def, "[Files]", "[Files]\npal1 = pal1.act\npal2 = pal2.act", 1)
	fsys[Def] = &fstest.MapFile{Data: []byte(def)}
	for i, colours := range ActColours {
		fsys["chars/kfm/pal"+string(rune('1'+i))+".act"] = &fstest.MapFile{Data: act(colours)}
	}
	fsys["chars/kfm/kfm.sff"] = &fstest.MapFile{Data: v1Sheet(t, fsys)}
	return fsys
}

// act is an .act file whose colour 5 is colours.
func act(colours [3]byte) []byte {
	raw := make([]byte, 768)
	copy(raw[(255-5)*3:], colours[:]) // an .act file lists its colours from index 255 down
	return raw
}

// v1Sheet is the SFF v1 sheet of every sprite the animations of the character
// in fsys name.
func v1Sheet(t testing.TB, fsys fstest.MapFS) []byte {
	t.Helper()
	c, err := character.LoadFS(fsys, Def)
	if err != nil {
		t.Fatal(err)
	}
	pcx, err := sff.EncodePCX(&sff.PCXImage{Width: 1, Height: 1, Pixels: []byte{5}})
	if err != nil {
		t.Fatal(err)
	}
	palette := make([]byte, 768)
	palette[15], palette[16], palette[17] = 0, 0, 30
	seen := map[[2]int]bool{}
	var sprites []sff.V1WriteSprite
	for _, a := range c.Animations {
		for _, fr := range a.Frames {
			key := [2]int{fr.Group, fr.Image}
			if fr.IsBlank() || seen[key] {
				continue
			}
			seen[key] = true
			s := sff.V1WriteSprite{Group: fr.Group, Image: fr.Image, PixelData: pcx, SharedPalette: len(sprites) > 0}
			if len(sprites) == 0 {
				s.Palette = palette
			}
			sprites = append(sprites, s)
		}
	}
	var buf bytes.Buffer
	if err := sff.SerializeV1(&buf, [4]byte{1, 0, 0, 1}, true, sprites); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}
