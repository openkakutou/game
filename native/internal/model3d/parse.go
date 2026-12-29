package model3d

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	_ "image/jpeg" // registers the decoder for embedded textures
	_ "image/png"  // registers the decoder for embedded textures
	"math"
)

type node struct {
	name     string
	parent   int // -1 for a root
	children []int
	t        [3]float32
	r        [4]float32
	s        [3]float32
}

// Parse reads a glTF 2.0 binary holding an OpenKakutou character model. The
// input is untrusted: every offset, count and index is checked, and a model
// over the asset budget is refused.
func Parse(glb []byte) (*Model, error) {
	jsonChunk, bin, err := splitGLB(glb)
	if err != nil {
		return nil, err
	}
	var doc gltf
	err = json.Unmarshal(jsonChunk, &doc)
	if err != nil {
		return nil, fmt.Errorf("model3d: glTF JSON: %w", err)
	}
	rd, err := newReader(&doc, bin)
	if err != nil {
		return nil, err
	}
	m := &Model{}
	err = m.readCharacter(&doc)
	if err != nil {
		return nil, err
	}
	err = m.readNodes(&doc)
	if err != nil {
		return nil, err
	}
	err = m.readSkin(&doc, rd)
	if err != nil {
		return nil, err
	}
	err = m.readMaterials(&doc, rd)
	if err != nil {
		return nil, err
	}
	err = m.readPrimitives(&doc, rd)
	if err != nil {
		return nil, err
	}
	err = m.readClips(&doc, rd)
	if err != nil {
		return nil, err
	}
	m.picture = m.measure()
	return m, nil
}

func (m *Model) readCharacter(doc *gltf) error {
	ext := doc.Extensions.Character
	if ext == nil {
		return errors.New("model3d: missing OPENKAKUTOU_character extension")
	}
	if ext.Version == nil || *ext.Version != 1 {
		return errors.New("model3d: OPENKAKUTOU_character version is not 1")
	}
	if ext.Scale == nil || !(*ext.Scale > 0) {
		return errors.New("model3d: OPENKAKUTOU_character scale must be a finite number above 0")
	}
	if len(ext.GroundOrigin) != 3 {
		return errors.New("model3d: OPENKAKUTOU_character groundOrigin must hold 3 numbers")
	}
	m.Scale = *ext.Scale
	copy(m.GroundOrigin[:], ext.GroundOrigin)
	for _, v := range m.GroundOrigin {
		if math.IsInf(float64(v), 0) || math.IsNaN(float64(v)) {
			return errors.New("model3d: OPENKAKUTOU_character groundOrigin must be finite")
		}
	}
	if ext.Cartoon != nil {
		if !(ext.Cartoon.Outline >= 0) || math.IsInf(float64(ext.Cartoon.Outline), 0) {
			return errors.New("model3d: OPENKAKUTOU_character cartoon outline must be a finite number of 0 or more")
		}
		m.Cartoon, m.Outline = true, ext.Cartoon.Outline
	}
	for i, n := range doc.Nodes {
		if n.Name == ext.RootBone {
			m.rootBone = i
			return nil
		}
	}
	return fmt.Errorf("model3d: rootBone %q names no node", ext.RootBone)
}

func (m *Model) readNodes(doc *gltf) error {
	m.nodes = make([]node, len(doc.Nodes))
	for i, spec := range doc.Nodes {
		n := &m.nodes[i]
		n.name = spec.Name
		n.parent = -1
		n.children = spec.Children
		err := readTRS(n, spec)
		if err != nil {
			return fmt.Errorf("model3d: node %d: %w", i, err)
		}
	}
	for i := range m.nodes {
		for _, child := range m.nodes[i].children {
			if child < 0 || child >= len(m.nodes) {
				return fmt.Errorf("model3d: node %d has child %d out of range", i, child)
			}
			if m.nodes[child].parent != -1 {
				return fmt.Errorf("model3d: node %d has two parents", child)
			}
			m.nodes[child].parent = i
		}
	}
	return m.orderNodes()
}

