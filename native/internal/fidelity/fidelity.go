// Package fidelity holds the pure parts of the side-by-side fidelity videos
// (docs/fidelity-videos.md): which image shows each tick, the frame texts
// and the caption file.
package fidelity

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"image/png"
	"io"
	"io/fs"
	"os"
	"regexp"
	"strconv"
	"strings"

	enginediff "github.com/openkakutou/engine/v2/differential"
	"github.com/openkakutou/stage"
)

// shotPrefix starts the line a capturing run prints for each image it asks
// for: "OKSHOT <tick>".
const shotPrefix = "OKSHOT "

// maxFirstShot is the latest tick a run's first image may be of: Ikemen GO skips
// the drawing of tick 1 when the loading ends late (okgame.lua).
const maxFirstShot = 2

// maxLostShots is how many of the last images a run may fail to write: it
// exits right after asking for the last one (seen with Ikemen GO).
const maxLostShots = 1

// ParseShots reads the ticks of the "OKSHOT <tick>" lines of a run's output,
// in the order the images were asked for, which must be increasing.
func ParseShots(r io.Reader) ([]int, error) {
	var ticks []int
	sc := bufio.NewScanner(r)
	sc.Buffer(nil, 1<<20)
	for sc.Scan() {
		rest, ok := strings.CutPrefix(sc.Text(), shotPrefix)
		if !ok {
			continue
		}
		tick, err := strconv.Atoi(strings.TrimSpace(rest))
		if err != nil {
			return nil, fmt.Errorf("%q: the tick is no number", sc.Text())
		}
		if n := len(ticks); n > 0 && tick <= ticks[n-1] {
			return nil, fmt.Errorf("tick %d comes after tick %d", tick, ticks[n-1])
		}
		ticks = append(ticks, tick)
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	if len(ticks) == 0 {
		return nil, errors.New("no " + strings.TrimSpace(shotPrefix) + " line")
	}
	return ticks, nil
}

// WithoutBrokenLast drops the last of files when it is not a whole PNG: Ikemen
// GO encodes its screenshots in the background, and the run can end in the
// middle of the last one. The shot then counts as lost (maxLostShots).
func WithoutBrokenLast(files []string) []string {
	if len(files) == 0 {
		return files
	}
	last := files[len(files)-1]
	f, err := os.Open(last)
	if err == nil {
		defer f.Close()
		_, err = png.Decode(f)
	}
	if err != nil {
		return files[:len(files)-1]
	}
	return files
}

// Frames is the image of each tick 1 to total, from the run's images: the
// Nth file is the image asked for at the Nth tick. A tick with no image
// (skipped, or past the last image) shows the previous tick's, tick 1 the
// next one's. Ticks past
// total are left out.
func Frames(ticks []int, files []string, total int) ([]string, error) {
	switch {
	case total < 1:
		return nil, errors.New("a video needs at least one frame")
	case len(files) == 0:
		return nil, errors.New("no image")
	case len(files) > len(ticks):
		return nil, fmt.Errorf("%d images for %d shots", len(files), len(ticks))
	case len(ticks)-len(files) > maxLostShots:
		return nil, fmt.Errorf("%d images for %d shots: more than the last %d is missing", len(files), len(ticks), maxLostShots)
	case ticks[0] > maxFirstShot:
		return nil, fmt.Errorf("the first image is of tick %d, later than tick %d", ticks[0], maxFirstShot)
	}
	frames := make([]string, 0, total)
	for len(frames) < min(ticks[0]-1, total) {
		frames = append(frames, files[0])
	}
	for i, file := range files {
		if ticks[i] > total {
			break
		}
		for len(frames) < ticks[i]-1 {
			frames = append(frames, frames[len(frames)-1])
		}
		frames = append(frames, file)
	}
	for len(frames) < total {
		frames = append(frames, frames[len(frames)-1])
	}
	return frames, nil
}

// Overlay is the text of the frames identical before the first divergence
// (identical is the comparison's figure, in frames) and the text of the
// frames after it, "" when there is none. A figure past the video's total
// means every frame of the video is identical.
func Overlay(identical, total int) (same, diverged string, err error) {
	if identical < 0 || total < 1 {
		return "", "", fmt.Errorf("%d identical frames in %d: want 0 or more in at least 1", identical, total)
	}
	if identical >= total {
		return fmt.Sprintf("frames 1-%d identical", total), "", nil
	}
	if identical > 0 {
		same = fmt.Sprintf("frames 1-%d identical", identical)
	}
	return same, fmt.Sprintf("diverged at frame %d", identical+1), nil
}

var authorLine = regexp.MustCompile(`(?im)^[ \t]*author[ \t]*=[ \t]*"?([^";\r\n]*)`)

// stageAuthor is the author a stage's .def names, "" when it names none.
func stageAuthor(def []byte) string {
	st, err := stage.Parse(bytes.NewReader(def))
	if err != nil {
		return ""
	}
	return st.Author
}

// authorOf is the author a character's or a lifebar's .def names, "" when it
// names none.
func authorOf(def []byte) string {
	m := authorLine.FindSubmatch(def)
	if m == nil {
		return ""
	}
	return strings.TrimSpace(string(m[1]))
}

// row is a line of PROVENANCE.md's table.
type row struct{ source, licence string }

// rows are the table rows by path.
func rows(provenance string) map[string]row {
	out := map[string]row{}
	for _, line := range strings.Split(provenance, "\n") {
		cells := strings.Split(strings.TrimSuffix(strings.TrimPrefix(line, "| "), " |"), " | ")
		if !strings.HasPrefix(line, "| ") || len(cells) != 4 {
			continue
		}
		// The source ends with the file's path in its repository.
		source := cells[2]
		if i := strings.LastIndex(source, " "); i >= 0 {
			source = source[:i]
		}
		out[cells[0]] = row{source: source, licence: cells[3]}
	}
	return out
}

// ikemenLicenceRow is the PROVENANCE.md row of Ikemen GO's licence, which
// the default lifebar is under.
const ikemenLicenceRow = "LICENCE-ikemen-go.txt"

// ikemenLifebar is the default lifebar, in Ikemen GO's data folder.
const ikemenLifebar = "data/fight.def"

// Captions is the caption file of the match m: its characters, stage and
// lifebar with their authors, sources and licences. The authors are the
// ones the .def files name in content (the characters and the stage) and in
// ikemen (the lifebar); the sources and licences are PROVENANCE.md's.
func Captions(provenance string, content, ikemen fs.FS, m enginediff.Match) (string, error) {
	table := rows(provenance)
	var sb strings.Builder
	section := func(title string, author func(def []byte) string, defs ...string) error {
		sb.WriteString(title + "\n")
		listed := map[string]bool{}
		for _, def := range defs {
			if listed[def] {
				continue
			}
			listed[def] = true
			r, ok := table[def]
			if !ok {
				return fmt.Errorf("%s has no row in PROVENANCE.md", def)
			}
			src, err := fs.ReadFile(content, def)
			if err != nil {
				return err
			}
			fmt.Fprintf(&sb, "- %s: %s; %s; %s\n", def, authorText(author(src)), r.source, r.licence)
		}
		return nil
	}
	if err := section("Characters", authorOf, m.P1, m.P2); err != nil {
		return "", err
	}
	if err := section("Stage", stageAuthor, m.Stage); err != nil {
		return "", err
	}
	licence, ok := table[ikemenLicenceRow]
	if !ok {
		return "", fmt.Errorf("%s has no row in PROVENANCE.md", ikemenLicenceRow)
	}
	src, err := fs.ReadFile(ikemen, ikemenLifebar)
	if err != nil {
		return "", err
	}
	fmt.Fprintf(&sb, "Lifebar\n- Ikemen GO default lifebar: %s; Ikemen GO, %s; %s\n", authorText(authorOf(src)), ikemenLifebar, licence.licence)
	return sb.String(), nil
}

func authorText(author string) string {
	if author == "" {
		return "author not stated"
	}
	return "author " + author
}
