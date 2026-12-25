package game

import (
	"math/rand/v2"
	"testing"

	"github.com/openkakutou/engine/v2/input"
)

// The fighters see the mode's home side (IsHomeTeam reads Context.HomeSide)
// from the first tick, in a match of two and in a team match.
func TestMatch_TheFightersSeeTheModesHomeSide(t *testing.T) {
	for id, want := range map[string]int{"arcade": 1, "versus": 0} {
		t.Run(id, func(t *testing.T) {
			f, _ := arcadeFlow(t, shippedMode(t, id), rand.New(rand.NewPCG(3, 4)).IntN)
			f.Picks, f.StageNo = [2]int{0, 1}, 1
			f.startMatch()
			if f.Match == nil {
				t.Fatalf("no match: screen %v, %q", f.Screen, f.Message)
			}
			f.Tick([2]input.TickInput{})
			for side := range 2 {
				if got := f.Match.FighterContext(side).HomeSide; got != want {
					t.Errorf("side %d sees home side %d, want %d", side, got, want)
				}
			}
		})
	}
	t.Run("a team match", func(t *testing.T) {
		f := teamMatchFlow(t, [2]Team{simul2, singleTeam}, true)
		f.Match.Setup.HomeSide = 1
		f.Tick([2]input.TickInput{})
		if got := f.Match.FighterContext(2).HomeSide; got != 1 {
			t.Errorf("the team mate sees home side %d, want 1", got)
		}
	})
}

// Ikemen GO's demo leaves player 2 at home, unlike its watch mode whose rules
// the demo plays (main.lua:2145, 2753).
func TestDemo_PutsPlayer2AtHome(t *testing.T) {
	f, _ := demoFlow(t)
	idle(f, demoIdle)
	if f.Match == nil {
		t.Fatalf("no demo match: screen %v", f.Screen)
	}
	if got := f.Match.Setup.HomeSide; got != 1 {
		t.Errorf("home side %d, want 1", got)
	}
}

// A replay plays the match with the home side it was fought with, whatever the
// mode of its name says today.
func TestReplay_KeepsTheHomeSide(t *testing.T) {
	r := &Replay{Mode: "versus", Stage: "s", Setup: Setup{Rounds: 1, HomeSide: 1}}
	for i := range r.Sides {
		r.Sides[i] = ReplaySide{Team: "single", Characters: []string{"a"}}
	}
	r.runs = []inputRun{{count: 1}}
	data, err := EncodeReplay(r)
	if err != nil {
		t.Fatal(err)
	}
	read, err := ParseReplay(data)
	if err != nil {
		t.Fatal(err)
	}
	if read.Setup.HomeSide != 1 {
		t.Errorf("home side %d after a save, want 1", read.Setup.HomeSide)
	}
}
