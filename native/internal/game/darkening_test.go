package game

import (
	"testing"

	"github.com/openkakutou/engine/v2"
	"github.com/openkakutou/engine/v2/match"
)

func TestBrightness_IsTheSuperPausesWhileItRunsAndDarkens(t *testing.T) {
	for _, c := range []struct {
		held  bool
		state match.MatchState
		want  float64
	}{
		{true, match.MatchState{SuperDarken: true, SuperBrightness: 0.25}, 0.25},
		{true, match.MatchState{SuperBrightness: 1}, 1},
		{false, match.MatchState{SuperTime: 10, SuperDarken: true, SuperBrightness: 0.25}, 1},
	} {
		if got := (&Match{inSuperPause: c.held, State: c.state}).Brightness(); got != c.want {
			t.Errorf("held %v, %+v: %v, want %v", c.held, c.state, got, c.want)
		}
	}
}

// A helper is left out of the darkening for itself, an explod for the one that made it (undarken, v1.0.0,
// char.go:2259, 12980).
func TestUndarkened_IsReadFromTheOneADrawingBelongsTo(t *testing.T) {
	a, b := kfmPair(t)
	m, err := NewMatch(a, b, wideStage(), Setup{Rounds: 1})
	if err != nil {
		t.Fatal(err)
	}
	m.runtimes[0].Context.UndarkenedTime = 3
	m.runtimes[1].Helpers = []engine.Helper{{Serial: 1}, {Serial: 2}}
	m.runtimes[1].Helpers[1].Context.UndarkenedTime = 3
	m.runtimes[1].Explods = []engine.Explod{{Owner: 0}, {Owner: 1}, {Owner: 2}, {Owner: 9}}
	for _, c := range []struct {
		drawn Drawn
		want  bool
	}{
		{Drawn{Kind: DrawFighter, Slot: 0}, true},
		{Drawn{Kind: DrawFighter, Slot: 1}, false},
		{Drawn{Kind: DrawSpark, Slot: 0}, true},
		{Drawn{Kind: DrawHelper, Slot: 1, Index: 0}, false},
		{Drawn{Kind: DrawHelper, Slot: 1, Index: 1}, true},
		{Drawn{Kind: DrawExplod, Slot: 1, Index: 0}, false},
		{Drawn{Kind: DrawExplod, Slot: 1, Index: 1}, false},
		{Drawn{Kind: DrawExplod, Slot: 1, Index: 2}, true},
		{Drawn{Kind: DrawExplod, Slot: 1, Index: 3}, false},
	} {
		if got := m.Undarkened(c.drawn); got != c.want {
			t.Errorf("%+v: undarkened %v, want %v", c.drawn, got, c.want)
		}
	}
}
