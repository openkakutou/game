package model3d

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"math"
	"runtime"
	"slices"
	"sync"
	"sync/atomic"
	"time"
)

// Asset budget of one 3D stage. The 32 models of the ikemen-quick-versus
// collection peak at 165,799 triangles, 4,090 nodes, 2,221 draws, 63 images,
// 5,772 px and 185 MB decoded (five different stages); the limits leave room
// above each, and a model over any of them is refused.
const (
	MaxStageTriangles    = 1000000
	MaxStageNodes        = 32768
	MaxStageJoints       = 16384
	MaxStageDraws        = 8192
	MaxStageVertices     = 2000000 // 262,997 at most in the real files
	MaxStageMorphTargets = 64
	MaxStageTextures     = 256 // distinct (image, sampler) pairs
	MaxStageGLTFTextures = 16384
	MaxStageTextureSize  = 8192
	MaxStageDecodedBytes = 768 << 20
)

// The floats of one stage vertex, in order: the position in its node's space,
// the node whose matrix places it (also the node whose determinant says which
// side of a triangle is its front), the texture coordinates (after the
// texture transform), the colour, the 4 skin joints (indexes into the matrix
// array, see MatrixCount) and their weights, which are all 0 for a vertex
// that is not skinned.
const (
	StageVertexPosition = 0
	StageVertexNode     = 3
	StageVertexUV       = 4
	StageVertexColor    = 6
	StageVertexJoints   = 10
	StageVertexWeights  = 14
	StageVertexStride   = 18
)

// BlendMode is the alphaMode of a stage material.
type BlendMode int

const (
	ModeOpaque BlendMode = iota
	ModeMask
	ModeBlend
)

// StageTexture is a glTF texture: an image and the sampler Ikemen GO builds
// for it (model.go:506-575). Filters and wraps are glTF (OpenGL) enums; a
// texture without sampler is nearest, repeating, as in Ikemen GO. Textures that
// share a source share the same Image value.
type StageTexture struct {
	Image image.Image
	// Source is where the image's encoded bytes are in the glb, when the model
	// was read by ParseStageGeometry (Image is then nil).
	Source    StageImageSource
	MagFilter int
	MinFilter int
	WrapS     int
	WrapT     int
}

// StageImageSource is a range of the glb file.
type StageImageSource struct{ Offset, Length int }

// StageNode is a node of the stage: its parent and its local transform, which
// Play changes. Matrix, when set, replaces the translation, rotation and scale.
// shortcut: a node with a Matrix and an animation keeps the Matrix (glTF
// forbids the pair; Ikemen GO ignores the matrix); none of the 32 stages has one.
type StageNode struct {
	Parent      int
	Translation [3]float32
	Rotation    [4]float32
	Scale       [3]float32
	Matrix      *[16]float32
	// Weights are the morph target weights of the node's mesh: the node's own,
	// else the mesh's, until an animation moves them.
	Weights []float32
}

// StageJoint is a joint of a skin: its matrix is the world matrix of Node
// times Inverse.
type StageJoint struct {
	Node    int
	Inverse [16]float32
}

// StageState is what a group of triangles is drawn with.
type StageState struct {
	// Texture indexes Stage.Textures, or -1.
	Texture     int
	Factor      [4]float32
	Mode        BlendMode
	Cutoff      float32
	DoubleSided bool
	// Add draws with ONE, ONE instead of ONE, ONE_MINUS_SRC_ALPHA (the node
	// extra trans: ADD).
	Add bool
}

// Blended reports whether the state belongs to the second, blended pass.
func (s StageState) Blended() bool {
	return s.Mode == ModeBlend || s.Add
}

// StageGroup is a run of consecutive draws that share one state, merged: Count
// indices of Stage.Indices from First.
type StageGroup struct {
	StageState
	First, Count int
}

// Stage is a parsed 3D stage model: its groups in the order Ikemen GO draws
// the primitives (the opaque and masked ones, then the blended ones, each in
// node order, children before their parent; nothing is sorted), merged only
// where consecutive draws share their state. The vertices are in the space of
// their node: the matrices of the frame, from Worlds, place them.
type Stage struct {
	Textures []StageTexture
	Nodes    []StageNode
	Joints   []StageJoint
	// Vertices are StageVertexStride floats each.
	Vertices []float32
	Indices  []uint32
	Groups   []StageGroup
	// Notes tell what the model has that is not drawn (lines, points,
	// primitives without indices); the stage is drawn without it.
	Notes []string
	// Draws is the number of primitives before their merge, Triangles the
	// triangles drawn.
	Draws     int
	Triangles int

	// Animations are the glTF animations, played by Play.
	Animations []StageAnimation

	play    stagePlay
	played  int
	morphs  []stageMorph
	morphed []VertexRange

	order  []int  // node indexes, every parent before its children
	layers [4]int // Groups[layers[i]:layers[i+1]] are layer i-1's
}

