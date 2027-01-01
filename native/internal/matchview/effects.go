package matchview

import (
	"math"

	"github.com/openkakutou/engine/v2/match"
	"github.com/openkakutou/game/native/internal/game"
	"github.com/openkakutou/game/native/internal/model3d"
	"github.com/openkakutou/stage"
)

// drawCasts adds the fighters' and helpers' reflections, then their shadows,
// each over what is behind it.
func (v *View) drawCasts(f *game.Flow) {
	m := f.Match
	camX := float32(v.camX)
	v.casts = m.Casts(v.casts)
	defer func() { v.proj.depth = standing{} }()
	for _, c := range v.casts {
		v.proj.depth = standing{}
		k := Key{m.SheetOf(c.SpriteOwner), c.Group, c.Image}
		if c.Posed.Model != nil {
			k, _ = v.body(m, c.Owner, c.Posed)
		} else if _, found := v.size(k); !found {
			continue
		}
		var corners [4][2]float32
		for i, p := range c.Corners {
			corners[i] = [2]float32{ViewWidth/2 + float32(p[0]) - camX, v.groundY + float32(p[1])}
		}
		depth := m.DepthOf(c.Owner)
		if c.Effect {
			depth = depth.OfEffect()
		}
		v.stand(depth, ViewWidth/2+float32(c.Anchor[0])-camX, v.groundY+float32(c.Anchor[1]))
		colour := [3]float32{float32(c.Colour[0]), float32(c.Colour[1]), float32(c.Colour[2])}
		weight := float32(c.Weight)
		if c.Kind == game.CastShadow {
			// Two passes of the sprite's shape: what is behind goes weight of
			// the way to the colour, itself taken at weight (Ikemen GO multiplies
			// it by the alpha before the blend does: src/anim.go:1139-1144 and
			// src/shaders/sprite.frag.glsl:122-129 @ v1.0.0), then the colour is
			// subtracted when asked.
			if weight > 0 {
				v.sprite(Op{Sprite: k, Shade: ShadeAddPass, Blend: game.BlendNormal, Colour: [4]float32{colour[0] * weight, colour[1] * weight, colour[2] * weight, weight}}, corners)
			}
			if c.Subtracts {
				v.sprite(Op{Sprite: k, Shade: ShadeAddPass, Blend: game.BlendSub, Colour: [4]float32{colour[0], colour[1], colour[2], 1}}, corners)
			}
			continue
		}
		// A reflection is the body as it is drawn, its palette effect and its
		// palettes included, at weight of its opacity, its colours times the
		// stage's (withStackedColor, image.go:444-461).
		blend := game.BlendNormal
		if c.Additive {
			blend = game.BlendAdd
		}
		op := Op{Sprite: k, Remap: v.usableRemap(k, v.paletteOf(k, c.Remaps)), Blend: blend}
		if c.Tint.On {
			op.Shade, op.Tint, op.Colour = ShadePalFX, c.Tint, [4]float32{1, 1, 1, weight}
			for i := range colour {
				op.Tint.Mul[i] *= colour[i]
			}
		} else {
			op.Shade, op.Colour = ShadeTexture, [4]float32{colour[0], colour[1], colour[2], weight}
		}
		from := len(v.list.Ops)
		v.sprite(op, corners)
		// A SuperPause darkens every reflection, that of the one who asked for it too, and no shadow (ShadowDraw,
		// ReflectionList.draw, v1.0.0, anim.go:1781).
		v.darken(from)
	}
}

// modelPalFX is the PalFX multiplication and addition of a stage's 3D model:
// white and nothing when it is not showing.
// shortcut: its hue, its share of colour and its inversion are not drawn on the model.
func modelPalFX(m *game.Match) (mul, add [3]float32) {
	mul, add = [3]float32{1, 1, 1}, [3]float32{}
	if tint := m.StageTint(); tint.On {
		mul, add = tint.Mul, tint.Add
	}
	return mul, add
}

