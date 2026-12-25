package game

import (
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/stage"
)

// The mannequin the web page ships with plays Quick match against the
// computer (backlog 167). These tests play whole rounds of it, as the page
// does: 60 seconds, the dojo's width, the CPU of the flow driving a side.

// dojoStage is the page's dojo: the fighters start 140 apart, the walls are
// at 230.
func dojoStage() *stage.Stage {
	return &stage.Stage{StageBoundaries: stage.StageBoundaries{Left: -230, Right: 230}, PlayerStarts: defaultStarts()}
}

// opponentRound is what a round of the mannequin against another side came to.
type opponentRound struct {
	// winner is 0 or 1; -1 when nobody won (the time ran out level).
	winner int
	// firstBlow is the tick of the first loss of life by either side, -1 if none.
	firstBlow int
	// firstBlowBy is the side that landed it.
	firstBlowBy int
	// ticks is the length of the round's fight.
	ticks int
	// knockout is whether the round ended with a fighter out of life, not
	// with the time.
	knockout bool
	// blows is each side's number of blows landed.
	blows [2]int
}

// player is what side 0 does: nothing, a button every half second, or the
// computer itself at the level of the other side.
type player int

const (
	standsStill player = iota
	pressesEveryHalfSecond
	sameAI
	// walksInAndThrows walks up to its opponent, then throws every 0.4 s: a
	// player who fights back with the one move no guard stops.
	walksInAndThrows
	// chains walks up to its opponent, then plays a jab, a cross and a kick
	// one after the other and starts again: a player who fights with the
	// chain.
	chains
)

func (p player) String() string {
	return [...]string{"stands still", "presses x every 0.5 s", "same AI", "walks in and throws", "chains jab, cross, kick"}[p]
}

// opponentFighters loads the mannequin twice from the files of the repository.
func opponentFighters(t testing.TB) [2]*Fighter {
	t.Helper()
	root := modelContent(t)
	return [2]*Fighter{loadModelFighter(t, root, "mannequin"), loadModelFighter(t, root, "mannequin")}
}

func playOpponentRound(t testing.TB, fighters [2]*Fighter, seed uint64, level float64, side0 player) opponentRound {
	t.Helper()
	a, b := fighters[0], fighters[1]
	setup := Setup{Rounds: 1, TimeLimitSeconds: 60, AILevel: [2]float64{0, level}, Seed: int32(seed)}
	if side0 == sameAI {
		setup.AILevel[0] = level
	}
	m, err := NewMatch(a, b, dojoStage(), setup)
	if err != nil {
		t.Fatal(err)
	}
	var cpus [2]*CPU
	cpus[1] = NewCPU(level, SeededDraw(seed*2+1))
	if side0 == sameAI {
		cpus[0] = NewCPU(level, SeededDraw(seed*2))
	}
	res := opponentRound{winner: -1, firstBlow: -1}
	var in [2]input.TickInput
	in[0].Buttons = map[string]bool{}
	life := [2]int{m.FighterState(0).Health, m.FighterState(1).Health}
	fought := 0
	for tick := 0; tick < 4200 && !m.RoundEnded(); tick++ {
		for side, cpu := range cpus {
			if cpu != nil {
				cpu.Play(m, side, &in[side])
			}
		}
		if side0 == pressesEveryHalfSecond {
			in[0].Buttons["x"] = tick%30 == 0
		}
		if side0 == chains {
			gap := m.FighterState(1).Position.X - m.FighterState(0).Position.X
			in[0].Right = gap > 58
			step := tick % 45
			in[0].Buttons["x"] = gap <= 70 && step == 0
			in[0].Buttons["y"] = gap <= 70 && step == 14
			in[0].Buttons["a"] = gap <= 70 && step == 28
		}
		if side0 == walksInAndThrows {
			gap := m.FighterState(1).Position.X - m.FighterState(0).Position.X
			in[0].Right = gap > 45
			in[0].Buttons["b"] = gap <= 45 && tick%24 == 0
		}
		if err := m.Step(in); err != nil {
			t.Fatal(err)
		}
		if m.InFightAfterStep() {
			fought++
		}
		for side := range life {
			now := m.FighterState(side).Health
			if now < life[side] {
				res.blows[1-side]++
				if res.firstBlow < 0 {
					res.firstBlow, res.firstBlowBy = fought, 1-side
				}
			}
			life[side] = now
		}
	}
	res.ticks = fought
	res.knockout = life[0] <= 0 || life[1] <= 0
	switch {
	case life[0] <= 0 && life[1] > 0:
		res.winner = 1
	case life[1] <= 0 && life[0] > 0:
		res.winner = 0
	case life[0] > life[1]:
		res.winner = 0
	case life[1] > life[0]:
		res.winner = 1
	}
	return res
}

