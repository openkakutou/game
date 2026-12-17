package gfx

import (
	"bytes"
	"io/fs"

	"github.com/openkakutou/game/native/internal/game"
	"github.com/openkakutou/game/native/internal/storyboardview"
	"github.com/openkakutou/sff"
)

// storyboardSheet is the spriteKey.fighter value of a storyboard's sprite sheet.
const storyboardSheet = -3

// storyboardBackdrop is what shows where a storyboard draws nothing: the
// screen of Ikemen GO is black outside a scene's clear color.
var storyboardBackdrop = Rgb(0, 0, 0)

// storyboardPainter paints the draw list a storyboardview builds for the
// storyboard playing, scaled from the storyboard's view to the 320x240 screen.
// It decodes a sprite of the storyboard's sheet the first time a frame
// draws it and keeps its texture until the storyboard ends.
type storyboardPainter struct {
	player *game.StoryboardPlayer
	view   *storyboardview.View
	list   storyboardview.List
	// sheet is the sprite file, nil when the storyboard has none or it could
	// not be read.
	sheet *bytes.Reader
	// clip is the clip of the ops being drawn, while one is on.
	clip [4]float32
	// sprites are the textures uploaded; a nil one records a sprite that
	// could not be decoded, not tried again.
	sprites map[spriteKey]*Texture
	// glyphs are the textures of the text glyphs uploaded, by font, variant and
	// rune; a nil one records a glyph the font cannot give.
	glyphs map[glyphKey]*Texture
}

// glyphKey is a storyboard text glyph: its font, variant (bank or raster
// size) and rune.
type glyphKey struct {
	font, variant int
	r             rune
}

func newStoryboardPainter(p *game.StoryboardPlayer, fsys fs.FS) *storyboardPainter {
	s := &storyboardPainter{player: p, view: storyboardview.New(p), sprites: map[spriteKey]*Texture{}, glyphs: map[glyphKey]*Texture{}}
	name := p.SpritePath()
	if name == "" {
		return s
	}
	file, err := openSprites(fsys, name)
	if err == nil {
		s.sheet = file
	}
	return s
}

// texture is the texture of sprite (group, image) of the sheet, uploaded on
// first use; nil when the sprite cannot be drawn.
func (s *storyboardPainter) texture(group, image int) *Texture {
	k := spriteKey{storyboardSheet, group, image}
	t, tried := s.sprites[k]
	if tried || s.sheet == nil {
		return t
	}
	px, wd, ht, err := sff.ResolveSpritePixels(s.sheet, group, image, nil)
	if err == nil && wd > 0 && ht > 0 {
		t = NewTexture(px, wd, ht)
	}
	s.sprites[k] = t
	return t
}

// glyph is the texture of the glyph op names, uploaded once; nil when the font
// has no pixels for it.
// A TrueType glyph is filtered linearly, a bitmap font's nearest, as Ikemen
// GO's textures are (font_gl33.go:457-470, image.go:939 @ 54d4148a).
func (s *storyboardPainter) glyph(op *storyboardview.Op) *Texture {
	k := glyphKey{op.Font, op.Variant, op.Rune}
	t, tried := s.glyphs[k]
	if tried {
		return t
	}
	px, wd, ht, ok := s.player.Glyph(op.Font, op.Variant, op.Rune)
	if ok {
		t = NewTexture(px, wd, ht)
		if op.Smooth {
			t.smooth()
		}
	}
	s.glyphs[k] = t
	return t
}

