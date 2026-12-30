package audio

import (
	"bytes"
	"encoding/binary"
	"math"
	"slices"
	"sync"
	"sync/atomic"
	"unsafe"

	"github.com/openkakutou/character"
	"github.com/openkakutou/game/native/internal/game"
	"github.com/openkakutou/game/native/internal/musicloop"
	"github.com/veandco/go-sdl2/mix"
)

// voice is what a channel of the fighters or of the music plays. The mixer's own channels can neither loop between two
// samples, nor change a sound's speed, nor raise a side over the sound's volume: mixVoices adds the voices to what the
// mixer puts out.
type voice struct {
	id     int64 // the Cue.ID that plays, 0 for none
	looper atomic.Pointer[musicloop.Looper]
	// left and right are the sound's own, volume the settings'.
	left, right, volume level
}

// level is how loud something is, 1 as it is in its file. The audio thread reads it.
type level struct{ bits atomic.Uint32 }

func (l *level) set(v float32) { l.bits.Store(math.Float32bits(v)) }
func (l *level) get() float32  { return math.Float32frombits(l.bits.Load()) }

var (
	// heard is the player whose voices are mixed, nil for none.
	heard atomic.Pointer[Player]
	// hookVoices gives mixVoices to the mixer, which keeps it when it closes and opens again. It is not an effect of
	// each channel (mix.RegisterEffect): go-sdl2 v0.4.40 passes the number of an effect as a pointer, and Go stops the
	// program when it meets one while it moves a stack ("invalid pointer found on stack").
	hookVoices = sync.OnceFunc(func() { mix.SetPostMix(mixVoices) })
)

// mixVoices adds the voices of the player that is heard to stream, the 16-bit stereo frames the mixer puts out. It runs
// on the audio thread.
func mixVoices(stream []byte) {
	if p := heard.Load(); p != nil {
		p.mixInto(stream)
	}
}

func (p *Player) mixInto(stream []byte) {
	if p.held.Load() {
		return
	}
	p.sum = p.sum[:0]
	for at := 0; at+2 <= len(stream); at += 2 {
		p.sum = append(p.sum, float32(int16(binary.NativeEndian.Uint16(stream[at:]))))
	}
	p.frames = slices.Grow(p.frames[:0], len(stream))[:len(stream)]
	for i := range p.voices {
		p.voices[i].addTo(p.sum, p.frames)
	}
	p.musicVoice.addTo(p.sum, p.frames)
	for i, v := range p.sum {
		held := min(max(v, math.MinInt16), math.MaxInt16)
		binary.NativeEndian.PutUint16(stream[2*i:], uint16(int16(held)))
	}
}

// addTo adds the voice's next frames to sum; frames is room for them.
func (v *voice) addTo(sum []float32, frames []byte) {
	l := v.looper.Load()
	if l == nil || l.Done() {
		return
	}
	l.Fill(frames)
	volume := v.volume.get()
	gains := [2]float32{volume * v.left.get(), volume * v.right.get()}
	for i := range sum {
		sum[i] += float32(int16(binary.NativeEndian.Uint16(frames[2*i:]))) * gains[i%2]
	}
}

func (v *voice) play(id int64, looper *musicloop.Looper, left, right float32) {
	v.id = id
	v.setGains(left, right)
	v.looper.Store(looper)
}

func (v *voice) stop() {
	v.id = 0
	v.looper.Store(nil)
}

func (v *voice) playing() bool {
	l := v.looper.Load()
	return l != nil && !l.Done()
}

func (v *voice) setGains(left, right float32) {
	v.left.set(left)
	v.right.set(right)
}

// stepVoices gives the sounds that play the loudness, the speed and the priority they have now.
func (p *Player) stepVoices(m *game.Match) {
	for _, gain := range m.VoiceGains() {
		for i := range p.voices {
			if p.voices[i].id == gain.ID {
				p.voices[i].setGains(gain.Left, gain.Right)
				p.voices[i].setSpeed(gain.FreqMul)
				p.slots[i].Priority = gain.Priority
			}
		}
	}
}

func (v *voice) setSpeed(freqMul float64) {
	if l := v.looper.Load(); l != nil {
		l.SetSpeed(freqMul)
	}
}

// endVoices silences the fighter channels: the next match counts its sounds from 1 again.
func (p *Player) endVoices() {
	for i := range p.voices {
		p.voices[i].stop()
	}
}

// sample is a sound of a character, of the common file, of the lifebar or of a storyboard, as the mixer decoded it:
// 16-bit stereo frames at its own rate. rate is the file's, which loop points and start positions count in.
type sample struct {
	pcm  []byte
	rate int
}

func sampleOf(snd character.Sound) (*sample, error) {
	chunk, err := chunkOf(snd)
	if err != nil {
		return nil, err
	}
	defer chunk.Free()
	return &sample{pcm: chunkPCM(chunk), rate: snd.SampleRate}, nil
}

// mixChunk mirrors the C struct Mix_Chunk, whose fields go-sdl2 does not
// expose.
type mixChunk struct {
	allocated int32
	buf       *uint8
	length    uint32
	volume    uint8
}

// chunkPCM is a copy of the frames the mixer decoded a chunk to, so the chunk can be freed while they play.
func chunkPCM(c *mix.Chunk) []byte {
	m := (*mixChunk)(unsafe.Pointer(c))
	return bytes.Clone(unsafe.Slice(m.buf, m.length))
}
