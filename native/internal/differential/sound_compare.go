package differential

import (
	"fmt"
	"math"
)

const (
	// soundWindow is how many ticks are heard as one.
	soundWindow = 12
	// soundLag is how many ticks a sound may be from its place: Ikemen GO starts one with the next piece of its output,
	// up to 4 ticks later (match kakou-score, tick 1061), and the recording may start a tick or two early.
	soundLag = 5
	// heard is how loud a side is at least when something plays on it.
	heard = 0.02
)

// LevelGap is a window of ticks whose loudness is not the one recorded.
type LevelGap struct {
	From, To       int // the first tick and the last
	Ours, Recorded Level
}

func (g LevelGap) String() string {
	return fmt.Sprintf("ticks %d to %d: %.3f left and %.3f right, Ikemen GO %.3f and %.3f", g.From, g.To, g.Ours.Left, g.Ours.Right, g.Recorded.Left, g.Recorded.Right)
}

// CompareLevels gives the windows where ours is not as loud as recorded on each side, and how many windows with a sound
// it compared.
func CompareLevels(ours, recorded []Level) (gaps []LevelGap, compared int) {
	for from := 0; from+soundWindow <= min(len(ours), len(recorded)); from += soundWindow / 2 {
		want := meanLevel(recorded[from : from+soundWindow])
		got := closestLevel(ours, from, want)
		if math.IsNaN(want.Left) || math.IsNaN(got.Left) {
			continue
		}
		if want.Left > heard || want.Right > heard {
			compared++
		}
		if !sameLoudness(got.Left, want.Left) || !sameLoudness(got.Right, want.Right) {
			gaps = append(gaps, LevelGap{From: from + 1, To: from + soundWindow, Ours: got, Recorded: want})
		}
	}
	return gaps, compared
}

// closestLevel is the level of our window nearest to want among those that start around from, or between two of them
// that follow each other: Ikemen GO's sound may start in the middle of a tick. None if one has none.
func closestLevel(ours []Level, from int, want Level) Level {
	closest, least := noLevel(), math.Inf(1)
	var before Level
	first := max(from-soundLag, 0)
	for at := first; at <= min(from+soundLag, len(ours)-soundWindow); at++ {
		level := meanLevel(ours[at : at+soundWindow])
		if math.IsNaN(level.Left) {
			return level
		}
		if at == first {
			before = level
		}
		between := nearestBetween(before, level, want)
		apart := math.Hypot(between.Left-want.Left, between.Right-want.Right)
		if apart < least {
			closest, least = between, apart
		}
		before = level
	}
	return closest
}

// nearestBetween is the level nearest to want on the line from a to b.
func nearestBetween(a, b, want Level) Level {
	left, right := b.Left-a.Left, b.Right-a.Right
	length := left*left + right*right
	if length == 0 {
		return a
	}
	along := ((want.Left-a.Left)*left + (want.Right-a.Right)*right) / length
	along = min(max(along, 0), 1)
	return Level{Left: a.Left + along*left, Right: a.Right + along*right}
}

func meanLevel(levels []Level) Level {
	var sum Level
	for _, l := range levels {
		sum.Left += l.Left * l.Left
		sum.Right += l.Right * l.Right
	}
	n := float64(len(levels))
	return Level{Left: math.Sqrt(sum.Left / n), Right: math.Sqrt(sum.Right / n)}
}

func sameLoudness(a, b float64) bool { return math.Abs(a-b) <= 0.01+0.1*max(a, b) }
