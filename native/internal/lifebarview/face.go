package lifebarview

import (
	"bytes"
	"fmt"
	"image/color"
	"io/fs"

	"github.com/openkakutou/game/native/internal/game"
	"github.com/openkakutou/sff"
)

// FacePixels is a fighter's lifebar portrait: its pixels in the fighter's
// palette, with its size and axis.
type FacePixels struct {
	Pixels []color.RGBA
	Face
}

// LoadFace decodes the sprite the lifebar's face.spr names in the sheet of
// fighter side of f's match, in the fighter's palette.
func LoadFace(f *game.Flow, side int) (FacePixels, error) {
	if f.Lifebar == nil {
		return FacePixels{}, fmt.Errorf("no lifebar")
	}
	if side < 0 || side >= len(f.Fighters) {
		return FacePixels{}, fmt.Errorf("no fighter %d", side)
	}
	ref := f.Lifebar.Face[side].FaceSprite
	if ref.Group < 0 {
		return FacePixels{}, fmt.Errorf("the lifebar names no face sprite")
	}
	fighter := f.Fighters[side]
	data, err := fs.ReadFile(f.FS, fighter.SffPath)
	if err != nil {
		return FacePixels{}, err
	}
	file := bytes.NewReader(data)
	pixels, w, h, err := sff.ResolveCharacterSpritePixels(file, ref.Group, ref.Image, fighter.Palette)
	if err != nil {
		return FacePixels{}, err
	}
	if w == 0 || h == 0 {
		return FacePixels{}, fmt.Errorf("face sprite %d,%d is empty", ref.Group, ref.Image)
	}
	axis, err := spriteAxis(file, ref.Group, ref.Image)
	if err != nil {
		return FacePixels{}, err
	}
	return FacePixels{Pixels: pixels, Face: Face{Size: [2]int{w, h}, Axis: axis}}, nil
}

// spriteAxis is a sprite's axis in its sheet.
func spriteAxis(file *bytes.Reader, group, image int) ([2]int, error) {
	groups, err := sff.Load(file)
	if err != nil {
		return [2]int{}, err
	}
	for _, g := range groups {
		for _, sp := range g.Sprites {
			if sp.Group == group && sp.Image == image {
				return [2]int{sp.AxisX, sp.AxisY}, nil
			}
		}
	}
	return [2]int{}, fmt.Errorf("face sprite %d,%d not in the sheet", group, image)
}
