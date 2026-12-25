package model3d

import (
	"bytes"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"reflect"
	"strings"
	"testing"
)

// stagePNG is a 2x2 opaque PNG: the texture of the test stages.
func stagePNG(t testing.TB) []byte {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, 2, 2))
	img.Set(0, 0, color.NRGBA{255, 0, 0, 255})
	var out bytes.Buffer
	err := png.Encode(&out, img)
	if err != nil {
		t.Fatal(err)
	}
	return out.Bytes()
}

// quad is one stage primitive of the test stages: a material index and a
// translation of its node.
type quad struct {
	material int
	at       [3]any
	extras   map[string]any
	scale    []any
}

// stageDoc builds a stage glb: every quad is a node with a one-triangle mesh.
// parents maps a quad index to the index of the node that is its parent.
func stageDoc(t testing.TB, materials []any, quads []quad, roots []any, links map[int][]any) []byte {
	b := &builder{}
	pos := b.add(f32s(0, 0, 0, 1, 0, 0, 0, 1, 0), typeF32, "VEC3", 3, nil)
	idx := b.add(u16s(0, 1, 2), typeU16, "SCALAR", 3, nil)
	img := stagePNG(t)
	b.views = append(b.views, map[string]any{"buffer": 0, "byteOffset": len(b.bin), "byteLength": len(img)})
	b.bin = append(b.bin, img...)
	imageView := len(b.views) - 1
	var nodes []any
	var meshes []any
	for i, q := range quads {
		node := map[string]any{"name": "q", "mesh": i, "translation": q.at[:]}
		if q.scale != nil {
			node["scale"] = q.scale
		}
		if q.extras != nil {
			node["extras"] = q.extras
		}
		if links[i] != nil {
			node["children"] = links[i]
		}
		nodes = append(nodes, node)
		meshes = append(meshes, map[string]any{"primitives": []any{map[string]any{
			"attributes": map[string]any{"POSITION": pos}, "indices": idx, "material": q.material,
		}}})
	}
	doc := map[string]any{
		"asset":       map[string]any{"version": "2.0"},
		"buffers":     []any{map[string]any{"byteLength": len(b.bin)}},
		"bufferViews": b.views,
		"accessors":   b.accessors,
		"nodes":       nodes,
		"meshes":      meshes,
		"materials":   materials,
		"textures":    []any{map[string]any{"source": 0}},
		"images":      []any{map[string]any{"bufferView": imageView, "mimeType": "image/png"}},
		"scenes":      []any{map[string]any{"nodes": roots}},
	}
	return assemble(t, doc, b.bin)
}

func solid(r float32) map[string]any {
	return map[string]any{"pbrMetallicRoughness": map[string]any{"baseColorFactor": []any{r, 0, 0, 1}}}
}

func blended(r float32) map[string]any {
	m := solid(r)
	m["alphaMode"] = "BLEND"
	return m
}

func factors(s *Stage) []float32 {
	var out []float32
	for _, g := range s.Groups {
		out = append(out, g.Factor[0])
	}
	return out
}

func equal(a, b []float32) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func TestParseStageDrawsOpaqueBeforeBlendedChildrenBeforeParent(t *testing.T) {
	// Factor red marks each quad: 0.1..0.5. Scene roots 0, 3 and 4.
	// Node 0 (opaque 0.1) has children 1 (blended 0.2) and 2 (opaque 0.3);
	// node 3 (opaque 0.4) is a root; node 4 is trans ADD (opaque material 0.5).
	materials := []any{solid(0.1), blended(0.2), solid(0.3), solid(0.4), solid(0.5)}
	quads := []quad{
		{0, [3]any{0, 0, 0}, nil, nil},
		{1, [3]any{0, 0, 0}, nil, nil},
		{2, [3]any{0, 0, 0}, nil, nil},
		{3, [3]any{0, 0, 0}, nil, nil},
		{4, [3]any{0, 0, 0}, map[string]any{"trans": "ADD"}, nil},
	}
	glb := stageDoc(t, materials, quads, []any{0, 3, 4}, map[int][]any{0: {1, 2}})
	stage, err := ParseStage(glb)
	if err != nil {
		t.Fatal(err)
	}
	// Opaque pass: children of node 0 (1 is blended, skipped; 2), then 0, then 3.
	// Blended pass in the same walk: 1, then the ADD node 4.
	want := []float32{0.3, 0.1, 0.4, 0.2, 0.5}
	if !equal(factors(stage), want) {
		t.Fatalf("draw order = %v, want %v", factors(stage), want)
	}
	if !stage.Groups[4].Add || stage.Groups[3].Add {
		t.Fatalf("Add flags = %v %v, want false then true on the last", stage.Groups[3].Add, stage.Groups[4].Add)
	}
	if stage.Groups[3].Mode != ModeBlend || stage.Groups[0].Mode != ModeOpaque {
		t.Fatalf("modes = %v %v", stage.Groups[0].Mode, stage.Groups[3].Mode)
	}
	if stage.Draws != 5 || stage.Triangles != 5 {
		t.Fatalf("draws, triangles = %d, %d, want 5, 5", stage.Draws, stage.Triangles)
	}
}

