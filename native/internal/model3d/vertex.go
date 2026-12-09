package model3d

// VertexStride is the number of floats of one interleaved vertex, laid out as
// the Vertex offsets say. The joint indices are floats, so the vertex is one
// buffer of one type.
const VertexStride = 20

// Offsets, in floats, of each attribute of an interleaved vertex, with their
// sizes.
const (
	VertexPosition = 0  // 3
	VertexNormal   = 3  // 3
	VertexJoints   = 6  // 4
	VertexWeights  = 10 // 4
	VertexColor    = 14 // 4, white without vertex colours
	VertexUV       = 18 // 2, zero without UVs
)

// Interleave packs the vertices of p, VertexStride floats each.
func Interleave(p *Primitive) []float32 {
	count := len(p.Positions) / 3
	out := make([]float32, count*VertexStride)
	for v := range count {
		vertex := out[v*VertexStride : (v+1)*VertexStride]
		copy(vertex[VertexPosition:], p.Positions[3*v:3*v+3])
		copy(vertex[VertexNormal:], p.Normals[3*v:3*v+3])
		for k := range 4 {
			vertex[VertexJoints+k] = float32(p.Joints[4*v+k])
		}
		copy(vertex[VertexWeights:], p.Weights[4*v:4*v+4])
		if p.Colors != nil {
			copy(vertex[VertexColor:], p.Colors[4*v:4*v+4])
		} else {
			vertex[VertexColor], vertex[VertexColor+1], vertex[VertexColor+2], vertex[VertexColor+3] = 1, 1, 1, 1
		}
		if p.UVs != nil {
			copy(vertex[VertexUV:], p.UVs[2*v:2*v+2])
		}
	}
	return out
}
