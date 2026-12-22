package model3d

import (
	"strings"
	"testing"
)

// track is one animation of a test stage: a single channel on one node.
type track struct {
	node   int
	path   string // translation, rotation, scale or weights
	interp string // "" is LINEAR
	times  []float32
	values []float32
	extras map[string]any // the animation's extras
	joined bool           // a channel of the previous track's animation instead of one of its own
}

// animScene is the stage the tracks play on: node 0 draws one triangle
// (0,0,0) (1,0,0) (0,1,0), the others are bare nodes.
type animScene struct {
	nodes       int
	morph       bool  // node 0's mesh has a target moving every vertex by (2,0,0), default weight 0
	nodeWeights []any // node 0's own weights, which replace the mesh's
	skin        bool  // node 0 is skinned to node 1 (at (0,5,0)), whose inverse bind translates by (0,-1,0)
}

func animatedStage(t testing.TB, scene animScene, tracks ...track) []byte {
	b := &builder{}
	pos := b.add(f32s(0, 0, 0, 1, 0, 0, 0, 1, 0), typeF32, "VEC3", 3, nil)
	idx := b.add(u16s(0, 1, 2), typeU16, "SCALAR", 3, nil)
	attributes := map[string]any{"POSITION": pos}
	primitive := map[string]any{"attributes": attributes, "indices": idx, "material": 0}
	mesh := map[string]any{"primitives": []any{primitive}}
	if scene.morph {
		delta := b.add(f32s(2, 0, 0, 2, 0, 0, 2, 0, 0), typeF32, "VEC3", 3, nil)
		primitive["targets"] = []any{map[string]any{"POSITION": delta}}
		mesh["weights"] = []any{0}
	}
	nodes := []any{map[string]any{"mesh": 0}}
	for i := 1; i < scene.nodes; i++ {
		nodes = append(nodes, map[string]any{"translation": []any{0, 5, 0}})
	}
	if scene.nodeWeights != nil {
		nodes[0].(map[string]any)["weights"] = scene.nodeWeights
	}
	doc := map[string]any{
		"asset":     map[string]any{"version": "2.0"},
		"nodes":     nodes,
		"meshes":    []any{mesh},
		"materials": []any{solid(1)},
	}
	if scene.skin {
		joints := b.add([]byte{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0}, typeU8, "VEC4", 3, nil)
		weights := b.add(f32s(1, 0, 0, 0, 1, 0, 0, 0, 1, 0, 0, 0), typeF32, "VEC4", 3, nil)
		ibm := b.add(f32s(1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1, 0, 0, -1, 0, 1), typeF32, "MAT4", 1, nil)
		attributes["JOINTS_0"], attributes["WEIGHTS_0"] = joints, weights
		nodes[0].(map[string]any)["skin"] = 0
		doc["skins"] = []any{map[string]any{"joints": []any{1}, "inverseBindMatrices": ibm}}
	}
	components := map[string]int{"translation": 3, "scale": 3, "rotation": 4, "weights": 1}
	types := map[string]string{"translation": "VEC3", "scale": "VEC3", "rotation": "VEC4", "weights": "SCALAR"}
	var animations []any
	for _, tr := range tracks {
		in := b.add(f32s(tr.times...), typeF32, "SCALAR", len(tr.times), nil)
		out := b.add(f32s(tr.values...), typeF32, types[tr.path], len(tr.values)/components[tr.path], nil)
		sampler := map[string]any{"input": in, "output": out}
		if tr.interp != "" {
			sampler["interpolation"] = tr.interp
		}
		if tr.joined {
			animation := animations[len(animations)-1].(map[string]any)
			samplers := animation["samplers"].([]any)
			animation["samplers"] = append(samplers, sampler)
			channel := map[string]any{"sampler": len(samplers), "target": map[string]any{"node": tr.node, "path": tr.path}}
			animation["channels"] = append(animation["channels"].([]any), channel)
			continue
		}
		animation := map[string]any{
			"samplers": []any{sampler},
			"channels": []any{map[string]any{"sampler": 0, "target": map[string]any{"node": tr.node, "path": tr.path}}},
		}
		if tr.extras != nil {
			animation["extras"] = tr.extras
		}
		animations = append(animations, animation)
	}
	doc["animations"] = animations
	doc["buffers"] = []any{map[string]any{"byteLength": len(b.bin)}}
	doc["bufferViews"] = b.views
	doc["accessors"] = b.accessors
	all := make([]any, scene.nodes)
	for i := range all {
		all[i] = i
	}
	doc["scenes"] = []any{map[string]any{"nodes": all}}
	return assemble(t, doc, b.bin)
}

