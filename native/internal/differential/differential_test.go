package differential

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"testing/fstest"

	enginediff "github.com/openkakutou/engine/v2/differential"
	"github.com/openkakutou/engine/v2/hitdetect"
	"github.com/openkakutou/engine/v2/input"

	"github.com/openkakutou/game/native/internal/game"
	"github.com/openkakutou/lifebar/view"
)

const (
	matchesDir   = "../../testdata/differential"
	referenceDir = "../../testdata/reference"
)

func TestDifferential_RecordedMatches(t *testing.T) {
	dirs, err := filepath.Glob(filepath.Join(matchesDir, "*"))
	if err != nil {
		t.Fatal(err)
	}
	if len(dirs) == 0 {
		t.Fatal("no match folder")
	}
	for _, dir := range dirs {
		t.Run(filepath.Base(dir), func(t *testing.T) {
			res, err := CompareMatch(dir, os.DirFS(referenceDir))
			if err != nil {
				t.Fatal(err)
			}
			t.Log(Report(res))
			b, ok, err := enginediff.ReadBaseline(dir)
			if err != nil {
				t.Fatal(err)
			}
			if !ok {
				t.Fatalf("%s has no baseline.json", dir)
			}
			if err := enginediff.CheckBaseline(dir, res, b); err != nil {
				t.Fatalf("%v\nIn this repo, the command is: cd native && go run ./cmd/game-trace compare -update-baseline testdata/differential/%s", err, filepath.Base(dir))
			}
		})
	}
}

// frame is a frame of the game's fields at tick, both fighters idle.
func frame(tick int) Frame {
	f := Frame{Frame: enginediff.Frame{Tick: tick, RoundState: 2}, Camera: Camera{Zoom: 1}, Timer: 5940}
	f.P = make([]enginediff.Fighter, 2)
	for side := range f.P {
		f.P[side] = enginediff.Fighter{StateNo: 0, Life: 1000, MoveType: "I", StateType: "S"}
	}
	return f
}

func TestCompare_IdenticalTracesHaveNoDivergence(t *testing.T) {
	traces := []Frame{frame(1), frame(2)}

	res := Compare(traces, traces)

	if res.First != nil || res.IdenticalFrames != 2 || res.MatchingFrames != 2 {
		t.Fatalf("got %+v, want 2 identical frames and no divergence", res)
	}
}

func TestCompare_ReportsTheFirstGameFieldWithBothValues(t *testing.T) {
	ikemen := []Frame{frame(1), frame(2), frame(3)}
	game := []Frame{frame(1), frame(2), frame(3)}
	game[1].Camera.Y = -3
	game[2].Combo[1] = 2

	res := Compare(ikemen, game)

	want := enginediff.Divergence{Tick: 2, Field: "cam.y", Ikemen: 0.0, Engine: -3.0}
	if res.First == nil || *res.First != want {
		t.Fatalf("first divergence %+v, want %+v", res.First, want)
	}
	if res.IdenticalFrames != 1 || res.MatchingFrames != 1 {
		t.Fatalf("identical %d, matching %d, want 1 and 1", res.IdenticalFrames, res.MatchingFrames)
	}
}

func TestCompare_NamesTheSideOfACombo(t *testing.T) {
	ikemen := []Frame{frame(1)}
	game := []Frame{frame(1)}
	game[0].Combo[1] = 2

	res := Compare(ikemen, game)

	if res.First == nil || res.First.Side != "P2" || res.First.Field != "cb" {
		t.Fatalf("first divergence %+v, want P2 cb", res.First)
	}
}

func TestCompare_FighterFieldsComeBeforeTheGameFields(t *testing.T) {
	ikemen := []Frame{frame(1)}
	game := []Frame{frame(1)}
	game[0].Timer = 1
	game[0].P[0].Life = 900

	res := Compare(ikemen, game)

	if res.First == nil || res.First.Side != "P1" || res.First.Field != "life" {
		t.Fatalf("first divergence %+v, want P1 life", res.First)
	}
}

func TestCompare_FloatsWithinTheToleranceAreEqual(t *testing.T) {
	ikemen := []Frame{frame(1)}
	game := []Frame{frame(1)}
	game[0].Camera.X = 0.0005

	if res := Compare(ikemen, game); res.First != nil {
		t.Fatalf("first divergence %+v, want none", res.First)
	}
}

