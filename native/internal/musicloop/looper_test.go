package musicloop

import (
	"encoding/binary"
	"slices"
	"testing"
)

// The expected sequences are worked out by hand from StreamLooper.Stream and
// newStreamLooper (src/sound.go:236-290 @ 54d4148a), not by running the looper.

// track is n frames whose left sample is 100*(index+1) and right sample its
// opposite, so a frame's index can be read back.
func track(n int) []byte {
	pcm := make([]byte, n*frameBytes)
	for i := range n {
		binary.NativeEndian.PutUint16(pcm[i*4:], uint16(int16(100*(i+1))))
		binary.NativeEndian.PutUint16(pcm[i*4+2:], uint16(int16(-100*(i+1))))
	}
	return pcm
}

// play fills n frames and returns the index of each (-1 for silence).
func play(l *Looper, n int) []int {
	out := make([]byte, n*frameBytes)
	l.Fill(out)
	got := make([]int, n)
	for i := range n {
		left := int16(binary.NativeEndian.Uint16(out[i*4:]))
		got[i] = int(left)/100 - 1
		if left == 0 {
			got[i] = -1
		}
	}
	return got
}

func opts(o Options) Options {
	if o.FreqMul == 0 {
		o.FreqMul = 1
	}
	if o.LoopCount == 0 && o.Loop {
		o.LoopCount = -1
	}
	return o
}

func TestLooper_PlaysTheTrackOnceThenSilenceWhenItDoesNotLoop(t *testing.T) {
	l := New(track(5), 44100, Options{Loop: false, LoopCount: -1, FreqMul: 1})
	if got, want := play(l, 8), []int{0, 1, 2, 3, 4, -1, -1, -1}; !slices.Equal(got, want) {
		t.Errorf("frames %v, want %v", got, want)
	}
	if !l.Done() {
		t.Error("not done after the track played out")
	}
}

func TestLooper_LoopsBetweenTheLoopPointsForEver(t *testing.T) {
	l := New(track(10), 1000, opts(Options{Loop: true, LoopStart: 2, LoopEnd: 6, SourceRate: 1000}))
	want := []int{0, 1, 2, 3, 4, 5, 2, 3, 4, 5, 2, 3, 4, 5}
	if got := play(l, len(want)); !slices.Equal(got, want) {
		t.Errorf("frames %v, want %v", got, want)
	}
}

func TestLooper_ALoopCountOfNLoopsNTimesThenPlaysOnToTheEnd(t *testing.T) {
	// loopcount 3 is 2 repeats (sound.go:410-420). The first goes back at 6,
	// the second begins the last pass, which plays on to the track's end.
	l := New(track(10), 1000, Options{Loop: true, LoopCount: 3, LoopStart: 2, LoopEnd: 6, SourceRate: 1000, FreqMul: 1})
	want := []int{0, 1, 2, 3, 4, 5, 2, 3, 4, 5, 2, 3, 4, 5, 6, 7, 8, 9, -1, -1}
	if got := play(l, len(want)); !slices.Equal(got, want) {
		t.Errorf("frames %v, want %v", got, want)
	}
}

func TestLooper_ALoopCountOfOneOrZeroPlaysTheWholeTrackOnceIgnoringTheEndPoint(t *testing.T) {
	for _, count := range []int{0, 1} {
		l := New(track(10), 1000, Options{Loop: true, LoopCount: count, LoopStart: 2, LoopEnd: 6, SourceRate: 1000, FreqMul: 1})
		want := []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, -1}
		if got := play(l, len(want)); !slices.Equal(got, want) {
			t.Errorf("loopcount %d: frames %v, want %v", count, got, want)
		}
	}
}

func TestLooper_StartsAtTheStartPositionAndTheLoopStartIsStillTheLoopsStart(t *testing.T) {
	l := New(track(10), 1000, opts(Options{Loop: true, LoopStart: 2, LoopEnd: 6, StartPosition: 4, SourceRate: 1000}))
	want := []int{4, 5, 2, 3, 4, 5, 2}
	if got := play(l, len(want)); !slices.Equal(got, want) {
		t.Errorf("frames %v, want %v", got, want)
	}
}

