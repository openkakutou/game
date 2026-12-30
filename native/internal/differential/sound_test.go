package differential

import (
	"os"
	"path/filepath"
	"testing"

	enginediff "github.com/openkakutou/engine/v2/differential"
)

// leastWindows is how many windows with a sound the recordings have at least, together.
const leastWindows = 300

// soundDepartures are the ticks of a match, the first and the last, where Ikemen GO v1.0.0 plays a sound on the wrong
// side: that of a hit follows the fighter hit but keeps the scale it had, and Kung Fu Man changes scale when Kakou's
// counter takes him (char.go:11553, sound.go:943; roadmap decision 062).
var soundDepartures = map[string][2]int{"kakou-kfm": {799, 840}}

// soundsStartedTogether are the ticks where Ikemen GO started at the same sample two equal sounds asked for one tick
// apart, as it starts them with the next piece of its output: added up they are 1.47 times as loud as one tick apart
// (sound 20,1 of Kagé's shadows, asked for at the ticks 588 and 589).
var soundsStartedTogether = map[string][2]int{"kage-shadows": {583, 600}}

// How loud each side is, all along the matches whose sound was recorded (record/sound.sh).
func TestSoundLevels_AreIkemenGOs(t *testing.T) {
	files, err := filepath.Glob(filepath.Join(matchesDir, "*", "ikemen-sound.txt"))
	if err != nil {
		t.Fatal(err)
	}
	total := 0
	for _, file := range files {
		dir := filepath.Dir(file)
		name := filepath.Base(dir)
		t.Run(name, func(t *testing.T) {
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
			ours, err := SoundLevels(m, os.DirFS(referenceDir), SoundFiles{})
			if err != nil {
				t.Fatal(err)
			}
			if len(recorded) != len(ours) {
				t.Fatalf("%d ticks recorded, %d played", len(recorded), len(ours))
			}
			gaps, compared := CompareLevels(ours, recorded)
			total += compared
			for _, gap := range gaps {
				if !isWithin(gap, soundDepartures[name]) && !isWithin(gap, soundsStartedTogether[name]) {
					t.Error(gap)
				}
			}
		})
	}
	if total < leastWindows {
		t.Errorf("%d windows with a sound compared, want %d", total, leastWindows)
	}
}

func isWithin(gap LevelGap, ticks [2]int) bool { return gap.From >= ticks[0] && gap.To <= ticks[1] }
