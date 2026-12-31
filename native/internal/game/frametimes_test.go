package game

import (
	"math"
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

// gapsOf is n animation frames a period apart, with the gaps of the late ones put in place.
func gapsOf(n int, late map[int]float64) []float64 {
	gaps := make([]float64, n)
	for i := range gaps {
		gaps[i] = 1000.0 / 60
		if gap, ok := late[i]; ok {
			gaps[i] = gap
		}
	}
	return gaps
}

func TestMissedFrames_AreThePeriodsWithNoAnimationFrame(t *testing.T) {
	// A frame 33.3 ms after the last leaves one period empty, one 50 ms after leaves two.
	got := MissedFrames([]float64{1000.0 / 60, 2000.0 / 60, 3000.0 / 60, 1000.0 / 60})
	want := Missed{Missed: 3, Periods: 7, Share: 3.0 / 7}
	if got.Missed != want.Missed || got.Periods != want.Periods || math.Abs(got.Share-want.Share) > 1e-9 {
		t.Errorf("MissedFrames = %+v, want %+v", got, want)
	}
}

func TestMissedFrames_ToleratesTheJitterOfAFrameOnTime(t *testing.T) {
	got := MissedFrames([]float64{15.9, 17.4, 16.1, 16.9})
	if got.Missed != 0 || got.Periods != 4 {
		t.Errorf("MissedFrames = %+v, want none missed in 4 periods", got)
	}
}

func TestMissed_VerdictAcceptsTwoPercentAndNotOneMore(t *testing.T) {
	// 100 periods: 98 frames on time and one 50 ms after the last (2 missed) is 2 %.
	ok := MissedFrames(gapsOf(98, map[int]float64{0: 50}))
	if ok.Periods != 100 || ok.Missed != 2 {
		t.Fatalf("setup: %+v", ok)
	}
	if got := ok.Verdict("brakk-brakk web"); got != "" {
		t.Errorf("2 of 100: verdict %q, want none", got)
	}
	over := MissedFrames(gapsOf(97, map[int]float64{0: 66.7}))
	want := "brakk-brakk web: 3 of 100 display periods of 60 Hz had no animation frame (3.0 %), over the 2 % allowed"
	if got := over.Verdict("brakk-brakk web"); got != want {
		t.Errorf("3 of 100: verdict %q, want %q", got, want)
	}
}

func TestMissed_VerdictOfNoFrameIsAFailure(t *testing.T) {
	if got := MissedFrames(nil).Verdict("kage web"); got != "kage web: no animation frame after the first round" {
		t.Errorf("verdict %q", got)
	}
}

func TestTimes_KeepTheWaitAndTheAnimationFrames(t *testing.T) {
	want := Times{Renderer: "r", Browser: "Chromium 130", FramesMS: []float64{5}, WaitMS: []float64{2.5}, AnimationGapsMS: []float64{16.7, 33.3}}
	data, err := EncodeTimes(want)
	if err != nil {
		t.Fatal(err)
	}
	got, err := ParseTimes(data)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(got.WaitMS, want.WaitMS) || !slices.Equal(got.AnimationGapsMS, want.AnimationGapsMS) {
		t.Errorf("parsed %+v, want %+v", got, want)
	}
}
