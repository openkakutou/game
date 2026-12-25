package core

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"image"
	stdpng "image/png"
	"math"
	"os"
	"testing"

	"github.com/openkakutou/game/native/internal/model3d"
)

// triangleGLB is a glb with one lit triangle in a node, and an image the
// geometry-only parse leaves undecoded.
func triangleGLB(t *testing.T, image []byte) []byte {
	t.Helper()
	var bin []byte
	put := func(b []byte) (offset, length int) {
		for len(bin)%4 != 0 {
			bin = append(bin, 0)
		}
		offset = len(bin)
		bin = append(bin, b...)
		return offset, len(b)
	}
	floats := func(v ...float32) []byte {
		out := make([]byte, 4*len(v))
		for i, f := range v {
			binary.LittleEndian.PutUint32(out[4*i:], math.Float32bits(f))
		}
		return out
	}
	posOff, posLen := put(floats(0, 0, 0, 1, 0, 0, 0, 1, 0))
	idxOff, idxLen := put([]byte{0, 0, 1, 0, 2, 0})
	imgOff, imgLen := put(image)
	doc := map[string]any{
		"asset":   map[string]any{"version": "2.0"},
		"buffers": []any{map[string]any{"byteLength": len(bin)}},
		"bufferViews": []any{
			map[string]any{"buffer": 0, "byteOffset": posOff, "byteLength": posLen},
			map[string]any{"buffer": 0, "byteOffset": idxOff, "byteLength": idxLen},
			map[string]any{"buffer": 0, "byteOffset": imgOff, "byteLength": imgLen},
		},
		"accessors": []any{
			map[string]any{"bufferView": 0, "componentType": 5126, "count": 3, "type": "VEC3"},
			map[string]any{"bufferView": 1, "componentType": 5123, "count": 3, "type": "SCALAR"},
		},
		"images":    []any{map[string]any{"bufferView": 2, "mimeType": "image/png"}},
		"textures":  []any{map[string]any{"source": 0}},
		"materials": []any{map[string]any{"pbrMetallicRoughness": map[string]any{"baseColorTexture": map[string]any{"index": 0}}}},
		"meshes":    []any{map[string]any{"primitives": []any{map[string]any{"attributes": map[string]any{"POSITION": 0}, "indices": 1, "material": 0}}}},
		"nodes":     []any{map[string]any{"mesh": 0}},
		"scenes":    []any{map[string]any{"nodes": []any{0}}},
		"scene":     0,
	}
	js, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	for len(js)%4 != 0 {
		js = append(js, ' ')
	}
	for len(bin)%4 != 0 {
		bin = append(bin, 0)
	}
	out := make([]byte, 12)
	binary.LittleEndian.PutUint32(out, 0x46546C67)
	binary.LittleEndian.PutUint32(out[4:], 2)
	chunk := func(kind uint32, payload []byte) {
		head := make([]byte, 8)
		binary.LittleEndian.PutUint32(head, uint32(len(payload)))
		binary.LittleEndian.PutUint32(head[4:], kind)
		out = append(append(out, head...), payload...)
	}
	chunk(0x4E4F534A, js)
	chunk(0x004E4942, bin)
	binary.LittleEndian.PutUint32(out[8:], uint32(len(out)))
	return out
}

func modelStageCore(t *testing.T) (*Core, []byte) {
	t.Helper()
	c := loaded(t)
	def, err := os.ReadFile(content + "/stages/arena.def")
	if err != nil {
		t.Fatal(err)
	}
	c.Mount("stages/hall/hall.def", append([]byte("[Info]\nname = Hall\n[BGDef]\nspr = ../stage0.sff\nmodel = hall.glb\n"), def[len("[Info]\nname = Training Room\n"):]...))
	var png bytes.Buffer
	if err := stdpng.Encode(&png, image.NewNRGBA(image.Rect(0, 0, 2, 2))); err != nil {
		t.Fatal(err)
	}
	return c, png.Bytes()
}

func TestLoadStage_NamesWhereToFindTheModel(t *testing.T) {
	c, _ := modelStageCore(t)

	st := objectAt(t, decode(t, c.LoadStage("stages/hall/hall.def")), "stage")

	if got := st["modelFiles"]; len(got.([]any)) != 2 || got.([]any)[0] != "stages/hall/hall.glb" || got.([]any)[1] != "hall.glb" {
		t.Errorf("modelFiles = %v", got)
	}
}

