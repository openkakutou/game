package game

import (
	"io/fs"
	"math"
	"slices"

	"github.com/openkakutou/character/air"
	"github.com/openkakutou/engine/v2"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/match"
	"github.com/openkakutou/stage"
)

// CastKind tells a shadow from a reflection.
type CastKind int

const (
	CastShadow CastKind = iota
	CastReflection
)

// Cast is one shadow or reflection to draw: the sprite of a fighter's or
// helper's frame, laid on the stage's floor as the stage asks (Ikemen GO's
// ShadowSprite and ReflectionSprite, anim.go:1632-2200 @ 54d4148a). Both
// builds draw the list Match.Casts gives, in its order, and compute nothing.
type Cast struct {
	Kind CastKind
	// Owner is the slot of the fighter that casts it, whatever animation it
	// shows; SpriteOwner is the slot whose sprites draw it, its own unless
	// spriteplayerno names another: its sheet is Match.SheetOf(SpriteOwner).
	Owner, SpriteOwner int
	Group, Image       int
	// Posed is the 3D body that casts it, whose picture takes the sprite's place; its Model is nil for a sprite.
	Posed Posed
	// Helper says a helper casts it, not a fighter.
	Helper bool
	// Corners are where the texture's top left, top right, bottom right and
	// bottom left corners land: x in the common space from the stage's origin,
	// y down from the fighters' ground line.
	Corners [4][2]float64
	// Anchor is where the body's own anchor goes in it, in the Corners' space.
	Anchor [2]float64
	// Effect says an explod casts it (see StageDepth.OfEffect).
	Effect bool
	// Colour is the shadow's tint, or the reflection's multiplier (0 to 1).
	Colour [3]float64
	// Weight (0 to 1) is how far a shadow darkens towards Colour where the
	// sprite is, or how opaque a reflection is. A shadow of Weight 0 only has
	// its second pass.
	Weight float64
	// Subtracts is a shadow's second pass: Colour is subtracted where the
	// sprite is (the stage asks for a colour as well as an intensity).
	Subtracts bool
	// Additive is a reflection of a fighter drawn additively.
	Additive bool
	// Tint is the palette effect a reflection takes from its body, and Remaps the
	// palettes it is drawn with (a shadow is the sprite's shape alone).
	Tint   Tint
	Remaps evaluator.PalRemaps
	// priority orders the casts: lowest drawn first.
	priority int
}

// AngleDrawn is the size and angle a fighter or helper facing facing is drawn
// with: size (Match.DrawnSize), with its AngleDraw's scale and angle on top
// while it runs one (negated facing left, char.go:13533-13540).
func AngleDrawn(c *evaluator.Context, size [2]float64, facing match.Facing) (scale [2]float64, angle float64) {
	if !c.AngleDraw {
		return size, 0
	}
	scale = [2]float64{c.AngleDrawScale[0] * size[0], c.AngleDrawScale[1] * size[1]}
	angle = c.Angle
	if facing == match.FacingLeft {
		angle = -angle
	}
	return scale, angle
}

// DrawnSize is the size the fighter or helper of ctx is drawn at while it shows anim: Context.DrawScale, the ratio of the
// sprites' owner. A 3D frame is drawn with the model of the animation's owner, so it takes that owner's ratio instead
// (OpenKakutou only, Ikemen GO has no 3D body: no reference). Every drawing of a fighter or helper takes its size here.
func (m *Match) DrawnSize(ctx *evaluator.Context, anim Anim) [2]float64 {
	fr, ok := m.AnimFrame(anim)
	if !ok || fr.Pose == nil || m.Fighter(anim.Owner) == nil {
		return ctx.DrawScale()
	}
	return m.ModelSize(ctx, anim.Owner)
}

