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
	// sprites are the textures uploaded; a nil one records a sprite that
	// could not be decoded, not tried again.
	sprites map[spriteKey]*Texture
}

func newStoryboardPainter(p *game.StoryboardPlayer, fsys fs.FS) *storyboardPainter {
	s := &storyboardPainter{player: p, view: storyboardview.New(p), sprites: map[spriteKey]*Texture{}}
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

// draw executes the list the player's last tick gives.
func (s *storyboardPainter) draw(w *Window) {
	w.Rect(0, 0, VW, VH, storyboardBackdrop)
	s.view.Draw(&s.list)
	width, height := s.view.Size()
	sx, sy := float32(VW)/float32(width), float32(VH)/float32(height)
	for _, op := range s.list.Ops {
		switch op.Kind {
		case storyboardview.OpRect:
			c := Color{float32(op.R) / 255, float32(op.G) / 255, float32(op.B) / 255, op.Alpha}
			w.Rect(op.X*sx, op.Y*sy, op.W*sx, op.H*sy, c)
		case storyboardview.OpSprite:
			t := s.texture(op.Group, op.Image)
			if t == nil {
				continue
			}
			w.SpriteBlended(t, op.X*sx, op.Y*sy, op.W*sx, op.H*sy, game.Mirror{H: op.FlipX, V: op.FlipY}, op.Blend, op.Alpha)
		}
	}
}

func (s *storyboardPainter) delete() {
	for _, t := range s.sprites {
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
