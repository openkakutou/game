package game

import (
	"slices"
	"strings"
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

func timesOf(ms ...int) *FrameTimes {
	var f FrameTimes
	for _, m := range ms {
		f.Add(time.Duration(m) * time.Millisecond)
	}
	return &f
}

func TestFrameTimes_StatsOfKnownFrames(t *testing.T) {
	got := timesOf(10, 20, 30, 40, 10).Stats()
	want := Stats{Frames: 5, FPS: 1000.0 / 22, MeanMS: 22, P50MS: 20, P95MS: 40, P99MS: 40, MaxMS: 40, Over: 3, OverShare: 0.6}
	if got != want {
		t.Errorf("Stats = %+v, want %+v", got, want)
	}
}

func TestStats_VerdictAcceptsTwoPercentOfSlowFramesAndNotOneMore(t *testing.T) {
	ms := make([]int, 100)
	for i := range ms {
		ms[i] = 5
	}
	ms[0], ms[1] = 30, 30
	if got := timesOf(ms...).Stats().Verdict("brakk on the web"); got != "" {
		t.Errorf("2 frames over in 100: verdict %q, want none", got)
	}
	ms[2] = 30
	got := timesOf(ms...).Stats().Verdict("brakk on the web")
	want := "brakk on the web: 3 of 100 frames after the first round took more than 16.6 ms (3.0 %), over the 2 % allowed"
	if got != want {
		t.Errorf("3 frames over in 100: verdict %q, want %q", got, want)
	}
}

func TestStats_VerdictOfNoFrameIsAFailure(t *testing.T) {
	if got := timesOf().Stats().Verdict("kage"); got != "kage: no frame after the first round" {
		t.Errorf("verdict %q", got)
	}
}

func TestTimes_AreParsedAsTheyWereEncoded(t *testing.T) {
	want := Times{Renderer: "AMD Radeon Vega", Browser: "Chromium 130", FramesMS: []float64{5.5, 16.25}}
	data, err := EncodeTimes(want)
	if err != nil {
		t.Fatal(err)
	}
	got, err := ParseTimes(data)
	if err != nil {
		t.Fatal(err)
	}
	if got.Renderer != want.Renderer || got.Browser != want.Browser || !slices.Equal(got.FramesMS, want.FramesMS) {
		t.Errorf("parsed %+v, want %+v", got, want)
	}
}

func TestParseTimes_RefusesAFileWithoutRenderer(t *testing.T) {
	_, err := ParseTimes([]byte(`{"frames_ms":[5,5]}`))
	if err == nil || !strings.Contains(err.Error(), "renderer") {
		t.Errorf("error %v, want the missing renderer named", err)
	}
}
