package model3d

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"strings"
	"testing"
)

const mannequinPath = "../../testdata/model3d/mannequin/mannequin.glb"

func loadMannequin(t testing.TB) *Model {
	t.Helper()
	data, err := os.ReadFile(mannequinPath)
	if err != nil {
		t.Fatal(err)
	}
	m, err := Parse(data)
	if err != nil {
		t.Fatal(err)
	}
	return m
}

// Clip names of mannequin.glb, listed with python3 -I from its JSON chunk.
var mannequinClips = []string{
	"Crouch_Down", "Crouch_Guard_Loop", "Crouch_Punch", "Death01", "Fall_Air",
	"Fight_Idle_Loop", "Get_Up", "Guard_Air", "Guard_Crouch", "Guard_Stand",
	"Hit_Air", "Hit_Chest", "Hit_Crouch", "Hit_Head", "Idle_Loop", "Jump_Land",
	"Jump_Loop", "Jump_Start", "Kick_Mid", "Punch_Cross", "Punch_Enter",
	"Punch_Jab", "Sprint_Loop", "Trip", "Walk_Loop",
}

func TestParseReadsTheMannequin(t *testing.T) {
	m := loadMannequin(t)
	if got := m.JointCount(); got != 53 {
		t.Errorf("joints = %d, want 53", got)
	}
	if got := len(m.Primitives); got != 2 {
		t.Errorf("primitives = %d, want 2", got)
	}
	triangles := 0
	for _, p := range m.Primitives {
		triangles += len(p.Indices) / 3
	}
	if triangles != 13743 {
		t.Errorf("triangles = %d, want 13743", triangles)
	}
	seen := map[int]bool{}
	for _, name := range mannequinClips {
		idx, ok := m.Clip(name)
		if !ok {
			t.Errorf("clip %q not found", name)
		}
		seen[idx] = true
	}
	if len(seen) != 25 {
		t.Errorf("%d distinct clip indexes, want 25", len(seen))
	}
	_, ok := m.Clip("idle_loop")
	if ok {
		t.Error("clip lookup must be case-sensitive")
	}
	if m.Scale != 93 {
		t.Errorf("scale = %v, want 93", m.Scale)
	}
}

func TestVariantMaterialsFollowThePaletteSlot(t *testing.T) {
	m := loadMannequin(t)
	names := func(slot int) []string {
		var out []string
		for _, idx := range m.VariantMaterials(slot) {
			out = append(out, m.Materials[idx].Name)
		}
		return out
	}
	cases := []struct {
		slot int
		want string
	}{
		{1, "M_Main M_Joints"},
		{2, "M_Main_pal2 M_Joints_pal2"},
		{3, "M_Main M_Joints"},
	}
	for _, c := range cases {
		got := strings.Join(names(c.slot), " ")
		if got != c.want {
			t.Errorf("slot %d materials = %q, want %q", c.slot, got, c.want)
		}
	}
}

func TestVariantNamesMatchCaseInsensitively(t *testing.T) {
	m := synthModel(t) // its variant is named "PAL2"
	if got := m.VariantMaterials(2); got[0] != 1 {
		t.Errorf("slot 2 material = %d, want 1 (blue)", got[0])
	}
	if got := m.VariantMaterials(1); got[0] != 0 {
		t.Errorf("slot 1 material = %d, want the default 0", got[0])
	}
}

func TestParseReadsBaseColorFactor(t *testing.T) {
	m := synthModel(t)
	if got := m.Materials[0].BaseColor; got != [4]float32{1, 0, 0, 1} {
		t.Errorf("base colour = %v, want red", got)
	}
	if got := m.Materials[1].BaseColor; got != [4]float32{1, 1, 1, 1} {
		t.Errorf("default base colour = %v, want white", got)
	}
}

func TestClipLeavesOutUnnamedAnimations(t *testing.T) {
	m := synthModel(t)
	// Animations are slide, (unnamed), step: "step" is the second kept clip.
	if got, ok := m.Clip("step"); !ok || got != 1 {
		t.Errorf("Clip(step) = %d, %t, want 1, true", got, ok)
	}
	if _, ok := m.Clip(""); ok {
		t.Error("an unnamed animation must not be addressable")
	}
}

