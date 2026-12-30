package differential

import (
	"fmt"
	"io/fs"
	"math/rand/v2"
	"strings"

	enginediff "github.com/openkakutou/engine/v2/differential"
	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/engine/v2/match"

	"github.com/openkakutou/game/native/internal/game"
)

// fightLines is the longest script WriteFight makes: more than three rounds of 99 seconds.
const fightLines = 24000

// near is the distance under which a player attacks, in lengths of a 320 wide screen.
const near = 75

// WriteFight plays the match of a folder to its end with two players that choose their moves by turns, near each other
// or far, and returns the inputs.txt that plays it again. The same seed gives the same fight, for the same characters.
// Its moves are the motions of our own characters' commands. It fails when nobody has won within the script.
func WriteFight(m enginediff.Match, content fs.FS, seed uint64) (string, error) {
	draw := rand.New(rand.NewPCG(seed, seed))
	players := [2]*fightPlayer{{draw: draw}, {draw: draw}}
	var script [][2]input.TickInput
	won := false
	read := func(line int, m *game.Match) (in [2]input.TickInput, more bool) {
		// The lines the slow motion passes over hold what was held.
		for len(script) < line {
			script = append(script, script[len(script)-1])
		}
		for side := range in {
			in[side] = players[side].next(m, side)
		}
		script = append(script, in)
		return in, line < fightLines
	}
	err := playWith(m, content, read, func(_ int, _ [2]input.TickInput, m *game.Match) { won = m.Over })
	if err != nil {
		return "", err
	}
	if !won {
		return "", fmt.Errorf("nobody has won in %d frames: try another seed", fightLines)
	}
	return fmt.Sprintf("# a whole fight, written by game-trace fight -seed %d\n%s", seed, scriptText(script)), nil
}

// fightPlayer plays one side: the steps of the move it has chosen, then another move.
type fightPlayer struct {
	draw  *rand.Rand
	steps []fightStep
}

// fightStep is what is held for some frames: letters of direction, F and B being towards the opponent and away, and
// buttons.
type fightStep struct {
	keys   string
	frames int
}

// The motions of our characters' special moves, each ended by a button.
var fightMotions = []string{"D DF F", "D DB B", "F DF D DB B", "D DF F D DF F"}

func (p *fightPlayer) next(m *game.Match, side int) input.TickInput {
	if !m.InFightAfterStep() {
		p.steps = nil
		return input.TickInput{}
	}
	if len(p.steps) == 0 {
		p.steps = p.choose(distance(m))
	}
	step := &p.steps[0]
	step.frames--
	in := hold(step.keys, m.FighterContext(side).Position.X < m.FighterContext(1-side).Position.X)
	if step.frames <= 0 {
		p.steps = p.steps[1:]
	}
	return in
}

func distance(m *game.Match) float64 {
	a, b := m.FighterContext(0), m.FighterContext(1)
	apart := match.ToCommon(a.Position.X, a.Scl()) - match.ToCommon(b.Position.X, b.Scl())
	return max(apart, -apart)
}

// choose is a move: closing in, a special move from afar, a blow, a guard or a jump.
func (p *fightPlayer) choose(apart float64) []fightStep {
	button := string("xyzabc"[p.draw.IntN(6)])
	rest := fightStep{"", 4 + p.draw.IntN(14)}
	roll := p.draw.IntN(100)
	if apart > near {
		switch {
		case roll < 45:
			return []fightStep{{"F", 10 + p.draw.IntN(30)}}
		case roll < 60:
			return []fightStep{{"F", 3}, {"", 3}, {"F", 12}, rest}
		case roll < 72:
			return []fightStep{{"UF", 4}, {"", 18}, {button, 3}, rest}
		}
		return append(p.motion(button), rest)
	}
	switch {
	case roll < 30:
		return []fightStep{{button, 3}, rest}
	case roll < 45:
		return []fightStep{{"D", 4}, {"D" + button, 3}, rest}
	case roll < 53:
		return []fightStep{{"F", 2}, {"F" + button, 3}, rest}
	case roll < 68:
		return []fightStep{{"B", 15 + p.draw.IntN(30)}}
	case roll < 74:
		return []fightStep{{"DB", 15 + p.draw.IntN(30)}}
	case roll < 80:
		return []fightStep{{"UF", 4}, {"", 12}, {button, 3}, rest}
	}
	return append(p.motion(button), rest)
}

func (p *fightPlayer) motion(button string) []fightStep {
	var steps []fightStep
	for _, keys := range strings.Fields(fightMotions[p.draw.IntN(len(fightMotions))]) {
		steps = append(steps, fightStep{keys, 3})
	}
	last := &steps[len(steps)-1]
	last.keys += button
	return steps
}

// hold is the keys held as the pad gives them, right being the side of the opponent or not.
func hold(keys string, right bool) input.TickInput {
	in := input.TickInput{Buttons: map[string]bool{}}
	for _, key := range keys {
		switch key {
		case 'U':
			in.Up = true
		case 'D':
			in.Down = true
		case 'F':
			in.Right, in.Left = right, !right
		case 'B':
			in.Right, in.Left = !right, right
		default:
			in.Buttons[string(key)] = true
		}
	}
	return in
}

// scriptText is a script as inputs.txt holds it: a line for each run of the same keys.
func scriptText(script [][2]input.TickInput) string {
	var text strings.Builder
	for start := 0; start < len(script); {
		keys := keysOf(script[start])
		end := start + 1
		for end < len(script) && keysOf(script[end]) == keys {
			end++
		}
		fmt.Fprintf(&text, "%d %s\n", end-start, keys)
		start = end
	}
	return text.String()
}

// keysOf is what the two players hold, as a line of inputs.txt writes it.
func keysOf(in [2]input.TickInput) string {
	var sides [2]string
	for side, held := range in {
		for _, direction := range []struct {
			held   bool
			letter string
		}{{held.Up, "U"}, {held.Down, "D"}, {held.Left, "L"}, {held.Right, "R"}} {
			if direction.held {
				sides[side] += direction.letter
			}
		}
		for _, button := range "abcxyz" {
			if held.Buttons[string(button)] {
				sides[side] += string(button)
			}
		}
		if sides[side] == "" {
			sides[side] = "-"
		}
	}
	return sides[0] + " " + sides[1]
}
