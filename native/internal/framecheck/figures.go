package framecheck

import (
	"fmt"
	"maps"
	"runtime"
	"slices"

	"github.com/openkakutou/game/native/internal/matchview"
)

// Figures are what the composition of a frame of a match asks for, over the frames after the first round.
type Figures struct {
	// OpsMilli is the mean of the operations a frame composes, in thousandths; OpsPeak the most in one frame.
	OpsMilli uint64 `json:"ops_milli"`
	OpsPeak  uint64 `json:"ops_peak"`
	// BytesPerFrame is the mean of the bytes the composition of a frame asks of the allocator, AllocsMilli the
	// mean of its allocations, in thousandths.
	BytesPerFrame uint64 `json:"bytes_per_frame"`
	AllocsMilli   uint64 `json:"allocs_milli"`
}

// meter adds up what the compositions it wraps ask for.
type meter struct {
	frames, ops, peak uint64
	bytes, mallocs    uint64
}

// frame runs compose, the composition of a frame whose ops are in l, and counts it. Only compose is counted:
// not the tick, not the reading of what the frame shows.
func (m *meter) frame(compose func(), l *matchview.List) {
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	compose()
	runtime.ReadMemStats(&after)
	m.frames++
	m.ops += uint64(len(l.Ops))
	m.peak = max(m.peak, uint64(len(l.Ops)))
	m.bytes += after.TotalAlloc - before.TotalAlloc
	m.mallocs += after.Mallocs - before.Mallocs
}

// figures are the means over the frames counted, an error when there is none.
func (m *meter) figures(name string) (Figures, error) {
	if m.frames == 0 {
		return Figures{}, fmt.Errorf("%s: no frame after the first round", name)
	}
	return Figures{
		OpsMilli:      m.ops * 1000 / m.frames,
		OpsPeak:       m.peak,
		BytesPerFrame: m.bytes / m.frames,
		AllocsMilli:   m.mallocs * 1000 / m.frames,
	}, nil
}

const (
	// UpdateFlag is the flag of the tests that record the figures; updateCommand runs the one of this package, from native/.
	UpdateFlag    = "update-framecheck"
	updateCommand = "go test ./internal/framecheck -run TestMatches_StayWithinTheRecordedFigures -" + UpdateFlag
	// marginPercent is what the bytes and the allocations of a frame may be above the recorded figure.
	// Twenty-five runs of the two matches (five with GOMAXPROCS=2) gave the same bytes and allocations every
	// time, but for 0.001 allocation a frame in one run, so the margin is for another Go version or
	// machine, not for chance. The operations are counted exactly: no margin.
	marginPercent = 10
	// heapMargin is how much the live heap may grow from the end of round 2 to the end of the last round. It
	// was between -16.4 KiB and -3.4 KiB in the same runs: the heap does not grow, it settles.
	heapMargin = 16 << 10
)

// problems compares the figures measured with the recorded ones, one message per problem, in the order of the
// matches' names. Only figures above the recorded ones are a problem: a frame that asks for less is not slow.
func problems(recorded, measured map[string]Figures) []string {
	var found []string
	for _, name := range slices.Sorted(maps.Keys(measured)) {
		got := measured[name]
		want, ok := recorded[name]
		if !ok {
			found = append(found, fmt.Sprintf("%s: no recorded figures: run %s", name, updateCommand))
			continue
		}
		if got.OpsMilli > want.OpsMilli {
			found = append(found, overMessage(name, "operations a frame composes, mean in thousandths", got.OpsMilli, want.OpsMilli, 0))
		}
		if got.OpsPeak > want.OpsPeak {
			found = append(found, overMessage(name, "operations in the largest frame", got.OpsPeak, want.OpsPeak, 0))
		}
		if tooHigh(got.BytesPerFrame, want.BytesPerFrame) {
			found = append(found, overMessage(name, "bytes a frame asks of the allocator, mean", got.BytesPerFrame, want.BytesPerFrame, marginPercent))
		}
		if tooHigh(got.AllocsMilli, want.AllocsMilli) {
			found = append(found, overMessage(name, "allocations a frame asks for, mean in thousandths", got.AllocsMilli, want.AllocsMilli, marginPercent))
		}
	}
	for _, name := range slices.Sorted(maps.Keys(recorded)) {
		if _, ok := measured[name]; !ok {
			found = append(found, fmt.Sprintf("%s: recorded figures for a match that is no more: run %s", name, updateCommand))
		}
	}
	return found
}

func tooHigh(got, recorded uint64) bool {
	return got > recorded*(100+marginPercent)/100
}

func overMessage(name, what string, got, recorded, margin uint64) string {
	return overMessageWith(updateCommand, name, what, got, recorded, margin)
}

// overMessageWith is overMessage for the check whose figures command records.
func overMessageWith(command, name, what string, got, recorded, margin uint64) string {
	return fmt.Sprintf("%s: %s is %d, the recorded figure is %d (margin %d%%); if the change is meant, run %s",
		name, what, got, recorded, margin, command)
}

// leakProblem says that the live heap grew from the end of round 2 to the end of the last round by more than the
// margin; heaps is the heap at the end of each round, three at least.
func leakProblem(name string, heaps []uint64) []string {
	if len(heaps) < 3 {
		return []string{fmt.Sprintf("%s: %d rounds, the growth of the heap needs 3", name, len(heaps))}
	}
	grew := int64(heaps[len(heaps)-1]) - int64(heaps[1])
	if grew <= heapMargin {
		return nil
	}
	return []string{fmt.Sprintf("%s: the live heap grew by %d bytes from the end of round 2 to the end of round %d, over the margin of %d: something is kept from round to round (go tool pprof -sample_index=inuse_space on a heap profile of each round)",
		name, grew, len(heaps), heapMargin)}
}

// notShown says what the match no longer shows of what its script is written for.
func notShown(name string, got, want Seen) []string {
	var found []string
	for _, c := range []struct {
		what      string
		got, want int
	}{
		{"helpers alive at once", got.Helpers, want.Helpers},
		{"projectiles", got.Projectiles, want.Projectiles},
		{"explods", got.Explods, want.Explods},
		{"frames with a zoom", got.Zoomed, want.Zoomed},
		{"frames with the 3D stage", got.StageModels, want.StageModels},
	} {
		if c.got < c.want {
			found = append(found, fmt.Sprintf("%s: the script no longer shows what it is for: %d %s, at least %d wanted", name, c.got, c.what, c.want))
		}
	}
	return found
}