// slide is a translation of node 0 along x: 0 at the first key, 6 at the second.
func slide(times ...float32) track {
	values := []float32{}
	for i := range times {
		values = append(values, 6*float32(i), 0, 0)
	}
	return track{node: 0, path: "translation", times: times, values: values}
}

func playedStage(t *testing.T, scene animScene, tracks ...track) *Stage {
	t.Helper()
	stage, err := ParseStage(animatedStage(t, scene, tracks...))
	if err != nil {
		t.Fatal(err)
	}
	return stage
}

func TestStagePlayLeavesTheNodesAtRestBeforeTheFirstStep(t *testing.T) {
	stage := playedStage(t, animScene{nodes: 1}, slide(0, 1))
	moved := stage.Play(0)
	if moved || stage.Nodes[0].Translation != [3]float32{} {
		t.Fatalf("moved %v translation %v after 0 steps, want false and rest", moved, stage.Nodes[0].Translation)
	}
}

func TestStagePlayInterpolatesLinearlyHalfWayAfterHalfASecond(t *testing.T) {
	stage := playedStage(t, animScene{nodes: 1}, slide(0, 1))
	if !stage.Play(30) {
		t.Fatal("Play(30) reported nothing moved")
	}
	if x := stage.Nodes[0].Translation[0]; !stageNear(x, 3) {
		t.Fatalf("x = %v after 30 steps of a 0 to 6 second, want 3", x)
	}
}

func TestStagePlayLoopsOnTheAnimationsOwnLength(t *testing.T) {
	stage := playedStage(t, animScene{nodes: 1}, slide(0, 1))
	stage.Play(90)
	if x := stage.Nodes[0].Translation[0]; !stageNear(x, 3) {
		t.Fatalf("x = %v at 1.5 s of a 1 s animation, want 3", x)
	}
}

func TestStagePlayHoldsAStepChannelOnTheKeyItLeftUntilTheNextOne(t *testing.T) {
	tr := track{node: 0, path: "translation", interp: "STEP", times: []float32{0, 1, 2}, values: []float32{0, 0, 0, 10, 0, 0, 20, 0, 0}}
	stage := playedStage(t, animScene{nodes: 1}, tr)
	stage.Play(30)
	if x := stage.Nodes[0].Translation[0]; x != 0 {
		t.Fatalf("x = %v half way to the second key, want the first key's 0", x)
	}
	stage.Play(90)
	if x := stage.Nodes[0].Translation[0]; x != 10 {
		t.Fatalf("x = %v at 1.5 s, want the second key's 10", x)
	}
}

func TestStagePlayExtrapolatesTheFirstTwoKeysOfAChannelShorterThanItsAnimation(t *testing.T) {
	long := track{node: 1, path: "translation", times: []float32{0, 2}, values: []float32{0, 0, 0, 0, 0, 0}, joined: true}
	stage := playedStage(t, animScene{nodes: 2}, slide(0, 1), long)
	stage.Play(90)
	if x := stage.Nodes[0].Translation[0]; !stageNear(x, 9) {
		t.Fatalf("x = %v at 1.5 s of a channel whose last key is at 1 s in a 2 s animation, want 9", x)
	}
}

func TestStagePlayTakesTheInverseNotTheOppositeOfAFirstRotationKeyWithANegativeDot(t *testing.T) {
	s := float32(sqrtHalf)
	tr := track{node: 0, path: "rotation", times: []float32{0, 1}, values: []float32{s, 0, 0, s, 0, 0, 0, -1}}
	stage := playedStage(t, animScene{nodes: 1}, tr)
	stage.Play(30)
	got := stage.Nodes[0].Rotation
	// Half way along the 135 degree arc from (-s,0,0,s) to (0,0,0,-1): 67.5 degrees.
	if !stageNear(got[0], -cos225) || !stageNear(got[1], 0) || !stageNear(got[2], 0) || !stageNear(got[3], -sin225) {
		t.Fatalf("rotation = %v, want [%v 0 0 %v]", got, -cos225, -sin225)
	}
}

