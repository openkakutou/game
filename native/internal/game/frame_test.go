package game

import (
	"testing"

	"github.com/openkakutou/character/air"
	"github.com/openkakutou/engine/v2/evaluator"
)

func frames(times ...int) []air.Frame {
	out := make([]air.Frame, len(times))
	for i, t := range times {
		out[i] = air.Frame{Group: 100 + i, Time: t}
	}
	return out
}

func TestCurrentFrame_PicksTheElementPlayingAtTheTick(t *testing.T) {
	anims := []air.Animation{
		{Number: 1}, // no frames: skipped
		{Number: 1, Frames: frames(3, 2, 4), LoopStart: 1},
		{Number: 2, Frames: frames(2, -1)},
		{Number: 3, Frames: frames(2, -1, 5)},
		{Number: 4, Frames: frames(0, 5)},
		{Number: 5, Frames: frames(2, 2), LoopStart: 9},
		{Number: 6, Frames: frames(2, 2), LoopStart: -1},
	}
	tests := []struct {
		name          string
		animNo, ticks int
		wantGroup     int
	}{
		{"first frame at tick 0", 1, 0, 100},
		{"first frame on its last tick", 1, 2, 100},
		{"second frame once the first has run", 1, 3, 101},
		{"third frame", 1, 5, 102},
		{"loops back to loopStart after the end", 1, 9, 101},
		{"loop runs on for later cycles", 1, 9 + 6, 101},
		{"loop reaches its last frame again", 1, 9 + 2, 102},
		{"held last frame at the end", 2, 2, 101},
		{"held last frame forever", 2, 1000, 101},
		{"held frame before the end is held, not shown from tick 0", 3, 0, 100},
		// Engine 2.107.0: an element of no time, or a held one before the last, lasts no
		// time (Animation.Action, anim.go:933-948): frames 2, -1, 5 run 2 then 5 ticks, 7 a cycle,
		// and tick 50 is the second tick of a cycle.
		{"held frame before the end lasts no time", 3, 50, 100},
		{"zero-time first frame is passed once the animation runs", 4, 7, 101},
		{"loopStart past the end falls back to 0", 5, 4, 100},
		{"negative loopStart falls back to 0", 6, 5, 100},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			fr, ok := CurrentFrame(anims, tc.animNo, tc.ticks)
			if !ok || fr.Group != tc.wantGroup {
				t.Errorf("CurrentFrame(anim %d, tick %d) = group %d, found %v; want group %d", tc.animNo, tc.ticks, fr.Group, ok, tc.wantGroup)
			}
		})
	}
}

func TestCurrentFrame_ReportsAnUnknownAnimation(t *testing.T) {
	anims := []air.Animation{{Number: 1, Frames: frames(1)}, {Number: 2}}
	for _, no := range []int{0, 2, 99} {
		if _, ok := CurrentFrame(anims, no, 0); ok {
			t.Errorf("CurrentFrame(anim %d) found a frame, want none", no)
		}
	}
}

// A fighter's animation is resolved among its owner's animations, not its
// own: a thrown fighter (owner is the thrower) shows the thrower's element
// at the tick, later than the first once the animation has run.
func TestMatchAnimFrame_ResolvesAmongTheOwnersAnimationsAtTheTick(t *testing.T) {
	m := &Match{}
	m.fighterAnims[0] = []air.Animation{{Number: 7, Frames: frames(3, 4, 5)}}
	m.fighterAnims[1] = []air.Animation{{Number: 7, Frames: []air.Frame{{Group: 900, Time: -1}}}}
	tests := []struct {
		name      string
		anim      Anim
		wantGroup int
		wantOK    bool
	}{
		{"owner's first element at tick 0", Anim{No: 7, Time: 0, Owner: 0}, 100, true},
		{"owner's later element after the first one's duration", Anim{No: 7, Time: 5, Owner: 0}, 101, true},
		{"owner's last element", Anim{No: 7, Time: 8, Owner: 0}, 102, true},
		{"the other side owns it", Anim{No: 7, Time: 5, Owner: 1}, 900, true},
		{"owner lacks the animation", Anim{No: 8, Time: 0, Owner: 0}, 0, false},
		{"a sprite remapped", Anim{No: 7, Time: 5, Owner: 0, Sprites: (*evaluator.SpriteRemaps)(nil).With([2]int{101, 0}, [2]int{5000, 20})}, 5000, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fr, ok := m.AnimFrame(tt.anim)
			if ok != tt.wantOK || fr.Group != tt.wantGroup {
				t.Errorf("AnimFrame(%+v) = group %d, %v; want %d, %v", tt.anim, fr.Group, ok, tt.wantGroup, tt.wantOK)
			}
		})
	}
}
