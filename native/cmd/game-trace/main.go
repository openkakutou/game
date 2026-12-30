// Command game-trace records and compares the game's differential traces
// against Ikemen GO (docs/differential.md):
//
//	game-trace extract -in STDOUT -out FILE [-frames N]
//	game-trace compare [-content DIR] [-update-baseline [-allow-lower]] MATCHDIR...
//	game-trace sound -match MATCHDIR [-content DIR] -raw FILE -stdout FILE < STDOUT
//	game-trace compare-sound [-content DIR] [-common DIR] MATCHDIR...
//	game-trace keep-sounds [-content DIR] MATCHDIR...
//	game-trace fight -match MATCHDIR [-seed N] [-content DIR]
//
// and, for the side-by-side videos (docs/fidelity-videos.md):
//
//	game-trace replay -match MATCHDIR -out FILE
//	game-trace video-frames -ikemen-out F -ikemen-shots GLOB -game-out F -game-shots GLOB -max N -dir DIR
//	game-trace compare-pictures FRAMESDIR
//	game-trace video-text -match MATCHDIR [-content DIR] -ikemen DIR -frames N -dir DIR
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"

	enginediff "github.com/openkakutou/engine/v2/differential"

	"github.com/openkakutou/game/native/internal/differential"
)

var errUsage = errors.New("usage")

const usage = `usage:
  game-trace extract -in STDOUT -out FILE [-frames N]
  game-trace compare [-content DIR] [-update-baseline [-allow-lower]] MATCHDIR...
  game-trace sound -match MATCHDIR [-content DIR] -raw FILE -stdout FILE < STDOUT
  game-trace compare-sound [-content DIR] [-common DIR] MATCHDIR...
  game-trace keep-sounds [-content DIR] MATCHDIR...
  game-trace fight -match MATCHDIR [-seed N] [-content DIR]
  game-trace replay -match MATCHDIR -out FILE
  game-trace video-frames -ikemen-out F -ikemen-shots GLOB -game-out F -game-shots GLOB -max N -dir DIR
  game-trace compare-pictures FRAMESDIR
  game-trace video-text -match MATCHDIR [-content DIR] -ikemen DIR -frames N -dir DIR`

func main() {
	err := run(os.Args[1:], os.Stdin, os.Stdout)
	if err == nil {
		return
	}
	fmt.Fprintln(os.Stderr, "game-trace:", err)
	if errors.Is(err, errUsage) {
		fmt.Fprintln(os.Stderr, usage)
		os.Exit(2)
	}
	os.Exit(1)
}

func run(args []string, stdin io.Reader, stdout io.Writer) error {
	if len(args) == 0 {
		return fmt.Errorf("%w: no command", errUsage)
	}
	switch args[0] {
	case "extract":
		return runExtract(args[1:])
	case "compare":
		return runCompare(args[1:], stdout)
	case "sound":
		return runSound(args[1:], stdin)
	case "compare-sound":
		return runCompareSound(args[1:], stdout)
	case "keep-sounds":
		return runKeepSounds(args[1:], stdout)
	case "fight":
		return runFight(args[1:])
	case "replay":
		return runReplay(args[1:])
	case "video-frames":
		return runVideoFrames(args[1:], stdout)
	case "compare-pictures":
		return runComparePictures(args[1:], stdout)
	case "video-text":
		return runVideoText(args[1:], stdout)
	}
	return fmt.Errorf("%w: unknown command %q", errUsage, args[0])
}

func newFlags(name string) *flag.FlagSet {
	flags := flag.NewFlagSet(name, flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	return flags
}

// runExtract turns Ikemen GO's standard output into a trace; with -frames it
// fails unless the output holds exactly that many frames.
func runExtract(args []string) error {
	flags := newFlags("extract")
	in := flags.String("in", "", "Ikemen GO's standard output")
	out := flags.String("out", "", "the trace to write (ikemen.jsonl)")
	want := flags.Int("frames", 0, "the number of frames the output must hold (0: any)")
	if err := flags.Parse(args); err != nil {
		return fmt.Errorf("%w: %v", errUsage, err)
	}
	if *in == "" || *out == "" {
		return fmt.Errorf("%w: extract needs -in and -out", errUsage)
	}
	src, err := os.Open(*in)
	if err != nil {
		return err
	}
	defer src.Close()
	frames, err := differential.ParseStdout(src)
	if err != nil {
		return fmt.Errorf("%s: %w", *in, err)
	}
	if *want != 0 && len(frames) != *want {
		return fmt.Errorf("%s holds %d frames, the script has %d", *in, len(frames), *want)
	}
	dst, err := os.Create(*out)
	if err != nil {
		return err
	}
	if err := differential.WriteTrace(dst, frames); err != nil {
		dst.Close()
		return err
	}
	return dst.Close()
}

// runCompare prints each match's report line; with -update-baseline it
// writes the figures to baseline.json, refusing to lower one unless
// -allow-lower is given.
func runCompare(args []string, stdout io.Writer) error {
	flags := newFlags("compare")
	content := flags.String("content", filepath.Join("testdata", "reference"), "folder holding chars/, stages/ and common/")
	update := flags.Bool("update-baseline", false, "write each match's figures to its baseline.json")
	allowLower := flags.Bool("allow-lower", false, "with -update-baseline: accept a figure lower than the baseline's")
	if err := flags.Parse(args); err != nil {
		return fmt.Errorf("%w: %v", errUsage, err)
	}
	if flags.NArg() == 0 {
		return fmt.Errorf("%w: compare needs at least one match folder", errUsage)
	}
	for _, dir := range flags.Args() {
		res, err := differential.CompareMatch(dir, os.DirFS(*content))
		if err != nil {
			return err
		}
		fmt.Fprintf(stdout, "%s: %s\n", filepath.Base(dir), differential.Report(res))
		if *update {
			if err := updateBaseline(dir, res, *allowLower); err != nil {
				return err
			}
		}
	}
	return nil
}

func updateBaseline(dir string, res enginediff.Result, allowLower bool) error {
	next := enginediff.Baseline{IdenticalFrames: res.IdenticalFrames, MatchingFrames: res.MatchingFrames}
	current, ok, err := enginediff.ReadBaseline(dir)
	if err != nil {
		return err
	}
	lowers := ok && (next.IdenticalFrames < current.IdenticalFrames || next.MatchingFrames < current.MatchingFrames)
	if lowers && !allowLower {
		return fmt.Errorf("%s: the baseline would go down from %+v to %+v: a regression? if it is meant, add -allow-lower", dir, current, next)
	}
	return enginediff.WriteBaseline(dir, next)
}
