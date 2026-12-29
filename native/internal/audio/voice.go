package audio

import (
	"bytes"
	"encoding/binary"
	"math"
	"sync/atomic"
	"unsafe"

	"github.com/openkakutou/character"
	"github.com/openkakutou/game/native/internal/game"
	"github.com/openkakutou/game/native/internal/musicloop"
	"github.com/veandco/go-sdl2/mix"
)

// voice is what a channel of the fighters or of the music plays. The mixer plays silence on that channel for as long as
// it is open, and an effect puts the voice's frames in its place: the mixer itself can neither loop between two
// samples, nor change a sound's speed, nor raise a side over the sound's volume.
type voice struct {
	id     int64 // the Cue.ID that plays, 0 for none
	looper atomic.Pointer[musicloop.Looper]
	// left and right are float32 bits: the audio thread reads them.
	left, right atomic.Uint32
}

// openVoices gives every voice its channel. The effects are registered once, before any sound plays: go-sdl2 keeps them
// in a list that the audio thread reads without a lock.
func (p *Player) openVoices() error {
	silence, err := chunkOf(character.Sound{SampleRate: sampleRate, Channels: 2, PCM: make([]int16, sampleRate*2)})
	if err != nil {
		return err
	}
	p.silence = silence
	for channel, v := range p.allVoices() {
		if err := mix.RegisterEffect(channel, v.fill, func(int) {}); err != nil {
			return err
		}
	}
	for channel := range p.allVoices() {
		if _, err := silence.Play(channel, -1); err != nil {
			return err
		}
	}
	return nil
}

// allVoices are the fighters' voices and the music's, by channel.
func (p *Player) allVoices() map[int]*voice {
	voices := map[int]*voice{musicChannel: &p.musicVoice}
	for i := range p.voices {
		voices[i] = &p.voices[i]
	}
	return voices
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
	v.left.Store(math.Float32bits(left))
	v.right.Store(math.Float32bits(right))
}

// fill is the mixer's effect on the channel.
func (v *voice) fill(_ int, stream []byte) {
	l := v.looper.Load()
	if l == nil {
		clear(stream)
		return
	}
	l.Fill(stream)
	weigh(stream, math.Float32frombits(v.left.Load()), math.Float32frombits(v.right.Load()))
}

// weigh multiplies the two sides of 16-bit stereo frames, held to what a sample can be.
func weigh(stream []byte, left, right float32) {
	if left == 1 && right == 1 {
		return
	}
	gains := [2]float32{left, right}
	for at := 0; at+2 <= len(stream); at += 2 {
		weighed := float32(int16(binary.NativeEndian.Uint16(stream[at:]))) * gains[at/2%2]
		held := min(max(weighed, math.MinInt16), math.MaxInt16)
		binary.NativeEndian.PutUint16(stream[at:], uint16(int16(held)))
	}
}

// stepVoices gives the sounds that play the loudness they have now.
func (p *Player) stepVoices(m *game.Match) {
	for _, gain := range m.VoiceGains() {
		for i := range p.voices {
			if p.voices[i].id == gain.ID {
				p.voices[i].setGains(gain.Left, gain.Right)
			}
		}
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
