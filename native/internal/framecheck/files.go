package framecheck

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/openkakutou/game/native/internal/game"
)

// Recording is the replay of the first s.Rounds rounds of the match: its inputs end with the last of them.
func Recording(s Spec) (*game.Replay, error) {
	head, ticks, err := scriptOf(s)
	if err != nil {
		return nil, err
	}
	used := 0
	frame := func(f *game.Flow, _ bool) { used = f.ReplayTicks() }
	err = playReplay(s, game.NewReplay(head, ticks), plainTick, frame, func() {})
	if err != nil {
		return nil, err
	}
	return game.NewReplay(head, ticks[:used]), nil
}

// MatchesFile is the file of WriteFiles that names the matches, one a line: the programs that play them
// elsewhere read the names there, so that the list is written once.
const MatchesFile = "matches.txt"

// WriteFiles writes into dir what plays the matches elsewhere than in this package: content/, the files of
// the matches (the sprite files with their pictures, the 3D stage), for each match its name.replay, which
// ends with the round rounds, and MatchesFile.
func WriteFiles(dir string, rounds int) error {
	all, err := Specs()
	if err != nil {
		return err
	}
	if err := writeTree(all[0].Content, filepath.Join(dir, "content")); err != nil {
		return err
	}
	if err := writeTree(os.DirFS(stage3dDir), filepath.Join(dir, "content", "stages")); err != nil {
		return err
	}
	var names strings.Builder
	for _, spec := range all {
		names.WriteString(spec.Name + "\n")
		spec.Rounds = rounds
		replay, err := Recording(spec)
		if err != nil {
			return err
		}
		data, err := game.EncodeReplay(replay)
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(dir, spec.Name+".replay"), data, 0o644); err != nil {
			return err
		}
	}
	return os.WriteFile(filepath.Join(dir, MatchesFile), []byte(names.String()), 0o644)
}

// writeTree copies every file of from into the folder to.
func writeTree(from fs.FS, to string) error {
	return fs.WalkDir(from, ".", func(name string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		data, err := fs.ReadFile(from, name)
		if err != nil {
			return err
		}
		file := filepath.Join(to, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
			return err
		}
		return os.WriteFile(file, data, 0o644)
	})
}
