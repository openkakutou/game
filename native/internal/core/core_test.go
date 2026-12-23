package core

import (
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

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
	close := strings.NewReplacer("leftbound = -160", "p1startx = -6\np1facing = 1\np2startx = 6\np2facing = -1\nleftbound = -6", "rightbound = 160", "rightbound = 6", "start = 50,30", "start = 50,120\ndelta = 0,0")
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
	if f0["health"] != 1000.0 || f1["health"] != 1000.0 || f0["power"] != 0.0 {
		t.Errorf("fighters = %v, %v", f0, f1)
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
	s := &session{match: m}
	var reply struct {
		Wins     []int `json:"wins"`
		Fighters []struct {
			Slot, Side, Sheet int
			Standby           bool
		} `json:"fighters"`
	}
	if err := json.Unmarshal(s.appendSnapshot(nil, 0, false), &reply); err != nil {
		t.Fatal(err)
	}
	// Side 1 has two members, side 2 one: slots 0, 1 and 2 (Ikemen GO places P3 25 behind P1, stage.go:1352).
	want := []struct {
		Slot, Side, Sheet int
		Standby           bool
	}{{0, 0, 0, false}, {1, 1, 1, false}, {2, 0, 2, false}}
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
