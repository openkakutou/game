package core

import (
	"bytes"
	"encoding/json"
	"image/color"
	"io/fs"
	"slices"

	"github.com/openkakutou/character"
	"github.com/openkakutou/engine/v2/match"
	"github.com/openkakutou/game/native/internal/game"
	"github.com/openkakutou/game/native/internal/pixfont"
	"github.com/openkakutou/sff"
	"github.com/openkakutou/stage"
)

// drawnCharacter is the part of a loaded character the web draws with.
type drawnCharacter struct {
	Name   string            `json:"name"`
	Sounds []drawnSoundGroup `json:"sounds"`
}

// drawnSoundGroup is character.SoundGroup, its sounds without their samples.
type drawnSoundGroup struct {
	Index  int          `json:"index"`
	Sounds []drawnSound `json:"sounds"`
}

// drawnSound names a sound of the character: its samples and their format come
// with SoundData, when the page first plays it, as the character decodes a
// sound at its first use.
type drawnSound struct {
	Group  int `json:"group"`
	Sample int `json:"sample"`
}

// drawnStage is the part of a loaded stage the web draws with, under
// stage.Stage's own JSON names.
type drawnStage struct {
	Name      string      `json:"name"`
	MusicFile string      `json:"musicFile"`
	BGdef     stage.BGdef `json:"bgDef"`
	// SpriteFiles and MusicFiles are the names to fetch for the sheet and the
	// music, in the order to try them (game.StageFileCandidates).
	SpriteFiles []string `json:"spriteFiles"`
	MusicFiles  []string `json:"musicFiles"`
	// ModelFiles are the names to fetch the 3D model under ("" in the .def:
	// none), tried in order, when the match is prepared.
	ModelFiles []string `json:"modelFiles"`
}

// LoadCharacter replies {"ok":true,"character":{name, sounds}} for a
// character .def mounted earlier, read through the same loader as a match. The
// sounds are only listed: SoundData decodes one when the page plays it.
func (c *Core) LoadCharacter(def string) string {
	ch := c.matchCharacter(def)
	if ch == nil {
		var err error
		ch, err = character.LoadFSLazySounds(c.files, def)
		if err != nil {
			return fail("cannot load character %q: %v", def, err)
		}
	}
	c.soundOwners[def] = ch
	groups := make([]drawnSoundGroup, len(ch.Sounds))
	for i, g := range ch.Sounds {
		groups[i] = drawnSoundGroup{Index: g.Index, Sounds: make([]drawnSound, len(g.Sounds))}
		for j, snd := range g.Sounds {
			groups[i].Sounds[j] = drawnSound{Group: snd.Group, Sample: snd.Sample}
		}
	}
	return reply("character", drawnCharacter{ch.Name, groups})
}

// SoundData is a sound the page asked for: its format, and its
// samples as little-endian 16 bit numbers. Err is non-empty when the sound is
// unknown or does not decode (the creator's broken sound shows here, when it
// is first played, not at the match's start).
type SoundData struct {
	SampleRate, Channels, BitsPerSample int
	PCM                                 []byte
	Err                                 string
}

// SoundData decodes the sound (group, sample) of the character def, loaded by
// LoadCharacter, once (the character keeps it).
func (c *Core) SoundData(def string, group, sample int) SoundData {
	ch := c.soundOwners[def]
	if ch == nil {
		return SoundData{Err: "no character " + def + " loaded"}
	}
	snd, found := ch.Sound(group, sample)
	if !found {
		return SoundData{Err: "no such sound"}
	}
	return soundData(snd)
}

// SharedSound decodes, once, the sound (group, sample) of a cue that does not
// come from a character, from the file it names: "lifebar" for the lifebar's, "goFx" for that of the effects of the prefix
// GO, "common" for common/common.snd, where a hit's sound is.
func (c *Core) SharedSound(file string, group, sample int) SoundData {
	if c.flow == nil {
		return SoundData{Err: "no flow started"}
	}
	cue := game.Cue{Group: group, Sample: sample}
	switch file {
	case "lifebar":
		cue.Lifebar = true
	case "goFx":
		cue.GoFx = true
	case "common":
		cue.Common = true
	default:
		return SoundData{Err: "no shared sound file " + file}
	}
	snd, err := c.flow.flow.FindCueSound(cue)
	if err != nil {
		return SoundData{Err: err.Error()}
	}
	return soundData(snd)
}

// soundData is a decoded sound as the page plays it.
func soundData(snd character.Sound) SoundData {
	if snd.Error != "" {
		return SoundData{Err: snd.Error}
	}
	return SoundData{
		SampleRate: snd.SampleRate, Channels: snd.Channels, BitsPerSample: snd.BitsPerSample,
		PCM: appendSamples(nil, snd.PCM),
	}
}

