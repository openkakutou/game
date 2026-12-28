package gfx

import (
	"io/fs"

	"github.com/openkakutou/game/native/internal/game"
	"github.com/openkakutou/game/native/internal/ui"
)

// pictureCache holds the textures of the portraits of the dialogue shown, each decoded and uploaded the first time it
// is drawn (nil for one that cannot be read) and deleted once no dialogue plays.
type pictureCache struct {
	screens  *ui.Screens
	fsys     fs.FS
	textures map[int]*Texture
}

// bind points the cache at the flow's content, once per frame.
func (c *pictureCache) bind(f *game.Flow) {
	c.fsys = f.FS
	if len(c.textures) == 0 || ui.ShowsDialogue(f) {
		return
	}
	for _, tex := range c.textures {
		if tex != nil {
			tex.Delete()
		}
	}
	clear(c.textures)
}

func (c *pictureCache) texture(number int) *Texture {
	if tex, seen := c.textures[number]; seen {
		return tex
	}
	if c.textures == nil {
		c.textures = map[int]*Texture{}
	}
	c.textures[number] = nil
	pixels, w, h, err := c.screens.Picture(c.fsys, number)
	if err == nil && w > 0 && h > 0 {
		c.textures[number] = NewTexture(pixels, w, h)
	}
	return c.textures[number]
}