func TestCompare_AMissingFrameIsADivergence(t *testing.T) {
	cases := map[string]struct {
		ikemen, game []Frame
		want         enginediff.Divergence
	}{
		"game shorter":   {[]Frame{frame(1), frame(2)}, []Frame{frame(1)}, enginediff.Divergence{Tick: 2, Field: "frame", Ikemen: "present", Engine: "missing"}},
		"ikemen shorter": {[]Frame{frame(1)}, []Frame{frame(1), frame(2)}, enginediff.Divergence{Tick: 2, Field: "frame", Ikemen: "missing", Engine: "present"}},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			res := Compare(c.ikemen, c.game)

			if res.First == nil || *res.First != c.want || res.Frames != 2 {
				t.Fatalf("got %+v (first %+v), want 2 frames and %+v", res, res.First, c.want)
			}
		})
	}
}

func TestReport_NamesTheGameValue(t *testing.T) {
	res := enginediff.Result{Frames: 3, IdenticalFrames: 1, MatchingFrames: 2,
		First: &enginediff.Divergence{Tick: 2, Field: "tr", Ikemen: 5940, Engine: 5939}}

	got := Report(res)

	want := "1 of 3 frames identical before the first divergence, 2 of 3 matching overall; first divergence at tick 2, round tr: ikemen 5940, game 5939"
	if got != want {
		t.Fatalf("Report = %q, want %q", got, want)
	}
	if got := Report(enginediff.Result{Frames: 3, IdenticalFrames: 3, MatchingFrames: 3}); got != "3 frames identical" {
		t.Fatalf("Report without divergence = %q", got)
	}
}

func TestParseStdout_ReadsTheDumpLinesOnly(t *testing.T) {
	out := "Using OpenGL\nIKEMEN_DUMP:{\"t\":1,\"rs\":0,\"cam\":{\"x\":2.5,\"y\":-1,\"z\":1},\"tr\":5940,\"cb\":[0,3],\"rw\":[1,0]}\nokgame: enterReplay true\n"

	frames, err := ParseStdout(strings.NewReader(out))

	if err != nil {
		t.Fatal(err)
	}
	want := Frame{Frame: enginediff.Frame{Tick: 1}, Camera: Camera{X: 2.5, Y: -1, Zoom: 1}, Timer: 5940, Combo: [2]int{0, 3}, Wins: [2]int{1, 0}}
	if len(frames) != 1 || !reflect.DeepEqual(frames[0], want) {
		t.Fatalf("frames %+v, want [%+v]", frames, want)
	}
}

func TestParseStdout_Errors(t *testing.T) {
	for name, out := range map[string]string{
		"no dump line": "Using OpenGL\n",
		"broken JSON":  "IKEMEN_DUMP:{\"t\":\n",
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := ParseStdout(strings.NewReader(out)); err == nil {
				t.Fatal("no error")
			}
		})
	}
}

func TestTrace_WriteThenReadGivesTheSameFrames(t *testing.T) {
	frames := []Frame{frame(1), frame(2)}
	frames[1].Camera.X = 12.25
	var buf strings.Builder

	if err := WriteTrace(&buf, frames); err != nil {
		t.Fatal(err)
	}
	got, err := ReadTrace(strings.NewReader(buf.String()))

	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || !reflect.DeepEqual(got[1], frames[1]) {
		t.Fatalf("read %+v, want %+v", got, frames)
	}
}

// TestRecorder_KeysAreTheFrameJSONNames keeps okgame.lua and Frame in step:
// each game key the module writes, with the Ikemen GO function it reads, is
// a JSON name of Frame or Camera.
func TestRecorder_KeysAreTheFrameJSONNames(t *testing.T) {
	lua := mustRead(t, "../../differential/record/okgame.lua")
	written := map[string]string{
		"cam": `cam\s*=\s*\{`, "x": `x\s*=\s*cameraPosX\(\)`, "y": `y\s*=\s*cameraPosY\(\)`, "z": `z\s*=\s*cameraZoom\(\)`,
		"tr": `tr\s*=\s*timeRemaining\(\)`, "cb": `out\.cb,\s*comboCount\(\)`, "rw": `out\.rw,\s*roundsWon\(\)`, "sc": `out\.sc,\s*score\(\)`,
	}
	names := map[string]bool{}
	for _, typ := range []reflect.Type{reflect.TypeOf(Frame{}), reflect.TypeOf(Camera{})} {
		for i := 0; i < typ.NumField(); i++ {
			name, _, _ := strings.Cut(typ.Field(i).Tag.Get("json"), ",")
			names[name] = true
		}
	}
	for key, pattern := range written {
		if !regexp.MustCompile(pattern).MatchString(lua) {
			t.Errorf("okgame.lua does not write %q (%s)", key, pattern)
		}
		if !names[key] {
			t.Errorf("%q is not a JSON name of Frame or Camera", key)
		}
	}
}

