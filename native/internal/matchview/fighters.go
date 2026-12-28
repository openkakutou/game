package matchview

import (
	"github.com/openkakutou/engine/v2"
	"github.com/openkakutou/engine/v2/match"
	"github.com/openkakutou/game/native/internal/game"
)

// drawFighter adds the fighter d stands for: its 3D body, its sprite, a
// placeholder when it has nothing to show, or nothing for a blank frame. The
// frame is the animation owner's (a thrown fighter shows its thrower's), the
// sprite and its axis the fighter's own, drawn at its own size (Ikemen GO
// changeAnimEx, char.go:5005-5044, cueDraw, 13508-13567).
func (v *View) drawFighter(f *game.Flow, d game.Drawn) {
	if d.Hidden {
		return
	}
	m := f.Match
	i := d.Slot
	camX := float32(v.camX)
	fs := m.FighterState(i)
	sx, sy := fighterAt(m, i, v.groundY, camX)
	body := m.BodyOf(i)
	switch body.Kind {
	case game.BodyModel:
		v.addBody(m, i, body, camX)
		return
	case game.BodyPlaceholder:
		v.drawPlaceholder(i, sx, sy)
		return
	}
	anim := game.Anim{No: d.Anim, Time: d.AnimTime, Owner: d.AnimOwner}
	fr, hasFrame := m.AnimFrame(anim)
	k := Key{m.SheetOf(i), fr.Group, fr.Image}
	var size Size
	hasSprite := false
	if hasFrame && !fr.IsBlank() && m.Fighter(i) != nil {
		size, hasSprite = v.size(k)
		hasSprite = hasSprite && size.HasAxis
	}
	switch fighterDrawn(hasFrame && fr.IsBlank(), hasSprite) {
	case drawSprite:
		mirror := game.MirrorOf(fs.Facing, fr.Flip)
		ox := game.SpriteOffsetX(game.FrameOffset(fr.X, d.OffsetFix[0]), size.HeaderW, size.AxisX, fs.Facing, mirror)
		oy := game.SpriteOffsetY(game.FrameOffset(fr.Y, d.OffsetFix[1]), size.H, size.AxisY, mirror)
		tint := m.FighterTint(i)
		at := angleDrawn(d.Pos, fs.Facing, m.FighterContext(i))
		kx, ky := float32(at.scale[0]), float32(at.scale[1])
		x, y := sx+ox*kx, sy+oy*ky
		wd, ht := float32(size.W)*kx, float32(size.H)*ky
		v.looked(k, m.FighterRemaps(i), x, y, wd, ht, mirror, lookOf(d.Trans, d.TransAlpha, string(fr.Blend), tint), sx, sy, float32(at.angle))
	case drawPlaceholder: // no sprite available: a placeholder body keeps the fighter visible
		v.drawPlaceholder(i, sx, sy)
	}
}

// addBody adds the 3D body of the fighter of slot, its model the one of the
// owner of the frame it shows, its joint matrices copied out of the pose that
// the next fighter's sampling reuses.
func (v *View) addBody(m *game.Match, slot int, body game.Body, camX float32) {
	l := v.list
	placement := m.BodyPlacement(slot, body, float64(v.groundY), float64(camX), v.screenGround)
	placement[13] += v.proj.shiftY
	l.Bodies = append(l.Bodies, Body{Sheet: m.SheetOf(m.Anim[slot].Owner), Placement: placement, Skin: len(l.Skin), SkinLen: len(body.Skin), Light: 1})
	l.Skin = append(l.Skin, body.Skin...)
	l.Ops = append(l.Ops, Op{Kind: OpBody, Body: len(l.Bodies) - 1})
}

// fighterAt is the view position of the feet of the fighter in slot: an
// Offset moves the drawing, x not mirrored (char.go:10441-10445).
func fighterAt(m *game.Match, slot int, groundY, camX float32) (x, y float32) {
	pos, off, _ := m.FighterSpot(slot)
	x = ViewWidth/2 + float32(pos.X+off[0]) - camX
	y = fighterScreenY(groundY, float32(pos.Y)) + float32(off[1])
	return x, y
}

