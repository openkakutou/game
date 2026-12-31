package game

import (
	"encoding/json"
	"fmt"
	"math"
	"slices"
	"time"
)

// budget60 is the frame time of 60 fps.
const budget60 = 16600 * time.Microsecond

// FrameTimes collects the time of each frame of a run, for the -bench flag.
type FrameTimes struct {
	frames []time.Duration
}

// Add records one frame.
func (f *FrameTimes) Add(d time.Duration) {
	f.frames = append(f.frames, d)
}

// MaxOverShare is the share of frames after the first round that may take longer than a 60 fps frame.
const MaxOverShare = 0.02

// Stats are the figures of the frames of a run, in milliseconds.
type Stats struct {
	Frames                                  int
	FPS, MeanMS, P50MS, P95MS, P99MS, MaxMS float64
	// Over is the frames longer than 16.6 ms, OverShare their share of all.
	Over      int
	OverShare float64
}

// Stats is the figures of the frames added.
func (f *FrameTimes) Stats() Stats {
	n := len(f.frames)
	if n == 0 {
		return Stats{}
	}
	sorted := slices.Clone(f.frames)
	slices.Sort(sorted)
	var total time.Duration
	over := 0
	for _, d := range sorted {
		total += d
		if d > budget60 {
			over++
		}
	}
	mean := ms(total / time.Duration(n))
	return Stats{
		Frames: n, FPS: 1000 / mean, MeanMS: mean,
		P50MS: ms(percentile(sorted, 0.50)), P95MS: ms(percentile(sorted, 0.95)), P99MS: ms(percentile(sorted, 0.99)),
		MaxMS: ms(sorted[n-1]), Over: over, OverShare: float64(over) / float64(n),
	}
}

// percentile is the sorted frame at or above p of the frames.
func percentile(sorted []time.Duration, p float64) time.Duration {
	return sorted[int(math.Ceil(p*float64(len(sorted))))-1]
}

// Verdict is empty when the frames are fast enough, else says what is wrong with those of label.
func (s Stats) Verdict(label string) string {
	if s.Frames == 0 {
		return label + ": no frame after the first round"
	}
	if s.OverShare <= MaxOverShare {
		return ""
	}
	return fmt.Sprintf("%s: %d of %d frames after the first round took more than 16.6 ms (%.1f %%), over the %.0f %% allowed",
		label, s.Over, s.Frames, 100*s.OverShare, 100*MaxOverShare)
}

// period60 is the time between two displays of a 60 Hz screen, in milliseconds.
const period60 = 1000.0 / 60

// Missed is how many of the display periods of a 60 Hz screen went by with no animation frame of the page.
type Missed struct {
	Missed, Periods int
	// Share is Missed of Periods.
	Share float64
}

// MissedFrames counts, from the time between each animation frame of a page and the one before it (the page
// runs on the browser's own clock), the periods of 60 Hz in which the page gave the screen nothing new: a frame
// that comes a period after the last misses none, one that comes three periods after misses two. A gap is
// rounded to the nearest period, so that the jitter of a frame on time is not a miss.
func MissedFrames(gapsMS []float64) Missed {
	var m Missed
	for _, gap := range gapsMS {
		periods := max(1, int(math.Round(gap/period60)))
		m.Periods += periods
		m.Missed += periods - 1
	}
	if m.Periods > 0 {
		m.Share = float64(m.Missed) / float64(m.Periods)
	}
	return m
}

// Verdict is empty when few enough periods were missed (at most MaxOverShare of them), else says what is wrong
// with the page of label.
func (m Missed) Verdict(label string) string {
	if m.Periods == 0 {
		return label + ": no animation frame after the first round"
	}
	if m.Share <= MaxOverShare {
		return ""
	}
	return fmt.Sprintf("%s: %d of %d display periods of 60 Hz had no animation frame (%.1f %%), over the %.0f %% allowed",
		label, m.Missed, m.Periods, 100*m.Share, 100*MaxOverShare)
}

// Millis are the frames added, in milliseconds.
func (f *FrameTimes) Millis() []float64 {
	out := make([]float64, len(f.frames))
	for i, d := range f.frames {
		out[i] = ms(d)
	}
	return out
}

// Summary is the count, mean, 99th percentile and maximum of the frames, and
// how many took longer than a 60 fps frame.
func (f *FrameTimes) Summary() string {
	s := f.Stats()
	if s.Frames == 0 {
		return "frames 0"
	}
	return fmt.Sprintf("frames %d, mean %.2f ms, p99 %.2f ms, max %.2f ms, over 16.6 ms %d",
		s.Frames, s.MeanMS, s.P99MS, s.MaxMS, s.Over)
}

// Times is the file the frame times of a run are written to, which cmd/framecheck-report reads: the native
// program's -benchout writes it, and the browser check writes the same fields.
type Times struct {
	// Renderer is the graphics renderer the frames were drawn with.
	Renderer string `json:"renderer"`
	// Browser is the browser of a web run, empty for the native program.
	Browser  string    `json:"browser,omitempty"`
	FramesMS []float64 `json:"frames_ms"`
	// WaitMS is, for each frame of a web run, the time spent waiting for the graphics card after the page's own
	// work, which FramesMS includes: shown, not judged.
	WaitMS []float64 `json:"wait_ms,omitempty"`
	// AnimationGapsMS is, for each frame of a web run left to the browser's own clock, the time since the
	// previous animation frame: what MissedFrames counts, and what a web run is judged on.
	AnimationGapsMS []float64 `json:"animation_gaps_ms,omitempty"`
}

// EncodeTimes is the file's content for times.
func EncodeTimes(times Times) ([]byte, error) {
	return json.Marshal(times)
}

// ParseTimes reads the content of a times file, an error when it names no renderer.
func ParseTimes(data []byte) (Times, error) {
	var times Times
	if err := json.Unmarshal(data, &times); err != nil {
		return Times{}, err
	}
	if times.Renderer == "" {
		return Times{}, fmt.Errorf("no renderer named: the times of a run say nothing without it")
	}
	return times, nil
}

func ms(d time.Duration) float64 {
	return float64(d) / float64(time.Millisecond)
}
