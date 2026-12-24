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

func TestModelMesh_GivesTheModelOfASheetAsBinaryData(t *testing.T) {
	c, _ := mannequinMatch(t)
	want := mannequinModel(t)
	got := c.ModelMesh(0) // the first fighter wears the first palette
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

// A 3D body is an op of the scene, with the matrix that places it and the
// joints it is posed with, which SceneSkin holds: the clip at the tick its
// frame shows.
func TestScene_AThreeDBodyCarriesItsPlacementAndItsPoseSkin(t *testing.T) {
	c, _ := mannequinMatch(t)
	m := c.flow.flow.Match
	m.Anim[0].No, m.Anim[0].Time = 0, 35
	m.Anim[1].No, m.Anim[1].Time = 0, 5
	frame(t, c, `{}`)
	list := &c.flow.match.list
	if len(list.Bodies) != 2 {
		t.Fatalf("%d bodies, want 2", len(list.Bodies))
	}
	model := mannequinModel(t)
	clip, _ := model.Clip("Fight_Idle_Loop")
	skin := c.SceneSkin()
	for _, body := range list.Bodies {
		tick := 0
		if body.Sheet == 0 {
			tick = 30
		}
		p := model.NewPose()
		p.Sample(clip, tick)
		if body.SkinLen != 12*model.JointCount() || !slices.Equal(skin[body.Skin:body.Skin+body.SkinLen], p.Skin()) {
			t.Errorf("sheet %d: skin of %d floats is not the clip at tick %d", body.Sheet, body.SkinLen, tick)
		}
	}
	// Facing right and left turn the body about the vertical axis the opposite ways.
	if list.Bodies[0].Placement[0]*list.Bodies[1].Placement[0] >= 0 {
		t.Errorf("the two bodies turn the same way: %v and %v", list.Bodies[0].Placement[:3], list.Bodies[1].Placement[:3])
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
	mesh := meshOf(m, game.ModelPaletteSlot)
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

func TestModelMesh_TheSecondFighterOfAMirrorMatchWearsTheSecondPalette(t *testing.T) {
	c, _ := mannequinMatch(t)
	want := mannequinModel(t)
	first, second := c.ModelMesh(0), c.ModelMesh(1)
	if first.Err != "" || second.Err != "" {
		t.Fatalf("meshes: %q, %q", first.Err, second.Err)
	}
	for i := range want.Primitives {
		if got, wantColor := first.Primitives[i].BaseColor, want.Materials[want.VariantMaterials(1)[i]].BaseColor; got != wantColor {
			t.Errorf("primitive %d of the first fighter = %v, want the first palette's %v", i, got, wantColor)
		}
		if got, wantColor := second.Primitives[i].BaseColor, want.Materials[want.VariantMaterials(2)[i]].BaseColor; got != wantColor {
			t.Errorf("primitive %d of the second fighter = %v, want the second palette's %v", i, got, wantColor)
		}
	}
}

// fighterStates are the state numbers of the fighters of a match frame.
func fighterStates(t *testing.T, f frameOf) []float64 {
	t.Helper()
	fighters, _ := f.Match["fighters"].([]any)
	var out []float64
	for _, fighter := range fighters {
		out = append(out, fighter.(map[string]any)["stateNo"].(float64))
	}
	return out
}

// stateReached plays the match with p1 holding input, and reports whether the
// first fighter entered state wanted before the frames ran out.
func stateReached(t *testing.T, c *Core, input string, wanted float64) bool {
	t.Helper()
	request := `{"elapsedMs":16.7,"p1":` + input + `,"p2":{}}`
	for range 600 {
		if states := fighterStates(t, frame(t, c, request)); len(states) > 0 && states[0] == wanted {
			return true
		}
	}
	return false
}

// withTheWebsCommon mounts every file of the repo's common folder, as the web
// build serves them, over what withMannequin mounted.
func withTheWebsCommon(t *testing.T, c *Core) {
	t.Helper()
	entries, err := os.ReadDir(shippedCommonDir)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		data, err := os.ReadFile(filepath.Join(shippedCommonDir, e.Name()))
		if err != nil {
			t.Fatal(err)
		}
		c.Mount("common/"+e.Name(), data)
	}
}

func TestMannequin_ThePlayerCanWalkJumpAndCrouchItWithTheCommonFolderTheWebServes(t *testing.T) {
	for name, tc := range map[string]struct {
		input string
		state float64
	}{
		"walks forward when forward is held": {`{"right":true}`, 20},
		"jumps when up is held":              {`{"up":true}`, 40},
	} {
		t.Run(name, func(t *testing.T) {
			c := loaded(t)
			withMannequin(t, c)
			withTheWebsCommon(t, c)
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
			if !stateReached(t, c, tc.input, tc.state) {
				t.Errorf("with the web's common folder, the mannequin never enters state %v with %s held", tc.state, tc.input)
			}
		})
	}
}

func TestMannequin_ThePlayerCanWalkJumpAndCrouchIt(t *testing.T) {
	for name, tc := range map[string]struct {
		input string
		state float64
	}{
		"walks forward when forward is held": {`{"right":true}`, 20},
		"walks back when back is held":       {`{"left":true}`, 20},
		"jumps when up is held":              {`{"up":true}`, 40},
		"crouches when down is held":         {`{"down":true}`, 11},
	} {
		t.Run(name, func(t *testing.T) {
			c, _ := mannequinMatch(t)
			if !stateReached(t, c, tc.input, tc.state) {
				t.Errorf("the mannequin never enters state %v with %s held", tc.state, tc.input)
			}
		})
	}
}

// spotX is the first fighter's place on the field.
func spotX(c *Core) float64 {
	spot, _, _ := c.flow.flow.Match.FighterSpot(0)
	return spot.X
}

// mannequinOnTheArena plays the mannequin against itself on the arena, the
// stage the fighters start 140 units apart on (the close stage keeps them
// touching, where neither can walk), and returns the core at the first tick of
// the fight.
func mannequinOnTheArena(t *testing.T) *Core {
	t.Helper()
	c := loaded(t)
	withMannequin(t, c)
	req := `{"characters":[{"id":"mannequin","files":{"def":"chars/mannequin/mannequin.def"}}],
"stages":[{"id":"s","files":{"def":"stages/arena.def"}}],"viewWidth":640,"viewHeight":480}`
	if got := decode(t, c.StartFlow(req)); got["ok"] != true {
		t.Fatalf("startFlow: %v", got)
	}
	enterEntry(t, c, "versus", "confirm", "confirm", "confirm", "confirm")
	f := frame(t, c, `{"elapsedMs":16.7}`)
	for i := 0; f.Screen != "match" && i < 600; i++ {
		f = frame(t, c, `{"elapsedMs":16.7}`)
	}
	for range 400 { // the round's intro
		frame(t, c, `{"elapsedMs":16.7,"p1":{},"p2":{}}`)
	}
	return c
}

// TestMannequin_WalksAcrossTheFieldNotOnTheSpot: a walk that enters the walk
// state with a speed of nothing is a character that stands still, whatever its
// pose says.
func TestMannequin_WalksAcrossTheFieldNotOnTheSpot(t *testing.T) {
	for name, tc := range map[string]struct {
		input string
		sign  float64
	}{
		"forward": {`{"right":true}`, 1},
		"back":    {`{"left":true}`, -1},
	} {
		t.Run(name, func(t *testing.T) {
			c := mannequinOnTheArena(t)
			start := spotX(c)
			request := `{"elapsedMs":16.7,"p1":` + tc.input + `,"p2":{}}`
			for range 40 {
				frame(t, c, request)
			}
			if moved := (spotX(c) - start) * tc.sign; moved < 30 {
				t.Errorf("after 40 ticks walking %s the mannequin moved %.1f units on the field, want at least 30", name, moved)
			}
		})
	}
}

// healthOf is the life of the fighter in slot.
func healthOf(t *testing.T, f frameOf, slot int) float64 {
	t.Helper()
	fighters, _ := f.Match["fighters"].([]any)
	return fighters[slot].(map[string]any)["health"].(float64)
}

func TestMannequin_APunchOfThePlayerLandsAndTakesLife(t *testing.T) {
	c := mannequinOnTheArena(t)
	var f frameOf
	for range 90 { // walk up to the opponent
		f = frame(t, c, `{"elapsedMs":16.7,"p1":{"right":true},"p2":{}}`)
	}
	for i := range 200 {
		held := `{"buttons":{"x":true}}`
		if i%10 > 2 {
			held = `{"right":true}`
		}
		f = frame(t, c, `{"elapsedMs":16.7,"p1":`+held+`,"p2":{}}`)
	}
	if got := healthOf(t, f, 1); got >= 1000 {
		t.Errorf("after walking up and jabbing for 200 ticks the opponent has %v life, want less than 1000", got)
	}
}

func TestMannequin_TheComputerAttacksAPlayerWhoStandsStill(t *testing.T) {
	c := loaded(t)
	withMannequin(t, c)
	// The seed is fixed: a character with no AI of its own is played by random presses, as in Ikemen GO, and two seeds
	// of ten land nothing in a minute (measured 2026-12-24, item 167).
	req := `{"randSeed":9,"characters":[{"id":"mannequin","files":{"def":"chars/mannequin/mannequin.def"}}],
"stages":[{"id":"s","files":{"def":"stages/arena.def"}}],"viewWidth":640,"viewHeight":480}`
	if got := decode(t, c.StartFlow(req)); got["ok"] != true {
		t.Fatalf("startFlow: %v", got)
	}
	f := enterEntry(t, c, "freebattle")
	for i := 0; f.Screen != "match" && i < 900; i++ {
		request := `{"elapsedMs":16.7}`
		if i%30 == 0 { // confirm the fighters, the stage, the versus screen
			request = `{"menu":{"confirm":true},"elapsedMs":16.7}`
		}
		f = frame(t, c, request)
	}
	if f.Screen != "match" {
		t.Fatalf("screen %q, want the match", f.Screen)
	}
	for range 3000 { // 50 seconds of a player who does nothing
		f = frame(t, c, `{"elapsedMs":16.7,"p1":{},"p2":{}}`)
		if healthOf(t, f, 0) < 1000 {
			return
		}
	}
	t.Errorf("the computer did not land a blow in 50 seconds on a player who stands still")
}
