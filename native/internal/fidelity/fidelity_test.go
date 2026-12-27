package fidelity

import (
	"bytes"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	enginediff "github.com/openkakutou/engine/v2/differential"
)

func TestParseShots_ReadsTheTicksOfTheShotLinesOnly(t *testing.T) {
	out := "IKEMEN_DUMP:{}\nOKSHOT 1\nsome log line\nOKSHOT 2\nOKSHOT 4\n"

	ticks, err := ParseShots(strings.NewReader(out))

	if err != nil {
		t.Fatal(err)
	}
	if want := []int{1, 2, 4}; !slices.Equal(ticks, want) {
		t.Errorf("ticks = %v, want %v", ticks, want)
	}
}

func TestParseShots_Errors(t *testing.T) {
	for name, out := range map[string]string{
		"no shot":                  "log\n",
		"a repeated tick":          "OKSHOT 2\nOKSHOT 2\n",
		"a tick going back":        "OKSHOT 3\nOKSHOT 2\n",
		"a tick that is no number": "OKSHOT two\n",
	} {
		if _, err := ParseShots(strings.NewReader(out)); err == nil {
			t.Errorf("%s: want an error", name)
		}
	}
}

func TestFrames_GivesEachTickItsImage(t *testing.T) {
	got, err := Frames([]int{1, 2, 3}, []string{"a", "b", "c"}, 3)

	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"a", "b", "c"}; !slices.Equal(got, want) {
		t.Errorf("frames = %v, want %v", got, want)
	}
}

func TestFrames_ATickWithNoImageRepeatsThePreviousOne(t *testing.T) {
	// Ticks 3 and 5 were not shot, and the match went on to tick 5.
	got, err := Frames([]int{1, 2, 4}, []string{"a", "b", "c"}, 5)

	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"a", "b", "b", "c", "c"}; !slices.Equal(got, want) {
		t.Errorf("frames = %v, want %v", got, want)
	}
}

func TestFrames_ShowsTheImageOfTick2AtTick1WhenTheFirstWasNotDrawn(t *testing.T) {
	got, err := Frames([]int{2, 3}, []string{"a", "b"}, 3)

	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"a", "a", "b"}; !slices.Equal(got, want) {
		t.Errorf("frames = %v, want %v", got, want)
	}
}

func TestFrames_TheLastShotMayBeLostWhenTheProgramExits(t *testing.T) {
	got, err := Frames([]int{1, 2, 3}, []string{"a", "b"}, 3)

	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"a", "b", "b"}; !slices.Equal(got, want) {
		t.Errorf("frames = %v, want %v", got, want)
	}
}

func TestFrames_TicksPastTheEndOfTheVideoAreLeftOut(t *testing.T) {
	got, err := Frames([]int{1, 2, 3}, []string{"a", "b", "c"}, 2)

	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"a", "b"}; !slices.Equal(got, want) {
		t.Errorf("frames = %v, want %v", got, want)
	}
}

func TestFrames_Errors(t *testing.T) {
	for name, c := range map[string]struct {
		ticks []int
		files []string
		total int
	}{
		"two images lost":        {[]int{1, 2, 3, 4}, []string{"a", "b"}, 4},
		"more images than shots": {[]int{1, 2}, []string{"a", "b", "c"}, 2},
		"no image for tick 2":    {[]int{3, 4}, []string{"a", "b"}, 4},
		"no tick":                {nil, nil, 3},
		"no frame to make":       {[]int{1}, []string{"a"}, 0},
	} {
		if _, err := Frames(c.ticks, c.files, c.total); err == nil {
			t.Errorf("%s: want an error", name)
		}
	}
}

func TestOverlay_SaysWhichFramesAreIdenticalAndWhereTheyDiverge(t *testing.T) {
	for name, c := range map[string]struct {
		identical, total int
		same, diverged   string
	}{
		"diverges after 95":        {95, 1015, "frames 1-95 identical", "diverged at frame 96"},
		"never diverges":           {1015, 1015, "frames 1-1015 identical", ""},
		"diverges at once":         {0, 1015, "", "diverged at frame 1"},
		"identical past the video": {1100, 999, "frames 1-999 identical", ""},
	} {
		same, diverged, err := Overlay(c.identical, c.total)
		if err != nil || same != c.same || diverged != c.diverged {
			t.Errorf("%s: (%q, %q, %v), want (%q, %q, nil)", name, same, diverged, err, c.same, c.diverged)
		}
	}
	if _, _, err := Overlay(-1, 10); err == nil {
		t.Error("a negative figure: want an error")
	}
	if _, _, err := Overlay(0, 0); err == nil {
		t.Error("a video of no frame: want an error")
	}
}

const provenance = `# Reference fixtures provenance

| path | sha256 | source | licence |
|---|---|---|---|
| chars/kfm/kfm.def | aa | Ikemen-GO-Screenpack @ c3d5059a chars/kfm/kfm.def | Elecbyte non-commercial terms (see readme.txt) |
| chars/luffy/luffy.def | bb | Some-Repo @ 1234abcd chars/luffy/luffy.def | CC BY 4.0 |
| stages/stage0.def | cc | Ikemen-GO-Screenpack @ c3d5059a stages/stage0.def | Elecbyte non-commercial terms (see Screenpack README) |
| LICENCE-ikemen-go.txt | dd | Ikemen-GO @ 54d4148a LICENCE.txt | MIT |
`

