package game

import (
	"math"

	"github.com/openkakutou/engine/v2"
	"github.com/openkakutou/engine/v2/evaluator"
)

// PalFX is the stage's palette effect (BGPalFX and AllPalFX events, Ikemen GO
// PalFX): for Time ticks (-1 for ever) its colours are multiplied by Mul/256
// and Add is added, SinAdd adding a sine of period SinPeriod ticks on top. The
// fighters, helpers, explods and projectiles are tinted by Tint, from the
// engine's own effect (evaluator.PalFX).
// shortcut: the stage's color (desaturation), hue and invertall are not drawn.
type PalFX struct {
	Time      int
	Add, Mul  [3]float64
	SinAdd    [3]float64
	SinPeriod int
	elapsed   int
}

// Start begins the effect a PalFX event asks for: time, add (0,0,0), mul
// (256,256,256), sinadd (r, g, b, period).
func (p *PalFX) Start(e evaluator.ControllerEvent) {
	*p = PalFX{Time: 0, Mul: [3]float64{256, 256, 256}}
	if v := e.Param("time").Values; len(v) > 0 {
		p.Time = int(v[0])
	}
	copy(p.Add[:], e.Param("add").Values)
	if v := e.Param("mul").Values; len(v) > 0 {
		copy(p.Mul[:], v)
	}
	if v := e.Param("sinadd").Values; len(v) > 0 {
		copy(p.SinAdd[:], v)
		if len(v) > 3 {
			p.SinPeriod = int(v[3])
		}
	}
}

// Step counts the effect down one tick.
func (p *PalFX) Step() {
	if p.Time > 0 {
		p.Time--
		p.elapsed++
	}
}

// Active reports the effect showing.
func (p *PalFX) Active() bool { return p.Time != 0 }

// Tint is the effect now, as multipliers (0..1+) and additions (0..1) of
// red, green and blue; the identity when it is not active.
func (p *PalFX) Tint() (mul, add [3]float32) {
	mul = [3]float32{1, 1, 1}
	if !p.Active() {
		return mul, add
	}
	sin := 0.0
	if p.SinPeriod > 0 {
		sin = math.Sin(2 * math.Pi * float64(p.elapsed) / float64(p.SinPeriod))
	}
	for i := range 3 {
		mul[i] = float32(p.Mul[i] / 256)
		add[i] = float32((p.Add[i] + p.SinAdd[i]*sin) / 255)
	}
	return mul, add
}

// Tint is how a sprite's colours are changed: Ikemen GO's ShaderPalFX
// (image.go:192-210) as its sprite shader applies it, in this order: the hue
// turned by Hue (a share of the colour wheel), the colours inverted when
// Invert, desaturated by Gray (1 grey, 0 untouched, below 0 more vivid), Add
// added, then multiplied by Mul (sprite_lib.frag.glsl:139-150). The zero value
// is no tint.
type Tint struct {
	On       bool
	Mul, Add [3]float32
	Gray     float32
	Hue      float32
	Invert   bool
}

// TintOf is the tint of a PalFX the engine keeps: none when it is not showing,
// else its numbers at its Age, the sines cut as Ikemen GO cuts them (add and
// mul to a whole number, image.go:194-259).
// shortcut: invertblend is not read (it only matters under an additive or
// subtractive blend), nor the interpolation (the engine does not model it).
func TintOf(p evaluator.PalFX) Tint {
	if !p.Active() {
		return Tint{}
	}
	add, mul := p.Add, p.Mul
	if sin, ok := palFXSine(p, 0); ok {
		for i := range 3 {
			add[i] += int(sin * float64(p.SinAdd[i]))
		}
	}
	if sin, ok := palFXSine(p, 1); ok {
		for i := range 3 {
			mul[i] += int(sin * float64(p.SinMul[i]))
		}
	}
	colour, hue := float32(p.Color), float32(p.Hue)
	if sin, ok := palFXSine(p, 2); ok {
		colour += float32(sin * (float64(p.SinColor) / 256))
	}
	if sin, ok := palFXSine(p, 3); ok {
		hue += float32(sin * (float64(p.SinHue) / 512))
	}
	t := Tint{On: true, Gray: 1 - colour, Hue: hue, Invert: p.InvertAll}
	for i := range 3 {
		t.Add[i] = float32(add[i]) / 255
		t.Mul[i] = float32(mul[i]) / 256
	}
	return t
}

