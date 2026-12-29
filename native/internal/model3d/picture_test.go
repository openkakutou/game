package model3d

import (
	"fmt"
	"testing"
)

// onPicture is where the matrix puts a point: in units of the picture from its top left corner, and its depth.
func onPicture(p Picture, m [16]float32, x, y, z float32) [3]float32 {
	var clip [3]float32
	for r := range 3 {
		clip[r] = m[r]*x + m[4+r]*y + m[8+r]*z + m[12+r]
	}
	return [3]float32{(clip[0] + 1) / 2 * float32(p.W), (clip[1] + 1) / 2 * float32(p.H), clip[2]}
}

func cartoonModel(t *testing.T, outline any) (*Model, error) {
	t.Helper()
	doc, bin := synthDoc([]uint16{0, 1, 2})
	character(doc)["cartoon"] = map[string]any{"outline": outline}
	return Parse(assemble(t, doc, bin))
}

func TestPictureMatrixPutsTheGroundOriginOnTheAxisAndUpTowardTheFirstRow(t *testing.T) {
	m := synthModel(t) // scale 10, groundOrigin (1,2,3)
	p := m.Picture()
	for _, behind := range []bool{false, true} {
		matrix := m.PictureMatrix(behind)
		x, y := float32(p.AxisX), float32(p.AxisY)
		if got := onPicture(p, matrix, 1, 2, 3); !near(got[:], x, y, 0) {
			t.Errorf("behind %v: the ground origin is at %v, want the axis %v, %v", behind, got, x, y)
		}
		if got := onPicture(p, matrix, 2, 3, 3); !near(got[:], x+10, y-10, 0) {
			t.Errorf("behind %v: 1 forward and 1 up is at %v, want %v, %v", behind, got, x+10, y-10)
		}
	}
}

func TestPictureMatrixSeenFromBehindTurnsTheDepthOnly(t *testing.T) {
	m := synthModel(t)
	front := onPicture(m.Picture(), m.PictureMatrix(false), 1, 2, 3.5)
	behind := onPicture(m.Picture(), m.PictureMatrix(true), 1, 2, 3.5)
	if front[2] >= 0 || behind[2] != -front[2] {
		t.Errorf("a point toward the viewer has depth %v from the front and %v from behind, want a nearer (smaller) one then its opposite", front[2], behind[2])
	}
}

// A sprite is cut at its edges: the picture must hold the model whatever it does.
func TestPictureHoldsEveryPoseOfEveryClip(t *testing.T) {
	for name, m := range map[string]*Model{"synth": synthModel(t), "mannequin": loadMannequin(t)} {
		t.Run(name, func(t *testing.T) {
			p, matrix := m.Picture(), m.PictureMatrix(false)
			pose := m.NewPose()
			for clip := -1; clip < len(m.clips); clip++ {
				for tick := range 150 {
					pose.Sample(clip, tick)
					for _, point := range skinned(m, pose.Skin()) {
						at := onPicture(p, matrix, point[0], point[1], point[2])
						const slack = 1e-2
						if at[0] < -slack || at[0] > float32(p.W)+slack || at[1] < -slack || at[1] > float32(p.H)+slack || at[2] < -1-slack || at[2] > 1+slack {
							t.Fatalf("clip %d tick %d: a vertex is at %v, out of the picture %+v", clip, tick, at, p)
						}
					}
				}
			}
		})
	}
}

// skinned is every vertex of m moved by its joints.
func skinned(m *Model, skin []float32) [][3]float32 {
	var out [][3]float32
	for i := range m.Primitives {
		p := &m.Primitives[i]
		for v := range len(p.Positions) / 3 {
			var at [3]float32
			for k := range 4 {
				joint, weight := 12*int(p.Joints[4*v+k]), p.Weights[4*v+k]
				for r := range 3 {
					e := skin[joint+4*r:]
					at[r] += weight * (e[0]*p.Positions[3*v] + e[1]*p.Positions[3*v+1] + e[2]*p.Positions[3*v+2] + e[3])
				}
			}
			out = append(out, at)
		}
	}
	return out
}

func TestParseReadsTheCartoonLookAndKeepsRoomForItsOutline(t *testing.T) {
	plain := synthModel(t)
	if plain.Cartoon || plain.Outline != 0 {
		t.Errorf("a file that asks for nothing: cartoon %v, outline %v", plain.Cartoon, plain.Outline)
	}
	m, err := cartoonModel(t, 0.5)
	if err != nil {
		t.Fatal(err)
	}
	if !m.Cartoon || m.Outline != 0.5 {
		t.Errorf("cartoon %v, outline %v, want true and 0.5", m.Cartoon, m.Outline)
	}
	// 0.5 unit at 10 pixels a unit, on both sides.
	if got, want := m.Picture().W, plain.Picture().W+10; got != want {
		t.Errorf("the picture is %d wide, want %d", got, want)
	}
}

func TestParseRefusesAnOutlineThatIsNoWidth(t *testing.T) {
	for _, outline := range []any{-1, "wide"} {
		t.Run(fmt.Sprint(outline), func(t *testing.T) {
			if _, err := cartoonModel(t, outline); err == nil {
				t.Error("no error")
			}
		})
	}
}
