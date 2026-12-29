package audio

import (
	"encoding/binary"
	"slices"
	"testing"
	"time"

	"github.com/openkakutou/game/native/internal/game"
	"github.com/openkakutou/game/native/internal/musicloop"
)

// steady is a voice of frames that all hold sample, on both sides.
func steady(v *voice, sample int16, left, right float32) {
	pcm := make([]byte, 0, 4*64)
	for range 2 * 64 {
		pcm = binary.NativeEndian.AppendUint16(pcm, uint16(sample))
	}
	v.play(1, musicloop.New(pcm, sampleRate, musicloop.Options{}), left, right)
}

func TestMixVoices_AddsTheVoicesEachSideAtItsLoudnessAndHoldsTheSum(t *testing.T) {
	p := &Player{}
	p.voices[0].volume.set(0.5)
	p.voices[1].volume.set(1)
	p.musicVoice.volume.set(1)
	steady(&p.voices[0], 1000, 1, 2)
	steady(&p.voices[1], 100, 1, 0)
	steady(&p.musicVoice, 10, 1, 1)
	stream := make([]byte, 0, 8)
	for _, sample := range []int16{1, 2, 32767, 32767} {
		stream = binary.NativeEndian.AppendUint16(stream, uint16(sample))
	}
	mixed := func() []int16 {
		var got []int16
		for at := 0; at < len(stream); at += 2 {
			got = append(got, int16(binary.NativeEndian.Uint16(stream[at:])))
		}
		return got
	}
	p.held.Store(true)
	p.mixInto(stream)
	if want := []int16{1, 2, 32767, 32767}; !slices.Equal(mixed(), want) {
		t.Errorf("held: %v, want %v", mixed(), want)
	}
	p.held.Store(false)
	p.mixInto(stream)
	if want := []int16{611, 1012, 32767, 32767}; !slices.Equal(mixed(), want) {
		t.Errorf("mixed %v, want %v", mixed(), want)
	}
}

func TestMixInto_AHeldVoiceGoesOnFromWhereItWas(t *testing.T) {
	p := &Player{}
	p.voices[0].volume.set(1)
	wav := ramp(8)
	p.voices[0].play(1, musicloop.New(wav[len(wav)-4*8:], sampleRate, musicloop.Options{}), 1, 1)
	first := heardFrames(p, 3)
	p.held.Store(true)
	silent := heardFrames(p, 3)
	p.held.Store(false)
	got := slices.Concat(first, silent, heardFrames(p, 3))
	if want := []int16{1, 2, 3, 0, 0, 0, 4, 5, 6}; !slices.Equal(got, want) {
		t.Errorf("heard %v, want %v", got, want)
	}
}

func TestNew_OpenedAgainAfterACloseTheMixerPlaysTheVoices(t *testing.T) {
	first, _ := newPlayer(t)
	first.Close()
	p, _ := newPlayer(t)
	steady(&p.voices[0], 1000, 1, 1)
	for range 200 {
		if !p.voices[0].playing() {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Error("the mixer did not play a sound of 64 frames in 2 s")
}

func voiceCue(id int64) game.Cue {
	return game.Cue{ID: id, Group: 5, Channel: 1, FreqMul: 1, Plays: 1, Left: 1, Right: 1}
}

func TestPlayCue_AStopEndsTheSoundOfItsIDAlone(t *testing.T) {
	p, _ := newPlayer(t)
	f := matchFlow(t)
	withSample(f, 0)
	first, second := voiceCue(1), voiceCue(2)
	second.Channel = 2
	p.playCue(f, first)
	p.playCue(f, second)
	p.stopCue(game.Cue{ID: 1, Stop: true})
	if n := playing(p); n != 1 || p.voices[1].id != 2 {
		t.Errorf("%d play and the second channel has %d, want the second alone", n, p.voices[1].id)
	}
}

// A helper's channel 1 is not its player's (getOwnChannels, v1.0.0, char.go:6386-6396).
func TestPlayCue_AHelperDoesNotCutItsPlayer(t *testing.T) {
	p, _ := newPlayer(t)
	f := matchFlow(t)
	withSample(f, 0)
	helper := voiceCue(2)
	helper.Owner = 8
	p.playCue(f, voiceCue(1))
	p.playCue(f, helper)
	if n := playing(p); n != 2 {
		t.Errorf("%d play, want 2", n)
	}
}

func TestPlayCue_ALoopPlaysUntilStopped(t *testing.T) {
	p, warns := newPlayer(t)
	f := matchFlow(t)
	withSample(f, 0)
	loop := voiceCue(1)
	loop.Plays, loop.FreqMul = -1, 2
	apart(p)
	p.playCue(f, loop)
	looper := p.voices[0].looper.Load()
	if looper == nil {
		t.Fatal("no looper")
	}
	looper.Fill(make([]byte, 4*sampleRate*3))
	p.stepVoices(f.Match)
	if !p.voices[0].playing() {
		t.Error("it ended by itself")
	}
	p.stopCue(game.Cue{Channel: 1, Stop: true})
	if p.voices[0].playing() {
		t.Error("its StopSnd did not end it")
	}
	if len(*warns) != 0 {
		t.Errorf("warnings %v", *warns)
	}
}

func TestPlayCue_ASoundThatPlayedOutLeavesItsChannel(t *testing.T) {
	p, _ := newPlayer(t)
	f := matchFlow(t)
	withSample(f, 0)
	twice := voiceCue(1)
	twice.Plays = 2
	apart(p)
	p.playCue(f, twice)
	p.voices[0].looper.Load().Fill(make([]byte, 4*sampleRate*3))
	if p.voices[0].playing() {
		t.Error("the channel is still taken")
	}
}
