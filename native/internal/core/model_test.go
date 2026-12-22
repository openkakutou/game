package core

import (
	"errors"
	"image"
	"image/color"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/openkakutou/game/native/internal/game"
	"github.com/openkakutou/game/native/internal/model3d"
)

const (
	mannequinDir     = "../../testdata/model3d/mannequin"
	shippedCommonDir = "../../../common"
)

// withMannequin mounts the 3D mannequin under chars/mannequin and the
// common state file it needs.
func withMannequin(t *testing.T, c *Core) {
	t.Helper()
	entries, err := os.ReadDir(mannequinDir)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		data, err := os.ReadFile(filepath.Join(mannequinDir, e.Name()))
		if err != nil {
			t.Fatal(err)
		}
		c.Mount("chars/mannequin/"+e.Name(), data)
	}
	common, err := os.ReadFile(filepath.Join(shippedCommonDir, "common1.cns.zss"))
	if err != nil {
		t.Fatal(err)
	}
	c.Mount("common/common1.cns.zss", common)
}

// mannequinMatch plays the mannequin against itself on the close stage.
func mannequinMatch(t *testing.T) (*Core, frameOf) {
	t.Helper()
	c := loaded(t)
	withMannequin(t, c)
	req := `{"characters":[{"id":"mannequin","files":{"def":"chars/mannequin/mannequin.def"}}],
"stages":[{"id":"s","files":{"def":"stages/close.def"}}],"viewWidth":640,"viewHeight":480}`
	if got := decode(t, c.StartFlow(req)); got["ok"] != true {
		t.Fatalf("startFlow: %v", got)
	}
	enterEntry(t, c, "versus", "confirm", "confirm", "confirm", "confirm")
	f := frame(t, c, `{"elapsedMs":16.7}`)
	for i := 0; f.Screen == "versus" && i < 600; i++ {
		f = frame(t, c, `{"elapsedMs":16.7}`)
	}
	if f.Screen != "match" {
		t.Fatalf("screen %q, want the match", f.Screen)
	}
	return c, f
}

func mannequinModel(t *testing.T) *model3d.Model {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(mannequinDir, "mannequin.glb"))
	if err != nil {
		t.Fatal(err)
	}
	m, err := model3d.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func TestSnapshot_ACharacterFrameCarriesItsClipAndTick(t *testing.T) {
	c, _ := mannequinMatch(t)
	c.flow.flow.Match.Anim[0].No, c.flow.flow.Match.Anim[0].Time = 0, 35
	pose := fighterOf(t, frame(t, c, `{}`), 0)["frame"].(map[string]any)["pose"].(map[string]any)
	if pose["clip"] != "Fight_Idle_Loop" || pose["tick"] != 30.0 {
		t.Errorf("pose = %v, want Fight_Idle_Loop at tick 30 (the frame shown 35 ticks in)", pose)
	}
}

func TestSnapshot_ASpriteFrameCarriesNoPose(t *testing.T) {
	_, f := matchOn(t, "stages/close.def")
	if _, has := fighterOf(t, f, 0)["frame"].(map[string]any)["pose"]; has {
		t.Error("a sprite frame carries a pose")
	}
}

