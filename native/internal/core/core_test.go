package core

import (
	"encoding/json"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/match"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/openkakutou/character/air"
	"github.com/openkakutou/game/native/internal/game"
	"github.com/openkakutou/game/native/internal/mode"
	"github.com/openkakutou/stage"
)

const content = "../../testdata/content"

// loaded is a Core with the whole testdata content mounted.
func loaded(t *testing.T) *Core {
	t.Helper()
	c := New()
	err := filepath.WalkDir(content, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(content, p)
		if err != nil {
			return err
		}
		if got := decode(t, c.Mount(filepath.ToSlash(rel), data)); got["ok"] != true {
			t.Fatalf("mount %s: %v", rel, got)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	// The fixture characters cannot walk, so matches are played on a stage that
	// starts the fighters within reach of each other.
	arena, err := os.ReadFile(filepath.Join(content, "stages", "arena.def"))
	if err != nil {
		t.Fatal(err)
	}
	close := strings.NewReplacer("leftbound = -160", "p1startx = -6\np1facing = 1\np2startx = 6\np2facing = -1\nleftbound = -6", "rightbound = 160", "rightbound = 6")
	c.Mount("stages/close.def", []byte(close.Replace(string(arena))))
	return c
}

func decode(t *testing.T, s string) map[string]any {
	t.Helper()
	var out map[string]any
	if err := json.Unmarshal([]byte(s), &out); err != nil {
		t.Fatalf("not JSON: %q: %v", s, err)
	}
	return out
}

func reason(t *testing.T, s string) string {
	t.Helper()
	out := decode(t, s)
	if out["ok"] != false {
		t.Fatalf("want an error envelope, got %s", s)
	}
	return out["error"].(map[string]any)["reason"].(string)
}

func TestMount_RejectsInvalidNames(t *testing.T) {
	c := New()
	for _, name := range []string{"", "/abs/x", "../x", "a//b", "a\\b"} {
		if got := reason(t, c.Mount(name, []byte("x"))); !strings.Contains(got, "name") {
			t.Errorf("Mount(%q) reason = %q, want it to name the problem", name, got)
		}
	}
}

// matchOn is a Core whose flow plays a Versus match of the two fixture
// characters on stageDef, the only stage of the roster.
func matchOn(t *testing.T, stageDef string) (*Core, frameOf) {
	t.Helper()
	return matchOnMounted(t, loaded(t), stageDef)
}

// matchOnMounted is matchOn over a Core with the content already mounted.
func matchOnMounted(t *testing.T, c *Core, stageDef string) (*Core, frameOf) {
	t.Helper()
	req := `{"characters":[{"id":"fighter","files":{"def":"chars/fighter/fighter.def"}},{"id":"rival","files":{"def":"chars/rival/rival.def"}}],
"stages":[{"id":"s","files":{"def":"` + stageDef + `"}}],"viewWidth":640,"viewHeight":480}`
	if got := decode(t, c.StartFlow(req)); got["ok"] != true {
		t.Fatalf("startFlow: %v", got)
	}
	enterEntry(t, c, "versus", "confirm", "confirm", "confirm", "confirm")
	f := frame(t, c, `{"elapsedMs":16.7}`)
	for i := 0; f.Screen == "versus" && i < 600; i++ {
		f = frame(t, c, `{"elapsedMs":16.7}`)
	}
	if f.Screen != "match" {
		t.Fatalf("screen %q, want the match", f.Screen)
	}
	return c, f
}

func fighterOf(t *testing.T, f frameOf, side int) map[string]any {
	t.Helper()
	return f.Match["fighters"].([]any)[side].(map[string]any)
}

// The match view the fixtures give: the stage is 6 units either side of the
// origin, so the fighters start there, full health, no power.
func TestSnapshot_ShowsTheMatchTheFlowPlays(t *testing.T) {
	_, f := matchOn(t, "stages/close.def")
	want := map[string]any{"round": 1.0, "roundEnded": false, "over": false,
		"winner": -1.0, "roundWinner": -1.0, "outcome": "none"}
	for k, v := range want {
		if f.Match[k] != v {
			t.Errorf("%s = %v, want %v", k, f.Match[k], v)
		}
	}
	if got, ok := f.Match["roundsToWin"].([]any); !ok || len(got) != 2 || got[0] != 2.0 || got[1] != 2.0 {
		t.Errorf("roundsToWin = %v, want [2 2], each side's", f.Match["roundsToWin"])
	}
	f0, f1 := fighterOf(t, f, 0), fighterOf(t, f, 1)
	if f0["x"] != -6.0 || f1["x"] != 6.0 || f0["facing"] != 1.0 || f1["facing"] != -1.0 ||
		f0["health"] != 1000.0 || f1["health"] != 1000.0 || f0["power"] != 0.0 {
		t.Errorf("fighters = %v, %v", f0, f1)
	}
}

// A thrown fighter showing its thrower's animation (ChangeAnim2) is drawn
// from the thrower's animations and sprites: the snapshot names that side.
func TestSnapshot_CarriesTheSideEachAnimationIsDrawnFrom(t *testing.T) {
	c, _ := matchOn(t, "stages/close.def")
	c.flow.flow.Match.Anim[1].Owner = 0
	f := frame(t, c, `{}`)
	if fighterOf(t, f, 0)["animOwner"] != 0.0 || fighterOf(t, f, 1)["animOwner"] != 0.0 {
		t.Errorf("animOwner = %v, %v; want 0, 0 (P2 shows P1's animation)", fighterOf(t, f, 0)["animOwner"], fighterOf(t, f, 1)["animOwner"])
	}
}

// The HUD fills each bar against the fighter's own maxima: the snapshot
// carries the character's life and power caps.
func TestSnapshot_CarriesEachFightersLifeAndPowerMaxima(t *testing.T) {
	c, _ := matchOn(t, "stages/close.def")
	c.flow.flow.Match.LifeMax[1], c.flow.flow.Match.PowerMax[1] = 1200, 5000
	f := frame(t, c, `{}`)
	p1, p2 := fighterOf(t, f, 0), fighterOf(t, f, 1)
	if p1["lifeMax"] != 1000.0 || p1["powerMax"] != 3000.0 || p2["lifeMax"] != 1200.0 || p2["powerMax"] != 5000.0 {
		t.Errorf("maxima = %v/%v, %v/%v; want 1000/3000, 1200/5000", p1["lifeMax"], p1["powerMax"], p2["lifeMax"], p2["powerMax"])
	}
}

// Each fighter carries the frame its animation shows, so a build draws it
// without resolving the animation itself. The fixtures' stand animation (0)
// is one held frame of sprite 0,0.
func TestSnapshot_CarriesTheFrameEachFighterShows(t *testing.T) {
	_, f := matchOn(t, "stages/close.def")
	for side := 0; side < 2; side++ {
		got := fighterOf(t, f, side)["frame"].(map[string]any)
		want := map[string]any{"group": 0.0, "image": 0.0, "x": 0.0, "y": 0.0, "flip": "", "blend": ""}
		for k, v := range want {
			if got[k] != v {
				t.Errorf("side %d frame %s = %v, want %v", side, k, got[k], v)
			}
		}
	}
}

// A thrown fighter's frame comes from its thrower's animations.
func TestSnapshot_CarriesTheFrameOfTheAnimationOwner(t *testing.T) {
	c, _ := matchOn(t, "stages/close.def")
	fl := c.flow.flow
	// The match shares the character's animation slice: replace an element in place.
	fl.Fighters[0].Char.Animations[0] = air.Animation{Number: 7, Frames: []air.Frame{
		{Group: 30, Image: 3, Time: 3},
		{Group: 31, Image: 4, X: 2, Y: -3, Time: -1, Flip: "H", Blend: "A"},
	}}
	// Three ticks in, the second element shows.
	fl.Match.Anim[1].No, fl.Match.Anim[1].Time, fl.Match.Anim[1].Owner = 7, 3, 0
	got := fighterOf(t, frame(t, c, `{}`), 1)["frame"].(map[string]any)
	want := map[string]any{"group": 31.0, "image": 4.0, "x": 2.0, "y": -3.0, "flip": "H", "blend": "A"}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("frame %s = %v, want %v", k, got[k], v)
		}
	}
}

