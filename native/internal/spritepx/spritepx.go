// Package spritepx decodes the pixels of a stage sheet's sprites. It depends
// on the sff library only, so the web's decoding worker can be built from it
// without the game.
package spritepx

import (
	"image/color"
	"io"

	"github.com/openkakutou/sff"
)

// Unmasked decodes a sprite of a stage's sheet for a layer drawn
// with mask -1: opaque, palette index 0 in the palette's own colour, as Ikemen
// GO draws it (sprite_lib.frag.glsl:126-133 @ 54d4148a). sff.ResolveSpritePixels
// gives an SFF v1 index 0 as (0, 0, 0, 0), so the pixels of an indexed v1 sprite
// are decoded again with every alpha kept.
// shortcut: a 3-plane PCX sprite's key colour comes back black, as the
// plain decoding gives it.
func Unmasked(r io.ReaderAt, group, image int) ([]color.RGBA, int, int, error) {
	pixels, w, h, err := sff.ResolveSpritePixels(r, group, image, nil)
	if err != nil {
		return nil, 0, 0, err
	}
	if indexed, ok := indexedV1Pixels(r, group, image); ok {
		pixels = indexed
	}
	for i := range pixels {
		pixels[i].A = 255
	}
	return pixels, w, h, nil
}

// indexedV1Pixels is the sprite of an SFF v1 sheet decoded through its palette
// with index 0 kept, or false for a sheet that is not v1 and a 3-plane sprite.
func indexedV1Pixels(r io.ReaderAt, group, image int) ([]color.RGBA, bool) {
	table, err := sff.ParseV1(r)
	if err != nil {
		return nil, false
	}
	i, found := table.Index(group, image)
	if !found {
		return nil, false
	}
	img, err := sff.ResolveV1Pixels(table, r, i)
	if err != nil || img.BytesPerPixel == 3 {
		return nil, false
	}
	palette, err := sff.ResolveV1Palette(table, r, i, nil)
	if err != nil {
		return nil, false
	}
	return sff.ResolvePixels(img.Pixels, palette, sff.AlphaLiteral), true
}

// Plain decodes a sprite of a stage's sheet with its palette index 0
// transparent, as sff gives it.
func Plain(r io.ReaderAt, group, image int) ([]color.RGBA, int, int, error) {
	return sff.ResolveSpritePixels(r, group, image, nil)
}
