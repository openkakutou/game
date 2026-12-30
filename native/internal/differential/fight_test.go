package differential

import (
	"os"
	"path/filepath"
	"testing"

	enginediff "github.com/openkakutou/engine/v2/differential"
)

// The script written plays the same fight again, to a KO.
func TestWriteFight_PlaysToTheKO(t *testing.T) {
	content := os.DirFS(filepath.Join("..", "..", "testdata", "reference"))
	dir := t.TempDir()
	settings := `{"p1": "chars/kfm/kfm.def", "p2": "chars/kfm/kfm.def", "stage": "stages/stage0.def", "seed": 1, "p1x": -70, "p2x": 70, "leftbound": -1000, "rightbound": 1000, "p1life": 60, "p2life": 60}`
	write := func(name, text string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write("match.json", settings)
	write("inputs.txt", "1 - -\n")
	m, err := enginediff.LoadMatch(dir)
	if err != nil {
		t.Fatal(err)
	}
	script, err := WriteFight(m, content, 1)
	if err != nil {
		t.Fatal(err)
	}
	write("inputs.txt", script)
	if m, err = enginediff.LoadMatch(dir); err != nil {
		t.Fatal(err)
	}
	frames, err := RunGame(m, content)
	if err != nil {
		t.Fatal(err)
	}
	last := frames[len(frames)-1]
	if min(last.P[0].Life, last.P[1].Life) != 0 || last.Wins[0]+last.Wins[1] != 1 {
		t.Errorf("the fight ends with lives of %d and %d, rounds won %v, want a KO and a round won", last.P[0].Life, last.P[1].Life, last.Wins)
	}
}
