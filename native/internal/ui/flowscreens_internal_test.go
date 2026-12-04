package ui

import (
	"testing"

	"github.com/openkakutou/game/native/internal/mode"
)

// Every screenpack screen drawn here has one Flow.PackScreen name: a screen
// added to one list and not the other fails here.
func TestPackScreens_EachScreenHasOneName(t *testing.T) {
	seen := map[PackScreen]string{}
	for name, s := range packScreens {
		if s == PackNone {
			t.Errorf("%q maps to no screen", name)
		}
		if other, dup := seen[s]; dup {
			t.Errorf("%q and %q map to the same screen", name, other)
		}
		seen[s] = name
	}
	for s := PackTitle; s <= PackError; s++ {
		if _, ok := seen[s]; !ok {
			t.Errorf("screen %d has no name", s)
		}
	}
}

// Every team mode a mode file can offer has an entry label.
func TestTeamLabels_EveryTeamModeHasOne(t *testing.T) {
	for _, m := range mode.TeamModes {
		if teamLabels[m] == "" {
			t.Errorf("team mode %q has no label", m)
		}
	}
	if len(teamLabels) != len(mode.TeamModes) {
		t.Errorf("%d labels for %d team modes", len(teamLabels), len(mode.TeamModes))
	}
}
