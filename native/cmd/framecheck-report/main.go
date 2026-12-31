// Command framecheck-report judges the frame times of the matches on the reference machine and writes the table
// of the release's checks (docs/testing.md). Each argument is label=file, the file being what the native
// program's -benchout or the browser check wrote (game.Times). A native run is judged on the share of its frames over
// 16.6 ms, a browser run on the share of 60 Hz animation frames it missed (decision 212).
//
//	go run ./cmd/framecheck-report -out table.md "brakk-brakk native=a.json" ...
//
// With -renderer NAME it only says whether NAME is a graphics card: it exits 1, naming it, for a software
// renderer, which is how the scripts refuse one before their long runs.
package main

import (
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/openkakutou/game/native/internal/game"
)

// softwareRenderers are the names (in lower case) of the renderers that draw on the processor.
var softwareRenderers = []string{"llvmpipe", "softpipe", "swiftshader"}

// checkRenderer is an error when renderer is no graphics card: a software renderer, or no name at all.
func checkRenderer(renderer string) error {
	if renderer == "" {
		return fmt.Errorf("no renderer named")
	}
	for _, software := range softwareRenderers {
		if strings.Contains(strings.ToLower(renderer), software) {
			return fmt.Errorf("%q is a software renderer: its times say nothing of a graphics card, run this on the reference machine with a real GPU", renderer)
		}
	}
	return nil
}

func main() {
	out := flag.String("out", "", "the file the table is written to, besides the output")
	machine := flag.String("machine", "", "the machine, its load and the versions, written under the table")
	renderer := flag.String("renderer", "", "only check that this renderer is a graphics card")
	flag.Parse()
	asked := false
	flag.Visit(func(f *flag.Flag) { asked = asked || f.Name == "renderer" })
	if asked {
		if err := checkRenderer(*renderer); err != nil {
			fmt.Fprintln(os.Stderr, "framecheck-report:", err)
			os.Exit(1)
		}
		return
	}
	table := []string{
		"| match | platform | fps | mean ms | p50 ms | p95 ms | p99 ms | max ms | over 16.6 ms | wait for the card, mean ms | missed 60 Hz frames | renderer |",
		"|---|---|---|---|---|---|---|---|---|---|---|---|",
	}
	var verdicts []string
	for _, arg := range flag.Args() {
		label, file, ok := strings.Cut(arg, "=")
		if !ok {
			fmt.Fprintln(os.Stderr, "framecheck-report: want label=file, got", arg)
			os.Exit(2)
		}
		row, verdict, err := rowOf(label, file)
		if err != nil {
			fmt.Fprintln(os.Stderr, "framecheck-report:", err)
			os.Exit(1)
		}
		table = append(table, row)
		if verdict != "" {
			verdicts = append(verdicts, verdict)
		}
	}
	text := strings.Join(table, "\n") + "\n"
	if *machine != "" {
		text += "\n" + *machine + "\n"
	}
	fmt.Print(text)
	if *out != "" {
		if err := os.WriteFile(*out, []byte(text), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, "framecheck-report:", err)
			os.Exit(1)
		}
	}
	for _, v := range verdicts {
		fmt.Fprintln(os.Stderr, v)
	}
	if len(verdicts) > 0 {
		os.Exit(1)
	}
}

// rowOf is the table row of the frames in file, and what is wrong with them.
func rowOf(label, file string) (row, verdict string, err error) {
	data, err := os.ReadFile(file)
	if err != nil {
		return "", "", err
	}
	times, err := game.ParseTimes(data)
	if err != nil {
		return "", "", fmt.Errorf("%s: %w", file, err)
	}
	if err := checkRenderer(times.Renderer); err != nil {
		return "", "", fmt.Errorf("%s: %w", label, err)
	}
	var frames game.FrameTimes
	for _, m := range times.FramesMS {
		frames.Add(time.Duration(m * float64(time.Millisecond)))
	}
	s := frames.Stats()
	match, platform, _ := strings.Cut(label, " ")
	wait := "-"
	missedCell := "-"
	verdict = s.Verdict(label)
	if times.Browser != "" {
		wait = fmt.Sprintf("%.2f", mean(times.WaitMS))
		missed := game.MissedFrames(times.AnimationGapsMS)
		missedCell = fmt.Sprintf("%d of %d (%.1f %%)", missed.Missed, missed.Periods, 100*missed.Share)
		// The player sees the animation frames that come, not the time each one took: a browser run is judged on those.
		verdict = missed.Verdict(label)
	}
	row = fmt.Sprintf("| %s | %s | %.1f | %.2f | %.2f | %.2f | %.2f | %.2f | %d of %d (%.1f %%) | %s | %s | %s |",
		match, platform, s.FPS, s.MeanMS, s.P50MS, s.P95MS, s.P99MS, s.MaxMS, s.Over, s.Frames, 100*s.OverShare, wait, missedCell, times.Renderer)
	return row, verdict, nil
}

// mean is the mean of values, 0 for none.
func mean(values []float64) float64 {
	if len(values) == 0 {
		return 0
	}
	total := 0.0
	for _, v := range values {
		total += v
	}
	return total / float64(len(values))
}