func TestParseStageMergesConsecutiveDrawsOfOneStateOnly(t *testing.T) {
	// Opaque pass in walk order: nodes 0, 1 (same material 0), 2 (material 1),
	// 3 (material 0 again, not consecutive with the first two).
	materials := []any{solid(0.1), solid(0.2)}
	quads := []quad{
		{0, [3]any{0, 0, 0}, nil, nil}, {0, [3]any{0, 0, 0}, nil, nil},
		{1, [3]any{0, 0, 0}, nil, nil}, {0, [3]any{0, 0, 0}, nil, nil},
	}
	stage, err := ParseStage(stageDoc(t, materials, quads, []any{0, 1, 2, 3}, nil))
	if err != nil {
		t.Fatal(err)
	}
	if len(stage.Groups) != 3 || stage.Draws != 4 {
		t.Fatalf("%d groups for %d draws, want 3 for 4", len(stage.Groups), stage.Draws)
	}
	counts := []int{stage.Groups[0].Count, stage.Groups[1].Count, stage.Groups[2].Count}
	firsts := []int{stage.Groups[0].First, stage.Groups[1].First, stage.Groups[2].First}
	if counts[0] != 6 || counts[1] != 3 || counts[2] != 3 || firsts[1] != 6 || firsts[2] != 9 {
		t.Fatalf("group ranges: counts %v firsts %v", counts, firsts)
	}
	// The second triangle of the merged group indexes the second node's vertices.
	if stage.Indices[3] != 3 || stage.Indices[5] != 5 {
		t.Fatalf("indices of the merged draw = %v, want 3..5", stage.Indices[3:6])
	}
	if stage.Vertices[StageVertexStride*3+StageVertexNode] != 1 {
		t.Fatalf("node of the second draw's first vertex = %v, want 1", stage.Vertices[StageVertexStride*3+StageVertexNode])
	}
}

func TestStageWorldsFollowTheParentChainAndTheNodeScale(t *testing.T) {
	materials := []any{solid(1)}
	quads := []quad{
		{0, [3]any{1, 2, 3}, nil, nil},
		{0, [3]any{10, 0, 0}, nil, []any{-1, 1, 1}},
	}
	stage, err := ParseStage(stageDoc(t, materials, quads, []any{0}, map[int][]any{0: {1}}))
	if err != nil {
		t.Fatal(err)
	}
	worlds := make([]float32, 16*stage.MatrixCount())
	stage.Worlds(worlds)
	// Parent: translation (1,2,3). Child: parent * T(10,0,0) * S(-1,1,1).
	parent, child := worlds[0:16], worlds[16:32]
	if !equal(parent[12:15], []float32{1, 2, 3}) {
		t.Fatalf("parent translation = %v", parent[12:15])
	}
	if !equal(child[12:15], []float32{11, 2, 3}) || child[0] != -1 || child[5] != 1 {
		t.Fatalf("child matrix = %v, want translation (11,2,3) and x scale -1", child)
	}
	// A mirrored node has a negative determinant: the front of its triangles flips.
	if determinant(*(*[16]float32)(child)) >= 0 || determinant(*(*[16]float32)(parent)) <= 0 {
		t.Fatal("only the mirrored child must have a negative determinant")
	}
}

func determinant(m [16]float32) float32 {
	return m[0]*(m[5]*m[10]-m[9]*m[6]) - m[4]*(m[1]*m[10]-m[9]*m[2]) + m[8]*(m[1]*m[6]-m[5]*m[2])
}

func TestParseStageRefusesGarbage(t *testing.T) {
	_, err := ParseStage([]byte("not a glb"))
	if err == nil {
		t.Fatal("garbage must be refused")
	}
}

