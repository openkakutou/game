package matchview

import (
	"image/color"
	"os"
	"testing"

	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/game/native/internal/game"
	"github.com/openkakutou/game/native/internal/testchar"
)

// v1Flow is two SFF v1 fighters (the fixture of testchar: pal1 red, pal2
// green) wearing palettes pal1 and pal2, a few ticks into the round, in a view
// that decodes what it draws.
func v1Flow(t *testing.T) (*View, *game.Flow, *[]remapped) {
	t.Helper()
	fsys := testchar.V1Kfm(t, reference)
	var pair [2]*game.Fighter
	for i := range pair {
		fighter, err := game.LoadFighter(fsys, testchar.Def, "common")
		if err != nil {
			t.Fatal(err)
		}
		fighter.PaletteNo = i + 1
		pair[i] = fighter
	}
	st, err := game.LoadStage(os.DirFS(reference), "stages/stage0.def")
	if err != nil {
		t.Fatal(err)
	}
	m, err := game.NewMatch(pair[0], pair[1], st, game.Setup{Rounds: 3})
	if err != nil {
		t.Fatal(err)
	}
	for range 30 {
		if err := m.Step([2]input.TickInput{}); err != nil {
			t.Fatal(err)
		}
	}
	f := &game.Flow{Match: m, FS: fsys, Stage: st, StageDefPath: "stages/stage0.def"}
	var handed []remapped
	v := New()
	v.LoadLazy(f, func(Key, []color.RGBA, int, int) {}, func(k Key, remap game.Remap, px []color.RGBA, _, _ int) {
		handed = append(handed, remapped{k, remap, px[0]})
	})
	return v, f, &handed
}

type remapped struct {
	sprite Key
	remap  game.Remap
	pixel  color.RGBA
}

// fighterOps are the ops that draw a fighter's own sprite (texture pass) of the sheet.
func fighterOps(l *List, sheet int) []Op { return sprites(l, sheet) }

func TestMatch_ASprite_V1FighterThatRemapsItsFirstPaletteIsDrawnInTheOtherOne(t *testing.T) {
	v, f, handed := v1Flow(t)
	var l List
	v.Match(&l, f)
	for _, op := range fighterOps(&l, 0) {
		if op.Remap.On {
			t.Fatalf("before the remap: sprite %+v is remapped to %+v, want its own palette", op.Sprite, op.Remap)
		}
	}
	f.Match.FighterContext(0).PalRemaps = f.Match.FighterContext(0).PalRemaps.AfterRemapPal([2]int{1, 1}, [2]int{1, 2})
	v.Match(&l, f)
	ops := fighterOps(&l, 0)
	if len(ops) == 0 {
		t.Fatal("no op for fighter 0")
	}
	for _, op := range ops {
		if want := (game.Remap{On: true, Group: 1, Item: 2}); op.Remap != want {
			t.Errorf("after the remap: sprite %+v has remap %+v, want %+v", op.Sprite, op.Remap, want)
		}
	}
	drawn := map[Key]bool{}
	for _, op := range ops {
		drawn[op.Sprite] = true
	}
	if len(*handed) != len(drawn) || len(drawn) == 0 {
		t.Fatalf("%d remapped sprites handed over for %d sprites drawn, want one each", len(*handed), len(drawn))
	}
	for _, h := range *handed {
		if want := (color.RGBA{G: 200, A: 255}); h.pixel != want {
			t.Errorf("remapped sprite %+v pixel = %v, want the green act %v", h.sprite, h.pixel, want)
		}
	}
	// Fighter 1 wears pal2 and did not remap: its sprites are drawn as before.
	for _, op := range fighterOps(&l, 1) {
		if op.Remap.On {
			t.Errorf("fighter 1 sprite %+v is remapped to %+v, want none", op.Sprite, op.Remap)
		}
	}
}

// Dark Phoenix remaps at every tick: a sprite in a palette is handed over once
// and the sheets keep one table per list, however long she stays red.
func TestMatch_ARemapAskedForAtEveryTickIsDecodedOnce(t *testing.T) {
	v, f, handed := v1Flow(t)
	var l List
	for range 50 {
		ctx := f.Match.FighterContext(0)
		ctx.PalRemaps = ctx.PalRemaps.AfterRemapPal([2]int{1, 1}, [2]int{1, 2})
		v.Match(&l, f)
		if err := f.Match.Step([2]input.TickInput{}); err != nil {
			t.Fatal(err)
		}
	}
	seen := map[remappedKey]int{}
	for _, h := range *handed {
		seen[remappedKey{h.sprite, h.remap}]++
	}
	for key, n := range seen {
		if n != 1 {
			t.Errorf("sprite %+v in palette %+v handed over %d times, want once", key.sprite, key.remap, n)
		}
	}
	if len(seen) == 0 {
		t.Error("no remapped sprite handed over")
	}
}

type remappedKey struct {
	sprite Key
	remap  game.Remap
}

// A character that draws one of 12 palettes at random (Saibamen) makes at most
// one copy of a sprite per palette it has.
func TestMatch_TheRemappedCopiesOfASpriteAreBoundedByThePalettesOfItsSheet(t *testing.T) {
	v, f, handed := v1Flow(t)
	var l List
	for tick := range 200 {
		ctx := f.Match.FighterContext(0)
		ctx.PalRemaps = evaluator.PalRemaps(nil).AfterRemapPal([2]int{1, 1}, [2]int{1, 1 + tick%12})
		v.Match(&l, f)
		if err := f.Match.Step([2]input.TickInput{}); err != nil {
			t.Fatal(err)
		}
	}
	perSprite := map[Key]int{}
	for _, h := range *handed {
		perSprite[h.sprite]++
	}
	for sprite, n := range perSprite {
		// The fixture has two palettes: pal1 is the sprite's usual one when
		// fighter 0 wears it, so one copy at most.
		if n > 1 {
			t.Errorf("sprite %+v has %d recoloured copies, want at most 1 (the sheet has two palettes)", sprite, n)
		}
	}
}
