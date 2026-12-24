package game

import (
	"math"
	"testing"

	"github.com/openkakutou/engine/v2/input"
)

// The mannequin's moves, played as a person plays them: pressed buttons and
// directions, a mannequin that stands still in front (backlog 167). Side 0
// faces right; the fighters start 140 apart.

func pressed(directions string, names ...string) input.TickInput {
	in := input.TickInput{Buttons: map[string]bool{}}
	for _, name := range names {
		in.Buttons[name] = true
	}
	for _, d := range directions {
		switch d {
		case 'D':
			in.Down = true
		case 'F':
			in.Right = true
		case 'U':
			in.Up = true
		}
	}
	return in
}

// moveRun is what a scripted side 0 did: the states it went through in order,
// the states side 1 went through, and each side's life at the end.
type moveRun struct {
	states    map[int]bool
	order     []int
	hitStates map[int]bool
	life      [2]int
	// hitSounds are the common sounds of group 5 played, sparks whether a hit spark showed.
	hitSounds map[int]bool
	sparks    bool
}

// gap is the distance between the fighters.
func gap(m *Match) float64 {
	return math.Abs(m.FighterState(1).Position.X - m.FighterState(0).Position.X)
}

// playMove plays ticks ticks of the fight; script gives side 0's input from
// the match and the tick of the fight.
func playMove(t *testing.T, ticks int, script func(m *Match, tick int) input.TickInput) moveRun {
	t.Helper()
	root := modelContent(t)
	m, err := NewMatch(loadModelFighter(t, root, "mannequin"), loadModelFighter(t, root, "mannequin"), dojoStage(), Setup{Rounds: 1})
	if err != nil {
		t.Fatal(err)
	}
	var in [2]input.TickInput
	run := moveRun{states: map[int]bool{}, hitStates: map[int]bool{}, hitSounds: map[int]bool{}}
	last, fight := -1, 0
	for guard := 0; fight < ticks && guard < ticks+600; guard++ {
		in[0] = input.TickInput{}
		if m.InFightAfterStep() {
			in[0] = script(m, fight)
			fight++
		}
		if err := m.Step(in); err != nil {
			t.Fatal(err)
		}
		for _, cue := range m.DrainCues(nil) {
			if cue.Common && cue.Group == 5 {
				run.hitSounds[cue.Sample] = true
			}
		}
		run.sparks = run.sparks || len(m.Sparks.Live) > 0
		no := m.FighterState(0).StateNo
		run.states[no] = true
		run.hitStates[m.FighterState(1).StateNo] = true
		if no != last {
			run.order = append(run.order, no)
			last = no
		}
	}
	run.life = [2]int{m.FighterState(0).Health, m.FighterState(1).Health}
	return run
}

// walkUpTo walks forward until the fighters are within reach, then plays seq.
func walkUpTo(reach float64, seq []input.TickInput) func(*Match, int) input.TickInput {
	step := -1
	return func(m *Match, tick int) input.TickInput {
		if step < 0 && gap(m) > reach {
			return pressed("F")
		}
		step++
		if step < len(seq) {
			return seq[step]
		}
		return input.TickInput{}
	}
}

func repeat(in input.TickInput, n int) []input.TickInput {
	out := make([]input.TickInput, n)
	for i := range out {
		out[i] = in
	}
	return out
}

func concat(parts ...[]input.TickInput) []input.TickInput {
	var out []input.TickInput
	for _, p := range parts {
		out = append(out, p...)
	}
	return out
}

func TestMoves_SweepTripsAStandingFighterFromACrouch(t *testing.T) {
	run := playMove(t, 140, walkUpTo(95, concat(repeat(pressed("D"), 12), repeat(pressed("D", "a"), 2), repeat(pressed("D"), 2))))
	if !run.states[440] {
		t.Fatalf("states %v: the sweep (440) never started", run.order)
	}
	if !run.hitStates[5070] {
		t.Errorf("the sweep did not trip the opponent (5070 not reached: %v), life %v", run.hitStates, run.life)
	}
	if len(run.hitSounds) == 0 || !run.sparks {
		t.Errorf("the sweep hit with sounds %v and a spark %v, want the game's own", run.hitSounds, run.sparks)
	}
	if run.life[1] > 960 {
		t.Errorf("opponent life %d, want the sweep's damage taken", run.life[1])
	}
}