func TestStageMaterialDefaults(t *testing.T) {
	materials := []any{
		map[string]any{"alphaMode": "MASK"},
		map[string]any{"alphaMode": "MASK", "alphaCutoff": 0.25, "doubleSided": true},
		map[string]any{},
	}
	quads := []quad{{0, [3]any{0, 0, 0}, nil, nil}, {1, [3]any{0, 0, 0}, nil, nil}, {2, [3]any{0, 0, 0}, nil, nil}}
	stage, err := ParseStage(stageDoc(t, materials, quads, []any{0, 1, 2}, nil))
	if err != nil {
		t.Fatal(err)
	}
	g := stage.Groups
	if g[0].Mode != ModeMask || g[0].Cutoff != 0.5 || g[0].DoubleSided {
		t.Fatalf("default mask = %+v", g[0])
	}
	if g[1].Cutoff != 0.25 || !g[1].DoubleSided {
		t.Fatalf("explicit mask = %+v", g[1])
	}
	if g[2].Mode != ModeOpaque || g[2].Cutoff != 0 || g[2].Factor != [4]float32{1, 1, 1, 1} || g[2].Texture != -1 {
		t.Fatalf("opaque default = %+v", g[2])
	}
}

// skinMorphGLB is a stage with one triangle (0,0,0) (1,0,0) (0,1,0) whose mesh
// has a morph target moving every vertex by (2,0,0) at the default weight 0.5,
// skinned to a joint node placed at (0,5,0) with an inverse bind matrix that
// translates by (0,-1,0).
func skinMorphGLB(t testing.TB, skinned bool) []byte {
	b := &builder{}
	pos := b.add(f32s(0, 0, 0, 1, 0, 0, 0, 1, 0), typeF32, "VEC3", 3, nil)
	delta := b.add(f32s(2, 0, 0, 2, 0, 0, 2, 0, 0), typeF32, "VEC3", 3, nil)
	idx := b.add(u16s(0, 1, 2), typeU16, "SCALAR", 3, nil)
	jts := b.add([]byte{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0}, typeU8, "VEC4", 3, nil)
	wts := b.add(f32s(1, 0, 0, 0, 1, 0, 0, 0, 1, 0, 0, 0), typeF32, "VEC4", 3, nil)
	ibm := b.add(f32s(1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1, 0, 0, -1, 0, 1), typeF32, "MAT4", 1, nil)
	attributes := map[string]any{"POSITION": pos}
	node := map[string]any{"name": "mesh", "mesh": 0}
	if skinned {
		attributes["JOINTS_0"], attributes["WEIGHTS_0"] = jts, wts
		node["skin"] = 0
	}
	doc := map[string]any{
		"asset":       map[string]any{"version": "2.0"},
		"buffers":     []any{map[string]any{"byteLength": len(b.bin)}},
		"bufferViews": b.views,
		"accessors":   b.accessors,
		"nodes":       []any{node, map[string]any{"name": "joint", "translation": []any{0, 5, 0}}},
		"skins":       []any{map[string]any{"joints": []any{1}, "inverseBindMatrices": ibm}},
		"meshes": []any{map[string]any{
			"weights": []any{0.5},
			"primitives": []any{map[string]any{
				"attributes": attributes, "indices": idx, "material": 0,
				"targets": []any{map[string]any{"POSITION": delta}},
			}},
		}},
		"materials": []any{solid(1)},
		"scenes":    []any{map[string]any{"nodes": []any{0, 1}}},
	}
	return assemble(t, doc, b.bin)
}

func TestParseStageAppliesTheDefaultMorphWeights(t *testing.T) {
	stage, err := ParseStage(skinMorphGLB(t, false))
	if err != nil {
		t.Fatal(err)
	}
	// Vertex 1 is (1,0,0) + 0.5 * (2,0,0).
	got := stage.Vertices[StageVertexStride+StageVertexPosition : StageVertexStride+StageVertexPosition+3]
	if !equal(got, []float32{2, 0, 0}) {
		t.Fatalf("morphed vertex = %v, want [2 0 0]", got)
	}
}