// ModelSize is DrawnSize for a 3D frame whose model is that of the fighter in slot owner.
func (m *Match) ModelSize(ctx *evaluator.Context, owner int) [2]float64 {
	size := ctx.DrawScale()
	ratio := float64(m.FighterContext(owner).Consts.RawLocalScl()) / ctx.DrawScl()
	return [2]float64{size[0] * ratio, size[1] * ratio}
}

// FrameOffset is a frame's AIR offset times fix (AnimOffsetFix), in single
// precision as Ikemen GO multiplies it; fix 1 leaves it as it is.
func FrameOffset(offset, fix float64) float32 {
	if fix == 1 {
		return float32(offset)
	}
	return float32(offset) * float32(fix)
}

// SpriteCorners are the corners of the sprite of fr, size, drawn as a fighter draws it (ShownFrame.Place): its anchor at
// (ax, ay). They are the texture's top left, top right, bottom right and bottom left corners (a mirrored sprite has them
// swapped), y down.
func SpriteCorners(fr ShownFrame, size SpriteSize, facing match.Facing, scale [2]float64, angle, ax, ay float64, offsetFix [2]float64) [4][2]float64 {
	p := fr.Place(size, facing, scale, angle, offsetFix)
	x0, y0 := ax+float64(p.X), ay+float64(p.Y)
	x1, y1 := x0+float64(p.W), y0+float64(p.H)
	c := [4][2]float64{{x0, y0}, {x1, y0}, {x1, y1}, {x0, y1}}
	if p.Mirror.H {
		c[0], c[1], c[2], c[3] = c[1], c[0], c[3], c[2]
	}
	if p.Mirror.V {
		c[0], c[1], c[2], c[3] = c[3], c[2], c[1], c[0]
	}
	if p.Angle == 0 {
		return c
	}
	px, py := ax+float64(p.PivotX), ay+float64(p.PivotY)
	sin, cos := math.Sincos(-float64(p.Angle) * math.Pi / 180)
	for i, corner := range c {
		dx, dy := corner[0]-px, corner[1]-py
		c[i] = [2]float64{px + dx*cos - dy*sin, py + dx*sin + dy*cos}
	}
	return c
}

// imageSpot is where a sprite drawn at the body anchor goes as a shadow or a
// reflection: the anchor it is laid at and the factors the stage gives.
type imageSpot struct {
	ax, ay         float64
	xscale, yscale float64
	// shear moves each row of the body along x by its height over the ground,
	// above the anchor's own (the stage's xshear).
	shear, above float64
	// slantScale is how much of the body's height slants: all of it for a shadow, what its y scale leaves for a
	// reflection (v1.0.0, anim.go:1638, 1909).
	slantScale float64
}

// laid moves the corners of the body's sprite, anchored at (bx, by), to the
// spot: the picture is scaled about its anchor by xscale along x and turned
// upside down and scaled by yscale along y (Ikemen GO draws it with a
// negative y scale, anim.go:1840-1850, 2103-2106), then slanted from the
// ground up by its shear (src/anim.go:1620-1689 @ v1.0.0).
// shortcut: a frame's own y offset slants with the body, and a turned body is
// slanted as it stands, where Ikemen GO works them a little otherwise.
func (s imageSpot) laid(body [4][2]float64, bx, by float64) [4][2]float64 {
	for i, p := range body {
		slant := s.shear * ((p[1]-by)*s.slantScale - s.above)
		body[i] = [2]float64{s.ax + (p[0]-bx)*s.xscale + slant, s.ay - (p[1]-by)*s.yscale}
	}
	return body
}

// fadeFactor is the share of a shadow or a reflection that is lost at height
// above the ground: 0 at full strength, 1 and over where it is not drawn. The
// stage gives the heights in its own units (anim.go:1735-1746, 2053-2066).
func fadeFactor(img stage.FighterImage, scale, above float64) float64 {
	begin, end := float64(img.FadeBegin)*scale, float64(img.FadeEnd)*scale
	if begin <= end {
		return 0
	}
	pos := -above // Ikemen GO's y points down
	if pos <= end {
		return 1
	}
	if pos >= begin {
		return 0
	}
	return (begin - pos) / (begin - end)
}