func readTRS(n *node, spec gltfNode) error {
	n.t = [3]float32{0, 0, 0}
	n.r = [4]float32{0, 0, 0, 1}
	n.s = [3]float32{1, 1, 1}
	if spec.Matrix != nil {
		if len(spec.Matrix) != 16 {
			return errors.New("matrix must hold 16 numbers")
		}
		var matrix [16]float32
		copy(matrix[:], spec.Matrix)
		n.t, n.r, n.s = toTRS(matrix)
	}
	if spec.Translation != nil {
		if len(spec.Translation) != 3 {
			return errors.New("translation must hold 3 numbers")
		}
		copy(n.t[:], spec.Translation)
	}
	if spec.Scale != nil {
		if len(spec.Scale) != 3 {
			return errors.New("scale must hold 3 numbers")
		}
		copy(n.s[:], spec.Scale)
	}
	if spec.Rotation != nil {
		if len(spec.Rotation) != 4 {
			return errors.New("rotation must hold 4 numbers")
		}
		copy(n.r[:], spec.Rotation)
	}
	rotation, ok := normalize(n.r)
	if !ok {
		return errors.New("rotation is a zero quaternion")
	}
	n.r = rotation
	return nil
}

// orderNodes lists the nodes parents first, and refuses a cycle.
func (m *Model) orderNodes() error {
	m.order = make([]int, 0, len(m.nodes))
	for i := range m.nodes {
		if m.nodes[i].parent == -1 {
			m.order = append(m.order, i)
		}
	}
	for next := 0; next < len(m.order); next++ {
		m.order = append(m.order, m.nodes[m.order[next]].children...)
	}
	if len(m.order) != len(m.nodes) {
		return errors.New("model3d: the node hierarchy has a cycle")
	}
	return nil
}

// readSkin reads the first skin, the one the model is posed with.
func (m *Model) readSkin(doc *gltf, rd *reader) error {
	if len(doc.Skins) == 0 {
		return errors.New("model3d: the model has no skin")
	}
	skin := doc.Skins[0]
	if len(skin.Joints) > MaxJoints {
		return fmt.Errorf("model3d: %d joints exceed MaxJoints %d", len(skin.Joints), MaxJoints)
	}
	if len(skin.Joints) == 0 {
		return errors.New("model3d: the skin has no joint")
	}
	for _, j := range skin.Joints {
		if j < 0 || j >= len(m.nodes) {
			return fmt.Errorf("model3d: skin joint %d out of range", j)
		}
	}
	m.jointNodes = skin.Joints
	m.inverseBind = make([][16]float32, len(skin.Joints))
	if skin.InverseBindMatrices == nil {
		for i := range m.inverseBind {
			m.inverseBind[i] = identity
		}
		return nil
	}
	acc, err := rd.accessor(*skin.InverseBindMatrices, "MAT4")
	if err != nil {
		return err
	}
	if acc.count != len(skin.Joints) {
		return fmt.Errorf("model3d: %d inverse bind matrices for %d joints", acc.count, len(skin.Joints))
	}
	values, err := acc.floats("inverseBindMatrices", false)
	if err != nil {
		return err
	}
	for i := range m.inverseBind {
		copy(m.inverseBind[i][:], values[16*i:16*i+16])
	}
	return nil
}

func (m *Model) readMaterials(doc *gltf, rd *reader) error {
	if doc.Extensions.Variants != nil {
		for _, v := range doc.Extensions.Variants.Variants {
			m.variantNames = append(m.variantNames, v.Name)
		}
	}
	textures := map[int]int{} // glTF texture index -> Model.Textures index
	for i, spec := range doc.Materials {
		material := Material{Name: spec.Name, BaseColor: [4]float32{1, 1, 1, 1}, Texture: -1}
		if spec.PBR != nil && spec.PBR.BaseColorFactor != nil {
			if len(spec.PBR.BaseColorFactor) != 4 {
				return fmt.Errorf("model3d: material %d baseColorFactor must hold 4 numbers", i)
			}
			copy(material.BaseColor[:], spec.PBR.BaseColorFactor)
		}
		if spec.PBR != nil && spec.PBR.BaseColorTexture != nil {
			tex, err := m.texture(doc, rd, spec.PBR.BaseColorTexture.Index, textures)
			if err != nil {
				return fmt.Errorf("model3d: material %d: %w", i, err)
			}
			material.Texture = tex
		}
		m.Materials = append(m.Materials, material)
	}
	return nil
}

