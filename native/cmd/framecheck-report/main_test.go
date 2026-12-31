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

// writeWebTimes is the file of a browser run: frames and waits for the card of 4 frames, and the gaps between the
// animation frames of a page left to its own clock.
func writeWebTimes(t *testing.T, gaps string) string {
	t.Helper()
	file := filepath.Join(t.TempDir(), "times.json")
	data := `{"renderer":"AMD Radeon Vega","browser":"Chromium 151","frames_ms":[5,5,30,5],"wait_ms":[1,2,3,2],"animation_gaps_ms":` + gaps + `}`
	if err := os.WriteFile(file, []byte(data), 0o644); err != nil {
		t.Fatal(err)
	}
	return file
}

func TestRowOf_TheBrowserIsJudgedOnMissedAnimationFramesNotOnFrameTimes(t *testing.T) {
	// A frame of 30 ms is shown but not judged: no animation frame was missed.
	row, verdict, err := rowOf("brakk-brakk web", writeWebTimes(t, "[16.7,16.6,16.7,16.7]"))
	if err != nil || verdict != "" {
		t.Fatalf("verdict %q, error %v", verdict, err)
	}
	for _, want := range []string{"| 1 of 4 (25.0 %) |", "| 2.00 |", "| 0 of 4 (0.0 %) |"} {
		if !strings.Contains(row, want) {
			t.Errorf("row %q lacks %q", row, want)
		}
	}
}

func TestRowOf_TheBrowserFailsNamingTheMissedAnimationFrames(t *testing.T) {
	_, verdict, err := rowOf("brakk-brakk web", writeWebTimes(t, "[16.7,50,16.7,16.7]"))
	if err != nil {
		t.Fatal(err)
	}
	want := "brakk-brakk web: 2 of 6 display periods of 60 Hz had no animation frame (33.3 %), over the 2 % allowed"
	if verdict != want {
		t.Errorf("verdict %q, want %q", verdict, want)
	}
}

func TestRowOf_ABrowserRunWithoutAnimationFramesFails(t *testing.T) {
	_, verdict, err := rowOf("brakk-brakk web", writeWebTimes(t, "[]"))
	if err != nil {
		t.Fatal(err)
	}
	if want := "brakk-brakk web: no animation frame after the first round"; verdict != want {
		t.Errorf("verdict %q, want %q", verdict, want)
	}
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
