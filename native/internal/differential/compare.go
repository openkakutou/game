package differential

import (
	"fmt"
	"math"

	enginediff "github.com/openkakutou/engine/v2/differential"
)

// floatTolerance is how far apart two floats may be and still be equal:
// Ikemen GO stores float32 (the engine's comparison uses the same).
const floatTolerance = 1e-3

// Compare walks both traces in tick order, as the engine's comparison does,
// with the game's fields after the engine's: a frame is identical when the
// round state, both fighters, the camera, the timer, the combos, the
// rounds won and, when both have them, the points are all equal. The divergence's Engine value is the game's.
func Compare(ikemen, game []Frame) enginediff.Result {
	res := enginediff.Result{Frames: max(len(ikemen), len(game))}
	for i := 0; i < res.Frames; i++ {
		div := compareFrame(ikemen, game, i)
		if div != nil {
			if res.First == nil {
				res.First = div
			}
			continue
		}
		res.MatchingFrames++
		if res.First == nil {
			res.IdenticalFrames++
		}
	}
	return res
}

func compareFrame(ikemen, game []Frame, i int) *enginediff.Divergence {
	if i >= len(ikemen) {
		return &enginediff.Divergence{Tick: game[i].Tick, Field: "frame", Ikemen: "missing", Engine: "present"}
	}
	if i >= len(game) {
		return &enginediff.Divergence{Tick: ikemen[i].Tick, Field: "frame", Ikemen: "present", Engine: "missing"}
	}
	ik, g := ikemen[i], game[i]
	engineRes := enginediff.Compare([]enginediff.Frame{ik.Frame}, []enginediff.Frame{g.Frame})
	if engineRes.First != nil {
		return engineRes.First
	}
	for _, f := range gameFields(ik, g) {
		if !equal(f.ikemen, f.game) {
			return &enginediff.Divergence{Tick: ik.Tick, Side: f.side, Field: f.name, Ikemen: f.ikemen, Engine: f.game}
		}
	}
	return nil
}

// field is one value the game adds to a frame, in both traces.
type field struct {
	side, name   string
	ikemen, game any
}

// gameFields lists the game's fields in comparison order.
func gameFields(ik, g Frame) []field {
	fields := []field{
		{"", "cam.x", ik.Camera.X, g.Camera.X},
		{"", "cam.y", ik.Camera.Y, g.Camera.Y},
		{"", "cam.z", ik.Camera.Zoom, g.Camera.Zoom},
		{"", "tr", ik.Timer, g.Timer},
	}
	for side, name := range [2]string{"P1", "P2"} {
		fields = append(fields,
			field{name, "cb", ik.Combo[side], g.Combo[side]},
			field{name, "rw", ik.Wins[side], g.Wins[side]},
		)
		if ik.Score != nil && g.Score != nil {
			fields = append(fields, field{name, "sc", ik.Score[side], g.Score[side]})
		}
	}
	return fields
}

func equal(x, y any) bool {
	fx, isFloat := x.(float64)
	if !isFloat {
		return x == y
	}
	return math.Abs(fx-y.(float64)) <= floatTolerance
}

// Report is the report line of a comparison, naming the game's value.
func Report(r enginediff.Result) string {
	if r.First == nil {
		return fmt.Sprintf("%d frames identical", r.Frames)
	}
	d := r.First
	where := d.Side
	if where == "" {
		where = "round"
	}
	return fmt.Sprintf("%d of %d frames identical before the first divergence, %d of %d matching overall; first divergence at tick %d, %s %s: ikemen %v, game %v",
		r.IdenticalFrames, r.Frames, r.MatchingFrames, r.Frames, d.Tick, where, d.Field, d.Ikemen, d.Engine)
}