// skinRow returns the 4 floats of row r of joint j.
func skinRow(p *Pose, j, r int) []float32 {
	return p.Skin()[12*j+4*r : 12*j+4*r+4]
}

func near(got []float32, want ...float32) bool {
	for i := range want {
		if math.Abs(float64(got[i]-want[i])) > 1e-5 {
			return false
		}
	}
	return true
}

func TestSampleInterpolatesTranslation(t *testing.T) {
	m := synthModel(t)
	p := m.NewPose()
	slide, _ := m.Clip("slide")
	cases := []struct {
		tick int
		want []float32
	}{
		{0, []float32{0, 0, 0}},
		{15, []float32{0.5, 1, 1.5}},
		{30, []float32{1, 2, 3}},
		{60, []float32{2, 4, 6}},
		{600, []float32{2, 4, 6}},
	}
	for _, c := range cases {
		p.Sample(slide, c.tick)
		got := []float32{skinRow(p, 1, 0)[3], skinRow(p, 1, 1)[3], skinRow(p, 1, 2)[3]}
		if !near(got, c.want...) {
			t.Errorf("tick %d arm translation = %v, want %v", c.tick, got, c.want)
		}
	}
}

func TestSampleHoldsFirstKeyBeforeIt(t *testing.T) {
	m := synthModel(t)
	p := m.NewPose()
	late, _ := m.Clip("late") // keys at 1 s and 2 s: x 4 then 8
	for _, c := range []struct {
		tick int
		x    float32
	}{{0, 4}, {59, 4}, {60, 4}, {90, 6}, {120, 8}} {
		p.Sample(late, c.tick)
		if got := skinRow(p, 1, 0)[3]; math.Abs(float64(got-c.x)) > 1e-5 {
			t.Errorf("tick %d x = %v, want %v", c.tick, got, c.x)
		}
	}
}

func TestSampleStepHoldsUntilNextKey(t *testing.T) {
	m := synthModel(t)
	p := m.NewPose()
	step, _ := m.Clip("step") // x 0 at 0 s, 10 at 0.5 s, 20 at 1 s
	for _, c := range []struct {
		tick int
		x    float32
	}{{0, 0}, {29, 0}, {30, 10}, {59, 10}, {60, 20}, {61, 20}} {
		p.Sample(step, c.tick)
		if got := skinRow(p, 1, 0)[3]; got != c.x {
			t.Errorf("tick %d x = %v, want %v", c.tick, got, c.x)
		}
	}
}

func TestSampleAnyTickOrderGivesTheSamePose(t *testing.T) {
	m := synthModel(t)
	slide, _ := m.Clip("slide")
	p := m.NewPose()
	p.Sample(slide, 45)
	forward := append([]float32(nil), p.Skin()...)
	p.Sample(slide, 5)
	p.Sample(slide, 100)
	p.Sample(slide, 45)
	for i, v := range p.Skin() {
		if v != forward[i] {
			t.Fatalf("skin[%d] = %v after jumping around, want %v", i, v, forward[i])
		}
	}
}

func TestSampleDiscardsRootXZAndKeepsY(t *testing.T) {
	m := synthModel(t)
	p := m.NewPose()
	clip, _ := m.Clip("rootmove") // root moves to (8, 6, 4) over 1 s
	p.Sample(clip, 60)
	got := []float32{skinRow(p, 0, 0)[3], skinRow(p, 0, 1)[3], skinRow(p, 0, 2)[3]}
	if !near(got, 0, 6, 0) {
		t.Errorf("root translation = %v, want [0 6 0]", got)
	}
	p.Sample(clip, 30)
	got = []float32{skinRow(p, 0, 0)[3], skinRow(p, 0, 1)[3], skinRow(p, 0, 2)[3]}
	if !near(got, 0, 3, 0) {
		t.Errorf("root translation at half time = %v, want [0 3 0]", got)
	}
}