// stageModel adds the stage's 3D model behind the fighters, or in front of
// them (its layer 1), if it has one.
func (v *View) stageModel(m *game.Match, front bool) {
	if v.model == nil {
		return
	}
	mul, add := modelPalFX(m)
	for i := range mul {
		mul[i] *= v.light
	}
	// Ikemen GO draws the model with its camera's position as it stands, the height not divided by the zoom the 2D layers take it with.
	// shortcut: during a Zoom, a model with zoomanchor is anchored for the zoom drawn, not for that of the camera
	// (zoomanchorcorrection, v1.0.0, model.go:2349): no stage of the collection has one.
	v.list.Stage = StageDraw{
		View:   game.StageView3D(m.Stage()),
		Camera: model3d.StageCamera{X: float32(v.camX), Y: float32(m.DrawnCamera().Y * game.ViewW / game.FighterSpace), Zoom: float32(m.DrawnCamera().Scale), Shake: float32(-m.Shake.Offset())},
		Mul:    mul, Add: add, Ticks: m.StageTicks(),
	}
	v.list.Ops = append(v.list.Ops, Op{Kind: OpStageModel, Front: front})
}

// drawLayers adds the stage elements at idx (back-to-front) where the stage
// library's placement of this tick puts them (game.StageLayers.Step): tiled and
// cut to the element's window, each with the blend StageLayers.Blend gives it (the
// action it plays, one an anim controller gave it included).
// A pass adds every tile before the next pass starts, so a layer's tiles stay
// in one batch. Layers are not zoomed, only shaken.
func (v *View) drawLayers(f *game.Flow, idx []int) {
	from := len(v.list.Ops)
	defer func() { v.darken(from) }()
	tint := f.Match.StageTint()
	for _, i := range idx {
		ref, p, ok := v.layers.Placement(i)
		if !ok {
			continue
		}
		blend := v.layers.Blend(i)
		sheet := SheetStage
		if !blend.Masked {
			sheet = SheetStageOpaque
		}
		k := Key{sheet, ref.Group, ref.Image}
		if _, found := v.size(k); !found {
			continue
		}
		clipped := p.ClipX != 0 || p.ClipY != 0 || p.ClipW != ViewWidth || p.ClipH != ViewHeight
		if clipped {
			v.list.Ops = append(v.list.Ops, Op{Kind: OpClip, Clip: [4]float32{float32(p.ClipX), float32(p.ClipY) + v.proj.shiftY, float32(p.ClipW), float32(p.ClipH)}})
		}
		for _, pass := range blend.Passes[:blend.Count] {
			v.addTiles(p, layerPaint(k, pass, tint))
		}
		if clipped {
			v.list.Ops = append(v.list.Ops, Op{Kind: OpNoClip})
		}
	}
}

// addTiles adds the copies of the placed sprite that the view shows, painted
// as paint says: one op for the run of them (the bounds of the copies that
// touch the view; the others draw nothing), or one op a copy when they are turned.
func (v *View) addTiles(p *stage.BGPlacement, paint Op) {
	if p.Angle != 0 {
		v.addTurnedTiles(p, paint)
		return
	}
	run := TileRun{
		X: p.X, Y: p.Y, StepX: p.StepX, StepY: p.StepY, BottomX: p.BottomX, BottomStepX: p.BottomStepX,
		Width: float32(p.Width), BottomWidth: float32(p.BottomWidth), Height: float32(p.Height), Shift: v.proj.shiftY,
	}
	minX, maxX, minY, maxY := math.MaxInt, math.MinInt, math.MaxInt, math.MinInt
	for ty := p.FirstY; ty < p.FirstY+p.CountY; ty++ {
		for tx := p.FirstX; tx < p.FirstX+p.CountX; tx++ {
			shape := run.Shape(tx, ty)
			if !touchesView(&shape) {
				continue
			}
			minX, maxX = min(minX, tx), max(maxX, tx)
			minY, maxY = min(minY, ty), max(maxY, ty)
		}
	}
	if minX > maxX {
		return
	}
	run.FirstX, run.CountX, run.FirstY, run.CountY = minX, maxX-minX+1, minY, maxY-minY+1
	paint.Kind, paint.Run = OpLayerTiles, run
	v.list.Ops = append(v.list.Ops, paint)
}

// addTurnedTiles adds op for each copy of the placed sprite, turned about its
// own axis (src/render.go:306-345, 523-531 @ v1.0.0).
// shortcut: a turned parallax whose edges differ in width is sheared along its
// diagonal; no stage at hand has one.
func (v *View) addTurnedTiles(p *stage.BGPlacement, op Op) {
	for ty := p.FirstY; ty < p.FirstY+p.CountY; ty++ {
		for tx := p.FirstX; tx < p.FirstX+p.CountX; tx++ {
			top, bottom := float64(tx)*p.StepX, float64(tx)*p.BottomStepX
			down := float64(ty) * p.StepY
			left, row := float32(p.X+top), float32(p.Y+down)
			bottomLeft, bottomRow := float32(p.BottomX+bottom), float32(p.Y+down+p.Height)
			corners := [4][2]float32{
				{left, row}, {left + float32(p.Width), row},
				{bottomLeft + float32(p.BottomWidth), bottomRow}, {bottomLeft, bottomRow},
			}
			v.sprite(op, turned(corners, float32(p.PivotX+bottom), float32(p.PivotY+down), float32(p.Angle)))
		}
	}
}

