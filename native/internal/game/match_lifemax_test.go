package game

import (
	"testing"

	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/engine/v2/match"
	"github.com/openkakutou/engine/v2/round"
)

// lifeMaxChanged is a match whose fighter of slot 0 went to a life max of 10000 while it played, as ModifyPlayer
// lifemax does (v1.0.0, bytecode.go:14603-14640); it started with 1000.
func lifeMaxChanged(t *testing.T) *Match {
	t.Helper()
	a, b := loadPair(t)
	m, err := NewMatch(withLife(t, a, 1000), withLife(t, b, 1000), closeStage(), Setup{Rounds: 1})
	if err != nil {
		t.Fatal(err)
	}
	m.runtime(0).Context.LifeMax = 10000
	return m
}

// fightscreen.go:546, 673-674: a bar shows life / lifeMax of the character, the lifeMax it has now.
func TestMatch_LifeMaxOfIsTheMaxNow(t *testing.T) {
	m := lifeMaxChanged(t)
	if got := m.LifeMaxOf(0); got != 10000 {
		t.Errorf("LifeMaxOf(0) = %d, want 10000", got)
	}
	if got := m.LifeMaxOf(1); got != 1000 {
		t.Errorf("LifeMaxOf(1) of a fighter that changed nothing = %d, want 1000", got)
	}
}

// fightscreen.go:5478: the combo's percent is the damage over the lifeMax of the fighter hit, as it is now.
func TestMatch_ComboPercentUsesTheMaxNow(t *testing.T) {
	m := lifeMaxChanged(t)
	received(m, 0, 1, 1000)
	if got := m.Combo(1).Percent; got != 10 {
		t.Errorf("combo percent = %v, want 10", got)
	}
}

// system.go:3515: a clutch win compares the life with the lifeMax the fighter has now. The character runs ModifyPlayer
// lifemax in its own states (bytecode.go:14611-14616), and the win is decided by noteSideWinKind.
func TestMatch_ClutchUsesTheMaxNow(t *testing.T) {
	const doubles = `
[Statedef -2]
[State -2, double]
type = ModifyPlayer
trigger1 = 1
lifemax = 2000
`
	m, err := NewMatch(kfmWith(t, "", doubles), kfmWith(t, "", ""), wideStage(), Setup{Rounds: 1})
	if err != nil {
		t.Fatal(err)
	}
	m.ClutchThreshold = 50
	stepN(t, m, 2)
	if got := m.LifeMaxOf(0); got != 2000 {
		t.Fatalf("LifeMaxOf(0) = %d, want the 2000 ModifyPlayer gave it", got)
	}
	setHealth(m, 0, 1000) // its starting life max: full, but half of the one it has now
	m.noteSideWinKind(0, round.RoundResult{Outcome: round.OutcomeKO, Winner: match.SideP1})
	if got := m.roundWin[0]; got.Perfect || !got.Clutch {
		t.Errorf("win = %+v, want a clutch win and not a perfect one", got)
	}
}

// In a team match the change lasts: the bar keeps the life max ModifyPlayer gave over several ticks (v1.0.0 keeps it
// in the next rounds too, testdata/differential/probe-max).
func TestTeamMatch_LifeMaxOfKeepsTheChange(t *testing.T) {
	f := teamMatchFlow(t, [2]Team{simul2, simul2}, true)
	tickUntil(t, f, 2000, inFight(f))
	f.Match.runtime(0).Context.LifeMax = 2000
	for range 5 {
		f.Tick([2]input.TickInput{})
		if got := f.Match.LifeMaxOf(0); got != 2000 {
			t.Fatalf("LifeMaxOf(0) = %d, want 2000 all along", got)
		}
	}
}
