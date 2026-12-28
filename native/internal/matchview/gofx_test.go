package matchview

import (
	"fmt"
	"image/color"
	"os"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/game/native/internal/game"
	"github.com/openkakutou/game/native/internal/testchar"
)

// An explod whose animation has GO before its number is drawn from the sheet of
// those effects, not from the common fightfx, at the size their .def gives.
func TestMatch_AnExplodOfTheGoEffectsIsDrawnFromTheirSheet(t *testing.T) {
	fsys := testchar.V1Kfm(t, reference)
	const states = `
[Statedef -2]
[State -2, go]
type = Explod
trigger1 = numexplod(77) = 0
id = 77
anim = GO 5400
postype = p1
pos = 0, 0
bindtime = -1
removetime = -1
ownpal = 1
`
	def := string(fsys[testchar.Def].Data)
	fsys[testchar.Def].Data = []byte(strings.Replace(def, "[Files]", "[Files]\nst0 = go.cns", 1))
	fsys["chars/kfm/go.cns"] = &fstest.MapFile{Data: []byte(states)}
	for name, source := range map[string]string{"common/fightfx.air": "fightfx.air", "common/fightfx.sff": "fightfx.sff", "common/gofx/gofx.sff": "fightfx.sff"} {
		raw, err := os.ReadFile("../../../common/" + source)
		if err != nil {
			t.Fatal(err)
		}
		fsys[name] = &fstest.MapFile{Data: raw}
	}
	shown := game.LoadCommonEffects(fsys, nil).Anims[0].Frames[0]
	fsys["common/gofx/gofx.def"] = &fstest.MapFile{Data: []byte("[Info]\nprefix = GO\nfx.scale = 2\n[Files]\nsff = gofx.sff\nair = gofx.air\n")}
	fsys["common/gofx/gofx.air"] = &fstest.MapFile{Data: []byte(fmt.Sprintf("[Begin Action 5400]\n%d,%d, 0,0, -1\n", shown.Group, shown.Image))}

	load := func() *game.Fighter {
		fighter, err := game.LoadFighter(fsys, testchar.Def, "common")
		if err != nil {
			t.Fatal(err)
		}
		return fighter
	}
	st, err := game.LoadStage(os.DirFS(reference), "stages/stage0.def")
	if err != nil {
		t.Fatal(err)
	}
	m, err := game.NewMatch(load(), load(), st, game.Setup{Rounds: 1, Effects: game.LoadCommonEffects(fsys, nil)})
	if err != nil {
		t.Fatal(err)
	}
	for range 5 {
		if err := m.Step([2]input.TickInput{}); err != nil {
			t.Fatal(err)
		}
	}
	f := &game.Flow{Match: m, FS: fsys, Stage: st, StageDefPath: "stages/stage0.def"}
	for _, lazy := range []bool{false, true} {
		v := New()
		sizes := map[Key][2]int{}
		upload := func(k Key, _ []color.RGBA, w, h int) { sizes[k] = [2]int{w, h} }
		if lazy {
			v.LoadLazy(f, upload, nil)
		} else {
			v.Load(f, upload)
		}
		var l List
		v.Match(&l, f)
		drawn := sprites(&l, SheetGoFx)
		if len(drawn) != 2 {
			t.Fatalf("lazy %v: %d sprites of the GO effects drawn, want one on each fighter", lazy, len(drawn))
		}
		size := sizes[drawn[0].Sprite]
		width := drawn[0].Quad[1][0] - drawn[0].Quad[0][0]
		if size[0] == 0 || !near(width, 2*float32(size[0])) {
			t.Errorf("lazy %v: drawn %v wide, want twice the sprite's %d", lazy, width, size[0])
		}
	}
}