func TestStagePlaySlerpsTwoRotationKeysAlongTheShortArc(t *testing.T) {
	s := float32(sqrtHalf)
	tr := track{node: 0, path: "rotation", times: []float32{0, 1}, values: []float32{0, 0, 0, 1, 0, 0, s, s}}
	stage := playedStage(t, animScene{nodes: 1}, tr)
	stage.Play(30)
	got := stage.Nodes[0].Rotation
	if !stageNear(got[0], 0) || !stageNear(got[1], 0) || !stageNear(got[2], sin225) || !stageNear(got[3], cos225) {
		t.Fatalf("rotation = %v, want [0 0 %v %v]", got, sin225, cos225)
	}
}

func TestStagePlayReadsACubicSplineChannelFromItsValueTriples(t *testing.T) {
	// Each key is in-tangent, value, out-tangent; zero tangents from 0 to 10.
	tr := track{node: 0, path: "translation", interp: "CUBICSPLINE", times: []float32{0, 1},
		values: []float32{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 10, 0, 0, 0, 0, 0}}
	stage := playedStage(t, animScene{nodes: 1}, tr)
	stage.Play(30)
	if x := stage.Nodes[0].Translation[0]; !stageNear(x, 5) {
		t.Fatalf("x = %v half way along a Hermite curve from 0 to 10 with flat tangents, want 5", x)
	}
}

func TestStagePlayStopsAfterLoopCountLoopsOnTheLastKey(t *testing.T) {
	tr := slide(0, 1)
	tr.extras = map[string]any{"loopCount": 1}
	stage := playedStage(t, animScene{nodes: 1}, tr)
	stage.Play(150)
	if x := stage.Nodes[0].Translation[0]; !stageNear(x, 6) {
		t.Fatalf("x = %v at 2.5 s of a 1 s animation that loops once, want the last key's 6", x)
	}
}

func TestStagePlayLeavesADisabledAnimationAlone(t *testing.T) {
	for _, off := range []any{"0", "false"} {
		tr := slide(0, 1)
		tr.extras = map[string]any{"enabled": off}
		stage := playedStage(t, animScene{nodes: 1}, tr)
		if stage.Play(30) || stage.Nodes[0].Translation != [3]float32{} {
			t.Fatalf("enabled %q: the node moved to %v", off, stage.Nodes[0].Translation)
		}
	}
	tr := slide(0, 1)
	tr.extras = map[string]any{"enabled": false}
	stage := playedStage(t, animScene{nodes: 1}, tr)
	if !stage.Play(30) {
		t.Fatal("a JSON false is not Ikemen GO's \"false\" string: the animation plays")
	}
}

func TestStagePlayStartsAgainFromTheFirstStepWhenTheTickGoesBack(t *testing.T) {
	stage := playedStage(t, animScene{nodes: 1}, slide(0, 1))
	stage.Play(45)
	if !stage.Play(30) {
		t.Fatal("going back from 45 to 30 reported nothing moved")
	}
	if x := stage.Nodes[0].Translation[0]; !stageNear(x, 3) {
		t.Fatalf("x = %v at tick 30 after tick 45, want 3", x)
	}
}

func TestStagePlayReportsMotionOnlyWhenAValueChanged(t *testing.T) {
	still := track{node: 1, path: "translation", interp: "STEP", times: []float32{0, 1}, values: []float32{0, 5, 0, 0, 5, 0}}
	stage := playedStage(t, animScene{nodes: 2}, still)
	if stage.Play(10) {
		t.Fatal("a channel holding the node's own value moved it")
	}
	moving := playedStage(t, animScene{nodes: 1}, slide(0, 1))
	if !moving.Play(10) || moving.Play(10) {
		t.Fatal("Play(10) must report the move, and Play(10) again nothing")
	}
}

