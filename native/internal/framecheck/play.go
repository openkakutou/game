// Package framecheck counts what a frame of a match asks for, without a window: the operations the
// composition makes, the bytes and allocations it asks of the allocator, and the heap the match holds
// from round to round (backlog item 207). Counts, not times: they do not move with the machine.
package framecheck

import (
	"fmt"
	"image/color"
	"io/fs"
	"runtime"
	"strings"

	enginediff "github.com/openkakutou/engine/v2/differential"
	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/engine/v2/match"
	"github.com/openkakutou/engine/v2/round"

	"github.com/openkakutou/game/native/internal/game"
	"github.com/openkakutou/game/native/internal/matchview"
	"github.com/openkakutou/game/native/internal/mode"
)

// Spec is a match to play: two characters and a stage in Content, and the inputs both sides hold,
// repeated from the start of the match until it has lasted the rounds asked.
type Spec struct {
	Name    string
	Content fs.FS
	// Chars and Stage are the .def files in Content; Content holds common/ too.
	Chars [2]string
	Stage string
	// Cycle is the script in the form of an inputs.txt, read again when it ends.
	Cycle string
	// Rounds are the rounds played, the first one being the warm-up; Seconds is the time of a round.
	Rounds, Seconds int
	// Shows is what the match must show, after the first round, for the check to mean something.
	Shows Seen
	// Power is what both sides start the match with.
	Power int
	Seed  int32
}

// Seen is what the match showed while it was played, to tell a script that no longer shows what it is
// written for.
type Seen struct {
	// Helpers is the most helpers alive at once, Projectiles and Explods the most of each at once.
	Helpers, Projectiles, Explods int
	// Zoomed is the frames drawn with a zoom, StageModels those that drew the 3D stage.
	Zoomed, StageModels int
}

// steps are the two things a frame does, which a test wraps to put a fault in them.
type steps struct {
	tick    func(f *game.Flow)
	compose func(v *matchview.View, l *matchview.List, f *game.Flow)
}

func plainTick(f *game.Flow) {
	f.Tick([2]input.TickInput{})
}

func plainSteps() steps {
	return steps{
		tick:    plainTick,
		compose: func(v *matchview.View, l *matchview.List, f *game.Flow) { v.Match(l, f) },
	}
}

// Result is what a match gave.
type Result struct {
	Figures Figures
	// Heaps is the live heap at the end of each round.
	Heaps []uint64
	Seen  Seen
}

// Measure plays the match as the program does, a tick of the flow then the composition of the frame, and
// measures the composition of the frames of the rounds after the first. It must not run beside another
// test: the counts are the process's.
func Measure(s Spec) (Result, error) {
	return measure(s, plainSteps())
}

func measure(s Spec, st steps) (Result, error) {
	view := matchview.New()
	var list matchview.List
	// Everything the measures need is made before the first frame: they must not count as a leak.
	res := Result{Heaps: make([]uint64, 0, s.Rounds)}
	m := &meter{}
	frame := func(f *game.Flow, warm bool) {
		if !view.LoadedFor(f.Match) {
			view.Load(f, func(matchview.Key, []color.RGBA, int, int) {})
		}
		if warm {
			st.compose(view, &list, f)
			return
		}
		m.frame(func() { st.compose(view, &list, f) }, &list)
		look(&res.Seen, f, &list)
	}
	roundEnd := func() { res.Heaps = append(res.Heaps, liveHeap()) }
	if err := play(s, st.tick, frame, roundEnd); err != nil {
		return Result{}, err
	}
	var err error
	res.Figures, err = m.figures(s.Name)
	return res, err
}

// Play plays the match as the program does, a tick of the flow at a time. After each tick it calls frame, with warm
// true during the first round, and after the last frame of each round roundEnd. It is an error when the match or
// the script ends before the rounds asked.
func Play(s Spec, frame func(f *game.Flow, warm bool), roundEnd func()) error {
	return play(s, plainTick, frame, roundEnd)
}

