package core

import (
	"bytes"
	"encoding/json"
	"image/color"

	"github.com/openkakutou/character"
	"github.com/openkakutou/engine/v2/match"
	"github.com/openkakutou/game/native/internal/game"
	"github.com/openkakutou/sff"
	"github.com/openkakutou/stage"
)

// drawnCharacter is the part of a loaded character the web draws with; the
// field names are character.Character's own JSON names.
type drawnCharacter struct {
	Name    string                 `json:"name"`
	Sprites []sff.SpriteGroup      `json:"sprites"`
	Sounds  []character.SoundGroup `json:"sounds"`
}

// drawnStage is the part of a loaded stage the web draws with, under
// stage.Stage's own JSON names.
type drawnStage struct {
	Name       string                    `json:"name"`
	MusicFile  string                    `json:"musicFile"`
	BGdef      stage.BGdef               `json:"bgDef"`
	Elements   []stage.BGElement         `json:"elements"`
	Animations map[int]stage.BGAnimation `json:"animations"`
}

// LoadCharacter replies {"ok":true,"character":{name, sprites, sounds}} for a
// character .def mounted earlier, read through the same loader as a match. Sound samples are JSON number arrays.
func (c *Core) LoadCharacter(def string) string {
	ch, err := character.LoadFS(c.files, def)
	if err != nil {
		return fail("cannot load character %q: %v", def, err)
	}
	emptyListsForJSON(ch)
	return reply("character", drawnCharacter{ch.Name, ch.Sprites, ch.Sounds})
}

// emptyListsForJSON turns every nil list the web reads into an empty one: its types have no null.
func emptyListsForJSON(ch *character.Character) {
	if ch.Sprites == nil {
		ch.Sprites = []sff.SpriteGroup{}
	}
	for i := range ch.Sprites {
		if ch.Sprites[i].Sprites == nil {
			ch.Sprites[i].Sprites = []sff.Sprite{}
		}
	}
	if ch.Sounds == nil {
		ch.Sounds = []character.SoundGroup{}
	}
	for i := range ch.Sounds {
		if ch.Sounds[i].Sounds == nil {
			ch.Sounds[i].Sounds = []character.Sound{}
		}
		for j := range ch.Sounds[i].Sounds {
			if ch.Sounds[i].Sounds[j].PCM == nil {
				ch.Sounds[i].Sounds[j].PCM = []int16{}
			}
		}
	}
}

// CharacterName replies {"ok":true,"name":...}. It loads the whole character,
// so a broken one fails here as it does in LoadCharacter, but it does not
// encode the sounds.
func (c *Core) CharacterName(def string) string {
	ch, err := character.LoadFS(c.files, def)
	if err != nil {
		return fail("cannot load character %q: %v", def, err)
	}
	return reply("name", ch.Name)
}

// LoadStage replies {"ok":true,"stage":{name, musicFile, bgDef, elements,
// animations}} for a stage .def mounted earlier, parsed as a match does.
// File names (bgDef.spriteFile, musicFile) are as the .def writes them.
func (c *Core) LoadStage(def string) string {
	st, err := game.LoadStage(c.files, def)
	if err != nil {
		return fail("cannot load stage %q: %v", def, err)
	}
	return reply("stage", drawnStage{st.Name, st.MusicFile, st.BGdef, st.Elements, st.Animations})
}

// reply is {"ok":true,key:value}.
func reply(key string, value any) string {
	b, err := json.Marshal(map[string]any{"ok": true, key: value})
	if err != nil {
		return fail("cannot encode the %s: %v", key, err)
	}
	return string(b)
}

// SpritePixels is one decoded sprite: straight-alpha RGBA, row-major
// (Width*Height*4 bytes), or Err when it could not be decoded.
type SpritePixels struct {
	Pixels        []byte
	Width, Height int
	Err           string
}

// ResolveSprites decodes the [group, image] sprites of a mounted .sff sheet,
// each with the sprite's own palette, one result per request in order. The
// sheet is read from the mounted bytes on every call (the decoder seeks to the
// sprite, nothing is parsed up front), so mounting it again takes effect at once.
func (c *Core) ResolveSprites(sheet string, refs [][2]int) []SpritePixels {
	return c.resolveSprites(sheet, refs, func(r *bytes.Reader, ref [2]int) ([]color.RGBA, int, int, error) {
		return sff.ResolveSpritePixels(r, ref[0], ref[1], nil)
	})
}

// ResolveFighterSprites is ResolveSprites for the sheet of the member of the
// match in slot (the sheet index of the snapshot, 2*member+side), drawn with
// that fighter's selected palette: two fighters of one character share a sprite
// file and each wears its own. A slot without a fighter, or before a match,
// decodes the sheet's own palette.
func (c *Core) ResolveFighterSprites(slot int, sheet string, refs [][2]int) []SpritePixels {
	fighter := c.memberOfSheet(slot)
	if fighter == nil {
		return c.ResolveSprites(sheet, refs)
	}
	return c.resolveSprites(sheet, refs, func(r *bytes.Reader, ref [2]int) ([]color.RGBA, int, int, error) {
		return fighter.ResolveSprite(r, ref[0], ref[1])
	})
}

// ResolveUnmaskedSprites is ResolveSprites for a stage's layers drawn with
// mask -1: every pixel opaque, palette index 0 in its own colour
// (game.UnmaskedSpritePixels).
func (c *Core) ResolveUnmaskedSprites(sheet string, refs [][2]int) []SpritePixels {
	return c.resolveSprites(sheet, refs, func(r *bytes.Reader, ref [2]int) ([]color.RGBA, int, int, error) {
		return game.UnmaskedSpritePixels(r, ref[0], ref[1])
	})
}

func (c *Core) resolveSprites(sheet string, refs [][2]int, decode func(*bytes.Reader, [2]int) ([]color.RGBA, int, int, error)) []SpritePixels {
	out := make([]SpritePixels, len(refs))
	file, ok := c.files[sheet]
	if !ok {
		for i := range out {
			out[i].Err = "no file " + sheet + " mounted"
		}
		return out
	}
	r := bytes.NewReader(file.Data)
	for i, ref := range refs {
		pixels, w, h, err := decode(r, ref)
		if err != nil {
			out[i].Err = err.Error()
			continue
		}
		out[i] = SpritePixels{Pixels: rgbaBytes(pixels), Width: w, Height: h}
	}
	return out
}

// memberOfSheet is the fighter of the match shown in that sheet index, nil
// when there is none and before a match.
func (c *Core) memberOfSheet(slot int) *game.Fighter {
	if slot < 0 || slot >= match.MaxPlayers {
		return nil
	}
	if c.flow == nil || c.flow.flow == nil || c.flow.flow.Match == nil {
		return nil
	}
	return c.flow.flow.Match.Member(slot)
}

func rgbaBytes(pixels []color.RGBA) []byte {
	b := make([]byte, 0, len(pixels)*4)
	for _, p := range pixels {
		b = append(b, p.R, p.G, p.B, p.A)
	}
	return b
}
