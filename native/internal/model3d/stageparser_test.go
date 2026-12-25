package model3d

import (
	"os"
	"reflect"
	"testing"
)

func TestStageParserGivesTheStageOfParseStageGeometryInManySteps(t *testing.T) {
	glb, err := os.ReadFile("../../testdata/stage3d/hall3d.glb")
	if err != nil {
		t.Fatal(err)
	}
	want, err := ParseStageGeometry(glb)
	if err != nil {
		t.Fatal(err)
	}

	parser := NewStageParser(glb)
	steps := 0
	last := 0.0
	for {
		done, err := parser.Step(0)
		if err != nil {
			t.Fatal(err)
		}
		steps++
		if parser.Progress() < last {
			t.Fatalf("progress went back from %g to %g", last, parser.Progress())
		}
		last = parser.Progress()
		if done {
			break
		}
		if steps > 10000 {
			t.Fatal("the parser never finishes")
		}
	}

	if steps < 5 {
		t.Errorf("%d steps, want the parse cut in at least 5", steps)
	}
	if last != 1 {
		t.Errorf("progress at the end = %g, want 1", last)
	}
	if !reflect.DeepEqual(parser.Stage(), want) {
		t.Error("the stepped stage differs from ParseStageGeometry's")
	}
}

func TestStageParserFailsOnGarbageAtItsFirstStep(t *testing.T) {
	parser := NewStageParser([]byte("not a glb"))
	_, err := parser.Step(0)
	if err == nil {
		t.Fatal("garbage was accepted")
	}
}

func TestStageParserOneStepWithAnEndlessBudgetFinishes(t *testing.T) {
	glb, err := os.ReadFile("../../testdata/stage3d/hall3d.glb")
	if err != nil {
		t.Fatal(err)
	}
	done, err := NewStageParser(glb).Step(1 << 40)
	if err != nil || !done {
		t.Fatalf("done %v err %v, want done in one step", done, err)
	}
}