// TestRecorder_WritesEveryFighterField keeps okgame.lua's fighter table in
// step with the engine's Fighter, which the game's frames embed.
func TestRecorder_WritesEveryFighterField(t *testing.T) {
	lua := mustRead(t, "../../differential/record/okgame.lua")
	typ := reflect.TypeOf(enginediff.Fighter{})
	for i := 0; i < typ.NumField(); i++ {
		key := typ.Field(i).Tag.Get("json")
		if !regexp.MustCompile(`[{,]\s*` + key + ` = `).MatchString(lua) {
			t.Errorf("okgame.lua writes no fighter key %q", key)
		}
	}
}

// TestCompare_FloatToleranceIsTheEngines keeps the game's fields compared
// with the tolerance the engine uses for the fighters' fields.
func TestCompare_FloatToleranceIsTheEngines(t *testing.T) {
	for _, delta := range []float64{floatTolerance * 0.9, floatTolerance * 1.1} {
		ikemen, game := frame(1), frame(1)
		game.P[0].X = delta
		engineEqual := enginediff.Compare([]enginediff.Frame{ikemen.Frame}, []enginediff.Frame{game.Frame}).First == nil
		if got := equal(0.0, delta); got != engineEqual {
			t.Errorf("a difference of %v: game equal %v, engine equal %v", delta, got, engineEqual)
		}
	}
}

func TestReadTrace_RejectsAnUnknownKey(t *testing.T) {
	if _, err := ReadTrace(strings.NewReader("{\"t\":1,\"camera\":{}}\n")); err == nil {
		t.Fatal("no error for an unknown key")
	}
}

func mustRead(t *testing.T, path string) string {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

func TestRunGame_OneFramePerScriptFrameThroughTheIntro(t *testing.T) {
	m, err := enginediff.LoadMatch(filepath.Join(matchesDir, "kfm-mirror"))
	if err != nil {
		t.Fatal(err)
	}
	m.Script = m.Script[:30]

	frames, err := RunGame(m, os.DirFS(referenceDir))

	if err != nil {
		t.Fatal(err)
	}
	if len(frames) != 30 || frames[0].Tick != 1 || frames[29].Tick != 30 || len(frames[0].P) != 2 {
		t.Fatalf("%d frames, want ticks 1 to 30", len(frames))
	}
	first := frames[0]
	if first.Timer != 99*60 || first.Camera != (Camera{Zoom: 1}) || first.P[0].X != -70 || first.P[1].X != 70 {
		t.Fatalf("first frame %+v, want a full timer, the camera at 0 and both fighters at their start", first)
	}
}

func TestRunGame_Errors(t *testing.T) {
	m, err := enginediff.LoadMatch(filepath.Join(matchesDir, "kfm-mirror"))
	if err != nil {
		t.Fatal(err)
	}
	reference := os.DirFS(referenceDir)
	noCommon := fstest.MapFS{}
	for _, name := range []string{"chars/kfm/kfm.def", "chars/kfm/kfm.cns", "chars/kfm/kfm.cmd", "chars/kfm/kfm.air", "chars/kfm/kfm.sff", "chars/kfm/kfm.snd", "stages/stage0.def", "stages/stage0.sff"} {
		noCommon[name] = &fstest.MapFile{Data: []byte(mustRead(t, filepath.Join(referenceDir, name)))}
	}
	cases := map[string]struct {
		edit    func(*enginediff.Match)
		content fs.FS
		want    string
	}{
		"missing stage":     {func(m *enginediff.Match) { m.Stage = "stages/none.def" }, reference, "stages/none.def"},
		"missing character": {func(m *enginediff.Match) { m.P2 = "chars/none/none.def" }, reference, "chars/none/none.def"},
		"no common states":  {func(*enginediff.Match) {}, noCommon, "state files not found"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			run := m
			c.edit(&run)
			_, err := RunGame(run, c.content)
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Fatalf("error %v, want one naming %q", err, c.want)
			}
		})
	}
}