func TestParseStageKeepsSkinJointsAndWeightsAndTheirMatrices(t *testing.T) {
	stage, err := ParseStage(skinMorphGLB(t, true))
	if err != nil {
		t.Fatal(err)
	}
	if len(stage.Nodes) != 2 || len(stage.Joints) != 1 || stage.MatrixCount() != 3 {
		t.Fatalf("nodes %d joints %d matrices %d, want 2, 1, 3", len(stage.Nodes), len(stage.Joints), stage.MatrixCount())
	}
	v := stage.Vertices[StageVertexStride : 2*StageVertexStride]
	// The joint matrix is the third (index 2: after the 2 nodes), weight 1.
	if v[StageVertexJoints] != 2 || v[StageVertexWeights] != 1 || v[StageVertexWeights+1] != 0 {
		t.Fatalf("joints %v weights %v, want joint 2 weight 1", v[StageVertexJoints:StageVertexJoints+4], v[StageVertexWeights:StageVertexWeights+4])
	}
	worlds := make([]float32, 16*stage.MatrixCount())
	stage.Worlds(worlds)
	// world(joint) = T(0,5,0); times the inverse bind T(0,-1,0) = T(0,4,0).
	if !equal(worlds[32+12:32+15], []float32{0, 4, 0}) {
		t.Fatalf("joint matrix translation = %v, want [0 4 0]", worlds[32+12:32+15])
	}
}

// view is a 320x240 stage whose model sits one unit in front of the camera
// with a 90 degree field of view: tan(fov/2) = 1, posMul = 1/120.
func testView() StageView {
	return StageView{
		LocalW: 320, LocalH: 240, FOV: math.Pi / 2, Near: 1, Far: 100,
		ZOffset: 120, Offset: [3]float32{0, 0, -1}, Scale: [3]float32{1, 1, 1},
	}
}

// screen projects a model point to the 320x240 view in pixels.
func screen(m [16]float32, x, y, z float32) (float32, float32) {
	cx := m[0]*x + m[4]*y + m[8]*z + m[12]
	cy := m[1]*x + m[5]*y + m[9]*z + m[13]
	cw := m[3]*x + m[7]*y + m[11]*z + m[15]
	return 160 + 160*cx/cw, 120 - 120*cy/cw
}

func stageNear(a, b float32) bool { return math.Abs(float64(a-b)) < 1e-3 }

func TestStageCameraMapsModelPointsToViewPixels(t *testing.T) {
	cases := []struct {
		name         string
		camX, camY   float32
		zoom, yshift float32
		point        [3]float32
		wantX, wantY float32
	}{
		// Hand computed from the backlog formulas: ndc.x = 3/4 * Q.x / -Q.z.
		{"origin at the centre", 0, 0, 1, 0, [3]float32{0, 0, 0}, 160, 120},
		{"one unit right", 0, 0, 1, 0, [3]float32{1, 0, 0}, 280, 120},
		{"one unit up", 0, 0, 1, 0, [3]float32{0, 1, 0}, 160, 0},
		// zoom 2: Q.z = -1/2, ndc.x = 3/4 * 1 / (1/2) = 1.5.
		{"zoomed", 0, 0, 2, 0, [3]float32{1, 0, 0}, 400, 120},
		// camera x 10: Q.x = -10 * posMul = -1/12, ndc.x = -1/16.
		{"camera moved", 10, 0, 1, 0, [3]float32{0, 0, 0}, 150, 120},
		// yshift 0.5: ndc.y = 0.5, py = 60.
		{"yshift", 0, 0, 1, 0.5, [3]float32{0, 0, 0}, 160, 60},
	}
	for _, c := range cases {
		view := testView()
		view.YShift = c.yshift
		view.ZOffset = float32(math.Trunc(120 - 120*float64(c.yshift))) // the ground line the stage library resolves from the model's place
		m := view.Matrix(StageCamera{X: c.camX, Y: c.camY, Zoom: c.zoom})
		x, y := screen(m, c.point[0], c.point[1], c.point[2])
		if !stageNear(x, c.wantX) || !stageNear(y, c.wantY) {
			t.Errorf("%s: got (%v, %v), want (%v, %v)", c.name, x, y, c.wantX, c.wantY)
		}
	}
}

