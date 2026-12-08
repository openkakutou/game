package core

import (
	"bytes"
	"fmt"
	"io/fs"
	"strconv"

	"github.com/openkakutou/game/native/internal/game"
	"github.com/openkakutou/game/native/internal/storyboardview"
	"github.com/openkakutou/sff"
)

// storyboardFrame is the storyboard a frame shows, and what it asks the host
// to play (ADR 040's pattern: the core builds the list, the host paints it).
type storyboardFrame struct {
	// player is the storyboard the last frame followed, kept after it ends
	// until its last music commands went out; id counts the storyboards seen.
	player *game.StoryboardPlayer
	id     int
	view   *storyboardview.View
	list   storyboardview.List
	// width and height are the view's size, kept for the frame that carries
	// the last commands of a storyboard that ended.
	width, height int
	// sheet is the storyboard's sprite file, nil when it has none mounted.
	sheet *bytes.Reader
	// shown is whether the flow plays a storyboard in the frame.
	shown bool
	// music and sounds are the commands of the frame; scratch drains them.
	music   []game.StoryboardMusic
	sounds  []game.StoryboardSound
	scratch []game.StoryboardMusic
}

// buildStoryboard fills the frame's storyboard: its draw list while the flow
// plays one, and the music and sound commands the storyboard gave since the
// last frame. The commands of a storyboard that ended go out in the frame
// that finds it ended, where the flow has already dropped it.
func (s *flowSession) buildStoryboard() {
	b := &s.storyboard
	b.music, b.sounds, b.shown = b.music[:0], b.sounds[:0], false
	playing := s.flow.Storyboard
	if b.player != playing {
		b.drainMusic(b.player)
		b.follow(s, playing)
	}
	if playing == nil {
		b.list.Ops = b.list.Ops[:0]
		return
	}
	b.drainMusic(playing)
	b.sounds = playing.DrainSounds(b.sounds)
	b.view.Draw(&b.list)
	b.shown = true
}

// drainMusic adds the player's pending music commands to the frame's.
func (b *storyboardFrame) drainMusic(p *game.StoryboardPlayer) {
	if p == nil {
		return
	}
	b.scratch = p.DrainMusic(b.scratch)
	b.music = append(b.music, b.scratch...)
}

// follow starts following p, reading the size of its sprites and its sprite
// file once.
func (b *storyboardFrame) follow(s *flowSession, p *game.StoryboardPlayer) {
	b.player, b.view, b.sheet = p, nil, nil
	if p == nil {
		return
	}
	b.id++
	b.view = storyboardview.New(p)
	b.width, b.height = b.view.Size()
	data, err := fs.ReadFile(s.files, p.SpritePath())
	if err == nil {
		b.sheet = bytes.NewReader(data)
	}
}

// StoryboardSprite is the straight-alpha RGBA pixels of sprite (group, image)
// of the sprite file of the storyboard the last frame showed, in the sheet's
// own palette.
func (c *Core) StoryboardSprite(group, image int) SpritePixels {
	s := c.flow
	if s == nil {
		return SpritePixels{Err: "no flow started"}
	}
	b := &s.storyboard
	if !b.shown || b.sheet == nil {
		return SpritePixels{Err: "no storyboard sprite file shown"}
	}
	pixels, w, h, err := sff.ResolveSpritePixels(b.sheet, group, image, nil)
	if err != nil {
		return SpritePixels{Err: err.Error()}
	}
	return SpritePixels{Pixels: rgbaBytes(pixels), Width: w, Height: h}
}

// StoryboardSound replies {"ok":true,"sound":{group,sample,sampleRate,
// channels,bitsPerSample,pcm}}: the sample (group, sample) of the sound file
// of the storyboard the last frame showed, as a character's sounds are drawn.
func (c *Core) StoryboardSound(group, sample int) string {
	s := c.flow
	if s == nil {
		return fail("no flow started")
	}
	b := &s.storyboard
	if !b.shown {
		return fail("no storyboard shown")
	}
	sound, ok := b.player.FindSound(group, sample)
	if !ok {
		return fail("the storyboard has no playable sound %d,%d", group, sample)
	}
	return reply("sound", sound)
}