func TestSampleSlerpsRotationHalfwayAs45Degrees(t *testing.T) {
	m := synthModel(t)
	p := m.NewPose()
	for _, name := range []string{"spin", "spinneg"} { // spinneg ends on -q: same rotation, long way round
		clip, _ := m.Clip(name)
		p.Sample(clip, 30)
		// Rotation of 45 degrees about Z, arm kept at its rest translation (0,1,0).
		if row := skinRow(p, 1, 0); !near(row, sqrtHalf, -sqrtHalf, 0, 0) {
			t.Errorf("%s row 0 = %v, want [cos45 -sin45 0 0]", name, row)
		}
		if row := skinRow(p, 1, 1); !near(row, sqrtHalf, sqrtHalf, 0, 1) {
			t.Errorf("%s row 1 = %v, want [sin45 cos45 0 1]", name, row)
		}
		p.Sample(clip, 60)
		if row := skinRow(p, 1, 0); !near(row, 0, -1, 0, 0) {
			t.Errorf("%s row 0 at the end = %v, want [0 -1 0 0]", name, row)
		}
	}
}

func TestSampleOfRestPoseGivesIdentitySkin(t *testing.T) {
	m := synthModel(t)
	p := m.NewPose()
	p.Sample(-1, 0)
	// The arm rests at (0,1,0) and its inverse bind is the identity here.
	if row := skinRow(p, 1, 1); !near(row, 0, 1, 0, 1) {
		t.Errorf("arm row 1 = %v, want [0 1 0 1]", row)
	}
	if got := len(p.Skin()); got != 24 {
		t.Errorf("len(Skin) = %d, want 24 (12 per joint)", got)
	}
}

// project applies a column-major matrix to a point.
func project(m [16]float32, x, y, z float32) [3]float32 {
	var out [3]float32
	for r := 0; r < 3; r++ {
		out[r] = m[r]*x + m[4+r]*y + m[8+r]*z + m[12+r]
	}
	return out
}

func det3(m [16]float32) float32 {
	return m[0]*(m[5]*m[10]-m[9]*m[6]) - m[4]*(m[1]*m[10]-m[9]*m[2]) + m[8]*(m[1]*m[6]-m[5]*m[2])
}

func closeTo(got [3]float32, want [3]float32) bool {
	return near(got[:], want[:]...)
}

func TestPlacementLandsGroundOriginOnTheCharacter(t *testing.T) {
	m := synthModel(t) // scale 10, groundOrigin (1,2,3)
	for _, facing := range []int{1, -1} {
		pl := m.Placement(facing, 100, 200)
		if got := project(pl, 1, 2, 3); !closeTo(got, [3]float32{100, 200, 0}) {
			t.Errorf("facing %d: groundOrigin lands at %v, want (100, 200, 0)", facing, got)
		}
	}
}

func TestPlacementScalesAndFlipsY(t *testing.T) {
	m := synthModel(t)
	pl := m.Placement(1, 100, 200)
	// 1 glTF unit up and 1 along facing: 10 view pixels each, Y points down.
	if got := project(pl, 2, 3, 3); !closeTo(got, [3]float32{110, 190, 0}) {
		t.Errorf("point lands at %v, want (110, 190, 0)", got)
	}
}

func TestPlacementTurnsAroundWithARotation(t *testing.T) {
	m := synthModel(t)
	front := m.Placement(1, 0, 0)
	back := m.Placement(-1, 0, 0)
	if got := project(back, 2, 2, 3); !closeTo(got, [3]float32{-10, 0, 0}) {
		t.Errorf("+X lands at %v, want (-10, 0, 0)", got)
	}
	if got := project(back, 1, 2, 4); !closeTo(got, [3]float32{0, 0, -10}) {
		t.Errorf("+Z lands at %v, want (0, 0, -10)", got)
	}
	if det3(back) != det3(front) {
		t.Errorf("determinant %v for facing -1, %v for facing 1: a mirror changes its sign", det3(back), det3(front))
	}
	if det3(back)*det3(front) <= 0 {
		t.Error("facing -1 flipped the handedness")
	}
}

