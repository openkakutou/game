package gfx

import (
	"bytes"
	"io/fs"

	"github.com/openkakutou/game/native/internal/game"
	"github.com/openkakutou/game/native/internal/lifebarhud"
	"github.com/openkakutou/lifebar"
	"github.com/openkakutou/lifebar/view"
	"github.com/openkakutou/sff"
)

// lifebarGlyphKey names a glyph of a lifebar font.
type lifebarGlyphKey struct {
	font, bank int
	r          rune
}

// spriteID names a sprite of the lifebar's sheet.
type spriteID struct{ group, image int }

// lifebarHUD paints the draw list the lifebar library composes for a MUGEN /
// Ikemen GO lifebar over the match. Sprites, glyphs and faces go through the
// match painter's batches: its palette-effect shader for a tint, its blend
// modes for a blend, and a quad with its corners moved for a shear or a turn.
type lifebarHUD struct {
	hud   *game.HUDLifebar
	view  *view.View
	list  view.List
	state view.State
	dark  lifebarhud.Darkener
	fsys  fs.FS
	// sheet is the lifebar's sprite file, opened on the first sprite; sprites
	// and glyphs are uploaded the first time a list asks for them. A nil entry
	// is one that could not be had, not asked for again.
	sheet   *bytes.Reader
	sprites map[spriteID]*Texture
	glyphs  map[lifebarGlyphKey]*Texture
	// tint and blend are those the list lifts with OpNoTint and OpNoBlend.
	tinted, blended bool
	tint            game.Tint
	passes          game.LayerBlend
}

func newLifebarHUD(hud *game.HUDLifebar, fsys fs.FS) *lifebarHUD {
	return &lifebarHUD{
		hud: hud, view: view.New(hud.Lifebar, hud.Resources, fsys), fsys: fsys,
		sprites: map[spriteID]*Texture{}, glyphs: map[lifebarGlyphKey]*Texture{},
	}
}

// spriteTexture is the texture of sprite group, image of the lifebar's sheet.
func (l *lifebarHUD) spriteTexture(group, image int) *Texture {
	id := spriteID{group, image}
	if t, asked := l.sprites[id]; asked {
		return t
	}
	l.sprites[id] = nil
	if l.hud.Sprites == "" || group < 0 || image < 0 {
		return nil
	}
	if l.sheet == nil {
		file, err := openSprites(l.fsys, l.hud.Sprites)
		if err != nil {
			return nil
		}
		l.sheet = file
	}
	px, wd, ht, err := sff.ResolveSpritePixels(l.sheet, group, image, nil)
	if err != nil || wd == 0 || ht == 0 {
		return nil
	}
	l.sprites[id] = NewTexture(px, wd, ht)
	return l.sprites[id]
}

// glyphTexture is the texture of the glyph op names.
func (l *lifebarHUD) glyphTexture(op *view.Op) *Texture {
	k := lifebarGlyphKey{op.Font, op.Bank, op.Rune}
	if t, asked := l.glyphs[k]; asked {
		return t
	}
	l.glyphs[k] = nil
	px, wd, ht, ok := l.view.GlyphPixels(op.Font, op.Bank, op.Rune)
	if !ok {
		return nil
	}
	l.glyphs[k] = NewTexture(px, wd, ht)
	return l.glyphs[k]
}

// build fills the lifebar's list for f's match, to paint by layers.
func (l *lifebarHUD) build(f *game.Flow, faces *[view.Portraits]faceSprite) {
	sizes := faceSizes(faces)
	lifebarhud.Fill(&l.state, f, &sizes)
	l.view.Draw(&l.list, &l.state, f.Match.Ticks())
	l.dark.Apply(&l.list, f)
}

// paintLayer paints the runs of the list on layer, each with a fresh state:
// no tint, no blend, no clip left from another run.
func (l *lifebarHUD) paintLayer(w *Window, layer int, faces *[view.Portraits]faceSprite) {
	for _, run := range l.list.Layers {
		if run.Layer == layer {
			l.paintOps(w, l.list.Ops[run.From:run.To], faces)
			w.NoClip()
		}
	}
}

func (l *lifebarHUD) drawSample(w *Window, ticks int) {
	l.view.Sample(&l.list, ticks)
	l.paintOps(w, l.list.Ops, &[view.Portraits]faceSprite{})
}

func faceSizes(faces *[view.Portraits]faceSprite) view.Faces {
	var out view.Faces
	for i, f := range faces {
		if f.tex != nil {
			out[i] = view.Face{Size: [2]int{f.tex.W, f.tex.H}, Axis: f.axis, Scl: f.scl}
		}
	}
	return out
}

