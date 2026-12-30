package core

import (
	"reflect"
	"testing"
	"time"

	"github.com/openkakutou/game/native/internal/game"
	"github.com/openkakutou/game/native/internal/matchview"
)

// Each kind of op is written with the fields it uses and no more, in the order
// scene.go documents (the web reads them by position).
func TestAppendScene_WritesEachOpWithOnlyTheFieldsItUses(t *testing.T) {
	quad := [4][2]float32{{1, 2}, {3, 2}, {3, 4}, {1, 4}}
	l := &matchview.List{
		Ops: []matchview.Op{
			{Kind: matchview.OpRect, Quad: quad, Colour: [4]float32{0, 0, 0, 0.5}},
			{Kind: matchview.OpSprite, Sprite: matchview.Key{Sheet: 1, Group: 5, Image: 7}, Quad: quad, Mirror: game.Mirror{H: true}, Shade: matchview.ShadeAddPass, Blend: game.BlendSub, Colour: [4]float32{1, 1, 1, 1}},
			{Kind: matchview.OpSprite, Sprite: matchview.Key{Sheet: 0, Group: 9, Image: 1}, Quad: quad, Mirror: game.Mirror{V: true}, Remap: game.Remap{On: true, Group: 1, Item: 3}, Colour: [4]float32{1, 1, 1, 0.25}},
			{Kind: matchview.OpSprite, Sprite: matchview.Key{Sheet: -3, Group: 2, Image: 0}, Quad: quad, Shade: matchview.ShadePalFX, Blend: game.BlendAdd, Colour: [4]float32{1, 1, 1, 1},
				Tint: game.Tint{On: true, Mul: [3]float32{1, 0.5, 0.25}, Add: [3]float32{0, 0.125, 0}, Gray: 0.5, Hue: 0.75, Invert: true}},
			{Kind: matchview.OpLayerTiles, Sprite: matchview.Key{Sheet: -4, Group: 0, Image: 2}, Run: matchview.TileRun{X: 10, Y: 30, StepX: 20, BottomX: 11, CountX: 2, CountY: 1, Width: 20, BottomWidth: 22, Height: 40}, Shade: matchview.ShadeGrey, Blend: game.BlendNormal, Colour: [4]float32{1, 1, 1, 0.5}},
			{Kind: matchview.OpLayerTiles, Sprite: matchview.Key{Sheet: -4, Group: 0, Image: 2}, Run: matchview.TileRun{CountX: 1, CountY: 1, Width: 20, BottomWidth: 20, Height: 40}, Shade: matchview.ShadePalFX, Colour: [4]float32{1, 1, 1, 1},
				Tint: game.Tint{On: true, Mul: [3]float32{1, 0, 0}, Gray: 0.75}},
			{Kind: matchview.OpClip, Clip: [4]float32{0, 8, 320, 100}},
			{Kind: matchview.OpNoClip},
			{Kind: matchview.OpStageModel, Front: true},
			{Kind: matchview.OpLifebar, Layer: 2},
		},
		Bodies: []matchview.Body{{Sheet: 1, Matrix: [16]float32{1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1, 0, 160, 220, 0, 1}, Skin: 0, SkinLen: 12, Width: 80, Height: 120.5}},
	}
	want := `{"ops":[` +
		`[0,1,2,3,2,3,4,1,4,0,0,0,0.5],` +
		// flags 1 (mirrored H), mode 1 + 4*2 = 9
		`[1,1,5,7,1,9,1,2,3,2,3,4,1,4,1,1,1,1],` +
		// flags 2 (mirrored V) + 4 (remap), mode 0, the remap after the colour
		`[1,0,9,1,6,0,1,2,3,2,3,4,1,4,1,1,1,0.25,1,3],` +
		// shade 3 + 4*1 = 7, then mul, add, gray, hue, invert
		`[1,-3,2,0,0,7,1,2,3,2,3,4,1,4,1,1,1,1,1,0.5,0.25,0,0.125,0,0.5,0.75,1],` +
		`[2,-4,0,2,2,10,30,20,0,11,0,0,2,0,1,20,22,40,0,1,1,1,0.5],` +
		// the tint after the colour, as a sprite's
		`[2,-4,0,2,3,0,0,0,0,0,0,0,1,0,1,20,20,40,0,1,1,1,1,1,0,0,0,0,0,0.75,0,0],` +
		`[3,0,8,320,100],[4],[5,1],[6,2]` +
		`],"bodies":[[1,1,0,0,0,0,1,0,0,0,0,1,0,160,220,0,1,80,120.5,0,12]]}`
	if got := string(appendScene(nil, l)); got != want {
		t.Errorf("scene =\n%s\nwant\n%s", got, want)
	}
}

