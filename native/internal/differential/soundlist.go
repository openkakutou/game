package differential

import (
	"fmt"
	"io/fs"
	"strings"

	enginediff "github.com/openkakutou/engine/v2/differential"
	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/game/native/internal/game"
)

// SoundListFile is the file of a match folder that keeps its SoundList.
const SoundListFile = "sounds.txt"

// gainsEvery is how many ticks apart the list tells how loud the sounds have become: a fighter that walks changes them
// at each tick.
const gainsEvery = 10

// SoundList is every sound the game asks for during the match, a line each: those that start, those stopped before their
// end and, every gainsEvery ticks, those whose loudness or speed has changed. It holds the game's requests, not what a device makes of them,
// so it is the same at every run.
func SoundList(m enginediff.Match, content fs.FS) ([]string, error) {
	var lines []string
	gains, speeds := map[int64]string{}, map[int64]float64{}
	var bars game.LevelSounds
	err := play(m, content, func(tick int, _ [2]input.TickInput, match *game.Match) {
		bars.Step(match, &recordedLifebar)
		for _, c := range match.DrainCues(nil) {
			lines = append(lines, fmt.Sprintf("%d %s", tick, cueLine(c)))
			if c.ID != 0 && !c.Stop {
				gains[c.ID] = gainLine(c.Left, c.Right)
				speeds[c.ID] = c.FreqMul
			}
		}
		if tick%gainsEvery != 0 {
			return
		}
		for _, g := range match.VoiceGains() {
			gain := gainLine(g.Left, g.Right)
			if gains[g.ID] == gain && speeds[g.ID] == g.FreqMul {
				continue
			}
			gains[g.ID] = gain
			if speeds[g.ID] != g.FreqMul {
				speeds[g.ID] = g.FreqMul
				gain += fmt.Sprintf(" speed %.3f", g.FreqMul)
			}
			lines = append(lines, fmt.Sprintf("%d sound %d %s", tick, g.ID, gain))
		}
	})
	return lines, err
}

func cueLine(c game.Cue) string {
	var line strings.Builder
	switch {
	case c.Stop && c.ID != 0:
		return fmt.Sprintf("stop sound %d", c.ID)
	case c.Stop:
		return fmt.Sprintf("stop owner %d channel %d", c.Owner, c.Channel)
	case c.Lifebar:
		fmt.Fprintf(&line, "play lifebar %d,%d", c.Group, c.Sample)
	case c.Common:
		fmt.Fprintf(&line, "play sound %d: common %d,%d", c.ID, c.Group, c.Sample)
	case c.GoFx:
		fmt.Fprintf(&line, "play sound %d: GO %d,%d", c.ID, c.Group, c.Sample)
	default:
		fmt.Fprintf(&line, "play sound %d: own %d,%d", c.ID, c.Group, c.Sample)
	}
	fmt.Fprintf(&line, " player %d owner %d channel %d %s", c.Slot+1, c.Owner, c.Channel, gainLine(c.Left, c.Right))
	if c.LowPriority {
		line.WriteString(" lowpriority")
	}
	if c.Priority != 0 {
		fmt.Fprintf(&line, " priority %d", c.Priority)
	}
	if c.FreqMul != 1 {
		fmt.Fprintf(&line, " speed %.3f", c.FreqMul)
	}
	if c.Plays != 1 {
		fmt.Fprintf(&line, " plays %d", c.Plays)
	}
	if c.LoopStart != 0 || c.LoopEnd != 0 || c.StartPosition != 0 {
		fmt.Fprintf(&line, " from %d loop %d to %d", c.StartPosition, c.LoopStart, c.LoopEnd)
	}
	return line.String()
}

func gainLine(left, right float32) string { return fmt.Sprintf("left %.3f right %.3f", left, right) }
