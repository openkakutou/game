package game

import (
	"math"

	"github.com/openkakutou/engine/v2"
	"github.com/openkakutou/engine/v2/evaluator"
)

// stagePalFX is the effect a BGPalFX or an AllPalFX event asks for, running from now (allPalFX.Run,
// bgPalFX.Run, v1.0.0, bytecode.go:6052-6105).
// shortcut: a BGPalFX for some elements of the stage (id, index) is given to all of it.
func stagePalFX(e evaluator.ControllerEvent) evaluator.PalFX {
	effect := evaluator.NewPalFX(0)
	for _, key := range [...]string{"time", "color", "hue", "invertall", "invertblend"} {
		if v := e.Param(key).Values; len(v) > 0 {
			evaluator.ApplyPalFXOp(&effect, evaluator.PalFXOp{Key: key, Scalar: v[0]})
		}
	}
	for key, least := range map[string]int{"add": 3, "mul": 3, "sinadd": 3, "sinmul": 3, "sincolor": 1, "sinhue": 1} {
		values := e.Param(key).Values
		if len(values) < least {
			continue
		}
		list := make([]int, len(values))
		for i, v := range values {
			list[i] = int(v)
		}
		evaluator.ApplyPalFXOp(&effect, evaluator.PalFXOp{Key: key, List: list})
	}
	return effect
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

// Stacked is t with over on top of it: the additions and the turns of the hue summed, the
// multiplications and the shares of colour multiplied, an inversion undoing the other
// (synthesize, v1.0.0, image.go:351-372); the one that is on when only one is.
// shortcut: a subtractive sprite stacks as the others, where Ikemen GO takes the addition away from it.
func (t Tint) Stacked(over Tint) Tint {
	if !t.On {
		return over
	}
	if !over.On {
		return t
	}
	for i := range 3 {
		t.Add[i] += over.Add[i]
		t.Mul[i] *= over.Mul[i]
	}
	t.Hue += over.Hue
	t.Gray = 1 - (1-t.Gray)*(1-over.Gray)
	t.Invert = t.Invert != over.Invert
	return t
}

// Fill is a flat colour, red, green, blue and alpha, under t.
// shortcut: its hue is not turned.
func (t Tint) Fill(colour [4]float32) [4]float32 {
	if !t.On {
		return colour
	}
	if t.Invert {
		for i := range 3 {
			colour[i] = 1 - colour[i]
		}
	}
	grey := (colour[0] + colour[1] + colour[2]) / 3
	for i := range 3 {
		c := colour[i] + (grey-colour[i])*t.Gray
		colour[i] = min(max((c+t.Add[i])*t.Mul[i], 0), 1)
	}
	return colour
}

// tintOf is the tint a sprite with the effect p is drawn with: the AllPalFX over its own
// (getSynFx, v1.0.0, image.go:95-121).
func (m *Match) tintOf(p evaluator.PalFX) Tint {
	return TintOf(p).Stacked(TintOf(m.AllPalFX))
}

// StageTint is the tint the stage is drawn with: the AllPalFX over the BGPalFX
// (withStacked, v1.0.0, stage.go:744).
func (m *Match) StageTint() Tint { return m.tintOf(m.BGPalFX) }

// FillTint is the tint of what fills the screen, under the stage or instead of it: the
// AllPalFX alone (FillRect, v1.0.0, render.go:957).
func (m *Match) FillTint() Tint { return TintOf(m.AllPalFX) }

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
	return m.FillTint()
}