func TestCompareMatch_TraceErrors(t *testing.T) {
	cases := map[string]struct {
		trace *string
		want  string
	}{
		"no trace":     {nil, "Ikemen GO trace"},
		"empty trace":  {ptr(""), "ikemen.jsonl: the trace has no frame"},
		"broken trace": {ptr("{\"t\":\n"), "ikemen.jsonl: trace line 1"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			for _, file := range []string{"match.json", "inputs.txt"} {
				if err := os.WriteFile(filepath.Join(dir, file), []byte(mustRead(t, filepath.Join(matchesDir, "kfm-mirror", file))), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			if c.trace != nil {
				if err := os.WriteFile(filepath.Join(dir, traceFile), []byte(*c.trace), 0o644); err != nil {
					t.Fatal(err)
				}
			}

			_, err := CompareMatch(dir, os.DirFS(referenceDir))

			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Fatalf("error %v, want one containing %q", err, c.want)
			}
		})
	}
}

func ptr(s string) *string { return &s }

// TestRunGame_CombosGoToTheAttackingSide plays the recorded kfm mirror,
// where P1 lands the first hit: the combo is P1's, P2's stays 0.
func TestRunGame_CombosGoToTheAttackingSide(t *testing.T) {
	m, err := enginediff.LoadMatch(filepath.Join(matchesDir, "kfm-mirror"))
	if err != nil {
		t.Fatal(err)
	}

	frames, err := RunGame(m, os.DirFS(referenceDir))

	if err != nil {
		t.Fatal(err)
	}
	for _, f := range frames {
		if f.Combo == [2]int{} {
			continue
		}
		if f.Combo[0] == 0 || f.Combo[1] != 0 || f.P[1].MoveType != "H" {
			t.Fatalf("first combo at tick %d: %v with P2 move type %q, want P1's while P2 is hit", f.Tick, f.Combo, f.P[1].MoveType)
		}
		return
	}
	t.Fatal("no frame with a combo")
}

