package core

import (
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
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
	// The fixture characters cannot walk, so matches are played on a stage
	// narrow enough to start the fighters within reach of each other.
	arena, err := os.ReadFile(filepath.Join(content, "stages", "arena.def"))
	if err != nil {
		t.Fatal(err)
	}
	close := strings.NewReplacer("leftbound = -160", "leftbound = -6", "rightbound = 160", "rightbound = 6")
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
	press(t, c, "confirm", "down", "down", "confirm", "confirm", "confirm", "confirm", "confirm")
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
	want := map[string]any{"roundsToWin": 2.0, "round": 1.0, "roundEnded": false, "over": false,
		"winner": -1.0, "roundWinner": -1.0, "outcome": "none"}
	for k, v := range want {
		if f.Match[k] != v {
			t.Errorf("%s = %v, want %v", k, f.Match[k], v)
		}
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
