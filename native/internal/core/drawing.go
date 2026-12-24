package core

import (
	"bytes"
	"encoding/json"
	"image/color"
	"slices"

	"github.com/openkakutou/character"
	"github.com/openkakutou/engine/v2/match"
	"github.com/openkakutou/game/native/internal/game"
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

// drawnSound is character.Sound with the place of its samples in the block of
// bytes TakeSoundBytes hands over, in samples (16 bits each), instead of the
// samples: as JSON numbers they took most of a heavy character's load.
type drawnSound struct {
	Group         int    `json:"group"`
	Sample        int    `json:"sample"`
	SampleRate    int    `json:"sampleRate"`
	Channels      int    `json:"channels"`
	BitsPerSample int    `json:"bitsPerSample"`
	PCMStart      int    `json:"pcmStart"`
	PCMLength     int    `json:"pcmLength"`
	Error         string `json:"error,omitempty"`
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
}

// LoadCharacter replies {"ok":true,"character":{name, sounds}} for a
// character .def mounted earlier, read through the same loader as a match. The
// samples of its sounds are not in the reply: the page takes them once, as one
// block of bytes, with TakeSoundBytes, right after.
func (c *Core) LoadCharacter(def string) string {
	ch := c.matchCharacter(def)
	if ch == nil {
		var err error
		ch, err = character.LoadFS(c.files, def)
		if err != nil {
			return fail("cannot load character %q: %v", def, err)
		}
	}
	var samples []byte
	groups := make([]drawnSoundGroup, len(ch.Sounds))
	for i, g := range ch.Sounds {
		groups[i] = drawnSoundGroup{Index: g.Index, Sounds: make([]drawnSound, len(g.Sounds))}
		for j, snd := range g.Sounds {
			groups[i].Sounds[j] = drawnSound{
				Group: snd.Group, Sample: snd.Sample, SampleRate: snd.SampleRate, Channels: snd.Channels,
				BitsPerSample: snd.BitsPerSample, PCMStart: len(samples) / 2, PCMLength: len(snd.PCM), Error: snd.Error,
			}
			samples = appendSamples(samples, snd.PCM)
		}
	}
	c.soundBytes = samples
	return reply("character", drawnCharacter{ch.Name, groups})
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

// TakeSoundBytes hands over the samples of the sounds the last LoadCharacter
// replied, once: little-endian 16 bit numbers, the sounds one after the other
// at the places the reply gives.
func (c *Core) TakeSoundBytes() []byte {
	b := c.soundBytes
	c.soundBytes = nil
	return b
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
	return reply("stage", drawnStage{
		Name: st.Name, MusicFile: st.MusicFile, BGdef: st.BGdef,
		SpriteFiles: stageFiles(def, st.BGdef.SpriteFile), MusicFiles: stageFiles(def, st.MusicFile),
	})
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
