// Package differential compares a whole match played by the game with the
// same match recorded in Ikemen GO (backlog item 051, roadmap decision 038):
// both run the same scripted inputs from the same seed, and the comparison
// reports the first frame where the two differ. The fighters' own state is
// the engine's trace format (engine package differential); this package adds
// what the game owns around it: the camera, the round timer, the combo
// counters and the rounds won.
package differential

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"slices"
	"strings"

	enginediff "github.com/openkakutou/engine/v2/differential"
)

// Frame is the state of the match after one tick, in Ikemen GO's
// conventions. The JSON names are the keys of the table the Ikemen GO module
// (differential/record/okgame.lua) builds.
type Frame struct {
	enginediff.Frame
	Camera Camera `json:"cam"`
	// Timer is the round's remaining time in ticks (Ikemen GO
	// timeRemaining).
	Timer int `json:"tr"`
	// Combo is each side's combo hits (Ikemen GO comboCount), Wins the rounds
	// each side has won (roundsWon), P1 first.
	Combo [2]int `json:"cb"`
	Wins  [2]int `json:"rw"`
	// Score is the points of the round of each side (score); nil in a trace recorded before it was read.
	Score *[2]float64 `json:"sc,omitempty"`
}

// Camera is the camera's position, in stage units, and its zoom (Ikemen GO
// cameraPosX, cameraPosY, cameraZoom).
type Camera struct {
	X    float64 `json:"x"`
	Y    float64 `json:"y"`
	Zoom float64 `json:"z"`
}

// dumpPrefix starts each line Ikemen GO's -debugdump prints.
const dumpPrefix = "IKEMEN_DUMP:"

// ParseStdout reads the frames out of Ikemen GO's standard output: the lines
// starting with "IKEMEN_DUMP:", everything else is ignored. A tick dumped again
// right after itself keeps its first dump, as in the engine's traces: Ikemen GO
// dumps on every frame, and the KO slow motion takes several for a tick.
func ParseStdout(r io.Reader) ([]Frame, error) {
	frames, err := readLines(r, dumpPrefix, "stdout", false)
	if err != nil {
		return nil, err
	}
	if len(frames) == 0 {
		return nil, fmt.Errorf("no %s line in the output", dumpPrefix)
	}
	return slices.CompactFunc(frames, func(a, b Frame) bool { return a.Tick == b.Tick }), nil
}

// ReadTrace reads a trace written by WriteTrace. A key Frame does not know
// fails the read, as in the engine's traces: a renamed field is never
// silently dropped.
func ReadTrace(r io.Reader) ([]Frame, error) {
	return readLines(r, "", "trace", true)
}

// WriteTrace writes the frames as JSON Lines, one frame per line.
func WriteTrace(w io.Writer, frames []Frame) error {
	for _, frame := range frames {
		line, err := json.Marshal(frame)
		if err != nil {
			return fmt.Errorf("encoding frame %d: %w", frame.Tick, err)
		}
		line = append(line, '\n')
		if _, err := w.Write(line); err != nil {
			return fmt.Errorf("writing frame %d: %w", frame.Tick, err)
		}
	}
	return nil
}

// readLines decodes one frame per line starting with prefix; other lines
// are skipped. what names the input in errors; strict rejects unknown keys.
func readLines(r io.Reader, prefix, what string, strict bool) ([]Frame, error) {
	var frames []Frame
	scanner := bufio.NewScanner(r)
	scanner.Buffer(nil, 1<<20)
	for lineNo := 1; scanner.Scan(); lineNo++ {
		payload, ok := strings.CutPrefix(scanner.Text(), prefix)
		if !ok || strings.TrimSpace(payload) == "" {
			continue
		}
		var frame Frame
		decoder := json.NewDecoder(strings.NewReader(payload))
		if strict {
			decoder.DisallowUnknownFields()
		}
		if err := decoder.Decode(&frame); err != nil {
			return nil, fmt.Errorf("%s line %d: %w", what, lineNo, err)
		}
		frames = append(frames, frame)
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("reading %s: %w", what, err)
	}
	return frames, nil
}
