package main

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// writeFrame writes the picture of tick n of one side: black, with a white rectangle.
func writeFrame(t *testing.T, dir, side string, tick int, white image.Rectangle) {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 64, 64))
	draw.Draw(img, img.Bounds(), image.Black, image.Point{}, draw.Src)
	draw.Draw(img, white, image.NewUniform(color.White), image.Point{}, draw.Src)
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(dir, side), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, side, fmt.Sprintf("%04d.png", tick)), buf.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
}

func comparedPictures(t *testing.T, dir string) string {
	t.Helper()
	var out bytes.Buffer
	if err := runComparePictures([]string{dir}, &out); err != nil {
		t.Fatal(err)
	}
	return out.String()
}

func TestComparePictures_NamesTheTicksAndThePlaceThatDiffer(t *testing.T) {
	dir := t.TempDir()
	body := image.Rect(16, 16, 32, 48)
	for tick := 1; tick <= 4; tick++ {
		writeFrame(t, dir, "ikemen", tick, body)
	}
	writeFrame(t, dir, "okgame", 1, body)
	writeFrame(t, dir, "okgame", 2, image.Rectangle{})
	writeFrame(t, dir, "okgame", 3, image.Rectangle{})
	writeFrame(t, dir, "okgame", 4, body)

	want := "4 ticks, 2 the same\nticks 2 to 3: up to 8 blocks in (16,16)-(32,48)\n"
	if got := comparedPictures(t, dir); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestComparePictures_AnEdgeOnePixelAwayIsTheSame(t *testing.T) {
	dir := t.TempDir()
	writeFrame(t, dir, "ikemen", 1, image.Rect(16, 16, 32, 48))
	writeFrame(t, dir, "okgame", 1, image.Rect(17, 16, 33, 48))
	if got := comparedPictures(t, dir); got != "1 ticks, 1 the same\n" {
		t.Errorf("got %q", got)
	}
}

func TestComparePictures_FailsWithoutImagesOrWithOneSideOnly(t *testing.T) {
	dir := t.TempDir()
	var out bytes.Buffer
	if err := runComparePictures([]string{dir}, &out); err == nil || !strings.Contains(err.Error(), "no ikemen") {
		t.Errorf("an empty folder: %v", err)
	}
	writeFrame(t, dir, "ikemen", 1, image.Rectangle{})
	if err := runComparePictures([]string{dir}, &out); err == nil {
		t.Error("a missing picture of the game is not an error")
	}
}