// matchCharacter is the character def of the match on show, as the match
// loaded it (its sounds decoded), or nil when no fighter of the match has that
// .def: the page asks for the sounds of the characters the match has just
// loaded, and decoding them a second time doubled the match's start.
func (c *Core) matchCharacter(def string) *character.Character {
	if c.flow == nil || c.flow.flow.Match == nil {
		return nil
	}
	f := c.flow.flow
	chars, _ := f.MatchDefs()
	mates := f.MatchMates()
	for slot := range match.MaxPlayers {
		var slotDef string
		if slot < 2 {
			slotDef = chars[slot]
		} else {
			slotDef = mates[slot-2]
		}
		if slotDef == def && f.Match.Present(slot) {
			return f.Match.Fighter(slot).Char
		}
	}
	return nil
}

// appendSamples appends pcm as little-endian 16 bit numbers.
func appendSamples(b []byte, pcm []int16) []byte {
	b = slices.Grow(b, 2*len(pcm))
	for _, v := range pcm {
		b = append(b, byte(v), byte(uint16(v)>>8))
	}
	return b
}

// CharacterName replies {"ok":true,"name":...}. It loads the whole character,
// so a broken one fails here as it does in LoadCharacter, but it does not
// encode the sounds.
func (c *Core) CharacterName(def string) string {
	ch, err := character.LoadFSLazySounds(c.files, def)
	if err != nil {
		return fail("cannot load character %q: %v", def, err)
	}
	return reply("name", ch.Name)
}

// LoadStage replies {"ok":true,"stage":{name, musicFile, bgDef, elements,
// animations}} for a stage .def mounted earlier, parsed as a match does.
// File names (bgDef.spriteFile, musicFile) are as the .def writes them.
func (c *Core) LoadStage(def string) string {
	// The library reads any text; one without the section is no stage.
	if text, err := fs.ReadFile(c.files, def); err == nil && !stage.HasBGDef(text) {
		return fail("cannot load stage %q: it has no [BGdef] section", def)
	}
	st, err := game.LoadStage(c.files, def)
	if err != nil {
		return fail("cannot load stage %q: %v", def, err)
	}
	return reply("stage", drawnStage{
		Name: st.Name, MusicFile: st.MusicFile, BGdef: st.BGdef,
		SpriteFiles: stageFiles(def, st.BGdef.SpriteFile), MusicFiles: stageFiles(def, st.MusicFile), ModelFiles: stageFiles(def, st.BGdef.ModelFile),
	})
}

// stageFile is what ReadStageFile replies.
type stageFile struct {
	IsStage     bool     `json:"isStage"`
	SpriteFile  string   `json:"spriteFile"`
	SpriteFiles []string `json:"spriteFiles"`
}

// ReadStageFile replies {"ok":true,"file":{isStage, spriteFile, spriteFiles}}
// for def, the text of a stage's .def that is not mounted, name being where it
// would be under the game root. A text that is no stage's names no sprites.
func (c *Core) ReadStageFile(name string, def []byte) string {
	if !validName(name) {
		return fail("invalid file name %q: want a slash-separated path under the game root", name)
	}
	if !stage.HasBGDef(def) {
		return reply("file", stageFile{SpriteFiles: []string{}})
	}
	st, err := stage.Parse(bytes.NewReader(def))
	if err != nil {
		return fail("cannot read stage %q: %v", name, err)
	}
	return reply("file", stageFile{IsStage: true, SpriteFile: st.BGdef.SpriteFile, SpriteFiles: stageFiles(name, st.BGdef.SpriteFile)})
}

// stageFiles are the names to try for a stage's file rel, none when the stage
// names no file.
func stageFiles(def, rel string) []string {
	if rel == "" {
		return []string{}
	}
	return game.StageFileCandidates(def, rel)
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

func rgbaBytes(pixels []color.RGBA) []byte {
	b := make([]byte, len(pixels)*4)
	for i, p := range pixels {
		at := b[i*4 : i*4+4 : i*4+4]
		at[0], at[1], at[2], at[3] = p.R, p.G, p.B, p.A
	}
	return b
}

// PixelFont replies {"ok":true,"font":{"width":6,"height":7,"glyphs":{"A":[...7 row bitmasks]}}}: the
// built-in bitmap font the native build draws the game's own texts with (a
// lifebar's name and timer when it has no font, the round's call), so the page
// draws them the same. Bit 4 of a row is the glyph's leftmost of 5 columns.
func (c *Core) PixelFont() string {
	glyphs := map[string][7]uint8{}
	for r, rows := range pixfont.Table() {
		glyphs[string(r)] = rows
	}
	return reply("font", map[string]any{"width": pixfont.GlyphWidth, "height": 7, "glyphs": glyphs})
}
