package gfx

import (
	"slices"
	"testing"

	"github.com/openkakutou/game/native/internal/game"
	"github.com/openkakutou/game/native/internal/storyboardview"
)

func TestScaledQuad_ScalesEachCornerFromTheStoryboardViewToTheScreen(t *testing.T) {
	got := scaledQuad([8]float32{10, 20, 30, 40, 50, 60, 70, 80}, 0.5, 2)
	want := [4][2]float32{{5, 40}, {15, 80}, {25, 120}, {35, 160}}
	if got != want {
		t.Errorf("corners = %v, want %v", got, want)
	}
}

func passesOf(op *storyboardview.Op) []rectPass {
	passes, n := rectPasses(op)
	return passes[:n]
}

func TestRectPasses_ANormalRectangleIsOneDrawAtItsOpacity(t *testing.T) {
	op := storyboardview.Op{Kind: storyboardview.OpRect, R: 255, G: 0, B: 51, Alpha: 0.5}
	got := passesOf(&op)
	want := []rectPass{{Color{1, 0, 0.2, 0.5}, BlendNormal}}
	if !slices.Equal(got, want) {
		t.Errorf("passes = %v, want %v", got, want)
	}
}

// An adding rectangle is back*dst + color*alpha: what is behind is first
// scaled by dst, by painting black at the opacity 1-dst (Ikemen GO does it
// with a zero source factor, render.go:1139-1147 @ 54d4148a), then the color
// is added at alpha. A dst of 1 leaves what is behind as it is.
func TestRectPasses_AnAddingRectangleDarkensWhatIsBehindByItsDestinationThenAdds(t *testing.T) {
	op := storyboardview.Op{Kind: storyboardview.OpRect, R: 0, G: 255, B: 0, Alpha: 0.25, Blend: game.BlendAdd, Dst: 0.5}
	want := []rectPass{{Color{0, 0, 0, 0.5}, BlendNormal}, {Color{0, 1, 0, 0.25}, BlendAdd}}
	if got := passesOf(&op); !slices.Equal(got, want) {
		t.Errorf("passes = %v, want %v", got, want)
	}
	op.Dst = 1
	want = []rectPass{{Color{0, 1, 0, 0.25}, BlendAdd}}
	if got := passesOf(&op); !slices.Equal(got, want) {
		t.Errorf("passes with dst 1 = %v, want %v", got, want)
	}
}

func TestRectPasses_ASubtractingRectangleScalesWhatIsBehindThenSubtracts(t *testing.T) {
	op := storyboardview.Op{Kind: storyboardview.OpRect, R: 255, Alpha: 1, Blend: game.BlendSub, Dst: 0}
	want := []rectPass{{Color{0, 0, 0, 1}, BlendNormal}, {Color{1, 0, 0, 1}, BlendSub}}
	if got := passesOf(&op); !slices.Equal(got, want) {
		t.Errorf("passes = %v, want %v", got, want)
	}
}
