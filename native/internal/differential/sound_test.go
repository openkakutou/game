package differential

import (
	"math"
	"os"
	"path/filepath"
	"testing"

	enginediff "github.com/openkakutou/engine/v2/differential"
)

const (
	// soundWindow is how many ticks are heard as one.
	soundWindow = 12
	// soundLag is how many ticks a sound may be from its place: Ikemen GO starts one with the next piece of its output,
	// up to 3 ticks later.
	soundLag = 3
	// leastWindows is how many windows with a sound a recording has at least.
	leastWindows = 80
)

// How loud each side is, all along the matches whose sound was recorded (record/sound.sh).
func TestSoundLevels_AreIkemenGOs(t *testing.T) {
	files, err := filepath.Glob(filepath.Join(matchesDir, "*", "ikemen-sound.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if len(files) == 0 {
		t.Fatal("no recorded sound")
	}
	for _, file := range files {
		dir := filepath.Dir(file)
		t.Run(filepath.Base(dir), func(t *testing.T) {
			f, err := os.Open(file)
			if err != nil {
				t.Fatal(err)
			}
			defer f.Close()
			recorded, err := ReadLevels(f)
			if err != nil {
				t.Fatal(err)
			}
			m, err := enginediff.LoadMatch(dir)
			if err != nil {
				t.Fatal(err)
			}
			ours, err := SoundLevels(m, os.DirFS(referenceDir))
			if err != nil {
				t.Fatal(err)
			}
			if len(recorded) != len(ours) {
				t.Fatalf("%d ticks recorded, %d played", len(recorded), len(ours))
			}
			compared := 0
			for from := 0; from+soundWindow <= len(ours); from += soundWindow / 2 {
				want := meanLevel(recorded[from : from+soundWindow])
				got := closestLevel(ours, from, want)
				if math.IsNaN(want.Left) || math.IsNaN(got.Left) {
					continue
				}
				if want.Left > 0.02 || want.Right > 0.02 {
					compared++
				}
				if !sameLoudness(got.Left, want.Left) || !sameLoudness(got.Right, want.Right) {
					t.Errorf("ticks %d to %d: %.3f left and %.3f right, Ikemen GO %.3f and %.3f", from+1, from+soundWindow, got.Left, got.Right, want.Left, want.Right)
				}
			}
			if compared < leastWindows {
				t.Errorf("%d windows with a sound compared, want %d", compared, leastWindows)
			}
		})
	}
}

// closestLevel is the level of our window nearest to want among those that start around from, none if one has none.
func closestLevel(ours []Level, from int, want Level) Level {
	closest, least := noLevel(), math.Inf(1)
	for at := max(from-soundLag, 0); at <= min(from+soundLag, len(ours)-soundWindow); at++ {
		level := meanLevel(ours[at : at+soundWindow])
		if math.IsNaN(level.Left) {
			return level
		}
		apart := math.Hypot(level.Left-want.Left, level.Right-want.Right)
		if apart < least {
			closest, least = level, apart
		}
	}
	return closest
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
