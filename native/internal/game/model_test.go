package game

import (
	"bytes"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/openkakutou/character/air"
	"github.com/openkakutou/engine/v2/match"
)

const mannequinDir = "../../testdata/model3d/mannequin"

// modelContent is a content folder with the 3D mannequin, kung fu man and the
// game's common/ folder.
func modelContent(t testing.TB) string {
	t.Helper()
	root := t.TempDir()
	copyDir(t, mannequinDir, filepath.Join(root, "chars", "mannequin"))
	copyDir(t, filepath.Join(reference, "chars", "kfm"), filepath.Join(root, "chars", "kfm"))
	copyDir(t, shippedCommon, filepath.Join(root, "common"))
	return root
}

func loadModelFighter(t testing.TB, root, name string) *Fighter {
	t.Helper()
	f, err := LoadFighter(os.DirFS(root), "chars/"+name+"/"+name+".def", "common")
	if err != nil {
		t.Fatal(err)
	}
	return f
}

// capturedLog returns what log wrote while t runs.
func capturedLog(t *testing.T) *bytes.Buffer {
	t.Helper()
	var buf bytes.Buffer
	log.SetOutput(&buf)
	t.Cleanup(func() { log.SetOutput(os.Stderr) })
	return &buf
}

func TestLoadFighter_ReadsTheModelTheDefNames(t *testing.T) {
	f := loadModelFighter(t, modelContent(t), "mannequin")
	if f.Model == nil || f.ModelErr != nil {
		t.Fatalf("Model = %v, ModelErr = %v, want a model", f.Model, f.ModelErr)
	}
	if _, ok := f.Model.Clip("Fight_Idle_Loop"); !ok {
		t.Error("the model lacks the clip the .air names")
	}
	if ModelPaletteSlot != 1 {
		t.Errorf("ModelPaletteSlot = %d, want the first palette", ModelPaletteSlot)
	}
}

func TestLoadFighter_ASpriteCharacterHasNoModelAndNoError(t *testing.T) {
	f := loadModelFighter(t, modelContent(t), "kfm")
	if f.Model != nil || f.ModelErr != nil {
		t.Errorf("Model = %v, ModelErr = %v, want neither", f.Model, f.ModelErr)
	}
	if len(f.Missing) != 0 || f.SffPath != "chars/kfm/kfm.sff" || len(f.Char.Animations) == 0 {
		t.Errorf("kfm loads differently: missing %v, sff %q, %d animations", f.Missing, f.SffPath, len(f.Char.Animations))
	}
}

func TestLoadFighter_ABrokenModelIsLoggedAndTheMatchStartsWithAPlaceholder(t *testing.T) {
	broken := map[string]func(t *testing.T, glb string){
		"garbage": func(t *testing.T, glb string) {
			if err := os.WriteFile(glb, []byte("not a glb"), 0o644); err != nil {
				t.Fatal(err)
			}
		},
		"missing": func(t *testing.T, glb string) {
			if err := os.Remove(glb); err != nil {
				t.Fatal(err)
			}
		},
	}
	for name, damage := range broken {
		t.Run(name, func(t *testing.T) {
			logged := capturedLog(t)
			root := modelContent(t)
			damage(t, filepath.Join(root, "chars", "mannequin", "mannequin.glb"))
			f := loadModelFighter(t, root, "mannequin")
			if f.Model != nil || f.ModelErr == nil {
				t.Fatalf("Model = %v, ModelErr = %v, want no model and an error", f.Model, f.ModelErr)
			}
			if got := strings.Count(logged.String(), "chars/mannequin/mannequin.def: model"); got != 1 {
				t.Errorf("log %q names the .def %d times, want once", logged, got)
			}
			m, err := NewMatch(f, loadModelFighter(t, root, "kfm"), wideStage(), Setup{Rounds: 1})
			if err != nil {
				t.Fatalf("the match must start: %v", err)
			}
			if got := m.BodyOf(0); got.Kind != BodyPlaceholder || got.Model != nil {
				t.Errorf("body = %+v, want the placeholder", got)
			}
		})
	}
}

// modelMatch is the mannequin (slot 0) against kung fu man, no tick played.
func modelMatch(t *testing.T) (*Match, *Fighter) {
	t.Helper()
	root := modelContent(t)
	mannequin := loadModelFighter(t, root, "mannequin")
	m, err := NewMatch(mannequin, loadModelFighter(t, root, "kfm"), wideStage(), Setup{Rounds: 1})
	if err != nil {
		t.Fatal(err)
	}
	return m, mannequin
}

func samplesOf(t *testing.T, f *Fighter, clip string, tick int) []float32 {
	t.Helper()
	index, ok := f.Model.Clip(clip)
	if !ok {
		t.Fatalf("no clip %q", clip)
	}
	p := f.Model.NewPose()
	p.Sample(index, tick)
	return slices.Clone(p.Skin())
}

