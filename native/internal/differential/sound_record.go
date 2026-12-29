package differential

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"math"
	"strconv"
	"strings"
	"time"
)

// recordedVolume is what Ikemen GO's output multiplies the sounds by: half its default WavVolume of 80 (v1.0.0,
// Normalizer.Stream, sound.go:55).
const recordedVolume = 0.4

// lateTick is how long after the one before it a tick is late: its sounds played on while the match waited.
const lateTick = 40 * time.Millisecond

// TickTime is when a tick was printed.
type TickTime struct {
	Tick int
	At   time.Time
}

// ReadTickTimes reads Ikemen GO's standard output as it comes, writes it to stdout and notes when each tick was printed.
func ReadTickTimes(r io.Reader, stdout io.Writer, now func() time.Time) ([]TickTime, error) {
	var times []TickTime
	lines := bufio.NewScanner(r)
	lines.Buffer(nil, 1<<24)
	for lines.Scan() {
		number, isTick := strings.CutPrefix(lines.Text(), "OKGAME_TURN:")
		if isTick {
			tick, err := strconv.Atoi(strings.TrimSpace(number))
			if err != nil {
				return nil, fmt.Errorf("tick %q: %w", number, err)
			}
			times = append(times, TickTime{tick, now()})
		}
		if _, err := fmt.Fprintln(stdout, lines.Text()); err != nil {
			return nil, err
		}
	}
	return times, lines.Err()
}

// RecordedLevels is how loud each tick of ours is in raw, what Ikemen GO put out as 16-bit stereo samples. Ikemen GO
// writes them as they would be heard, some time after the tick that asked for them: that time, the same for the whole
// match, is the one that agrees best with ours. A tick within a second after a late one has no level (NaN).
func RecordedLevels(raw []byte, times []TickTime, ours []Level) ([]Level, error) {
	at := map[int]time.Duration{}
	late := map[int]bool{}
	for i, t := range times {
		at[t.Tick] = t.At.Sub(times[0].At)
		if i > 0 && t.At.Sub(times[i-1].At) > lateTick {
			for after := range 60 {
				late[t.Tick+after] = true
			}
		}
	}
	if len(at) == 0 || len(at) < len(ours) {
		return nil, fmt.Errorf("%d ticks recorded, %d played", len(at), len(ours))
	}
	levelsAfter := func(delay time.Duration) []Level {
		levels := make([]Level, len(ours))
		for i := range ours {
			levels[i] = noLevel()
			since, known := at[i+1]
			if known && !late[i+1] {
				levels[i] = rawLevel(raw, int((since+delay).Seconds()*soundRate))
			}
		}
		return levels
	}
	var best []Level
	least := math.Inf(1)
	for delay := -time.Second; delay < 20*time.Second; delay += 5 * time.Millisecond {
		levels := levelsAfter(delay)
		apart := 0.0
		for i, l := range levels {
			if !math.IsNaN(l.Left) && !math.IsNaN(ours[i].Left) {
				apart += (l.Left-ours[i].Left)*(l.Left-ours[i].Left) + (l.Right-ours[i].Right)*(l.Right-ours[i].Right)
			}
		}
		if apart < least {
			best, least = levels, apart
		}
	}
	return best, nil
}

// rawLevel is the level of the tick that starts at a frame of raw, silence outside it.
func rawLevel(raw []byte, frame int) Level {
	if frame < 0 || 4*(frame+tickFrames) > len(raw) {
		return Level{}
	}
	var sum Level
	for f := frame; f < frame+tickFrames; f++ {
		left, right := sampleAt(raw, 2*f)/recordedVolume, sampleAt(raw, 2*f+1)/recordedVolume
		sum.Left += left * left
		sum.Right += right * right
	}
	return Level{Left: math.Sqrt(sum.Left / tickFrames), Right: math.Sqrt(sum.Right / tickFrames)}
}

// WriteLevels writes a line for each tick: its level on each side, "NaN" for none.
func WriteLevels(w io.Writer, levels []Level) error {
	for _, l := range levels {
		if _, err := fmt.Fprintf(w, "%.3f %.3f\n", l.Left, l.Right); err != nil {
			return err
		}
	}
	return nil
}

// ReadLevels reads what WriteLevels wrote.
func ReadLevels(r io.Reader) ([]Level, error) {
	var levels []Level
	for {
		var l Level
		_, err := fmt.Fscan(r, &l.Left, &l.Right)
		if errors.Is(err, io.EOF) {
			return levels, nil
		}
		if err != nil {
			return nil, fmt.Errorf("tick %d: %w", len(levels)+1, err)
		}
		levels = append(levels, l)
	}
}
