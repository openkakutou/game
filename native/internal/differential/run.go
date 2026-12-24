package differential

import (
	"fmt"
	"io/fs"

	enginediff "github.com/openkakutou/engine/v2/differential"
	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/engine/v2/round"

	"github.com/openkakutou/game/native/internal/game"
)

// commonDir is the folder of the content holding the common state files
// (Ikemen GO's data/).
const commonDir = "common"

// ikemenRoundSeconds is the round time Ikemen GO plays with by default
// (config.ini RoundTime), which the recording keeps.
const ikemenRoundSeconds = 99

// RunGame plays the match's script through the game's match, as a one-round
// match (a drawn round followed by the next), and returns one frame per
// tick: tick k reads script frame k-1, as in the engine's run. The run stops
// when the match is over. The characters
// and the stage are names in content, which holds the common state files
// under common/.
//
// Known limits: one script frame is one simulation tick, the KO slow motion
// left out (the game's frame loop applies it).
func RunGame(m enginediff.Match, content fs.FS) ([]Frame, error) {
	st, err := game.LoadStage(content, m.Stage)
	if err != nil {
		return nil, fmt.Errorf("loading %s: %w", m.Stage, err)
	}
	var fighters [2]*game.Fighter
	for i, def := range [2]string{m.P1, m.P2} {
		f, err := game.LoadFighter(content, def, commonDir)
		if err != nil {
			return nil, fmt.Errorf("loading %s: %w", def, err)
		}
		if len(f.Missing) != 0 {
			return nil, fmt.Errorf("%s: state files not found: %v", def, f.Missing)
		}
		fighters[i] = f
	}
	match, err := game.NewMatch(fighters[0], fighters[1], st, matchSetup(m))
	if err != nil {
		return nil, err
	}
	frames := make([]Frame, 0, len(m.Script))
	for tick := 1; tick <= len(m.Script) && !match.Over; tick++ {
		if err := match.Step([2]input.TickInput{m.Script[tick-1][0], m.Script[tick-1][1]}); err != nil {
			return nil, fmt.Errorf("tick %d: %w", tick, err)
		}
		frames = append(frames, snapshot(tick, match))
		// A round that decides nothing (a draw) is followed by another, as
		// Ikemen GO plays it until a side wins.
		if match.RoundEnded() && !match.Over {
			if err := match.NextRound(); err != nil {
				return nil, fmt.Errorf("tick %d: %w", tick, err)
			}
		}
	}
	return frames, nil
}

// matchSetup is the setup the match folder is played with: its rounds (one
// by default), Ikemen GO's round time, the folder's timings, seed and
// round-1 life.
func matchSetup(m enginediff.Match) game.Setup {
	// The recording plays m.Rounds rounds: a best of 2n-1 does not end before the nth.
	rounds := 2*max(m.Rounds, 1) - 1
	return game.Setup{
		Rounds:           rounds,
		TimeLimitSeconds: ikemenRoundSeconds,
		Timings:          timings(m.Timings),
		Seed:             m.Seed,
		Start:            [2]game.StartValues{{Life: m.P1Life}, {Life: m.P2Life}},
	}
}

// timings is the match folder's round timings; a zero value is the engine's
// default, which the game's setup fills in the same way, except callTime:
// there 0 means no hold, so a folder without one gets the engine's 60.
func timings(t enginediff.Timings) round.Timings {
	callTime := t.CallTime
	if callTime == 0 {
		callTime = round.DefaultTimings.CallTime
	}
	return round.Timings{
		StartWaitTime: t.StartWaitTime, CtrlTime: t.CtrlTime,
		OverWaitTime: t.OverWaitTime, OverWinTime: t.OverWinTime, OverTime: t.OverTime,
		OverHitTime: t.OverHitTime, OverForceWinTime: t.OverForceWinTime,
		CallTime: callTime,
	}
}

// snapshot is the frame after a tick, in Ikemen GO's conventions.
func snapshot(tick int, m *game.Match) Frame {
	frame := Frame{
		Frame:  enginediff.Frame{Tick: tick, RoundState: m.RoundState()},
		Camera: Camera{X: m.CameraX(), Y: m.CameraY(), Zoom: m.CameraZoom()},
		Timer:  m.State.RoundTimer,
	}
	frame.P = make([]enginediff.Fighter, 2)
	for side := range frame.P {
		frame.P[side] = enginediff.FighterOf(*m.FighterContext(side))
		frame.Combo[side] = m.ComboHits(side)
		frame.Wins[side] = len(m.Wins[side])
	}
	return frame
}