// shadowPasses are the two passes of a shadow (anim.go:1264-1300, 1717-1731):
// the darkening weight (0 to 1) and tint, and whether the colour is also
// subtracted. alpha is the sprite's opacity (0 to 255) after the fade. The
// stage's colour (black on a MUGEN 1.1 stage) takes the stage's intensity.
func shadowPasses(img stage.FighterImage, black bool, alpha int) (weight float64, colour [3]float64, subtracts bool) {
	rgb := [3]int{img.Color.R, img.Color.G, img.Color.B}
	if black {
		rgb = [3]int{}
	}
	return passesOf(img.Intensity, rgb, alpha, true)
}

// passesOf is shadowPasses for any colour and intensity: only the stage's
// colour (stageColour) lets the sprite's opacity thin the intensity out, a
// colour a body or a ModifyShadow gives keeps it (anim.go:1752-1759).
func passesOf(intensity int, rgb [3]int, alpha int, stageColour bool) (weight float64, colour [3]float64, subtracts bool) {
	if stageColour && alpha < 255 {
		intensity = intensity * alpha >> 8
	}
	any := false
	for i, v := range rgb {
		v = v * alpha >> 8
		colour[i] = float64(v) / 255
		any = any || v != 0
	}
	if intensity > 0 {
		weight = float64(intensity) / 255
	}
	return weight, colour, any
}

// packedShadow is the colour an Explod's shadow or a Projectile's projshadow
// gives, three values as Ikemen GO packs them: a negative number is the
// stage's own colour (char.go:2496-2500, 3352-3354).
func packedShadow(v [3]int) (rgb [3]int, stageColour bool) {
	packed := v[0]<<16 | v[1]&0xff<<8 | v[2]&0xff
	if packed < 0 {
		return rgb, true
	}
	return [3]int{packed >> 16 & 0xff, packed >> 8 & 0xff, packed & 0xff}, false
}

// caster is what the lists of shadows and reflections read of a body: a
// fighter, a helper, an explod or a projectile.
type caster struct {
	slot int // the slot whose sprites draw it
	// ctx is the state machine of a fighter or a helper; an explod or a
	// projectile has none.
	ctx  *evaluator.Context
	anim Anim
	pos  match.Position // in the common space, y up
	off  [2]float64     // its drawing offset, y down
	// ground is the row its height is counted from, y down: the offset of a
	// fighter or a helper in its own space (groundLevel, v1.0.0, char.go:13064).
	ground     float64
	facing     match.Facing
	helper     bool
	tint       Tint
	remaps     evaluator.PalRemaps
	shadowDrop float64 // size.shadowoffset in the common space
	scale      [2]float64
	angle      float64
	// offsetFix is the body's and reflection's, shadowFix the shadow's (AnimShadowOffsetFix).
	offsetFix [2]float64
	shadowFix [2]float64
	priority  int
	// trans is its Trans controller's type ("" or default for its frame's blend, see OwnBlend) and
	// transAlpha the shadow alpha that Trans gives.
	trans      string
	transAlpha int
	// own tells an explod or a projectile, which has the shadow colour it
	// wrote (shadowColour) and casts a shadow or a reflection only when it
	// asks (shadow, reflection).
	own                bool
	explod             bool
	shadowColour       [3]int
	shadow, reflection bool
}

