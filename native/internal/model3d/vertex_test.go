package model3d

import (
	"slices"
	"testing"
)

func TestInterleave_PacksEveryVertexAttribute(t *testing.T) {
	p := &Primitive{
		Positions: []float32{1, 2, 3, 4, 5, 6},
		Normals:   []float32{0, 1, 0, 0, 0, 1},
		Joints:    []uint16{7, 8, 0, 0, 9, 0, 0, 0},
		Weights:   []float32{0.5, 0.5, 0, 0, 1, 0, 0, 0},
		UVs:       []float32{0.25, 0.75, 0.5, 1},
		Colors:    []float32{1, 0.5, 0.25, 1, 0, 0, 0, 0.5},
	}
	want := []float32{
		1, 2, 3, 0, 1, 0, 7, 8, 0, 0, 0.5, 0.5, 0, 0, 1, 0.5, 0.25, 1, 0.25, 0.75,
		4, 5, 6, 0, 0, 1, 9, 0, 0, 0, 1, 0, 0, 0, 0, 0, 0, 0.5, 0.5, 1,
	}
	if got := Interleave(p); !slices.Equal(got, want) {
		t.Errorf("Interleave = %v, want %v", got, want)
	}
}

// Without colours or UVs the vertex colour is white (it multiplies the
// material) and the UV zero.
func TestInterleave_DefaultsMissingColourToWhiteAndUVToZero(t *testing.T) {
	p := &Primitive{
		Positions: []float32{1, 2, 3},
		Normals:   []float32{0, 1, 0},
		Joints:    []uint16{2, 0, 0, 0},
		Weights:   []float32{1, 0, 0, 0},
	}
	want := []float32{1, 2, 3, 0, 1, 0, 2, 0, 0, 0, 1, 0, 0, 0, 1, 1, 1, 1, 0, 0}
	if got := Interleave(p); !slices.Equal(got, want) {
		t.Errorf("Interleave = %v, want %v", got, want)
	}
}
