package framecheck

import (
	"bytes"
	"fmt"
	"io/fs"
	"path"
	"testing/fstest"

	"github.com/openkakutou/sff"
)

// withPictures is content in which every sprite file that holds sizes and axes but no picture (the sprite files
// of testdata/reference/chars/{kakou,kage,brakk}, whose real ones are downloaded by the scripts that need them)
// is given a picture: a solid one, of each sprite's size. The composition reads sizes and axes, never pixels, so
// it asks for what it asks for with the real files; the pictures only make the match draw its fighters.
func withPictures(content fs.FS, names ...string) (fs.FS, error) {
	drawn := fstest.MapFS{}
	for _, name := range names {
		data, err := fs.ReadFile(content, name)
		if err != nil {
			return nil, err
		}
		filled, err := fillSprites(data)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		drawn[name] = &fstest.MapFile{Data: filled}
	}
	return overlay{drawn: drawn, content: content}, nil
}

// overlay reads drawn first, then content.
type overlay struct {
	drawn   fstest.MapFS
	content fs.FS
}

func (o overlay) Open(name string) (fs.File, error) {
	if _, ok := o.drawn[path.Clean(name)]; ok {
		return o.drawn.Open(name)
	}
	return o.content.Open(name)
}

// fillSprites is the sprite file (SFF v2) with the sprites and the palettes of data, each sprite solid and
// each palette a ramp of greys, the colour 0 transparent.
func fillSprites(data []byte) ([]byte, error) {
	table, err := sff.ParseV2(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	sprites := make([]sff.V2WriteSprite, len(table.Sprites))
	solid := map[[2]int][]byte{}
	for i, entry := range table.Sprites {
		size := [2]int{entry.Width, entry.Height}
		if solid[size] == nil {
			image := &sff.V2Image{Width: entry.Width, Height: entry.Height, BytesPerPixel: 1, Pixels: bytes.Repeat([]byte{1}, entry.Width*entry.Height)}
			if solid[size], err = sff.EncodeV2Sprite(sff.V2FormatRLE8, image); err != nil {
				return nil, err
			}
		}
		sprites[i] = sff.V2WriteSprite{
			Group: entry.Group, Image: entry.Image, Width: entry.Width, Height: entry.Height,
			AxisX: entry.AxisX, AxisY: entry.AxisY, Format: sff.V2FormatRLE8, ColorDepth: 8,
			PaletteIndex: entry.PaletteIndex, PixelData: solid[size],
		}
	}
	greys := make([]byte, 256*4)
	for colour := 1; colour < 256; colour++ {
		copy(greys[colour*4:], []byte{byte(colour), byte(colour), byte(colour), 255})
	}
	palettes := make([]sff.V2WritePalette, len(table.Palettes))
	for i, entry := range table.Palettes {
		palettes[i] = sff.V2WritePalette{Group: entry.Group, Number: entry.Number, ColorCount: 256, ColorData: greys}
	}
	var out bytes.Buffer
	if err := sff.SerializeV2(&out, table.Header.Version, sprites, palettes); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}