// The layers a stage's nodes are drawn in (their extras' layerNumber, 0 when
// they have none): -1 and 0 behind the fighters, 1 in front of them.
const (
	StageLayerFirst = -1
	StageLayerLast  = 1
)

// Between returns the groups of the layers from to to, both included, in the
// order they are drawn. Nodes of any other layer are never drawn.
func (s *Stage) Between(from, to int) []StageGroup {
	return s.Groups[s.layers[from-StageLayerFirst]:s.layers[to-StageLayerFirst+1]]
}

// MatrixCount is the number of matrices Worlds writes: the nodes' world
// matrices, then the joints' matrices. A vertex's node and joint indexes
// address this array.
func (s *Stage) MatrixCount() int {
	return len(s.Nodes) + len(s.Joints)
}

// Worlds writes the world matrix of every node, then the matrix of every
// joint (its node's world matrix times its inverse bind matrix), 16 floats
// each, column-major, into dst (at least 16*MatrixCount floats), from the
// nodes' current local transforms. It allocates nothing.
func (s *Stage) Worlds(dst []float32) {
	for _, i := range s.order {
		node := &s.Nodes[i]
		world := (*[16]float32)(dst[16*i : 16*i+16])
		local := nodeLocal(node)
		if node.Parent < 0 {
			*world = local
			continue
		}
		parent := (*[16]float32)(dst[16*node.Parent : 16*node.Parent+16])
		mulTo(world, parent, &local)
	}
	for j := range s.Joints {
		at := 16 * (len(s.Nodes) + j)
		world := (*[16]float32)(dst[16*s.Joints[j].Node : 16*s.Joints[j].Node+16])
		mulTo((*[16]float32)(dst[at:at+16]), world, &s.Joints[j].Inverse)
	}
}

func nodeLocal(n *StageNode) [16]float32 {
	if n.Matrix != nil {
		return *n.Matrix
	}
	return fromTRS(n.Translation, n.Rotation, n.Scale)
}

// ParseStage reads a glTF 2.0 binary holding a 3D stage. The input is
// untrusted: every offset, count and index is checked, and a model over the
// stage budget is refused.
func ParseStage(glb []byte) (*Stage, error) {
	return parseStage(glb, true)
}

// ParseStageGeometry is ParseStage without decoding the images: a texture has
// no Image but its Source, the range of the glb that holds its encoded bytes
// (checked as ParseStage checks them, the sizes included). The web hands those
// bytes to the browser, which decodes them off the page's main thread.
func ParseStageGeometry(glb []byte) (*Stage, error) {
	return parseStage(glb, false)
}

func parseStage(glb []byte, decode bool) (*Stage, error) {
	parser := newStageParser(glb, decode)
	for {
		done, err := parser.Step(time.Hour)
		if err != nil {
			return nil, err
		}
		if done {
			return parser.Stage(), nil
		}
	}
}

// drawCalls are the calls of Ikemen GO's Model.draw that show a stage's
// model (model.go:2394-2401): the nodes of scene 0 that are in layer -1, then
// in layer 0, then in front of the fighters those of layer 1 and, in a second
// call, every node of scene 1 that has no layer of its own (layer 1). A node's
// layer is its extras' layerNumber, else the call's default. A node of another
// layer is not drawn, nor is anything when the file has no scene (model.go:2222).
// None of the 32 real stages has a second scene, a layerNumber, or a default
// scene other than the first, which Ikemen GO ignores as well.
var drawCalls = [...]struct{ scene, layer, defaultLayer int }{
	{0, -1, 0}, {0, 0, 0}, {0, 1, 0}, {1, 1, 1},
}

// beginCall starts the draw call n: its nodes in the order the walk reads
// them, children before their parent, each as many times as the scene lists
// it, and empty passes. The order is made without reading any geometry, so
// that the reading of the nodes can be cut in steps.
func (s *stageReader) beginCall(n int) error {
	call := drawCalls[n]
	s.call = call
	s.passes = [2]pass{}
	s.drawOrder = s.drawOrder[:0]
	s.drawAt = 0
	if call.scene >= len(s.doc.Scenes) {
		return nil
	}
	s.visits = 0
	for _, root := range s.doc.Scenes[call.scene].Nodes {
		err := s.collect(root)
		if err != nil {
			return err
		}
	}
	return nil
}

// collect appends to drawOrder the nodes under root, as walk reads them:
// each node after its children. It reads nothing else of them.
func (s *stageReader) collect(root int) error {
	type frame struct{ node, next int }
	stack := []frame{{root, 0}}
	for len(stack) > 0 {
		top := &stack[len(stack)-1]
		if top.next == 0 {
			err := s.enter(top.node, len(stack)-1)
			if err != nil {
				return err
			}
		}
		children := s.doc.Nodes[top.node].Children
		if top.next < len(children) {
			child := children[top.next]
			top.next++
			stack = append(stack, frame{child, 0})
			continue
		}
		s.drawOrder = append(s.drawOrder, top.node)
		stack = stack[:len(stack)-1]
	}
	return nil
}

