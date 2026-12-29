package main

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/png"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	enginediff "github.com/openkakutou/engine/v2/differential"

	"github.com/openkakutou/game/native/internal/game"
)

const (
	matchDir = "../../testdata/differential/kfm-mirror"
	// divergingDir is a recorded match the game matches to the end; copyMatch
	// changes a life in its tick 208, for the tests of a divergence.
	divergingDir = "../../testdata/differential/kfm_zss-mirror"
	referenceDir = "../../testdata/reference"
)

// copyMatch copies the recorded kfm_zss mirror to a temporary folder, with a life of its tick 208 changed so that the game diverges there (207 frames identical).
func copyMatch(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	for _, name := range []string{"match.json", "inputs.txt", "ikemen.jsonl", "baseline.json"} {
		raw, err := os.ReadFile(filepath.Join(divergingDir, name))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name), raw, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	// The recorded match is now matched to the end: make the recording say
	// another life at tick 208, as an engine that differs would play it.
	path := filepath.Join(dir, "ikemen.jsonl")
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(string(raw), "\n")
	if !strings.Contains(lines[207], `"life":1000`) {
		t.Fatalf("setup: line 208 of the recording has no life of 1000: %s", lines[207])
	}
	lines[207] = strings.Replace(lines[207], `"life":1000`, `"life":999`, 1)
	if err := os.WriteFile(path, []byte(strings.Join(lines, "\n")), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "baseline.json"), []byte(`{"identicalFrames":207,"matchingFrames":207}`), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestCompare_PrintsTheReportLine(t *testing.T) {
	var out strings.Builder

	err := run([]string{"compare", "-content", referenceDir, copyMatch(t)}, nil, &out)

	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "frames identical before the first divergence") {
		t.Fatalf("output %q has no report line", out.String())
	}
}

func TestCompare_RefusesToLowerABaselineUnlessAllowed(t *testing.T) {
	dir := copyMatch(t)
	higher := enginediff.Baseline{IdenticalFrames: 1000, MatchingFrames: 1000}
	if err := enginediff.WriteBaseline(dir, higher); err != nil {
		t.Fatal(err)
	}
	var out strings.Builder

	err := run([]string{"compare", "-content", referenceDir, "-update-baseline", dir}, nil, &out)

	if err == nil || !strings.Contains(err.Error(), "-allow-lower") {
		t.Fatalf("error %v, want a refusal naming -allow-lower", err)
	}
	if b, _, _ := enginediff.ReadBaseline(dir); b != higher {
		t.Fatalf("baseline %+v changed after a refusal", b)
	}

	err = run([]string{"compare", "-content", referenceDir, "-update-baseline", "-allow-lower", dir}, nil, &out)

	if err != nil {
		t.Fatal(err)
	}
	if b, _, _ := enginediff.ReadBaseline(dir); b.IdenticalFrames >= higher.IdenticalFrames {
		t.Fatalf("baseline %+v not lowered with -allow-lower", b)
	}
}

func TestExtract_WritesTheTrace(t *testing.T) {
	dir := t.TempDir()
	in := filepath.Join(dir, "stdout")
	stdout := "Using OpenGL\nIKEMEN_DUMP:{\"t\":1,\"tr\":5940}\nIKEMEN_DUMP:{\"t\":2,\"tr\":5940}\n"
	if err := os.WriteFile(in, []byte(stdout), 0o644); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(dir, "ikemen.jsonl")

	if err := run([]string{"extract", "-in", in, "-out", out, "-frames", "2"}, nil, nil); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	if lines := strings.Count(string(raw), "\n"); lines != 2 {
		t.Fatalf("trace has %d lines, want 2", lines)
	}

	err = run([]string{"extract", "-in", in, "-out", out, "-frames", "3"}, nil, nil)

	if err == nil || !strings.Contains(err.Error(), "holds 2 frames, the script has 3") {
		t.Fatalf("error %v, want a frame count mismatch", err)
	}
}