// texture decodes the glTF texture idx once and returns its Model.Textures index.
func (m *Model) texture(doc *gltf, rd *reader, idx int, done map[int]int) (int, error) {
	known, ok := done[idx]
	if ok {
		return known, nil
	}
	if idx < 0 || idx >= len(doc.Textures) || doc.Textures[idx].Source == nil {
		return 0, fmt.Errorf("texture %d is missing or has no source", idx)
	}
	if len(m.Textures) >= MaxTextures {
		return 0, fmt.Errorf("more than MaxTextures %d textures", MaxTextures)
	}
	source := *doc.Textures[idx].Source
	if source < 0 || source >= len(doc.Images) {
		return 0, fmt.Errorf("image %d out of range", source)
	}
	spec := doc.Images[source]
	if spec.BufferView == nil {
		return 0, fmt.Errorf("image %d is not embedded in the glb", source)
	}
	view, err := rd.bufferView(*spec.BufferView)
	if err != nil {
		return 0, fmt.Errorf("image %d: %w", source, err)
	}
	cfg, _, err := image.DecodeConfig(bytes.NewReader(view.data))
	if err != nil {
		return 0, fmt.Errorf("image %d: %w", source, err)
	}
	if cfg.Width > MaxTextureSize || cfg.Height > MaxTextureSize {
		return 0, fmt.Errorf("image %d is %dx%d, over MaxTextureSize %d", source, cfg.Width, cfg.Height, MaxTextureSize)
	}
	img, _, err := image.Decode(bytes.NewReader(view.data))
	if err != nil {
		return 0, fmt.Errorf("image %d: %w", source, err)
	}
	m.Textures = append(m.Textures, img)
	done[idx] = len(m.Textures) - 1
	return len(m.Textures) - 1, nil
}

// readPrimitives reads the meshes of the nodes that use the first skin.
func (m *Model) readPrimitives(doc *gltf, rd *reader) error {
	seen := map[int]bool{}
	triangles := 0
	defaultMaterial := -1
	for i, n := range doc.Nodes {
		if n.Mesh == nil || n.Skin == nil || *n.Skin != 0 || seen[*n.Mesh] {
			continue
		}
		seen[*n.Mesh] = true
		if *n.Mesh < 0 || *n.Mesh >= len(doc.Meshes) {
			return fmt.Errorf("model3d: node %d mesh %d out of range", i, *n.Mesh)
		}
		for p, spec := range doc.Meshes[*n.Mesh].Primitives {
			prim, err := m.readPrimitive(doc, rd, spec, &triangles)
			if err != nil {
				return fmt.Errorf("model3d: mesh %d primitive %d: %w", *n.Mesh, p, err)
			}
			if spec.Material == nil {
				if defaultMaterial < 0 {
					m.Materials = append(m.Materials, Material{Name: "default", BaseColor: [4]float32{1, 1, 1, 1}, Texture: -1})
					defaultMaterial = len(m.Materials) - 1
				}
				prim.Material = defaultMaterial
			}
			m.Primitives = append(m.Primitives, prim)
		}
	}
	if len(m.Primitives) == 0 {
		return errors.New("model3d: no mesh uses the skin")
	}
	return nil
}

func (m *Model) readPrimitive(doc *gltf, rd *reader, spec gltfPrimitive, triangles *int) (Primitive, error) {
	var prim Primitive
	if spec.Mode != nil && *spec.Mode != 4 {
		return prim, fmt.Errorf("mode %d, only triangles (4) are supported", *spec.Mode)
	}
	if spec.Indices == nil {
		return prim, errors.New("no indices")
	}
	indexAcc, err := rd.accessor(*spec.Indices, "SCALAR")
	if err != nil {
		return prim, err
	}
	if indexAcc.count%3 != 0 {
		return prim, fmt.Errorf("%d indices are not a whole number of triangles", indexAcc.count)
	}
	*triangles += indexAcc.count / 3
	if *triangles > MaxTriangles {
		return prim, fmt.Errorf("%d triangles exceed MaxTriangles %d", *triangles, MaxTriangles)
	}
	prim.Indices, err = indexAcc.uints("indices", typeU8, typeU16, typeU32)
	if err != nil {
		return prim, err
	}
	err = m.readVertices(rd, spec, &prim)
	if err != nil {
		return prim, err
	}
	vertices := uint32(len(prim.Positions) / 3)
	for _, index := range prim.Indices {
		if index >= vertices {
			return prim, fmt.Errorf("index %d out of range (%d vertices)", index, vertices)
		}
	}
	if spec.Material != nil {
		if *spec.Material < 0 || *spec.Material >= len(m.Materials) {
			return prim, fmt.Errorf("material %d out of range", *spec.Material)
		}
		prim.Material = *spec.Material
	}
	prim.variants, err = m.readMappings(spec)
	return prim, err
}

