package gfx

import "testing"

func TestWholePixels_CutsButForWhatRoundingLeftBesideAWholeNumber(t *testing.T) {
	third := float32(286) / 3
	for n, want := range map[float32]int32{0: 0, 95: 95, 95.4: 95, 95.98: 95, 95.9999: 96, 96.0001: 96, -8.9999: -9, -9: -9, -8.5: -8, third * 3: 286} {
		if got := wholePixels(n); got != want {
			t.Errorf("wholePixels(%v) = %d, want %d", n, got, want)
		}
	}
}