func play(s Spec, tick func(f *game.Flow), frame func(f *game.Flow, warm bool), roundEnd func()) error {
	head, ticks, err := scriptOf(s)
	if err != nil {
		return err
	}
	return playReplay(s, game.NewReplay(head, ticks), tick, frame, roundEnd)
}

func playReplay(s Spec, r *game.Replay, tick func(f *game.Flow), frame func(f *game.Flow, warm bool), roundEnd func()) error {
	f := game.NewFlow(s.Content, nil, nil, game.DefaultLoader(s.Content, "common"), nil)
	f.PlayReplay(r)
	if f.Match == nil {
		return fmt.Errorf("%s: no match: screen %v, %q", s.Name, f.Screen, f.Message)
	}
	rounds := 0
	roundOver := false
	for f.Screen == game.ScreenMatch && rounds < s.Rounds {
		tick(f)
		if f.Screen != game.ScreenMatch {
			break
		}
		frame(f, rounds == 0)
		ended := f.Match.RoundEnded()
		if ended && !roundOver {
			rounds++
			roundEnd()
		}
		roundOver = ended
	}
	if rounds < s.Rounds {
		return fmt.Errorf("%s: %d rounds played, want %d: the match or the script ends first", s.Name, rounds, s.Rounds)
	}
	return nil
}

// liveHeap is the heap held once what is garbage is gone.
func liveHeap() uint64 {
	runtime.GC()
	runtime.GC()
	var stats runtime.MemStats
	runtime.ReadMemStats(&stats)
	return stats.HeapAlloc
}

// look notes what the frame shows.
func look(seen *Seen, f *game.Flow, l *matchview.List) {
	helpers, projectiles, explods := 0, 0, 0
	for slot := range match.MaxPlayers {
		if !f.Match.Present(slot) {
			continue
		}
		helpers += len(f.Match.Helpers(slot))
		projectiles += len(f.Match.Projectiles(slot))
		explods += len(f.Match.Explods(slot))
	}
	seen.Helpers = max(seen.Helpers, helpers)
	seen.Projectiles = max(seen.Projectiles, projectiles)
	seen.Explods = max(seen.Explods, explods)
	if f.Match.DrawnCamera().Scale != f.Match.CameraZoom() {
		seen.Zoomed++
	}
	for i := range l.Ops {
		if l.Ops[i].Kind == matchview.OpStageModel {
			seen.StageModels++
			break
		}
	}
}

// scriptOf is the head of the replay that plays the spec's script from the start of the match, and its inputs.
func scriptOf(s Spec) (game.Replay, [][2]input.TickInput, error) {
	cycle, err := enginediff.ParseScript(strings.NewReader(s.Cycle))
	if err != nil {
		return game.Replay{}, nil, fmt.Errorf("%s: %w", s.Name, err)
	}
	if len(cycle) == 0 {
		return game.Replay{}, nil, fmt.Errorf("%s: the script holds no frame", s.Name)
	}
	// A round is the intro, the fight and what follows its end; the replay holds as many ticks as the rounds can take at most.
	ticks := make([][2]input.TickInput, s.Rounds*(s.Seconds*60+1200))
	for i := range ticks {
		in := cycle[i%len(cycle)]
		ticks[i] = [2]input.TickInput{in[0], in[1]}
	}
	head := game.Replay{Stage: s.Stage, Setup: game.Setup{
		Rounds:           2*s.Rounds - 1,
		TimeLimitSeconds: s.Seconds,
		Start:            [2]game.StartValues{{Life: 0, Power: s.Power}, {Life: 0, Power: s.Power}},
		Timings:          round.Timings{StartWaitTime: 30, CtrlTime: 50, OverTime: 300, CallTime: round.DefaultTimings.CallTime, FadeOut: 30},
		Seed:             s.Seed,
	}}
	for side, def := range s.Chars {
		head.Sides[side] = game.ReplaySide{Team: mode.TeamSingle, Characters: []string{def}, Palettes: []int{side + 1}}
	}
	return head, ticks, nil
}
