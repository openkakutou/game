package differential

import (
	"encoding/binary"
	"fmt"
	"io/fs"
	"math"

	"github.com/openkakutou/character"
	enginediff "github.com/openkakutou/engine/v2/differential"
	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/game/native/internal/game"
	"github.com/openkakutou/game/native/internal/musicloop"
)

const (
	soundRate  = 44100
	tickFrames = soundRate / 60
	roundFight = 2 // RoundState once the fighters may move
	// commonSound is how many ticks a sound of the common file or of the lifebar is loud for at most.
	commonSound = 60
	// goFxSound is the same for a sound of the prefix GO: the one of the broken guard is heard for 86 ticks.
	goFxSound = 90
)

// Level is how loud a tick is on each side: the root mean square of its samples, 1 the loudest a file holds.
type Level struct{ Left, Right float64 }

func noLevel() Level { return Level{math.NaN(), math.NaN()} }

// SoundFiles are the sound files of Ikemen GO that this repository has not: nil leaves the sounds of that file out.
type SoundFiles struct {
	// Common is its common.snd, Lifebar the fight.snd of its own lifebar, GoFx its data/gofx/gofx.snd.
	Common, Lifebar, GoFx *game.CommonSounds
}

// has is whether the sound c asks for can be heard.
func (f SoundFiles) has(c game.Cue) bool {
	if c.Common {
		return f.Common != nil
	}
	if c.GoFx {
		return f.GoFx != nil
	}
	return !c.Lifebar || f.Lifebar != nil
}

// soundPlayer plays the fighters' sounds as the game's audio package does, without a sound device. It leaves out what
// plays before the fight, when the lifebar speaks, and the sounds without the file they are in.
type soundPlayer struct {
	files   SoundFiles
	slots   [game.WavChannels]game.SoundSlot
	voices  [game.WavChannels]soundVoice
	started int64
	left    outputFilter
	right   outputFilter
	unsure  int // the last tick a sound that is left out may be heard
}

type soundVoice struct {
	id          int64
	looper      *musicloop.Looper
	left, right float64
}

// SoundLevels is how loud the fighters' sounds are at each tick of the match, tick 1 first, as Ikemen GO's output gives
// them at a volume of 100; none (NaN) where a sound that is left out may be heard.
func SoundLevels(m enginediff.Match, content fs.FS, files SoundFiles) ([]Level, error) {
	var levels []Level
	var bars game.LevelSounds
	p := soundPlayer{files: files}
	var unplayed error
	err := play(m, content, func(tick int, _ [2]input.TickInput, match *game.Match) {
		bars.Step(match, &recordedLifebar)
		for _, c := range match.DrainCues(nil) {
			if !files.has(c) {
				lasts := commonSound
				if c.GoFx {
					lasts = goFxSound
				}
				p.unsure = max(p.unsure, tick+lasts)
				continue
			}
			if cueErr := p.cue(match, c); cueErr != nil {
				unplayed = fmt.Errorf("tick %d: %w", tick, cueErr)
			}
		}
		if match.RoundState() < roundFight {
			p.unsure = max(p.unsure, tick+commonSound)
		}
		p.setGains(match.VoiceGains())
		level := p.tick()
		if tick <= p.unsure {
			level = noLevel()
		}
		levels = append(levels, level)
	})
	if err != nil {
		return nil, err
	}
	return levels, unplayed
}

func (p *soundPlayer) cue(m *game.Match, c game.Cue) error {
	if c.Stop {
		p.stop(c)
		return nil
	}
	s, ok := p.find(m, c)
	if !ok {
		return fmt.Errorf("no sound %d,%d", c.Group, c.Sample)
	}
	at := game.RequestSlot(p.slots[:], c.Owner, c.Channel, c.Priority, c.LowPriority)
	if at < 0 {
		return nil
	}
	p.started++
	p.slots[at] = game.SoundSlot{Owner: c.Owner, ChannelNo: c.Channel, Priority: c.Priority, Playing: true, Started: p.started}
	p.voices[at] = soundVoice{id: c.ID, left: float64(c.Left), right: float64(c.Right), looper: musicloop.New(stereoFrames(s), soundRate, musicloop.Options{
		Loop: c.Plays != 1, LoopCount: c.Plays, LoopStart: c.LoopStart, LoopEnd: c.LoopEnd,
		StartPosition: c.StartPosition, SourceRate: s.SampleRate, FreqMul: float32(c.FreqMul),
	})}
	return nil
}

