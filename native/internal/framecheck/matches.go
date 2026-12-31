package framecheck

import (
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// testdata is native/testdata, found from this file: the matches play wherever the test or the program runs.
var testdata = sourceDir("..", "..", "testdata")

func sourceDir(up ...string) string {
	_, file, _, _ := runtime.Caller(0)
	return filepath.Join(append([]string{filepath.Dir(file)}, up...)...)
}

var (
	referenceDir = filepath.Join(testdata, "reference")
	stage3dDir   = filepath.Join(testdata, "stage3d")
)

// stages3D lets the 3D stage of testdata/stage3d be read as stages/hall3d.* beside the reference content.
type stages3D struct {
	reference, hall fs.FS
}

func (s stages3D) Open(name string) (fs.File, error) {
	file, isHall := strings.CutPrefix(name, "stages/")
	if isHall && strings.HasPrefix(file, "hall3d.") {
		return s.hall.Open(file)
	}
	return s.reference.Open(name)
}

// Specs are the two matches checked: a light one and a heavy one.
func Specs() ([]Spec, error) {
	reference, err := withPictures(os.DirFS(referenceDir),
		"chars/brakk/brakk.sff", "chars/kakou/kakou.sff", "chars/kage/kage.sff")
	if err != nil {
		return nil, err
	}
	return []Spec{
		{
			Name:    "brakk-brakk",
			Content: reference,
			Chars:   [2]string{"chars/brakk/brakk.def", "chars/brakk/brakk.def"},
			Stage:   "stages/stage0.def",
			Cycle:   brakkCycle,
			Rounds:  5, Seconds: 8, Seed: 4321,
			Shows: Seen{Explods: 1},
		},
		{
			Name:    "kakou-kage-hall3d",
			Content: stages3D{reference: reference, hall: os.DirFS(stage3dDir)},
			Chars:   [2]string{"chars/kakou/kakou.def", "chars/kage/kage.def"},
			Stage:   "stages/hall3d.def",
			Cycle:   kakouKageCycle,
			Rounds:  5, Seconds: 8, Power: 3000, Seed: 4321,
			Shows: Seen{Helpers: 2, Projectiles: 1, Explods: 1, Zoomed: 1, StageModels: 1},
		},
	}, nil
}

// Brakk walks up and strikes with each button, the other answers.
const brakkCycle = `
40 R -
1 x -
30 R -
1 y -
40 R -
1 z -
30 - -
1 - a
40 R -
1 a -
20 - L
1 - b
40 R -
1 b -
20 D -
1 Dx -
40 - -
1 - c
40 R -
1 c -
60 - -
`

// Kakou calls its drone, its shield and throws a projectile, then the super; Kage calls its decoys.
const kakouKageCycle = `
3 D D
3 DL DL
3 Lz D
3 - DR
3 - Rx
30 - -
3 D L
3 DR DL
3 Ra D
3 - DR
3 - Rx
30 - -
3 D -
3 DR -
3 Rx -
40 - -
3 D -
3 DR -
3 R -
3 D -
3 DR -
3 Rx -
60 - -
`