// draw executes the list the player's last tick gives.
func (s *storyboardPainter) draw(w *Window) {
	w.Rect(0, 0, VW, VH, storyboardBackdrop)
	s.view.Draw(&s.list)
	width, height := s.view.Size()
	sx, sy := float32(VW)/float32(width), float32(VH)/float32(height)
	clipped := false
	for _, op := range s.list.Ops {
		if clipped && !op.HasClip {
			w.NoClip()
			clipped = false
		}
		if op.HasClip {
			// One scissor test for a run of ops that share a clip: each change flushes the batch.
			if !clipped || op.Clip != s.clip {
				w.Clip(op.Clip[0]*sx, op.Clip[1]*sy, op.Clip[2]*sx, op.Clip[3]*sy)
			}
			clipped, s.clip = true, op.Clip
		}
		switch op.Kind {
		case storyboardview.OpRect:
			passes, n := rectPasses(&op)
			for _, pass := range passes[:n] {
				w.RectBlended(op.X*sx, op.Y*sy, op.W*sx, op.H*sy, pass.color, pass.blend)
			}
		case storyboardview.OpSprite:
			t := s.texture(op.Group, op.Image)
			if t == nil {
				continue
			}
			if op.HasQuad {
				w.SpriteQuad(t, scaledQuad(op.Quad, sx, sy), op.Blend, op.Alpha)
				continue
			}
			w.SpriteBlended(t, op.X*sx, op.Y*sy, op.W*sx, op.H*sy, game.Mirror{H: op.FlipX, V: op.FlipY}, op.Blend, op.Alpha)
		case storyboardview.OpGlyph:
			t := s.glyph(&op)
			if t == nil {
				continue
			}
			c := Color{float32(op.R) / 255, float32(op.G) / 255, float32(op.B) / 255, op.Alpha}
			if op.HasQuad {
				w.SpriteColoredQuad(t, scaledQuad(op.Quad, sx, sy), c)
				continue
			}
			w.SpriteColored(t, op.X*sx, op.Y*sy, op.W*sx, op.H*sy, c)
		}
	}
	if clipped {
		w.NoClip()
	}
}

// rectPass is one draw of a rectangle: its color, whose alpha is the weight
// the blend gives it, and the blend.
type rectPass struct {
	color Color
	blend Blend
}

// rectPasses are the n draws of a rectangle op, in order. A normal one covers
// what is behind it at its opacity; an adding or subtracting one first scales
// what is behind by Dst, by painting black at the opacity 1-Dst (Ikemen GO
// does it with a zero source factor, render.go:1139-1147 @ 54d4148a), then
// adds or subtracts the color at Alpha.
func rectPasses(op *storyboardview.Op) (passes [2]rectPass, n int) {
	c := Color{float32(op.R) / 255, float32(op.G) / 255, float32(op.B) / 255, op.Alpha}
	if op.Blend == BlendNormal {
		return [2]rectPass{{c, BlendNormal}}, 1
	}
	if op.Dst >= 1 {
		return [2]rectPass{{c, op.Blend}}, 1
	}
	return [2]rectPass{{Color{0, 0, 0, 1 - op.Dst}, BlendNormal}, {c, op.Blend}}, 2
}

// scaledQuad is the corners of a storyboard quad (storyboardview.Op.Quad) on
// the virtual screen.
func scaledQuad(quad [8]float32, sx, sy float32) [4][2]float32 {
	var corners [4][2]float32
	for i := range corners {
		corners[i] = [2]float32{quad[2*i] * sx, quad[2*i+1] * sy}
	}
	return corners
}

func (s *storyboardPainter) delete() {
	for _, t := range s.sprites {
		if t != nil {
			t.Delete()
		}
	}
	for _, t := range s.glyphs {
		if t != nil {
			t.Delete()
		}
	}
}

// drawStoryboard paints the storyboard of f, its painter made when it starts
// (the last one's freed when another follows it at once).
func (r *Renderer) drawStoryboard(f *game.Flow) {
	if r.storyboard != nil && r.storyboard.player != f.Storyboard {
		r.releaseStoryboard()
	}
	if r.storyboard == nil {
		r.storyboard = newStoryboardPainter(f.Storyboard, f.FS)
	}
	r.storyboard.draw(r.win)
}

// releaseStoryboard frees the textures of the storyboard that ended.
func (r *Renderer) releaseStoryboard() {
	if r.storyboard != nil {
		r.storyboard.delete()
		r.storyboard = nil
	}
}