// The page is handed each sprite of the match once: a frame names it, the
// first time the match draws it it is decoded, and TakeMatchSprites gives its
// pixels, none twice.
func TestTakeMatchSprites_HandsOverEachDecodedSpriteOnce(t *testing.T) {
	c, _ := matchOn(t, "stages/close.def")
	first := c.TakeMatchSprites()
	if len(first) == 0 {
		t.Fatal("no sprite handed over for a match that draws two fighters")
	}
	seen := map[matchview.Key]bool{}
	for _, sp := range first {
		if len(sp.Pixels) != sp.Width*sp.Height*4 || sp.Width == 0 {
			t.Errorf("sprite %+v: %d bytes for %dx%d", sp.Key, len(sp.Pixels), sp.Width, sp.Height)
		}
		if seen[sp.Key] {
			t.Errorf("sprite %+v handed over twice", sp.Key)
		}
		seen[sp.Key] = true
	}
	if !seen[matchview.Key{Sheet: 0, Group: 0, Image: 0}] || !seen[matchview.Key{Sheet: 1, Group: 0, Image: 0}] {
		t.Errorf("the fighters' stand sprites are not among %v", seen)
	}
	frame(t, c, `{}`)
	if again := c.TakeMatchSprites(); len(again) != 0 {
		t.Errorf("%d sprites handed over again for a frame that draws the same ones", len(again))
	}
}

// A new match starts from nothing: its sprites are handed over again.
func TestTakeMatchSprites_ANewMatchHandsOverItsSpritesAgain(t *testing.T) {
	c, _ := matchOn(t, "stages/close.def")
	c.TakeMatchSprites()
	c.flow.flow.Match, _ = game.NewMatch(c.flow.flow.Fighters[0], c.flow.flow.Fighters[1], c.flow.flow.Stage, c.flow.flow.Match.Setup)
	frame(t, c, `{}`)
	if got := c.TakeMatchSprites(); len(got) == 0 {
		t.Error("the new match's sprites were not handed over")
	}
}

// The page holds the match while the stage's pixels are decoded a slice at a
// time (MatchLoad): the frames do not decode them, they say how many wait, and
// holding the match changes nothing in it.
func TestMatchLoad_DecodesTheStageInSlicesWithoutChangingTheMatch(t *testing.T) {
	play := func(hold bool) ([]frameOf, []MatchSprite) {
		c, first := matchOn(t, "stages/close.def")
		frames := []frameOf{first}
		var sprites []MatchSprite
		for range 40 {
			if hold {
				for c.MatchLoad(time.Millisecond) > 0 {
				}
			}
			sprites = append(sprites, c.TakeMatchSprites()...)
			frames = append(frames, frame(t, c, `{"elapsedMs":16.7}`))
		}
		return frames, sprites
	}
	held, heldSprites := play(true)
	free, freeSprites := play(false)
	if held[0].Match["loading"].(float64) < 1 {
		t.Fatalf("the first frame of the match says %v sprites wait, want some", held[0].Match["loading"])
	}
	if held[1].Match["loading"] != 0.0 {
		t.Errorf("loading = %v after the slices, want 0", held[1].Match["loading"])
	}
	for i := range held {
		delete(held[i].Match, "loading")
		delete(free[i].Match, "loading")
		if !reflect.DeepEqual(held[i].Match, free[i].Match) {
			t.Fatalf("frame %d differs when the match is held:\n held %v\n free %v", i, held[i].Match, free[i].Match)
		}
	}
	stage := func(sprites []MatchSprite) int {
		n := 0
		for _, sp := range sprites {
			if sp.Key.Sheet == matchview.SheetStage || sp.Key.Sheet == matchview.SheetStageOpaque {
				n++
			}
		}
		return n
	}
	if stage(heldSprites) == 0 || stage(freeSprites) != 0 {
		t.Errorf("stage sprites handed over: %d held, %d free; want some held, none free", stage(heldSprites), stage(freeSprites))
	}
}

// A decoder elsewhere (the web's worker) takes the stage's queued sprites with
// the sheet; the core then has none to decode, and takes back what was not done.
func TestTakeStageJobs_HandsTheQueueAndTheSheetToADecoderElsewhere(t *testing.T) {
	c, first := matchOn(t, "stages/close.def")
	waiting := int(first.Match["loading"].(float64))
	if waiting < 1 {
		t.Fatalf("setup: %d sprites wait", waiting)
	}

	jobs, sheet := c.TakeStageJobs()

	if len(jobs) != waiting || len(sheet) == 0 {
		t.Fatalf("%d jobs and %d sheet bytes, want the %d waiting and the sheet", len(jobs), len(sheet), waiting)
	}
	if left := c.MatchLoad(time.Hour); left != 0 {
		t.Errorf("MatchLoad has %d left after the hand-over", left)
	}
	for _, sp := range c.TakeMatchSprites() {
		if sp.Key.Sheet == matchview.SheetStage || sp.Key.Sheet == matchview.SheetStageOpaque {
			t.Errorf("stage sprite %+v decoded in the core after the hand-over", sp.Key)
		}
	}
	c.RequeueStageJobs(jobs[:1])
	if left := c.MatchLoad(time.Hour); left != 0 {
		t.Errorf("a job put back left %d", left)
	}
	stageSprites := 0
	for _, sp := range c.TakeMatchSprites() {
		if sp.Key == jobs[0] {
			stageSprites++
		}
	}
	if stageSprites != 1 {
		t.Errorf("job %+v decoded %d times after being put back, want once", jobs[0], stageSprites)
	}
}