// drawPlaceholder is the body of a fighter that has nothing to show.
func (v *View) drawPlaceholder(slot int, x, y float32) {
	colour := placeholderP1
	if slot&1 == 1 {
		colour = placeholderP2
	}
	v.fill(x-8, y-60, 16, 60, colour)
}

// drawGhost adds the ghost of an afterimage d stands for, tinted as its step
// asks: the sprite multiplied by its colour, then its add colour through the
// sprite's shape.
func (v *View) drawGhost(m *game.Match, d game.Drawn) {
	g := m.GhostOf(d)
	// A ghost of a thrown fighter is drawn from the thrower's animation and the
	// fighter's own sprites, as the fighter is, at the element the fighter showed.
	if m.Fighter(d.Slot) == nil {
		return
	}
	fr, ok := m.AnimFrame(g.Anim)
	if !ok || fr.IsBlank() {
		return
	}
	k := Key{m.SheetOf(d.Slot), fr.Group, fr.Image}
	size, found := v.size(k)
	if !found || !size.HasAxis {
		return
	}
	mirror := game.MirrorOf(g.Facing, fr.Flip)
	fix := g.OffsetFix
	if fix == ([2]float64{}) {
		fix = [2]float64{1, 1}
	}
	ox := game.SpriteOffsetX(game.FrameOffset(fr.X, fix[0]), size.HeaderW, size.AxisX, g.Facing, mirror)
	oy := game.SpriteOffsetY(game.FrameOffset(fr.Y, fix[1]), size.H, size.AxisY, mirror)
	sx := ViewWidth/2 + float32(g.Position.X) - float32(v.camX)
	sy := fighterScreenY(v.groundY, float32(g.Position.Y))
	kx, ky := float32(g.Scale[0]), float32(g.Scale[1])
	x, y := sx+ox*kx, sy+oy*ky
	wd, ht := float32(size.W)*kx, float32(size.H)*ky
	quad := box(x, y, x+wd, y+ht)
	remap := v.usableRemap(k, v.paletteOf(k, g.Remaps))
	trail := &m.AfterImages[d.Slot]
	l := lookOf(trail.Trans, trail.Alpha, string(fr.Blend), game.Tint{})
	if l.darkens && l.backdrop < 1 {
		v.sprite(Op{Sprite: k, Remap: remap, Mirror: mirror, Shade: ShadeAddPass, Blend: game.BlendDarken, Colour: [4]float32{0, 0, 0, 1 - l.backdrop}}, quad)
	}
	v.sprite(Op{Sprite: k, Remap: remap, Mirror: mirror, Shade: ShadeTexture, Blend: l.blend, Colour: [4]float32{g.Mul[0], g.Mul[1], g.Mul[2], l.alpha}}, quad)
	if g.Add != [3]float32{} {
		// Ikemen GO adds, then multiplies: (colour + add) * mul (v1.0.0, sprite.frag.glsl:120-123).
		add := [3]float32{g.Add[0] * g.Mul[0], g.Add[1] * g.Mul[1], g.Add[2] * g.Mul[2]}
		blend := game.BlendAdd
		if l.blend == game.BlendSub {
			blend = game.BlendSub
		}
		v.sprite(Op{Sprite: k, Remap: remap, Mirror: mirror, Shade: ShadeAddPass, Blend: blend, Colour: [4]float32{add[0], add[1], add[2], l.alpha}}, quad)
	}
}

