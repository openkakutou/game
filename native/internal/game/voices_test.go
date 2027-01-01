package game

import (
	"math"
	"testing"

	"github.com/openkakutou/character"
	"github.com/openkakutou/engine/v2"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/match"
	"github.com/openkakutou/engine/v2/round"
	sharedlifebar "github.com/openkakutou/lifebar"
)

// heardFrom is a match on a 320-wide screen centred on 0, its fighters at x on each side.
func heardFrom(x0, x1 float64) *Match {
	m := &Match{cam: StageCamera{halfWidth: 160, field: 1, baseScale: 1}, camState: CameraState{Scale: 1}}
	sounds := []character.SoundGroup{{Sounds: []character.Sound{snd(0, 0, 22050, 1, []int16{1}, "")}}}
	for side := range m.members {
		m.members[side] = []*Fighter{{Char: &character.Character{Sounds: sounds}}}
	}
	m.runtimes[0].Context.Position.X = x0
	m.runtimes[1].Context.Position.X = x1
	return m
}

func playing(m *Match, slot int, e evaluator.SoundEvent) Cue {
	var sounds [match.MaxPlayers][]evaluator.SoundEvent
	sounds[slot] = []evaluator.SoundEvent{e}
	m.queueCues(sounds)
	m.stepVoices()
	cues := m.DrainCues(nil)
	return cues[len(cues)-1]
}

func full(mix evaluator.SoundMix) evaluator.SoundMix {
	mix.Volume, mix.FreqMul, mix.Plays = 256, 1, 1
	return mix
}

func wantGain(t *testing.T, name string, got VoiceGain, left, right float64) {
	t.Helper()
	if math.Abs(float64(got.Left)-left) > 1e-6 || math.Abs(float64(got.Right)-right) > 1e-6 {
		t.Errorf("%s: %v left, %v right, want %v and %v", name, got.Left, got.Right, left, right)
	}
}

// SoundEffect.Stream (v1.0.0, sound.go:930-965), worked out by hand: a side has 0.35 of twice the volume, and 0.3 times
// its share of the screen.
func TestVoices_ASoundLeansToTheSideOfItsFighter(t *testing.T) {
	for _, c := range []struct {
		name        string
		x           float64
		mix         evaluator.SoundMix
		left, right float64
	}{
		{"in the middle", 0, full(evaluator.SoundMix{}), 1, 1},
		{"at the right edge", 160, full(evaluator.SoundMix{}), 0.7, 1.3},
		{"at the left edge", -160, full(evaluator.SoundMix{}), 1.3, 0.7},
		{"a pan adds to the place", 80, full(evaluator.SoundMix{Pan: 80}), 0.7, 1.3},
		{"an abspan forgets the place", 160, full(evaluator.SoundMix{Pan: -160, AbsPan: true}), 1.3, 0.7},
		{"half the volume", 0, evaluator.SoundMix{Volume: 128, FreqMul: 1, Plays: 1}, 0.5, 0.5},
		{"never over twice the sound", 160, evaluator.SoundMix{Volume: 512, FreqMul: 1, Plays: 1}, 1.4, 2},
	} {
		m := heardFrom(c.x, 0)
		cue := playing(m, 0, evaluator.SoundEvent{Channel: -1, Mix: c.mix})
		wantGain(t, c.name, VoiceGain{Left: cue.Left, Right: cue.Right}, c.left, c.right)
	}
}

func TestVoices_TheSideFollowsTheFighterAndTheCamera(t *testing.T) {
	m := heardFrom(0, 0)
	playing(m, 0, evaluator.SoundEvent{Channel: -1, Mix: full(evaluator.SoundMix{})})
	m.runtimes[0].Context.Position.X = 160
	m.stepVoices()
	wantGain(t, "the fighter went right", m.VoiceGains()[0], 0.7, 1.3)
	m.camState.X = 160
	m.stepVoices()
	wantGain(t, "the camera followed", m.VoiceGains()[0], 1, 1)
}

