package core

import (
	"fmt"
	"image"

	"github.com/openkakutou/engine/v2/match"
	"github.com/openkakutou/game/native/internal/game"
	"github.com/openkakutou/game/native/internal/model3d"
)

// MeshPrimitive is one triangle list of a model, for the web to upload as it
// is. A vertex is [model3d.VertexStride] floats.
type MeshPrimitive struct {
	Vertices  []float32
	Indices   []uint32
	BaseColor [4]float32
	// Texture holds the non-premultiplied RGBA pixels, TexWidth x TexHeight,
	// of the base colour texture of the material; nil without one.
	Texture             []byte
	TexWidth, TexHeight int
}

// Mesh is the drawing data of a character's model, or Err.
type Mesh struct {
	JointCount int
	Primitives []MeshPrimitive
	Err        string
}

// ModelMesh is the model of the character of sheet in the match shown, its
// primitives' base colours taken for the palette slot the game shows.
func (c *Core) ModelMesh(sheet int) Mesh {
	s := c.flow
	if s == nil || s.flow.Match == nil {
		return Mesh{Err: "no match shown"}
	}
	if sheet < 0 || sheet >= match.MaxPlayers {
		return Mesh{Err: fmt.Sprintf("no sheet %d", sheet)}
	}
	fighter := s.flow.Match.Member(sheet)
	if fighter != nil && fighter.ModelErr != nil {
		return Mesh{Err: fmt.Sprintf("sheet %d: model not loaded: %v", sheet, fighter.ModelErr)}
	}
	if fighter == nil || fighter.Model == nil {
		return Mesh{Err: fmt.Sprintf("sheet %d has no model", sheet)}
	}
	return meshOf(fighter.Model)
}

// meshOf is the mesh of model for the palette slot the game shows.
func meshOf(model *model3d.Model) Mesh {
	variants := model.VariantMaterials(game.ModelPaletteSlot)
	out := Mesh{JointCount: model.JointCount(), Primitives: make([]MeshPrimitive, len(model.Primitives))}
	pixels := make([]*image.NRGBA, len(model.Textures))
	for i := range model.Primitives {
		material := model.Materials[variants[i]]
		out.Primitives[i] = meshPrimitive(&model.Primitives[i], material.BaseColor)
		if material.Texture < 0 {
			continue
		}
		if pixels[material.Texture] == nil {
			pixels[material.Texture] = model3d.NRGBA(model.Textures[material.Texture])
		}
		tex := pixels[material.Texture]
		out.Primitives[i].Texture = tex.Pix
		out.Primitives[i].TexWidth = tex.Rect.Dx()
		out.Primitives[i].TexHeight = tex.Rect.Dy()
	}
	return out
}

// meshPrimitive is p interleaved (see [model3d.VertexStride]).
func meshPrimitive(p *model3d.Primitive, color [4]float32) MeshPrimitive {
	return MeshPrimitive{Vertices: model3d.Interleave(p), Indices: p.Indices, BaseColor: color}
}

// FighterPose is the 3D body of the fighter in slot as floats: the 16 of its
// placement matrix (column-major, in view pixels as the sprites are placed:
// the fighter's position less the camera, over the ground line the camera's
// height moves, zoomed with the camera), then the 12 per joint of its skin
// matrices. It shares the match's pose, so the slice holds until the next
// call. Models are not scaled by [Size], as sprites are not.
func (c *Core) FighterPose(slot int) ([]float32, error) {
	s := c.flow
	if s == nil || s.flow.Match == nil {
		return nil, fmt.Errorf("no match shown")
	}
	m := s.flow.Match
	if slot < 0 || slot >= match.MaxPlayers || !m.OnField(slot) {
		return nil, fmt.Errorf("no fighter in slot %d", slot)
	}
	body := m.BodyOf(slot)
	if body.Kind != game.BodyModel {
		return nil, fmt.Errorf("the fighter in slot %d shows no 3D body", slot)
	}
	placement := m.BodyPlacement(slot, body, game.CameraGround(s.match.ground, s.match.camY), s.match.camX, s.match.ground)
	n := copy(c.pose[:], placement[:])
	n += copy(c.pose[n:], body.Skin)
	return c.pose[:n], nil
}