func TestSampleAllocatesNothing(t *testing.T) {
	m := loadMannequin(t)
	p := m.NewPose()
	clip, _ := m.Clip("Idle_Loop")
	tick := 0
	allocs := testing.AllocsPerRun(100, func() {
		p.Sample(clip, tick)
		tick += 7
	})
	if allocs != 0 {
		t.Errorf("Sample allocates %v times per call, want 0", allocs)
	}
}

func BenchmarkSample(b *testing.B) {
	m := loadMannequin(b)
	p := m.NewPose()
	clip, _ := m.Clip("Idle_Loop")
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		p.Sample(clip, i%120)
	}
}

func TestSampleOfTheMannequinMovesTheBody(t *testing.T) {
	m := loadMannequin(t)
	p := m.NewPose()
	idle, _ := m.Clip("Idle_Loop")
	p.Sample(idle, 0)
	first := append([]float32(nil), p.Skin()...)
	p.Sample(idle, 20)
	same := true
	for i, v := range p.Skin() {
		same = same && v == first[i]
		if math.IsNaN(float64(v)) || math.IsInf(float64(v), 0) {
			t.Fatalf("skin[%d] = %v", i, v)
		}
	}
	if same {
		t.Error("Idle_Loop at tick 20 equals tick 0: the clip is not applied")
	}
}

func TestParseRefusesMalformedInput(t *testing.T) {
	good := synthGLB(t)
	cases := []struct {
		name string
		data func(t *testing.T) []byte
		want string
	}{
		{"wrong magic", func(*testing.T) []byte {
			d := bytes.Clone(good)
			copy(d, "XXXX")
			return d
		}, "magic"},
		{"wrong version", func(*testing.T) []byte {
			d := bytes.Clone(good)
			binary.LittleEndian.PutUint32(d[4:], 1)
			return d
		}, "version"},
		{"empty", func(*testing.T) []byte { return nil }, "shorter"},
		{"truncated chunk", func(*testing.T) []byte {
			d := bytes.Clone(good[:len(good)-30])
			binary.LittleEndian.PutUint32(d[8:], uint32(len(d)))
			return d
		}, "exceeds"},
		{"truncated file", func(*testing.T) []byte { return good[:len(good)-30] }, "outside"},
		{"length past the file", func(*testing.T) []byte {
			d := bytes.Clone(good)
			binary.LittleEndian.PutUint32(d[8:], uint32(len(d)+8))
			return d
		}, "outside"},
		{"length below the header", func(*testing.T) []byte {
			d := bytes.Clone(good)
			binary.LittleEndian.PutUint32(d[8:], 4)
			return d
		}, "outside"},
		{"accessor past buffer end", mutated(func(doc map[string]any) {
			doc["accessors"].([]any)[0].(map[string]any)["count"] = 1000
		}), "do not fit"},
		{"accessor with a huge count", mutated(func(doc map[string]any) {
			doc["accessors"].([]any)[0].(map[string]any)["count"] = math.MaxInt32
		}), "do not fit"},
		{"bufferView past buffer end", mutated(func(doc map[string]any) {
			doc["bufferViews"].([]any)[0].(map[string]any)["byteLength"] = 100000
		}), "exceeds"},
		{"missing extension", mutated(func(doc map[string]any) {
			delete(doc["extensions"].(map[string]any), "OPENKAKUTOU_character")
		}), "missing"},
		{"version 2", mutated(func(doc map[string]any) { character(doc)["version"] = 2 }), "version"},
		{"scale 0", mutated(func(doc map[string]any) { character(doc)["scale"] = 0 }), "scale"},
		{"groundOrigin with 2 numbers", mutated(func(doc map[string]any) { character(doc)["groundOrigin"] = []any{0, 0} }), "groundOrigin"},
		{"unknown rootBone", mutated(func(doc map[string]any) { character(doc)["rootBone"] = "nope" }), "rootBone"},
		{"joints over budget", mutated(func(doc map[string]any) {
			joints := make([]any, MaxJoints+1)
			for i := range joints {
				joints[i] = 0
			}
			doc["skins"].([]any)[0].(map[string]any)["joints"] = joints
		}), "MaxJoints 64"},
		{"joint index past the skin", mutated(func(doc map[string]any) {
			doc["skins"].([]any)[0].(map[string]any)["joints"] = []any{0, 7}
		}), "out of range"},
		{"node cycle", mutated(func(doc map[string]any) {
			doc["nodes"].([]any)[1].(map[string]any)["children"] = []any{0}
		}), "cycle"},
		{"cubic spline animation", mutated(func(doc map[string]any) {
			anims := doc["animations"].([]any)
			anims[0].(map[string]any)["samplers"].([]any)[0].(map[string]any)["interpolation"] = "CUBICSPLINE"
		}), "CUBICSPLINE"},
		{"point list primitive", mutated(func(doc map[string]any) { primitive(doc)["mode"] = 0 }), "mode"},
		{"index past vertex count", func(t *testing.T) []byte {
			doc, bin := synthDoc([]uint16{0, 1, 3})
			return assemble(t, doc, bin)
		}, "out of range"},
		{"triangles over budget", func(t *testing.T) []byte {
			doc, bin := synthDoc(make([]uint16, 3*(MaxTriangles+1)))
			return assemble(t, doc, bin)
		}, "MaxTriangles 20000"},
		{"partial triangle", func(t *testing.T) []byte {
			doc, bin := synthDoc([]uint16{0, 1})
			return assemble(t, doc, bin)
		}, "triangles"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := Parse(c.data(t))
			if err == nil {
				t.Fatal("Parse accepted the file")
			}
			if !strings.Contains(err.Error(), c.want) {
				t.Errorf("error %q does not mention %q", err, c.want)
			}
		})
	}
}

