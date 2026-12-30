// Package musicloop plays a decoded sound the way Ikemen GO's sounds and background
// music do: from a start position, looping between two points a number of
// times, at a speed. SDL_mixer's own music player has none of these, so the
// native build decodes the track and feeds the mixer through this looper. The
// package depends on nothing of SDL, so it is tested without a sound device.
package musicloop

import (
	"math"
	"sync/atomic"
)

// frameBytes is the size of a frame of 16-bit stereo samples.
const frameBytes = 4

// Options are a track's options as the storyboard names them: the loop flag,
// the loop count (-1 for ever), the loop points and the start position in
// samples of SourceRate, and the speed. A SourceRate of 0 uses no loop point
// and no start position.
type Options struct {
	Loop                              bool
	LoopCount                         int
	LoopStart, LoopEnd, StartPosition int
	SourceRate                        int
	FreqMul                           float32
}

// Looper streams the frames of a track. Fill is for the audio thread; Done and SetSpeed may be
// called from another.
type Looper struct {
	pcm    []byte
	frames int
	// pos is the position in frames, fractional at a speed other than 1.
	pos float64
	// step is the bits of the speed, a float64.
	step atomic.Uint64
	// start and end are the loop points in frames; repeats the loops left
	// (-1 for ever); tail is whether the track plays on to its end.
	start, end int
	repeats    int
	tail       bool
	done       atomic.Bool
}

// New is a looper over pcm, 16-bit stereo frames at deviceRate. The loop
// points are resolved as Ikemen GO's newStreamLooper does (sound.go:236-247
// @ 54d4148a): a start outside the track is 0, an end at or before the start
// or past the track is the track's end. A track that does not loop, or loops
// once, plays from its start position to its end, ignoring the end point
// (StreamLooper.Stream's fast path, sound.go:253-255; the loop count of
// Bgm.Open, sound.go:410-420).
func New(pcm []byte, deviceRate int, o Options) *Looper {
	frames := len(pcm) / frameBytes
	l := &Looper{pcm: pcm, frames: frames, start: 0, end: frames}
	l.SetSpeed(1)
	if o.FreqMul > 0 {
		l.SetSpeed(float64(o.FreqMul))
	}
	if o.Loop {
		l.repeats = -1
		if o.LoopCount >= 0 {
			l.repeats = max(0, o.LoopCount-1)
		}
	}
	l.tail = l.repeats == 0
	l.done.Store(frames == 0)
	if o.SourceRate <= 0 {
		return l
	}
	toFrames := func(samples int) int { return int(int64(samples) * int64(deviceRate) / int64(o.SourceRate)) }
	if start := toFrames(o.LoopStart); start >= 0 && start < frames {
		l.start = start
	}
	if end := toFrames(o.LoopEnd); end > l.start && end < frames {
		l.end = end
	}
	// A start outside the track is refused, and it plays from 0 (Seek of beep's decoders).
	if from := toFrames(o.StartPosition); from > 0 && from <= frames {
		l.pos = float64(from)
	}
	return l
}

// SetSpeed changes the speed of what is left to play, 1 as in its file.
func (l *Looper) SetSpeed(speed float64) { l.step.Store(math.Float64bits(speed)) }

// Done is whether the track has played out.
func (l *Looper) Done() bool { return l.done.Load() }

// Fill writes the next frames of the track to out, silence once it has played
// out. It follows StreamLooper.Stream (sound.go:249-290): at the loop's end a
// repeat is consumed and the track goes back to the loop's start; the track
// then plays on to its end once the last repeat began (Ikemen GO decides this
// at the next call of Stream, a few milliseconds later).
func (l *Looper) Fill(out []byte) {
	step := math.Float64frombits(l.step.Load())
	for at := 0; at+frameBytes <= len(out); at += frameBytes {
		if !l.seek() {
			clear(out[at:])
			return
		}
		src := int(l.pos) * frameBytes
		copy(out[at:at+frameBytes], l.pcm[src:src+frameBytes])
		l.pos += step
	}
}

// seek moves the position back to the loop's start if it reached the loop's
// end, and says whether a frame is left to play.
func (l *Looper) seek() bool {
	if l.done.Load() {
		return false
	}
	limit := l.end
	if l.tail {
		limit = l.frames
	}
	for int(l.pos) >= limit {
		if l.tail {
			l.done.Store(true)
			return false
		}
		if l.repeats > 0 {
			l.repeats--
			l.tail = l.repeats == 0
			if l.tail {
				limit = l.frames
			}
		}
		l.pos = float64(l.start)
	}
	return true
}
