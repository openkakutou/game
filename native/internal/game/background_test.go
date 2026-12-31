package game

import (
	"testing"

	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/stage"
)

func movingStage() *stage.Stage {
	st := wideStage()
	st.Elements = []stage.BGElement{
		{Name: "far", ID: 5, Type: stage.BGElementNormal, VelocityX: 1, DeltaX: 1, DeltaY: 1},
		{Name: "near", ID: 5, Type: stage.BGElementNormal, StartX: 7, DeltaX: 1, DeltaY: 1},
	}
	return st
}

func movingMatch(t *testing.T, st *stage.Stage) *Match {
	t.Helper()
	p1, p2 := kfmPair(t)
	m, err := NewMatch(p1, p2, st, Setup{Rounds: 3})
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func TestBackground_AChangeIsReadBackAndLeavesTheNextMatchAlone(t *testing.T) {
	st := movingStage()
	b := background{movingMatch(t, st).background}
	if b.Count(5) != 2 || b.Count(9) != 0 {
		t.Fatalf("%d elements of id 5, %d of id 9, want 2 and 0", b.Count(5), b.Count(9))
	}
	for _, name := range []string{"delta.x", "delta.y", "start.x", "start.y", "pos.x", "pos.y", "velocity.x", "velocity.y", "layerno"} {
		b.Change(5, 1, evaluator.BackgroundChange{Name: name, Values: [2]float64{1}})
		b.Change(5, 1, evaluator.BackgroundChange{Name: name, Values: [2]float64{3}})
		if got, ok := b.Read(5, 1, name); !ok || got != 3 {
			t.Errorf("%s reads %v (%v) after 3 was written", name, got, ok)
		}
		if got, _ := b.Read(5, 0, name); got == 3 {
			t.Errorf("%s of the other element has changed too", name)
		}
	}
	if _, ok := b.Read(5, 2, "pos.x"); ok {
		t.Error("a third element is read where there are two")
	}
	next := background{movingMatch(t, st).background}
	if got, _ := next.Read(5, 1, "start.x"); got != 7 {
		t.Errorf("the next match starts with start.x %v, want the 7 of the file", got)
	}
}

// The background goes on one tick before the characters' turn, so that they read the tick they are in.
func TestBackground_MovesOnceATickOfTheMatch(t *testing.T) {
	m := movingMatch(t, movingStage())
	b := background{m.background}
	for range 3 {
		was, _ := b.Read(5, 0, "pos.x")
		if err := m.Step([2]input.TickInput{}); err != nil {
			t.Fatal(err)
		}
		if got, _ := b.Read(5, 0, "pos.x"); got != was+1 {
			t.Errorf("from %v to %v in a tick, want its velocity, 1", was, got)
		}
	}
}

// A controller's "subadd" has the alpha it gives, which a file's does not. Its "none" is no blend at all, where a file's leaves the frame's own, and the palette's first colour is
// hidden whatever the blend (anim.go:831-840, bytecode.go:15131 @ v1.0.0).
func TestBackground_ATransIsDrawnWithItsOwnFactors(t *testing.T) {
	st := movingStage()
	b := background{movingMatch(t, st).background}
	b.Change(5, 0, evaluator.BackgroundChange{Name: "trans", Trans: "subadd", Values: [2]float64{128, 64}})
	if got := LayerBlendOf(b.play.Elements()[0], stage.BGAnimation{}, 0); got.Count != 2 || got.Passes[0].Weight != 64/255.0 || got.Passes[1].Weight != 128/255.0 {
		t.Errorf("subadd of 128, 64: %+v", got)
	}
	b.Change(5, 0, evaluator.BackgroundChange{Name: "trans", Trans: "none", Values: [2]float64{255, 0}})
	half := stage.BGAnimation{Frames: []stage.BGAnimFrame{{Time: -1, Blend: "A"}}}
	got := LayerBlendOf(b.play.Elements()[0], half, 0)
	if !got.Masked || got.Count != 1 || got.Passes[0].Blend != BlendNormal || got.Passes[0].Weight != 1 {
		t.Errorf("%+v, want one opaque pass, masked", got)
	}
}