func TestModelMesh_GivesTheModelOfASheetAsBinaryData(t *testing.T) {
	c, _ := mannequinMatch(t)
	want := mannequinModel(t)
	got := c.ModelMesh(1)
	if got.Err != "" {
		t.Fatal(got.Err)
	}
	if got.JointCount != want.JointCount() || len(got.Primitives) != len(want.Primitives) {
		t.Fatalf("mesh has %d joints and %d primitives, want %d and %d", got.JointCount, len(got.Primitives), want.JointCount(), len(want.Primitives))
	}
	variants := want.VariantMaterials(game.ModelPaletteSlot)
	for i, p := range got.Primitives {
		src := want.Primitives[i]
		vertices := len(src.Positions) / 3
		if len(p.Vertices) != vertices*model3d.VertexStride || !slices.Equal(p.Indices, src.Indices) {
			t.Fatalf("primitive %d: %d floats, %d indices, want %d vertices of %d floats and %d indices", i, len(p.Vertices), len(p.Indices), vertices, model3d.VertexStride, len(src.Indices))
		}
		// vertex 1: position, normal, joints, weights.
		v := p.Vertices[model3d.VertexStride : 2*model3d.VertexStride]
		if !slices.Equal(v[0:3], src.Positions[3:6]) || !slices.Equal(v[3:6], src.Normals[3:6]) || !slices.Equal(v[10:14], src.Weights[4:8]) {
			t.Errorf("primitive %d vertex 1 = %v does not hold its position, normal and weights", i, v)
		}
		for k := range 4 {
			if v[6+k] != float32(src.Joints[4+k]) {
				t.Errorf("primitive %d vertex 1 joint %d = %v, want %d", i, k, v[6+k], src.Joints[4+k])
			}
		}
		if p.BaseColor != want.Materials[variants[i]].BaseColor {
			t.Errorf("primitive %d colour = %v, want the palette slot's material %v", i, p.BaseColor, want.Materials[variants[i]].BaseColor)
		}
	}
}

func TestModelMesh_ReportsASheetWithoutModel(t *testing.T) {
	c := New()
	if got := c.ModelMesh(0); got.Err == "" {
		t.Error("no flow: want an error")
	}
	c, _ = matchOn(t, "stages/close.def")
	for _, sheet := range []int{0, -1, 99} {
		if got := c.ModelMesh(sheet); got.Err == "" {
			t.Errorf("sheet %d of sprite characters: want an error", sheet)
		}
	}
}

func TestFighterPose_GivesPlacementThenSkinOfTheFightersBody(t *testing.T) {
	c, _ := mannequinMatch(t)
	m := c.flow.flow.Match
	m.Anim[0].No, m.Anim[0].Time = 0, 35
	m.Anim[1].No, m.Anim[1].Time = 0, 5
	f := frame(t, c, `{}`)
	model := mannequinModel(t)
	clip, _ := model.Clip("Fight_Idle_Loop")
	for slot, tick := range []int{30, 0} {
		fighter := fighterOf(t, f, slot)
		got, err := c.FighterPose(slot)
		if err != nil {
			t.Fatal(err)
		}
		if want := 16 + 12*model.JointCount(); len(got) != want {
			t.Fatalf("slot %d: %d floats, want %d", slot, len(got), want)
		}
		x := 160 + fighter["x"].(float64) - c.flow.match.camX
		y := c.flow.match.ground - fighter["y"].(float64)
		want := model.Placement(int(fighter["facing"].(float64)), x, y)
		if !slices.Equal(got[:16], want[:]) {
			t.Errorf("slot %d placement = %v, want %v", slot, got[:16], want)
		}
		p := model.NewPose()
		p.Sample(clip, tick)
		if !slices.Equal(got[16:], p.Skin()) {
			t.Errorf("slot %d skin is not the clip at tick %d", slot, tick)
		}
	}
	rightPose, _ := c.FighterPose(0)
	right := slices.Clone(rightPose)
	left, _ := c.FighterPose(1)
	if right[0]*left[0] >= 0 {
		t.Errorf("facing right and left give the same turn: %v and %v", right[:3], left[:3])
	}
}

// char.go:186: a camera 20 view pixels up puts the ground, and the body, 20 rows lower.
func TestFighterPose_ARaisedCameraLowersTheBody(t *testing.T) {
	c, _ := mannequinMatch(t)
	f := frame(t, c, `{}`)
	c.flow.match.camY = -20
	fighter := fighterOf(t, f, 0)
	got, err := c.FighterPose(0)
	if err != nil {
		t.Fatal(err)
	}
	x := 160 + fighter["x"].(float64) - c.flow.match.camX
	y := c.flow.match.ground + 20 - fighter["y"].(float64)
	want := mannequinModel(t).Placement(int(fighter["facing"].(float64)), x, y)
	if !slices.Equal(got[:16], want[:]) {
		t.Errorf("placement = %v, want %v", got[:16], want)
	}
}

