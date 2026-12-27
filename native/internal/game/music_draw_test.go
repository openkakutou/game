package game

import (
	"testing"

	"github.com/openkakutou/engine/v2/evaluator"

	"github.com/openkakutou/game/native/internal/mode"
)

// seedAfter is the seed after n numbers drawn from it.
func seedAfter(seed int32, n int) int32 {
	draw := evaluator.Context{RandSeed: seed}
	for range n {
		evaluator.RandomRange(&draw, 0, 0)
	}
	return draw.RandSeed
}

// Music.tryPlay (v1.0.0, music.go:390-428) draws one number as a round's music starts, on a stage that names
// one: once a round, on its first tick. Kung Fu Man draws none in these ticks.
func TestMatch_TheStagesMusicDrawsOneNumberAtTheStartOfEachRound(t *testing.T) {
	p1, p2 := kfmPair(t)
	for _, c := range []struct {
		music string
		draws int
	}{{"", 0}, {"theme.mp3", 1}} {
		st := wideStage()
		st.MusicFile = c.music
		m, err := NewMatch(p1, p2, st, Setup{Rounds: 3, Seed: 1234})
		if err != nil {
			t.Fatal(err)
		}
		for round := 1; round <= 2; round++ {
			for tick := 1; tick <= 3; tick++ {
				if err := m.Step(scriptedInput(tick)); err != nil {
					t.Fatal(err)
				}
			}
			if want := seedAfter(1234, c.draws*round); m.State.RandSeed != want {
				t.Errorf("music %q, round %d: seed %d, want %d", c.music, round, m.State.RandSeed, want)
			}
			if err := m.NextRound(); err != nil {
				t.Fatal(err)
			}
		}
	}
}

// The same in a team match, whose runner holds the seed.
func TestMatch_TheStagesMusicDrawsInATeamMatchToo(t *testing.T) {
	p1, p2 := kfmPair(t)
	st := wideStage()
	st.MusicFile = "theme.mp3"
	team := Team{Mode: mode.TeamSimul, Size: 2}
	m, err := NewTeamMatch([2]TeamSide{{Team: team, Fighters: []*Fighter{p1, p1}}, {Team: team, Fighters: []*Fighter{p2, p2}}}, st, Setup{Rounds: 1, Seed: 1234})
	if err != nil {
		t.Fatal(err)
	}
	if err := m.Step(scriptedInput(1)); err != nil {
		t.Fatal(err)
	}
	if want := seedAfter(1234, 1); m.team.Match.State.RandSeed != want {
		t.Errorf("seed %d, want %d", m.team.Match.State.RandSeed, want)
	}
}