func TestSnapshot_CarriesNoFrameForAnAnimationTheCharacterLacks(t *testing.T) {
	c, _ := matchOn(t, "stages/close.def")
	c.flow.flow.Match.Anim[0].No = 987654
	f := frame(t, c, `{}`)
	if frameOf0, present := fighterOf(t, f, 0)["frame"]; !present || frameOf0 != nil {
		t.Errorf("frame = %v (present %v), want null", frameOf0, present)
	}
}

// A frame whose flip or blend holds a control character or invalid UTF-8
// (a hand-edited .air) still gives a snapshot the web can parse.
func TestSnapshot_StaysValidJSONWhateverTheFrameFlipAndBlendHold(t *testing.T) {
	c, _ := matchOn(t, "stages/close.def")
	c.flow.flow.Fighters[0].Char.Animations[0].Frames[0].Flip = "H\x01\"\\"
	c.flow.flow.Fighters[0].Char.Animations[0].Frames[0].Blend = "A\xff\xfe"
	raw := c.Frame(`{}`)
	if !json.Valid([]byte(raw)) {
		t.Fatalf("the frame is not valid JSON: %s", raw)
	}
}

// The reference Kung Fu Man's stand animation (kfm.air action 0) shows
// sprite 0,0 for 10 ticks, 0,1 for 7, then 0,2: the snapshot of a started
// match carries the first element, and the element the animation time has
// reached once it has run 20 ticks.
func TestSnapshot_CarriesTheKfmStandFrameAtItsAnimationTime(t *testing.T) {
	c := loaded(t)
	withKFM(t, c)
	for _, name := range []string{"common1.cns.zss", "common.snd", "fightfx.air", "fightfx.sff"} {
		data, err := os.ReadFile(filepath.Join(commonDir, name))
		if err != nil {
			t.Fatal(err)
		}
		c.Mount("common/"+name, data)
	}
	req := `{"characters":[{"id":"kfm","files":{"def":"chars/kfm/kfm.def"}}],
"stages":[{"id":"s","files":{"def":"stages/close.def"}}],"viewWidth":640,"viewHeight":480}`
	if got := decode(t, c.StartFlow(req)); got["ok"] != true {
		t.Fatalf("startFlow: %v", got)
	}
	press(t, c, "confirm", "confirm", "confirm", "confirm", "confirm", "confirm")
	f := frame(t, c, `{"elapsedMs":16.7}`)
	for i := 0; f.Screen == "versus" && i < 600; i++ {
		f = frame(t, c, `{"elapsedMs":16.7}`)
	}
	if f.Screen != "match" {
		t.Fatalf("screen %q, want the match", f.Screen)
	}
	m := c.flow.flow.Match
	m.Anim[0].No, m.Anim[0].Time = 0, 0
	first := fighterOf(t, frame(t, c, `{}`), 0)["frame"].(map[string]any)
	if first["group"] != 0.0 || first["image"] != 0.0 {
		t.Errorf("first element = %v, want sprite 0,0", first)
	}
	m.Anim[0].Time = 20
	later := fighterOf(t, frame(t, c, `{}`), 0)["frame"].(map[string]any)
	if later["group"] != 0.0 || later["image"] != 2.0 {
		t.Errorf("element at tick 20 = %v, want sprite 0,2", later)
	}
}