func TestFighterPose_ReportsWhatIsNotAThreeDBody(t *testing.T) {
	c := New()
	if _, err := c.FighterPose(0); err == nil {
		t.Error("no flow: want an error")
	}
	c, _ = mannequinMatch(t)
	c.flow.flow.Match.Anim[1].No = 987654
	for _, slot := range []int{1, -1, 99} {
		if _, err := c.FighterPose(slot); err == nil {
			t.Errorf("slot %d: want an error", slot)
		}
	}
}

func TestFighterPose_AllocatesNothing(t *testing.T) {
	c, _ := mannequinMatch(t)
	if n := testing.AllocsPerRun(50, func() { _, _ = c.FighterPose(0) }); n != 0 {
		t.Errorf("FighterPose allocates %v times per call, want 0", n)
	}
}

func TestMissingFiles_ListsTheModelUntilItIsMounted(t *testing.T) {
	c := New()
	withMannequin(t, c)
	delete(c.files, "chars/mannequin/mannequin.glb")
	if got := missingOf(t, c, "chars/mannequin/mannequin.def"); !slices.Contains(got, "chars/mannequin/mannequin.glb") {
		t.Errorf("missing = %v, want the model listed", got)
	}
	glb, err := os.ReadFile(filepath.Join(mannequinDir, "mannequin.glb"))
	if err != nil {
		t.Fatal(err)
	}
	c.Mount("chars/mannequin/mannequin.glb", glb)
	for _, f := range missingOf(t, c, "chars/mannequin/mannequin.def") {
		if strings.HasSuffix(f, ".glb") {
			t.Errorf("model still listed: %v", f)
		}
	}
}

func TestMeshOf_CarriesThePixelsOfTheTextureOfAPrimitivesMaterial(t *testing.T) {
	img := image.NewNRGBA(image.Rect(0, 0, 2, 1))
	img.SetNRGBA(0, 0, color.NRGBA{R: 10, G: 20, B: 30, A: 255})
	img.SetNRGBA(1, 0, color.NRGBA{R: 200, G: 100, B: 50, A: 128})
	triangle := model3d.Primitive{
		Positions: make([]float32, 9), Normals: make([]float32, 9),
		Joints: make([]uint16, 12), Weights: make([]float32, 12),
		Indices: []uint32{0, 1, 2},
	}
	textured := triangle
	textured.Material = 1
	textured.UVs = []float32{0, 0, 1, 0, 0, 1}
	m := &model3d.Model{
		Primitives: []model3d.Primitive{triangle, textured},
		Materials:  []model3d.Material{{BaseColor: [4]float32{1, 1, 1, 1}, Texture: -1}, {BaseColor: [4]float32{1, 1, 1, 1}, Texture: 0}},
		Textures:   []image.Image{img},
	}
	mesh := meshOf(m)
	if mesh.Primitives[0].Texture != nil || mesh.Primitives[0].TexWidth != 0 {
		t.Errorf("untextured primitive carries a texture: %v", mesh.Primitives[0])
	}
	got := mesh.Primitives[1]
	want := []byte{10, 20, 30, 255, 200, 100, 50, 128}
	if got.TexWidth != 2 || got.TexHeight != 1 || !slices.Equal(got.Texture, want) {
		t.Errorf("texture = %dx%d %v, want 2x1 %v (non-premultiplied RGBA)", got.TexWidth, got.TexHeight, got.Texture, want)
	}
	if v := got.Vertices[model3d.VertexStride+18 : model3d.VertexStride+20]; !slices.Equal(v, []float32{1, 0}) {
		t.Errorf("vertex 1 UV = %v, want [1 0]", v)
	}
}

func TestModelMesh_GivesTheReasonAModelFailedToLoad(t *testing.T) {
	c, _ := mannequinMatch(t)
	fighter := c.flow.flow.Match.Member(0)
	fighter.Model, fighter.ModelErr = nil, errors.New("parsing model: bad glb")
	if got := c.ModelMesh(0); !strings.Contains(got.Err, "bad glb") {
		t.Errorf("error = %q, want the load error of the model", got.Err)
	}
}