func TestRun_UsageErrors(t *testing.T) {
	for name, args := range map[string][]string{
		"no command":       nil,
		"unknown command":  {"record"},
		"extract without":  {"extract", "-out", "x"},
		"compare no match": {"compare"},
		"unknown flag":     {"compare", "-nope", "x"},
	} {
		t.Run(name, func(t *testing.T) {
			if err := run(args, nil, nil); !errors.Is(err, errUsage) {
				t.Fatalf("error %v, want a usage error", err)
			}
		})
	}
}

func TestReplay_WritesTheGamesReplayOfTheMatch(t *testing.T) {
	out := filepath.Join(t.TempDir(), "match.replay")

	err := run([]string{"replay", "-match", matchDir, "-content", referenceDir, "-out", out}, nil, io.Discard)

	if err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	r, err := game.ParseReplay(raw)
	if err != nil {
		t.Fatal(err)
	}
	if r.Stage != "stages/stage0.def" || r.Sides[1].Characters[0] != "chars/kfm/kfm.def" || r.Setup.Seed != 1234 {
		t.Errorf("replay %+v, want kfm-mirror's stage, characters and seed", r)
	}
}

// pngOf is a PNG whose pixel tells its tick.
func pngOf(t *testing.T, tick int) []byte {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, 1, 1))
	img.Pix[0] = uint8(tick)
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// shotsOf writes the output and the images of a run that shot the ticks.
func shotsOf(t *testing.T, dir, imagePattern string, ticks ...int) (stdout, glob string) {
	t.Helper()
	var sb strings.Builder
	for i, tick := range ticks {
		fmt.Fprintf(&sb, "OKSHOT %d\n", tick)
		if err := os.WriteFile(filepath.Join(dir, fmt.Sprintf(imagePattern, i)), pngOf(t, tick), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	stdout = filepath.Join(dir, "stdout")
	if err := os.WriteFile(stdout, []byte(sb.String()), 0o644); err != nil {
		t.Fatal(err)
	}
	return stdout, filepath.Join(dir, strings.Replace(imagePattern, "%03d", "*", 1))
}

func TestVideoFrames_NumbersEachSidesImagesByTick(t *testing.T) {
	ikemenDir, gameDir, out := t.TempDir(), t.TempDir(), t.TempDir()
	// Ikemen GO skipped tick 3 and lost its last image; the game shot 1 to 5.
	ikemenOut, ikemenGlob := shotsOf(t, ikemenDir, "Ikemen_GO%03d.png", 1, 2, 4, 5)
	if err := os.Remove(filepath.Join(ikemenDir, "Ikemen_GO003.png")); err != nil {
		t.Fatal(err)
	}
	gameOut, gameGlob := shotsOf(t, gameDir, "tick-%03d.png", 1, 2, 3, 4, 5)
	var stdout strings.Builder

	err := run([]string{"video-frames", "-ikemen-out", ikemenOut, "-ikemen-shots", ikemenGlob, "-game-out", gameOut, "-game-shots", gameGlob, "-max", "999", "-dir", out}, nil, &stdout)

	if err != nil {
		t.Fatal(err)
	}
	if stdout.String() != "frames=5\n" {
		t.Errorf("output %q, want frames=5", stdout.String())
	}
	want := map[string]string{
		"ikemen/0001.png": string(pngOf(t, 1)), "ikemen/0002.png": string(pngOf(t, 2)), "ikemen/0003.png": string(pngOf(t, 2)),
		"ikemen/0004.png": string(pngOf(t, 4)), "ikemen/0005.png": string(pngOf(t, 4)),
		"okgame/0003.png": string(pngOf(t, 3)), "okgame/0005.png": string(pngOf(t, 5)),
	}
	for name, content := range want {
		raw, err := os.ReadFile(filepath.Join(out, name))
		if err != nil || string(raw) != content {
			t.Errorf("%s = %q (%v), want %q", name, raw, err, content)
		}
	}
}

func TestVideoFrames_StopsAtTheMaximum(t *testing.T) {
	ikemenDir, gameDir, out := t.TempDir(), t.TempDir(), t.TempDir()
	ikemenOut, ikemenGlob := shotsOf(t, ikemenDir, "Ikemen_GO%03d.png", 1, 2, 3)
	gameOut, gameGlob := shotsOf(t, gameDir, "tick-%03d.png", 1, 2, 3)
	var stdout strings.Builder

	err := run([]string{"video-frames", "-ikemen-out", ikemenOut, "-ikemen-shots", ikemenGlob, "-game-out", gameOut, "-game-shots", gameGlob, "-max", "2", "-dir", out}, nil, &stdout)

	if err != nil || stdout.String() != "frames=2\n" {
		t.Fatalf("(%q, %v), want frames=2", stdout.String(), err)
	}
	if _, err := os.Stat(filepath.Join(out, "okgame", "0003.png")); err == nil {
		t.Error("a third frame was made past the maximum")
	}
}

func TestVideoFrames_FailsWhenImagesAreMissing(t *testing.T) {
	ikemenDir, gameDir, out := t.TempDir(), t.TempDir(), t.TempDir()
	ikemenOut, _ := shotsOf(t, ikemenDir, "Ikemen_GO%03d.png", 1, 2, 3)
	gameOut, gameGlob := shotsOf(t, gameDir, "tick-%03d.png", 1, 2, 3)

	err := run([]string{"video-frames", "-ikemen-out", ikemenOut, "-ikemen-shots", filepath.Join(ikemenDir, "none*.png"), "-game-out", gameOut, "-game-shots", gameGlob, "-max", "999", "-dir", out}, nil, io.Discard)

	if err == nil || !strings.Contains(err.Error(), "no image") {
		t.Errorf("error %v, want one saying there is no image", err)
	}
}

func TestVideoText_WritesTheFrameTextsAndTheCaptions(t *testing.T) {
	ikemen, out := t.TempDir(), t.TempDir()
	if err := os.MkdirAll(filepath.Join(ikemen, "data"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(ikemen, "data", "fight.def"), []byte("[Info]\nauthor = Ohmga Shironeko\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	var stdout strings.Builder

	err := run([]string{"video-text", "-match", copyMatch(t), "-content", referenceDir, "-ikemen", ikemen, "-frames", "999", "-dir", out}, nil, &stdout)

	if err != nil {
		t.Fatal(err)
	}
	if stdout.String() != "identical=207\n" {
		t.Errorf("output %q, want identical=207", stdout.String())
	}
	for name, want := range map[string]string{
		"same.txt":     "frames 1-207 identical",
		"diverged.txt": "diverged at frame 208",
		"captions.txt": "- chars/kfm_zss/kfm_zss.def: author",
	} {
		raw, err := os.ReadFile(filepath.Join(out, name))
		if err != nil || !strings.Contains(string(raw), want) {
			t.Errorf("%s = %q (%v), want it to contain %q", name, raw, err, want)
		}
	}
}

func TestVideoText_NeedsABaseline(t *testing.T) {
	dir := copyMatch(t)
	if err := os.Remove(filepath.Join(dir, "baseline.json")); err != nil {
		t.Fatal(err)
	}

	err := run([]string{"video-text", "-match", dir, "-content", referenceDir, "-ikemen", t.TempDir(), "-frames", "9", "-dir", t.TempDir()}, nil, io.Discard)

	if err == nil || !strings.Contains(err.Error(), "baseline") {
		t.Errorf("error %v, want one naming the baseline", err)
	}
}

func TestVideoText_AVideoShorterThanTheIdenticalRunIsIdenticalThroughout(t *testing.T) {
	ikemen, out := t.TempDir(), t.TempDir()
	if err := os.MkdirAll(filepath.Join(ikemen, "data"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(ikemen, "data", "fight.def"), []byte("[Info]\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	var stdout strings.Builder

	err := run([]string{"video-text", "-match", matchDir, "-content", referenceDir, "-ikemen", ikemen, "-frames", "50", "-dir", out}, nil, &stdout)

	if err != nil || stdout.String() != "identical=50\n" {
		t.Fatalf("(%q, %v), want identical=50", stdout.String(), err)
	}
	if raw, _ := os.ReadFile(filepath.Join(out, "diverged.txt")); len(raw) != 0 {
		t.Errorf("diverged.txt = %q, want it empty", raw)
	}
}