// A team match's snapshot lists every fighter on the field, in slot order,
// each with its slot and its side (slot 2k+side is member k of a side).
func TestSnapshot_ListsEveryFighterOfATeamMatchWithItsSlotAndSide(t *testing.T) {
	root := "../../testdata/reference"
	kfm, err := game.LoadFighter(os.DirFS(root), "chars/kfm/kfm.def", "common")
	if err != nil {
		t.Fatal(err)
	}
	st := &stage.Stage{StageBoundaries: stage.StageBoundaries{Left: -300, Right: 300}}
	st.PlayerStarts.Players[0] = stage.PlayerStart{X: -70, Facing: 1}
	st.PlayerStarts.Players[1] = stage.PlayerStart{X: 70, Facing: -1}
	st.PlayerStarts.Players[2] = stage.PlayerStart{X: -95, Facing: 1}
	team := game.Team{Mode: mode.TeamSimul, Size: 2}
	sides := [2]game.TeamSide{{Team: team, Fighters: []*game.Fighter{kfm, kfm}}, {Team: game.Team{Mode: mode.TeamSingle, Size: 1}, Fighters: []*game.Fighter{kfm}}}
	m, err := game.NewTeamMatch(sides, st, game.Setup{Rounds: 1})
	if err != nil {
		t.Fatal(err)
	}
	s := &session{match: m, stage: st}
	var reply struct {
		Wins     []int `json:"wins"`
		Fighters []struct {
			Slot, Side, Sheet int
			Standby           bool
			X                 float64
		} `json:"fighters"`
	}
	if err := json.Unmarshal(s.appendSnapshot(nil, 0, false), &reply); err != nil {
		t.Fatal(err)
	}
	// Side 1 has two members, side 2 one: slots 0, 1 and 2 (Ikemen GO places P3 25 behind P1, stage.go:1352).
	want := []struct {
		Slot, Side, Sheet int
		Standby           bool
		X                 float64
	}{{0, 0, 0, false, -70}, {1, 1, 1, false, 70}, {2, 0, 2, false, -95}}
	if len(reply.Fighters) != len(want) {
		t.Fatalf("fighters = %+v, want %d", reply.Fighters, len(want))
	}
	for i, w := range want {
		if reply.Fighters[i] != w {
			t.Errorf("fighter %d = %+v, want %+v", i, reply.Fighters[i], w)
		}
	}
	if len(reply.Wins) != 2 {
		t.Errorf("wins = %v, want one count per side", reply.Wins)
	}
}