// enter counts a visit of node i at depth and refuses a node that does not
// exist, a cycle and a scene that visits too many nodes.
func (s *stageReader) enter(i, depth int) error {
	if i < 0 || i >= len(s.doc.Nodes) || depth > len(s.doc.Nodes) {
		return fmt.Errorf("model3d: node %d out of range or in a cycle", i)
	}
	// A scene may list a node, or a node and its parent, many times.
	s.visits++
	if s.visits > MaxStageNodeVisits(len(s.doc.Nodes)) {
		return fmt.Errorf("model3d: the scene visits more than %d nodes of a %d-node model", MaxStageNodeVisits(len(s.doc.Nodes)), len(s.doc.Nodes))
	}
	return nil
}

// endCall joins the call's passes into the stage.
func (s *stageReader) endCall() {
	s.join()
	for k := s.call.layer - StageLayerFirst + 1; k < len(s.stage.layers); k++ {
		s.stage.layers[k] = len(s.stage.Groups)
	}
}

// endBuild checks that something is drawn and notes what is not.
func (s *stageReader) endBuild() error {
	if len(s.stage.Groups) == 0 {
		return errors.New("model3d: the model has nothing to draw")
	}
	for kind, count := range s.skipped {
		s.stage.Notes = append(s.stage.Notes, fmt.Sprintf("%d primitive(s) with %s are not drawn", count, kind))
	}
	slices.Sort(s.stage.Notes)
	return nil
}

// join appends the call's opaque pass, then its blended pass, to the stage.
// The stage's arrays are made at the size the passes add up to: appending
// draw by draw grew them by doubling and copied them each time.
func (s *stageReader) join() {
	st := s.stage
	vertices, indices := len(st.Vertices), len(st.Indices)
	for i := range s.passes {
		vertices += s.passes[i].vertexCount * StageVertexStride
		indices += len(s.passes[i].indices)
	}
	st.Vertices = slices.Grow(st.Vertices, vertices-len(st.Vertices))
	st.Indices = slices.Grow(st.Indices, indices-len(st.Indices))
	for i := range s.passes {
		p := &s.passes[i]
		base := uint32(len(st.Vertices) / StageVertexStride)
		firstIndex := len(st.Indices)
		for _, chunk := range p.vertices {
			st.Vertices = append(st.Vertices, chunk...)
		}
		for _, index := range p.indices {
			st.Indices = append(st.Indices, base+index)
		}
		for _, morph := range p.morphs {
			morph.first += int(base)
			st.morphs = append(st.morphs, morph)
		}
		for _, group := range p.groups {
			group.First += firstIndex
			st.Groups = append(st.Groups, group)
		}
	}
}

// pass is the draws of one of the two passes, being merged.
type pass struct {
	// vertices are the draws' vertices, each draw's own slice, joined once at
	// the end; vertexCount is how many there are.
	vertices    [][]float32
	vertexCount int
	indices     []uint32
	groups      []StageGroup
	morphs      []stageMorph // first is the draw's first vertex in this pass
}

type stageReader struct {
	decode bool
	glb    []byte
	// textureOf maps a glTF texture to its index in Stage.Textures.
	textureOf []int
	doc       *gltf
	rd        *reader
	stage     *Stage
	skinBase  map[int]int // glTF skin -> index of its first joint in Stage.Joints
	call      struct{ scene, layer, defaultLayer int }
	visits    int
	// drawOrder is the call's nodes in reading order, drawAt the next one.
	drawOrder []int
	drawAt    int
	// What the animations share while they are read.
	animRead    map[int][]float32
	channels    int
	withoutNode int
	vertices    int            // the vertices of every draw so far
	skipped     map[string]int // primitives not drawn, by what they are
	// passes holds the call's opaque draws, then its blended ones.
	passes [2]pass
}

