package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	enginediff "github.com/openkakutou/engine/v2/differential"
)

const (
	matchDir     = "../../testdata/differential/kfm-mirror"
	referenceDir = "../../testdata/reference"
)

// copyMatch copies the recorded kfm mirror to a temporary folder.
func copyMatch(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	for _, name := range []string{"match.json", "inputs.txt", "ikemen.jsonl", "baseline.json"} {
		raw, err := os.ReadFile(filepath.Join(matchDir, name))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name), raw, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func TestCompare_PrintsTheReportLine(t *testing.T) {
	var out strings.Builder

	err := run([]string{"compare", "-content", referenceDir, copyMatch(t)}, &out)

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

	err := run([]string{"compare", "-content", referenceDir, "-update-baseline", dir}, &out)

	if err == nil || !strings.Contains(err.Error(), "-allow-lower") {
		t.Fatalf("error %v, want a refusal naming -allow-lower", err)
	}
	if b, _, _ := enginediff.ReadBaseline(dir); b != higher {
		t.Fatalf("baseline %+v changed after a refusal", b)
	}

	err = run([]string{"compare", "-content", referenceDir, "-update-baseline", "-allow-lower", dir}, &out)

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

	if err := run([]string{"extract", "-in", in, "-out", out, "-frames", "2"}, nil); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	if lines := strings.Count(string(raw), "\n"); lines != 2 {
		t.Fatalf("trace has %d lines, want 2", lines)
	}

	err = run([]string{"extract", "-in", in, "-out", out, "-frames", "3"}, nil)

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
			if err := run(args, nil); !errors.Is(err, errUsage) {
				t.Fatalf("error %v, want a usage error", err)
			}
		})
	}
}
