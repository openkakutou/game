package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"

	enginediff "github.com/openkakutou/engine/v2/differential"

	"github.com/openkakutou/game/native/internal/differential"
	"github.com/openkakutou/game/native/internal/game"
)

// runCompareSound prints where each match is not as loud as its recording of Ikemen GO.
func runCompareSound(args []string, stdout io.Writer) error {
	flags := newFlags("compare-sound")
	content := flags.String("content", filepath.Join("testdata", "reference"), "folder holding chars/, stages/ and common/")
	commonDir := flags.String("common", "", "folder holding common/common.snd, fight.snd and gofx.snd, the sounds of Ikemen GO, of its lifebar and of its GO effects (none: they are not compared)")
	if err := flags.Parse(args); err != nil {
		return fmt.Errorf("%w: %v", errUsage, err)
	}
	if flags.NArg() == 0 {
		return fmt.Errorf("%w: compare-sound needs at least one match folder", errUsage)
	}
	var files differential.SoundFiles
	if *commonDir != "" {
		dir := os.DirFS(*commonDir)
		files = differential.SoundFiles{Common: game.NewCommonSounds(dir), Lifebar: game.NewSoundFile(dir, "fight.snd"), GoFx: game.NewSoundFile(dir, "gofx.snd")}
	}
	for _, dir := range flags.Args() {
		gaps, compared, err := compareSound(dir, *content, files)
		if err != nil {
			return fmt.Errorf("%s: %w", dir, err)
		}
		fmt.Fprintf(stdout, "%s: %d windows with a sound compared, %d apart\n", filepath.Base(dir), compared, len(gaps))
		for _, gap := range gaps {
			fmt.Fprintf(stdout, "  %s\n", gap)
		}
	}
	return nil
}

func compareSound(dir, content string, files differential.SoundFiles) ([]differential.LevelGap, int, error) {
	f, err := os.Open(filepath.Join(dir, "ikemen-sound.txt"))
	if err != nil {
		return nil, 0, err
	}
	defer f.Close()
	recorded, err := differential.ReadLevels(f)
	if err != nil {
		return nil, 0, err
	}
	m, err := enginediff.LoadMatch(dir)
	if err != nil {
		return nil, 0, err
	}
	ours, err := differential.SoundLevels(m, os.DirFS(content), files)
	if err != nil {
		return nil, 0, err
	}
	gaps, compared := differential.CompareLevels(ours, recorded)
	return gaps, compared, nil
}
