package game

import (
	"testing"

	"github.com/openkakutou/character/air"
	"github.com/openkakutou/engine/v2/match"
)

func TestMirrorOf(t *testing.T) {
	for _, c := range []struct {
		facing match.Facing
		flip   air.Flip
		want   Mirror
	}{
		{match.FacingRight, "", Mirror{}},
		{match.FacingLeft, "", Mirror{H: true}},
		{match.FacingRight, "H", Mirror{H: true}},
		{match.FacingLeft, "H", Mirror{}},
		{match.FacingRight, "V", Mirror{V: true}},
		{match.FacingLeft, "V", Mirror{H: true, V: true}},
		{match.FacingRight, "HV", Mirror{H: true, V: true}},
		{match.FacingRight, "VH", Mirror{H: true, V: true}},
		{match.FacingRight, "vh", Mirror{H: true, V: true}},
		{match.FacingLeft, "VH", Mirror{V: true}},
		{match.FacingRight, "X", Mirror{}},
		{match.FacingLeft, "X", Mirror{H: true}},
	} {
		if got := MirrorOf(c.facing, c.flip); got != c.want {
			t.Errorf("MirrorOf(%v, %q) = %+v, want %+v", c.facing, c.flip, got, c.want)
		}
	}
}

func TestFlipToken(t *testing.T) {
	for in, want := range map[air.Flip]string{"": "", "H": "H", "V": "V", "HV": "HV", "VH": "HV", "vh": "HV", "h": "H", "X": ""} {
		if got := FlipToken(in); got != want {
			t.Errorf("FlipToken(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestMirrorOf_DoesNotAllocate(t *testing.T) {
	if n := testing.AllocsPerRun(100, func() { MirrorOf(match.FacingLeft, "vh") }); n != 0 {
		t.Errorf("allocs = %v, want 0", n)
	}
	if n := testing.AllocsPerRun(100, func() { FlipToken("vh") }); n != 0 {
		t.Errorf("FlipToken allocs = %v, want 0", n)
	}
}
