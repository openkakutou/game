package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	enginediff "github.com/openkakutou/engine/v2/differential"

	"github.com/openkakutou/game/native/internal/differential"
)

// runSound writes how loud each tick of a match is in Ikemen GO (ikemen-sound.txt), from its standard output, read as
// it comes, and from the samples it put out.
func runSound(args []string, stdin io.Reader) error {
	flags := newFlags("sound")
	dir := flags.String("match", "", "the match's folder")
	content := flags.String("content", "testdata/reference", "the characters and stages")
	raw := flags.String("raw", "", "the samples Ikemen GO writes")
	copied := flags.String("stdout", "", "where to copy the standard output")
	if err := flags.Parse(args); err != nil {
		return fmt.Errorf("%w: %v", errUsage, err)
	}
	if *dir == "" || *raw == "" || *copied == "" {
		return fmt.Errorf("%w: sound needs -match, -raw and -stdout", errUsage)
	}
	stdout, err := os.Create(*copied)
	if err != nil {
		return err
	}
	defer stdout.Close()
	times, err := differential.ReadTickTimes(stdin, stdout, time.Now)
	if err != nil {
		return err
	}
	match, err := enginediff.LoadMatch(*dir)
	if err != nil {
		return err
	}
	ours, err := differential.SoundLevels(match, os.DirFS(*content), differential.SoundFiles{})
	if err != nil {
		return err
	}
	samples, err := os.ReadFile(*raw)
	if err != nil {
		return err
	}
	levels, err := differential.RecordedLevels(samples, times, ours)
	if err != nil {
		return err
	}
	out, err := os.Create(filepath.Join(*dir, "ikemen-sound.txt"))
	if err != nil {
		return err
	}
	if err := differential.WriteLevels(out, levels); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}
