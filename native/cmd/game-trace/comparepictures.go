package main

import (
	"fmt"
	"image"
	"image/png"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"sync"
)

const (
	// block is the side of the squares whose mean colors are compared: the two programs choose the pixels of a scaled
	// sprite their own way, which changes its edges and not what it looks like.
	block = 8
	// blockTolerance is how far a mean may be from Ikemen GO's in a color channel, out of 255: a white line of one pixel
	// that a block has in one picture alone moves it by 32.
	blockTolerance = 40
)

// pictureGap is what differs between the two pictures of a tick.
type pictureGap struct {
	blocks int
	box    image.Rectangle // what holds them
}

// runComparePictures prints, for the frames of a film (frames/ikemen and frames/okgame, one a tick), how many blocks
// differ and where, a line for each run of ticks that differ at the same place.
func runComparePictures(args []string, stdout io.Writer) error {
	flags := newFlags("compare-pictures")
	if err := flags.Parse(args); err != nil {
		return fmt.Errorf("%w: %v", errUsage, err)
	}
	if flags.NArg() != 1 {
		return fmt.Errorf("%w: compare-pictures needs the frames folder of a film", errUsage)
	}
	dir := flags.Arg(0)
	files, err := filepath.Glob(filepath.Join(dir, "ikemen", "*.png"))
	if err != nil {
		return err
	}
	if len(files) == 0 {
		return fmt.Errorf("%s holds no ikemen/*.png", dir)
	}
	gaps := make([]pictureGap, len(files))
	errs := make([]error, len(files))
	var wait sync.WaitGroup
	slots := make(chan struct{}, runtime.NumCPU()/2+1)
	for i, file := range files {
		wait.Add(1)
		slots <- struct{}{}
		go func() {
			defer wait.Done()
			gaps[i], errs[i] = comparePicture(file, filepath.Join(dir, "okgame", filepath.Base(file)))
			<-slots
		}()
	}
	wait.Wait()
	same := 0
	for i, gap := range gaps {
		if errs[i] != nil {
			return errs[i]
		}
		if gap.blocks == 0 {
			same++
		}
	}
	fmt.Fprintf(stdout, "%d ticks, %d the same\n", len(gaps), same)
	for first := 0; first < len(gaps); {
		last := first
		most := gaps[first].blocks
		for last+1 < len(gaps) && nearBox(gaps[last+1], gaps[first]) {
			last++
			most = max(most, gaps[last].blocks)
		}
		if most > 0 {
			fmt.Fprintf(stdout, "ticks %d to %d: up to %d blocks in %v\n", first+1, last+1, most, gaps[first].box)
		}
		first = last + 1
	}
	return nil
}

// nearBox is whether the two gaps are at the same place, a few pixels apart, or both nowhere.
func nearBox(a, b pictureGap) bool {
	if a.blocks == 0 || b.blocks == 0 {
		return a.blocks == b.blocks
	}
	const near = 40
	return a.box.Inset(-near).Canon().Intersect(b.box) == b.box && b.box.Inset(-near).Canon().Intersect(a.box) == a.box
}

func comparePicture(ikemen, ours string) (pictureGap, error) {
	a, err := readPicture(ikemen)
	if err != nil {
		return pictureGap{}, err
	}
	b, err := readPicture(ours)
	if err != nil {
		return pictureGap{}, err
	}
	if a.Bounds() != b.Bounds() {
		return pictureGap{}, fmt.Errorf("%s is %v, %s is %v", ikemen, a.Bounds(), ours, b.Bounds())
	}
	var gap pictureGap
	for y := a.Bounds().Min.Y; y < a.Bounds().Max.Y; y += block {
		for x := a.Bounds().Min.X; x < a.Bounds().Max.X; x += block {
			square := image.Rect(x, y, x+block, y+block).Intersect(a.Bounds())
			if !nearColor(meanColor(a, square), meanColor(b, square)) {
				gap.blocks++
				gap.box = gap.box.Union(square)
			}
		}
	}
	return gap, nil
}

func meanColor(img image.Image, square image.Rectangle) [3]int {
	var sum [3]int
	for y := square.Min.Y; y < square.Max.Y; y++ {
		for x := square.Min.X; x < square.Max.X; x++ {
			r, g, b, _ := img.At(x, y).RGBA()
			sum[0] += int(r >> 8)
			sum[1] += int(g >> 8)
			sum[2] += int(b >> 8)
		}
	}
	pixels := square.Dx() * square.Dy()
	return [3]int{sum[0] / pixels, sum[1] / pixels, sum[2] / pixels}
}

func nearColor(a, b [3]int) bool {
	for i := range a {
		apart := a[i] - b[i]
		if apart > blockTolerance || apart < -blockTolerance {
			return false
		}
	}
	return true
}

func readPicture(name string) (image.Image, error) {
	f, err := os.Open(name)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	img, err := png.Decode(f)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	return img, nil
}