func (p *soundPlayer) find(m *game.Match, c game.Cue) (character.Sound, bool) {
	if c.Common {
		return p.files.Common.Find(c.Group, c.Sample)
	}
	if c.GoFx {
		return p.files.GoFx.Find(c.Group, c.Sample)
	}
	if c.Lifebar {
		return p.files.Lifebar.Find(c.Group, c.Sample)
	}
	return m.Fighter(c.Slot).FindSound(c.Group, c.Sample)
}

func (p *soundPlayer) stop(c game.Cue) {
	for i := range p.slots {
		if c.Stops(p.voices[i].id, p.slots[i]) {
			p.slots[i].Playing = false
		}
	}
}

func (p *soundPlayer) setGains(gains []game.VoiceGain) {
	for _, g := range gains {
		for i := range p.voices {
			if p.voices[i].id == g.ID {
				p.voices[i].left, p.voices[i].right = float64(g.Left), float64(g.Right)
				p.voices[i].looper.SetSpeed(g.FreqMul)
				p.slots[i].Priority = g.Priority
			}
		}
	}
}

// tick mixes a tick of the sounds that play.
func (p *soundPlayer) tick() Level {
	var mixed [tickFrames][2]float64
	frames := make([]byte, 4*tickFrames)
	for i := range p.voices {
		if !p.slots[i].Playing {
			continue
		}
		v := &p.voices[i]
		v.looper.Fill(frames)
		for f := range mixed {
			mixed[f][0] += sampleAt(frames, 2*f) * v.left
			mixed[f][1] += sampleAt(frames, 2*f+1) * v.right
		}
		p.slots[i].Playing = !v.looper.Done()
	}
	var sum Level
	for _, frame := range mixed {
		left, right := p.left.next(frame[0]), p.right.next(frame[1])
		sum.Left += left * left
		sum.Right += right * right
	}
	return Level{Left: math.Sqrt(sum.Left / tickFrames), Right: math.Sqrt(sum.Right / tickFrames)}
}

// sampleAt is the n-th 16-bit sample of b, between -1 and 1.
func sampleAt(b []byte, n int) float64 {
	return float64(int16(binary.LittleEndian.Uint16(b[2*n:]))) / math.MaxInt16
}

// outputFilter is what Ikemen GO's output takes off every sound, the lowest notes and the highest (v1.0.0,
// NormalizerLR.process, sound.go:82-85).
type outputFilter struct{ low, high float64 }

func (f *outputFilter) next(sample float64) float64 {
	f.low += (sample - f.low) / (soundRate/110.0 + 1)
	f.high += (sample - f.high) / (soundRate/112640.0 + 1)
	return f.high - f.low
}

// stereoFrames is the sound at soundRate, in little-endian 16-bit stereo frames.
func stereoFrames(s character.Sound) []byte {
	frames := len(s.PCM) / s.Channels
	right := s.Channels - 1
	n := frames * soundRate / s.SampleRate
	out := make([]byte, 0, 4*n)
	for i := range n {
		at := float64(i) * float64(s.SampleRate) / soundRate
		before := int(at)
		after := min(before+1, frames-1)
		for _, side := range [2]int{0, right} {
			from, to := float64(s.PCM[before*s.Channels+side]), float64(s.PCM[after*s.Channels+side])
			out = binary.LittleEndian.AppendUint16(out, uint16(int16(from+(to-from)*(at-float64(before)))))
		}
	}
	return out
}
