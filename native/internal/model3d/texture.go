package model3d

import (
	"image"
	"image/draw"
)

// NRGBA is img as tightly packed non-premultiplied RGBA pixels, the form
// both renderers upload a texture in: the shaders read its colour as is.
func NRGBA(img image.Image) *image.NRGBA {
	out := image.NewNRGBA(image.Rect(0, 0, img.Bounds().Dx(), img.Bounds().Dy()))
	draw.Draw(out, out.Rect, img, img.Bounds().Min, draw.Src)
	return out
}
