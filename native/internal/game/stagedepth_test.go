package game

import (
	"testing"

	"github.com/openkakutou/engine/v2/match"
	"github.com/openkakutou/stage"
)

// The stage's [Scaling] and depth bounds as system.go:2114-2146 and
// char.go:10351-10365 apply them: the depth is the stage's start for the slot,
// kept between the bounds.
func TestStageDepth(t *testing.T) {
	for name, tc := range map[string]struct {
		def  string
		slot int
		want StageDepth
	}{
		"a stage without a depth draws as it is": {def: "[BGDef]\n", want: StageDepth{Scale: 1, Field: 1}},
		"an old stage's topscale is the size at depth 0": {
			def:  "[Scaling]\ntopz = 0\nbotz = 50\ntopscale = .8\nbotscale = .8\n[BGDef]\n",
			want: StageDepth{Scale: .8, Field: .8},
		},
		"a MUGEN 1.0 stage's [Scaling] is not read": {
			def:  "[Info]\nmugenversion = 1.0\n[Scaling]\ntopz = 0\nbotz = 50\ntopscale = .8\nbotscale = .8\n[BGDef]\n",
			want: StageDepth{Scale: 1, Field: 1},
		},
		"the size is taken on from the two depths written": {
			def:  "[Scaling]\ntopz = 100\nbotz = 50\ntopscale = 2\nbotscale = 1.5\n[BGDef]\n",
			want: StageDepth{Scale: 1, Field: 2},
		},
		"a start outside the bounds is brought back": {
			def:  "[PlayerInfo]\np1startz = 15\ntopbound = 0\nbotbound = 0\n[Scaling]\ntopz = 0\nbotz = 50\ntopscale = 1\nbotscale = 1.2\n[BGDef]\n",
			want: StageDepth{Scale: 1, Field: 1},
		},
		"a start between open bounds is drawn lower and at its size": {
			def:  "[PlayerInfo]\np1startz = 25\ntopbound = 0\nbotbound = 50\n[Scaling]\ntopz = 0\nbotz = 50\ntopscale = 1\nbotscale = 1.5\n[BGDef]\n",
			want: StageDepth{Scale: 1.25, Field: 1, Drop: 25, Open: true},
		},
		"player 3 starts at the depth of player 1": {
			def:  "[PlayerInfo]\np1startz = 25\np2startz = 5\ntopbound = 0\nbotbound = 50\n[BGDef]\n",
			slot: 2,
			want: StageDepth{Scale: 1, Field: 1, Drop: 25, Open: true},
		},
		"player 8 starts at the depth it is given": {
			def:  "[PlayerInfo]\np2startz = 5\np8startz = 30\ntopbound = 0\nbotbound = 50\n[BGDef]\n",
			slot: 7,
			want: StageDepth{Scale: 1, Field: 1, Drop: 30, Open: true},
		},
		"depthtoscreen scales the drop and a high-resolution stage its numbers": {
			def:  "[StageInfo]\nlocalcoord = 640,480\n[PlayerInfo]\np1startz = 40\ntopbound = 0\nbotbound = 100\n[Scaling]\ndepthtoscreen = .5\n[BGDef]\n",
			want: StageDepth{Scale: 1, Field: 1, Drop: 10, Open: true},
		},
	} {
		t.Run(name, func(t *testing.T) {
			st := settledStage(*layersStage(t, tc.def))
			got := StageDepths(&st, st.PlayerStartZ, fieldScale(st.Scaling))[tc.slot]
			if got != tc.want {
				t.Errorf("depth %+v, want %+v", got, tc.want)
			}
		})
	}
}

func TestStageDepths_CoversEverySlot(t *testing.T) {
	if n := len(StageDepths(layersStage(t, "[BGDef]\n"), stage.PlayerStartZ{}, 1)); n != match.MaxPlayers {
		t.Errorf("%d depths, want %d", n, match.MaxPlayers)
	}
}

func TestStageDepth_Place(t *testing.T) {
	feet := [2]float64{100, 180}
	for name, tc := range map[string]struct {
		depth StageDepth
		want  [2]float64
	}{
		"a plain depth leaves the point":                  {StageDepth{Scale: 1, Field: 1}, [2]float64{110, 100}},
		"a closed one sizes it about the feet":            {StageDepth{Scale: .5, Field: 1}, [2]float64{105, 140}},
		"an open one about the camera's middle, lower":    {StageDepth{Scale: .5, Field: 1, Drop: 20, Open: true}, [2]float64{135, 170}},
		"then the field's size about the camera's middle": {StageDepth{Scale: .5, Field: 2}, [2]float64{50, 80}},
	} {
		if x, y := tc.depth.Place(110, 100, feet, 200); x != tc.want[0] || y != tc.want[1] {
			t.Errorf("%s: %v, %v, want %v", name, x, y, tc.want)
		}
	}
	effect := StageDepth{Scale: .5, Field: 2}.OfEffect()
	if effect != (StageDepth{Scale: 1, Field: 2}) {
		t.Errorf("an effect of a closed stage: %+v, want its own size in the field's", effect)
	}
}

// The screen's edges hold more of the field when it is drawn smaller
// (camera.go:246, system.go:2906-2907), and CameraZoom tells both scales (bytecode.go:2191).
func TestStageCamera_TheFieldScaleWidensTheScreen(t *testing.T) {
	st := layersStage(t, layersHead+"[Scaling]\ntopz = 0\nbotz = 50\ntopscale = .8\nbotscale = .8\n")
	cam := NewStageCamera(st, 50, 1, 320)
	stepped := cam.Step(cam.Start(CameraState{}), CameraTargets{Leftest: -10, Rightest: 10, HasX: true}, true)
	if got := cam.Screen(stepped); got != [2]float64{float64(-200 + cam.screenLeft), float64(200 - cam.screenRight)} {
		t.Errorf("edges %v, want 200 each way less the margins", got)
	}
}
