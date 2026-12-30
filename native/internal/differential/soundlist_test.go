package differential

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	enginediff "github.com/openkakutou/engine/v2/differential"
	"github.com/openkakutou/game/native/internal/game"
)

// The sounds of each match that keeps them are those kept once they were heard as in Ikemen GO (docs/differential.md).
func TestSoundList_IsTheOneKept(t *testing.T) {
	if runtime.GOARCH != "amd64" {
		t.Skip("the loudness is kept to three decimals, as amd64 computes it")
	}
	files, err := filepath.Glob(filepath.Join(matchesDir, "*", SoundListFile))
	if err != nil {
		t.Fatal(err)
	}
	if len(files) == 0 {
		t.Fatal("no match keeps its sounds")
	}
	for _, file := range files {
		dir := filepath.Dir(file)
		t.Run(filepath.Base(dir), func(t *testing.T) {
			kept, err := os.ReadFile(file)
			if err != nil {
				t.Fatal(err)
			}
			m, err := enginediff.LoadMatch(dir)
			if err != nil {
				t.Fatal(err)
			}
			got, err := SoundList(m, os.DirFS(referenceDir))
			if err != nil {
				t.Fatal(err)
			}
			want := strings.Split(strings.TrimSpace(string(kept)), "\n")
			for i := range max(len(got), len(want)) {
				var ours, theirs string
				if i < len(got) {
					ours = got[i]
				}
				if i < len(want) {
					theirs = want[i]
				}
				if ours != theirs {
					t.Fatalf("line %d is %q, want %q", i+1, ours, theirs)
				}
			}
		})
	}
}

func TestCueLine_TellsWhatChangesTheSound(t *testing.T) {
	for want, c := range map[string]game.Cue{
		"play sound 3: own 60,0 player 1 owner 4 channel 0 left 1.000 right 0.500 speed 1.600 plays -1": {ID: 3, Owner: 4, Group: 60, Left: 1, Right: 0.5, FreqMul: 1.6, Plays: -1},
		"play sound 4: common 6,0 player 2 owner 1 channel -1 left 1.000 right 1.000 lowpriority":       {ID: 4, Slot: 1, Owner: 1, Common: true, Group: 6, Channel: -1, LowPriority: true, Left: 1, Right: 1, FreqMul: 1, Plays: 1},
		"play sound 5: GO 5300,0 player 1 owner 4 channel 2 left 1.000 right 1.000":                     {ID: 5, Owner: 4, GoFx: true, Group: 5300, Channel: 2, Left: 1, Right: 1, FreqMul: 1, Plays: 1},
		"stop sound 3":            {ID: 3, Stop: true},
		"stop owner 1 channel -1": {Owner: 1, Channel: -1, Stop: true},
	} {
		if got := cueLine(c); got != want {
			t.Errorf("%q, want %q", got, want)
		}
	}
}