func TestStageModel_IsReadOnceTheFileIsMountedAndFedFrameByFrame(t *testing.T) {
	c, png := modelStageCore(t)
	c, _ = matchOnMounted(t, c, "stages/hall/hall.def")
	if c.StageModelData() != nil || c.StageFrame() != nil {
		t.Fatal("a model before the page gave its file")
	}
	glb := triangleGLB(t, png)
	c.Mount("stages/hall/hall.glb", glb)

	if err := c.LoadStageModel("stages/hall/hall.glb"); err != nil {
		t.Fatal(err)
	}

	data := c.StageModelData()
	if data == nil || len(data.Vertices) != 3*model3d.StageVertexStride || len(data.Indices) != 3 {
		t.Fatalf("model data = %+v", data)
	}
	if len(data.Textures) != 1 || string(glb[data.Textures[0].Source.Offset:][:data.Textures[0].Source.Length]) != string(png) {
		t.Errorf("textures = %+v, want the image's range of the file", data.Textures)
	}
	if _, still := c.files["stages/hall/hall.glb"]; still {
		t.Error("the mounted copy of the file is kept after the parse")
	}
	frame(t, c, `{"elapsedMs":16.7}`)
	f1 := c.StageFrame()
	if f1 == nil || f1.Worlds == nil || len(f1.Worlds) == 0 {
		t.Fatalf("the first frame gives no matrices: %+v", f1)
	}
	if len(f1.Rows) != 1 || f1.Rows[0] != (model3d.RowRun{First: 0, Count: 1}) {
		t.Errorf("the first frame gives rows %v, want the only one", f1.Rows)
	}
	if f1.ViewProj == ([16]float32{}) {
		t.Error("no camera matrix")
	}
	frame(t, c, `{"elapsedMs":16.7}`)
	if f2 := c.StageFrame(); f2.Worlds != nil {
		t.Error("matrices sent again though nothing moved")
	}
	if allocs := testing.AllocsPerRun(20, func() { c.StageFrame() }); allocs != 0 {
		t.Errorf("StageFrame allocates %v times a frame, want 0", allocs)
	}
	f := frame(t, c, `{"elapsedMs":16.7}`)
	ops := f.Match["scene"].(map[string]any)["ops"].([]any)
	found := false
	for _, op := range ops {
		if op.([]any)[0] == 5.0 {
			found = true
		}
	}
	if !found {
		t.Error("the scene has no stage model op after the model is loaded")
	}
}

func TestStageModel_IsLetGoWithTheMatch(t *testing.T) {
	c, png := modelStageCore(t)
	c, _ = matchOnMounted(t, c, "stages/hall/hall.def")
	c.Mount("stages/hall/hall.glb", triangleGLB(t, png))
	if err := c.LoadStageModel("stages/hall/hall.glb"); err != nil {
		t.Fatal(err)
	}

	press(t, c, "back", "down", "down", "down", "down", "down", "confirm") // Exit

	if c.StageModelData() != nil {
		t.Error("the model is kept after the match")
	}
}

func TestStageModel_ABrokenFileLeavesTheStageWithoutOne(t *testing.T) {
	c, _ := modelStageCore(t)
	c, _ = matchOnMounted(t, c, "stages/hall/hall.def")
	c.Mount("stages/hall/hall.glb", []byte("not a glb"))

	if err := c.LoadStageModel("stages/hall/hall.glb"); err == nil {
		t.Error("a broken model gave no error")
	}
	if c.StageModelData() != nil {
		t.Error("a broken model is kept")
	}
}

// A match whose lifebar draws no calls (or that has no lifebar) gets the
// game's own call, as the native build draws it; the page paints it.
func TestFrame_CarriesTheGamesOwnCallWhenTheLifebarDrawsNone(t *testing.T) {
	c, first := matchOn(t, "stages/close.def")

	if first.Banner != "Round 1" {
		t.Errorf("banner %q at the start of the round, want %q (the content's lifebar has no calls)", first.Banner, "Round 1")
	}
	f := first
	for i := 0; i < 400 && f.Banner != "Fight!"; i++ {
		f = frame(t, c, `{"elapsedMs":16.7}`)
	}
	if f.Banner != "Fight!" {
		t.Errorf("banner %q after the intro, want Fight!", f.Banner)
	}
}

func TestFrame_CarriesNoCallOutsideAMatch(t *testing.T) {
	c := startedFlow(t)

	if got := frame(t, c, `{}`).Banner; got != "" {
		t.Errorf("banner %q on the title", got)
	}
}

func TestStageModel_IsReadInStepsTheSameAsAtOnce(t *testing.T) {
	c, png := modelStageCore(t)
	c, _ = matchOnMounted(t, c, "stages/hall/hall.def")
	c.Mount("stages/hall/hall.glb", triangleGLB(t, png))
	if err := c.BeginStageModel("stages/hall/hall.glb"); err != nil {
		t.Fatal(err)
	}
	if c.StageModelData() != nil {
		t.Fatal("a model before its steps are run")
	}
	if _, still := c.files["stages/hall/hall.glb"]; still {
		t.Error("the mounted copy of the file is kept once the steps began")
	}

	steps := 0
	for {
		done, progress, err := c.StepStageModel(0)
		if err != nil {
			t.Fatal(err)
		}
		steps++
		if done {
			if progress != 1 {
				t.Errorf("progress %g at the end, want 1", progress)
			}
			break
		}
	}

	data := c.StageModelData()
	if steps < 3 || data == nil || len(data.Vertices) != 3*model3d.StageVertexStride || len(data.Indices) != 3 {
		t.Fatalf("%d steps, model data = %+v", steps, data)
	}
	frame(t, c, `{"elapsedMs":16.7}`)
	if f := c.StageFrame(); f == nil || len(f.Worlds) == 0 {
		t.Errorf("no matrices for the first frame: %+v", f)
	}
}

func TestStageModel_AStepOfABrokenFileFailsAndKeepsNothing(t *testing.T) {
	c, _ := modelStageCore(t)
	c, _ = matchOnMounted(t, c, "stages/hall/hall.def")
	c.Mount("stages/hall/hall.glb", []byte("not a glb"))
	if err := c.BeginStageModel("stages/hall/hall.glb"); err != nil {
		t.Fatal(err)
	}

	_, _, err := c.StepStageModel(0)

	if err == nil || c.StageModelData() != nil {
		t.Errorf("err = %v, model kept = %v", err, c.StageModelData() != nil)
	}
}
