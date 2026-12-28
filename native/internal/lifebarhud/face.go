// Package lifebarhud is what a match decides about its lifebar: the values
// it fills a view.State with, and the portraits of its fighters. The lifebar
// library composes and (with the painters) draws the rest.
package lifebarhud

import (
	"bytes"
	"fmt"
	"image/color"
	"io/fs"

	"github.com/openkakutou/engine/v2/match"
	"github.com/openkakutou/game/native/internal/game"
	"github.com/openkakutou/game/native/internal/mode"
	"github.com/openkakutou/lifebar"
	"github.com/openkakutou/lifebar/view"
	"github.com/openkakutou/sff"
)

// FacePixels is a fighter's lifebar portrait: its pixels in the fighter's
// palette, with its size and axis.
type FacePixels struct {
	Pixels []color.RGBA
	view.Face
}

// LoadFace decodes the sprite the lifebar names for portrait (see view.Portrait)
// in the sheet of its fighter in f's match: the layout's face.spr, or its
// teammate.face.spr for a teammate face. It is in the fighter's own palette, or
// in remap's when that is on (see PaletteCache.FaceRemap).
func LoadFace(f *game.Flow, portrait int, remap game.Remap) (FacePixels, error) {
	fighter, ref, err := faceSource(f, portrait)
	if err != nil {
		return FacePixels{}, err
	}
	data, err := fs.ReadFile(f.FS, fighter.SffPath)
	if err != nil {
		return FacePixels{}, err
	}
	file := bytes.NewReader(data)
	var pixels []color.RGBA
	var w, h int
	if remap.On {
		pixels, w, h, err = fighter.ResolveSpriteRemapped(file, ref.Group, ref.Image, remap)
	} else {
		pixels, w, h, err = fighter.ResolveSprite(file, ref.Group, ref.Image)
	}
	if err != nil {
		return FacePixels{}, err
	}
	if w == 0 || h == 0 {
		return FacePixels{}, fmt.Errorf("face sprite %d,%d is empty", ref.Group, ref.Image)
	}
	axis, err := spriteAxis(file, ref.Group, ref.Image)
	if err != nil {
		return FacePixels{}, err
	}
	return FacePixels{Pixels: pixels, Face: view.Face{Size: [2]int{w, h}, Axis: axis, Scl: fighter.Program.Scl()}}, nil
}

// faceSource is the fighter of portrait and the sprite of its sheet the lifebar
// names for it.
func faceSource(f *game.Flow, portrait int) (*game.Fighter, lifebar.SpriteRef, error) {
	if f.Lifebar == nil {
		return nil, lifebar.SpriteRef{}, fmt.Errorf("no lifebar")
	}
	if portrait < 0 || portrait >= view.Portraits {
		return nil, lifebar.SpriteRef{}, fmt.Errorf("no portrait %d", portrait)
	}
	sheet := portrait % match.MaxPlayers
	fighter := fighterOf(f, sheet)
	if fighter == nil {
		return nil, lifebar.SpriteRef{}, fmt.Errorf("no fighter %d", sheet)
	}
	ref := faceRef(f, sheet, portrait >= match.MaxPlayers)
	if ref.Group < 0 {
		return nil, lifebar.SpriteRef{}, fmt.Errorf("the lifebar names no face sprite")
	}
	return fighter, ref, nil
}

// PaletteCache keeps the palettes of the fighters' sheets, read once.
type PaletteCache struct {
	sheets map[*game.Fighter]*game.SheetPalettes
}

// FaceRemap is the palette portrait's sprite is drawn with under the last
// remap (RemapPal) of its fighter, the zero Remap for the fighter's own: Ikemen
// GO draws the face again with the fighter's last remap (FightScreenFace.step,
// fightscreen.go:1924-1927). The zero Remap too when the portrait has no face
// or the match has no such fighter.
func (c *PaletteCache) FaceRemap(f *game.Flow, portrait int) game.Remap {
	fighter, ref, err := faceSource(f, portrait)
	if err != nil || f.Match == nil {
		return game.Remap{}
	}
	sheet := portrait % match.MaxPlayers
	if !f.Match.Present(sheet) {
		return game.Remap{}
	}
	return c.SpriteRemap(f.Match, sheet, fighter, f.FS, ref.Group, ref.Image)
}

// SpriteRemap is the palette a sprite of fighter, which fights in slot, is drawn with under its last remap (RemapPal),
// the zero Remap for its own.
func (c *PaletteCache) SpriteRemap(m *game.Match, slot int, fighter *game.Fighter, fsys fs.FS, group, image int) game.Remap {
	palettes := c.sheets[fighter]
	if palettes == nil {
		data, err := fs.ReadFile(fsys, fighter.SffPath)
		if err != nil {
			return game.Remap{}
		}
		palettes = fighter.SheetPalettes(bytes.NewReader(data))
		if c.sheets == nil {
			c.sheets = map[*game.Fighter]*game.SheetPalettes{}
		}
		c.sheets[fighter] = palettes
	}
	return palettes.Drawn(m.FighterContext(slot).PalRemaps, group, image)
}

// fighterOf is the character of sheet: a side's first, else the match's.
func fighterOf(f *game.Flow, sheet int) *game.Fighter {
	if sheet < len(f.Fighters) {
		return f.Fighters[sheet]
	}
	if f.Match == nil {
		return nil
	}
	return f.Match.Member(sheet)
}

// faceRef is the sprite of sheet's portrait: the face of the slot the sheet
// draws in, or the teammate face of the side.
func faceRef(f *game.Flow, sheet int, mate bool) lifebar.SpriteRef {
	face := faceOf(f, sheet)
	if mate {
		face = faceOf(f, game.SideOfSlot(sheet))
		return face.Teammate.FaceSprite
	}
	if face == nil {
		return lifebar.SpriteRef{Group: -1}
	}
	return face.FaceSprite
}

// faceOf is the face of the lifebar the sheet draws in (a Turns side has one
// slot, whoever is on the field), nil when the lifebar has none for it.
func faceOf(f *game.Flow, sheet int) *lifebar.Face {
	side := game.SideOfSlot(sheet)
	var team game.Team
	if f.Match != nil {
		team = f.Match.Team(side)
	}
	faces := f.Lifebar.TeamLayout(team).Face
	slot := sheet
	if team.Mode == mode.TeamTurns {
		slot = side
	}
	if slot >= len(faces) {
		return nil
	}
	return &faces[slot]
}

// spriteAxis is a sprite's axis in its sheet.
func spriteAxis(file *bytes.Reader, group, image int) ([2]int, error) {
	groups, err := sff.Load(file)
	if err != nil {
		return [2]int{}, err
	}
	for _, g := range groups {
		for _, sp := range g.Sprites {
			if sp.Group == group && sp.Image == image {
				return [2]int{sp.AxisX, sp.AxisY}, nil
			}
		}
	}
	return [2]int{}, fmt.Errorf("face sprite %d,%d not in the sheet", group, image)
}
