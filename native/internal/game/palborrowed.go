package game

import "github.com/openkakutou/engine/v2/evaluator"

// palStep says whether a drawn thing takes the current palette of the player whose sprites it borrows.
type palStep int

const (
	// takesOwnersPalette is a player and a helper with ownpal: animSpriteSetup sets the palette of the sprites to the owner's
	// drawPal (v1.0.0, char.go:7424-7436).
	takesOwnersPalette palStep = iota
	// keepsSheetPalette is a helper without ownpal (char.go:6889), which gets no such step.
	keepsSheetPalette
)

// sheetsFirstPalette draws every sprite of a sheet with the palette its list starts with. For an SFF v2 that is (1, 1).
// For an SFF v1 index 0 is the palette embedded in the sheet, redirected to the first .act found when that one is not
// number 1 (v1.0.0, char.go:4419-4424), so it is the remap of (1, 1) to that .act.
func sheetsFirstPalette(owner *Fighter) evaluator.PalRemaps {
	first := 1
	if owner.SheetV1 {
		first = owner.firstActNumber()
	}
	return evaluator.PalRemaps{{Source: [2]int{1, 1}, Dest: [2]int{1, first}}}
}

// firstActNumber is the number of the first .act the fighter has, 1 without any.
func (f *Fighter) firstActNumber() int {
	for i, act := range f.Acts {
		if act != nil {
			return i + 1
		}
	}
	return 1
}

// FighterDrawnRemaps are the remaps the fighter of slot is drawn with when its sprites are those of sprites.
func (m *Match) FighterDrawnRemaps(slot, sprites int) evaluator.PalRemaps {
	return m.drawnRemaps(slot, m.FighterRemaps(slot), sprites, takesOwnersPalette)
}

// HelperDrawnRemaps are the remaps the helper index of slot is drawn with when its sprites are those of sprites.
func (m *Match) HelperDrawnRemaps(slot, index, sprites int) evaluator.PalRemaps {
	step := keepsSheetPalette
	if m.Helpers(slot)[index].OwnPal {
		step = takesOwnersPalette
	}
	return m.drawnRemaps(slot, m.HelperRemaps(slot, index), sprites, step)
}

// drawnRemaps is the one place that says which remaps a thing of slot is drawn with, own being those it would have
// with its own sprites (the fighter's, the helper's, or the ones an afterimage recorded).
//
// A thing on the sprites of another player is drawn from that player's palette list. The palette map of the drawing
// is swapped in by SwapPalMap, which does nothing when its length is not that of the list (image.go:558-564, anim.go:
// 875-886). So:
//   - lists of the same length (a mirror match): own, replayed by palette number;
//   - otherwise the map is the sheet's: the owner's drawPal for what takes it (its remaps), the sheet's first palette
//     for the rest.
//
// Afterimages, shadows and reflections are drawn from the same animation and palette map as their body (char.go:
// 1513-1519, 1571), so they call this with their body's own.
func (m *Match) drawnRemaps(slot int, own evaluator.PalRemaps, sprites int, step palStep) evaluator.PalRemaps {
	if sprites == slot {
		return own
	}
	borrower, owner := m.Fighter(slot), m.Fighter(sprites)
	if borrower == nil || owner == nil {
		return own
	}
	if borrower.paletteCount() == owner.paletteCount() {
		return own
	}
	if step == takesOwnersPalette {
		return m.FighterRemaps(sprites)
	}
	return sheetsFirstPalette(owner)
}

// paletteCount is the length of the palette list of the fighter's sheet in v1.0.0, not the number of palettes by number.
func (f *Fighter) paletteCount() int {
	sheet, ok := f.Program.Sheet.(*sheetReads)
	if !ok {
		return 0
	}
	return sheet.read().length
}
