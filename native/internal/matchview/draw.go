package matchview

import (
	"github.com/openkakutou/character/air"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/game/native/internal/game"
)

// rect adds a flat colour over quad, laid on the view.
func (v *View) rect(quad [4][2]float32, colour [4]float32) {
	v.list.Ops = append(v.list.Ops, Op{Kind: OpRect, Quad: v.proj.quad(quad), Colour: colour})
}

// fill adds the rectangle x, y, wd by ht in colour.
func (v *View) fill(x, y, wd, ht float32, colour [4]float32) {
	v.rect(box(x, y, x+wd, y+ht), colour)
}

// cover adds colour over the whole view, whatever the screen shake does.
func (v *View) cover(colour [4]float32) {
	v.list.Ops = append(v.list.Ops, Op{Kind: OpRect, Quad: box(0, 0, ViewWidth, ViewHeight), Colour: colour})
}

// sprite adds one pass of a sprite over quad, laid on the view.
func (v *View) sprite(op Op, quad [4][2]float32) {
	op.Kind = OpSprite
	op.Quad = v.proj.quad(quad)
	v.list.Ops = append(v.list.Ops, op)
}

// looked adds sprite k, wd by ht with its top left at x, y, turned deg degrees
// around px, py, as l says: its backdrop darkened first when l asks, then the
// sprite, with its palette effect when it has one.
func (v *View) looked(k Key, remaps evaluator.PalRemaps, x, y, wd, ht float32, mirror game.Mirror, l look, px, py, deg float32) {
	quad := box(x, y, x+wd, y+ht)
	if deg != 0 {
		quad = turned(quad, px, py, deg)
	}
	remap := v.usableRemap(k, v.paletteOf(k, remaps))
	if l.darkens && l.backdrop < 1 {
		v.sprite(Op{Sprite: k, Remap: remap, Mirror: mirror, Shade: ShadeAddPass, Blend: game.BlendDarken, Colour: [4]float32{0, 0, 0, 1 - l.backdrop}}, quad)
	}
	if l.tint.On {
		v.sprite(Op{Sprite: k, Remap: remap, Mirror: mirror, Shade: ShadePalFX, Blend: l.blend, Tint: l.tint, Colour: [4]float32{1, 1, 1, l.alpha}}, quad)
		return
	}
	v.sprite(Op{Sprite: k, Remap: remap, Mirror: mirror, Shade: ShadeTexture, Blend: l.blend, Colour: [4]float32{1, 1, 1, l.alpha}}, quad)
}

// drawPass adds the things of one pass of the match's drawing order
// (Match.DrawOrder), the bottom of the picture first.
func (v *View) drawPass(f *game.Flow, pass game.DrawPass) {
	m := f.Match
	camX := float32(v.camX)
	for _, d := range v.order {
		if d.Pass != pass {
			continue
		}
		v.standDrawn(m, d)
		from := len(v.list.Ops)
		switch d.Kind {
		case game.DrawFighter:
			v.drawFighter(f, d)
		case game.DrawGhost:
			v.drawGhost(m, d)
		case game.DrawHelper:
			c := &m.Helpers(d.Slot)[d.Index].Context
			at := angleDrawn(d.Pos, c.Facing, c)
			at.tint = m.HelperTint(d.Slot, d.Index)
			at.remaps = m.HelperRemaps(d.Slot, d.Index)
			at.offsetFix = d.OffsetFix
			at.trans, at.alpha = d.Trans, d.TransAlpha
			if !d.Hidden {
				v.drawOwnAnim(m, d.Slot, game.Anim{No: d.Anim, Time: d.AnimTime, Owner: d.AnimOwner}, at, v.groundY, camX)
			}
		case game.DrawProjectile:
			at := unscaled(d.Pos, d.Facing, d.Scale)
			at.tint = m.ProjectileTint(d.Slot)
			at.remaps = m.FighterRemaps(d.Slot)
			v.drawOwnAnim(m, d.Slot, game.Anim{No: d.Anim, Time: d.AnimTime, Owner: d.Slot}, at, v.groundY, camX)
		case game.DrawExplod:
			v.drawExplod(m, d, m.Explods(d.Slot)[d.Index])
		case game.DrawSpark:
			v.drawSpark(m, m.Sparks.Live[d.Index])
		}
		v.proj.depth = standing{}
		if !m.Undarkened(d) {
			v.darken(from)
		}
	}
}

// standDrawn puts what d stands for at its fighter's depth. An explod placed on
// the screen has none (anim.go:1573-1579).
func (v *View) standDrawn(m *game.Match, d game.Drawn) {
	camX := float32(v.camX)
	depth := m.DepthOf(d.Slot)
	at := d.Pos
	switch d.Kind {
	case game.DrawFighter:
		x, y := fighterAt(m, d.Slot, v.groundY, camX)
		v.stand(depth, x, y)
		return
	case game.DrawGhost:
		at = m.GhostOf(d).Position
	case game.DrawExplod:
		if m.Explods(d.Slot)[d.Index].Space == "screen" {
			return
		}
		depth = depth.OfEffect()
	case game.DrawSpark:
		depth = depth.OfEffect()
	}
	v.stand(depth, ViewWidth/2+float32(at.X)-camX, fighterScreenY(v.groundY, float32(at.Y)))
}

// drawOwnAnim adds the animation anim (its frames are the animations of
// anim.Owner's character, a helper's ChangeAnim2 the opponent's) at a world
// position and facing, with the sprites of the fighter in slot.
func (v *View) drawOwnAnim(m *game.Match, slot int, anim game.Anim, at placed, groundY, camX float32) {
	if m.Fighter(slot) == nil {
		return
	}
	fr, ok := m.AnimFrame(anim)
	if !ok || fr.IsBlank() {
		return
	}
	k := Key{m.SheetOf(slot), fr.Group, fr.Image}
	size, found := v.size(k)
	if !found || !size.HasAxis {
		return
	}
	v.blit(k, size, fr, at, groundY, camX)
}

// drawEffect adds the animation anim of anims, animTime ticks in, at a world
// position and facing, with the sprites of the effects' sheet.
func (v *View) drawEffect(sheet int, anims []air.Animation, anim, animTime int, at placed, groundY, camX float32) {
	fr, ok := game.CurrentFrame(anims, anim, animTime)
	if !ok || fr.IsBlank() {
		return
	}
	k := Key{sheet, fr.Group, fr.Image}
	size, found := v.size(k)
	if !found || !size.HasAxis {
		return
	}
	v.blit(k, size, fr, at, groundY, camX)
}

// blit adds sprite k of frame fr, whose size is size, where at places it,
// scaled around its axis, additively when the frame asks.
func (v *View) blit(k Key, size Size, fr air.Frame, at placed, groundY, camX float32) {
	mirror := game.MirrorOf(at.facing, fr.Flip)
	kx, ky := float32(at.scale[0]), float32(at.scale[1])
	sx := ViewWidth/2 + float32(at.pos.X) - camX
	sy := fighterScreenY(groundY, float32(at.pos.Y))
	fix := at.fix()
	ox := game.SpriteOffsetX(game.FrameOffset(fr.X, fix[0]), size.W, size.AxisX, at.facing, mirror)
	oy := game.SpriteOffsetY(game.FrameOffset(fr.Y, fix[1]), size.H, size.AxisY, mirror)
	x, y := sx+ox*kx, sy+oy*ky
	w, h := float32(size.W)*kx, float32(size.H)*ky
	v.looked(k, at.remaps, x, y, w, h, mirror, lookOf(at.trans, at.alpha, string(fr.Blend), at.tint), sx, sy, float32(at.angle))
}