// TestRunGame_ComboCountIsIkemenGOsOnEveryRecordedFrame compares the combo
// count with the recording of Ikemen GO's comboCount (nightly 35d1f0d), where
// the first hit at tick 237 is guarded (count 0) and the combos follow.
func TestRunGame_ComboCountIsIkemenGOsOnEveryRecordedFrame(t *testing.T) {
	dir := filepath.Join(matchesDir, "kfm-mirror")
	m, err := enginediff.LoadMatch(dir)
	if err != nil {
		t.Fatal(err)
	}
	file, err := os.Open(filepath.Join(dir, "ikemen.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	recorded, err := ReadTrace(file)
	if err != nil {
		t.Fatal(err)
	}

	frames, err := RunGame(m, os.DirFS(referenceDir))

	if err != nil {
		t.Fatal(err)
	}
	counted := 0
	for i, want := range recorded {
		if frames[i].Combo != want.Combo {
			t.Fatalf("tick %d: combo %v, Ikemen GO %v", want.Tick, frames[i].Combo, want.Combo)
		}
		if want.Combo != [2]int{} {
			counted++
		}
	}
	if counted == 0 {
		t.Fatal("the recording has no combo, the comparison proves nothing")
	}
}

// recordedTrace is the Ikemen GO recording of the match folder called name.
func recordedTrace(t *testing.T, name string) []Frame {
	t.Helper()
	file, err := os.Open(filepath.Join(matchesDir, name, "ikemen.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	recorded, err := ReadTrace(file)
	if err != nil {
		t.Fatal(err)
	}
	return recorded
}

// pushedTicks are the ticks of kfm-mirror where Ikemen GO's camera follows
// the jumping fighter's height of the tick before: the fighters were pushed
// apart (P1's x moves at 423 to 425), and a pushed fighter's interpolated
// position is its old one (char.go:13003-13010, 14673).
var pushedTicks = map[int]bool{424: true, 425: true, 426: true}

// TestStageCamera_StepGivesIkemenGOsCameraHeightOnEveryRecordedFrame feeds the
// camera the fighters' recorded heights and compares its height with the
// recording of Ikemen GO's cameraPosY (nightly 35d1f0d): 86 of kfm-mirror's
// 1015 frames have it off 0, the first at tick 422.
func TestStageCamera_StepGivesIkemenGOsCameraHeightOnEveryRecordedFrame(t *testing.T) {
	m, err := enginediff.LoadMatch(filepath.Join(matchesDir, "kfm-mirror"))
	if err != nil {
		t.Fatal(err)
	}
	st, err := game.LoadStage(os.DirFS(referenceDir), m.Stage)
	if err != nil {
		t.Fatal(err)
	}
	cam := game.NewStageCamera(st, game.CameraTension(st), game.FighterScale(st), game.FighterSpace)
	recorded := recordedTrace(t, "kfm-mirror")
	byTick := map[int]Frame{}
	for _, f := range recorded {
		byTick[f.Tick] = f
	}
	state := cam.Start(game.CameraState{})
	raised := 0
	for i, want := range recorded {
		heights := want
		if pushedTicks[want.Tick] {
			heights = byTick[want.Tick-1]
		}
		highest := min(heights.P[0].Y, heights.P[1].Y)
		lowest := max(heights.P[0].Y, heights.P[1].Y)
		state = cam.Step(state, game.CameraTargets{Highest: float32(highest), Lowest: float32(lowest), HasY: true}, i == 0)
		if math.Abs(float64(state.Y)-want.Camera.Y) > floatTolerance {
			t.Fatalf("tick %d: camera y %v, Ikemen GO %v", want.Tick, state.Y, want.Camera.Y)
		}
		if want.Camera.Y != 0 {
			raised++
		}
	}
	if len(recorded) != 1015 || raised != 86 {
		t.Fatalf("%d frames, %d with the camera off 0, want 1015 and 86: the comparison proves nothing", len(recorded), raised)
	}
}

// TestStageCamera_FollowGivesIkemenGOsCameraToTheLastBitWhileItsZoomDrifts replays ticks 736 to 800 of
// probe-match-throws, where the camera of a stage that does not zoom walks left after the fighter Kfm
// (whose body is 37 wide, the camera following the position it had the tick before) and Ikemen GO's
// zoom slides from 1 to 0.9999995 under float32 rounding: its x, height and zoom, equal as float32
// on every tick.
func TestStageCamera_FollowGivesIkemenGOsCameraToTheLastBitWhileItsZoomDrifts(t *testing.T) {
	const first, last, bodyWidth = 736, 800, 37
	m, err := enginediff.LoadMatch(filepath.Join(matchesDir, "probe-match-throws"))
	if err != nil {
		t.Fatal(err)
	}
	st, err := game.LoadStage(os.DirFS(referenceDir), m.Stage)
	if err != nil {
		t.Fatal(err)
	}
	cam := game.NewStageCamera(st, game.CameraTension(st), game.FighterScale(st), game.FighterSpace)
	byTick := map[int]Frame{}
	for _, f := range recordedTrace(t, "probe-match-throws") {
		byTick[f.Tick] = f
	}
	// The ground a step has set, then the camera where the recording has it the tick before.
	state := cam.Follow(cam.Start(game.CameraState{}), game.CameraTargets{}, true)
	before := byTick[first-1].Camera
	state.X, state.Y, state.Scale, state.Free = float32(before.X), float32(before.Y), float32(before.Zoom), 0

	drifted := 0
	for tick := first; tick <= last; tick++ {
		want := byTick[tick].Camera
		leftest := float32(byTick[tick-1].P[1].X)
		targets := game.CameraTargets{Leftest: leftest, Rightest: leftest + bodyWidth, HasX: true, HasY: true}
		state = cam.Follow(state, targets, false)
		if state.X != float32(want.X) || state.Y != float32(want.Y) || state.Scale != float32(want.Zoom) {
			t.Fatalf("tick %d: camera x %v y %v zoom %v, Ikemen GO %v %v %v", tick, state.X, state.Y, state.Scale, float32(want.X), float32(want.Y), float32(want.Zoom))
		}
		if state.Scale != 1 {
			drifted++
		}
	}
	if drifted != 43 {
		t.Fatalf("the zoom is off 1 on %d ticks, want 43: the comparison proves nothing", drifted)
	}
}

// The game's own match rises with the jumping fighter as Ikemen GO's camera
// does until the tick where it differs: the engine does not report which
// fighters were pushed, so the camera follows the height of 424 instead of
// 423 (the first divergence of kfm-mirror, docs/differential.md).
func TestRunGame_CameraHeightIsIkemenGOsUntilTheFightersArePushed(t *testing.T) {
	m, err := enginediff.LoadMatch(filepath.Join(matchesDir, "kfm-mirror"))
	if err != nil {
		t.Fatal(err)
	}
	recorded := recordedTrace(t, "kfm-mirror")

	frames, err := RunGame(m, os.DirFS(referenceDir))

	if err != nil {
		t.Fatal(err)
	}
	for i, want := range recorded {
		if want.Tick >= 424 {
			break
		}
		if math.Abs(frames[i].Camera.Y-want.Camera.Y) > floatTolerance {
			t.Fatalf("tick %d: camera y %v, Ikemen GO %v", want.Tick, frames[i].Camera.Y, want.Camera.Y)
		}
	}
	if frames[422].Camera.Y == 0 {
		t.Fatalf("tick 423: camera y 0, want it raised as Ikemen GO's %v", recorded[422].Camera.Y)
	}
}

// The camera's x, y and zoom on the stages that zoom (docs/differential.md) are
// Ikemen GO's on every frame, the pushed fighters' lag included: the camera
// follows the position the engine gives each fighter (InterPos). The zoom
// differs by 0.0001 at most; zoomed is how many frames Ikemen GO is zoomed
// out on at least, so that the match proves something.
func TestRunGame_ZoomCameraIsIkemenGOsOnEveryRecordedFrame(t *testing.T) {
	for _, c := range []struct {
		match  string
		zoomed int
	}{
		{"zoomout-mirror", 500},
		{"tensionlow-mirror", 500},
		{"zoomin-mirror", 1000},
		{"starts-mirror", 60},
	} {
		t.Run(c.match, func(t *testing.T) {
			m, err := enginediff.LoadMatch(filepath.Join(matchesDir, c.match))
			if err != nil {
				t.Fatal(err)
			}
			recorded := recordedTrace(t, c.match)
			frames, err := RunGame(m, os.DirFS(referenceDir))
			if err != nil {
				t.Fatal(err)
			}
			zoomed := 0
			for i, want := range recorded {
				got := frames[i].Camera
				if math.Abs(got.Zoom-want.Camera.Zoom) > 1e-4 || math.Abs(got.X-want.Camera.X) > floatTolerance || math.Abs(got.Y-want.Camera.Y) > floatTolerance {
					t.Fatalf("tick %d: camera %+v, Ikemen GO %+v", want.Tick, got, want.Camera)
				}
				if want.Camera.Zoom != 1 {
					zoomed++
				}
			}
			if zoomed < c.zoomed {
				t.Errorf("Ikemen GO zoomed on only %d frames: the match proves little", zoomed)
			}
		})
	}
}

func TestSnapshot_CarriesEachSidesRoundsWon(t *testing.T) {
	m, err := enginediff.LoadMatch(filepath.Join(matchesDir, "kfm-mirror"))
	if err != nil {
		t.Fatal(err)
	}
	match := newMatch(t, m)
	match.Wins[1] = make([]view.Win, 2)

	f := snapshot(7, match)

	if f.Wins != [2]int{0, 2} || f.Tick != 7 {
		t.Fatalf("wins %v at tick %d, want [0 2] at tick 7", f.Wins, f.Tick)
	}
}

// TestReferenceFixtures_MatchTheirProvenance checks every file of the
// reference folder against PROVENANCE.md: its SHA-256, and no file unlisted.
func TestReferenceFixtures_MatchTheirProvenance(t *testing.T) {
	listed := map[string]string{}
	row := regexp.MustCompile(`^\| (\S+) \| ([0-9a-f]{64}) \|`)
	for _, line := range strings.Split(mustRead(t, filepath.Join(referenceDir, "PROVENANCE.md")), "\n") {
		if m := row.FindStringSubmatch(line); m != nil {
			listed[m[1]] = m[2]
		}
	}
	err := filepath.WalkDir(referenceDir, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, _ := filepath.Rel(referenceDir, path)
		rel = filepath.ToSlash(rel)
		if rel == "PROVENANCE.md" {
			return nil
		}
		want, ok := listed[rel]
		if !ok {
			t.Errorf("%s is not listed in PROVENANCE.md", rel)
			return nil
		}
		sum := sha256.Sum256([]byte(mustRead(t, path)))
		if got := hex.EncodeToString(sum[:]); got != want {
			t.Errorf("%s: sha256 %s, PROVENANCE.md has %s", rel, got, want)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

// newMatch builds the game's match for m as RunGame does.
func newMatch(t *testing.T, m enginediff.Match) *game.Match {
	t.Helper()
	content := os.DirFS(referenceDir)
	st, err := game.LoadStage(content, m.Stage)
	if err != nil {
		t.Fatal(err)
	}
	f, err := game.LoadFighter(content, m.P1, commonDir)
	if err != nil {
		t.Fatal(err)
	}
	match, err := game.NewMatch(f, f, st, game.Setup{Rounds: 1, Seed: m.Seed})
	if err != nil {
		t.Fatal(err)
	}
	return match
}

// TestRunGame_ADrawnRoundIsFollowedByAnother plays a whole round with no
// input: it ends in a time over with equal life, a draw, which decides no
// one-round match, so the next round starts, as Ikemen GO plays it.
func TestRunGame_ADrawnRoundIsFollowedByAnother(t *testing.T) {
	m, err := enginediff.LoadMatch(filepath.Join(matchesDir, "kfm-mirror"))
	if err != nil {
		t.Fatal(err)
	}
	m.Script = make([][enginediff.MaxPlayers]input.TickInput, ikemenRoundSeconds*60+1500)

	frames, err := RunGame(m, os.DirFS(referenceDir))

	if err != nil {
		t.Fatal(err)
	}
	if len(frames) != len(m.Script) {
		t.Fatalf("%d frames, want %d", len(frames), len(m.Script))
	}
	restarts := 0
	for i := 1; i < len(frames); i++ {
		if frames[i].Timer == ikemenRoundSeconds*60 && frames[i-1].Timer == 0 {
			restarts++
		}
	}
	if last := frames[len(frames)-1]; restarts != 1 || last.Wins != [2]int{} {
		t.Fatalf("%d timer restarts, last wins %v: want one new round and no win", restarts, last.Wins)
	}
}

func TestReplayOf_CarriesTheMatchSetupAndEveryScriptTick(t *testing.T) {
	m, err := enginediff.LoadMatch(filepath.Join(matchesDir, "kfm-mirror"))
	if err != nil {
		t.Fatal(err)
	}

	r, err := ReplayOf(m, os.DirFS(referenceDir))

	if err != nil {
		t.Fatal(err)
	}
	data, err := game.EncodeReplay(r)
	if err != nil {
		t.Fatal(err)
	}
	var file struct {
		Stage string
		Setup struct {
			Rounds, TimeLimitSeconds int
			Seed                     int32
			Timings                  struct{ StartWaitTime, CtrlTime, OverTime int }
		}
		Sides [2]struct {
			Characters []string
			Palettes   []int
		}
		Inputs string
	}
	if err := json.Unmarshal(data, &file); err != nil {
		t.Fatal(err)
	}
	// The values are those of testdata/differential/kfm-mirror/match.json.
	if file.Stage != "stages/stage0.def" || file.Sides[0].Characters[0] != "chars/kfm/kfm.def" || file.Sides[1].Characters[0] != "chars/kfm/kfm.def" {
		t.Errorf("stage %q, sides %+v", file.Stage, file.Sides)
	}
	if !slices.Equal(file.Sides[0].Palettes, []int{1}) || !slices.Equal(file.Sides[1].Palettes, []int{2}) {
		t.Errorf("sides %+v, want palette 1 for P1 and 2 for P2, as the recordings dress them", file.Sides)
	}
	if s := file.Setup; s.Rounds != 1 || s.TimeLimitSeconds != 99 || s.Seed != 1234 || s.Timings.StartWaitTime != 30 || s.Timings.CtrlTime != 50 || s.Timings.OverTime != 300 {
		t.Errorf("setup %+v, want 1 round, 99 s, seed 1234 and the match's timings", s)
	}
	if !strings.HasPrefix(file.Inputs, "210 - -\n") {
		t.Errorf("inputs start %q, want the script's first run of 210 idle ticks", file.Inputs[:min(20, len(file.Inputs))])
	}
	total := 0
	for _, line := range strings.Split(strings.TrimSpace(file.Inputs), "\n") {
		n, _ := strconv.Atoi(strings.Fields(line)[0])
		total += n
	}
	if total != len(m.Script) {
		t.Errorf("the replay holds %d ticks, the script %d", total, len(m.Script))
	}
}

func TestReplayOf_RejectsATeamMatch(t *testing.T) {
	m, err := enginediff.LoadMatch(filepath.Join(matchesDir, "kfm-mirror"))
	if err != nil {
		t.Fatal(err)
	}
	m.P3 = m.P1

	if _, err := ReplayOf(m, os.DirFS(referenceDir)); err == nil {
		t.Error("a team match was turned into a replay")
	}
}

// TestReplayOf_PlayedByAFlowGivesRunGamesFrames is the video's premise: the
// game's replay playback advances the match through the same states as
// RunGame, one per tick.
func TestReplayOf_PlayedByAFlowGivesRunGamesFrames(t *testing.T) {
	m, err := enginediff.LoadMatch(filepath.Join(matchesDir, "kfm-mirror"))
	if err != nil {
		t.Fatal(err)
	}
	content := os.DirFS(referenceDir)
	want, err := RunGame(m, content)
	if err != nil {
		t.Fatal(err)
	}
	r, err := ReplayOf(m, os.DirFS(referenceDir))
	if err != nil {
		t.Fatal(err)
	}
	f := game.NewFlow(content, nil, nil, game.DefaultLoader(content, commonDir), nil)
	f.PlayReplay(r)
	if f.Match == nil {
		t.Fatalf("no match: screen %v, %q", f.Screen, f.Message)
	}

	var got []Frame
	for f.Screen == game.ScreenMatch && len(got) < len(want) {
		before := f.ReplayTicks()
		f.Tick([2]input.TickInput{})
		if f.ReplayTicks() != before {
			got = append(got, snapshot(f.ReplayTicks(), f.Match))
		}
	}

	if len(got) < 300 {
		t.Fatalf("%d ticks played, want at least 300 (the intro and the first moves)", len(got))
	}
	for i := range got {
		if !reflect.DeepEqual(got[i], want[i]) {
			t.Fatalf("tick %d: the flow's match is %+v, RunGame's %+v", i+1, got[i], want[i])
		}
	}
}

// A match.json without callTime holds the round and fight calls 60 ticks, the
// engine's own rule; an explicit callTime is kept.
func TestTimings_AMatchWithoutCallTimeHoldsIkemenGOsSixty(t *testing.T) {
	if got := timings(enginediff.Timings{CtrlTime: 50}).CallTime; got != 60 {
		t.Errorf("CallTime without callTime = %d, want 60", got)
	}
	if got := timings(enginediff.Timings{CallTime: 25}).CallTime; got != 25 {
		t.Errorf("CallTime of 25 = %d, want 25", got)
	}
}

// The matches are played with the effects of the prefix GO the game has: a copy that stayed behind would hide what a
// player sees, as a match stopped by the Explods of a broken guard once was.
func TestReference_TheGoEffectsAreTheGames(t *testing.T) {
	for _, name := range []string{"gofx.air", "gofx.def", "gofx.sff", "gofx.snd"} {
		kept, err := os.ReadFile(filepath.Join(referenceDir, "common", "gofx", name))
		if err != nil {
			t.Fatal(err)
		}
		shipped, err := os.ReadFile(filepath.Join("..", "..", "..", "common", "gofx", name))
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(kept, shipped) {
			t.Errorf("%s is not the game's: copy common/gofx to %s/common/gofx", name, referenceDir)
		}
	}
}

// A match whose characters change no box is shown the boxes as before: on every tick of the recorded kfm-mirror the boxes
// drawn are those of the frame, at the size of its character, turned by nothing.
func TestClsnBoxes_OfARecordedMatchAreTheFramesBoxesUnturned(t *testing.T) {
	m, err := enginediff.LoadMatch(filepath.Join(matchesDir, "kfm-mirror"))
	if err != nil {
		t.Fatal(err)
	}
	drawn := 0
	err = play(m, os.DirFS(referenceDir), func(tick int, _ [2]input.TickInput, match *game.Match) {
		for slot := range 2 {
			fr, ok := match.AnimFrame(match.Anim[slot])
			if !ok {
				continue
			}
			facing := match.FighterState(slot).Facing
			ratio, xscale, yscale := match.FighterContext(slot).ClsnScale()
			scale := [2]float64{ratio * xscale, ratio * yscale}
			shapes := game.ClsnBoxes(nil, match.FighterContext(slot), fr.Clsn2, 2, facing, 160, 200)
			if len(shapes) != len(fr.Clsn2) {
				t.Fatalf("tick %d, slot %d: %d boxes drawn, want the frame's %d", tick, slot, len(shapes), len(fr.Clsn2))
			}
			for i, b := range fr.Clsn2 {
				edges := hitdetect.Edges{Left: float64(b.Left), Top: float64(b.Top), Right: float64(b.Right), Bottom: float64(b.Bottom)}
				want := game.ClsnShape{Rect: game.ClsnView(edges, facing, 160, 200, scale), Centre: [2]float64{160, 200}}
				if shapes[i] != want {
					t.Fatalf("tick %d, slot %d, box %d: %+v, want %+v", tick, slot, i, shapes[i], want)
				}
				drawn++
			}
		}
	})
	if err != nil {
		t.Fatal(err)
	}
	if drawn == 0 {
		t.Fatal("no box was drawn, the comparison proves nothing")
	}
}
