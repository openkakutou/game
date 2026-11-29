package game

import (
	"github.com/openkakutou/character/air"
	"github.com/openkakutou/engine/v2/evaluator"
)

// CurrentFrame is the frame of animation animNo showing animTime ticks after
// it started, picked as the match logic picks it (evaluator.ElementAt, Ikemen
// GO's rules). It reports false when no animation with frames has that number.
func CurrentFrame(anims []air.Animation, animNo, animTime int) (air.Frame, bool) {
	for _, a := range anims {
		if a.Number != animNo || len(a.Frames) == 0 {
			continue
		}
		elem, _ := evaluator.ElementAt(a, animTime)
		return a.Frames[elem], true
	}
	return air.Frame{}, false
}

// AnimFrame is the frame a fighter's animation shows: a thrown fighter may
// show its thrower's animation, so it is looked up among the animations of
// a.Owner's character. It reports false when that character has none such.
func (m *Match) AnimFrame(a Anim) (air.Frame, bool) {
	return CurrentFrame(m.fighterAnims[a.Owner], a.No, a.Time)
}