// The width seen is the view's over the zoom and the stage's own scale (camera.go:246-273).
func TestVoices_AStageDrawnSmallerShowsMoreOfItself(t *testing.T) {
	m := heardFrom(160, 0)
	m.cam.field, m.cam.baseScale, m.camState.Scale = 0.5, 0.5, 0.5
	cue := playing(m, 0, evaluator.SoundEvent{Channel: -1, Mix: full(evaluator.SoundMix{})})
	wantGain(t, "half way to the edge", VoiceGain{Left: cue.Left, Right: cue.Right}, 0.85, 1.15)
}

func TestVoices_AHitIsHeardFromTheOneHitEvenOnceGone(t *testing.T) {
	m := heardFrom(-160, 0)
	helper := engine.Helper{Serial: 3}
	helper.Context.Position.X = 160
	m.runtimes[1].Helpers = []engine.Helper{helper}
	playing(m, 0, evaluator.SoundEvent{Channel: -1, At: evaluator.TargetRef{Slot: 1, Serial: 3}, AtOther: true, Mix: full(evaluator.SoundMix{})})
	wantGain(t, "from the helper hit", m.VoiceGains()[0], 0.7, 1.3)
	m.runtimes[1].Helpers = nil
	m.stepVoices()
	wantGain(t, "from where it was", m.VoiceGains()[0], 0.7, 1.3)
}

func TestVoices_SndPanMovesTheSoundsOfItsOwnerAndChannel(t *testing.T) {
	m := heardFrom(0, 0)
	for _, e := range []evaluator.SoundEvent{{Channel: 1}, {Channel: 2}, {Channel: 1, From: 5}} {
		e.Mix = full(evaluator.SoundMix{})
		playing(m, 0, e)
	}
	m.runtimes[0].Context.Events = []evaluator.ControllerEvent{{Type: "SndPan", Params: []evaluator.EventParam{{Name: "channel", Values: []float64{1}}, {Name: "abspan", Values: []float64{160}}}}}
	m.queueStops()
	m.stepVoices()
	gains := m.VoiceGains()
	wantGain(t, "its channel", gains[0], 0.7, 1.3)
	wantGain(t, "another channel", gains[1], 1, 1)
	wantGain(t, "a helper's", gains[2], 1, 1)
}

func TestVoices_ModifySndChangesTheSoundsOfItsOwnerAndChannel(t *testing.T) {
	m := heardFrom(0, 0)
	for _, e := range []evaluator.SoundEvent{{Channel: 1}, {Channel: 2}, {Channel: 1, From: 5}} {
		e.Mix = full(evaluator.SoundMix{})
		playing(m, 0, e)
	}
	modify := func(params ...evaluator.EventParam) {
		m.runtimes[0].Context.Events = []evaluator.ControllerEvent{{Type: "ModifySnd", Params: params}}
		m.queueStops()
		m.stepVoices()
	}
	modify(evaluator.EventParam{Name: "channel", Values: []float64{1}}, evaluator.EventParam{Name: "volume", Values: []float64{128}},
		evaluator.EventParam{Name: "freqmul", Values: []float64{2}}, evaluator.EventParam{Name: "priority", Values: []float64{3}})
	gains := m.VoiceGains()
	wantGain(t, "its channel", gains[0], 0.5, 0.5)
	if gains[0].FreqMul != 2 || gains[0].Priority != 3 {
		t.Errorf("its channel: speed %v, priority %d, want 2 and 3", gains[0].FreqMul, gains[0].Priority)
	}
	for i, name := range []string{"another channel", "a helper's"} {
		wantGain(t, name, gains[1+i], 1, 1)
		if gains[1+i].FreqMul != 1 || gains[1+i].Priority != 0 {
			t.Errorf("%s: speed %v, priority %d, want 1 and 0", name, gains[1+i].FreqMul, gains[1+i].Priority)
		}
	}

	modify(evaluator.EventParam{Name: "channel", Values: []float64{-1}}, evaluator.EventParam{Name: "volume", Values: []float64{0}})
	gains = m.VoiceGains()
	wantGain(t, "every channel, the first", gains[0], 0, 0)
	wantGain(t, "every channel, the second", gains[1], 0, 0)
	if gains[0].FreqMul != 2 {
		t.Errorf("a speed that is not named became %v, want it kept at 2", gains[0].FreqMul)
	}
}