// Casts appends to dst the shadows and reflections of the projectiles, the
// fighters, the helpers and the explods on the field, in the order they are
// drawn: the reflections, then the shadows, each list from the lowest
// sprpriority up, and where two have the same one the later body first
// (Ikemen GO sorts them descending and draws the list backwards,
// anim.go:1693-1712). A stage whose shadows and reflections are off, a body
// asserting noshadow or invisible, and a match where anyone asserts
// globalnoshadow give none.
// shortcut: no cast for an explod of the common fightfx sheet
// or placed on the screen, nor for a vfacing one; of ModifyShadow and
// ModifyReflection only the colour, the intensity, the offset and the scales
// are applied: the angle, shear, projection, window and animation are not, nor
// are the stage's angle, xangle, yangle, projection, focallength,
// window and shader; upgrade as the engine gives them.
func (m *Match) Casts(dst []Cast) []Cast {
	dst = dst[:0]
	if m.stage == nil || m.AssertedByAny("globalnoshadow") {
		return dst
	}
	for slot := range match.MaxPlayers {
		if !m.OnField(slot) {
			continue
		}
		list := m.Projectiles(slot)
		for i := range list {
			dst = m.castOf(dst, m.projectileCaster(slot, &list[i]))
		}
	}
	for slot := range match.MaxPlayers {
		if !m.OnField(slot) {
			continue
		}
		for _, c := range m.casters(slot) {
			dst = m.castOf(dst, c)
		}
	}
	for _, d := range m.explodsInDrawOrder() {
		if d.kind != DrawExplod {
			continue
		}
		e := m.Explods(d.slot)[d.index]
		if e.Common || e.Space == "screen" || e.VFlip {
			continue
		}
		dst = m.castOf(dst, m.explodCaster(d.slot, e, d.priority))
	}
	return orderCasts(dst)
}

// casters are the bodies of slot: its fighter
// and its helpers.
func (m *Match) casters(slot int) []caster {
	m.casterBuf = m.casterBuf[:0]
	ctx := m.FighterContext(slot)
	fighter := caster{slot: slot, ctx: ctx, anim: m.DrawnAnim(slot), pos: drawnPosition(ctx), facing: m.FighterState(slot).Facing}
	fighter.tint, fighter.remaps = m.FighterTint(slot), m.FighterDrawnRemaps(slot, fighter.anim.SpriteOwner)
	fighter.shadowDrop = match.ToCommon(m.program(slot).Constants.Lookup("size.shadowoffset").Float(), ctx.Scl())
	fighter.fillFrom(ctx, m.DrawnSize(ctx, fighter.anim))
	m.casterBuf = append(m.casterBuf, fighter)
	helpers := m.Helpers(slot)
	for i := range helpers {
		hc := &helpers[i].Context
		c := caster{slot: slot, ctx: hc, anim: m.drawnAnim(slot, hc), pos: drawnPosition(hc), facing: hc.Facing, helper: true}
		c.tint, c.remaps = m.HelperTint(slot, i), m.HelperDrawnRemaps(slot, i, c.anim.SpriteOwner)
		// The helper's own size.shadowoffset, its player's unless the Helper
		// controller gave one.
		c.shadowDrop = match.ToCommon(hc.Consts.Lookup("size.shadowoffset").Float(), hc.Scl())
		c.fillFrom(hc, m.DrawnSize(hc, c.anim))
		m.casterBuf = append(m.casterBuf, c)
	}
	return m.casterBuf
}

// fillFrom sets what a fighter or a helper casts from its state machine: its
// size and angle, its drawing offset, its sprite priority and its Trans controller.
func (c *caster) fillFrom(ctx *evaluator.Context, size [2]float64) {
	c.scale, c.angle = AngleDrawn(ctx, size, c.facing)
	c.offsetFix, c.shadowFix = AnimOffsetFix(ctx), AnimShadowOffsetFix(ctx)
	c.off, c.ground = shakenOffset(ctx), -ctx.DrawnAt(match.Position{}).Y
	c.priority = ctx.SprPriority
	c.trans, c.transAlpha = ctx.Trans, 255-ctx.TransAlpha[1]
	c.shadow, c.reflection = true, true
}

