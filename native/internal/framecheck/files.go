package framecheck

import (
	"io/fs"
	"os"
	"path/filepath"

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
	err = playReplay(s, game.NewReplay(head, ticks), plainSteps().tick, frame, func() {})
	if err != nil {
		return nil, err
	}
	return game.NewReplay(head, ticks[:used]), nil
}

// WriteFiles writes into dir what plays the matches elsewhere than in this package: content/, the files of
// the matches (the sprite files with their pictures, the 3D stage), and for each match its name.replay, which
// ends with the round rounds.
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
	for _, spec := range all {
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
	return nil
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