// winsOf plays seeds 1 to n and counts the rounds the computer (side 1) wins
// and the rounds it won by a knockout.
func winsOf(t *testing.T, n int, level float64, side0 player) (computer, side0Wins, knockouts int) {
	t.Helper()
	fighters := opponentFighters(t)
	for seed := uint64(1); seed <= uint64(n); seed++ {
		r := playOpponentRound(t, fighters, seed, level, side0)
		switch r.winner {
		case 1:
			computer++
		case 0:
			side0Wins++
		}
		if r.knockout && r.winner == 1 {
			knockouts++
		}
	}
	return computer, side0Wins, knockouts
}

// The computer at the default level knocks out a player who stands still
// within the minute, whatever the seed.
func TestOpponent_Level4KnocksOutAPlayerWhoStandsStillWithinAMinute(t *testing.T) {
	_, _, knockouts := winsOf(t, 20, 4, standsStill)
	if knockouts != 20 {
		t.Errorf("the computer knocked out the player in %d of 20 rounds, want 20", knockouts)
	}
}

// Against itself the default level is level: neither side wins much more than
// half of the rounds.
func TestOpponent_Level4AgainstItselfIsNearHalfAndHalf(t *testing.T) {
	computer, side0Wins, _ := winsOf(t, 20, 4, sameAI)
	if computer < 6 || side0Wins < 6 {
		t.Errorf("sides won %d and %d of 20 rounds, want each between 6 and 14", side0Wins, computer)
	}
}

// At the lowest level a beginner wins: one who walks up and plays the chain,
// jab, cross, kick, over and over, beats the computer in most rounds.
func TestOpponent_Level1LosesToABeginnerWhoChains(t *testing.T) {
	computer, beginner, _ := winsOf(t, 10, 1, chains)
	if beginner < 6 {
		t.Errorf("the beginner won %d of 10 rounds against level 1 (computer %d), want at least 6", beginner, computer)
	}
}

// At the default level a player who plays the chain over and over wins some
// rounds and loses more: 7 or 8 of 20 (15 of 40 seeds measured).
func TestOpponent_Level4CanBeBeatenByAPlayerWhoChains(t *testing.T) {
	computer, chainer, _ := winsOf(t, 20, 4, chains)
	if chainer < 5 || chainer > 11 {
		t.Errorf("the player who chains won %d of 20 rounds against level 4 (computer %d), want 5 to 11", chainer, computer)
	}
}

// At the highest level that player loses.
func TestOpponent_Level8BeatsAPlayerWhoChains(t *testing.T) {
	computer, chainer, _ := winsOf(t, 10, 8, chains)
	if computer < 9 {
		t.Errorf("level 8 won %d of 10 rounds against a player who chains (player %d), want at least 9", computer, chainer)
	}
}

// The computer guards: facing an opponent that jabs every third of a second
// from reach, at level 8 it goes through a guard state (130, and the guard hit
// 150) in some of eight rounds of half a minute, and a fighter without AI
// never does.
func TestOpponent_Level8GuardsWhatAJabbingPlayerThrows(t *testing.T) {
	guards := func(level float64, seeds int) int {
		rounds := 0
		fighters := opponentFighters(t)
		for seed := 1; seed <= seeds; seed++ {
			m, err := NewMatch(fighters[0], fighters[1], dojoStage(), Setup{Rounds: 1, TimeLimitSeconds: 60, AILevel: [2]float64{0, level}, Seed: int32(seed)})
			if err != nil {
				t.Fatal(err)
			}
			var in [2]input.TickInput
			in[0].Buttons = map[string]bool{}
			cpu := NewCPU(max(level, 1), SeededDraw(uint64(seed)))
			seen := false
			for tick := 0; tick < 1800 && !m.RoundEnded() && !seen; tick++ {
				gap := m.FighterState(1).Position.X - m.FighterState(0).Position.X
				in[0].Right = gap > 60
				in[0].Buttons["x"] = gap <= 75 && tick%20 == 0
				if level > 0 {
					cpu.Play(m, 1, &in[1])
				}
				if err := m.Step(in); err != nil {
					t.Fatal(err)
				}
				no := m.FighterState(1).StateNo
				seen = no == 130 || no == 150
			}
			if seen {
				rounds++
			}
		}
		return rounds
	}
	if got := guards(8, 8); got == 0 {
		t.Error("level 8 never guarded a jab in 8 rounds")
	}
	if got := guards(0, 3); got != 0 {
		t.Errorf("a fighter without AI guarded in %d rounds: the test cannot tell the AI's guard from a jammed one", got)
	}
}

