package mesh

import (
	"math"
	"testing"

	"github.com/openkakutou/game/native/internal/model3d"
)

// near compares with the tolerance of float32 arithmetic.
func near(a, b [3]float32) bool {
	for i := range a {
		if math.Abs(float64(a[i]-b[i])) > 1e-6 {
			return false
		}
	}
	return true
}

// apply multiplies the column-major matrix m by the point (x, y, z, 1).
func apply(m [16]float32, x, y, z float32) [3]float32 {
	var out [3]float32
	for row := range 3 {
		out[row] = m[row]*x + m[4+row]*y + m[8+row]*z + m[12+row]
	}
	return out
}

func TestProjection_MapsTheViewToTheClipCube(t *testing.T) {
	proj := Projection(320, 240)
	for _, c := range []struct {
		name    string
		x, y, z float32
		want    [3]float32
	}{
		{"centre", 160, 120, 0, [3]float32{0, 0, 0}},
		{"top-left corner", 0, 0, 0, [3]float32{-1, 1, 0}},
		{"bottom-right corner", 320, 240, 0, [3]float32{1, -1, 0}},
		{"a quarter right and down", 240, 180, 0, [3]float32{0.5, -0.5, 0}},
		{"half the depth range toward the viewer", 160, 120, Depth / 2, [3]float32{0, 0, -0.5}},
		{"far end of the depth range", 160, 120, -Depth, [3]float32{0, 0, 1}},
	} {
		got := apply(proj, c.x, c.y, c.z)
		if !near(got, c.want) {
			t.Errorf("%s: (%v, %v, %v) -> %v, want %v", c.name, c.x, c.y, c.z, got, c.want)
		}
	}
}

// The side of the model toward the viewer (+Z) is nearer, so its depth is
// smaller, whichever way the model faces.
func TestPlacementThenProjection_NearerPointsHaveSmallerDepth(t *testing.T) {
	model := &model3d.Model{Scale: 93}
	proj := Projection(320, 240)
	place := model.Placement(1, 100, 200)
	near := apply(place, 0, 0, 0.5)
	far := apply(place, 0, 0, -0.5)
	if apply(proj, near[0], near[1], near[2])[2] >= apply(proj, far[0], far[1], far[2])[2] {
		t.Error("a point at +Z is not nearer than one at -Z")
	}
}