func (s *stageReader) readTextures() error {
	if len(s.doc.Textures) > MaxStageGLTFTextures {
		return fmt.Errorf("model3d: %d textures exceed MaxStageGLTFTextures %d", len(s.doc.Textures), MaxStageGLTFTextures)
	}
	type key struct{ source, mag, min, wrapS, wrapT int }
	known := map[key]int{}
	var sources []int // the images to decode, in order of first use
	s.textureOf = make([]int, len(s.doc.Textures))
	for i, spec := range s.doc.Textures {
		if spec.Source == nil || *spec.Source < 0 || *spec.Source >= len(s.doc.Images) {
			return fmt.Errorf("model3d: texture %d has no valid source", i)
		}
		tex := StageTexture{MagFilter: 9728, MinFilter: 9728, WrapS: 10497, WrapT: 10497}
		if spec.Sampler != nil {
			if *spec.Sampler < 0 || *spec.Sampler >= len(s.doc.Samplers) {
				return fmt.Errorf("model3d: texture %d sampler out of range", i)
			}
			sampler := s.doc.Samplers[*spec.Sampler]
			tex.MagFilter = sampler.MagFilter
			tex.MinFilter = sampler.MinFilter
			tex.WrapS = orRepeat(sampler.WrapS)
			tex.WrapT = orRepeat(sampler.WrapT)
		}
		k := key{*spec.Source, tex.MagFilter, tex.MinFilter, tex.WrapS, tex.WrapT}
		index, ok := known[k]
		if !ok {
			if len(s.stage.Textures) >= MaxStageTextures {
				return fmt.Errorf("model3d: more than MaxStageTextures %d textures", MaxStageTextures)
			}
			tex.Image = nil // filled once the images are decoded
			s.stage.Textures = append(s.stage.Textures, tex)
			index = len(s.stage.Textures) - 1
			known[k] = index
			if !slices.Contains(sources, *spec.Source) {
				sources = append(sources, *spec.Source)
			}
		}
		s.textureOf[i] = index
	}
	images, err := s.decodeImages(sources)
	if err != nil {
		return err
	}
	for k, index := range known {
		if s.decode {
			s.stage.Textures[index].Image = images[k.source]
			continue
		}
		s.stage.Textures[index].Source = s.sourceOf(k.source)
	}
	return nil
}

// sourceOf is the range of the glb an image's bytes are in. The image's view is
// a slice of the glb, so its offset is how much capacity it has lost.
func (s *stageReader) sourceOf(source int) StageImageSource {
	view, _ := s.rd.bufferView(*s.doc.Images[source].BufferView)
	return StageImageSource{Offset: cap(s.glb) - cap(view.data), Length: len(view.data)}
}

// decodeImages decodes the images, a few at a time: it is most of the time
// a stage takes to load. The sizes are checked before anything is decoded.
func (s *stageReader) decodeImages(sources []int) (map[int]image.Image, error) {
	views := make([][]byte, len(sources))
	decoded := 0
	for i, source := range sources {
		spec := s.doc.Images[source]
		if spec.BufferView == nil {
			return nil, fmt.Errorf("model3d: image %d is not embedded in the glb", source)
		}
		view, err := s.rd.bufferView(*spec.BufferView)
		if err != nil {
			return nil, fmt.Errorf("model3d: image %d: %w", source, err)
		}
		cfg, _, err := image.DecodeConfig(bytes.NewReader(view.data))
		if err != nil {
			return nil, fmt.Errorf("model3d: image %d: %w", source, err)
		}
		if cfg.Width < 1 || cfg.Height < 1 || cfg.Width > MaxStageTextureSize || cfg.Height > MaxStageTextureSize {
			return nil, fmt.Errorf("model3d: image %d is %dx%d, over MaxStageTextureSize %d", source, cfg.Width, cfg.Height, MaxStageTextureSize)
		}
		decoded += 4 * cfg.Width * cfg.Height
		if decoded > MaxStageDecodedBytes {
			return nil, fmt.Errorf("model3d: textures decode to more than MaxStageDecodedBytes %d", MaxStageDecodedBytes)
		}
		views[i] = view.data
	}
	if !s.decode {
		// The sizes were checked above; the caller decodes.
		return map[int]image.Image{}, nil
	}
	out := make([]image.Image, len(sources))
	errs := make([]error, len(sources))
	var next atomic.Int64
	var wg sync.WaitGroup
	for range min(runtime.NumCPU(), len(sources)) {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				i := int(next.Add(1)) - 1
				if i >= len(sources) {
					return
				}
				out[i], _, errs[i] = image.Decode(bytes.NewReader(views[i]))
			}
		}()
	}
	wg.Wait()
	images := map[int]image.Image{}
	for i, source := range sources {
		if errs[i] != nil {
			return nil, fmt.Errorf("model3d: image %d: %w", source, errs[i])
		}
		images[source] = out[i]
	}
	return images, nil
}

func orRepeat(wrap int) int {
	if wrap == 0 {
		return 10497
	}
	return wrap
}

func (s *stageReader) readNodes() error {
	count := len(s.doc.Nodes)
	if count > MaxStageNodes {
		return fmt.Errorf("model3d: %d nodes exceed MaxStageNodes %d", count, MaxStageNodes)
	}
	st := s.stage
	st.Nodes = make([]StageNode, count)
	for i, spec := range s.doc.Nodes {
		st.Nodes[i] = StageNode{Parent: -1, Rotation: [4]float32{0, 0, 0, 1}, Scale: [3]float32{1, 1, 1}}
		err := readStageTRS(&st.Nodes[i], spec)
		if err != nil {
			return fmt.Errorf("model3d: node %d: %w", i, err)
		}
		st.Nodes[i].Weights = s.restWeights(spec)
	}
	for i, spec := range s.doc.Nodes {
		for _, child := range spec.Children {
			if child < 0 || child >= count {
				return fmt.Errorf("model3d: node %d has child %d out of range", i, child)
			}
			if st.Nodes[child].Parent != -1 {
				return fmt.Errorf("model3d: node %d has two parents", child)
			}
			st.Nodes[child].Parent = i
		}
	}
	for i := range st.Nodes {
		if st.Nodes[i].Parent == -1 {
			st.order = append(st.order, i)
		}
	}
	for next := 0; next < len(st.order); next++ {
		st.order = append(st.order, s.doc.Nodes[st.order[next]].Children...)
	}
	if len(st.order) != count {
		return errors.New("model3d: the node hierarchy has a cycle")
	}
	return nil
}

