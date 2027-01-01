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
// tick, as in the engine's run. The run stops when the match is over or the
// script is. The characters and the stage are names in content, which holds
// the common state files under common/.
func RunGame(m enginediff.Match, content fs.FS) ([]Frame, error) {
	frames := make([]Frame, 0, len(m.Script))
	err := play(m, content, func(tick int, _ [2]input.TickInput, match *game.Match) {
		frames = append(frames, snapshot(tick, match))
	})
	if err != nil {
		return nil, err
	}
	return frames, nil
}

// play plays the match and calls after for each tick it steps, with the
// inputs the tick read. A tick reads the script's line of its first frame: the
// KO slow motion takes several frames, so several lines, for a tick (Ikemen GO's
// replay is read on every frame, netplay.go:1257).
func play(m enginediff.Match, content fs.FS, after func(tick int, in [2]input.TickInput, match *game.Match)) error {
	return playWith(m, content, func(line int, _ *game.Match) (in [2]input.TickInput, more bool) {
		if line >= len(m.Script) {
			return in, false
		}
		return [2]input.TickInput{m.Script[line][0], m.Script[line][1]}, true
	}, after)
}

// playWith is play with the inputs of each tick given by read, from its line; none left ends it.
func playWith(m enginediff.Match, content fs.FS, read func(line int, match *game.Match) ([2]input.TickInput, bool), after func(tick int, in [2]input.TickInput, match *game.Match)) error {
	match, err := startMatch(m, content)
	if err != nil {
		return err
	}
	line := 0
	for tick := 1; !match.Over; tick++ {
		in, more := read(line, match)
		if !more {
			return nil
		}
		if err := match.Step(in); err != nil {
			return fmt.Errorf("tick %d: %w", tick, err)
		}
		line++
		for !match.Advances() {
			match.HoldFrame() // the camera follows on the frames the slow motion holds
			line++
		}
		// The recording of a tick holds the camera of its last frame (match kfm-ko, ticks 282 to 315).
		after(tick, in, match)
		// A round that decides nothing (a draw) is followed by another, as
		// Ikemen GO plays it until a side wins.
		if match.RoundEnded() && !match.Over {
			if err := match.NextRound(); err != nil {
				return fmt.Errorf("tick %d: %w", tick, err)
			}
		}
	}
	return nil
}

// startMatch loads the match folder's characters and stage and starts its match.
func startMatch(m enginediff.Match, content fs.FS) (*game.Match, error) {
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
		f.PaletteNo = i + 1 // record/ikemen.sh gives player 2 the second one
		fighters[i] = f
	}
	setup := matchSetup(m)
	// The recording plays with Ikemen GO's own fightfx: an Explod of an F animation
	// it lacks is not made, so NumExplod does not count it (commitExplod). The effects of the prefix GO are the
	// game's own, which have the numbers and the lengths of Ikemen GO's: without them the engine would skip the
	// Explods that ask for one, where the game plays them.
	setup.Effects = &game.CommonEffects{Numbers: game.FightFxNumbers(content, nil), GoFx: game.LoadGoFx(content, nil)}
	started, err := game.NewMatch(fighters[0], fighters[1], st, setup)
	if err != nil {
		return nil, err
	}
	started.ReadStageFiles(content, m.Stage)
	return started, nil
}

// matchSetup is the setup the match folder is played with: its rounds (one
// by default), Ikemen GO's round time, the folder's timings, seed and
// round-1 life, player 2 at home (the recordings start with -loadmotif,
// main.lua:1025-1027), and v1.0.0's rules when it was recorded on it.
func matchSetup(m enginediff.Match) game.Setup {
	// m.Rounds are the rounds that win the match: n of a best of 2n-1.
	rounds := 2*max(m.Rounds, 1) - 1
	seconds := ikemenRoundSeconds
	if m.Time > 0 {
		seconds = m.Time
	}
	return game.Setup{
		Rounds:           rounds,
		TimeLimitSeconds: seconds,
		Timings:          timings(m.Timings),
		Seed:             m.Seed,
		HomeSide:         1,
		Start:            [2]game.StartValues{{Life: m.P1Life, Power: m.P1Power}, {Life: m.P2Life, Power: m.P2Power}},
		Ikemen100Bugs:    m.RecordedOn == "",
	}
}

// timings is the match folder's round timings; a zero value is the engine's
// default, which the game's setup fills in the same way, except callTime:
// there 0 means no hold, so a folder without one gets the engine's 60. A folder
// without fadeOutTime has Ikemen GO's fade out of 30 ticks.
func timings(t enginediff.Timings) round.Timings {
	callTime := t.CallTime
	if callTime == 0 {
		callTime = round.DefaultTimings.CallTime
	}
	fadeOut := 30
	if t.FadeOutTime != nil {
		fadeOut = *t.FadeOutTime
	}
	return round.Timings{
		StartWaitTime: t.StartWaitTime, CtrlTime: t.CtrlTime,
		OverWaitTime: t.OverWaitTime, OverWinTime: t.OverWinTime, OverTime: t.OverTime,
		OverHitTime: t.OverHitTime, OverForceWinTime: t.OverForceWinTime,
		CallTime: callTime, FadeOut: fadeOut,
	}
}

// snapshot is the frame after a tick, in Ikemen GO's conventions.
func snapshot(tick int, m *game.Match) Frame {
	frame := Frame{
		Frame:  enginediff.Frame{Tick: tick, RoundState: m.RoundState()},
		Camera: Camera{X: m.CameraX(), Y: m.CameraY(), Zoom: m.EngineCamera().Zoom},
		Timer:  m.State.RoundTimer,
	}
	points := m.State.Score
	frame.Score = &[2]float64{float64(points[0]), float64(points[1])}
	frame.P = make([]enginediff.Fighter, 2)
	for side := range frame.P {
		frame.P[side] = enginediff.FighterOf(*m.FighterContext(side))
		frame.Combo[side] = m.ComboCount(side)
		frame.Wins[side] = len(m.Wins[side])
		if m.FighterContext(side).Side < 0 {
			// The recorder reads the score and the rounds won of the fighter: one that belongs to no side has none (v1.0.0,
			// char.go:8889-8892 and 6109-6113). Its combo is the ComboCount trigger's, 0 for it already.
			frame.Score[side], frame.Wins[side] = 0, 0
		}
	}
	return frame
}
