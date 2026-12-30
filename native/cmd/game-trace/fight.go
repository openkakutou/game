package main

import (
	"fmt"
	"os"
	"path/filepath"

	enginediff "github.com/openkakutou/engine/v2/differential"

	"github.com/openkakutou/game/native/internal/differential"
)

// runFight writes the inputs.txt of a match folder whose match.json is there: a whole fight, to the last KO.
func runFight(args []string) error {
	flags := newFlags("fight")
	dir := flags.String("match", "", "the match folder")
	seed := flags.Uint64("seed", 1, "the draw of the players' moves")
	content := flags.String("content", filepath.Join("testdata", "reference"), "folder holding chars/, stages/ and common/")
	if err := flags.Parse(args); err != nil {
		return fmt.Errorf("%w: %v", errUsage, err)
	}
	if *dir == "" {
		return fmt.Errorf("%w: fight needs -match", errUsage)
	}
	m, err := loadMatchWithoutScript(*dir)
	if err != nil {
		return err
	}
	text, err := differential.WriteFight(m, os.DirFS(*content), *seed)
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(*dir, "inputs.txt"), []byte(text), 0o644)
}

// loadMatchWithoutScript is the match of a folder whose inputs.txt is not written yet, or is to be replaced: LoadMatch
// reads one, so that a copy of the folder has it.
func loadMatchWithoutScript(dir string) (enginediff.Match, error) {
	settings, err := os.ReadFile(filepath.Join(dir, "match.json"))
	if err != nil {
		return enginediff.Match{}, err
	}
	folder, err := os.MkdirTemp("", "fight")
	if err != nil {
		return enginediff.Match{}, err
	}
	defer os.RemoveAll(folder)
	for name, text := range map[string][]byte{"match.json": settings, "inputs.txt": []byte("1 - -\n")} {
		if err := os.WriteFile(filepath.Join(folder, name), text, 0o600); err != nil {
			return enginediff.Match{}, err
		}
	}
	return enginediff.LoadMatch(folder)
}
