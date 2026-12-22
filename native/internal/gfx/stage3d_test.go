package gfx

import (
	"image"
	"image/color"
	"testing"
)

func TestHalveAveragesEachBlockOfFourPixels(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 2, 2))
	img.SetRGBA(0, 0, color.RGBA{100, 0, 0, 255})
	img.SetRGBA(1, 0, color.RGBA{200, 0, 0, 255})
	img.SetRGBA(0, 1, color.RGBA{0, 40, 0, 255})
	img.SetRGBA(1, 1, color.RGBA{0, 0, 7, 255})
	out := halve(img)
	if out.Rect.Dx() != 1 || out.Rect.Dy() != 1 {
		t.Fatalf("size = %v, want 1x1", out.Rect.Size())
	}
	// (100+200+0+0+2)/4 = 75, (0+0+40+0+2)/4 = 10, (7+2)/4 = 2, alpha 255.
	got := out.RGBAAt(0, 0)
	if got != (color.RGBA{75, 10, 2, 255}) {
		t.Fatalf("pixel = %v, want {75 10 2 255}", got)
	}
}

func TestHalveKeepsAnOddLastColumnAndRowByAveragingItWithItself(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 3, 1))
	img.SetRGBA(0, 0, color.RGBA{10, 0, 0, 255})
	img.SetRGBA(1, 0, color.RGBA{30, 0, 0, 255})
	img.SetRGBA(2, 0, color.RGBA{90, 0, 0, 255})
	out := halve(img)
	if out.Rect.Dx() != 1 || out.Rect.Dy() != 1 {
		t.Fatalf("size = %v, want 1x1", out.Rect.Size())
	}
	// The block of columns 0 and 1 on a single row: (10+30+10+30+2)/4 = 20.
	if got := out.RGBAAt(0, 0).R; got != 20 {
		t.Fatalf("red = %d, want 20", got)
	}
}

func TestHalvedSizeStopsOnceBothSidesFit(t *testing.T) {
	w, h, n := halvedSize(5772, 1000, 2048)
	// 5772 -> 2886 -> 1443: two halvings, the other side 1000 -> 500 -> 250.
	if w != 1443 || h != 250 || n != 2 {
		t.Fatalf("got %d x %d after %d halvings, want 1443 x 250 after 2", w, h, n)
	}
	w, h, n = halvedSize(512, 512, 2048)
	if w != 512 || h != 512 || n != 0 {
		t.Fatalf("a texture that fits changed: %d x %d after %d halvings", w, h, n)
	}
}

func TestCapSideTakesTheLowerOfTheContextAndTheDialect(t *testing.T) {
	if got := capSide(16384, 2048); got != 2048 {
		t.Errorf("capSide(16384, 2048) = %d, want 2048", got)
	}
	if got := capSide(1024, 8192); got != 1024 {
		t.Errorf("capSide(1024, 8192) = %d, want 1024", got)
	}
}