// drawSpark adds the hit spark sp over the stage: a common one from the
// fightfx sheet at its own size, an own one from its attacker's at the
// attacker's ratio, both times the HitDef's sparkscale.
func (v *View) drawSpark(m *game.Match, sp game.HitSpark) {
	anims, sheet := m.CommonAnimations(), SheetCommon
	if !sp.Own && !m.CommonAnimExists(sp.Anim) {
		return
	}
	if sp.Own {
		fighter := m.Fighter(sp.Slot)
		if fighter == nil {
			return
		}
		anims, sheet = fighter.Char.Animations, m.SheetOf(sp.Slot)
	}
	fr, ok := game.CurrentFrame(anims, sp.Anim, sp.Age)
	if !ok || fr.IsBlank() {
		return
	}
	k := Key{sheet, fr.Group, fr.Image}
	size, found := v.size(k)
	if !found || !size.HasAxis {
		return
	}
	mirror := game.MirrorOf(sp.Facing, fr.Flip)
	at := game.CommonPosition(match.Position{X: sp.X, Y: sp.Y}, sp.Scl)
	sx := ViewWidth/2 + float32(at.X) - float32(v.camX)
	sy := fighterScreenY(v.groundY, float32(at.Y))
	drawScl := sp.DrawScl
	if !sp.Own {
		// A common effect keeps its own size whatever the space of the fighter that shows it (animSpriteSetup,
		// v1.0.0, char.go:7397-7414).
		drawScl = 1
	}
	kx, ky := float32(drawScl*sp.Scale[0]), float32(drawScl*sp.Scale[1])
	ox := game.SpriteOffsetX(float32(fr.X), size.W, size.AxisX, sp.Facing, mirror)
	oy := game.SpriteOffsetY(float32(fr.Y), size.H, size.AxisY, mirror)
	blend := game.BlendNormal
	if game.AdditiveBlend(string(fr.Blend)) {
		blend = game.BlendAdd
	}
	x, y := sx+ox*kx, sy+oy*ky
	v.sprite(Op{Sprite: k, Mirror: mirror, Shade: ShadeTexture, Blend: blend, Colour: [4]float32{1, 1, 1, 1}}, box(x, y, x+float32(size.W)*kx, y+float32(size.H)*ky))
}

// drawExplod adds the explod e of slot: a common one from the fightfx sheet or
// the one of the GO effects,
// the others with its side's sprites, over the ground (camera at 0) moved by
// the camera's height as its space asks.
// shortcut: vfacing (upside down) is not drawn.
func (v *View) drawExplod(m *game.Match, d game.Drawn, e engine.Explod) {
	slot := d.Slot
	camera := m.EngineCamera()
	camX := float32(v.camX)
	// A screen-space explod is placed on the screen, out of the zoom and the
	// screen shake and unmoved by the camera (anim.go:1573-1579), in its order
	// among the others.
	groundRow, cameraX, zoomed := game.ExplodFrame(e.Space, v.screenGround, float64(camX), v.camY)
	groundY, explodX := float32(groundRow), float32(cameraX)
	kept := v.proj
	if !zoomed {
		v.proj = projection{}
	}
	// A stage explod is placed with the camera after this tick's step, as
	// Ikemen GO places it; a screen one stays at its Position.
	pos := e.Position
	if zoomed {
		pos = e.PlacedAt(camera)
		groundY = v.groundY
	}
	// Its place and its size are in its owner's space.
	scl := e.LocalScl()
	at := placed{pos: game.CommonPosition(pos, scl), facing: e.Facing, scale: [2]float64{e.Scale[0] * scl, e.Scale[1] * scl}, trans: e.Trans, alpha: e.Alpha}
	if e.VFlip {
		// vfacing = -1: upside down about its axis (Explod.cueDraw, v1.0.0, char.go:2227-2230).
		at.scale[1] = -at.scale[1]
	}
	at.tint = m.ExplodTint(slot, e)
	at.remaps = m.ExplodRemaps(slot, e)
	switch {
	case e.GoFx:
		// At the effects' own size, whatever space its fighter is written in (animSpriteSetup, v1.0.0, char.go:7397-7414).
		fx := m.GoFx()
		at.scale[0] *= fx.Scale / scl
		at.scale[1] *= fx.Scale / scl
		v.drawEffect(SheetGoFx, fx.Anims, d.Anim, d.AnimTime, at, groundY, explodX)
	case e.Common:
		// At their own size as well.
		at.scale[0] /= scl
		at.scale[1] /= scl
		v.drawEffect(SheetCommon, m.CommonAnimations(), d.Anim, d.AnimTime, at, groundY, explodX)
	default:
		v.drawOwnAnim(m, slot, game.Anim{No: d.Anim, Time: d.AnimTime, Owner: slot}, at, groundY, explodX)
	}
	v.proj = kept
}