func mutated(edit func(doc map[string]any)) func(t *testing.T) []byte {
	return func(t *testing.T) []byte {
		doc, bin := synthDoc([]uint16{0, 1, 2})
		edit(doc)
		return assemble(t, doc, bin)
	}
}

func character(doc map[string]any) map[string]any {
	return doc["extensions"].(map[string]any)["OPENKAKUTOU_character"].(map[string]any)
}

func primitive(doc map[string]any) map[string]any {
	return doc["meshes"].([]any)[0].(map[string]any)["primitives"].([]any)[0].(map[string]any)
}

func FuzzParse(f *testing.F) {
	f.Add(synthGLB(f))
	data, err := os.ReadFile(mannequinPath)
	if err != nil {
		f.Fatal(err)
	}
	f.Add(data)
	f.Fuzz(func(t *testing.T, data []byte) {
		m, err := Parse(data)
		if err != nil {
			return
		}
		p := m.NewPose()
		p.Sample(0, 3)
	})
}

func TestSampleKeepsTheRootRestXZWhateverTheClipDoes(t *testing.T) {
	doc, bin := synthDoc([]uint16{0, 1, 2})
	doc["nodes"].([]any)[0].(map[string]any)["translation"] = []any{1, 0, 2}
	m, err := Parse(assemble(t, doc, bin))
	if err != nil {
		t.Fatal(err)
	}
	p := m.NewPose()
	clip, _ := m.Clip("rootmove") // root moves from (0,0,0) to (8,6,4)
	p.Sample(clip, 60)
	got := []float32{skinRow(p, 0, 0)[3], skinRow(p, 0, 1)[3], skinRow(p, 0, 2)[3]}
	if !near(got, 1, 6, 2) {
		t.Errorf("root translation = %v, want [1 6 2] (rest X/Z, animated Y)", got)
	}
}

