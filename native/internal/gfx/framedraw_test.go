package gfx

import (
	"flag"
	"image/color"
	"strings"
	"testing"
	"unsafe"

	"github.com/openkakutou/game/native/internal/framecheck"
	"github.com/openkakutou/game/native/internal/game"
	"github.com/openkakutou/game/native/internal/gfx/gl"
	"github.com/openkakutou/game/native/internal/glcount"
	"github.com/openkakutou/game/native/internal/ui"
)

var updateDrawing = flag.Bool(framecheck.UpdateFlag, false, "write the recorded figures of the drawing of the matches this run plays")

const drawFiguresFile = "testdata/draw-figures.json"

func TestCounts_AreWhatTheCallsSend(t *testing.T) {
	w := testWindow(t)
	w.BeginFrame()
	before := glcount.Sent
	tex := NewTexture(make([]color.RGBA, 6), 2, 3)
	w.Sprite(tex, 0, 0, game.Mirror{})
	w.Flush()
	tex.Delete()
	var part uint32
	gl.GenTextures(1, &part)
	gl.BindTexture(gl.TEXTURE_2D, part)
	gl.TexImage2D(gl.TEXTURE_2D, 0, gl.R8, 4, 4, 0, gl.RED, gl.UNSIGNED_BYTE, nil)
	gl.TexSubImage2D(gl.TEXTURE_2D, 0, 0, 0, 2, 2, gl.RED, gl.UNSIGNED_BYTE, unsafe.Pointer(&[4]byte{}))
	gl.DeleteTextures(1, &part)
	w.EndFrame()
	got := glcount.Sent.Since(before)
	// A quad is 6 vertices of floatsPerVertex floats, sent by one BufferData and drawn by one call.
	want := glcount.Counts{
		Draws: 1, BufferBytes: uint64(6 * floatsPerVertex * 4),
		Uploads: 2, UploadBytes: 2*3*4 + 4*4,
		Partials: 1, PartialBytes: 2 * 2,
		TexturesMade: 2, TexturesDeleted: 2,
	}
	if got != want {
		t.Errorf("sent %+v, want %+v", got, want)
	}
}

// drawFault is what a test puts in its own copy of the drawing of a frame.
type drawFault struct {
	// frame runs in each frame, before it is presented, roundEnd at the end of each round.
	frame, roundEnd func(w *Window)
}

// drawnMatch plays the match drawing each frame as the program does, with the real renderer, over a window that
// fills no pixel, and gives the figures of the frames after the first round and what was alive at the end of
// each round.
func drawnMatch(t *testing.T, spec framecheck.Spec, fault drawFault) (framecheck.DrawFigures, []framecheck.Alive) {
	t.Helper()
	w := testWindow(t)
	w.DiscardPixels(true)
	load := func(name string) *ui.Pack {
		pack, _ := ui.LoadPack(spec.Content, name)
		return pack
	}
	renderer := NewRenderer(w, load(ui.DefaultPack), load)
	drawn := 0
	renderer.Clock = func() int { return drawn * 1000 / 60 } // as -frames: the screens' clock is the frames'
	start := glcount.Sent
	var meter framecheck.DrawMeter
	var alive []framecheck.Alive
	frame := func(f *game.Flow, warm bool) {
		before := glcount.Sent
		w.BeginFrame()
		renderer.Draw(f)
		if fault.frame != nil {
			fault.frame(w)
		}
		w.EndFrame()
		drawn++
		if !warm {
			meter.Frame(glcount.Sent.Since(before))
		}
	}
	roundEnd := func() {
		if fault.roundEnd != nil {
			fault.roundEnd(w)
		}
		alive = append(alive, framecheck.AliveOf(glcount.Sent.Since(start)))
	}
	if err := framecheck.Play(spec, frame, roundEnd); err != nil {
		t.Fatal(err)
	}
	figures, err := meter.Figures(spec.Name)
	if err != nil {
		t.Fatal(err)
	}
	return figures, alive
}

func specs(t *testing.T) []framecheck.Spec {
	t.Helper()
	all, err := framecheck.Specs()
	if err != nil {
		t.Fatal(err)
	}
	return all
}

