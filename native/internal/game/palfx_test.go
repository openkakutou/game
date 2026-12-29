package game

import (
	"testing"

	"github.com/openkakutou/engine/v2/evaluator"
)

func TestStagePalFX_TintsForItsTime(t *testing.T) {
	p := stagePalFX(evaluator.ControllerEvent{Type: "BGPalFX", Params: []evaluator.EventParam{
		{Name: "time", Values: []float64{2}}, {Name: "add", Values: []float64{255, 0, 51}}, {Name: "mul", Values: []float64{128, 256, 256}},
	}})
	if got := TintOf(p); got.Mul != [3]float32{0.5, 1, 1} || got.Add != [3]float32{1, 0, 0.2} {
		t.Errorf("tint = %+v", got)
	}
	p.Age = 2
	if TintOf(p).On {
		t.Error("still active after its time")
	}
}

func TestStagePalFX_ForEverAndDefaults(t *testing.T) {
	p := stagePalFX(evaluator.ControllerEvent{Type: "AllPalFX", Params: []evaluator.EventParam{{Name: "time", Values: []float64{-1}}}})
	p.Age = 100
	if got := TintOf(p); !got.On || got.Mul != [3]float32{1, 1, 1} || got.Gray != 0 {
		t.Errorf("tint = %+v, want one that is on and changes nothing", got)
	}
}

// A list the controller writes short is left out, not read past its end.
func TestStagePalFX_AShortListIsLeftOut(t *testing.T) {
	p := stagePalFX(evaluator.ControllerEvent{Type: "AllPalFX", Params: []evaluator.EventParam{{Name: "time", Values: []float64{5}}, {Name: "add", Values: []float64{9}}, {Name: "sinadd"}}})
	if p.Add != [3]int{} || p.Time != 5 {
		t.Errorf("effect = %+v, want no addition", p)
	}
}

// The values below are worked out by hand from Ikemen GO's PalFX (image.go
// refresh, 296-340; toShader, 192-210; the shader's order, sprite_lib.frag.glsl
// 139-150), not by the code under test.
func TestTintOf_ReadsColourHueAndInversionAsTheShaderDoes(t *testing.T) {
	p := evaluator.NewPalFX(0)
	p.Time = -1
	p.Color = 10.0 / 256 // PalFX color = 10
	p.Hue = 0.25
	p.InvertAll = true
	p.Add = [3]int{255, 0, 51}
	p.Mul = [3]int{128, 256, 512}
	got := TintOf(p)
	want := Tint{On: true, Mul: [3]float32{0.5, 1, 2}, Add: [3]float32{1, 0, 0.2}, Gray: 1 - 10.0/256, Hue: 0.25, Invert: true}
	if got != want {
		t.Errorf("tint = %+v, want %+v", got, want)
	}
}

func TestTintOf_AnEffectPastItsTimeIsNoTint(t *testing.T) {
	p := evaluator.NewPalFX(0)
	p.Time, p.Age = 3, 3
	if got := TintOf(p); got.On {
		t.Errorf("tint = %+v, want none after its time", got)
	}
	p.Age = 2
	if got := TintOf(p); !got.On {
		t.Errorf("tint = %+v, want one on its last tick", got)
	}
}

// A sine swings by its period: a quarter of 4 ticks is the top (+100), three
// quarters the bottom (-100), the add being cut to a whole number as Ikemen GO
// does (int32(sin * sinadd), image.go:194-203). A period of 2 starts a quarter
// on (image.go:197-199).
func TestTintOf_SinesSwingAddColourAndHueByTheAgeOfTheEffect(t *testing.T) {
	p := evaluator.NewPalFX(0)
	p.Time = -1
	p.SinAdd = [3]int{100, 0, 0}
	p.CycleTime[0] = 4
	p.SinColor, p.CycleTime[2] = 256, 4
	p.SinHue, p.CycleTime[3] = 512, 4
	for _, c := range []struct {
		age  int
		add  float32
		gray float32
		hue  float32
	}{{1, 100.0 / 255, -1, 1}, {3, -100.0 / 255, 1, -1}} {
		p.Age = c.age
		got := TintOf(p)
		if got.Add[0] != c.add || got.Gray != c.gray || got.Hue != c.hue {
			t.Errorf("age %d: tint = %+v, want add %v gray %v hue %v", c.age, got, c.add, c.gray, c.hue)
		}
	}
	p = evaluator.NewPalFX(0)
	p.Time = -1
	p.SinAdd, p.CycleTime[0] = [3]int{100, 0, 0}, 2
	if got := TintOf(p); got.Add[0] != 70.0/255 { // sin(pi/4) = 0.7071
		t.Errorf("period 2: add = %v, want 70/255", got.Add[0])
	}
}

// A HitDef's palfx.* is put by the engine in the victim's Context.PalFX
// (Ikemen GO char.go:12230-12233); the game then draws the victim and its
// reflection with it.
func TestFighterTint_TheEffectAHitDefGaveTheVictimTintsItsBodyAndItsReflection(t *testing.T) {
	m := drawnMatch(t)
	m.runtimes[1].Context.PalFX = evaluator.PalFX{Time: 50, Color: 0, Mul: [3]int{256, 256, 256}, Add: [3]int{100, 0, -180}}
	tint := m.FighterTint(1)
	if !tint.On || tint.Gray != 1 || tint.Add != [3]float32{100.0 / 255, 0, -180.0 / 255} {
		t.Errorf("tint = %+v, want the hit's effect: grey and the add 100,0,-180", tint)
	}
	if other := m.FighterTint(0); other.On {
		t.Errorf("the other fighter is tinted: %+v", other)
	}
	casters := m.casters(1)
	if len(casters) == 0 {
		t.Fatal("no body to cast a reflection")
	}
	for _, c := range casters {
		if c.tint != tint {
			t.Errorf("the caster of the reflection has the tint %+v, want %+v", c.tint, tint)
		}
	}
}