// The web only knows the flip tokens H, V and HV: a frame written VH reaches
// it as HV.
func TestSnapshot_SendsTheCanonicalFlipOfAFrameWrittenVH(t *testing.T) {
	c, _ := matchOn(t, "stages/close.def")
	c.flow.flow.Fighters[0].Char.Animations[0].Frames[0].Flip = "VH"
	got := fighterOf(t, frame(t, c, `{}`), 0)["frame"].(map[string]any)
	if got["flip"] != "HV" {
		t.Errorf("flip = %v, want HV", got["flip"])
	}
}

// A fighter written in a 640-wide localcoord (and drawn 0.8 by 1.2 of its size) stands, in the snapshot, where
// its position times 0.5 puts it in the common space, and is drawn at half the
// size of a 320-wide one: the page draws what the core sends and computes
// nothing (engine docs/localcoord.md).
func TestSnapshot_ShowsAFighterOfAnotherLocalcoordInTheCommonSpace(t *testing.T) {
	root := "../../testdata/reference"
	kfm, err := game.LoadFighter(os.DirFS(root), "chars/kfm/kfm.def", "common")
	if err != nil {
		t.Fatal(err)
	}
	wide := *kfm
	wide.Program = kfm.Program.WithLocalcoord(640, 480)
	// size.xscale 0.8 and size.yscale 1.2 on top of the ratio 0.5.
	sized, err := evaluator.ParseConstantFilesAt(640, 480, strings.NewReader("[Size]\nxscale = 0.8\nyscale = 1.2\n"))
	if err != nil {
		t.Fatal(err)
	}
	wide.Program.Constants = sized
	st := &stage.Stage{StageBoundaries: stage.StageBoundaries{Left: -300, Right: 300}}
	st.PlayerStarts.Players[0] = stage.PlayerStart{X: -70, Facing: 1}
	st.PlayerStarts.Players[1] = stage.PlayerStart{X: 70, Facing: -1}
	m, err := game.NewMatch(&wide, kfm, st, game.Setup{Rounds: 1})
	if err != nil {
		t.Fatal(err)
	}
	s := &session{match: m, stage: st}
	var reply struct {
		Fighters []struct {
			X, Y  float64
			Scale [2]float64
		} `json:"fighters"`
	}
	if err := json.Unmarshal(s.appendSnapshot(nil, 0, false), &reply); err != nil {
		t.Fatal(err)
	}
	want := []struct {
		X, Y  float64
		Scale [2]float64
	}{{-70, 0, [2]float64{0.4, 0.6}}, {70, 0, [2]float64{1, 1}}}
	if len(reply.Fighters) != 2 {
		t.Fatalf("fighters = %+v, want 2", reply.Fighters)
	}
	for i, got := range reply.Fighters {
		// The constants are float32: the scale is exact to 1e-6.
		if got.X != want[i].X || got.Y != want[i].Y || math.Abs(got.Scale[0]-want[i].Scale[0]) > 1e-6 || math.Abs(got.Scale[1]-want[i].Scale[1]) > 1e-6 {
			t.Errorf("fighter %d = %+v, want %+v", i, got, want[i])
		}
	}
}