func TestStagePlayMovesTheJointOfASkin(t *testing.T) {
	up := track{node: 1, path: "translation", times: []float32{0, 1}, values: []float32{0, 5, 0, 0, 9, 0}}
	stage := playedStage(t, animScene{nodes: 2, skin: true}, up)
	stage.Play(30)
	worlds := make([]float32, 16*stage.MatrixCount())
	stage.Worlds(worlds)
	// The joint is at (0,7,0) half way; its matrix is that translation times the inverse bind (0,-1,0).
	joint := worlds[16*2+12 : 16*2+15]
	if !equal(joint, []float32{0, 6, 0}) {
		t.Fatalf("joint matrix translation = %v, want [0 6 0]", joint)
	}
}

func morphWeights(values ...float32) track {
	times := make([]float32, len(values))
	for i := range times {
		times[i] = float32(i)
	}
	return track{node: 0, path: "weights", times: times, values: values}
}

func TestStagePlayMovesTheVerticesByTheAnimatedMorphWeights(t *testing.T) {
	stage := playedStage(t, animScene{nodes: 1, morph: true}, morphWeights(0, 1))
	stage.Play(15) // the weight is 0.25
	got := stage.Vertices[StageVertexStride : StageVertexStride+3]
	if !equal(got, []float32{1.5, 0, 0}) {
		t.Fatalf("vertex 1 = %v, want (1,0,0) + 0.25 * (2,0,0) = [1.5 0 0]", got)
	}
	morphed := stage.Morphed()
	if len(morphed) != 1 || morphed[0] != (VertexRange{First: 0, Count: 3}) {
		t.Fatalf("Morphed() = %v, want the 3 vertices of the primitive", morphed)
	}
	stage.Play(15)
	if len(stage.Morphed()) != 0 {
		t.Fatalf("Morphed() = %v on a tick that changed no weight, want none", stage.Morphed())
	}
}

func TestStagePlayLeavesTheVerticesAloneWhenTheWeightsReturnToZero(t *testing.T) {
	stage := playedStage(t, animScene{nodes: 1, morph: true}, morphWeights(0, 1, 0))
	stage.Play(60)
	stage.Play(120) // back to 0 on the last key
	got := stage.Vertices[StageVertexStride : StageVertexStride+3]
	if !equal(got, []float32{1, 0, 0}) {
		t.Fatalf("vertex 1 = %v at weight 0, want the unmorphed [1 0 0]", got)
	}
}

func TestStagePlayUsesTheNodesOwnWeightsInsteadOfTheMeshs(t *testing.T) {
	stage := playedStage(t, animScene{nodes: 1, morph: true, nodeWeights: []any{0.5}}, morphWeights(0.5, 0.5))
	// The node's 0.5 is the rest value: the first ParseStage already applied it.
	got := stage.Vertices[StageVertexStride : StageVertexStride+3]
	if !equal(got, []float32{2, 0, 0}) {
		t.Fatalf("vertex 1 = %v at the node's rest weight 0.5, want [2 0 0]", got)
	}
}

func TestStagePlayAllocatesNothingAndMovesEveryKindOfChannel(t *testing.T) {
	s := float32(sqrtHalf)
	tracks := []track{
		slide(0, 1),
		{node: 1, path: "rotation", times: []float32{0, 1}, values: []float32{s, 0, 0, s, 0, 0, 0, -1}},
		{node: 1, path: "scale", interp: "STEP", times: []float32{0, 1}, values: []float32{1, 1, 1, 2, 2, 2}},
		{node: 1, path: "translation", interp: "CUBICSPLINE", times: []float32{0, 1}, values: []float32{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 10, 0, 0, 0, 0, 0}},
		morphWeights(0, 1),
	}
	stage := playedStage(t, animScene{nodes: 2, morph: true}, tracks...)
	worlds := make([]float32, 16*stage.MatrixCount())
	tick := 0
	allocs := testing.AllocsPerRun(200, func() {
		tick++
		stage.Play(tick)
		stage.Worlds(worlds)
		_ = stage.Morphed()
	})
	if allocs != 0 {
		t.Fatalf("Play allocated %v times per tick, want 0", allocs)
	}
}