func TestLooper_AStartPositionAtOrPastTheLoopEndConsumesARepeatAtOnce(t *testing.T) {
	// Position 7 is past the end 6: the first Stream finds no samples until
	// the end, takes a repeat and seeks the loop's start (sound.go:264-277).
	l := New(track(10), 1000, Options{Loop: true, LoopCount: 2, LoopStart: 2, LoopEnd: 6, StartPosition: 7, SourceRate: 1000, FreqMul: 1})
	want := []int{2, 3, 4, 5, 6, 7, 8, 9, -1}
	if got := play(l, len(want)); !slices.Equal(got, want) {
		t.Errorf("frames %v, want %v", got, want)
	}
}

func TestLooper_AnEndPointAtOrBeforeTheStartOrPastTheTrackIsTheTrackEnd(t *testing.T) {
	cases := map[string]Options{
		"end before start": {LoopStart: 4, LoopEnd: 3},
		"end equal start":  {LoopStart: 4, LoopEnd: 4},
		"end past track":   {LoopStart: 4, LoopEnd: 99},
		"no end":           {LoopStart: 4, LoopEnd: 0},
	}
	for name, o := range cases {
		o.Loop, o.SourceRate = true, 1000
		l := New(track(6), 1000, opts(o))
		want := []int{0, 1, 2, 3, 4, 5, 4, 5, 4}
		if got := play(l, len(want)); !slices.Equal(got, want) {
			t.Errorf("%s: frames %v, want %v", name, got, want)
		}
	}
}

func TestLooper_AStartPointOutsideTheTrackIsTheTrackStart(t *testing.T) {
	for _, start := range []int{-3, 6, 50} {
		l := New(track(6), 1000, opts(Options{Loop: true, LoopStart: start, SourceRate: 1000}))
		want := []int{0, 1, 2, 3, 4, 5, 0, 1}
		if got := play(l, len(want)); !slices.Equal(got, want) {
			t.Errorf("loopstart %d: frames %v, want %v", start, got, want)
		}
	}
}

func TestLooper_CountsPointsInSamplesOfTheFileRate(t *testing.T) {
	// 22050 Hz points on a 44100 Hz track: samples 1 and 3 are frames 2 and 6.
	l := New(track(10), 44100, opts(Options{Loop: true, LoopStart: 1, LoopEnd: 3, StartPosition: 1, SourceRate: 22050}))
	want := []int{2, 3, 4, 5, 2, 3}
	if got := play(l, len(want)); !slices.Equal(got, want) {
		t.Errorf("frames %v, want %v", got, want)
	}
}

func TestLooper_NoSourceRateUsesNoPointsAndNoStartPosition(t *testing.T) {
	l := New(track(4), 44100, opts(Options{Loop: true, LoopStart: 2, LoopEnd: 3, StartPosition: 2}))
	want := []int{0, 1, 2, 3, 0, 1}
	if got := play(l, len(want)); !slices.Equal(got, want) {
		t.Errorf("frames %v, want %v", got, want)
	}
}

func TestLooper_AFrequencyMultiplierOfTwoSkipsEveryOtherFrame(t *testing.T) {
	l := New(track(8), 1000, Options{FreqMul: 2})
	want := []int{0, 2, 4, 6, -1}
	if got := play(l, len(want)); !slices.Equal(got, want) {
		t.Errorf("frames %v, want %v", got, want)
	}
}

func TestLooper_SetSpeedChangesWhatIsLeftToPlay(t *testing.T) {
	l := New(track(6), 44100, Options{SourceRate: 44100, FreqMul: 1})
	first := play(l, 2)
	l.SetSpeed(2)
	if got := slices.Concat(first, play(l, 3)); !slices.Equal(got, []int{0, 1, 2, 4, -1}) {
		t.Errorf("played %v, want 0 1 2 4 then silence", got)
	}
}

func TestLooper_AnEmptyTrackIsDoneAtOnceWhateverItsLoop(t *testing.T) {
	l := New(nil, 44100, opts(Options{Loop: true}))
	if got := play(l, 3); !slices.Equal(got, []int{-1, -1, -1}) || !l.Done() {
		t.Errorf("frames %v, done %v; want silence and done", got, l.Done())
	}
}

func TestLooper_FillAllocatesNothing(t *testing.T) {
	l := New(track(100), 1000, opts(Options{Loop: true, LoopStart: 10, LoopEnd: 90, SourceRate: 1000, FreqMul: 1.5}))
	out := make([]byte, 2048*frameBytes)
	if n := testing.AllocsPerRun(50, func() { l.Fill(out) }); n != 0 {
		t.Errorf("allocations per fill = %v, want 0", n)
	}
}
