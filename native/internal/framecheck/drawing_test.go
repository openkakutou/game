package framecheck

import (
	"testing"

	"github.com/openkakutou/game/native/internal/glcount"
)

var recordedDraw = DrawFigures{DrawsMilli: 30500, DrawsPeak: 40, BufferMilli: 200000, BufferPeak: 300000, Uploads: 2, UploadBytes: 5000, Partials: 7, PartialBytes: 900}

func TestDrawMeter_GivesTheMeanAndThePeakOfTheFramesAndTheTotalsOfTheUploads(t *testing.T) {
	var m DrawMeter
	m.Frame(glcount.Counts{Draws: 10, BufferBytes: 100, Uploads: 1, UploadBytes: 64})
	m.Frame(glcount.Counts{Draws: 11, BufferBytes: 301, Partials: 2, PartialBytes: 8})
	got, err := m.Figures("m")
	if err != nil {
		t.Fatal(err)
	}
	want := DrawFigures{DrawsMilli: 10500, DrawsPeak: 11, BufferMilli: 200500, BufferPeak: 301, Uploads: 1, UploadBytes: 64, Partials: 2, PartialBytes: 8}
	if got != want {
		t.Errorf("figures %+v, want %+v", got, want)
	}
}

func TestDrawProblems_FiguresAtTheRecordedOnesOrBelow_AreNone(t *testing.T) {
	below := DrawFigures{DrawsMilli: 30499, DrawsPeak: 39}
	for name, got := range map[string]DrawFigures{"at": recordedDraw, "below": below} {
		if found := DrawProblems(map[string]DrawFigures{"m": recordedDraw}, map[string]DrawFigures{"m": got}); len(found) != 0 {
			t.Errorf("%s: %v, want none", name, found)
		}
	}
}

func TestDrawProblems_OneMoreOfAnyFigure_IsReportedWithoutMargin(t *testing.T) {
	got := DrawFigures{DrawsMilli: 30501, DrawsPeak: 41, BufferMilli: 200001, BufferPeak: 300001, Uploads: 3, UploadBytes: 5001, Partials: 8, PartialBytes: 901}
	found := DrawProblems(map[string]DrawFigures{"m": recordedDraw}, map[string]DrawFigures{"m": got})
	if len(found) != 8 {
		t.Fatalf("%v, want one for each of the 8 figures", found)
	}
	contains(t, found[0], "m:", "draw calls a frame", "30501", "the recorded figure is 30500", "margin 0%", DrawUpdateCommand)
	contains(t, found[4], "m:", "whole textures uploaded after the first round", "3", "the recorded figure is 2")
}

func TestDrawProblems_AMatchWithNoRecordedFiguresOrOneThatIsNoMore_SaysHowToRecord(t *testing.T) {
	found := DrawProblems(map[string]DrawFigures{"old": recordedDraw}, map[string]DrawFigures{"new": recordedDraw})
	if len(found) != 2 {
		t.Fatalf("%v, want two", found)
	}
	contains(t, found[0], "new:", "no recorded figures", DrawUpdateCommand)
	contains(t, found[1], "old:", "no more", DrawUpdateCommand)
}

func TestAliveProblems_TheSameAtTheEndOfRound2AndTheLast_AreNone(t *testing.T) {
	alive := []Alive{{10, 4}, {12, 5}, {13, 5}, {12, 5}, {12, 5}}
	if found := AliveProblems("m", alive); len(found) != 0 {
		t.Errorf("%v, want none: only round 2 and the last are compared", found)
	}
}

func TestAliveProblems_AMoreTextureOrBufferAtTheEnd_IsEachReported(t *testing.T) {
	found := AliveProblems("m", []Alive{{10, 4}, {12, 5}, {13, 6}, {14, 6}, {15, 7}})
	if len(found) != 2 {
		t.Fatalf("%v, want the textures and the buffers", found)
	}
	contains(t, found[0], "m:", "15 textures alive at the end of round 5", "12 at the end of round 2")
	contains(t, found[1], "m:", "7 buffers alive", "5 at the end of round 2")
}

func TestAliveProblems_FewerThanThreeRounds_IsAProblem(t *testing.T) {
	if found := AliveProblems("m", []Alive{{1, 1}, {1, 1}}); len(found) != 1 {
		t.Errorf("%v, want one", found)
	}
}