// texturedCorners reads a stage of one textured quad whose material carries
// the given KHR_texture_transform, and returns the texture coordinates of its
// corners, (0,0) (1,0) (0,1) (1,1) in the file.
func texturedCorners(t *testing.T, transform map[string]any) []float32 {
	t.Helper()
	b := &builder{}
	pos := b.add(f32s(0, 0, 0, 1, 0, 0, 0, 1, 0, 1, 1, 0), typeF32, "VEC3", 4, nil)
	uv := b.add(f32s(0, 0, 1, 0, 0, 1, 1, 1), typeF32, "VEC2", 4, nil)
	idx := b.add(u16s(0, 1, 2, 1, 3, 2), typeU16, "SCALAR", 6, nil)
	img := stagePNG(t)
	b.views = append(b.views, map[string]any{"buffer": 0, "byteOffset": len(b.bin), "byteLength": len(img)})
	b.bin = append(b.bin, img...)
	texture := map[string]any{"index": 0, "extensions": map[string]any{"KHR_texture_transform": transform}}
	doc := map[string]any{
		"asset": map[string]any{"version": "2.0"}, "buffers": []any{map[string]any{"byteLength": len(b.bin)}},
		"bufferViews": b.views, "accessors": b.accessors,
		"nodes": []any{map[string]any{"mesh": 0}},
		"meshes": []any{map[string]any{"primitives": []any{map[string]any{
			"attributes": map[string]any{"POSITION": pos, "TEXCOORD_0": uv}, "indices": idx, "material": 0,
		}}}},
		"materials": []any{map[string]any{"pbrMetallicRoughness": map[string]any{"baseColorTexture": texture}}},
		"textures":  []any{map[string]any{"source": 0}},
		"images":    []any{map[string]any{"bufferView": len(b.views) - 1, "mimeType": "image/png"}},
		"scenes":    []any{scene(0)},
	}
	stage, err := ParseStage(assemble(t, doc, b.bin))
	if err != nil {
		t.Fatal(err)
	}
	var corners []float32
	for i := StageVertexUV; i < len(stage.Vertices); i += StageVertexStride {
		corners = append(corners, stage.Vertices[i], stage.Vertices[i+1])
	}
	return corners
}

func TestParseStageAppliesTheTextureTransform(t *testing.T) {
	const quarter = 1.57079632679
	untouched := []float32{0, 0, 1, 0, 0, 1, 1, 1}
	cases := []struct {
		name      string
		transform map[string]any
		want      []float32
	}{
		// The example of the extension's text: "utilizes only the lower left quadrant of the
		// source image, rotated clockwise 90 degrees" (v goes down, so that quadrant is u 0..0.5, v 0.5..1).
		{"the example of the glTF text", map[string]any{"offset": []any{0, 1}, "rotation": quarter, "scale": []any{0.5, 0.5}},
			[]float32{0, 1, 0, 0.5, 0.5, 1, 0.5, 0.5}},
		// Its second example: "inverts the T axis".
		{"the T axis inverted", map[string]any{"offset": []any{0, 1}, "scale": []any{1, -1}}, []float32{0, 1, 1, 1, 0, 0, 1, 0}},
		{"a tiling", map[string]any{"scale": []any{4, 2}}, []float32{0, 0, 4, 0, 0, 2, 4, 2}},
		{"a quarter turn alone", map[string]any{"rotation": quarter}, []float32{0, 0, 0, -1, 1, 0, 1, -1}},
		// The numbers of the cvs2 stages, clean only with the coordinates as the file has them (decision 204).
		{"the axes swapped", map[string]any{"offset": []any{-6.552203224430286e-12, 7.549789955682512e-08}, "rotation": 1.5707999467849731, "scale": []any{1, -1}}, untouched},
		{"the axes swapped and moved", map[string]any{"offset": []any{1, 1}, "rotation": quarter, "scale": []any{1, -1}}, []float32{1, 1, 1, 0, 0, 1, 0, 0}},
	}
	for _, c := range cases {
		got := texturedCorners(t, c.transform)
		if len(got) != len(c.want) {
			t.Fatalf("%s: %d coordinates, want %d", c.name, len(got), len(c.want))
		}
		for i := range got {
			if !stageNear(got[i], c.want[i]) {
				t.Errorf("%s: got %v, want %v", c.name, got, c.want)
				break
			}
		}
	}
}

// The 3D stage the native captures draw: the generator is testdata/stage3d/make_hall3d.py.
func TestParseStageReadsTheCapturesStage(t *testing.T) {
	data, err := os.ReadFile("../../testdata/stage3d/hall3d.glb")
	if err != nil {
		t.Fatal(err)
	}
	stage, err := ParseStage(data)
	if err != nil {
		t.Fatal(err)
	}
	if stage.Draws != 9 || len(stage.Groups) != 9 || stage.Triangles != 18 || len(stage.Textures) != 2 || len(stage.Joints) != 1 {
		t.Fatalf("draws %d groups %d triangles %d textures %d joints %d, want 9 9 18 2 1",
			stage.Draws, len(stage.Groups), stage.Triangles, len(stage.Textures), len(stage.Joints))
	}
	// The blended quad, then the additive one, are the last two groups.
	n := len(stage.Groups)
	if stage.Groups[n-2].Mode != ModeBlend || !stage.Groups[n-1].Add || stage.Groups[n-3].Blended() {
		t.Fatalf("last groups: %+v %+v", stage.Groups[n-2], stage.Groups[n-1])
	}
}

