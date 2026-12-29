package differential

import (
	"bytes"
	"encoding/binary"
	"io"
	"math"
	"strings"
	"testing"
	"time"
)

func TestReadTickTimes_NotesWhenEachTickWasPrinted(t *testing.T) {
	stdout := "hello\nOKGAME_TURN:1\nOKGAME_DRAWN:1\nOKGAME_TURN:2\n"
	clock := time.Unix(0, 0)
	now := func() time.Time {
		clock = clock.Add(time.Second)
		return clock
	}
	var copied strings.Builder
	times, err := ReadTickTimes(strings.NewReader(stdout), &copied, now)
	if err != nil {
		t.Fatal(err)
	}
	if len(times) != 2 || times[0].Tick != 1 || times[1].Tick != 2 || times[1].At.Sub(times[0].At) != time.Second {
		t.Errorf("times %v", times)
	}
	if copied.String() != stdout {
		t.Errorf("copied %q", copied.String())
	}
	if _, err := ReadTickTimes(strings.NewReader("OKGAME_TURN:x\n"), io.Discard, now); err == nil {
		t.Error("a tick that is no number is taken")
	}
}

// A sound of ticks 21 to 30, heard half a second later, twice as loud on the left; tick 100 is late.
func TestRecordedLevels_FindsTheSoundWhateverTheDelay(t *testing.T) {
	const ticks, delay = 200, soundRate / 2
	ours := make([]Level, ticks)
	raw := make([]byte, 0, 4*(delay+(ticks+20)*tickFrames))
	for frame := range delay + (ticks+20)*tickFrames {
		tick := (frame-delay)/tickFrames + 1
		left, right := 0, 0
		if tick > 20 && tick <= 30 {
			left, right = 8000, 4000
		}
		raw = binary.LittleEndian.AppendUint16(raw, uint16(left))
		raw = binary.LittleEndian.AppendUint16(raw, uint16(right))
	}
	want := Level{Left: 8000.0 / math.MaxInt16 / 0.4, Right: 4000.0 / math.MaxInt16 / 0.4}
	for tick := 21; tick <= 30; tick++ {
		ours[tick-1] = want
	}
	var times []TickTime
	at := time.Unix(0, 0)
	for tick := 1; tick <= ticks; tick++ {
		times = append(times, TickTime{tick, at})
		at = at.Add(time.Second / 60)
		if tick == 99 {
			at = at.Add(100 * time.Millisecond)
		}
	}
	got, err := RecordedLevels(raw, times, ours)
	if err != nil {
		t.Fatal(err)
	}
	if l := got[24]; math.Abs(l.Left-want.Left) > 0.001 || math.Abs(l.Right-want.Right) > 0.001 {
		t.Errorf("tick 25: %+v, want %+v", l, want)
	}
	if got[10].Left != 0 || got[40].Left != 0 {
		t.Errorf("ticks 11 and 41: %+v and %+v, want silence", got[10], got[40])
	}
	if !math.IsNaN(got[99].Left) || !math.IsNaN(got[158].Left) || math.IsNaN(got[159].Left) {
		t.Errorf("ticks 100, 159 and 160: %+v, %+v and %+v, want none for the second after the late tick", got[99], got[158], got[159])
	}
}

func TestLevels_AreReadAsTheyAreWritten(t *testing.T) {
	var file bytes.Buffer
	if err := WriteLevels(&file, []Level{{0.25, 0.5}, {math.NaN(), math.NaN()}}); err != nil {
		t.Fatal(err)
	}
	got, err := ReadLevels(&file)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0] != (Level{0.25, 0.5}) || !math.IsNaN(got[1].Right) {
		t.Errorf("levels %v", got)
	}
}