func TestParseStageRefusesAnAnimationWhoseValuesDoNotMatchItsKeys(t *testing.T) {
	short := track{node: 0, path: "translation", times: []float32{0, 1, 2}, values: []float32{0, 0, 0, 1, 0, 0}}
	_, err := ParseStage(animatedStage(t, animScene{nodes: 1}, short))
	if err == nil || !strings.Contains(err.Error(), "keys") {
		t.Fatalf("err = %v, want a refusal that names the keys", err)
	}
}

func TestParseStageRefusesKeysThatDoNotGrow(t *testing.T) {
	flat := track{node: 0, path: "translation", times: []float32{0, 0}, values: []float32{0, 0, 0, 1, 0, 0}}
	_, err := ParseStage(animatedStage(t, animScene{nodes: 1}, flat))
	if err == nil || !strings.Contains(err.Error(), "increase") {
		t.Fatalf("err = %v, want a refusal of times that do not increase", err)
	}
}

func TestParseStageRefusesAChannelOnAMissingNode(t *testing.T) {
	_, err := ParseStage(animatedStage(t, animScene{nodes: 1}, track{node: 7, path: "translation", times: []float32{0, 1}, values: []float32{0, 0, 0, 1, 0, 0}}))
	if err == nil || !strings.Contains(err.Error(), "node 7") {
		t.Fatalf("err = %v, want a refusal that names node 7", err)
	}
}

func TestParseStageRefusesMoreAnimationsThanItsLimit(t *testing.T) {
	doc := map[string]any{
		"asset": map[string]any{"version": "2.0"}, "nodes": []any{map[string]any{"mesh": 0}},
		"meshes":    []any{map[string]any{"primitives": []any{map[string]any{"attributes": map[string]any{"POSITION": 0}, "indices": 1, "material": 0}}}},
		"materials": []any{solid(1)}, "scenes": []any{scene(0)},
	}
	b := &builder{}
	b.add(f32s(0, 0, 0, 1, 0, 0, 0, 1, 0), typeF32, "VEC3", 3, nil)
	b.add(u16s(0, 1, 2), typeU16, "SCALAR", 3, nil)
	doc["buffers"], doc["bufferViews"], doc["accessors"] = []any{map[string]any{"byteLength": len(b.bin)}}, b.views, b.accessors
	doc["animations"] = make([]any, MaxStageAnimations+1)
	for i := range doc["animations"].([]any) {
		doc["animations"].([]any)[i] = map[string]any{}
	}
	_, err := ParseStage(assemble(t, doc, b.bin))
	if err == nil || !strings.Contains(err.Error(), "MaxStageAnimations") {
		t.Fatalf("err = %v, want a refusal that names MaxStageAnimations", err)
	}
}

func TestStageUpdateWritesTheMatricesOnlyWhenSomethingMoved(t *testing.T) {
	stage := playedStage(t, animScene{nodes: 1}, slide(0, 1))
	dst := make([]float32, 16*stage.MatrixCount())
	if !stage.Update(0, dst) || dst[0] != 1 {
		t.Fatalf("first Update must write the rest matrices: dst[0] = %v", dst[0])
	}
	dst[12] = -99 // a mark: a write would replace it
	if stage.Update(0, dst) || dst[12] != -99 {
		t.Fatalf("Update(0) again wrote %v, want nothing written", dst[12])
	}
	if !stage.Update(10, dst) || !stageNear(dst[12], 1) {
		t.Fatalf("Update(10) wrote x = %v, want 1 (a tenth of the 6 units of the second)", dst[12])
	}
	dst[12] = -99
	if stage.Update(10, dst) || dst[12] != -99 {
		t.Fatalf("Update(10) again wrote %v, want nothing written", dst[12])
	}
}

func TestStageUpdateWritesNothingForAModelThatDoesNotMove(t *testing.T) {
	still := track{node: 1, path: "translation", interp: "STEP", times: []float32{0, 1}, values: []float32{0, 5, 0, 0, 5, 0}}
	stage := playedStage(t, animScene{nodes: 2}, still)
	dst := make([]float32, 16*stage.MatrixCount())
	stage.Update(0, dst)
	dst[12] = -99
	for tick := 1; tick < 100; tick++ {
		if stage.Update(tick, dst) {
			t.Fatalf("a model whose channels hold its rest pose moved at tick %d", tick)
		}
	}
}
