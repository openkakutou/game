package game

import (
	"bytes"
	"log"
	"math"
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
			if got, shown := posedOf(t, m, 0); shown {
				t.Errorf("posed = %+v, want nothing to show", got)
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

// posedOf is the 3D pose the frame of the animation of slot shows.
func posedOf(t testing.TB, m *Match, slot int) (Posed, bool) {
	t.Helper()
	anim := m.Anim[slot]
	fr, ok := m.AnimFrame(anim)
	if !ok {
		t.Fatalf("slot %d shows no frame", slot)
	}
	return m.Posed(anim.Owner, fr.Frame, m.FighterState(slot).Facing)
}

// Action 0 of the mannequin: Fight_Idle_Loop, ticks 0, 10, ... 50, 10 ticks each.
func TestPosed_AThreeDFrameIsPosedAtTheFramesTick(t *testing.T) {
	m, mannequin := modelMatch(t)
	m.Anim[0] = Anim{No: 0, Time: 35, Owner: 0}
	posed, ok := posedOf(t, m, 0)
	if !ok || posed.Model != mannequin.Model || posed.Owner != 0 || posed.Behind {
		t.Fatalf("posed = %+v (%v), want the mannequin's model seen from the front", posed, ok)
	}
	atFrame := samplesOf(t, mannequin, "Fight_Idle_Loop", 30)
	if slices.Equal(atFrame, samplesOf(t, mannequin, "Fight_Idle_Loop", 0)) {
		t.Fatal("the clip does not move between ticks 0 and 30: the test cannot tell them apart")
	}
	if !slices.Equal(m.Skin(posed), atFrame) {
		t.Error("the skin is not the clip at the frame's tick 30")
	}
}

func TestPosed_AFighterFacingLeftIsSeenFromBehind(t *testing.T) {
	m, _ := modelMatch(t)
	m.Anim[0] = Anim{No: 0, Owner: 0}
	m.State.Fighters[0].Facing = match.FacingLeft
	if posed, _ := posedOf(t, m, 0); !posed.Behind {
		t.Error("seen from the front")
	}
}

func TestPosed_ASpriteFrameIsNotOne(t *testing.T) {
	m, _ := modelMatch(t)
	m.Anim[1] = Anim{No: 0, Owner: 1}
	if got, shown := posedOf(t, m, 1); shown {
		t.Errorf("kfm's posed = %+v, want none", got)
	}
}

func TestPosed_AFighterShowingAnOwnersAnimationUsesTheOwnersModel(t *testing.T) {
	m, mannequin := modelMatch(t)
	m.Anim[1] = Anim{No: 0, Time: 15, Owner: 0}
	posed, ok := posedOf(t, m, 1)
	if !ok || posed.Model != mannequin.Model || posed.Owner != 0 {
		t.Fatalf("kfm showing the mannequin's animation: posed = %+v (%v), want the mannequin's model", posed, ok)
	}
	if !slices.Equal(m.Skin(posed), samplesOf(t, mannequin, "Fight_Idle_Loop", 10)) {
		t.Error("the skin is not the owner's clip at tick 10")
	}
	// The other way round: the mannequin shows kfm's sprites.
	m.Anim[0] = Anim{No: 0, Owner: 1}
	if got, shown := posedOf(t, m, 0); shown {
		t.Errorf("mannequin showing kfm's animation: posed = %+v, want none", got)
	}
}

func TestPosed_AThreeDFrameWithoutItsClipOrModelShowsNothing(t *testing.T) {
	m, _ := modelMatch(t)
	unknownClip := air.Animation{Number: 7, Frames: []air.Frame{{Group: -1, Image: -1, Time: -1, Pose: &air.Pose3D{Clip: "No_Such_Clip"}}}}
	m.fighterAnims[0] = append(slices.Clone(m.fighterAnims[0]), unknownClip)
	m.Anim[0] = Anim{No: 7, Owner: 0}
	if got, shown := posedOf(t, m, 0); shown {
		t.Errorf("unknown clip: posed = %+v, want none", got)
	}
	// kfm has no model: a 3D frame it owns cannot be drawn.
	m.fighterAnims[1] = []air.Animation{{Number: 7, Frames: []air.Frame{{Group: -1, Image: -1, Time: -1, Pose: &air.Pose3D{Clip: "Fight_Idle_Loop"}}}}}
	m.Anim[1] = Anim{No: 7, Owner: 1}
	if got, shown := posedOf(t, m, 1); shown {
		t.Errorf("3D frame of a character without model: posed = %+v, want none", got)
	}
}

// A 3D body has a shadow as a sprite has, of the size and the axis of its picture.
func TestCasts_AThreeDBodyCastsAShadowOfItsPicture(t *testing.T) {
	m, mannequin := modelMatch(t)
	m.stage.Shadow.Intensity = 128
	m.stage.Shadow.XScale, m.stage.Shadow.YScale = 1, 0.4
	m.FighterContext(0).Drawn.No, m.FighterContext(0).Drawn.Time = 0, 35
	picture := mannequin.Model.Picture()
	for _, c := range m.Casts(nil) {
		if c.Owner != 0 {
			continue
		}
		if c.Posed.Model != mannequin.Model || c.Posed.Tick != 30 {
			t.Errorf("the shadow is of %+v, want the mannequin at tick 30", c.Posed)
		}
		want := float64(picture.W) * m.FighterContext(0).DrawScale()[0]
		if got := c.Corners[1][0] - c.Corners[0][0]; math.Abs(got-want) > 1e-6 {
			t.Errorf("the shadow is %v wide, want the picture's %v", got, want)
		}
		return
	}
	t.Error("the 3D body casts no shadow")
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

// poseBoth poses both fighters as a frame of the match does.
func poseBoth(t testing.TB, m *Match, tick int) {
	for slot := range 2 {
		m.Anim[slot] = Anim{No: 0, Time: tick % 50, Owner: slot}
		posed, ok := posedOf(t, m, slot)
		if !ok {
			t.Fatalf("slot %d shows no 3D body", slot)
		}
		m.Skin(posed)
	}
}

func TestSkin_AllocatesNothingInAThreeDVersusThreeDMatch(t *testing.T) {
	m := mannequinMatch(t)
	tick := 0
	if n := testing.AllocsPerRun(100, func() { poseBoth(t, m, tick); tick++ }); n != 0 {
		t.Errorf("posing the two bodies of a tick allocates %v times, want 0", n)
	}
}

// BenchmarkSkin_ThreeDVersusThreeD is the pose sampling of one tick of a 3D-vs-3D match.
func BenchmarkSkin_ThreeDVersusThreeD(b *testing.B) {
	m := mannequinMatch(b)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		poseBoth(b, m, i)
	}
}

func TestAvailablePalettes_ACharacterOfAModelHasOneForEachMaterialVariantOfItsModel(t *testing.T) {
	f := loadModelFighter(t, modelContent(t), "mannequin")
	if got := f.AvailablePalettes(nil); !slices.Equal(got, []int{1, 2}) {
		t.Errorf("AvailablePalettes = %v, want the model's two variants [1 2]", got)
	}
}
