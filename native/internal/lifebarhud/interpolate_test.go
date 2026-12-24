package lifebarhud

import (
	"os"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/openkakutou/game/native/internal/game"
	"github.com/openkakutou/lifebar/view"
)

// interpolatedRoundCall is the test content's full lifebar whose round call is
// the action 9: one sprite of 20 ticks that moves from 0 to -40 pixels along x
// over its first 10 ticks (`Interpolate Offset`), as the default lifebar's
// FIGHT! flies in (Ikemen GO anim.go:219-244).
func interpolatedRoundCall(t *testing.T) *game.HUDLifebar {
	t.Helper()
	def, err := os.ReadFile(content + "/lifebars/full/fight.def")
	if err != nil {
		t.Fatal(err)
	}
	sheet, err := os.ReadFile(content + "/lifebars/full/fight.sff")
	if err != nil {
		t.Fatal(err)
	}
	text := strings.Replace(string(def), "round.default.spr = 12,0", "round.default.anim = 9", 1)
	text += "\n[Begin Action 9]\n12,0, 0,0, 10\nInterpolate Offset\n12,0, -40,0, 10\n"
	fsys := fstest.MapFS{
		"lifebars/moving/fight.def": {Data: []byte(text)},
		"lifebars/moving/fight.sff": {Data: sheet},
	}
	entries, _ := game.DiscoverLifebars(fsys)
	hud, notices := game.SelectLifebar(fsys, entries, "moving")
	if hud == nil {
		t.Fatalf("lifebar not loaded: %v", notices)
	}
	return hud
}

// callSpriteX is the x of the round call's sprite 12,0 when the call has been
// showing for elapsed ticks.
func callSpriteX(t *testing.T, hud *game.HUDLifebar, elapsed int) float32 {
	t.Helper()
	v := view.New(hud.Lifebar, hud.Resources, os.DirFS(content))
	st := view.State{Seconds: view.NoTimeLimit, Round: 1, RoundTicks: -1, FadeOutTicks: -1}
	st.Calls[0] = view.Shown{Call: view.CallRound, Elapsed: elapsed}
	var list view.List
	v.Draw(&list, &st, elapsed+1)
	for _, op := range list.Ops {
		if op.Kind == view.OpSprite && op.Group == 12 && op.Image == 0 {
			return op.X
		}
	}
	t.Fatalf("no sprite 12,0 in the draw list at tick %d", elapsed)
	return 0
}

func TestDraw_TheRoundCallFollowsItsInterpolateOffset(t *testing.T) {
	hud := interpolatedRoundCall(t)
	start := callSpriteX(t, hud, 0)
	middle := callSpriteX(t, hud, 5)
	if middle >= start {
		t.Errorf("the call's sprite is at x=%v after 5 ticks and at x=%v at the first: it must have moved left", middle, start)
	}
}