// StoryboardMusic is the bytes of the music file a frame's music command
// names, a mounted file.
func (c *Core) StoryboardMusic(path string) ([]byte, error) {
	file, ok := c.files[path]
	if !ok {
		return nil, fmt.Errorf("no file %s mounted", path)
	}
	return file.Data, nil
}

// appendStoryboard writes the frame's "storyboard" value: null, or
//
//	{"id":1,"width":320,"height":240,"ops":[[0,...],...],"music":[[0],...],"sounds":[[5,0,100],...]}
//
// id counts the storyboards played, to tell one from the next; width and
// height are the storyboard's view in pixels; ops are in paint order (see
// appendStoryboardOp); music are the commands of the frame in order, [0] to
// stop the music or [1,"path",loop,volume] to play the mounted file path, in a
// loop (0 or 1) at volume percent of the settings' (see StoryboardMusic);
// sounds are [group,sample,volume] of the storyboard's own sound file, at
// volume percent (see StoryboardSound). The frame in which a storyboard ended
// still carries it when it has music commands left (the stop of a storyboard
// with stopmusic), with no ops and no sounds, on the screen that follows it.
func (s *flowSession) appendStoryboard(b []byte) []byte {
	sb := &s.storyboard
	if !sb.shown && len(sb.music) == 0 {
		return append(b, "null"...)
	}
	b = append(b, `{"id":`...)
	b = strconv.AppendInt(b, int64(sb.id), 10)
	b = append(b, `,"width":`...)
	b = strconv.AppendInt(b, int64(sb.width), 10)
	b = appendInt(b, "height", sb.height)
	b = append(b, `,"ops":[`...)
	for i := range sb.list.Ops {
		if i > 0 {
			b = append(b, ',')
		}
		b = appendStoryboardOp(b, &sb.list.Ops[i])
	}
	b = append(b, `],"music":[`...)
	for i := range sb.music {
		if i > 0 {
			b = append(b, ',')
		}
		b = appendStoryboardMusic(b, &sb.music[i])
	}
	b = append(b, `],"sounds":[`...)
	for i, sound := range sb.sounds {
		if i > 0 {
			b = append(b, ',')
		}
		b = append(b, '[')
		b = strconv.AppendInt(b, int64(sound.Group), 10)
		b = appendCount(b, sound.Sample)
		b = appendCount(b, sound.VolumeScale)
		b = append(b, ']')
	}
	return append(b, `]}`...)
}

// appendStoryboardOp writes an op as an array starting with its code, the
// storyboardview.Kind value. Positions and sizes are view pixels, flips are 0
// or 1, blend is game.Blend's value (0 normal, 1 add, 2 subtract) and alpha
// the opacity from 0 to 1:
//
//	[0,x,y,w,h,r,g,b,alpha]                       a rectangle of a color
//	[1,group,image,x,y,w,h,flipX,flipY,blend,alpha]  a sprite of the storyboard's sheet
func appendStoryboardOp(b []byte, op *storyboardview.Op) []byte {
	b = append(b, '[')
	b = strconv.AppendInt(b, int64(op.Kind), 10)
	if op.Kind == storyboardview.OpSprite {
		b = appendCount(b, op.Group)
		b = appendCount(b, op.Image)
	}
	b = appendNum(b, op.X)
	b = appendNum(b, op.Y)
	b = appendNum(b, op.W)
	b = appendNum(b, op.H)
	if op.Kind == storyboardview.OpRect {
		b = appendCount(b, int(op.R))
		b = appendCount(b, int(op.G))
		b = appendCount(b, int(op.B))
	} else {
		b = appendCount(b, flag(op.FlipX))
		b = appendCount(b, flag(op.FlipY))
		b = appendCount(b, int(op.Blend))
	}
	b = appendNum(b, op.Alpha)
	return append(b, ']')
}

// appendStoryboardMusic writes `[0]` for a stop, else `[1,"path",loop,volume]`.
func appendStoryboardMusic(b []byte, m *game.StoryboardMusic) []byte {
	if m.Stop {
		return append(b, "[0]"...)
	}
	b = append(b, "[1,"...)
	b = appendString(b, m.Path)
	b = appendCount(b, flag(m.Track.Loop != 0))
	b = appendCount(b, m.Track.Volume)
	return append(b, ']')
}

// flag is 1 for true, 0 for false.
func flag(on bool) int {
	if on {
		return 1
	}
	return 0
}