// The snapshot lists what the page draws in the order the game core decided
// (game.Match.DrawOrder): the fighters, player 1's over player 2's.
func TestSnapshot_ListsTheFightersInTheirDrawingOrder(t *testing.T) {
	c, _ := matchOn(t, "stages/close.def")
	var drawn []map[string]any
	for _, d := range frame(t, c, `{}`).Match["drawn"].([]any) {
		drawn = append(drawn, d.(map[string]any))
	}
	if len(drawn) != 2 || drawn[0]["fighter"] != 1.0 || drawn[1]["fighter"] != 0.0 {
		t.Errorf("drawn = %v, want fighter 1 then fighter 0", drawn)
	}
}

// A helper or a projectile is drawn like a fighter: its sheet, its place in
// the common space, its size and the frame of its animation.
func TestSnapshot_WritesAHelperOrProjectileLikeAFighterWithItsSizeAndFrame(t *testing.T) {
	root := "../../testdata/reference"
	kfm, err := game.LoadFighter(os.DirFS(root), "chars/kfm/kfm.def", "common")
	if err != nil {
		t.Fatal(err)
	}
	st := &stage.Stage{StageBoundaries: stage.StageBoundaries{Left: -300, Right: 300}}
	st.PlayerStarts.Players[0] = stage.PlayerStart{X: -70, Facing: 1}
	st.PlayerStarts.Players[1] = stage.PlayerStart{X: 70, Facing: -1}
	m, err := game.NewMatch(kfm, kfm, st, game.Setup{Rounds: 1})
	if err != nil {
		t.Fatal(err)
	}
	s := &session{match: m, stage: st}
	entry := s.appendDrawn(nil, game.Drawn{Kind: game.DrawProjectile, Slot: 1, Pos: match.Position{X: 12.5, Y: 3}, Facing: match.FacingLeft, Scale: [2]float64{1, 1.5}, Anim: 0})
	var got struct {
		Sheet  int
		X, Y   float64
		Scale  [2]float64
		Facing int
		Frame  *struct{ Group, Image int }
	}
	if err := json.Unmarshal(entry, &got); err != nil {
		t.Fatalf("%s: %v", entry, err)
	}
	if got.Sheet != 1 || got.X != 12.5 || got.Y != 3 || got.Scale != [2]float64{1, 1.5} || got.Facing != -1 || got.Frame == nil {
		t.Errorf("entry = %s", entry)
	}
}
