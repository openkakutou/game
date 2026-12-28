package matchview

import (
	"fmt"
	"image/color"
	"os"
	"slices"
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
	withStatesAndEffects(t, fsys, states)
	shown := game.LoadCommonEffects(fsys, nil).Anims[0].Frames[0]
	fsys["common/gofx/gofx.def"] = &fstest.MapFile{Data: []byte("[Info]\nprefix = GO\nfx.scale = 2\n[Files]\nsff = gofx.sff\nair = gofx.air\n")}
	fsys["common/gofx/gofx.air"] = &fstest.MapFile{Data: []byte(fmt.Sprintf("[Begin Action 5400]\n%d,%d, 0,0, -1\n", shown.Group, shown.Image))}

	f := flowOf(t, fsys)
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

// withStatesAndEffects adds states to the character of fsys, and the common effects of the game to its files.
func withStatesAndEffects(t *testing.T, fsys fstest.MapFS, states string) {
	t.Helper()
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
}

// flowOf is a match of the character of fsys against itself, 5 ticks in, with the common effects.
func flowOf(t *testing.T, fsys fstest.MapFS) *game.Flow {
	t.Helper()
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
	return &game.Flow{Match: m, FS: fsys, Stage: st, StageDefPath: "stages/stage0.def"}
}

// A common effect keeps the size of its sprite whatever the space of the fighter that shows it (animSpriteSetup,
// v1.0.0, char.go:7397-7414), a hit spark as an Explod.
func TestMatch_ACommonEffectKeepsItsSizeInAnySpace(t *testing.T) {
	fsys := testchar.V1Kfm(t, reference)
	withStatesAndEffects(t, fsys, `
[Statedef -2]
[State -2, common]
type = Explod
trigger1 = numexplod(77) = 0
id = 77
anim = F 0
postype = p1
pos = 0, 0
bindtime = -1
removetime = -1
scale = 2, 1
`)
	f := flowOf(t, fsys)
	v := New()
	sizes := map[Key][2]int{}
	v.Load(f, func(k Key, _ []color.RGBA, w, h int) { sizes[k] = [2]int{w, h} })
	for i := range f.Match.Explods(0) {
		f.Match.Explods(0)[i].Scl = 0.25
	}
	f.Match.Sparks.Live = []game.HitSpark{{Anim: 0, Scl: 0.25, DrawScl: 0.25, Scale: [2]float64{2, 1}}}
	var l List
	v.Match(&l, f)
	drawn := sprites(&l, SheetCommon)
	if len(drawn) != 3 {
		t.Fatalf("%d common sprites drawn, want an explod on each fighter and the spark", len(drawn))
	}
	for i, op := range drawn {
		size := sizes[op.Sprite]
		wide, high := op.Quad[1][0]-op.Quad[0][0], op.Quad[3][1]-op.Quad[0][1]
		if size[0] == 0 || !near(wide, 2*float32(size[0])) || !near(high, float32(size[1])) {
			t.Errorf("effect %d drawn %v by %v, want twice %d by %d", i, wide, high, size[0], size[1])
		}
	}
}

// The tick in which a SuperPause is asked for is drawn bright, then as many as its time are dark (supertimebuffer,
// v1.0.0, system.go:2837-2851).
func TestMatch_ASuperPauseDarkensTheTicksItHolds(t *testing.T) {
	fsys := testchar.V1Kfm(t, reference)
	withStatesAndEffects(t, fsys, `
[Statedef -2]
[State -2, super]
type = SuperPause
trigger1 = var(9) = 7
time = 3
anim = -1
sound = -1

[State -2, count]
type = VarAdd
trigger1 = 1
v = 9
value = 1
`)
	m := flowOf(t, fsys).Match
	asked, dark := 0, []int{}
	for tick := 1; tick <= 12; tick++ {
		if err := m.Step([2]input.TickInput{}); err != nil {
			t.Fatal(err)
		}
		if asked == 0 && m.State.SuperTime == 3 {
			asked = tick
		}
		if m.Brightness() == 0.5 {
			dark = append(dark, tick)
		}
	}
	if asked == 0 || !slices.Equal(dark, []int{asked + 1, asked + 2, asked + 3}) {
		t.Errorf("asked for at tick %d, dark at %v, want the three ticks after it", asked, dark)
	}
}