// primSpec is one primitive of a hand-built stage: its mode (0 means triangles
// written as 4), its indices and its material.
type primSpec struct {
	mode     int
	indices  []uint16
	material any // an index, or nil for none
}

// miniStage builds a stage of the 4 vertices (0,0,0) (1,0,0) (1,1,0) (0,1,0)
// with one node per mesh and the given scenes, nodes' extras and materials.
func miniStage(t testing.TB, prims []primSpec, extras []map[string]any, scenes []any, materials []any) []byte {
	b := &builder{}
	pos := b.add(f32s(0, 0, 0, 1, 0, 0, 1, 1, 0, 0, 1, 0), typeF32, "VEC3", 4, nil)
	var nodes, meshes []any
	for i, p := range prims {
		primitive := map[string]any{"attributes": map[string]any{"POSITION": pos}}
		if p.indices != nil {
			primitive["indices"] = b.add(u16s(p.indices...), typeU16, "SCALAR", len(p.indices), nil)
		}
		if p.mode != 0 {
			primitive["mode"] = p.mode
		}
		if p.material != nil {
			primitive["material"] = p.material
		}
		meshes = append(meshes, map[string]any{"primitives": []any{primitive}})
		node := map[string]any{"mesh": i}
		if extras != nil && extras[i] != nil {
			node["extras"] = extras[i]
		}
		nodes = append(nodes, node)
	}
	doc := map[string]any{
		"asset": map[string]any{"version": "2.0"}, "buffers": []any{map[string]any{"byteLength": len(b.bin)}},
		"bufferViews": b.views, "accessors": b.accessors, "nodes": nodes, "meshes": meshes, "materials": materials,
	}
	if scenes != nil {
		doc["scenes"] = scenes
	}
	return assemble(t, doc, b.bin)
}

func scene(nodes ...int) map[string]any {
	list := make([]any, len(nodes))
	for i, n := range nodes {
		list[i] = n
	}
	return map[string]any{"nodes": list}
}

func TestParseStageRefusesAModelWithNothingToDraw(t *testing.T) {
	materials := []any{solid(1)}
	noMaterial := miniStage(t, []primSpec{{indices: []uint16{0, 1, 2}}}, nil, []any{scene(0)}, materials)
	emptyScene := miniStage(t, []primSpec{{indices: []uint16{0, 1, 2}, material: 0}}, nil, []any{scene()}, materials)
	noScene := miniStage(t, []primSpec{{indices: []uint16{0, 1, 2}, material: 0}}, nil, nil, materials)
	for name, glb := range map[string][]byte{"a primitive without material": noMaterial, "an empty scene": emptyScene, "no scene": noScene} {
		stage, err := ParseStage(glb)
		if err == nil {
			t.Errorf("%s: parsed with %d groups, want an error", name, len(stage.Groups))
		}
	}
}

func TestParseStageRefusesMoreVerticesThanItsLimitBeforeAllocatingThem(t *testing.T) {
	// One 100,000-vertex accessor shared by many one-triangle primitives:
	// every draw copies it, so the vertices add up past MaxStageVertices.
	const shared = 100000
	b := &builder{}
	pos := b.add(f32s(make([]float32, 3*shared)...), typeF32, "VEC3", shared, nil)
	idx := b.add(u16s(0, 1, 2), typeU16, "SCALAR", 3, nil)
	prims := MaxStageVertices/shared + 5
	var nodes, meshes []any
	for i := 0; i < prims; i++ {
		meshes = append(meshes, map[string]any{"primitives": []any{map[string]any{"attributes": map[string]any{"POSITION": pos}, "indices": idx, "material": 0}}})
		nodes = append(nodes, map[string]any{"mesh": i})
	}
	roots := make([]any, prims)
	for i := range roots {
		roots[i] = i
	}
	glb := assemble(t, map[string]any{
		"asset": map[string]any{"version": "2.0"}, "buffers": []any{map[string]any{"byteLength": len(b.bin)}},
		"bufferViews": b.views, "accessors": b.accessors, "nodes": nodes, "meshes": meshes,
		"materials": []any{solid(1)}, "scenes": []any{map[string]any{"nodes": roots}},
	}, b.bin)
	_, err := ParseStage(glb)
	if err == nil {
		t.Fatal("more than MaxStageVertices vertices were accepted")
	}
}

