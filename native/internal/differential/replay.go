package differential

import (
	"errors"

	enginediff "github.com/openkakutou/engine/v2/differential"
	"github.com/openkakutou/engine/v2/input"

	"github.com/openkakutou/game/native/internal/game"
	"github.com/openkakutou/game/native/internal/mode"
)

// ReplayOf is the game's replay of a one-on-one match folder: the setup
// RunGame plays and the script's inputs of players 1 and 2, so that the game
// plays the match itself, screens included.
func ReplayOf(m enginediff.Match) (*game.Replay, error) {
	if m.IsTeam() {
		return nil, errors.New("a team match has no replay here: the game's replay holds one character a side")
	}
	head := game.Replay{Stage: m.Stage, Setup: matchSetup(m)}
	for side, def := range [2]string{m.P1, m.P2} {
		head.Sides[side] = game.ReplaySide{Team: mode.TeamSingle, Characters: []string{def}}
	}
	ticks := make([][2]input.TickInput, len(m.Script))
	for i, slots := range m.Script {
		ticks[i] = [2]input.TickInput{slots[0], slots[1]}
	}
	return game.NewReplay(head, ticks), nil
}
