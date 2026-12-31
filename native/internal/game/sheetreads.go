package game

import (
	"io"
	"io/fs"

	"github.com/openkakutou/engine/v2/evaluator"
)

// sheetReads is a fighter's sprite file as the triggers read it (evaluator.SpriteSheet). Its palettes are read the first
// time one asks for them, and again when the fighter wears another.
type sheetReads struct {
	fighter  *Fighter
	fsys     fs.FS
	sizes    map[[2]int]evaluator.Sprite
	palettes *SheetPalettes
	worn     int
}

func (s *sheetReads) Sprite(group, image int) (evaluator.Sprite, bool) {
	if s.sizes == nil {
		s.sizes = map[[2]int]evaluator.Sprite{}
		for _, g := range s.fighter.Char.Sprites {
			for _, sp := range g.Sprites {
				key := [2]int{sp.Group, sp.Image}
				if _, twice := s.sizes[key]; !twice {
					s.sizes[key] = evaluator.Sprite{Width: sp.Width, Height: sp.Height, AxisX: sp.AxisX, AxisY: sp.AxisY}
				}
			}
		}
	}
	size, found := s.sizes[[2]int{group, image}]
	return size, found
}

func (s *sheetReads) DrawPal(remaps evaluator.PalRemaps, group, image int) [2]int {
	return s.read().DrawPal(remaps, group, image)
}

func (s *sheetReads) FirstDrawPal(remaps evaluator.PalRemaps) [2]int {
	return s.read().FirstDrawPal(remaps)
}

// read is the file's palettes, none when it cannot be read.
func (s *sheetReads) read() *SheetPalettes {
	if s.palettes != nil && s.worn == s.fighter.PaletteNo {
		return s.palettes
	}
	s.palettes, s.worn = &SheetPalettes{}, s.fighter.PaletteNo
	file, err := s.fsys.Open(s.fighter.SffPath)
	if err != nil {
		return s.palettes
	}
	defer file.Close()
	if at, ok := file.(io.ReaderAt); ok {
		s.palettes = s.fighter.SheetPalettes(at)
	}
	return s.palettes
}
