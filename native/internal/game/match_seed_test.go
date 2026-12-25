package game

import (
	"math/rand/v2"
	"slices"
	"testing"
	"time"

	"github.com/openkakutou/engine/v2/input"
)

// The seed of a match is Ikemen GO's sys.randseed (system.go:189): taken from
// the clock once, when the game starts, then running on from match to match.

// clockAt is the clock value a game started n seconds after replayAt is seeded with.
func clockAt(n int) uint64 {
	return uint64(replayAt.Add(time.Duration(n) * time.Second).UnixNano())
}

// seededMannequinFlow is a started Versus match of one round, the player
// against the mannequin's own AI, in a game seeded with seed.
func seededMannequinFlow(t *testing.T, seed uint64) *Flow {
	t.Helper()
	root := modelContent(t)
	f, _ := arcadeFlow(t, shippedMode(t, "versus"), rand.New(rand.NewPCG(3, 4)).IntN)
	f.Now = func() time.Time { return replayAt }
	f.Loader.Fighter = func(string) (*Fighter, error) { return loadModelFighter(t, root, "mannequin"), nil }
	f.SeedRandom(seed)
	f.roundOpts, f.timeOpts, f.RoundIdx, f.TimeIdx = []int{1}, []int{0}, 0, 0
	f.Player2CPU = true
	f.Picks, f.StageNo = [2]int{0, 1}, 1
	f.startMatch()
	if f.Match == nil {
		t.Fatalf("no match: screen %v, %q", f.Screen, f.Message)
	}
	return f
}

// idleTicks plays n ticks of f with no key held; it returns the match's state after each.
func idleTicks(f *Flow, n int) []string {
	m := f.Match
	var prints []string
	for i := 0; i < n && f.Screen == ScreenMatch; i++ {
		f.Tick([2]input.TickInput{})
		prints = append(prints, matchPrint(m))
	}
	return prints
}

func TestFlow_TwoClockValuesGiveTwoMatchesAndTheSameOneTheSameMatch(t *testing.T) {
	const ticks = 900
	first := idleTicks(seededMannequinFlow(t, clockAt(0)), ticks)
	again := idleTicks(seededMannequinFlow(t, clockAt(0)), ticks)
	later := idleTicks(seededMannequinFlow(t, clockAt(1)), ticks)
	if !slices.Equal(first, again) {
		t.Error("two games started at the same clock value played two different matches")
	}
	if slices.Equal(first, later) {
		t.Error("two games started a second apart played the same match")
	}
}

func TestFlow_TheNextMatchGoesOnFromTheSeedTheLastOneReached(t *testing.T) {
	f := seededMannequinFlow(t, clockAt(0))
	started := f.Match.Setup.Seed
	if started != int32(uint32(clockAt(0))) {
		t.Errorf("the first match starts from seed %d, want the clock's %d", started, int32(uint32(clockAt(0))))
	}
	idleTicks(f, 600)
	reached := f.Match.State.RandSeed
	if reached == started {
		t.Fatal("the match drew no random number: the test cannot tell")
	}
	f.toMenu() // left from the pause menu, before its end
	f.startMatch()
	if f.Match.Setup.Seed != reached || f.Match.State.RandSeed != reached {
		t.Errorf("the next match starts from seed %d (state %d), want %d", f.Match.Setup.Seed, f.Match.State.RandSeed, reached)
	}
}

func TestReplay_PlaysBackAMatchSeededFromTheClock(t *testing.T) {
	f := seededMannequinFlow(t, clockAt(0))
	recorded := playMatch(t, f, 9000)
	next := f.randSeed
	f.Rand = func(int) int { t.Fatal("the replay drew a random number"); return 0 }
	openReplays(t, f)
	f.Navigate(NavConfirm)
	if f.Screen != ScreenMatch || f.Match == nil {
		t.Fatalf("screen = %v (%q), want the replayed match", f.Screen, f.Message)
	}
	if got, want := f.Match.Setup.Seed, int32(uint32(clockAt(0))); got != want {
		t.Errorf("the replay starts from seed %d, want the recorded %d", got, want)
	}
	played := idleTicks(f, 9000)
	if !slices.Equal(played, recorded) {
		t.Errorf("the replay's %d ticks differ from the %d recorded", len(played), len(recorded))
	}
	if f.randSeed != next {
		t.Errorf("the replay moved the next match's seed from %d to %d", next, f.randSeed)
	}
}
