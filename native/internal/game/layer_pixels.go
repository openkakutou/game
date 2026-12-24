package game

import (
	"image/color"
	"io"

	"github.com/openkakutou/game/native/internal/spritepx"
)

// UnmaskedSpritePixels decodes a sprite of a stage's sheet for a layer drawn
// with mask -1: opaque, palette index 0 in the palette's own colour, as Ikemen
// GO draws it (see spritepx.Unmasked).
func UnmaskedSpritePixels(r io.ReaderAt, group, image int) ([]color.RGBA, int, int, error) {
	return spritepx.Unmasked(r, group, image)
}