// restWeights are a node's morph target weights at rest: its own, else its
// mesh's (model.go:1217-1223), as a copy the animations can write.
func (s *stageReader) restWeights(spec gltfNode) []float32 {
	weights := spec.Weights
	if len(weights) == 0 && spec.Mesh != nil && *spec.Mesh >= 0 && *spec.Mesh < len(s.doc.Meshes) {
		weights = s.doc.Meshes[*spec.Mesh].Weights
	}
	return slices.Clone(weights)
}

func readStageTRS(n *StageNode, spec gltfNode) error {
	if spec.Matrix != nil {
		if len(spec.Matrix) != 16 {
			return errors.New("matrix must hold 16 numbers")
		}
		var matrix [16]float32
		copy(matrix[:], spec.Matrix)
		n.Matrix = &matrix
	}
	if spec.Translation != nil {
		if len(spec.Translation) != 3 {
			return errors.New("translation must hold 3 numbers")
		}
		copy(n.Translation[:], spec.Translation)
	}
	if spec.Scale != nil {
		if len(spec.Scale) != 3 {
			return errors.New("scale must hold 3 numbers")
		}
		copy(n.Scale[:], spec.Scale)
	}
	if spec.Rotation != nil {
		if len(spec.Rotation) != 4 {
			return errors.New("rotation must hold 4 numbers")
		}
		copy(n.Rotation[:], spec.Rotation)
	}
	rotation, ok := normalize(n.Rotation)
	if !ok {
		return errors.New("rotation is a zero quaternion")
	}
	n.Rotation = rotation
	return nil
}

// MaxStageNodeVisits is how many nodes the walk of one draw call may visit in
// a model of n nodes: each node once, with room for a node listed by two roots.
func MaxStageNodeVisits(n int) int {
	return 4*n + 16
}

// drawNode reads the mesh of node i, when it is in the call's layer.
func (s *stageReader) drawNode(i int) error {
	spec := s.doc.Nodes[i]
	layer := s.call.defaultLayer
	if spec.Extras.LayerNumber != nil {
		layer = int(*spec.Extras.LayerNumber)
	}
	if spec.Mesh == nil || layer != s.call.layer {
		return nil
	}
	if *spec.Mesh < 0 || *spec.Mesh >= len(s.doc.Meshes) {
		return fmt.Errorf("model3d: node %d mesh %d out of range", i, *spec.Mesh)
	}
	mesh := s.doc.Meshes[*spec.Mesh]
	for p, prim := range mesh.Primitives {
		err := s.readDraw(i, mesh, prim)
		if err != nil {
			return fmt.Errorf("model3d: node %d primitive %d: %w", i, p, err)
		}
	}
	return nil
}

func (s *stageReader) readDraw(node int, mesh gltfMesh, spec gltfPrimitive) error {
	// Ikemen GO draws no primitive without material (model.go:1832-1925).
	if spec.Material == nil {
		return nil
	}
	if *spec.Material < 0 || *spec.Material >= len(s.doc.Materials) {
		return fmt.Errorf("material %d out of range", *spec.Material)
	}
	if s.stage.Draws >= MaxStageDraws {
		return fmt.Errorf("more than MaxStageDraws %d draws", MaxStageDraws)
	}
	material := s.doc.Materials[*spec.Material]
	state := StageState{Texture: -1, Factor: [4]float32{1, 1, 1, 1}, DoubleSided: material.DoubleSided}
	state.Add = s.doc.Nodes[node].Extras.Trans == "ADD"
	err := s.readMaterial(material, &state)
	if err != nil {
		return err
	}
	indices, vertices, morph, err := s.readGeometry(node, spec, state.Texture >= 0)
	if err != nil {
		return err
	}
	if len(indices) == 0 {
		return nil
	}
	s.stage.Draws++
	which := 0
	if state.Blended() {
		which = 1
	}
	p := &s.passes[which]
	if morph != nil {
		morph.first = p.vertexCount
		p.morphs = append(p.morphs, *morph)
	}
	p.add(state, indices, vertices)
	return nil
}