func TestParseStageRefusesASceneThatVisitsTooManyNodes(t *testing.T) {
	// 200,000 times the same root, which holds a chain of mesh-less nodes.
	materials := []any{solid(1)}
	glb := miniStage(t, []primSpec{{indices: []uint16{0, 1, 2}, material: 0}}, nil, nil, materials)
	var doc map[string]any
	js, bin := splitForTest(t, glb)
	if err := json.Unmarshal(js, &doc); err != nil {
		t.Fatal(err)
	}
	nodes := doc["nodes"].([]any)
	for i := 0; i < 9; i++ {
		nodes = append(nodes, map[string]any{})
		nodes[len(nodes)-2].(map[string]any)["children"] = []any{len(nodes) - 1}
	}
	doc["nodes"] = nodes
	roots := make([]any, 200000)
	for i := range roots {
		roots[i] = 1
	}
	doc["scenes"] = []any{map[string]any{"nodes": append(roots, 0)}}
	// node 0 owns the mesh; node 1..9 form a chain under node 1 (children set above on the chain).
	nodes[0].(map[string]any)["children"] = nil
	delete(nodes[0].(map[string]any), "children")
	_, err := ParseStage(assemble(t, doc, bin))
	if err == nil {
		t.Fatal("a scene that visits 2 million nodes of a 10-node model was accepted")
	}
}

func splitForTest(t testing.TB, glb []byte) ([]byte, []byte) {
	t.Helper()
	js, bin, err := splitGLB(glb)
	if err != nil {
		t.Fatal(err)
	}
	return js, bin
}

func TestParseStageConvertsStripsAndFansAndSkipsPointsAndLines(t *testing.T) {
	materials := []any{solid(0.1), solid(0.2), solid(0.3), solid(0.4)}
	prims := []primSpec{
		{mode: 5, indices: []uint16{0, 1, 2, 3}, material: 0}, // strip
		{mode: 6, indices: []uint16{0, 1, 2, 3}, material: 1}, // fan
		{mode: 0 + 1, indices: []uint16{0, 1}, material: 2},   // lines: skipped
		{mode: 4, indices: []uint16{0, 1, 2}, material: 3},    // triangles: still drawn
	}
	// mode 0 (points) is written explicitly by the helper only for non-zero modes: use 1 for lines.
	stage, err := ParseStage(miniStage(t, prims, nil, []any{scene(0, 1, 2, 3)}, materials))
	if err != nil {
		t.Fatalf("a model with a line primitive was refused: %v", err)
	}
	if len(stage.Groups) != 3 {
		t.Fatalf("%d groups, want 3 (strip, fan, triangles)", len(stage.Groups))
	}
	// The vertices of the draws are 4 + 4 + 4; indices are offset by the vertices before them.
	strip := stage.Indices[stage.Groups[0].First : stage.Groups[0].First+stage.Groups[0].Count]
	if !reflect.DeepEqual(strip, []uint32{0, 1, 2, 2, 1, 3}) {
		t.Errorf("strip = %v, want [0 1 2 2 1 3]", strip)
	}
	fan := stage.Indices[stage.Groups[1].First : stage.Groups[1].First+stage.Groups[1].Count]
	if !reflect.DeepEqual(fan, []uint32{4, 5, 6, 4, 6, 7}) {
		t.Errorf("fan = %v, want [4 5 6 4 6 7]", fan)
	}
	if len(stage.Notes) != 1 || !strings.Contains(stage.Notes[0], "lines") {
		t.Errorf("notes = %v, want one naming the lines", stage.Notes)
	}
}