func content() fstest.MapFS {
	return fstest.MapFS{
		"chars/kfm/kfm.def":     {Data: []byte("[Info]\nname = \"Kung Fu Man\"\nauthor = \"Elecbyte\"         ;Character author name\n")},
		"chars/luffy/luffy.def": {Data: []byte("[Info]\nname = \"Luffy\"\n")},
		"stages/stage0.def":     {Data: []byte("[Notes]\nauthor = Someone Else\n[Info]\nauthor = \"Elecbyte\"\n")},
	}
}

var lifebar = fstest.MapFS{"data/fight.def": {Data: []byte("[Info]\nname = IKEMEN1\nauthor = Ohmga Shironeko    ;Motif author name\n")}}

func TestCaptions_CreditsEachFileWithItsAuthorSourceAndLicence(t *testing.T) {
	m := enginediff.Match{P1: "chars/kfm/kfm.def", P2: "chars/luffy/luffy.def", Stage: "stages/stage0.def"}

	got, err := Captions(provenance, content(), lifebar, m)

	if err != nil {
		t.Fatal(err)
	}
	want := `Characters
- chars/kfm/kfm.def: author Elecbyte; Ikemen-GO-Screenpack @ c3d5059a; Elecbyte non-commercial terms (see readme.txt)
- chars/luffy/luffy.def: author not stated; Some-Repo @ 1234abcd; CC BY 4.0
Stage
- stages/stage0.def: author Elecbyte; Ikemen-GO-Screenpack @ c3d5059a; Elecbyte non-commercial terms (see Screenpack README)
Lifebar
- Ikemen GO default lifebar: author Ohmga Shironeko; Ikemen GO, data/fight.def; MIT
`
	if got != want {
		t.Errorf("captions:\n%s\nwant:\n%s", got, want)
	}
}

func TestCaptions_AMirrorMatchListsTheCharacterOnce(t *testing.T) {
	m := enginediff.Match{P1: "chars/kfm/kfm.def", P2: "chars/kfm/kfm.def", Stage: "stages/stage0.def"}

	got, err := Captions(provenance, content(), lifebar, m)

	if err != nil {
		t.Fatal(err)
	}
	if n := strings.Count(got, "- chars/kfm/kfm.def:"); n != 1 {
		t.Errorf("chars/kfm/kfm.def listed %d times, want once:\n%s", n, got)
	}
}

func TestCaptions_Errors(t *testing.T) {
	m := enginediff.Match{P1: "chars/kfm/kfm.def", P2: "chars/kfm/kfm.def", Stage: "stages/stage0.def"}
	noRow := m
	noRow.Stage = "stages/other.def"
	otherContent := content()
	otherContent["stages/other.def"] = &fstest.MapFile{Data: []byte("[Info]\n")}
	noFile := content()
	delete(noFile, "chars/kfm/kfm.def")
	for name, c := range map[string]struct {
		match   enginediff.Match
		prov    string
		content fstest.MapFS
		lifebar fstest.MapFS
	}{
		"a file with no PROVENANCE row": {noRow, provenance, otherContent, lifebar},
		"a character file that is gone": {m, provenance, noFile, lifebar},
		"no lifebar file":               {m, provenance, content(), fstest.MapFS{}},
		"no Ikemen GO licence row":      {m, strings.ReplaceAll(provenance, "LICENCE-ikemen-go.txt", "x.txt"), content(), lifebar},
	} {
		if _, err := Captions(c.prov, c.content, c.lifebar, c.match); err == nil {
			t.Errorf("%s: want an error", name)
		}
	}
}

func TestWithoutBrokenLast_DropsTheLastImageWhenItIsNotWholePNG(t *testing.T) {
	dir := t.TempDir()
	good := writePNG(t, dir, "a.png", true)
	cut := writePNG(t, dir, "b.png", false)
	missing := filepath.Join(dir, "none.png")

	for name, c := range map[string]struct{ in, want []string }{
		"whole":            {[]string{good, good}, []string{good, good}},
		"cut last":         {[]string{good, cut}, []string{good}},
		"cut but not last": {[]string{cut, good}, []string{cut, good}},
		"last file gone":   {[]string{good, missing}, []string{good}},
	} {
		if got := WithoutBrokenLast(c.in); !slices.Equal(got, c.want) {
			t.Errorf("%s: %v, want %v", name, got, c.want)
		}
	}
	// The dropped image is a lost shot, which Frames accepts once.
	if _, err := Frames([]int{1, 2}, WithoutBrokenLast([]string{good, cut}), 2); err != nil {
		t.Errorf("one broken last image: %v", err)
	}
	if _, err := Frames([]int{1, 2, 3}, WithoutBrokenLast([]string{good, cut}), 3); err == nil {
		t.Error("a broken image and a lost shot make two losses: want an error")
	}
}

// writePNG writes a 1x1 PNG, or the first half of one.
func writePNG(t *testing.T, dir, name string, whole bool) string {
	t.Helper()
	var buf bytes.Buffer
	if err := png.Encode(&buf, image.NewNRGBA(image.Rect(0, 0, 8, 8))); err != nil {
		t.Fatal(err)
	}
	data := buf.Bytes()
	if !whole {
		data = data[:len(data)/2]
	}
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}
