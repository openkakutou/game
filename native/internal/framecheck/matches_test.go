package framecheck

import (
	"encoding/json"
	"flag"
	"os"
	"sync"
	"testing"

	"github.com/openkakutou/engine/v2/input"

	"github.com/openkakutou/game/native/internal/game"
	"github.com/openkakutou/game/native/internal/matchview"
)

var update = flag.Bool(updateFlag, false, "write the recorded figures of the matches this run plays")

const figuresFile = "testdata/figures.json"

// record is the figures file: per match, what the composition of a frame asks for.
type record struct {
	Matches map[string]Figures `json:"matches"`
}

func readRecord(t *testing.T) map[string]Figures {
	t.Helper()
	data, err := os.ReadFile(figuresFile)
	if err != nil {
		t.Fatalf("%v: run %s", err, updateCommand)
	}
	var r record
	if err := json.Unmarshal(data, &r); err != nil {
		t.Fatalf("%s: %v", figuresFile, err)
	}
	return r.Matches
}

func writeRecord(t *testing.T, figures map[string]Figures) {
	t.Helper()
	data, err := json.MarshalIndent(record{Matches: figures}, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(figuresFile, append(data, '\n'), 0o644); err != nil {
		t.Fatal(err)
	}
}

var (
	specsOnce sync.Once
	allSpecs  []Spec
	specsErr  error
)

// specs are the matches, their sprite files made once.
func specs(t *testing.T) []Spec {
	t.Helper()
	specsOnce.Do(func() { allSpecs, specsErr = Specs() })
	if specsErr != nil {
		t.Fatal(specsErr)
	}
	return allSpecs
}

// Not parallel: the counts are the process's, a test running beside would add its own.
func TestMatches_StayWithinTheRecordedFigures(t *testing.T) {
	measured := map[string]Figures{}
	for _, spec := range specs(t) {
		result, err := Measure(spec)
		if err != nil {
			t.Fatal(err)
		}
		measured[spec.Name] = result.Figures
		for _, problem := range append(leakProblem(spec.Name, result.Heaps), notShown(spec.Name, result.Seen, spec.Shows)...) {
			t.Error(problem)
		}
	}
	if *update {
		writeRecord(t, measured)
		return
	}
	for _, problem := range problems(readRecord(t), measured) {
		t.Error(problem)
	}
}

// lightResult plays the light match with the steps, and what it asks for beside the recorded figures.
func lightResult(t *testing.T, st steps) (Spec, Result, []string) {
	t.Helper()
	spec := specs(t)[0]
	result, err := measure(spec, st)
	if err != nil {
		t.Fatal(err)
	}
	recorded := map[string]Figures{spec.Name: readRecord(t)[spec.Name]}
	found := problems(recorded, map[string]Figures{spec.Name: result.Figures})
	return spec, result, append(found, leakProblem(spec.Name, result.Heaps)...)
}

// The faults below are put in the test's own copy of a frame, not in the program: the check must see them.

func TestMatches_OneMoreOperationAFrame_Fails(t *testing.T) {
	st := plainSteps()
	st.compose = func(v *matchview.View, l *matchview.List, f *game.Flow) {
		v.Match(l, f)
		l.Ops = append(l.Ops, l.Ops[len(l.Ops)-1])
	}
	spec, _, found := lightResult(t, st)
	if len(found) != 2 {
		t.Fatalf("%v, want the mean and the peak of the operations", found)
	}
	contains(t, found[0], spec.Name+":", "operations a frame composes", "8258", "the recorded figure is 7258", updateCommand)
	contains(t, found[1], spec.Name+":", "largest frame", "9", "the recorded figure is 8", updateCommand)
}

var sink []byte

func TestMatches_OneAllocationInTheComposition_Fails(t *testing.T) {
	st := plainSteps()
	st.compose = func(v *matchview.View, l *matchview.List, f *game.Flow) {
		v.Match(l, f)
		sink = make([]byte, 64)
	}
	spec, _, found := lightResult(t, st)
	if len(found) != 2 {
		t.Fatalf("%v, want the bytes and the allocations", found)
	}
	contains(t, found[0], spec.Name+":", "bytes a frame asks", "the recorded figure is 4", updateCommand)
	contains(t, found[1], spec.Name+":", "allocations a frame asks for", "the recorded figure is 258", updateCommand)
}

func TestMatches_AKilobyteKeptEachTick_Fails(t *testing.T) {
	kept := make([][]byte, 0, 100000) // the test's own measure, made before the match so as not to count
	st := plainSteps()
	st.tick = func(f *game.Flow) {
		f.Tick([2]input.TickInput{})
		kept = append(kept, make([]byte, 1024))
	}
	spec, _, found := lightResult(t, st)
	if len(found) != 1 {
		t.Fatalf("%v, want the leak alone: the composition asks for what it did", found)
	}
	contains(t, found[0], spec.Name+":", "live heap grew by", "from the end of round 2 to the end of round 5", "pprof")
	if len(kept) == 0 {
		t.Fatal("nothing kept: the fault was not put in")
	}
}