// paintOps executes ops of the list in order.
func (l *lifebarHUD) paintOps(w *Window, ops []view.Op, faces *[view.Portraits]faceSprite) {
	l.tinted, l.blended = false, false
	for i := range ops {
		op := &ops[i]
		switch op.Kind {
		case view.OpSprite:
			l.quad(w, l.spriteTexture(op.Group, op.Image), op)
		case view.OpShift:
			if l.blended {
				l.quad(w, l.spriteTexture(op.Group, op.Image), op)
			}
		case view.OpFace:
			l.quad(w, faces[op.Face].tex, op)
		case view.OpGlyph:
			l.quad(w, l.glyphTexture(op), op)
		case view.OpText:
			w.Text(op.X, op.Y, 1, white, l.list.Texts[op.Text])
		case view.OpClip:
			w.Clip(op.X, op.Y, op.W, op.H)
		case view.OpNoClip:
			w.NoClip()
		case view.OpTint:
			l.tinted, l.tint = true, tintOf(l.list.Tints[op.Effect])
		case view.OpNoTint:
			l.tinted = false
		case view.OpBlend:
			l.blended, l.passes = true, game.LifebarBlendPasses(op.Blend)
		case view.OpNoBlend:
			l.blended = false
		case view.OpFill:
			w.Rect(op.X, op.Y, op.W, op.H, Color{R: float32(op.Color[0]) / 255, G: float32(op.Color[1]) / 255, B: float32(op.Color[2]) / 255, A: float32(op.Alpha) / 255})
		}
	}
}

// tintOf is the match painter's palette effect of the library's.
func tintOf(t lifebar.Tint) game.Tint {
	return game.Tint{On: true, Mul: t.Mul, Add: t.Add, Gray: t.Gray, Hue: t.Hue, Invert: t.Invert}
}

// lifebarCorners is where op's box is drawn, from its top left corner,
// clockwise: its edges moved along x by the op's shear, then each corner moved
// by its turn when it has one.
func lifebarCorners(op *view.Op) [4][2]float32 {
	corners := [4][2]float32{
		{op.X + op.ShearTop, op.Y}, {op.X + op.W + op.ShearTop, op.Y},
		{op.X + op.W + op.ShearBottom, op.Y + op.H}, {op.X + op.ShearBottom, op.Y + op.H},
	}
	if !op.Turned() {
		return corners
	}
	a, b, c, d, e, f := op.Turn[0], op.Turn[1], op.Turn[2], op.Turn[3], op.Turn[4], op.Turn[5]
	for i, corner := range corners {
		x, y := corner[0], corner[1]
		corners[i] = [2]float32{a*x + c*y + e, b*x + d*y + f}
	}
	return corners
}

// quad draws t where lifebarCorners puts op, under the tint and the blend the
// list holds.
func (l *lifebarHUD) quad(w *Window, t *Texture, op *view.Op) {
	if t == nil {
		return
	}
	corners := lifebarCorners(op)
	mirror := game.Mirror{H: op.FlipX}
	if !l.blended {
		w.spriteIn(l.state1(t, shadeTexture, BlendNormal), corners, mirror, Color{1, 1, 1, 1})
		return
	}
	for _, pass := range l.passes.Passes[:l.passes.Count] {
		switch pass.Shade {
		case game.PassBlack:
			w.spriteIn(batchState{tex: t, shade: shadeTexture, blend: pass.Blend}, corners, mirror, Color{0, 0, 0, pass.Weight})
		case game.PassGrey:
			w.spriteIn(batchState{tex: t, shade: shadeGrey, blend: pass.Blend}, corners, mirror, Color{1, 1, 1, pass.Weight})
		default:
			w.spriteIn(l.state1(t, shadeTexture, pass.Blend), corners, mirror, Color{1, 1, 1, pass.Weight})
		}
	}
}

// state1 is the batch of t drawn as sh with blend, in the palette effect the
// list holds when it holds one.
func (l *lifebarHUD) state1(t *Texture, sh shade, blend Blend) batchState {
	if l.tinted {
		return batchState{tex: t, shade: shadePalFX, blend: blend, fx: l.tint}
	}
	return batchState{tex: t, shade: sh, blend: blend}
}

func (l *lifebarHUD) delete() {
	for _, t := range l.sprites {
		if t != nil {
			t.Delete()
		}
	}
	for _, t := range l.glyphs {
		if t != nil {
			t.Delete()
		}
	}
}
