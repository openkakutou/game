package main

import (
	"bytes"
	"testing"

	"github.com/openkakutou/character/air"
	"github.com/openkakutou/sff"
	"github.com/openkakutou/snd"
)

// The numbers dizzy.zss and guardbreak.zss ask for with the prefix GO, by the names of common.const: FxDizzyEffect 5300
// plus 0 to 8, FxGuardBreakSpark 5400 plus 0 to 2, FxGuardBreakShockwave 5410.
func TestGoFx_HasEverythingTheCommonStatesAskFor(t *testing.T) {
	files, err := BuildGoFx()
	if err != nil {
		t.Fatal(err)
	}
	groups, err := sff.Load(bytes.NewReader(files["gofx/gofx.sff"]))
	if err != nil {
		t.Fatal(err)
	}
	pictures := map[int]sff.Sprite{}
	for _, group := range groups {
		for _, sprite := range group.Sprites {
			pictures[sprite.Group] = sprite
		}
	}
	animations, err := air.Parse(bytes.NewReader(files["gofx/gofx.air"]))
	if err != nil {
		t.Fatal(err)
	}
	actions := map[int]air.Animation{}
	for _, animation := range animations {
		actions[animation.Number] = animation
	}
	for _, number := range []int{5300, 5301, 5302, 5303, 5304, 5305, 5306, 5307, 5308, 5400, 5401, 5402, 5410} {
		if len(actions[number].Frames) == 0 {
			t.Errorf("no action %d", number)
			continue
		}
		for _, frame := range actions[number].Frames {
			if _, found := pictures[frame.Group]; !found {
				t.Errorf("action %d shows sprite %d,%d, which is not there", number, frame.Group, frame.Image)
			}
		}
	}
	for _, group := range []int{5300, 5400} {
		sound, err := snd.DecodeSound(bytes.NewReader(files["gofx/gofx.snd"]), group, 0, nil)
		if err != nil || len(sound.PCM) == 0 {
			t.Errorf("sound %d,0: %d bytes, %v", group, len(sound.PCM), err)
		}
	}
}

func TestInsideOf_AShardIsCutAlongItsCorners(t *testing.T) {
	triangle := [][2]float64{{0, 0}, {1, 0}, {0, 1}}
	if got := insideOf(triangle, 0, 0, 10, 10); got != 1 {
		t.Errorf("the corner is covered %v, want 1", got)
	}
	if got := insideOf(triangle, 9, 9, 10, 10); got != 0 {
		t.Errorf("the other side is covered %v, want 0", got)
	}
}
