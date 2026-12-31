package main

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func writeTimes(t *testing.T, renderer string, ms ...float64) string {
	t.Helper()
	file := filepath.Join(t.TempDir(), "times.json")
	frames := make([]string, len(ms))
	for i, m := range ms {
		frames[i] = strconv.FormatFloat(m, 'f', -1, 64)
	}
	data := `{"renderer":"` + renderer + `","frames_ms":[` + strings.Join(frames, ",") + `]}`
	if err := os.WriteFile(file, []byte(data), 0o644); err != nil {
		t.Fatal(err)
	}
	return file
}

func TestRowOf_RefusesASoftwareRenderer(t *testing.T) {
	for _, renderer := range []string{"llvmpipe (LLVM 15.0.7, 256 bits)", "Mesa softpipe", "ANGLE (Google, Vulkan 1.3.0 (SwiftShader Device (Subzero)), SwiftShader driver)"} {
		_, _, err := rowOf("brakk-brakk native", writeTimes(t, renderer, 5, 5))
		if err == nil || !strings.Contains(err.Error(), "software renderer") || !strings.Contains(err.Error(), renderer) {
			t.Errorf("%q: error %v, want the software renderer refused by name", renderer, err)
		}
	}
}

func TestRowOf_FastFramesOnARealGPUAreAccepted(t *testing.T) {
	row, verdict, err := rowOf("brakk-brakk native", writeTimes(t, "AMD Radeon Vega", 5, 5, 5, 5))
	if err != nil || verdict != "" {
		t.Fatalf("verdict %q, error %v", verdict, err)
	}
	if !strings.HasPrefix(row, "| brakk-brakk | native | 200.0 | 5.00 |") {
		t.Errorf("row %q", row)
	}
}

func TestRowOf_SlowFramesFailNamingHowManyWentOver(t *testing.T) {
	_, verdict, err := rowOf("kakou-kage-hall3d web", writeTimes(t, "AMD Radeon Vega", 5, 5, 20, 5))
	if err != nil {
		t.Fatal(err)
	}
	want := "kakou-kage-hall3d web: 1 of 4 frames after the first round took more than 16.6 ms (25.0 %), over the 2 % allowed"
	if verdict != want {
		t.Errorf("verdict %q, want %q", verdict, want)
	}
}

func TestRowOf_AFileWithNoFrameFails(t *testing.T) {
	_, verdict, err := rowOf("brakk-brakk web", writeTimes(t, "AMD Radeon Vega"))
	if err != nil {
		t.Fatal(err)
	}
	if want := "brakk-brakk web: no frame after the first round"; verdict != want {
		t.Errorf("verdict %q, want %q", verdict, want)
	}
}

func TestSoftwareRenderer_IsNamedByTheReport(t *testing.T) {
	for _, renderer := range []string{"llvmpipe (LLVM 15.0.7, 256 bits)", "Mesa softpipe", "ANGLE (SwiftShader driver)"} {
		if err := checkRenderer(renderer); err == nil || !strings.Contains(err.Error(), renderer) {
			t.Errorf("%q: error %v, want it refused by name", renderer, err)
		}
	}
	if err := checkRenderer("AMD Radeon Vega"); err != nil {
		t.Errorf("a graphics card: %v", err)
	}
	if err := checkRenderer(""); err == nil {
		t.Error("no renderer: accepted")
	}
}