// projectileCaster is the body of the projectile p of slot, drawn at its own
// size with the sprites of its thrower (char.go:3240-3385).
func (m *Match) projectileCaster(slot int, p *engine.Projectile) caster {
	c := caster{slot: slot, anim: Anim{No: p.Anim, Time: ShownTime(p.AnimTime), Owner: slot, SpriteOwner: slot}, pos: CommonPosition(p.Position, p.LocalScl()), facing: p.Facing}
	c.scale, c.offsetFix, c.shadowFix, c.priority = p.DrawScale(), [2]float64{1, 1}, [2]float64{1, 1}, p.SprPriority
	c.tint, c.remaps = m.ProjectileTint(slot), m.FighterRemaps(slot)
	c.own, c.shadowColour = true, p.Shadow
	c.shadow, c.reflection = p.HasShadow(), p.HasReflection()
	return c
}

// explodCaster is the body of the explod e of slot, drawn where its camera of
// this tick places it (char.go:2362-2535); priority is where its draw order
// puts it.
func (m *Match) explodCaster(slot int, e engine.Explod, priority int) caster {
	scl := e.LocalScl()
	c := caster{slot: slot, anim: Anim{No: e.Anim, Time: e.AnimTime, Owner: slot, SpriteOwner: slot}, facing: e.Facing}
	c.pos = CommonPosition(e.PlacedAt(m.EngineCamera()), scl)
	c.scale, c.angle = [2]float64{e.Scale[0] * scl, e.Scale[1] * scl}, e.DrawnAngle()
	c.offsetFix, c.shadowFix, c.priority = [2]float64{1, 1}, [2]float64{1, 1}, priority
	c.tint, c.remaps = m.ExplodTint(slot, e), m.ExplodRemaps(slot, e)
	c.trans = e.Trans
	if alpha, fromFrame := e.ShadowAlpha(); !fromFrame {
		c.transAlpha = alpha
	}
	c.own, c.explod, c.shadowColour = true, true, e.Shadow
	c.shadow, c.reflection = e.HasShadow(), e.HasReflection()
	return c
}