func (m *Model) readVertices(rd *reader, spec gltfPrimitive, prim *Primitive) error {
	position, err := rd.attribute(spec, "POSITION", "VEC3")
	if err != nil {
		return err
	}
	prim.Positions, err = position.floats("POSITION", false)
	if err != nil {
		return err
	}
	normal, err := rd.attribute(spec, "NORMAL", "VEC3")
	if err != nil {
		return err
	}
	if normal.count != position.count {
		return errors.New("NORMAL count differs from POSITION")
	}
	prim.Normals, err = normal.floats("NORMAL", false)
	if err != nil {
		return err
	}
	err = m.readSkinning(rd, spec, prim, position.count)
	if err != nil {
		return err
	}
	return readOptional(rd, spec, prim, position.count)
}

func (m *Model) readSkinning(rd *reader, spec gltfPrimitive, prim *Primitive, vertices int) error {
	joints, err := rd.attribute(spec, "JOINTS_0", "VEC4")
	if err != nil {
		return err
	}
	if joints.count != vertices {
		return errors.New("JOINTS_0 count differs from POSITION")
	}
	values, err := joints.uints("JOINTS_0", typeU8, typeU16)
	if err != nil {
		return err
	}
	prim.Joints = make([]uint16, len(values))
	for i, v := range values {
		if int(v) >= len(m.jointNodes) {
			return fmt.Errorf("JOINTS_0 refers to joint %d of %d", v, len(m.jointNodes))
		}
		prim.Joints[i] = uint16(v)
	}
	weights, err := rd.attribute(spec, "WEIGHTS_0", "VEC4")
	if err != nil {
		return err
	}
	if weights.count != vertices {
		return errors.New("WEIGHTS_0 count differs from POSITION")
	}
	prim.Weights, err = weights.floats("WEIGHTS_0", true)
	return err
}

func readOptional(rd *reader, spec gltfPrimitive, prim *Primitive, vertices int) error {
	_, hasUV := spec.Attributes["TEXCOORD_0"]
	if hasUV {
		uv, err := rd.attribute(spec, "TEXCOORD_0", "VEC2")
		if err != nil {
			return err
		}
		if uv.count != vertices {
			return errors.New("TEXCOORD_0 count differs from POSITION")
		}
		prim.UVs, err = uv.floats("TEXCOORD_0", true)
		if err != nil {
			return err
		}
	}
	idx, hasColor := spec.Attributes["COLOR_0"]
	if !hasColor {
		return nil
	}
	typ := "VEC4"
	if idx >= 0 && idx < len(rd.doc.Accessors) && rd.doc.Accessors[idx].Type == "VEC3" {
		typ = "VEC3"
	}
	color, err := rd.attribute(spec, "COLOR_0", typ)
	if err != nil {
		return err
	}
	if color.count != vertices {
		return errors.New("COLOR_0 count differs from POSITION")
	}
	values, err := color.floats("COLOR_0", true)
	if err != nil {
		return err
	}
	prim.Colors = make([]float32, 4*vertices)
	for i := 0; i < vertices; i++ {
		prim.Colors[4*i+3] = 1
		copy(prim.Colors[4*i:4*i+color.comps], values[i*color.comps:(i+1)*color.comps])
	}
	return nil
}

func (rd *reader) attribute(spec gltfPrimitive, name, typ string) (accessor, error) {
	idx, ok := spec.Attributes[name]
	if !ok {
		return accessor{}, fmt.Errorf("missing attribute %s", name)
	}
	acc, err := rd.accessor(idx, typ)
	if err != nil {
		return accessor{}, fmt.Errorf("%s: %w", name, err)
	}
	return acc, nil
}

func (m *Model) readMappings(spec gltfPrimitive) (map[int]int, error) {
	ext := spec.Extensions.Variants
	if ext == nil {
		return nil, nil
	}
	variants := map[int]int{}
	for _, mapping := range ext.Mappings {
		if mapping.Material < 0 || mapping.Material >= len(m.Materials) {
			return nil, fmt.Errorf("variant mapping material %d out of range", mapping.Material)
		}
		for _, v := range mapping.Variants {
			if v < 0 || v >= len(m.variantNames) {
				return nil, fmt.Errorf("variant %d out of range (%d variants)", v, len(m.variantNames))
			}
			variants[v] = mapping.Material
		}
	}
	return variants, nil
}
