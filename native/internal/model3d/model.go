// Package model3d reads the OpenKakutou 3D character format (a glTF 2.0
// binary with the OPENKAKUTOU_character extension) and samples its skeleton.
// It is the only place where pose rules exist: the native renderer and the
// web build both take their skin matrices from here. It has no cgo.
package model3d

import (
	"image"
	"strconv"
	"strings"
)

// Asset budget of one character. A model over any of these is refused.
const (
	MaxTriangles   = 20000
	MaxJoints      = 64
	MaxTextures    = 4
	MaxTextureSize = 1024
)

// Material is the base colour of a primitive: a factor, optionally multiplied
// by a texture.
type Material struct {
	Name      string
	BaseColor [4]float32
	// Texture indexes Model.Textures, or -1.
	Texture int
}

// Primitive is one triangle list bound to the skin. Per-vertex slices hold
// 3 floats (Positions, Normals), 4 (Joints, Weights, Colors) or 2 (UVs) values
// per vertex; UVs and Colors are nil when the file has none.
type Primitive struct {
	Positions []float32
	Normals   []float32
	Joints    []uint16
	Weights   []float32
	UVs       []float32
	Colors    []float32
	Indices   []uint32
	// Material is the default material, an index into Model.Materials.
	Material int
	// variants maps a KHR_materials_variants variant index to a material.
	variants map[int]int
}

// Model is a parsed character model. It is read-only after Parse.
type Model struct {
	Primitives []Primitive
	Materials  []Material
	Textures   []image.Image
	// Scale is the number of character-space units per glTF unit.
	Scale float32
	// GroundOrigin is the glTF point placed at the character's position.
	GroundOrigin [3]float32
	// Cartoon is set for a model drawn in flat tones, Outline the width of the line around it, in glTF units.
	Cartoon bool
	Outline float32

	variantNames []string
	nodes        []node
	order        []int // node indexes, every parent before its children
	rootBone     int   // node index
	jointNodes   []int
	inverseBind  [][16]float32
	clips        []clip
	picture      Picture
}

// JointCount returns the number of joints of the skin.
func (m *Model) JointCount() int {
	return len(m.jointNodes)
}

// Clip returns the index of the named clip (case-sensitive).
func (m *Model) Clip(name string) (int, bool) {
	for i := range m.clips {
		if m.clips[i].name == name {
			return i, true
		}
	}
	return 0, false
}

// VariantMaterials returns, per primitive, the material index for a palette
// slot (counting from 1): the variant named "palN" (case-insensitive) when the
// primitive maps it, the primitive's default material otherwise.
func (m *Model) VariantMaterials(slot int) []int {
	variant := m.variantIndex(slot)
	materials := make([]int, len(m.Primitives))
	for i := range m.Primitives {
		materials[i] = m.Primitives[i].Material
		mapped, ok := m.Primitives[i].variants[variant]
		if ok {
			materials[i] = mapped
		}
	}
	return materials
}

// HasVariant reports whether the model has a material variant named "palN"
// (case-insensitive) for the palette slot, counting from 1.
func (m *Model) HasVariant(slot int) bool {
	return m.variantIndex(slot) >= 0
}

func (m *Model) variantIndex(slot int) int {
	want := "pal" + strconv.Itoa(slot)
	for i, name := range m.variantNames {
		if strings.EqualFold(name, want) {
			return i
		}
	}
	return -1
}
