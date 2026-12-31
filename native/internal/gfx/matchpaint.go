package gfx

import (
	"bytes"
	"image/color"

	"github.com/openkakutou/engine/v2/match"
	"github.com/openkakutou/game/native/internal/game"
	"github.com/openkakutou/game/native/internal/matchview"
)

// drawMatch paints the match of f: the list the match view composes, then the
// lifebar over it. The sprites are uploaded the first time a match is drawn.
func (r *Renderer) drawMatch(f *game.Flow) {
	if !r.matchView.LoadedFor(f.Match) {
		r.loadMatch(f)
	}
	r.matchView.Match(&r.matchList, f)
	r.prepareLifebar(f)
	r.paintMatch(f, &r.matchList)
	r.drawHUD(f)
}

// loadMatch uploads every sprite the match can show, once, so the match loop
// never decodes, and the 3D models of its fighters and of its stage.
func (r *Renderer) loadMatch(f *game.Flow) {
	for _, t := range r.sprites {
		t.Delete()
	}
	clear(r.sprites)
	for _, t := range r.remapped {
		if t != nil {
			t.Delete()
		}
	}
	clear(r.remapped)
	clear(r.sheets)
	r.loadBodies(f)
	if r.lifebar != nil {
		r.lifebar.view.Reset()
	}
	r.matchView.Load(f, func(k matchview.Key, px []color.RGBA, wd, ht int) {
		r.sprites[k] = NewTexture(px, wd, ht)
	})
	r.loadStageModel()
	r.forgetFaces()
}

// loadBodies uploads the model of every fighter of the match, once, and frees
// those of the previous match with their pictures.
func (r *Renderer) loadBodies(f *game.Flow) {
	r.win.body.deletePictures()
	for _, b := range r.bodies {
		deleteBody(b)
	}
	clear(r.bodies)
	r.bodyOf = [match.MaxPlayers]*bodyModel{}
	for sheet := range match.MaxPlayers {
		fighter := f.Match.Member(sheet)
		if fighter == nil || fighter.Model == nil {
			continue
		}
		key := bodyKey{model: fighter.Model, slot: fighter.PalNo()}
		if r.bodies[key] == nil {
			r.bodies[key] = r.win.uploadBody(fighter.Model, key.slot)
		}
		r.bodyOf[sheet] = r.bodies[key]
	}
}

// loadStageModel uploads the match's 3D stage model, when it has one, and
// frees the previous match's.
func (r *Renderer) loadStageModel() {
	if r.stage != nil {
		deleteStage(r.stage)
		r.stage = nil
	}
	model := r.matchView.StageModel()
	if model != nil {
		r.stage = r.win.uploadStage(model)
	}
}

// paintMatch executes the list of the match view: every op's corners are on
// the view already, so each is one quad, or a clip, or a 3D stage. The pictures of the 3D bodies are drawn first.
func (r *Renderer) paintMatch(f *game.Flow, l *matchview.List) {
	w := r.win
	w.drawBodies(l, func(sheet int) *bodyModel { return r.bodyOf[sheet] })
	for i := range l.Ops {
		op := &l.Ops[i]
		switch op.Kind {
		case matchview.OpRect:
			w.RectQuad(op.Quad, Color{op.Colour[0], op.Colour[1], op.Colour[2], op.Colour[3]})
		case matchview.OpSprite:
			t := r.texture(f, op)
			if t == nil {
				continue
			}
			w.spriteIn(batchState{tex: t, shade: shadeOf(op.Shade), blend: op.Blend, fx: op.Tint}, op.Quad, op.Mirror, Color{op.Colour[0], op.Colour[1], op.Colour[2], op.Colour[3]})
		case matchview.OpLayerTiles:
			t := r.sprites[op.Sprite]
			if t == nil {
				continue
			}
			run := &op.Run
			colour := Color{op.Colour[0], op.Colour[1], op.Colour[2], op.Colour[3]}
			state := batchState{tex: t, shade: shadeOf(op.Shade), blend: op.Blend, fx: op.Tint}
			for ty := run.FirstY; ty < run.FirstY+run.CountY; ty++ {
				for tx := run.FirstX; tx < run.FirstX+run.CountX; tx++ {
					w.trapezoid(run.Shape(tx, ty), state, colour)
				}
			}
		case matchview.OpClip:
			w.Clip(op.Clip[0], op.Clip[1], op.Clip[2], op.Clip[3])
		case matchview.OpNoClip:
			w.NoClip()
		case matchview.OpStageModel:
			s := &l.Stage
			w.StageModel(r.stage, s.View.Matrix(s.Camera), s.Mul, s.Add, op.Front, s.Ticks)
		case matchview.OpLifebar:
			r.lifebar.paintLayer(w, op.Layer, &r.faces)
		}
	}
}

// shadeOf is the shader mode of a list's shade.
func shadeOf(s matchview.Shade) shade {
	switch s {
	case matchview.ShadeAddPass:
		return shadeAddPass
	case matchview.ShadeGrey:
		return shadeGrey
	case matchview.ShadePalFX:
		return shadePalFX
	}
	return shadeTexture
}

// texture is the texture op draws: its sprite's, or the same sprite in the
// palette it is remapped to when that sheet has one.
func (r *Renderer) texture(f *game.Flow, op *matchview.Op) *Texture {
	if op.Sprite.Sheet == matchview.SheetBody {
		pictures := r.win.body.pictures
		if op.Sprite.Image >= len(pictures) {
			return nil
		}
		return pictures[op.Sprite.Image]
	}
	t := r.sprites[op.Sprite]
	if t == nil || !op.Remap.On {
		return t
	}
	return r.remappedSprite(f, op.Sprite, op.Remap, t)
}

// remappedSprite is sprite k drawn with the palette remap names (RemapPal), t
// when the sheet has no such palette. It is decoded and uploaded the first
// time it is asked for.
func (r *Renderer) remappedSprite(f *game.Flow, k matchview.Key, remap game.Remap, t *Texture) *Texture {
	rk := remapKey{k, remap}
	if cached, ok := r.remapped[rk]; ok {
		if cached == nil {
			return t
		}
		return cached
	}
	if r.remapped == nil {
		r.remapped = map[remapKey]*Texture{}
		r.sheets = map[int]*bytes.Reader{}
	}
	r.remapped[rk] = nil
	fighter := f.Match.Member(k.Sheet)
	if fighter == nil {
		return t
	}
	file := r.sheets[k.Sheet]
	if file == nil {
		opened, err := openSprites(f.FS, fighter.SffPath)
		if err != nil {
			return t
		}
		file = opened
		r.sheets[k.Sheet] = file
	}
	px, wd, ht, err := fighter.ResolveSpriteRemapped(file, k.Group, k.Image, remap)
	if err != nil || wd != t.W || ht != t.H {
		return t
	}
	remappedTexture := NewTexture(px, wd, ht)
	r.remapped[rk] = remappedTexture
	return remappedTexture
}
