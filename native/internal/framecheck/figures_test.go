package framecheck

import (
	"strings"
	"testing"
)

var recordedFigures = Figures{OpsMilli: 8000, OpsPeak: 12, BytesPerFrame: 200, AllocsMilli: 1000}

func contains(t *testing.T, message string, wants ...string) {
	t.Helper()
	for _, want := range wants {
		if !strings.Contains(message, want) {
			t.Errorf("message %q lacks %q", message, want)
		}
	}
}

func TestProblems_FiguresAtTheRecordedOnesOrBelow_AreNone(t *testing.T) {
	below := Figures{OpsMilli: 7000, OpsPeak: 11, BytesPerFrame: 100, AllocsMilli: 0}
	for name, got := range map[string]Figures{"at": recordedFigures, "below": below} {
		if found := problems(map[string]Figures{"m": recordedFigures}, map[string]Figures{"m": got}); len(found) != 0 {
			t.Errorf("%s: %v, want none", name, found)
		}
	}
}

func TestProblems_BytesAndAllocationsWithinTheMargin_AreNone(t *testing.T) {
	got := Figures{OpsMilli: 8000, OpsPeak: 12, BytesPerFrame: 220, AllocsMilli: 1100}
	if found := problems(map[string]Figures{"m": recordedFigures}, map[string]Figures{"m": got}); len(found) != 0 {
		t.Errorf("%v, want none: 10%% above is the margin", found)
	}
}

func TestProblems_BytesAndAllocationsAboveTheMargin_AreEachReported(t *testing.T) {
	got := Figures{OpsMilli: 8000, OpsPeak: 12, BytesPerFrame: 221, AllocsMilli: 1101}
	found := problems(map[string]Figures{"m": recordedFigures}, map[string]Figures{"m": got})
	if len(found) != 2 {
		t.Fatalf("%v, want the bytes and the allocations", found)
	}
	contains(t, found[0], "m:", "bytes", "221", "the recorded figure is 200", updateCommand)
	contains(t, found[1], "m:", "allocations", "1101", "the recorded figure is 1000", updateCommand)
}

func TestProblems_OneMoreOperationInTheMeanOrThePeak_IsReportedWithoutMargin(t *testing.T) {
	got := recordedFigures
	got.OpsMilli++
	got.OpsPeak++
	found := problems(map[string]Figures{"m": recordedFigures}, map[string]Figures{"m": got})
	if len(found) != 2 {
		t.Fatalf("%v, want the mean and the peak", found)
	}
	contains(t, found[0], "operations", "8001", "the recorded figure is 8000", "margin 0%")
	contains(t, found[1], "operations", "13", "the recorded figure is 12", "margin 0%")
}

func TestProblems_AMatchWithNoRecordedFigures_SaysHowToRecordThem(t *testing.T) {
	found := problems(map[string]Figures{}, map[string]Figures{"new": recordedFigures})
	if len(found) != 1 {
		t.Fatalf("%v, want one", found)
	}
	contains(t, found[0], "new", "no recorded figures", updateCommand)
}

func TestProblems_RecordedFiguresOfAMatchThatIsGone_AreReported(t *testing.T) {
	found := problems(map[string]Figures{"gone": recordedFigures}, map[string]Figures{})
	if len(found) != 1 {
		t.Fatalf("%v, want one", found)
	}
	contains(t, found[0], "gone", "no more", updateCommand)
}

func TestLeakProblem_GrowthAtTheMarginOrBelow_IsNone(t *testing.T) {
	for name, heaps := range map[string][]uint64{
		"at":      {1 << 20, 1 << 20, 1<<20 + 100, 1<<20 + heapMargin},
		"below":   {1 << 20, 1<<20 + 5000, 1<<20 + 100, 1 << 20},
		"shrunk":  {1 << 20, 1 << 20, 1<<20 - 9000},
		"warm-up": {1 << 20, 1<<20 + 10*heapMargin, 1<<20 + 10*heapMargin, 1<<20 + 10*heapMargin},
	} {
		if found := leakProblem("m", heaps); len(found) != 0 {
			t.Errorf("%s: %v, want none: the first round is the warm-up", name, found)
		}
	}
}

func TestLeakProblem_GrowthAboveTheMargin_NamesTheMatchTheGrowthAndTheTool(t *testing.T) {
	found := leakProblem("m", []uint64{1 << 20, 1 << 20, 1<<20 + 100, 1<<20 + heapMargin + 1})
	if len(found) != 1 {
		t.Fatalf("%v, want one", found)
	}
	contains(t, found[0], "m:", "grew by 16385 bytes", "round 2 to the end of round 4", "16384", "pprof")
}

func TestLeakProblem_FewerThanThreeRounds_IsAProblem(t *testing.T) {
	if found := leakProblem("m", []uint64{1, 2}); len(found) != 1 {
		t.Errorf("%v, want one", found)
	}
}

func TestNotShown_WhatTheScriptNoLongerShows_IsNamedWithItsMatch(t *testing.T) {
	want := Seen{Helpers: 2, Projectiles: 1, Explods: 1, Zoomed: 1, StageModels: 1}
	if found := notShown("m", want, want); len(found) != 0 {
		t.Errorf("%v, want none", found)
	}
	got := Seen{Helpers: 1, Projectiles: 1, Explods: 0, Zoomed: 1, StageModels: 1}
	found := notShown("m", got, want)
	if len(found) != 2 {
		t.Fatalf("%v, want helpers and explods", found)
	}
	contains(t, found[0], "m:", "no longer shows", "1 helpers alive at once", "at least 2")
	contains(t, found[1], "0 explods", "at least 1")
}