func TestParseStageLayersFollowIkemenGOsSceneRules(t *testing.T) {
	// Scene 0 holds nodes 0 (no layer: layer 0), 1 (layerNumber 1), 2 (layerNumber -1), 3 (layerNumber 2: never drawn);
	// scene 1 holds node 4 (no layer: layer 1). The default scene property is ignored.
	materials := []any{solid(0.1), solid(0.2), solid(0.3), solid(0.4), solid(0.5)}
	tri := []uint16{0, 1, 2}
	prims := []primSpec{{indices: tri, material: 0}, {indices: tri, material: 1}, {indices: tri, material: 2}, {indices: tri, material: 3}, {indices: tri, material: 4}}
	extras := []map[string]any{nil, {"layerNumber": 1}, {"layerNumber": -1}, {"layerNumber": 2}, nil}
	glb := miniStage(t, prims, extras, []any{scene(0, 1, 2, 3), scene(4)}, materials)
	// Make the (ignored) default scene the second one.
	js, bin := splitForTest(t, glb)
	var doc map[string]any
	if err := json.Unmarshal(js, &doc); err != nil {
		t.Fatal(err)
	}
	doc["scene"] = 1
	stage, err := ParseStage(assemble(t, doc, bin))
	if err != nil {
		t.Fatal(err)
	}
	if got := factors(&Stage{Groups: stage.Between(-1, -1)}); !equal(got, []float32{0.3}) {
		t.Errorf("layer -1 = %v, want [0.3]", got)
	}
	if got := factors(&Stage{Groups: stage.Between(0, 0)}); !equal(got, []float32{0.1}) {
		t.Errorf("layer 0 = %v, want [0.1]", got)
	}
	if got := factors(&Stage{Groups: stage.Between(1, 1)}); !equal(got, []float32{0.2, 0.5}) {
		t.Errorf("layer 1 = %v, want [0.2 0.5] (scene 0's node, then scene 1's)", got)
	}
	if got := factors(&Stage{Groups: stage.Between(-1, 1)}); len(got) != 4 {
		t.Errorf("all layers = %v, want 4 groups (the layer 2 node is not drawn)", got)
	}
}

func TestStageShadersFollowIkemenGO(t *testing.T) {
	// PalFX is applied to the straight colour, added then multiplied then clamped, and premultiplied last (model.frag.glsl:571-576).
	if !strings.Contains(StageFragmentShader, "clamp((straight + tintAdd.rgb) * tintMul.rgb, 0.0, 1.0)") {
		t.Error("the fragment shader does not apply PalFX to the straight colour as Ikemen GO does")
	}
	// ES 3.00 gives a sampler no default precision in a vertex shader's float texture fetch: say it.
	if !strings.Contains(StageVertexShader, "precision highp sampler2D;") || !strings.Contains(StageFragmentShader, "precision highp sampler2D;") {
		t.Error("the stage shaders must declare precision highp sampler2D")
	}
}

// FuzzParseStage feeds ParseStage hostile bytes: it must return an error or a
// stage, never panic nor hang. The seeds are the stages the tests build and the
// captures stage.
func FuzzParseStage(f *testing.F) {
	tri := []uint16{0, 1, 2}
	f.Add(stageDoc(f, []any{solid(1), blended(0.5)}, []quad{{0, [3]any{0, 0, 0}, nil, nil}, {1, [3]any{1, 0, 0}, map[string]any{"trans": "ADD"}, []any{-1, 1, 1}}}, []any{0, 1}, nil))
	f.Add(skinMorphGLB(f, true))
	f.Add(skinMorphGLB(f, false))
	f.Add(miniStage(f, []primSpec{{mode: 5, indices: []uint16{0, 1, 2, 3}, material: 0}, {mode: 1, indices: []uint16{0, 1}, material: 0}, {indices: tri, material: 0}},
		[]map[string]any{{"layerNumber": 1}, nil, nil}, []any{scene(0, 1, 2), scene(1)}, []any{solid(1)}))
	hall, err := os.ReadFile("../../testdata/stage3d/hall3d.glb")
	if err == nil {
		f.Add(hall)
	}
	f.Fuzz(func(t *testing.T, data []byte) {
		_, _ = ParseStage(data)
	})
}

// The web decodes a stage's textures with the browser: the geometry-only
// parse leaves the images undecoded and says where each one is in the file.
func TestParseStageGeometryLeavesTheImagesToTheCallerAndSaysWhereTheyAre(t *testing.T) {
	glb := stageDoc(t, []any{solid(0.1)}, []quad{{0, [3]any{0, 0, 0}, nil, nil}}, []any{0}, nil)

	stage, err := ParseStageGeometry(glb)

	if err != nil {
		t.Fatal(err)
	}
	if len(stage.Textures) != 1 || stage.Textures[0].Image != nil {
		t.Fatalf("textures = %+v, want one, undecoded", stage.Textures)
	}
	src := stage.Textures[0].Source
	if src.Length == 0 || !bytes.Equal(glb[src.Offset:src.Offset+src.Length], stagePNG(t)) {
		t.Errorf("source %+v does not hold the image's bytes in the glb", src)
	}
	whole, err := ParseStage(glb)
	if err != nil {
		t.Fatal(err)
	}
	if !equal(stage.Vertices, whole.Vertices) || len(stage.Groups) != len(whole.Groups) {
		t.Error("the geometry differs from the full parse")
	}
}
