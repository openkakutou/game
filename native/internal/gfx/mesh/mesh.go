// Package mesh holds the cgo-free maths of the native 3D body draw: the
// projection of the view space the 2D batch uses.
package mesh

// Depth is the half range, in view units, of the depth a model may span
// around its ground origin: a character is a few hundred units deep at most.
const Depth = 1024

// Projection is the column-major orthographic matrix of the view space the
// 2D batch uses (x 0..width, y 0..height going down) with a depth that
// grows toward the viewer: a point at +Depth is at the near plane, one at
// -Depth at the far plane.
func Projection(width, height float64) [16]float32 {
	return [16]float32{
		float32(2 / width), 0, 0, 0,
		0, float32(-2 / height), 0, 0,
		0, 0, -1.0 / Depth, 0,
		-1, 1, 0, 1,
	}
}
