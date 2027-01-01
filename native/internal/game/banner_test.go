package game

import (
	"testing"

	"github.com/openkakutou/engine/v2/round"
)

func TestRoundBanner_FollowsTheRound(t *testing.T) {
	const total = 60 * 99
	for _, c := range []struct {
		outcome      round.Outcome
		training     bool
		state, timer int
		want         string
	}{
		{round.OutcomeNone, false, 0, total, "Round 2"},
		{round.OutcomeNone, false, 1, total, "Round 2"},
		{round.OutcomeNone, false, 2, total - 10, "Fight!"},
		{round.OutcomeNone, false, 2, total - 200, ""},
		{round.OutcomeKO, false, 3, 1000, "KO"},
		{round.OutcomeTimeout, false, 4, 0, "Time over"},
		{round.OutcomeNone, true, 2, total, ""},
	} {
		if got := roundBanner(c.outcome, c.training, c.state, 2, c.timer, total); got != c.want {
			t.Errorf("%+v: banner %q, want %q", c, got, c.want)
		}
	}
}

// A round decided and taken back goes on: its banner is not the KO any more (the outro is only for a decided round,
// v1.0.0, fightscreen.go:3498).
func TestNoteLastRound_ADecisionTakenBackClearsTheLastRound(t *testing.T) {
	m := &Match{}
	m.noteLastRound(round.RoundResult{Outcome: round.OutcomeKO, Winner: 0})
	if m.LastRound.Outcome != round.OutcomeKO {
		t.Fatalf("LastRound after a KO = %v, want a KO", m.LastRound.Outcome)
	}
	m.noteLastRound(round.RoundResult{})
	if m.LastRound.Outcome != round.OutcomeNone {
		t.Errorf("LastRound after the decision was taken back = %v, want none", m.LastRound.Outcome)
	}
}
