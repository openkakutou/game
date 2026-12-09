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
	p99 := sorted[int(math.Ceil(0.99*float64(n)))-1]
	return fmt.Sprintf("frames %d, mean %.2f ms, p99 %.2f ms, max %.2f ms, over 16.6 ms %d",
		n, ms(total/time.Duration(n)), ms(p99), ms(sorted[n-1]), over)
}

func ms(d time.Duration) float64 {
	return float64(d) / float64(time.Millisecond)
}