// Not parallel: the counts are the process's.
func TestMatchDrawing_StaysWithinTheRecordedFigures(t *testing.T) {
	needDisplay(t)
	all := specs(t)
	measured := map[string]framecheck.DrawFigures{}
	for _, spec := range all {
		t.Run(spec.Name, func(t *testing.T) {
			figures, alive := drawnMatch(t, spec, drawFault{})
			measured[spec.Name] = figures
			t.Logf("%s: %+v, alive at the end of each round %+v", spec.Name, figures, alive)
			for _, problem := range framecheck.AliveProblems(spec.Name, alive) {
				t.Error(problem)
			}
		})
	}
	if len(measured) < len(all) {
		return // a match did not complete: it failed above, and what was measured says nothing
	}
	if *updateDrawing {
		if err := framecheck.WriteRecord(drawFiguresFile, measured); err != nil {
			t.Fatal(err)
		}
		return
	}
	recorded, err := framecheck.ReadRecord[framecheck.DrawFigures](drawFiguresFile)
	if err != nil {
		t.Fatalf("%v: run %s", err, framecheck.DrawUpdateCommand)
	}
	for _, problem := range framecheck.DrawProblems(recorded, measured) {
		t.Error(problem)
	}
}

// The faults below are put in the test's own copy of the drawing, not in the program: the check must see them.

// withFault plays the light match with the fault, and what the check says of it.
func withFault(t *testing.T, fault drawFault) (framecheck.Spec, []string) {
	t.Helper()
	spec := specs(t)[0]
	figures, alive := drawnMatch(t, spec, fault)
	recorded, err := framecheck.ReadRecord[framecheck.DrawFigures](drawFiguresFile)
	if err != nil {
		t.Fatalf("%v: run %s", err, framecheck.DrawUpdateCommand)
	}
	found := framecheck.DrawProblems(
		map[string]framecheck.DrawFigures{spec.Name: recorded[spec.Name]},
		map[string]framecheck.DrawFigures{spec.Name: figures})
	return spec, append(found, framecheck.AliveProblems(spec.Name, alive)...)
}

// anyOf says whether one of the messages holds all of wants.
func anyOf(found []string, wants ...string) bool {
	for _, message := range found {
		all := true
		for _, want := range wants {
			all = all && strings.Contains(message, want)
		}
		if all {
			return true
		}
	}
	return false
}

// Software drawing is slow: the three faults are played together, in one match, to keep the check short. They
// touch different figures, so each is told by its own message.
func TestMatchDrawing_FaultsInTheDrawing_AreFound(t *testing.T) {
	var again *Texture
	spec, found := withFault(t, drawFault{
		frame: func(w *Window) {
			w.Flush()
			w.Rect(0, 0, 1, 1, Color{1, 1, 1, 1}) // one more draw
			if again == nil {
				again = NewTexture(make([]color.RGBA, 4), 2, 2)
			}
			gl.BindTexture(gl.TEXTURE_2D, again.id)
			gl.TexImage2D(gl.TEXTURE_2D, 0, gl.RGBA, 2, 2, 0, gl.RGBA, gl.UNSIGNED_BYTE, unsafe.Pointer(&make([]color.RGBA, 4)[0]))
		},
		roundEnd: func(w *Window) { NewTexture(make([]color.RGBA, 1), 1, 1) }, // never deleted
	})
	name := spec.Name + ":"
	command := framecheck.DrawUpdateCommand
	for _, c := range []struct {
		fault string
		wants []string
	}{
		{"one more draw a frame, mean", []string{name, "draw calls a frame, mean", "the recorded figure is", command}},
		{"one more draw, in the largest frame", []string{name, "draw calls in the largest frame", "the recorded figure is", command}},
		{"the same texture uploaded each frame", []string{name, "whole textures uploaded after the first round", "the recorded figure is", command}},
		{"a texture made each round", []string{name, "textures alive at the end of round 5", "at the end of round 2", "never deleted"}},
	} {
		if !anyOf(found, c.wants...) {
			t.Errorf("%s: no message holds %q, found %q", c.fault, c.wants, found)
		}
	}
}