// touchesView reports whether the quad of a tile (see TileRun.Shape) can
// draw a pixel of the 320 x 240 view: its bounds, a pixel wide on each side
// for the rounding of the rows, meet it.
func touchesView(s *[6]float32) bool {
	left := min(s[0], s[0]+s[1], s[2], s[2]+s[3])
	right := max(s[0], s[0]+s[1], s[2], s[2]+s[3])
	top, bottom := min(s[4], s[4]+s[5]), max(s[4], s[4]+s[5])
	return right > -1 && left < ViewWidth+1 && bottom > -1 && top < ViewHeight+1
}

// layerPaint is how one pass of a layer paints its sprite k: the sprite changed
// by tint, the stage's PalFX, or its black shape or its grey, mixed as the pass
// says at the pass's weight.
func layerPaint(k Key, pass game.LayerPass, tint game.Tint) Op {
	op := Op{Sprite: k, Shade: ShadeTexture, Blend: pass.Blend, Colour: [4]float32{1, 1, 1, pass.Weight}}
	switch {
	case pass.Shade == game.PassBlack:
		op.Colour = [4]float32{0, 0, 0, pass.Weight}
	case pass.Shade == game.PassGrey:
		op.Shade = ShadeGrey
	case tint.On:
		op.Shade, op.Tint = ShadePalFX, tint
	}
	return op
}

// clsnLine is the thickness of a box's outline, in view pixels.
const clsnLine = 1

// drawClsn outlines the Clsn1 and Clsn2 boxes of the frame every fighter on
// the field shows, at the place its body is drawn. The stage's depth does not
// size them (char.go:8088), its field scale does.
// shortcut: on an open stage they stay where a depth of 0 is.
func (v *View) drawClsn(m *game.Match) {
	defer func() { v.proj.depth = standing{} }()
	for i := range match.MaxPlayers {
		if !m.OnField(i) {
			continue
		}
		fr, ok := m.AnimFrame(m.Anim[i])
		if !ok {
			continue
		}
		facing := m.FighterState(i).Facing
		x, y := fighterAt(m, i, v.groundY, float32(v.camX))
		v.stand(game.StageDepth{Scale: 1, Field: m.DepthOf(i).Field}, x, y)
		ctx := m.FighterContext(i)
		v.clsnShapes = game.ClsnBoxes(v.clsnShapes[:0], ctx, fr.Clsn2, 2, facing, float64(x), float64(y))
		for _, s := range v.clsnShapes {
			v.outline(s, clsn2Colour)
		}
		v.clsnShapes = game.ClsnBoxes(v.clsnShapes[:0], ctx, fr.Clsn1, 1, facing, float64(x), float64(y))
		for _, s := range v.clsnShapes {
			v.outline(s, clsn1Colour)
		}
	}
}

// outline adds the border of the box s, inside it, turned as the box is.
func (v *View) outline(s game.ClsnShape, c [4]float32) {
	x, y, wd, ht := float32(s.Rect.X), float32(s.Rect.Y), float32(s.Rect.W), float32(s.Rect.H)
	v.edge(s, x, y, wd, clsnLine, c)
	v.edge(s, x, y+ht-clsnLine, wd, clsnLine, c)
	v.edge(s, x, y+clsnLine, clsnLine, ht-2*clsnLine, c)
	v.edge(s, x+wd-clsnLine, y+clsnLine, clsnLine, ht-2*clsnLine, c)
}

// edge adds the rectangle x, y, wd by ht, a side of the border of the box s, turned around the box's centre when the box is.
func (v *View) edge(s game.ClsnShape, x, y, wd, ht float32, c [4]float32) {
	side := box(x, y, x+wd, y+ht)
	if s.Angle != 0 {
		side = turned(side, float32(s.Centre[0]), float32(s.Centre[1]), float32(s.Angle))
	}
	v.rect(side, c)
}