// A knocked out mannequin ends its fall lying in state 5150, which the end of
// the round waits for, 900 ticks at most (over.forcewintime): with the default
// timings the round is over some 400 ticks after the blow, whichever side lost.
func TestOpponent_TheRoundEndsSoonAfterTheKnockout(t *testing.T) {
	fighters := opponentFighters(t)
	for loser := range 2 {
		var setup Setup
		setup.Rounds, setup.Seed = 1, 1
		setup.AILevel[1-loser] = 8
		m, err := NewMatch(fighters[0], fighters[1], dojoStage(), setup)
		if err != nil {
			t.Fatal(err)
		}
		cpu := NewCPU(8, SeededDraw(1))
		var in [2]input.TickInput
		afterKO := 0
		for tick := 0; tick < 6000 && !m.RoundEnded(); tick++ {
			cpu.Play(m, 1-loser, &in[1-loser])
			if err := m.Step(in); err != nil {
				t.Fatal(err)
			}
			if m.FighterState(loser).Health <= 0 {
				afterKO++
			}
		}
		if state := m.FighterState(loser).StateNo; state != 5150 {
			t.Errorf("side %d, knocked out, ends the round in state %d, want 5150", loser, state)
		}
		if !m.RoundEnded() || afterKO > 600 {
			t.Errorf("side %d knocked out: round over %v, %d ticks after, want at most 600", loser, m.RoundEnded(), afterKO)
		}
	}
}

// OPPONENT_TABLE=1 prints the measures of backlog 167.
func TestOpponent_PrintTable(t *testing.T) {
	if os.Getenv("OPPONENT_TABLE") == "" {
		t.Skip("set OPPONENT_TABLE=1 to print the table")
	}
	fighters := opponentFighters(t)
	var out strings.Builder
	fmt.Fprintln(&out, "| level | other side | CPU wins | other side wins | draws | first blow, median s | round length, median s | blows by CPU, mean |")
	fmt.Fprintln(&out, "|---|---|---|---|---|---|---|---|")
	for _, level := range []float64{1, 2, 3, 4, 8} {
		for _, p := range []player{standsStill, pressesEveryHalfSecond, walksInAndThrows, chains, sameAI} {
			var wins [3]int
			var firsts, lens []int
			blows := 0
			for seed := uint64(1); seed <= 20; seed++ {
				r := playOpponentRound(t, fighters, seed, level, p)
				wins[r.winner+1]++
				if r.firstBlow >= 0 {
					firsts = append(firsts, r.firstBlow)
				}
				lens = append(lens, r.ticks)
				blows += r.blows[1]
			}
			fmt.Fprintf(&out, "| %.0f | %s | %d | %d | %d | %s | %s | %.1f |\n", level, p, wins[2], wins[1], wins[0],
				medianSeconds(firsts, 20), medianSeconds(lens, 20), float64(blows)/20)
		}
	}
	t.Log("\n" + out.String())
}

func medianSeconds(ticks []int, of int) string {
	if len(ticks) == 0 {
		return "none"
	}
	sorted := append([]int(nil), ticks...)
	for i := range sorted {
		for j := i + 1; j < len(sorted); j++ {
			if sorted[j] < sorted[i] {
				sorted[i], sorted[j] = sorted[j], sorted[i]
			}
		}
	}
	text := fmt.Sprintf("%.1f", float64(sorted[len(sorted)/2])/60)
	if len(ticks) < of {
		text += fmt.Sprintf(" (%d/%d seeds)", len(ticks), of)
	}
	return text
}

// OPPONENT_DEV=level,player,seeds prints each round (player is the
// number of one of the players above, from 0: 4 chains).
func TestOpponent_PrintRounds(t *testing.T) {
	spec := os.Getenv("OPPONENT_DEV")
	if spec == "" {
		t.Skip("set OPPONENT_DEV=level,player,seeds to print the rounds")
	}
	var level float64
	var p, seeds int
	if _, err := fmt.Sscanf(spec, "%g,%d,%d", &level, &p, &seeds); err != nil {
		t.Fatal(err)
	}
	fighters := opponentFighters(t)
	for seed := 1; seed <= seeds; seed++ {
		r := playOpponentRound(t, fighters, uint64(seed), level, player(p))
		t.Logf("seed %2d: winner %2d, first blow %4d by %d, ticks %4d, blows %v", seed, r.winner, r.firstBlow, r.firstBlowBy, r.ticks, r.blows)
	}
}