// palFXSine is the sine of the effect's cycle number cycle (add, mul, colour,
// hue) at its Age, and whether the cycle runs: a cycle time over 1. A cycle of
// 2 starts a quarter on (image.go:210-285).
func palFXSine(p evaluator.PalFX, cycle int) (float64, bool) {
	period := p.CycleTime[cycle]
	if period <= 1 {
		return 0, false
	}
	angle := 2 * math.Pi * float64(p.Age%period)
	if period == 2 {
		angle += math.Pi / 2
	}
	return math.Sin(angle / float64(period)), true
}

// Remap is a palette a sprite is drawn with instead of its own: the palette
// (Group, Item) of its sheet, RemapPal's destination. The zero value remaps
// nothing.
type Remap struct {
	On          bool
	Group, Item int
}

// tintOf is the tint a sprite with the effect p is drawn with: its own while
// it shows, else the stage's AllPalFX when one runs (getFinalPalFx,
// image.go:167-190).
// shortcut: the two do not stack as Ikemen GO stacks them (image.go:268-330).
func (m *Match) tintOf(p evaluator.PalFX) Tint {
	if t := TintOf(p); t.On {
		return t
	}
	if !m.AllPalFX || !m.StagePalFX.Active() {
		return Tint{}
	}
	mul, add := m.StagePalFX.Tint()
	return Tint{On: true, Mul: mul, Add: add}
}

// FighterTint is the tint the fighter in slot is drawn with.
func (m *Match) FighterTint(slot int) Tint {
	return m.tintOf(m.FighterContext(slot).PalFX)
}

// ProjectileTint is the tint a projectile of slot is drawn with: its
// thrower's (char.go:3323).
// shortcut: the engine does not tell which helper threw it, nor an ownpal, so
// it takes the player's.
func (m *Match) ProjectileTint(slot int) Tint {
	return m.FighterTint(slot)
}

// HelperTint is the tint the helper index of slot is drawn with: its own with
// ownpal, else the one of the fighter that holds its colours.
func (m *Match) HelperTint(slot, index int) Tint {
	h := &m.Helpers(slot)[index]
	if h.OwnPal {
		return m.tintOf(h.Context.PalFX)
	}
	return m.heldTint(slot, h.PalFXOwner)
}

// FighterRemaps are the palette remaps the fighter in slot is drawn with.
func (m *Match) FighterRemaps(slot int) evaluator.PalRemaps {
	return m.FighterContext(slot).PalRemaps
}

// HelperRemaps are the remaps the helper index of slot is drawn with: its own
// with ownpal, else those of the fighter that holds its colours.
func (m *Match) HelperRemaps(slot, index int) evaluator.PalRemaps {
	h := &m.Helpers(slot)[index]
	if h.OwnPal {
		return h.Context.PalRemaps
	}
	return m.heldRemaps(slot, h.PalFXOwner)
}

// ExplodTint is the tint the explod e of slot is drawn with: its own with
// ownpal, else the one of the fighter that holds its colours (Explod.cueDraw,
// char.go:2377-2384).
func (m *Match) ExplodTint(slot int, e engine.Explod) Tint {
	if e.OwnPal {
		return m.tintOf(e.PalFX)
	}
	return m.heldTint(slot, e.PalFXOwner)
}

// ExplodRemaps are the remaps the explod e of slot is drawn with: its own with
// ownpal, else those of the fighter that holds its colours; a common fightfx
// explod has none (char.go:7441-7442).
func (m *Match) ExplodRemaps(slot int, e engine.Explod) evaluator.PalRemaps {
	if e.Common {
		return nil
	}
	if e.OwnPal {
		return e.PalRemaps
	}
	return m.heldRemaps(slot, e.PalFXOwner)
}

// heldRemaps are the remaps of the fighter holder of slot's player: 0 for the
// player, else the serial of one of its helpers. A holder that is gone leaves
// none.
func (m *Match) heldRemaps(slot, holder int) evaluator.PalRemaps {
	if holder == 0 {
		return m.FighterRemaps(slot)
	}
	helpers := m.Helpers(slot)
	for i := range helpers {
		if helpers[i].Serial == holder {
			return helpers[i].Context.PalRemaps
		}
	}
	return nil
}

// heldTint is the tint of the fighter holder of slot's player: 0 for the
// player, else the serial of one of its helpers. A holder that is gone leaves
// none.
func (m *Match) heldTint(slot, holder int) Tint {
	if holder == 0 {
		return m.FighterTint(slot)
	}
	helpers := m.Helpers(slot)
	for i := range helpers {
		if helpers[i].Serial == holder {
			return m.tintOf(helpers[i].Context.PalFX)
		}
	}
	return Tint{}
}
