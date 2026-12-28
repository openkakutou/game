package differential

import (
	"errors"
	"io/fs"

	enginediff "github.com/openkakutou/engine/v2/differential"
	"github.com/openkakutou/engine/v2/input"

	"github.com/openkakutou/game/native/internal/game"
	"github.com/openkakutou/game/native/internal/mode"
)

// ReplayOf is the game's replay of a one-on-one match folder: the setup
// RunGame plays and the inputs of players 1 and 2 on each tick, so that the
// game plays the match itself, screens included. The game's replay holds a line
// a tick where the script holds one a frame, so the match is played to know
// which lines its ticks read; content is RunGame's.
func ReplayOf(m enginediff.Match, content fs.FS) (*game.Replay, error) {
	if m.IsTeam() {
		return nil, errors.New("a team match has no replay here: the game's replay holds one character a side")
	}
	head := game.Replay{Stage: m.Stage, Setup: matchSetup(m)}
	for side, def := range [2]string{m.P1, m.P2} {
		// The recordings dress P1 in palette 1 and P2 in palette 2 (record/ikemen.sh, run_ikemen).
		head.Sides[side] = game.ReplaySide{Team: mode.TeamSingle, Characters: []string{def}, Palettes: []int{side + 1}}
	}
	ticks := make([][2]input.TickInput, 0, len(m.Script))
	err := play(m, content, func(_ int, in [2]input.TickInput, _ *game.Match) {
		ticks = append(ticks, in)
	})
	if err != nil {
		return nil, err
	}
	return game.NewReplay(head, ticks), nil
}
