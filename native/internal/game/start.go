package game

import (
	"github.com/openkakutou/engine/v2"
	"github.com/openkakutou/engine/v2/match"
	"github.com/openkakutou/stage"
)

// StartingFighter is where the fighter of slot starts a round on st, and how it
// faces: the stage's [PlayerInfo] pNstartx, pNstarty and pNfacing, in the
// stage's localcoord units, scaled to the fighters' space as Ikemen GO's
// Char.posReset does (char.go:7743-7758, startx * stage.localscl / char.localscl).
// The engine's y is up where the stage's is down. Health is left to the caller.
// A slot the stage has no start for (the library gives 8 players) starts at 0.
func StartingFighter(st *stage.Stage, slot int) match.FighterState {
	k := FighterScale(st)
	var start stage.PlayerStart
	if slot >= 0 && slot < len(st.PlayerStarts.Players) {
		start = st.PlayerStarts.Players[slot]
	}
	return match.FighterState{
		Side:     match.SideOfSlot(slot),
		Position: match.Position{X: float64(start.X) * k, Y: float64(-start.Y) * k},
		Facing:   startFacing(start.Facing, slot),
		Health:   DefaultHealth,
	}
}

// startedBy is start as program starts a round on it: its x in the fighter's
// own space, as the engine keeps the fighter's numbers (engine
// docs/localcoord.md); the stage gives it in the common one.
func startedBy(start match.FighterState, program engine.FighterProgram) match.FighterState {
	start.Position.X = program.StartX(start.Position.X)
	return start
}

// StartingFighters are the two leaders' starts on st.
func StartingFighters(st *stage.Stage) [2]match.FighterState {
	return [2]match.FighterState{StartingFighter(st, int(match.SideP1)), StartingFighter(st, int(match.SideP2))}
}

// startFacing is the engine's facing for a stage's pNfacing of slot. A 0 (a
// stage that leaves pNfacing out of players 1 and 2) is Ikemen GO's facing 0, a
// fighter that is taken for facing right yet never moves along x and never
// turns (recorded on a test stage); the engine has no such facing, so the
// fighter faces its side's usual way.
// shortcut: engine facing 0, needed to play such a stage as Ikemen GO does.
func startFacing(facing, slot int) match.Facing {
	if facing < 0 || (facing == 0 && slot%2 == 1) {
		return match.FacingLeft
	}
	return match.FacingRight
}
