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
// in the sheet of its fighter in f's match, in the fighter's palette: the
// layout's face.spr, or its teammate.face.spr for a teammate face.
func LoadFace(f *game.Flow, portrait int) (FacePixels, error) {
	if f.Lifebar == nil {
		return FacePixels{}, fmt.Errorf("no lifebar")
	}
	if portrait < 0 || portrait >= view.Portraits {
		return FacePixels{}, fmt.Errorf("no portrait %d", portrait)
	}
	sheet := portrait % match.MaxPlayers
	fighter := fighterOf(f, sheet)
	if fighter == nil {
		return FacePixels{}, fmt.Errorf("no fighter %d", sheet)
	}
	ref := faceRef(f, sheet, portrait >= match.MaxPlayers)
	if ref.Group < 0 {
		return FacePixels{}, fmt.Errorf("the lifebar names no face sprite")
	}
	data, err := fs.ReadFile(f.FS, fighter.SffPath)
	if err != nil {
		return FacePixels{}, err
	}
	file := bytes.NewReader(data)
	pixels, w, h, err := fighter.ResolveSprite(file, ref.Group, ref.Image)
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
// draws in (a Turns side has one slot, whoever is on the field), or the
// teammate face of the side.
func faceRef(f *game.Flow, sheet int, mate bool) lifebar.SpriteRef {
	side := game.SideOfSlot(sheet)
	var team game.Team
	if f.Match != nil {
		team = f.Match.Team(side)
	}
	faces := f.Lifebar.TeamLayout(team).Face
	if mate {
		return faces[side].Teammate.FaceSprite
	}
	slot := sheet
	if team.Mode == mode.TeamTurns {
		slot = side
	}
	if slot >= len(faces) {
		return lifebar.SpriteRef{Group: -1}
	}
	return faces[slot].FaceSprite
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
