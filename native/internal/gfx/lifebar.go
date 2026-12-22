package gfx

import (
	"io/fs"

	"github.com/openkakutou/game/native/internal/bmfont"
	"github.com/openkakutou/game/native/internal/game"
	"github.com/openkakutou/game/native/internal/lifebarview"
	"github.com/openkakutou/lifebar"
	"github.com/openkakutou/sff"
)

// lifebarSheet is the spriteKey.fighter value of the lifebar's sprite sheet.
const lifebarSheet = -2

// lifebarHUD paints the draw list a lifebarview builds for a MUGEN / Ikemen GO
// lifebar over the match.
type lifebarHUD struct {
	hud   *game.HUDLifebar
	view  *lifebarview.View
	list  lifebarview.List
	sheet map[spriteKey]*Texture
	// glyphs are the font glyph textures uploaded so far.
	glyphs map[*bmfont.Glyph]*Texture
}

func newLifebarHUD(hud *game.HUDLifebar, fsys fs.FS) *lifebarHUD {
	l := &lifebarHUD{hud: hud, view: lifebarview.New(hud, fsys), sheet: map[spriteKey]*Texture{}, glyphs: map[*bmfont.Glyph]*Texture{}}
	l.load(fsys)
	return l
}

// load uploads every sprite the lifebar's elements can show, once.
func (l *lifebarHUD) load(fsys fs.FS) {
	if l.hud.Sprites == "" {
		return
	}
	file, err := openSprites(fsys, l.hud.Sprites)
	if err != nil {
		return
	}
	upload := func(group, image int) {
		k := spriteKey{lifebarSheet, group, image}
		if group < 0 || image < 0 || l.sheet[k] != nil {
			return
		}
		px, wd, ht, err := sff.ResolveSpritePixels(file, group, image, nil)
		if err != nil || wd == 0 || ht == 0 {
			return
		}
		l.sheet[k] = NewTexture(px, wd, ht)
	}
	for _, e := range l.elements() {
		if e.HasAnim {
			for _, fr := range l.hud.Animations[e.Anim].Frames {
				upload(fr.Group, fr.Image)
			}
			continue
		}
		if e.HasSprite {
			upload(e.Sprite.Group, e.Sprite.Image)
		}
	}
}

// elements are the lifebar's elements the HUD draws.
func (l *lifebarHUD) elements() []lifebar.Element {
	var out []lifebar.Element
	for i := range 2 {
		for _, b := range []lifebar.Bar{l.hud.Life[i].Bar, l.hud.Power[i].Bar} {
			out = append(out, b.Bg0, b.Bg1, b.Bg2, b.Mid, b.Front, b.Top)
			for _, vs := range [][]lifebar.Variant{b.Bg0Variants, b.Bg1Variants, b.Bg2Variants, b.FrontVariants} {
				for _, v := range vs {
					out = append(out, v.Element)
				}
			}
		}
		out = append(out, l.hud.Name[i].Bg, l.hud.Name[i].Top)
		fa := l.hud.Face[i]
		out = append(out, fa.Bg, fa.Bg0, fa.Bg1, fa.Bg2, fa.Top, fa.Ko)
		wi := l.hud.WinIcon[i]
		ic := wi.Icons
		out = append(out, wi.Bg0, wi.Top, ic.Normal, ic.Time, ic.Perfect, ic.Special, ic.Hyper, ic.Cheese, ic.Throw, ic.Suicide, l.hud.Combo[i].Bg, l.hud.Combo[i].Top)
	}
	out = append(out, l.hud.Time.Bg, l.hud.Time.Top)
	r := &l.hud.Round
	for _, a := range r.Round {
		out = append(out, a.Element)
	}
	return append(out, r.RoundDefault.Element, r.Fight.Element, r.Ko.Element, r.Dko.Element, r.To.Element,
		r.Win[0].Element, r.Win[1].Element, r.Draw.Element)
}

func (l *lifebarHUD) draw(w *Window, f *game.Flow, faces *[lifebarview.Portraits]faceSprite) {
	sizes := faceSizes(faces)
	l.view.Match(&l.list, f, &sizes)
	l.paint(w, faces)
}

func (l *lifebarHUD) drawSample(w *Window, ticks int) {
	l.view.Sample(&l.list, ticks)
	l.paint(w, &[lifebarview.Portraits]faceSprite{})
}

func faceSizes(faces *[lifebarview.Portraits]faceSprite) lifebarview.Faces {
	var out lifebarview.Faces
	for i, f := range faces {
		if f.tex != nil {
			out[i] = lifebarview.Face{Size: [2]int{f.tex.W, f.tex.H}, Axis: f.axis, Scl: f.scl}
		}
	}
	return out
}

// paint executes the list: the sprites uploaded by load, the faces, the font
// glyphs (uploaded on first use) and the built-in texts.
func (l *lifebarHUD) paint(w *Window, faces *[lifebarview.Portraits]faceSprite) {
	for _, op := range l.list.Ops {
		switch op.Kind {
		case lifebarview.OpSprite:
			if t := l.sheet[spriteKey{lifebarSheet, op.Group, op.Image}]; t != nil {
				w.SpriteSized(t, op.X, op.Y, op.W, op.H, game.Mirror{H: op.FlipX})
			}
		case lifebarview.OpFace:
			w.SpriteSized(faces[op.Face].tex, op.X, op.Y, op.W, op.H, game.Mirror{H: op.FlipX})
		case lifebarview.OpGlyph:
			w.SpriteSized(l.glyph(op), op.X, op.Y, op.W, op.H, game.Mirror{})
		case lifebarview.OpText:
			w.Text(op.X, op.Y, 1, white, l.list.Texts[op.Text])
		case lifebarview.OpClip:
			w.Clip(op.X, op.Y, op.W, op.H)
		case lifebarview.OpNoClip:
			w.NoClip()
		}
	}
}

// glyph is the texture of the font glyph op names.
func (l *lifebarHUD) glyph(op lifebarview.Op) *Texture {
	g := l.hud.Fonts[op.Font].Glyph(op.Bank, op.Rune)
	tex := l.glyphs[g]
	if tex == nil {
		tex = NewTexture(g.Pixels, g.W, g.H)
		l.glyphs[g] = tex
	}
	return tex
}

func (l *lifebarHUD) delete() {
	for _, t := range l.sheet {
		t.Delete()
	}
	for _, t := range l.glyphs {
		t.Delete()
	}
}
