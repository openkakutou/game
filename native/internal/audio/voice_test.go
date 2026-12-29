package audio

import (
	"encoding/binary"
	"slices"
	"testing"

	"github.com/openkakutou/game/native/internal/game"
	"github.com/veandco/go-sdl2/mix"
)

func TestWeigh_MultipliesEachSideAndHoldsTheSamples(t *testing.T) {
	stream := make([]byte, 0, 8)
	for _, sample := range []int16{1000, 1000, -30000, 30000} {
		stream = binary.NativeEndian.AppendUint16(stream, uint16(sample))
	}
	weigh(stream, 0.5, 2)
	var got []int16
	for at := 0; at < len(stream); at += 2 {
		got = append(got, int16(binary.NativeEndian.Uint16(stream[at:])))
	}
	if want := []int16{500, 2000, -15000, 32767}; !slices.Equal(got, want) {
		t.Errorf("samples %v, want %v", got, want)
	}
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
	mix.Pause(-1) // the test plays it itself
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
	mix.Pause(-1) // the test plays it itself
	p.playCue(f, twice)
	p.voices[0].looper.Load().Fill(make([]byte, 4*sampleRate*3))
	if p.voices[0].playing() {
		t.Error("the channel is still taken")
	}
}
