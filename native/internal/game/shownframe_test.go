package game

import (
	"math"
	"testing"

	"github.com/openkakutou/character/air"
	"github.com/openkakutou/engine/v2/match"
)

func pointerTo(v float64) *float64 { return &v }

// Two frames of 10 ticks: what the Interpolate lines name moves from the first to the second.
func movingAnimation() air.Animation {
	return air.Animation{Number: 1, Frames: []air.Frame{
		{Group: 1, X: 10, Y: -20, Time: 10, Blend: "AS200D50", XScale: pointerTo(1), YScale: pointerTo(2), Angle: pointerTo(0)},
		{Group: 1, X: 30, Y: -40, Time: 10, Blend: "AS100D150", XScale: pointerTo(3), YScale: pointerTo(4), Angle: pointerTo(90)},
	}}
}

func TestShownFrameOf_AFrameWithoutInterpolateKeepsItsOwnValues(t *testing.T) {
	fr, ok := ShownFrameOf([]air.Animation{movingAnimation()}, 1, 5)
	if !ok {
		t.Fatal("no frame")
	}
	if fr.Offset != [2]float64{10, -20} || fr.Scale != [2]float64{1, 2} || fr.Angle != 0 || fr.Trans != "addalpha" || fr.Alpha != [2]int{200, 50} {
		t.Errorf("frame = %+v", fr)
	}
}

func TestShownFrameOf_InterpolateMovesEveryPropertyTowardTheNextFrame(t *testing.T) {
	anim := movingAnimation()
	anim.InterpolateOffset, anim.InterpolateScale = []int{1}, []int{1}
	anim.InterpolateAngle, anim.InterpolateBlend = []int{1}, []int{1}
	fr, _ := ShownFrameOf([]air.Animation{anim}, 1, 5)
	if fr.Offset != [2]float64{20, -30} || fr.Scale != [2]float64{2, 3} || fr.Angle != 45 || fr.Alpha != [2]int{150, 100} {
		t.Errorf("half way = %+v", fr)
	}
	if fr.shadowAlpha() != 155 {
		t.Errorf("shadow's opacity = %d, want 155", fr.shadowAlpha())
	}
}

func TestShownFrameOf_AFadingFrameCutsItsAlphasAsIkemenGoDoes(t *testing.T) {
	fading := func(from, to string, time int) air.Animation {
		return air.Animation{Number: 1, InterpolateBlend: []int{1}, Frames: []air.Frame{
			{Time: time, Blend: air.BlendMode(from)}, {Time: time, Blend: air.BlendMode(to)}}}
	}
	// 127.5 of the backdrop: the sprite keeps 127 of it, and the shadow what is left, 127.5, cut too.
	fr, _ := ShownFrameOf([]air.Animation{fading("AS255D0", "AS255D255", 2)}, 1, 1)
	if fr.Alpha != [2]int{255, 127} || fr.shadowAlpha() != 127 {
		t.Errorf("half way: alphas %v, shadow %d, want 255 and 127, shadow 127", fr.Alpha, fr.shadowAlpha())
	}
	// 13 * 7/13 is 7.0000005 in single precision, and 255 less it is 248.
	fr, _ = ShownFrameOf([]air.Animation{fading("AS255D0", "AS255D13", 13)}, 1, 7)
	if fr.shadowAlpha() != 248 {
		t.Errorf("shadow %d, want 248", fr.shadowAlpha())
	}
	// 25 - 25 * 3/5 is 9.999999 in single precision.
	fr, _ = ShownFrameOf([]air.Animation{fading("AS25D230", "AS0D255", 5)}, 1, 3)
	if fr.Alpha[0] != 9 {
		t.Errorf("source alpha %d, want 9", fr.Alpha[0])
	}
}

func TestShownFrameOf_AnAnimationThatIsMissingOrEmptyShowsNothing(t *testing.T) {
	for _, anims := range [][]air.Animation{nil, {{Number: 1}}} {
		if _, ok := ShownFrameOf(anims, 1, 0); ok {
			t.Errorf("a frame of %v", anims)
		}
	}
}

// v1.0.0, anim.go:930-951: the frame's own scale sizes the sprite about its axis and leaves its offset alone, the scale of
// what shows it sizes both; the frame's angle turns the other way facing left, about the axis.
func TestPlace_TheFramesScaleLeavesItsOffsetAlone(t *testing.T) {
	size := SpriteSize{W: 40, H: 80, MirrorW: 40, AxisX: 20, AxisY: 80}
	fr := stillFrame(air.Frame{X: 10, Y: -5, XScale: pointerTo(2), YScale: pointerTo(0.5), Angle: pointerTo(30)})
	p := fr.Place(size, match.FacingRight, [2]float64{3, 3}, 10, [2]float64{1, 1})
	if p.PivotX != 30 || p.PivotY != -15 || p.Angle != 40 {
		t.Errorf("facing right: axis %v, %v turned %v, want 30, -15 turned 40", p.PivotX, p.PivotY, p.Angle)
	}
	if p.W != 240 || p.H != 120 || !closeTo(p.X, 30-120) || !closeTo(p.Y, -15-120) {
		t.Errorf("facing right: %+v", p)
	}
	p = fr.Place(size, match.FacingLeft, [2]float64{3, 3}, 10, [2]float64{1, 1})
	if p.PivotX != -30 || p.Angle != -20 || !closeTo(p.X, -30-120) {
		t.Errorf("facing left: %+v", p)
	}
}

func TestPlace_AFrameOfNoSizeCoversNothing(t *testing.T) {
	fr := stillFrame(air.Frame{X: 10, XScale: pointerTo(0)})
	p := fr.Place(SpriteSize{W: 40, H: 80, MirrorW: 40}, match.FacingRight, [2]float64{1, 1}, 0, [2]float64{1, 1})
	if p.X != 10 || p.W != 0 || p.H != 0 {
		t.Errorf("placed %+v, want nothing at 10", p)
	}
}

func closeTo(got, want float32) bool { return math.Abs(float64(got-want)) < 1e-3 }