// add appends a draw, merged into the last group when its state is the same.
func (p *pass) add(state StageState, indices []uint32, vertices []float32) {
	base := uint32(p.vertexCount)
	p.vertices = append(p.vertices, vertices)
	p.vertexCount += len(vertices) / StageVertexStride
	first := len(p.indices)
	for _, index := range indices {
		p.indices = append(p.indices, base+index)
	}
	last := len(p.groups) - 1
	if last >= 0 && p.groups[last].StageState == state {
		p.groups[last].Count += len(indices)
		return
	}
	p.groups = append(p.groups, StageGroup{StageState: state, First: first, Count: len(indices)})
}

func (s *stageReader) readMaterial(material gltfMaterial, state *StageState) error {
	switch material.AlphaMode {
	case "BLEND":
		state.Mode = ModeBlend
	case "MASK":
		state.Mode = ModeMask
		state.Cutoff = 0.5
		if material.AlphaCutoff != nil {
			state.Cutoff = *material.AlphaCutoff
		}
	}
	if material.PBR == nil {
		return nil
	}
	if material.PBR.BaseColorFactor != nil {
		if len(material.PBR.BaseColorFactor) != 4 {
			return errors.New("baseColorFactor must hold 4 numbers")
		}
		copy(state.Factor[:], material.PBR.BaseColorFactor)
	}
	texture := material.PBR.BaseColorTexture
	if texture != nil {
		if texture.Index < 0 || texture.Index >= len(s.textureOf) {
			return fmt.Errorf("texture %d out of range", texture.Index)
		}
		state.Texture = s.textureOf[texture.Index]
	}
	return nil
}

// primitiveNames are the glTF primitive modes that are not drawn here.
var primitiveNames = map[int]string{0: "points", 1: "lines", 2: "line loops", 3: "line strips"}

// readGeometry returns the triangle indices and the vertices of a primitive:
// a strip or a fan is turned into a triangle list; points, lines and a
// primitive without indices are noted and not drawn (nil indices).
func (s *stageReader) readGeometry(node int, spec gltfPrimitive, textured bool) ([]uint32, []float32, *stageMorph, error) {
	mode := 4
	if spec.Mode != nil {
		mode = *spec.Mode
	}
	if mode < 4 || mode > 6 {
		name, known := primitiveNames[mode]
		if !known {
			name = fmt.Sprintf("mode %d", mode)
		}
		s.skipped[name]++
		return nil, nil, nil, nil
	}
	if spec.Indices == nil {
		s.skipped["no indices"]++
		return nil, nil, nil, nil
	}
	indexAcc, err := s.rd.accessor(*spec.Indices, "SCALAR")
	if err != nil {
		return nil, nil, nil, err
	}
	if mode == 4 && indexAcc.count%3 != 0 {
		return nil, nil, nil, fmt.Errorf("%d indices are not a whole number of triangles", indexAcc.count)
	}
	// The totals are checked before what they bound is allocated.
	if mode == 4 {
		s.stage.Triangles += indexAcc.count / 3
	} else {
		s.stage.Triangles += max(indexAcc.count-2, 0)
	}
	if s.stage.Triangles > MaxStageTriangles {
		return nil, nil, nil, fmt.Errorf("more than MaxStageTriangles %d triangles", MaxStageTriangles)
	}
	position, err := s.rd.attribute(spec, "POSITION", "VEC3")
	if err != nil {
		return nil, nil, nil, err
	}
	s.vertices += position.count
	if s.vertices > MaxStageVertices {
		return nil, nil, nil, fmt.Errorf("more than MaxStageVertices %d vertices", MaxStageVertices)
	}
	indices, err := indexAcc.uints("indices", typeU8, typeU16, typeU32)
	if err != nil {
		return nil, nil, nil, err
	}
	positions, err := position.floats("POSITION", false)
	if err != nil {
		return nil, nil, nil, err
	}
	for _, index := range indices {
		if int(index) >= position.count {
			return nil, nil, nil, fmt.Errorf("index %d out of range (%d vertices)", index, position.count)
		}
	}
	indices = triangulate(mode, indices)
	morph, err := s.readMorph(node, spec, positions, position.count)
	if err != nil {
		return nil, nil, nil, err
	}
	vertices := make([]float32, StageVertexStride*position.count)
	for i := 0; i < position.count; i++ {
		v := vertices[StageVertexStride*i : StageVertexStride*(i+1)]
		copy(v[StageVertexPosition:], positions[3*i:3*i+3])
		v[StageVertexNode] = float32(node)
		v[StageVertexColor+0], v[StageVertexColor+1], v[StageVertexColor+2], v[StageVertexColor+3] = 1, 1, 1, 1
	}
	err = s.readAttributes(spec, vertices, position.count)
	if err != nil {
		return nil, nil, nil, err
	}
	if s.doc.Nodes[node].Skin != nil {
		err = s.readSkinning(*s.doc.Nodes[node].Skin, spec, vertices, position.count)
		if err != nil {
			return nil, nil, nil, err
		}
	}
	err = s.transformUVs(spec, vertices, textured)
	if err != nil {
		return nil, nil, nil, err
	}
	return indices, vertices, morph, nil
}