// castOf appends c's reflection and shadow when the stage asks for them
// (char.go:13629-13755).
func (m *Match) castOf(dst []Cast, c caster) []Cast {
	var shadowMod, reflectMod evaluator.ShadowModifiers
	if c.ctx != nil {
		if c.ctx.Asserted.Has("invisible") || c.ctx.Asserted.Has("noshadow") {
			return dst
		}
		shadowMod, reflectMod = c.ctx.Shadow, c.ctx.Reflection
	}
	// The frame is the animation owner's, the sprite the sprite owner's (a thrown
	// fighter, a ChangeAnim2, is drawn with its own).
	sprites := m.Fighter(c.anim.SpriteOwner)
	fr, ok := m.AnimFrame(c.anim)
	if sprites == nil || !ok || !ShowsBody(fr.Frame) {
		return dst
	}
	posed, is3D := m.Posed(c.anim.Owner, fr.Frame, c.facing)
	var sp sprite
	if is3D {
		picture := posed.Model.Picture()
		sp = sprite{Width: picture.W, Height: picture.H, AxisX: picture.AxisX, AxisY: picture.AxisY}
	} else {
		sp, ok = m.spriteOf(sprites, fr.Frame)
		if !ok {
			return dst
		}
	}
	bx, by := c.pos.X+c.off[0], -c.pos.Y+c.off[1]
	size := SpriteSize{W: sp.Width, H: sp.Height, MirrorW: sp.Width, AxisX: sp.AxisX, AxisY: sp.AxisY}
	body := SpriteCorners(fr, size, c.facing, c.scale, c.angle, bx, by, c.offsetFix)
	shadowBody := SpriteCorners(fr, size, c.facing, c.scale, c.angle, bx, by, c.shadowFix)
	unit := StageScale(m.stage, FighterSpace)
	above := c.ground - by // the height over the ground: the draw offset is not part of it
	base := Cast{Owner: c.slot, SpriteOwner: c.anim.SpriteOwner, Group: fr.Group, Image: fr.Image, Posed: posed, Helper: c.helper, Effect: c.explod, priority: c.priority}

	if img := m.stage.Reflection; img.Intensity > 0 && c.reflection {
		intensity := img.Intensity
		if reflectMod.HasIntensity {
			intensity = reflectMod.Intensity
		}
		fade := fadeFactor(img.FighterImage, unit, above)
		if fade < 1 && intensity > 0 {
			spot := m.imageSpot(img.FighterImage, c, reflectMod, bx, by, unit)
			spot.slantScale = math.Abs(spot.yscale)
			r := base
			r.Kind = CastReflection
			r.Corners, r.Anchor = spot.laid(body, bx, by), [2]float64{spot.ax, spot.ay}
			r.Weight = float64(intensity) / 255 * (1 - fade)
			r.Colour = [3]float64{float64(img.Color.R) / 255, float64(img.Color.G) / 255, float64(img.Color.B) / 255}
			if reflectMod.HasColor {
				r.Colour = [3]float64{float64(reflectMod.Color[0]&0xff) / 255, float64(reflectMod.Color[1]&0xff) / 255, float64(reflectMod.Color[2]&0xff) / 255}
			}
			r.Additive = c.trans == "add" || c.trans == "add1" || (OwnBlend(c.trans) && AdditiveBlend(string(fr.Blend)))
			r.Tint, r.Remaps = c.tint, c.remaps
			dst = append(dst, r)
		}
	}

	if img := m.stage.Shadow; c.shadow {
		// 255 less the destination alpha of the Trans controller, or of the
		// frame's blend when there is none (anim.go:1726-1730, char.go:13667).
		alpha := fr.shadowAlpha()
		if !OwnBlend(c.trans) {
			alpha = c.transAlpha
		}
		fade := fadeFactor(img, unit, above)
		alpha = int(float32(alpha) * float32(1-fade))
		if alpha > 0 {
			weight, colour, subtracts := m.shadowTint(img, c, shadowMod, alpha)
			if weight > 0 || subtracts {
				spot := m.imageSpot(img, c, shadowMod, bx, by, unit)
				s := base
				s.Kind = CastShadow
				s.Corners, s.Anchor = spot.laid(shadowBody, bx, by), [2]float64{spot.ax, spot.ay}
				s.Weight, s.Colour, s.Subtracts = weight, colour, subtracts
				dst = append(dst, s)
			}
		}
	}
	return dst
}

// shadowTint is the weight and colour of c's shadow at alpha: the stage's
// colour and intensity, or the colour an explod or a projectile wrote, or the
// ones a ModifyShadow gave, which take the place of the stage's
// (anim.go:1717-1731, char.go:13670-13680).
func (m *Match) shadowTint(img stage.FighterImage, c caster, mod evaluator.ShadowModifiers, alpha int) (weight float64, colour [3]float64, subtracts bool) {
	intensity := img.Intensity
	if mod.HasIntensity {
		intensity = mod.Intensity
	}
	rgb := [3]int{img.Color.R, img.Color.G, img.Color.B}
	stageColour := true
	if c.own {
		rgb, stageColour = packedShadow(c.shadowColour)
		if stageColour {
			rgb = [3]int{img.Color.R, img.Color.G, img.Color.B}
		}
	}
	if mod.HasColor {
		rgb, stageColour = [3]int{mod.Color[0] & 0xff, mod.Color[1] & 0xff, mod.Color[2] & 0xff}, false
	}
	return passesOf(intensity, rgb, alpha, stageColour)
}

