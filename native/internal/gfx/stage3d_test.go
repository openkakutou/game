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

// vertexAt returns the position and texture coordinates of vertex i of the batch.
func vertexAt(w *Window, i int) (x, y, u, v float32) {
	o := i * floatsPerVertex
	return w.verts[o], w.verts[o+1], w.verts[o+2], w.verts[o+3]
}

func TestTrapezoidOfEqualEdgesIsOneQuad(t *testing.T) {
	w := &Window{}
	w.trapezoid([6]float32{10, 40, 10, 40, 20, 30}, batchState{tex: &Texture{}, shade: shadeTexture, blend: BlendNormal}, Color{1, 1, 1, 1})
	if got := len(w.verts) / floatsPerVertex; got != 6 {
		t.Fatalf("%d vertices, want 6 (one quad)", got)
	}
	x, y, u, v := vertexAt(w, 2) // the bottom right corner
	if x != 50 || y != 50 || u != 1 || v != 1-texelTieBias {
		t.Errorf("bottom right = (%v, %v) uv (%v, %v), want (50, 50) uv (1, 1 less the tie bias)", x, y, u, v)
	}
}

// Ikemen GO works the place in the texture out at every pixel, between the two
// edges at its row (src/shaders/sprite.frag.glsl:81-89 @ v1.0.0): each vertex
// carries its distance from the left edge and the width of its row, for the
// fragment shader to divide.
func TestTrapezoidGivesTheShaderTheDistanceAndTheWidthOfEachRow(t *testing.T) {
	// Top edge 10..110 at y 0, bottom edge 35..85 at y 20.
	w := &Window{}
	w.trapezoid([6]float32{10, 100, 35, 50, 0, 20}, batchState{tex: &Texture{}, shade: shadeTexture, blend: BlendNormal}, Color{1, 1, 1, 1})
	lastRow := float32(1 - texelTieBias)
	want := [6][5]float32{
		{10, 0, 0, 0, 100}, {110, 0, 100, 0, 100}, {85, 20, 50, lastRow, 50},
		{10, 0, 0, 0, 100}, {85, 20, 50, lastRow, 50}, {35, 20, 0, lastRow, 50},
	}
	if got := len(w.verts) / floatsPerVertex; got != len(want) {
		t.Fatalf("%d vertices, want %d", got, len(want))
	}
	for i, vertex := range want {
		if got := [5]float32(w.verts[i*floatsPerVertex:]); got != vertex {
			t.Errorf("vertex %d = %v, want %v", i, got, vertex)
		}
	}
}

func TestTrapezoidOfAMirroredSpriteRunsTheTextureTheOtherWay(t *testing.T) {
	// A negative width starts the quad at x and goes left: u 0 is at x, u 1 at x-40.
	w := &Window{}
	w.trapezoid([6]float32{50, -40, 50, -40, 0, 10}, batchState{tex: &Texture{}, shade: shadeTexture, blend: BlendNormal}, Color{1, 1, 1, 1})
	x0, _, u0, _ := vertexAt(w, 0)
	x1, _, u1, _ := vertexAt(w, 1)
	if x0 != 50 || u0 != texelTieBias || x1 != 10 || u1 != 1 {
		t.Errorf("top edge x %v (u %v) to %v (u %v), want 50 (0) to 10 (1)", x0, u0, x1, u1)
	}
}
