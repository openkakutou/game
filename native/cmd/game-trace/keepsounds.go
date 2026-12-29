package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	enginediff "github.com/openkakutou/engine/v2/differential"

	"github.com/openkakutou/game/native/internal/differential"
)

// runKeepSounds writes the list of the sounds of each match in its folder, the one the tests then ask for.
func runKeepSounds(args []string, stdout io.Writer) error {
	flags := newFlags("keep-sounds")
	content := flags.String("content", filepath.Join("testdata", "reference"), "folder holding chars/, stages/ and common/")
	if err := flags.Parse(args); err != nil {
		return fmt.Errorf("%w: %v", errUsage, err)
	}
	if flags.NArg() == 0 {
		return fmt.Errorf("%w: keep-sounds needs at least one match folder", errUsage)
	}
	for _, dir := range flags.Args() {
		m, err := enginediff.LoadMatch(dir)
		if err != nil {
			return err
		}
		lines, err := differential.SoundList(m, os.DirFS(*content))
		if err != nil {
			return fmt.Errorf("%s: %w", dir, err)
		}
		if err := os.WriteFile(filepath.Join(dir, differential.SoundListFile), []byte(strings.Join(lines, "\n")+"\n"), 0o644); err != nil {
			return err
		}
		fmt.Fprintf(stdout, "%s: %d lines\n", filepath.Base(dir), len(lines))
	}
	return nil
}
