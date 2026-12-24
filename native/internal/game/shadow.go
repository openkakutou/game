package game

import (
	"io/fs"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/openkakutou/character/air"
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
	// Owner is the slot whose sprites draw it (the fighter itself, whatever
	// animation it shows); its
	// sheet is Match.SheetOf(Owner).
	Owner        int
	Group, Image int
	// Helper says a helper casts it, not a fighter.
	Helper bool
	// Corners are where the texture's top left, top right, bottom right and
	// bottom left corners land: x in the common space from the stage's origin,
	// y down from the fighters' ground line.
	Corners [4][2]float64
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
	// Mul and Add are the fighter's PalFX, which a reflection takes (a
	// shadow is the sprite's shape alone).
	Mul, Add [3]float32
	// priority orders the casts: lowest drawn first.
	priority int
}

// AngleDrawn is the size and angle a fighter or helper facing facing is drawn
// with: its size (DrawScale), with its AngleDraw's scale and angle on top
// while it runs one (negated facing left, char.go:13533-13540).
func AngleDrawn(c *evaluator.Context, facing match.Facing) (scale [2]float64, angle float64) {
	size := DrawScale(c)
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

// FrameOffset is a frame's AIR offset times fix (AnimOffsetFix), in single
// precision as Ikemen GO multiplies it; fix 1 leaves it as it is.
func FrameOffset(offset int, fix float64) float32 {
	if fix == 1 {
		return float32(offset)
	}
	return float32(offset) * float32(fix)
}

// SpriteCorners are the corners of a sprite w by h with its axis at axisX,
// axisY and the frame's offset, drawn as a fighter draws it: its anchor at
// (ax, ay), facing facing, scaled by scale, turned angle degrees
// counter-clockwise about the anchor. They are the texture's top left, top
// right, bottom right and bottom left corners (a mirrored sprite has them
// swapped), y down.
func SpriteCorners(fr air.Frame, w, h, axisX, axisY int, facing match.Facing, scale [2]float64, angle, ax, ay float64, offsetFix [2]float64) [4][2]float64 {
	mirror := MirrorOf(facing, fr.Flip)
	ox := float64(SpriteOffsetX(FrameOffset(fr.X, offsetFix[0]), w, axisX, facing, mirror))
	oy := float64(SpriteOffsetY(FrameOffset(fr.Y, offsetFix[1]), h, axisY, mirror))
	x0, y0 := ax+ox*scale[0], ay+oy*scale[1]
	x1, y1 := x0+float64(w)*scale[0], y0+float64(h)*scale[1]
	c := [4][2]float64{{x0, y0}, {x1, y0}, {x1, y1}, {x0, y1}}
	if mirror.H {
		c[0], c[1], c[2], c[3] = c[1], c[0], c[3], c[2]
	}
	if mirror.V {
		c[0], c[1], c[2], c[3] = c[3], c[2], c[1], c[0]
	}
	if angle == 0 {
		return c
	}
	sin, cos := math.Sincos(-angle * math.Pi / 180)
	for i, p := range c {
		dx, dy := p[0]-ax, p[1]-ay
		c[i] = [2]float64{ax + dx*cos - dy*sin, ay + dx*sin + dy*cos}
	}
	return c
}

// imageSpot is where a sprite drawn at the body anchor goes as a shadow or a
// reflection: the anchor it is laid at and the factors the stage gives.
type imageSpot struct {
	ax, ay         float64
	xscale, yscale float64
}

// laid moves the corners of the body's sprite, anchored at (bx, by), to the
// spot: the picture is scaled about its anchor by xscale along x and turned
// upside down and scaled by yscale along y (Ikemen GO draws it with a
// negative y scale, anim.go:1840-1850, 2103-2106).
func (s imageSpot) laid(body [4][2]float64, bx, by float64) [4][2]float64 {
	for i, p := range body {
		body[i] = [2]float64{s.ax + (p[0]-bx)*s.xscale, s.ay - (p[1]-by)*s.yscale}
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
// subtracted. alpha is the sprite's opacity (0 to 255) after the fade.
func shadowPasses(img stage.FighterImage, black bool, alpha int) (weight float64, colour [3]float64, subtracts bool) {
	intensity := img.Intensity
	if alpha < 255 {
		intensity = intensity * alpha >> 8
	}
	rgb := [3]int{img.Color.R, img.Color.G, img.Color.B}
	if black {
		rgb = [3]int{}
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

// caster is what the lists of shadows and reflections read of a body: a
// fighter or a helper.
type caster struct {
	slot       int // the slot whose character it is
	ctx        *evaluator.Context
	anim       Anim
	pos        match.Position // in the common space, y up
	off        [2]float64     // its drawing offset, y down
	facing     match.Facing
	helper     bool
	palMul     [3]float32
	palAdd     [3]float32
	shadowDrop float64 // size.shadowoffset in the common space
}

// Casts appends to dst the shadows and reflections of the fighters and
// helpers on the field, in the order they are drawn: the reflections, then
// the shadows, each list from the lowest sprpriority up, and where two have
// the same one the later body first (Ikemen GO sorts them descending and
// draws the list backwards, anim.go:1693-1712). A stage whose shadows and
// reflections are off, a body asserting noshadow or invisible, and a match
// where anyone asserts globalnoshadow give none.
// shortcut: no cast for a 3D body, an explod (its shadow and reflection
// parameters), a projectile (projshadow), a ModifyShadow or ModifyReflection
// setting, a hit shake: the engine does not give them; the stage's angle,
// xangle, yangle, xshear, projection, focallength, window and shader are not
// applied; upgrade as the engine gives them.
func (m *Match) Casts(dst []Cast) []Cast {
	dst = dst[:0]
	if m.stage == nil || m.globalNoShadow() {
		return dst
	}
	for slot := range match.MaxPlayers {
		if !m.OnField(slot) {
			continue
		}
		for _, c := range m.casters(slot) {
			dst = m.castOf(dst, c)
		}
	}
	return orderCasts(dst)
}

// casters are the bodies of slot that are drawn with a sprite: its fighter
// and its helpers.
func (m *Match) casters(slot int) []caster {
	m.casterBuf = m.casterBuf[:0]
	ctx := m.FighterContext(slot)
	if m.BodyOf(slot).Kind == BodySprite {
		pos, off, _ := m.FighterSpot(slot)
		c := caster{slot: slot, ctx: ctx, anim: m.DrawnAnim(slot), pos: pos, off: off, facing: m.FighterState(slot).Facing}
		c.palMul, c.palAdd = [3]float32{1, 1, 1}, [3]float32{}
		if t := m.FighterTint(slot); t.On {
			c.palMul, c.palAdd = t.Mul, t.Add
		}
		c.shadowDrop = match.ToCommon(m.program(slot).Constants.Lookup("size.shadowoffset").Float(), ctx.Scl())
		m.casterBuf = append(m.casterBuf, c)
	}
	helpers := m.Helpers(slot)
	for i := range helpers {
		hc := &helpers[i].Context
		animOwner := slot
		if hc.AnimFromOpponent {
			animOwner = m.opponentSlot(slot)
		}
		c := caster{slot: slot, ctx: hc, anim: Anim{No: hc.Anim, Time: ShownTime(hc.AnimElapsed), Owner: animOwner}, pos: CommonPosition(hc.Position, hc.Scl()), facing: hc.Facing, helper: true}
		c.palMul = [3]float32{1, 1, 1}
		c.shadowDrop = match.ToCommon(m.program(slot).Constants.Lookup("size.shadowoffset").Float(), hc.Scl())
		m.casterBuf = append(m.casterBuf, c)
	}
	return m.casterBuf
}

// globalNoShadow reports a fighter or helper asserting globalnoshadow, which
// turns every shadow and reflection off (GSF_globalnoshadow, system.go:3735).
func (m *Match) globalNoShadow() bool {
	for slot := range match.MaxPlayers {
		if !m.Present(slot) {
			continue
		}
		rt := m.runtime(slot)
		if rt.Context.Asserted.Has("globalnoshadow") {
			return true
		}
		for i := range rt.Helpers {
			if rt.Helpers[i].Context.Asserted.Has("globalnoshadow") {
				return true
			}
		}
	}
	return false
}

// castOf appends c's reflection and shadow when the stage asks for them
// (char.go:13629-13755).
func (m *Match) castOf(dst []Cast, c caster) []Cast {
	if c.ctx.Asserted.Has("invisible") || c.ctx.Asserted.Has("noshadow") {
		return dst
	}
	// The frame is the animation owner's, the sprite the fighter's own (a thrown
	// fighter, a ChangeAnim2).
	sprites := m.Fighter(c.slot)
	fr, ok := m.AnimFrame(c.anim)
	if sprites == nil || !ok || fr.IsBlank() {
		return dst
	}
	sp, found := m.spriteOf(sprites, fr)
	if !found {
		return dst
	}
	scale, angle := AngleDrawn(c.ctx, c.facing)
	bx, by := c.pos.X+c.off[0], -c.pos.Y+c.off[1]
	body := SpriteCorners(fr, sp.Width, sp.Height, sp.AxisX, sp.AxisY, c.facing, scale, angle, bx, by, AnimOffsetFix(c.ctx))
	unit := StageScale(m.stage, FighterSpace)
	above := c.pos.Y // the height over the ground: the draw offset is not part of it
	base := Cast{Owner: c.slot, Group: fr.Group, Image: fr.Image, Helper: c.helper, priority: c.ctx.SprPriority}
	trans := c.ctx.Trans

	if img := m.stage.Reflection; img.Intensity > 0 {
		fade := fadeFactor(img.FighterImage, unit, above)
		if fade < 1 {
			spot := m.imageSpot(img.FighterImage, c, bx, by, unit)
			r := base
			r.Kind = CastReflection
			r.Corners = spot.laid(body, bx, by)
			r.Weight = float64(img.Intensity) / 255 * (1 - fade)
			r.Colour = [3]float64{float64(img.Color.R) / 255, float64(img.Color.G) / 255, float64(img.Color.B) / 255}
			r.Additive = trans == "add" || trans == "add1" || (trans == "" && AdditiveBlend(string(fr.Blend)))
			r.Mul, r.Add = c.palMul, c.palAdd
			for i := range 3 {
				r.Mul[i] *= float32(r.Colour[i])
			}
			dst = append(dst, r)
		}
	}

	if img := m.stage.Shadow; img.Intensity > 0 || img.Color != (stage.RGB{}) {
		// 255 less the destination alpha of the Trans controller, or of the
		// frame's blend when there is none (anim.go:1726-1730, char.go:13667).
		alpha := c.ctx.ShadowAlpha()
		fade := fadeFactor(img, unit, above)
		alpha = int(float32(alpha) * float32(1-fade))
		if alpha > 0 {
			weight, colour, subtracts := shadowPasses(img, m.BlackShadow, alpha)
			if weight > 0 || subtracts {
				spot := m.imageSpot(img, c, bx, by, unit)
				s := base
				s.Kind = CastShadow
				s.Corners = spot.laid(body, bx, by)
				s.Weight, s.Colour, s.Subtracts = weight, colour, subtracts
				dst = append(dst, s)
			}
		}
	}
	return dst
}

// imageSpot is where the image of c goes (anim.go:1752-1781, 2068-2101 and
// char.go:13647-13700): its anchor is the body's place with the stage's and
// the character's offsets, and the height over the ground moved by ydelta
// and scaled by the stage's y scale.
func (m *Match) imageSpot(img stage.FighterImage, c caster, bx, by, unit float64) imageSpot {
	xscale, yscale := img.XScale, img.YScale
	ground := c.off[1]
	height := by
	if img.YDelta != 1 {
		height = ground + (by-ground)*img.YDelta
	}
	return imageSpot{
		ax:     bx + img.OffsetX,
		ay:     -height*yscale + c.shadowDrop + img.OffsetY,
		xscale: xscale, yscale: yscale,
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
	if st.BGdef.ModelFile != "" {
		return false
	}
	mugen, ikemen := stageVersions(fsys, defPath)
	if path := StageSpritePath(fsys, defPath, st); path != "" {
		if sheet, err := fs.ReadFile(fsys, path); err == nil && len(sheet) >= 16 && sheet[12] == 0 && sheet[13] == 1 && sheet[14] == 0 && sheet[15] == 2 {
			mugen = [2]int{1, 1}
		}
	}
	return mugen == [2]int{1, 1} && ikemen == [2]int{}
}

// stageVersions are the stage's [Info] mugenversion (1.0 and 1.1 as they are,
// anything else 0.5) and the major and minor of its ikemenversion.
// shortcut: the .def is read here for two keys; the stage library does not
// give them.
func stageVersions(fsys fs.FS, defPath string) (mugen, ikemen [2]int) {
	raw, err := fs.ReadFile(fsys, defPath)
	if err != nil {
		return [2]int{0, 5}, [2]int{}
	}
	mugenText, ikemenText := "", ""
	inInfo := false
	for _, line := range strings.Split(string(raw), "\n") {
		line = strings.TrimSpace(strings.TrimSuffix(line, "\r"))
		if i := strings.IndexByte(line, ';'); i >= 0 {
			line = strings.TrimSpace(line[:i])
		}
		if strings.HasPrefix(line, "[") {
			inInfo = strings.EqualFold(strings.TrimSpace(strings.Trim(line, "[]")), "info")
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if !inInfo || !ok {
			continue
		}
		switch strings.ToLower(strings.TrimSpace(key)) {
		case "mugenversion":
			mugenText = strings.TrimSpace(value)
		case "ikemenversion":
			ikemenText = strings.TrimSpace(value)
		}
	}
	mugen = [2]int{0, 5}
	parts := strings.Split(mugenText, ".")
	if len(parts) >= 2 && strings.TrimSpace(parts[0]) == "1" && (strings.TrimSpace(parts[1]) == "0" || strings.TrimSpace(parts[1]) == "1") {
		mugen = [2]int{1, atoiPart(parts[1])}
	}
	for i, p := range strings.Split(ikemenText, ".") {
		if i >= 2 {
			break
		}
		n, err := strconv.Atoi(strings.TrimSpace(p))
		if err != nil {
			break
		}
		ikemen[i] = n
	}
	return mugen, ikemen
}

func atoiPart(s string) int {
	n, _ := strconv.Atoi(strings.TrimSpace(s))
	return n
}