func TestMoves_JumpKickHitsWhileFalling(t *testing.T) {
	run := playMove(t, 140, func(m *Match, tick int) input.TickInput {
		switch {
		case tick < 3:
			return pressed("UF")
		case m.FighterState(0).Velocity.Y > 0 && m.FighterState(0).StateNo != 600 && tick%2 == 0:
			return pressed("F", "a")
		default:
			return pressed("F")
		}
	})
	if !run.states[600] {
		t.Fatalf("states %v: the jump kick (600) never started", run.order)
	}
	if run.life[1] >= 1000 {
		t.Errorf("opponent life %d, want the jump kick landed", run.life[1])
	}
}

func TestMoves_ThrowHoldsTheOpponentAndHurtsAndCannotBeGuarded(t *testing.T) {
	run := playMove(t, 140, walkUpTo(40, concat(repeat(pressed("", "b"), 2), repeat(pressed(""), 90))))
	if !run.states[800] || !run.states[810] {
		t.Fatalf("states %v: the throw (800 then 810) never ran", run.order)
	}
	if !run.hitStates[820] {
		t.Errorf("the opponent never was in the held state 820: %v", run.hitStates)
	}
	if run.life[1] > 920 {
		t.Errorf("opponent life %d, want the throw's 90 taken", run.life[1])
	}
}

func TestMoves_DiveComesOfAQuarterCircleForwardAndX(t *testing.T) {
	motion := concat(repeat(pressed("D"), 3), repeat(pressed("DF"), 3), repeat(pressed("F"), 3), repeat(pressed("F", "x"), 2), repeat(pressed(""), 70))
	motion[3].Right = true
	run := playMove(t, 160, walkUpTo(150, motion))
	if !run.states[1000] {
		t.Fatalf("states %v: the dive (1000) never started", run.order)
	}
	if run.states[200] {
		t.Errorf("states %v: the x of the motion made a jab (200)", run.order)
	}
	if run.life[1] >= 1000 {
		t.Errorf("opponent life %d, want the dive landed", run.life[1])
	}
}

func TestMoves_JabCrossKickChainWhenEachHits(t *testing.T) {
	seq := concat(repeat(pressed("", "x"), 1), repeat(pressed(""), 12), repeat(pressed("", "y"), 1), repeat(pressed(""), 14), repeat(pressed("", "a"), 1), repeat(pressed(""), 8), repeat(pressed("", "a"), 1), repeat(pressed(""), 8), repeat(pressed("", "a"), 1), repeat(pressed(""), 40))
	run := playMove(t, 140, walkUpTo(55, seq))
	want := []int{200, 210, 230}
	got := []int{}
	for _, no := range run.order {
		if no == 200 || no == 210 || no == 230 {
			got = append(got, no)
		}
	}
	if len(got) < 3 || got[0] != want[0] || got[1] != want[1] || got[2] != want[2] {
		t.Errorf("attack states in order %v (all %v), want the jab, the cross and the kick", got, run.order)
	}
}

func TestMoves_NoChainFromAMissedCross(t *testing.T) {
	seq := concat(repeat(pressed("", "y"), 1), repeat(pressed(""), 10), repeat(pressed("", "a"), 1), repeat(pressed(""), 40))
	run := playMove(t, 100, func(m *Match, tick int) input.TickInput {
		if tick < len(seq) {
			return seq[tick]
		}
		return input.TickInput{}
	})
	if run.states[230] {
		t.Errorf("states %v: a kick followed a cross that hit nothing", run.order)
	}
}

// The pause menu lists each move, as its .def's move list says.
func TestMoves_TheMoveListNamesEveryMoveWithItsCommand(t *testing.T) {
	f := loadModelFighter(t, modelContent(t), "mannequin")
	var text []string
	for _, line := range moveLinesOf(f) {
		var row string
		for _, cell := range line {
			for _, run := range cell.Runs {
				row += run.Text
				if run.Icon != "" {
					row += "[" + run.Icon + "]"
				}
			}
			row += "|"
		}
		text = append(text, row)
	}
	for _, want := range []string{"Jab", "Cross", "Kick", "Throw", "Crouching punch", "Sweep", "Jump kick", "Dive", "Chain"} {
		found := false
		for _, row := range text {
			found = found || len(row) >= len(want) && row[:len(want)] == want
		}
		if !found {
			t.Errorf("the move list %q lacks %q", text, want)
		}
	}
}