// triangulate turns the indices of a triangle strip (5) or fan (6) into a
// triangle list; a list (4) is returned as it is. The strip's odd triangles
// are turned over, so that all face the same way.
func triangulate(mode int, indices []uint32) []uint32 {
	if mode == 4 || len(indices) < 3 {
		if mode == 4 {
			return indices
		}
		return nil
	}
	out := make([]uint32, 0, 3*(len(indices)-2))
	for i := 0; i+2 < len(indices); i++ {
		switch {
		case mode == 6:
			out = append(out, indices[0], indices[i+1], indices[i+2])
		case i%2 == 0:
			out = append(out, indices[i], indices[i+1], indices[i+2])
		default:
			out = append(out, indices[i+1], indices[i], indices[i+2])
		}
	}
	return out
}

// readMorph keeps the morph targets of a primitive whose node has weights:
// the positions at weight 0 and the position delta of each target, which Play
// sums by the animated weights. A primitive that no weight can move has none.
func (s *stageReader) readMorph(node int, spec gltfPrimitive, positions []float32, count int) (*stageMorph, error) {
	if len(spec.Targets) > MaxStageMorphTargets {
		return nil, fmt.Errorf("%d morph targets exceed MaxStageMorphTargets %d", len(spec.Targets), MaxStageMorphTargets)
	}
	weights := s.stage.Nodes[node].Weights
	if len(weights) == 0 {
		return nil, nil
	}
	m := &stageMorph{node: node, count: count, targets: len(spec.Targets), applied: make([]float32, len(weights))}
	m.deltas = make([][]float32, len(spec.Targets))
	found := false
	for k, target := range spec.Targets {
		idx, ok := target["POSITION"]
		if !ok {
			continue
		}
		acc, err := s.rd.accessor(idx, "VEC3")
		if err != nil {
			return nil, fmt.Errorf("morph target %d: %w", k, err)
		}
		if acc.count != count {
			return nil, fmt.Errorf("morph target %d has %d positions for %d vertices", k, acc.count, count)
		}
		m.deltas[k], err = acc.floats("morph POSITION", false)
		if err != nil {
			return nil, err
		}
		found = true
	}
	if !found {
		return nil, nil
	}
	m.base = slices.Clone(positions)
	return m, nil
}

func (s *stageReader) readAttributes(spec gltfPrimitive, vertices []float32, count int) error {
	_, hasUV := spec.Attributes["TEXCOORD_0"]
	if hasUV {
		uv, err := s.rd.attribute(spec, "TEXCOORD_0", "VEC2")
		if err != nil {
			return err
		}
		if uv.count != count {
			return errors.New("TEXCOORD_0 count differs from POSITION")
		}
		values, err := uv.floats("TEXCOORD_0", true)
		if err != nil {
			return err
		}
		for i := 0; i < count; i++ {
			copy(vertices[StageVertexStride*i+StageVertexUV:], values[2*i:2*i+2])
		}
	}
	idx, hasColor := spec.Attributes["COLOR_0"]
	if !hasColor {
		return nil
	}
	typ := "VEC4"
	if idx >= 0 && idx < len(s.doc.Accessors) && s.doc.Accessors[idx].Type == "VEC3" {
		typ = "VEC3"
	}
	color, err := s.rd.attribute(spec, "COLOR_0", typ)
	if err != nil {
		return err
	}
	if color.count != count {
		return errors.New("COLOR_0 count differs from POSITION")
	}
	values, err := color.floats("COLOR_0", true)
	if err != nil {
		return err
	}
	for i := 0; i < count; i++ {
		copy(vertices[StageVertexStride*i+StageVertexColor:StageVertexStride*i+StageVertexColor+color.comps], values[i*color.comps:(i+1)*color.comps])
	}
	return nil
}

// readSkinning fills the joints and weights of the vertices from skin, whose
// joints are added to the stage's the first time it is used.
func (s *stageReader) readSkinning(skin int, spec gltfPrimitive, vertices []float32, count int) error {
	base, err := s.addSkin(skin)
	if err != nil {
		return err
	}
	jointAcc, err := s.rd.attribute(spec, "JOINTS_0", "VEC4")
	if err != nil {
		return err
	}
	weightAcc, err := s.rd.attribute(spec, "WEIGHTS_0", "VEC4")
	if err != nil {
		return err
	}
	if jointAcc.count != count || weightAcc.count != count {
		return errors.New("JOINTS_0 or WEIGHTS_0 count differs from POSITION")
	}
	joints, err := jointAcc.uints("JOINTS_0", typeU8, typeU16)
	if err != nil {
		return err
	}
	weights, err := weightAcc.floats("WEIGHTS_0", true)
	if err != nil {
		return err
	}
	jointCount := len(s.doc.Skins[skin].Joints)
	for i := 0; i < count; i++ {
		v := vertices[StageVertexStride*i : StageVertexStride*(i+1)]
		for k := 0; k < 4; k++ {
			if weights[4*i+k] != 0 && int(joints[4*i+k]) >= jointCount {
				return fmt.Errorf("JOINTS_0 refers to joint %d of %d", joints[4*i+k], jointCount)
			}
			v[StageVertexJoints+k] = float32(len(s.stage.Nodes) + base + int(joints[4*i+k]))
			v[StageVertexWeights+k] = weights[4*i+k]
		}
	}
	return nil
}

