package game

import (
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
	n := len(f.frames)
	if n == 0 {
		return "frames 0"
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
	p99 := percentile(sorted, 0.99)
	return fmt.Sprintf("frames %d, mean %.2f ms, p99 %.2f ms, max %.2f ms, over 16.6 ms %d",
		n, ms(total/time.Duration(n)), ms(p99), ms(sorted[n-1]), over)
}

func ms(d time.Duration) float64 {
	return float64(d) / float64(time.Millisecond)
}
