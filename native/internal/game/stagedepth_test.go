package game

import (
	"testing"

	"github.com/openkakutou/engine/v2/match"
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
		"a stage without a depth draws as it is": {def: "[BGDef]\n", want: StageDepth{Scale: 1}},
		"an old stage's topscale is the size at depth 0": {
			def:  "[Scaling]\ntopz = 0\nbotz = 50\ntopscale = .8\nbotscale = .8\n[BGDef]\n",
			want: StageDepth{Scale: .8},
		},
		"a MUGEN 1.0 stage's [Scaling] is not read": {
			def:  "[Info]\nmugenversion = 1.0\n[Scaling]\ntopz = 0\nbotz = 50\ntopscale = .8\nbotscale = .8\n[BGDef]\n",
			want: StageDepth{Scale: 1},
		},
		"the size is taken on from the two depths written": {
			def:  "[Scaling]\ntopz = 100\nbotz = 50\ntopscale = 2\nbotscale = 1.5\n[BGDef]\n",
			want: StageDepth{Scale: 1},
		},
		"a start outside the bounds is brought back": {
			def:  "[PlayerInfo]\np1startz = 15\ntopbound = 0\nbotbound = 0\n[Scaling]\ntopz = 0\nbotz = 50\ntopscale = 1\nbotscale = 1.2\n[BGDef]\n",
			want: StageDepth{Scale: 1},
		},
		"a start between open bounds is drawn lower and at its size": {
			def:  "[PlayerInfo]\np1startz = 25\ntopbound = 0\nbotbound = 50\n[Scaling]\ntopz = 0\nbotz = 50\ntopscale = 1\nbotscale = 1.5\n[BGDef]\n",
			want: StageDepth{Scale: 1.25, Drop: 25, Open: true},
		},
		"player 3 starts at the depth of player 1": {
			def:  "[PlayerInfo]\np1startz = 25\np2startz = 5\ntopbound = 0\nbotbound = 50\n[BGDef]\n",
			slot: 2,
			want: StageDepth{Scale: 1, Drop: 25, Open: true},
		},
		"player 8 starts at the depth it is given": {
			def:  "[PlayerInfo]\np2startz = 5\np8startz = 30\ntopbound = 0\nbotbound = 50\n[BGDef]\n",
			slot: 7,
			want: StageDepth{Scale: 1, Drop: 30, Open: true},
		},
		"depthtoscreen scales the drop and a high-resolution stage its numbers": {
			def:  "[StageInfo]\nlocalcoord = 640,480\n[PlayerInfo]\np1startz = 40\ntopbound = 0\nbotbound = 100\n[Scaling]\ndepthtoscreen = .5\n[BGDef]\n",
			want: StageDepth{Scale: 1, Drop: 10, Open: true},
		},
	} {
		t.Run(name, func(t *testing.T) {
			got := StageDepths(layersStage(t, tc.def))[tc.slot]
			if got != tc.want {
				t.Errorf("depth %+v, want %+v", got, tc.want)
			}
		})
	}
}

func TestStageDepths_CoversEverySlot(t *testing.T) {
	if n := len(StageDepths(layersStage(t, "[BGDef]\n"))); n != match.MaxPlayers {
		t.Errorf("%d depths, want %d", n, match.MaxPlayers)
	}
}