// withTexture adds a PNG of the given size as the base colour texture of material 1.
func withTexture(t *testing.T, width, height int) []byte {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, width, height))
	img.Set(3, 2, color.NRGBA{R: 10, G: 200, B: 30, A: 255})
	var encoded bytes.Buffer
	if err := png.Encode(&encoded, img); err != nil {
		t.Fatal(err)
	}
	doc, bin := synthDoc([]uint16{0, 1, 2})
	for len(bin)%4 != 0 {
		bin = append(bin, 0)
	}
	views := doc["bufferViews"].([]any)
	doc["bufferViews"] = append(views, map[string]any{"buffer": 0, "byteOffset": len(bin), "byteLength": encoded.Len()})
	bin = append(bin, encoded.Bytes()...)
	doc["buffers"] = []any{map[string]any{"byteLength": len(bin)}}
	doc["images"] = []any{map[string]any{"bufferView": len(views), "mimeType": "image/png"}}
	doc["textures"] = []any{map[string]any{"source": 0}}
	doc["materials"].([]any)[1] = map[string]any{"pbrMetallicRoughness": map[string]any{
		"baseColorTexture": map[string]any{"index": 0},
	}}
	return assemble(t, doc, bin)
}

func TestParseDecodesAnEmbeddedBaseColorTexture(t *testing.T) {
	m, err := Parse(withTexture(t, 8, 4))
	if err != nil {
		t.Fatal(err)
	}
	if m.Materials[1].Texture != 0 || len(m.Textures) != 1 {
		t.Fatalf("material texture = %d, %d textures, want 0, 1", m.Materials[1].Texture, len(m.Textures))
	}
	img := m.Textures[0]
	if got := img.Bounds().Size(); got != image.Pt(8, 4) {
		t.Errorf("texture size = %v, want 8x4", got)
	}
	r, g, b, a := img.At(3, 2).RGBA()
	if r>>8 != 10 || g>>8 != 200 || b>>8 != 30 || a>>8 != 255 {
		t.Errorf("pixel (3,2) = %d,%d,%d,%d, want 10,200,30,255", r>>8, g>>8, b>>8, a>>8)
	}
}

func TestParseRefusesATextureOverMaxTextureSize(t *testing.T) {
	_, err := Parse(withTexture(t, 2*MaxTextureSize, 4))
	if err == nil {
		t.Fatal("Parse accepted a 2048-pixel texture")
	}
	if !strings.Contains(err.Error(), "MaxTextureSize 1024") {
		t.Errorf("error %q does not name MaxTextureSize 1024", err)
	}
}

func TestNRGBAKeepsTheColourOfASemiTransparentTexel(t *testing.T) {
	src := image.NewNRGBA(image.Rect(0, 0, 2, 1))
	src.SetNRGBA(0, 0, color.NRGBA{R: 200, G: 100, B: 50, A: 128})
	src.SetNRGBA(1, 0, color.NRGBA{R: 10, G: 20, B: 30, A: 255})

	got := NRGBA(src)

	if want := (color.NRGBA{R: 200, G: 100, B: 50, A: 128}); got.NRGBAAt(0, 0) != want {
		t.Errorf("texel (0,0) = %v, want %v: premultiplying darkens it", got.NRGBAAt(0, 0), want)
	}
	if want := (color.NRGBA{R: 10, G: 20, B: 30, A: 255}); got.NRGBAAt(1, 0) != want {
		t.Errorf("texel (1,0) = %v, want %v", got.NRGBAAt(1, 0), want)
	}
}

func TestNRGBAUnPremultipliesAnImageOfAnotherType(t *testing.T) {
	src := image.NewRGBA(image.Rect(5, 5, 6, 6))
	src.SetRGBA(5, 5, color.RGBA{R: 100, G: 50, B: 25, A: 128}) // premultiplied

	got := NRGBA(src)

	if got.Rect != image.Rect(0, 0, 1, 1) {
		t.Errorf("bounds = %v, want 1x1 at the origin", got.Rect)
	}
	if c := got.NRGBAAt(0, 0); c.A != 128 || c.R < 198 || c.R > 201 || c.G < 99 || c.G > 101 || c.B < 49 || c.B > 51 {
		t.Errorf("texel = %v, want about 199,99,50,128", c)
	}
}

func TestHasVariantTellsWhichPaletteSlotsTheModelHas(t *testing.T) {
	m := loadMannequin(t)
	for slot, want := range map[int]bool{1: true, 2: true, 3: false} {
		if got := m.HasVariant(slot); got != want {
			t.Errorf("HasVariant(%d) = %v, want %v", slot, got, want)
		}
	}
}
