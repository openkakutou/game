package model3d

import "testing"

// placed is the stage's matrices as Worlds computes them all from the nodes'
// transforms.
func placed(stage *Stage) []float32 {
	out := make([]float32, 16*stage.MatrixCount())
	stage.Worlds(out)
	return out
}

func TestStageUpdateKeepsEveryMatrixAsAFullComputationGivesIt(t *testing.T) {
	s := float32(sqrtHalf)
	tracks := []track{
		slide(0, 1),
		{node: 0, path: "scale", interp: "STEP", times: []float32{0, 0.5, 1}, values: []float32{1, 1, 1, 2, 2, 2, 2, 2, 2}},
		{node: 1, path: "rotation", times: []float32{0, 1, 2}, values: []float32{0, 0, 0, 1, 0, 0, s, s, 0, 0, s, s}},
		{node: 1, path: "translation", interp: "CUBICSPLINE", times: []float32{0, 1, 3}, values: []float32{
			0, 0, 0, 0, 0, 0, 0, 0, 0,
			0, 0, 0, 10, 0, 0, 0, 0, 0,
			0, 0, 0, 10, 0, 0, 0, 0, 0}},
		{node: 1, path: "scale", times: []float32{0}, values: []float32{3, 3, 3}},
	}
	stage := playedStage(t, animScene{nodes: 2, skin: true}, tracks...)
	dst := make([]float32, 16*stage.MatrixCount())
	stage.Update(0, dst)
	if !equal(dst, placed(stage)) {
		t.Fatalf("at rest: %v, want %v", dst, placed(stage))
	}
	for _, tick := range []int{1, 2, 3, 29, 30, 31, 59, 60, 61, 119, 120, 170, 200, 5, 6} {
		stage.Update(tick, dst)
		want := placed(stage)
		for i := range dst {
			if dst[i] != want[i] {
				t.Fatalf("tick %d: float %d is %v, want %v", tick, i, dst[i], want[i])
			}
		}
	}
}

func TestStageUpdateSaysWhichRowsOfTheMatrixTextureItWrote(t *testing.T) {
	// Node 0 is on the first row; its skin's joint, node 1, too; the joint's own matrix is on the last one.
	const nodes = 3 * StageMatricesPerRow
	up := track{node: 1, path: "translation", times: []float32{0, 1}, values: []float32{0, 5, 0, 0, 9, 0}}
	stage := playedStage(t, animScene{nodes: nodes, skin: true}, up)
	dst := make([]float32, 16*stage.MatrixCount())

	stage.Update(0, dst)
	if rows := stage.Rows(); len(rows) != 1 || rows[0] != (RowRun{First: 0, Count: 4}) {
		t.Fatalf("first Update wrote rows %v, want all 4", rows)
	}
	stage.Update(1, dst)
	if rows := stage.Rows(); len(rows) != 2 || rows[0] != (RowRun{0, 1}) || rows[1] != (RowRun{3, 1}) {
		t.Fatalf("a moving joint wrote rows %v, want the first and the last", rows)
	}
	stage.Update(1, dst)
	if rows := stage.Rows(); len(rows) != 0 {
		t.Fatalf("the same tick again wrote rows %v, want none", rows)
	}
}

func TestStagePlayOfTwoChannelsOnOnePropertyShowsTheLastOne(t *testing.T) {
	first := track{node: 0, path: "translation", times: []float32{0, 1}, values: []float32{0, 0, 0, 60, 0, 0}}
	stage := playedStage(t, animScene{nodes: 1}, first, slide(0, 1))
	stage.Play(30)
	if x := stage.Nodes[0].Translation[0]; !stageNear(x, 3) {
		t.Fatalf("x = %v half way, want the last animation's 3", x)
	}
	still := track{node: 0, path: "translation", times: []float32{0, 1}, values: []float32{7, 0, 0, 7, 0, 0}}
	stage = playedStage(t, animScene{nodes: 1}, slide(0, 1), still)
	stage.Play(30)
	if x := stage.Nodes[0].Translation[0]; x != 7 {
		t.Fatalf("x = %v, want the last animation's constant 7", x)
	}
}

func TestStagePlayDoesNotMoveANodeNothingIsDrawnWith(t *testing.T) {
	bare := track{node: 1, path: "translation", times: []float32{0, 1}, values: []float32{0, 5, 0, 0, 9, 0}}
	stage := playedStage(t, animScene{nodes: 2}, bare)
	if stage.Play(30) {
		t.Fatal("a node without a mesh, a joint or a child moved the stage")
	}
}

func TestStageUpdateAllocatesNothing(t *testing.T) {
	stage := playedStage(t, animScene{nodes: 2, skin: true, morph: true}, slide(0, 1), morphWeights(0, 1),
		track{node: 1, path: "translation", times: []float32{0, 1}, values: []float32{0, 5, 0, 0, 9, 0}})
	dst := make([]float32, 16*stage.MatrixCount())
	tick := 0
	allocs := testing.AllocsPerRun(200, func() {
		tick++
		stage.Update(tick, dst)
	})
	if allocs != 0 {
		t.Fatalf("Update allocated %v times per tick, want 0", allocs)
	}
}
