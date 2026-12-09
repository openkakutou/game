package game

import (
	"testing"
	"time"
)

func TestFrameTimes_SummaryOfKnownFrames(t *testing.T) {
	var f FrameTimes
	for _, ms := range []int{10, 20, 30, 40} {
		f.Add(time.Duration(ms) * time.Millisecond)
	}
	f.Add(10 * time.Millisecond)
	got := f.Summary()
	want := "frames 5, mean 22.00 ms, p99 40.00 ms, max 40.00 ms, over 16.6 ms 3"
	if got != want {
		t.Errorf("Summary = %q, want %q", got, want)
	}
}

func TestFrameTimes_P99IsTheFrameAtOrAboveNinetyNinePercent(t *testing.T) {
	var f FrameTimes
	for range 99 {
		f.Add(5 * time.Millisecond)
	}
	f.Add(50 * time.Millisecond)
	// 100 frames: the 99th sorted one is still 5 ms, the 100th is the max.
	want := "frames 100, mean 5.45 ms, p99 5.00 ms, max 50.00 ms, over 16.6 ms 1"
	if got := f.Summary(); got != want {
		t.Errorf("Summary = %q, want %q", got, want)
	}
}

func TestFrameTimes_NoFrame(t *testing.T) {
	var f FrameTimes
	if got, want := f.Summary(), "frames 0"; got != want {
		t.Errorf("Summary = %q, want %q", got, want)
	}
}
