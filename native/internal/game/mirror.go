package game

import (
	"github.com/openkakutou/character/air"
	"github.com/openkakutou/engine/v2/match"
)

// Mirror is which axes a sprite is drawn mirrored on.
type Mirror struct{ H, V bool }

// MirrorOf is how a sprite of a frame with flip is drawn by a fighter facing
// facing, as Ikemen GO does: facing left mirrors horizontally, and the
// frame's own H token mirrors it back; V mirrors vertically.
func MirrorOf(facing match.Facing, flip air.Flip) Mirror {
	h, v := flipAxes(flip)
	return Mirror{H: (facing == match.FacingLeft) != h, V: v}
}

// FlipToken is the canonical spelling of a frame flip: "", "H", "V" or "HV".
func FlipToken(flip air.Flip) string {
	h, v := flipAxes(flip)
	switch {
	case h && v:
		return "HV"
	case h:
		return "H"
	case v:
		return "V"
	}
	return ""
}

// flipAxes reads the .air flip characters, the one place they are read: in
// either case and order; other characters mean no flip. It allocates nothing.
func flipAxes(flip air.Flip) (h, v bool) {
	for i := 0; i < len(flip); i++ {
		switch flip[i] {
		case 'H', 'h':
			h = true
		case 'V', 'v':
			v = true
		}
	}
	return h, v
}