// addSkin adds the joints of skin to the stage once and returns the index of
// its first.
func (s *stageReader) addSkin(skin int) (int, error) {
	known, ok := s.skinBase[skin]
	if ok {
		return known, nil
	}
	if skin < 0 || skin >= len(s.doc.Skins) {
		return 0, fmt.Errorf("skin %d out of range", skin)
	}
	spec := s.doc.Skins[skin]
	if len(s.stage.Joints)+len(spec.Joints) > MaxStageJoints {
		return 0, fmt.Errorf("more than MaxStageJoints %d joints", MaxStageJoints)
	}
	inverse := make([]float32, 16*len(spec.Joints))
	for i := range spec.Joints {
		copy(inverse[16*i:], identity[:])
	}
	if spec.InverseBindMatrices != nil {
		acc, err := s.rd.accessor(*spec.InverseBindMatrices, "MAT4")
		if err != nil {
			return 0, err
		}
		if acc.count != len(spec.Joints) {
			return 0, fmt.Errorf("%d inverse bind matrices for %d joints", acc.count, len(spec.Joints))
		}
		inverse, err = acc.floats("inverseBindMatrices", false)
		if err != nil {
			return 0, err
		}
	}
	base := len(s.stage.Joints)
	for i, node := range spec.Joints {
		if node < 0 || node >= len(s.stage.Nodes) {
			return 0, fmt.Errorf("skin joint %d out of range", node)
		}
		joint := StageJoint{Node: node}
		copy(joint.Inverse[:], inverse[16*i:16*i+16])
		s.stage.Joints = append(s.stage.Joints, joint)
	}
	s.skinBase[skin] = base
	return base, nil
}

// transformUVs applies the base colour texture's KHR_texture_transform, except
// one that only swaps the axes (see onlySwapsAxes), whose coordinates stay as
// the file has them (decision 204).
func (s *stageReader) transformUVs(spec gltfPrimitive, vertices []float32, textured bool) error {
	material := s.doc.Materials[*spec.Material]
	if !textured || material.PBR == nil || material.PBR.BaseColorTexture == nil {
		return nil
	}
	transform := material.PBR.BaseColorTexture.Extensions.Transform
	if transform == nil {
		return nil
	}
	offset := []float32{0, 0}
	scale := []float32{1, 1}
	if transform.Offset != nil {
		if len(transform.Offset) != 2 {
			return errors.New("KHR_texture_transform offset must hold 2 numbers")
		}
		offset = transform.Offset
	}
	if transform.Scale != nil {
		if len(transform.Scale) != 2 {
			return errors.New("KHR_texture_transform scale must hold 2 numbers")
		}
		scale = transform.Scale
	}
	if onlySwapsAxes(offset, transform.Rotation, scale) {
		return nil
	}
	for i := 0; i < len(vertices); i += StageVertexStride {
		uv := vertices[i+StageVertexUV : i+StageVertexUV+2]
		uv[0], uv[1] = textureTransform(uv[0], uv[1], offset, transform.Rotation, scale)
	}
	return nil
}

// onlySwapsAxes says whether a texture transform is a quarter turn with the T
// axis mirrored and no offset: (u, v) becomes (-v, -u), all of the image is out
// of 0..1. The four cvs2 stages have it on every material: Ikemen GO did not read
// it until 931a6f47 (2025-01-12) and drew them clean, and smears them since. It is
// left out, an exception to the reference version (decision 204).
func onlySwapsAxes(offset []float32, rotation float32, scale []float32) bool {
	near := func(a, b float32) bool { return math.Abs(float64(a-b)) < 1e-4 }
	return near(rotation, math.Pi/2) && near(scale[0], 1) && near(scale[1], -1) && near(offset[0], 0) && near(offset[1], 0)
}

// textureTransform is a point under a KHR_texture_transform: scaled, turned
// counter-clockwise as the image is seen (v goes down), then moved. It is what
// the examples of the extension's text give and what Ikemen GO does
// (src/model.go:1518-1530 @ 54d4148a); the GLSL listing of the same text turns
// the other way, a known mistake (KhronosGroup/glTF issue 1563).
func textureTransform(u, v float32, offset []float32, rotation float32, scale []float32) (float32, float32) {
	c := float32(math.Cos(float64(rotation)))
	sn := float32(math.Sin(float64(rotation)))
	return c*scale[0]*u + sn*scale[1]*v + offset[0], -sn*scale[0]*u + c*scale[1]*v + offset[1]
}