// Action 0 of the mannequin: Fight_Idle_Loop, ticks 0, 10, ... 50, 10 ticks each.
func TestBodyOf_ThreeDFrameIsPosedAtTheFramesTick(t *testing.T) {
	m, mannequin := modelMatch(t)
	m.Anim[0] = Anim{No: 0, Time: 35, Owner: 0}
	body := m.BodyOf(0)
	if body.Kind != BodyModel || body.Model != mannequin.Model {
		t.Fatalf("body = %+v, want the mannequin's model", body)
	}
	if want := 12 * mannequin.Model.JointCount(); len(body.Skin) != want {
		t.Fatalf("skin has %d floats, want %d", len(body.Skin), want)
	}
	atFrame := samplesOf(t, mannequin, "Fight_Idle_Loop", 30)
	atStart := samplesOf(t, mannequin, "Fight_Idle_Loop", 0)
	if slices.Equal(atFrame, atStart) {
		t.Fatal("the clip does not move between ticks 0 and 30: the test cannot tell them apart")
	}
	if !slices.Equal(body.Skin, atFrame) {
		t.Error("the skin is not the clip at the frame's tick 30")
	}
}

func TestBodyOf_ASpriteFrameIsNotAModel(t *testing.T) {
	m, _ := modelMatch(t)
	m.Anim[1] = Anim{No: 0, Time: 0, Owner: 1}
	if got := m.BodyOf(1); got.Kind != BodySprite || got.Model != nil {
		t.Errorf("kfm's body = %+v, want a sprite", got)
	}
	m.Anim[1] = Anim{No: 99999, Owner: 1}
	if got := m.BodyOf(1); got.Kind != BodySprite {
		t.Errorf("body of an animation nobody has = %+v, want a sprite (nothing to draw as a model)", got)
	}
}

func TestBodyOf_AFighterShowingAnOwnersAnimationUsesTheOwnersModel(t *testing.T) {
	m, mannequin := modelMatch(t)
	m.Anim[1] = Anim{No: 0, Time: 15, Owner: 0}
	body := m.BodyOf(1)
	if body.Kind != BodyModel || body.Model != mannequin.Model {
		t.Fatalf("kfm showing the mannequin's animation: body = %+v, want the mannequin's model", body)
	}
	if !slices.Equal(body.Skin, samplesOf(t, mannequin, "Fight_Idle_Loop", 10)) {
		t.Error("the skin is not the owner's clip at tick 10")
	}
	// The other way round: the mannequin shows kfm's sprites.
	m.Anim[0] = Anim{No: 0, Time: 0, Owner: 1}
	if got := m.BodyOf(0); got.Kind != BodySprite {
		t.Errorf("mannequin showing kfm's animation: body = %+v, want a sprite", got)
	}
}

func TestBodyOf_AThreeDFrameWithoutItsClipOrModelIsAPlaceholder(t *testing.T) {
	m, _ := modelMatch(t)
	unknownClip := air.Animation{Number: 7, Frames: []air.Frame{{Group: -1, Image: -1, Time: -1, Pose: &air.Pose3D{Clip: "No_Such_Clip"}}}}
	m.fighterAnims[0] = append(slices.Clone(m.fighterAnims[0]), unknownClip)
	m.Anim[0] = Anim{No: 7, Owner: 0}
	if got := m.BodyOf(0); got.Kind != BodyPlaceholder {
		t.Errorf("unknown clip: body = %+v, want the placeholder", got)
	}
	// kfm has no model: a 3D frame it owns cannot be drawn.
	m.fighterAnims[1] = []air.Animation{{Number: 7, Frames: []air.Frame{{Group: -1, Image: -1, Time: -1, Pose: &air.Pose3D{Clip: "Fight_Idle_Loop"}}}}}
	m.Anim[1] = Anim{No: 7, Owner: 1}
	if got := m.BodyOf(1); got.Kind != BodyPlaceholder {
		t.Errorf("3D frame of a character without model: body = %+v, want the placeholder", got)
	}
}

func TestBodyOf_AllocatesNothingOncePosed(t *testing.T) {
	m, _ := modelMatch(t)
	m.Anim[0] = Anim{No: 0, Time: 12, Owner: 0}
	m.BodyOf(0)
	if n := testing.AllocsPerRun(50, func() { m.BodyOf(0) }); n != 0 {
		t.Errorf("BodyOf allocates %v times per call, want 0", n)
	}
}

