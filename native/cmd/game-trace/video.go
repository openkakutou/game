package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"

	enginediff "github.com/openkakutou/engine/v2/differential"

	"github.com/openkakutou/game/native/internal/differential"
	"github.com/openkakutou/game/native/internal/fidelity"
	"github.com/openkakutou/game/native/internal/game"
)

// runReplay writes the game's replay of a match folder, which the game plays
// for the side-by-side video.
func runReplay(args []string) error {
	flags := newFlags("replay")
	match := flags.String("match", "", "the match folder")
	out := flags.String("out", "", "the replay file to write")
	content := flags.String("content", filepath.Join("testdata", "reference"), "folder holding chars/, stages/ and common/")
	if err := flags.Parse(args); err != nil {
		return fmt.Errorf("%w: %v", errUsage, err)
	}
	if *match == "" || *out == "" {
		return fmt.Errorf("%w: replay needs -match and -out", errUsage)
	}
	m, err := enginediff.LoadMatch(*match)
	if err != nil {
		return err
	}
	r, err := differential.ReplayOf(m, os.DirFS(*content))
	if err != nil {
		return err
	}
	data, err := game.EncodeReplay(r)
	if err != nil {
		return err
	}
	return os.WriteFile(*out, data, 0o644)
}

// runVideoFrames numbers each side's images by tick, as the folders
// ikemen/ and okgame/ of -dir hold them (0001.png...), and prints the
// number of frames of the video.
func runVideoFrames(args []string, stdout io.Writer) error {
	flags := newFlags("video-frames")
	ikemenOut := flags.String("ikemen-out", "", "Ikemen GO's standard output")
	ikemenShots := flags.String("ikemen-shots", "", "glob of Ikemen GO's images")
	gameOut := flags.String("game-out", "", "the game's standard output")
	gameShots := flags.String("game-shots", "", "glob of the game's images")
	limit := flags.Int("max", 0, "the most frames the video may have")
	dir := flags.String("dir", "", "the folder to write")
	if err := flags.Parse(args); err != nil {
		return fmt.Errorf("%w: %v", errUsage, err)
	}
	if *ikemenOut == "" || *ikemenShots == "" || *gameOut == "" || *gameShots == "" || *limit < 1 || *dir == "" {
		return fmt.Errorf("%w: video-frames needs -ikemen-out, -ikemen-shots, -game-out, -game-shots, -max and -dir", errUsage)
	}
	sides := []struct{ name, out, shots string }{{"ikemen", *ikemenOut, *ikemenShots}, {"okgame", *gameOut, *gameShots}}
	ticks := make([][]int, len(sides))
	files := make([][]string, len(sides))
	total := 0
	for i, side := range sides {
		var err error
		if ticks[i], files[i], err = readShots(side.out, side.shots); err != nil {
			return fmt.Errorf("%s: %w", side.name, err)
		}
		total = max(total, ticks[i][len(ticks[i])-1])
	}
	total = min(total, *limit)
	for i, side := range sides {
		frames, err := fidelity.Frames(ticks[i], files[i], total)
		if err != nil {
			return fmt.Errorf("%s: %w", side.name, err)
		}
		if err := linkFrames(filepath.Join(*dir, side.name), frames); err != nil {
			return err
		}
	}
	_, err := fmt.Fprintf(stdout, "frames=%d\n", total)
	return err
}

// readShots is the ticks a run printed and the images it wrote, in order.
func readShots(stdout, glob string) ([]int, []string, error) {
	f, err := os.Open(stdout)
	if err != nil {
		return nil, nil, err
	}
	defer f.Close()
	ticks, err := fidelity.ParseShots(f)
	if err != nil {
		return nil, nil, fmt.Errorf("%s: %w", stdout, err)
	}
	files, err := filepath.Glob(glob)
	if err != nil {
		return nil, nil, err
	}
	return ticks, fidelity.WithoutBrokenLast(files), nil
}

// linkFrames makes dir hold 0001.png... as links to the frames' files.
func linkFrames(dir string, frames []string) error {
	if err := os.RemoveAll(dir); err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	for i, file := range frames {
		abs, err := filepath.Abs(file)
		if err != nil {
			return err
		}
		absDir, err := filepath.Abs(dir)
		if err != nil {
			return err
		}
		target, err := filepath.Rel(absDir, abs)
		if err != nil {
			return err
		}
		if err := os.Symlink(target, filepath.Join(dir, fmt.Sprintf("%04d.png", i+1))); err != nil {
			return err
		}
	}
	return nil
}

// runVideoText writes the texts of the video into -dir: same.txt and
// diverged.txt (the frames' status, empty when there is none) and
// captions.txt, and prints identical=N, the frames of the video identical
// before the first divergence.
func runVideoText(args []string, stdout io.Writer) error {
	flags := newFlags("video-text")
	match := flags.String("match", "", "the match folder")
	content := flags.String("content", filepath.Join("testdata", "reference"), "folder holding chars/, stages/, common/ and PROVENANCE.md")
	ikemen := flags.String("ikemen", "", "the Ikemen GO folder (its data/fight.def is the lifebar)")
	frames := flags.Int("frames", 0, "the number of frames of the video")
	dir := flags.String("dir", "", "the folder to write")
	if err := flags.Parse(args); err != nil {
		return fmt.Errorf("%w: %v", errUsage, err)
	}
	if *match == "" || *ikemen == "" || *frames < 1 || *dir == "" {
		return fmt.Errorf("%w: video-text needs -match, -ikemen, -frames and -dir", errUsage)
	}
	m, err := enginediff.LoadMatch(*match)
	if err != nil {
		return err
	}
	baseline, ok, err := enginediff.ReadBaseline(*match)
	if err != nil {
		return err
	}
	if !ok {
		return fmt.Errorf("%s has no baseline.json: the frames identical before the first divergence come from it", *match)
	}
	same, diverged, err := fidelity.Overlay(baseline.IdenticalFrames, *frames)
	if err != nil {
		return err
	}
	provenance, err := os.ReadFile(filepath.Join(*content, "PROVENANCE.md"))
	if err != nil {
		return err
	}
	captions, err := fidelity.Captions(string(provenance), os.DirFS(*content), os.DirFS(*ikemen), m)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(*dir, 0o755); err != nil {
		return err
	}
	for name, text := range map[string]string{"same.txt": same, "diverged.txt": diverged, "captions.txt": captions} {
		if err := os.WriteFile(filepath.Join(*dir, name), []byte(text), 0o644); err != nil {
			return err
		}
	}
	_, err = fmt.Fprintf(stdout, "identical=%d\n", min(baseline.IdenticalFrames, *frames))
	return err
}