// dizzy.zss asks for its birds at every tick, and fades them with a ModifySnd the engine puts in what is asked.
func TestVoices_ALowPrioritySoundThatFadesIsFollowedOnce(t *testing.T) {
	m := heardFrom(0, 0)
	birds := evaluator.SoundEvent{Channel: 2, LowPriority: true, Mix: full(evaluator.SoundMix{})}
	first := playing(m, 0, birds)
	birds.Mix.Volume = 128
	faded := playing(m, 0, birds)
	gains := m.VoiceGains()
	if len(gains) != 1 || faded.ID != first.ID {
		t.Fatalf("%d sounds followed, the cues %d and %d: want one", len(gains), first.ID, faded.ID)
	}
	wantGain(t, "what plays", gains[0], 0.5, 0.5)
	wantGain(t, "the cue", VoiceGain{Left: faded.Left, Right: faded.Right}, 0.5, 0.5)
}

func TestVoices_SndPanHearsAHitFromItsOwner(t *testing.T) {
	m := heardFrom(0, 160)
	playing(m, 0, evaluator.SoundEvent{Channel: 1, At: evaluator.TargetRef{Slot: 1}, AtOther: true, Mix: full(evaluator.SoundMix{})})
	m.runtimes[0].Context.Events = []evaluator.ControllerEvent{{Type: "SndPan", Params: []evaluator.EventParam{{Name: "channel", Values: []float64{1}}, {Name: "pan", Values: []float64{0}}}}}
	m.queueStops()
	m.stepVoices()
	wantGain(t, "from the one who hits", m.VoiceGains()[0], 1, 1)
}

// The lifebar's sounds are not the fighters' (stopAllCharSounds, v1.0.0, system.go:2275-2279), but a round's end stops them.
func TestStops_TheAnnouncerIsStoppedByARoundsEndAlone(t *testing.T) {
	m := heardFrom(0, 0)
	m.tick = 1
	m.QueueLifebarSound(sharedlifebar.SoundRef{Group: 1})
	announcer := SoundSlot{Owner: m.DrainCues(nil)[0].Owner, ChannelNo: -1}
	for _, channel := range []int{-1, -2} {
		if (Cue{Channel: channel, Stop: true}).Stops(0, announcer) {
			t.Errorf("a StopSnd of channel %d stops the announcer", channel)
		}
	}
	m.silence()
	if !m.DrainCues(nil)[0].Stops(0, announcer) {
		t.Error("the end of a round leaves the announcer")
	}
}

// stopSnd.Run (v1.0.0, bytecode.go:11302-11325).
func TestVoices_AStopSndEndsTheSoundsOfItsChannel(t *testing.T) {
	for channel, want := range map[float64]int{1: 2, 2: 3, -1: 0, -2: 1} {
		m := heardFrom(0, 0)
		playing(m, 0, evaluator.SoundEvent{Channel: 1})
		playing(m, 0, evaluator.SoundEvent{Channel: 40})
		playing(m, 1, evaluator.SoundEvent{Channel: 1})
		m.runtimes[0].Context.Events = []evaluator.ControllerEvent{{Type: "StopSnd", Params: []evaluator.EventParam{{Name: "channel", Values: []float64{channel}}}}}
		m.queueStops()
		m.stepVoices()
		if got := len(m.VoiceGains()); got != want {
			t.Errorf("channel %v: %d sounds left, want %d", channel, got, want)
		}
	}
}

func TestVoices_ASoundThatMayGoOnIsStillFollowed(t *testing.T) {
	kept := evaluator.SoundEvent{Channel: 1, Mix: evaluator.SoundMix{Priority: 2, Plays: -1, StopOnGetHit: true}}
	for name, second := range map[string]evaluator.SoundEvent{
		"a lower priority":                    {Channel: 1, Mix: evaluator.SoundMix{Priority: 1}},
		"low priority":                        {Channel: 1, LowPriority: true, Mix: evaluator.SoundMix{Priority: 3}},
		"a sound the character has not":       {Channel: 1, Sample: 9, Mix: evaluator.SoundMix{Priority: 3}},
		"the same, asked for at low priority": {Channel: 1, LowPriority: true, Mix: kept.Mix},
	} {
		m := heardFrom(0, 0)
		first := playing(m, 0, kept)
		m.runtimes[0].Context.Events = []evaluator.ControllerEvent{{Type: "SndPan", Params: []evaluator.EventParam{{Name: "channel", Values: []float64{1}}, {Name: "abspan", Values: []float64{50}}}}}
		for range 2 * WavChannels {
			m.queueStops()
			playing(m, 0, second)
		}
		for range 2 * WavChannels {
			playing(m, 0, evaluator.SoundEvent{Channel: -1, Mix: evaluator.SoundMix{Plays: 1}})
		}
		m.runtimes[0].Context.Events = nil
		m.runtimes[0].Context.SoundCuts.GotHit = true
		m.queueStops()
		if cues := m.DrainCues(nil); len(cues) != 1 || cues[0].ID != first.ID {
			t.Errorf("%s: a hit ends %+v, want the first sound", name, cues)
		}
	}
}