// mannequinMatch is the mannequin against a second copy of it, no tick
// played: both fighters show a 3D body.
func mannequinMatch(t testing.TB) *Match {
	t.Helper()
	root := modelContent(t)
	m, err := NewMatch(loadModelFighter(t, root, "mannequin"), loadModelFighter(t, root, "mannequin"), wideStage(), Setup{Rounds: 1})
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func TestBodyOf_AllocatesNothingInAThreeDVersusThreeDMatch(t *testing.T) {
	m := mannequinMatch(t)
	tick := 0
	bodies := func() {
		for slot := range 2 {
			m.Anim[slot] = Anim{No: 0, Time: tick % 50, Owner: slot}
			if m.BodyOf(slot).Kind != BodyModel {
				t.Fatalf("slot %d shows no 3D body", slot)
			}
		}
		tick++
	}
	bodies()
	if n := testing.AllocsPerRun(100, bodies); n != 0 {
		t.Errorf("the two BodyOf of a tick allocate %v times, want 0", n)
	}
}

// BenchmarkBodyOf_ThreeDVersusThreeD is the pose sampling of one tick of a
// 3D-vs-3D match: BodyOf of both fighters.
func BenchmarkBodyOf_ThreeDVersusThreeD(b *testing.B) {
	m := mannequinMatch(b)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		for slot := range 2 {
			m.Anim[slot] = Anim{No: 0, Time: i % 50, Owner: slot}
			m.BodyOf(slot)
		}
	}
}

// onto applies the column-major matrix pl to the point (x, y, z).
func onto(pl [16]float32, x, y, z float32) [3]float32 {
	return [3]float32{
		pl[0]*x + pl[4]*y + pl[8]*z + pl[12],
		pl[1]*x + pl[5]*y + pl[9]*z + pl[13],
		pl[2]*x + pl[6]*y + pl[10]*z + pl[14],
	}
}

func TestBodyPlacement_PutsTheGroundOriginOnTheFightersFeetAndTurnsALeftFacingOne(t *testing.T) {
	m, mannequin := modelMatch(t)
	m.State.Fighters[0].Position.X, m.State.Fighters[0].Position.Y = 30, 10
	m.FighterContext(0).DrawOffset = [2]float64{4, -6}
	g := mannequin.Model.GroundOrigin
	const groundY, camX = 220, 20
	// View x = ViewW/2 + 30 + 4 - 20 = 174; view y = 220 - 10 - 6 = 204 (y points down).
	want := [3]float32{174, 204, 0}

	m.State.Fighters[0].Facing = match.FacingRight
	right := m.BodyPlacement(0, m.BodyOf(0), groundY, camX, groundY)
	m.State.Fighters[0].Facing = match.FacingLeft
	left := m.BodyPlacement(0, m.BodyOf(0), groundY, camX, groundY)

	for name, pl := range map[string][16]float32{"right": right, "left": left} {
		got := onto(pl, g[0], g[1], g[2])
		if got != want {
			t.Errorf("%s: ground origin lands at %v, want %v", name, got, want)
		}
	}
	if right[0] <= 0 || left[0] != -right[0] {
		t.Errorf("x axis scale = %v facing right, %v facing left: want opposite signs, same size", right[0], left[0])
	}
}

// The camera's zoom scales a 3D body as it scales a sprite: about the view's
// middle (160) and the ground line the camera's height does not move (here
// 230, the camera's ground being 220), and its size.
func TestBodyPlacement_ZoomsAboutTheViewMiddleAndTheGroundLine(t *testing.T) {
	m, mannequin := modelMatch(t)
	m.State.Fighters[0].Position.X, m.State.Fighters[0].Position.Y = 30, 10
	m.FighterContext(0).DrawOffset = [2]float64{4, -6}
	g := mannequin.Model.GroundOrigin
	const groundY, camX, pivotY = 220, 20, 230
	m.State.Fighters[0].Facing = match.FacingRight
	unzoomed := m.BodyPlacement(0, m.BodyOf(0), groundY, camX, pivotY)
	// Unzoomed the feet are at (174, 204); at zoom 0.5 they are
	// 160 + 0.5 * (174 - 160) = 167 and 230 + 0.5 * (204 - 230) = 217.
	m.camState.Scale = 0.5

	zoomed := m.BodyPlacement(0, m.BodyOf(0), groundY, camX, pivotY)

	if got, want := onto(zoomed, g[0], g[1], g[2]), [3]float32{167, 217, 0}; got != want {
		t.Errorf("ground origin lands at %v, want %v", got, want)
	}
	for _, axis := range []int{0, 5, 10} {
		if zoomed[axis] != unzoomed[axis]*0.5 {
			t.Errorf("scale of axis %d = %v, want half of %v", axis, zoomed[axis], unzoomed[axis])
		}
	}
}

func TestAvailablePalettes_ACharacterOfAModelHasOneForEachMaterialVariantOfItsModel(t *testing.T) {
	f := loadModelFighter(t, modelContent(t), "mannequin")
	if got := f.AvailablePalettes(nil); !slices.Equal(got, []int{1, 2}) {
		t.Errorf("AvailablePalettes = %v, want the model's two variants [1 2]", got)
	}
}