// imageSpot is where the image of c goes (anim.go:1752-1781, 2068-2101 and
// char.go:13647-13700): its anchor is the body's place with the stage's and
// the character's offsets, and the height over the ground moved by ydelta
// and scaled by the stage's y scale or the ModifyShadow's.
func (m *Match) imageSpot(img stage.FighterImage, c caster, mod evaluator.ShadowModifiers, bx, by, unit float64) imageSpot {
	xscale, yscale := img.XScale, img.YScale
	if mod.XScale != 0 {
		xscale = mod.XScale
	}
	if mod.YScale != 0 {
		yscale = mod.YScale
	}
	scl := 1.0
	if c.ctx != nil {
		scl = c.ctx.Scl()
	}
	height := by
	if img.YDelta != 1 {
		height = c.ground + (by-c.ground)*img.YDelta
	}
	return imageSpot{
		ax:     bx + img.OffsetX + match.ToCommon(mod.Offset[0], scl),
		ay:     -height*yscale + c.shadowDrop + match.ToCommon(mod.Offset[1], scl) + img.OffsetY,
		xscale: xscale, yscale: yscale,
		shear: img.XShear, slantScale: 1, above: c.ground - by,
	}
}

// spriteOf is the size and axis of the sprite frame fr shows in owner's
// sheet, looked up in an index made once per character.
func (m *Match) spriteOf(owner *Fighter, fr air.Frame) (sprite, bool) {
	if m.sprites == nil {
		m.sprites = map[*Fighter]*air.SpriteResolver{}
	}
	r := m.sprites[owner]
	if r == nil {
		r = air.NewSpriteResolver(owner.Char.Sprites)
		m.sprites[owner] = r
	}
	sp, err := r.Resolve(fr)
	if err != nil {
		return sprite{}, false
	}
	return sprite{Width: sp.Width, Height: sp.Height, AxisX: sp.AxisX, AxisY: sp.AxisY}, true
}

// sprite is the part of a sprite the placement reads.
type sprite struct{ Width, Height, AxisX, AxisY int }

// orderCasts puts dst in drawing order: the reflections, then the shadows;
// in each list the sprpriorities descending with the bodies' order kept
// (a stable sort), then the whole list backwards, as Ikemen GO draws it.
func orderCasts(dst []Cast) []Cast {
	slices.SortStableFunc(dst, func(a, b Cast) int {
		if a.Kind != b.Kind {
			return int(b.Kind) - int(a.Kind)
		}
		return b.priority - a.priority
	})
	start := 0
	for i := 1; i <= len(dst); i++ {
		if i == len(dst) || dst[i].Kind != dst[start].Kind {
			slices.Reverse(dst[start:i])
			start = i
		}
	}
	return dst
}

// Mugen11Stage reports a stage Ikemen GO takes for a MUGEN 1.1 one: it
// writes mugenversion 1.1 and no ikemenversion, or its sprite sheet is
// version 2.01, and it has no 3D model (stage.go:1232-1233, 1478-1502). Such
// a stage's shadow is black whatever colour it writes (stage.go:1578-1581).
func Mugen11Stage(fsys fs.FS, defPath string, st *stage.Stage) bool {
	mugen, ikemen := stageVersions(fsys, defPath, st)
	return mugen == [2]int{1, 1} && ikemen[0] == 0 && ikemen[1] == 0
}

// stageVersions are the versions Ikemen GO takes the stage for: those it writes, but at least MUGEN 1.1 for a sprite
// sheet of version 2.01 and Ikemen GO 1.0 for a 3D model (v1.0.0, stage.go:1308-1334).
func stageVersions(fsys fs.FS, defPath string, st *stage.Stage) (mugen [2]int, ikemen [3]int) {
	mugen, ikemen = st.Versions()
	if path := StageSpritePath(fsys, defPath, st); path != "" {
		if sheet, err := fs.ReadFile(fsys, path); err == nil && len(sheet) >= 16 && sheet[12] == 0 && sheet[13] == 1 && sheet[14] == 0 && sheet[15] == 2 {
			mugen = [2]int{1, 1}
		}
	}
	if st.BGdef.ModelFile != "" && ikemen[0] == 0 && ikemen[1] == 0 {
		ikemen[0] = 1
	}
	return mugen, ikemen
}
