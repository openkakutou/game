package matchview

import (
	"github.com/openkakutou/engine/v2"
	"github.com/openkakutou/engine/v2/match"
	"github.com/openkakutou/game/native/internal/game"
)

// drawFighter adds the fighter d stands for: its sprite or the picture of its 3D body, a
// placeholder when it has nothing to show, or nothing for a blank frame. The
// frame is the animation owner's (a thrown fighter shows its thrower's), the
// sprite and its axis the sprite owner's (the fighter's own unless spriteplayerno
// names another), drawn at the size of the character whose picture it still is
// (Context.DrawScale: its localcoord ratio, and the fighter's own size.xscale and
// size.yscale), its frame offsets at the fix d.OffsetFix (Ikemen GO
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
	anim := game.Anim{No: d.Anim, Time: d.AnimTime, Owner: d.AnimOwner, SpriteOwner: d.SpriteOwner, Sprites: d.Sprites}
	fr, hasFrame := m.AnimFrame(anim)
	var k Key
	var size Size
	hasSprite := false
	if hasFrame {
		k, size, hasSprite = v.shown(m, i, anim, fr, fs.Facing)
	}
	switch fighterDrawn(hasFrame && !game.ShowsBody(fr.Frame), hasSprite) {
	case drawSprite:
		ctx := m.FighterContext(i)
		at := angleDrawn(d.Pos, fs.Facing, ctx, m.DrawnSize(ctx, anim))
		p := fr.Place(size.byHeader(), fs.Facing, at.scale, at.angle, d.OffsetFix)
		v.looked(k, m.FighterDrawnRemaps(i, d.SpriteOwner), sx, sy, p, lookOf(d.Trans, d.TransAlpha, fr, m.FighterTint(i)))
	case drawPlaceholder: // no sprite available: a placeholder body keeps the fighter visible
		v.drawPlaceholder(i, sx, sy)
	}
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
	// A ghost is drawn from the animation and the sprites the fighter showed, at the
	// element it showed.
	if m.Fighter(d.Slot) == nil {
		return
	}
	fr, ok := m.AnimFrame(g.Anim)
	if !ok {
		return
	}
	k, size, found := v.shown(m, d.Slot, g.Anim, fr, g.Facing)
	if !found {
		return
	}
	fix := g.OffsetFix
	if fix == ([2]float64{}) {
		fix = [2]float64{1, 1}
	}
	p := fr.Place(size.byHeader(), g.Facing, g.Scale, g.Angle, fix)
	mirror := p.Mirror
	quad := placedQuad(p, ViewWidth/2+float32(g.Position.X)-float32(v.camX), fighterScreenY(v.groundY, float32(g.Position.Y)))
	remap := v.usableRemap(k, v.paletteOf(k, g.Remaps))
	trail := &m.AfterImages[d.Slot]
	l := lookOf(trail.Trans, trail.Alpha, fr, game.Tint{})
	for _, pass := range l.passes.Passes[:l.passes.Count] {
		op := layerPaint(k, pass, l.tint)
		op.Remap, op.Mirror = remap, mirror
		if pass.Shade == game.PassSprite {
			op.Colour = [4]float32{g.Mul[0], g.Mul[1], g.Mul[2], pass.Weight}
		}
		v.sprite(op, quad)
		if pass.Shade != game.PassSprite || g.Add == [3]float32{} {
			continue
		}
		// Ikemen GO adds, then multiplies: (colour + add) * mul (v1.0.0, sprite.frag.glsl:120-123).
		add := [3]float32{g.Add[0] * g.Mul[0], g.Add[1] * g.Mul[1], g.Add[2] * g.Mul[2]}
		blend := game.BlendAdd
		if pass.Blend == game.BlendSub {
			blend = game.BlendSub
		}
		v.sprite(Op{Sprite: k, Remap: remap, Mirror: mirror, Shade: ShadeAddPass, Blend: blend, Colour: [4]float32{add[0], add[1], add[2], pass.Weight}}, quad)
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
	fr, ok := game.ShownFrameOf(anims, sp.Anim, sp.Age)
	if !ok || fr.IsBlank() {
		return
	}
	k := Key{sheet, fr.Group, fr.Image}
	size, found := v.size(k)
	if !found || !size.HasAxis {
		return
	}
	at := game.CommonPosition(match.Position{X: sp.X, Y: sp.Y}, sp.Scl)
	sx := ViewWidth/2 + float32(at.X) - float32(v.camX)
	sy := fighterScreenY(v.groundY, float32(at.Y))
	drawScl := sp.DrawScl
	if !sp.Own {
		// A common effect keeps its own size whatever the space of the fighter that shows it (animSpriteSetup,
		// v1.0.0, char.go:7397-7414).
		drawScl = 1
	}
	p := fr.Place(size.byWidth(), sp.Facing, [2]float64{drawScl * sp.Scale[0], drawScl * sp.Scale[1]}, 0, [2]float64{1, 1})
	v.looked(k, nil, sx, sy, p, lookOf("", [2]int{}, fr, m.FillTint()))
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
	at.angle = e.DrawnAngle()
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
		v.drawOwnAnim(m, slot, game.Anim{No: d.Anim, Time: d.AnimTime, Owner: slot, SpriteOwner: slot}, at, groundY, explodX)
	}
	v.proj = kept
}