// The sound tag of a dialogue plays from its player's place, at the volume it names (v1.0.0, motif.go:4643-4675).
func TestDialogue_ASoundIsHeardFromItsPlayer(t *testing.T) {
	m := heardFrom(160, 0)
	number := func(n float32) round.DialogueValue { return round.DialogueValue{IsNumber: true, Number: n} }
	m.queueDialogueSound(engine.DialogueTag{DialogueTag: round.DialogueTag{Values: []round.DialogueValue{number(0), number(0), number(50)}}})
	cue := m.DrainCues(nil)[0]
	if cue.FreqMul != 1 || cue.Plays != 1 || cue.ID == 0 {
		t.Errorf("cue %+v, want one that plays once at its own speed", cue)
	}
	wantGain(t, "at the right edge, half as loud", VoiceGain{Left: cue.Left, Right: cue.Right}, 0.35, 0.65)
}

func TestVoices_ARoundEndsEverySound(t *testing.T) {
	m := heardFrom(0, 0)
	m.tick = 1
	playing(m, 0, evaluator.SoundEvent{Channel: 0, Mix: evaluator.SoundMix{Plays: -1}})
	m.silence()
	if cues := m.DrainCues(nil); len(cues) != 1 || !cues[0].Stops(7, SoundSlot{Owner: 9, ChannelNo: 3}) {
		t.Errorf("cues %+v, want one that stops any sound", cues)
	}
	m.stepVoices()
	if len(m.VoiceGains()) != 0 {
		t.Error("a sound is still followed")
	}
}

func TestVoices_TheFlaggedSoundsEndWithAHitOrTheState(t *testing.T) {
	for name, c := range map[string]struct {
		cuts evaluator.SoundCuts
		want int64 // the ID of the one that ends
	}{
		"hit":             {evaluator.SoundCuts{GotHit: true}, 1},
		"state changed":   {evaluator.SoundCuts{ChangedState: true}, 2},
		"nothing happens": {evaluator.SoundCuts{}, 0},
	} {
		m := heardFrom(0, 0)
		playing(m, 0, evaluator.SoundEvent{Channel: 0, Mix: evaluator.SoundMix{StopOnGetHit: true}})
		playing(m, 0, evaluator.SoundEvent{Channel: 1, Mix: evaluator.SoundMix{StopOnChangeState: true}})
		playing(m, 0, evaluator.SoundEvent{Channel: 2})
		m.runtimes[0].Context.SoundCuts = c.cuts
		m.queueStops()
		var ended int64
		for _, cue := range m.DrainCues(nil) {
			if cue.Stop {
				ended += cue.ID
			}
		}
		if ended != c.want {
			t.Errorf("%s: ended %d, want %d", name, ended, c.want)
		}
	}
}

func TestVoices_AreAsManyAsTheChannelsAtMost(t *testing.T) {
	m := heardFrom(0, 0)
	for range 3 * WavChannels {
		playing(m, 0, evaluator.SoundEvent{Channel: -1, Mix: evaluator.SoundMix{Plays: -1}})
	}
	if got := len(m.VoiceGains()); got != WavChannels {
		t.Errorf("%d voices, want %d", got, WavChannels)
	}
	if last := m.VoiceGains()[WavChannels-1].ID; last != 3*WavChannels {
		t.Errorf("the last is %d, want the last asked for", last)
	}
}
