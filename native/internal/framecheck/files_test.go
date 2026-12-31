package framecheck

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/openkakutou/engine/v2/input"

	"github.com/openkakutou/game/native/internal/game"
)

func TestWriteFiles_WritesTheContentAndAReplayOfTheRoundsAsked(t *testing.T) {
	dir := t.TempDir()
	if err := WriteFiles(dir, 2); err != nil {
		t.Fatal(err)
	}
	listed, err := os.ReadFile(filepath.Join(dir, MatchesFile))
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, spec := range specs(t) {
		names = append(names, spec.Name)
	}
	if got, want := string(listed), strings.Join(names, "\n")+"\n"; got != want {
		t.Errorf("%s holds %q, want %q", MatchesFile, got, want)
	}
	for _, spec := range specs(t) {
		for _, def := range append(spec.Chars[:], spec.Stage) {
			if _, err := os.Stat(filepath.Join(dir, "content", def)); err != nil {
				t.Errorf("%s: %v", spec.Name, err)
			}
		}
		data, err := os.ReadFile(filepath.Join(dir, spec.Name+".replay"))
		if err != nil {
			t.Fatal(err)
		}
		if _, err := game.ParseReplay(data); err != nil {
			t.Errorf("%s: %v", spec.Name, err)
		}
	}
}

func TestPlay_AMatchThatCannotStartFails(t *testing.T) {
	spec := specs(t)[0]
	spec.Stage = "stages/none.def"
	err := Play(spec, func(*game.Flow, bool) {}, func() {})
	if err == nil || !strings.Contains(err.Error(), spec.Name+": no match") {
		t.Errorf("error %v, want the match that did not start named", err)
	}
}

func TestPlay_ARecordingThatEndsBeforeTheRoundsAskedFails(t *testing.T) {
	spec := specs(t)[0]
	head, ticks, err := scriptOf(spec)
	if err != nil {
		t.Fatal(err)
	}
	short := game.NewReplay(head, ticks[:600])
	err = playReplay(spec, short, plainTick, func(*game.Flow, bool) {}, func() {})
	want := spec.Name + ": 0 rounds played, want 5"
	if err == nil || !strings.Contains(err.Error(), want) {
		t.Errorf("error %v, want %q", err, want)
	}
}

func TestRecording_EndsWithTheLastRoundAsked(t *testing.T) {
	spec := specs(t)[0]
	spec.Rounds = 2
	replay, err := Recording(spec)
	if err != nil {
		t.Fatal(err)
	}
	rounds, ended := 0, false
	f := game.NewFlow(spec.Content, nil, nil, game.DefaultLoader(spec.Content, "common"), nil)
	f.PlayReplay(replay)
	for f.Screen == game.ScreenMatch {
		f.Tick([2]input.TickInput{})
		if f.Screen != game.ScreenMatch {
			break
		}
		now := f.Match.RoundEnded()
		if now && !ended {
			rounds++
		}
		ended = now
	}
	if rounds != 2 {
		t.Fatalf("%d rounds played, want the 2 asked", rounds)
	}
}
