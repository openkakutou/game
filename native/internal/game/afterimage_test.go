package game

import (
	"slices"
	"testing"

	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/engine/v2/match"
)

func aiEvent(typ string, params map[string][]float64) evaluator.ControllerEvent {
	e := evaluator.ControllerEvent{Type: typ}
	for k, v := range params {
		e.Params = append(e.Params, evaluator.EventParam{Name: k, Values: v})
	}
	return e
}

// trailOf is a trail of the parameters given after records ticks, the fighter
// at x = 0, 1, 2...
func trailOf(records int, params map[string][]float64) *AfterImage {
	a := &AfterImage{}
	a.Start(aiEvent("AfterImage", params), true)
	for x := range records {
		a.Record(Ghost{Position: match.Position{X: float64(x)}}, false)
	}
	return a
}

// positions is where each ghost to draw was recorded.
func positions(a *AfterImage) []float64 {
	var out []float64
	for _, g := range a.Ghosts(nil) {
		out = append(out, g.Position.X)
	}
	return out
}

// With framegap 2 every second record shows, newest first, darker each step
// (recAndCue, v1.0.0, char.go:1547-1586; setup, 1470-1483). The images of a
// tick are chosen before the tick is recorded: with the fighter at 9, the
// newest is where it was 2 ticks ago, a MUGEN character's as well.
func TestAfterImage_ShowsEveryFrameGapthRecordBeforeThePresentOne(t *testing.T) {
	a := trailOf(10, map[string][]float64{"time": {-1}, "length": {8}, "framegap": {2}})
	if got := positions(a); !slices.Equal(got, []float64{7, 5, 3, 1}) {
		t.Fatalf("ghosts recorded at %v, want 7, 5, 3, 1", got)
	}
	ghosts := a.Ghosts(nil)
	if ghosts[0].Mul != [3]float32{120.0 / 256, 120.0 / 256, 220.0 / 256} || ghosts[0].Add[0] != 30.0/255 {
		t.Errorf("first ghost tint %v %v, want palcontrast and palbright", ghosts[0].Mul, ghosts[0].Add)
	}
	// 120 * .65 = 78 and 220 * .75 = 165; the next step multiplies what was cut
	// to a whole number: 78 * .65 = 50.7, 50.
	if ghosts[1].Mul != [3]float32{78.0 / 256, 78.0 / 256, 165.0 / 256} || ghosts[2].Mul[0] != 50.0/256 {
		t.Errorf("next ghosts %v %v, want 78, 78, 165 then 50", ghosts[1].Mul, ghosts[2].Mul)
	}
	if ghosts[1].Add != [3]float32{40.0 / 255, 40.0 / 255, 55.0 / 255} {
		t.Errorf("second ghost adds %v, want palbright and paladd", ghosts[1].Add)
	}
}

// As many images show as the length holds, as soon as they are recorded
// (min(reccount, length) / framegap, v1.0.0, char.go:1548).
func TestAfterImage_ShowsAnImageMoreEachFrameGap(t *testing.T) {
	for _, c := range []struct{ records, want int }{{1, 0}, {2, 0}, {3, 1}, {4, 1}, {5, 2}, {9, 4}, {30, 4}} {
		a := trailOf(c.records, map[string][]float64{"time": {-1}, "length": {8}, "framegap": {2}})
		if got := len(a.Ghosts(nil)); got != c.want {
			t.Errorf("%d ticks: %d ghosts, want %d", c.records, got, c.want)
		}
	}
}

// A tick that records nothing (timegap 2) shows the same images as counted from
// the last one recorded.
func TestAfterImage_ATimeGapRecordsEverySecondTick(t *testing.T) {
	params := map[string][]float64{"time": {-1}, "length": {8}, "framegap": {1}, "timegap": {2}}
	if got := positions(trailOf(5, params)); !slices.Equal(got, []float64{2, 0}) {
		t.Errorf("a tick that records: %v, want 2, 0", got)
	}
	if got := positions(trailOf(6, params)); !slices.Equal(got, []float64{4, 2, 0}) {
		t.Errorf("a tick that does not: %v, want 4, 2, 0", got)
	}
}

// A fighter a pause holds is not recorded (rec is false with acttmp -2, v1.0.0,
// char.go:12935), and its trail stays.
func TestAfterImage_APauseHoldsTheTrail(t *testing.T) {
	a := trailOf(5, map[string][]float64{"time": {-1}, "length": {8}, "framegap": {1}})
	for range 3 {
		a.Record(Ghost{Position: match.Position{X: 99}}, true)
	}
	if got := positions(a); !slices.Equal(got, []float64{4, 3, 2, 1, 0}) {
		t.Errorf("after a pause: %v, want 4, 3, 2, 1, 0", got)
	}
}

// Each type has its default alphas, which alpha replaces (v1.0.0, paramTrans, compiler.go:6391-6505); a type not known,
// a blank one or an alpha with no type leaves the frames' own blends, and the alpha of sub is read for a character of
// Ikemen GO only.
func TestAfterImage_TransSaysHowTheGhostsMix(t *testing.T) {
	for _, c := range []struct {
		trans string
		alpha []float64
		mugen bool
		want  string
		pair  [2]int
	}{
		{"add", nil, false, "add", [2]int{255, 255}},
		{"Add1", nil, false, "add1", [2]int{255, 128}},
		{"addalpha", nil, false, "addalpha", [2]int{255, 0}},
		{"add1", []float64{300, 64}, false, "add1", [2]int{255, 64}},
		{"add", []float64{100}, false, "add", [2]int{100, 255}},
		{"sub", nil, false, "sub", [2]int{255, 255}},
		{"sub", []float64{100, 50}, false, "sub", [2]int{100, 50}},
		{"sub", []float64{100, 50}, true, "sub", [2]int{255, 255}},
		{"subadd", []float64{-5, 50}, false, "subadd", [2]int{0, 50}},
		{"none", nil, false, "none", [2]int{255, 0}},
		{"default", nil, false, "default", [2]int{255, 0}},
		{"nonsense", []float64{10, 10}, false, "", [2]int{255, 0}},
		{"", []float64{10, 10}, false, "", [2]int{255, 0}},
	} {
		e := evaluator.ControllerEvent{Type: "AfterImage", Params: []evaluator.EventParam{{Name: "trans", Raw: c.trans}, {Name: "alpha", Values: c.alpha}}}
		var a AfterImage
		a.Start(e, !c.mugen)
		if a.Trans != c.want || a.Alpha != c.pair {
			t.Errorf("trans %q alpha %v mugen %v = %q %v, want %q %v", c.trans, c.alpha, c.mugen, a.Trans, a.Alpha, c.want, c.pair)
		}
	}
}

// AfterImageTime 0 (or 1) ends the trail; a timed trail ends on its own.
func TestAfterImage_EndsWithItsTime(t *testing.T) {
	var a AfterImage
	a.Start(aiEvent("AfterImage", map[string][]float64{"time": {-1}}), true)
	a.Record(Ghost{}, false)
	a.SetTime(aiEvent("AfterImageTime", map[string][]float64{"time": {1}}))
	if a.Active() {
		t.Error("AfterImageTime 1 left the trail running")
	}
	a.Start(aiEvent("AfterImage", map[string][]float64{"time": {3}, "length": {2}}), true)
	for range 10 {
		a.Record(Ghost{}, false)
	}
	if a.Active() {
		t.Error("a time 3 trail still running after 10 ticks")
	}
}

// A timegap under 1 counts as 1 (v1.0.0, bytecode.go:7328-7329).
func TestAfterImage_ATimeGapOfZeroIsOne(t *testing.T) {
	a := trailOf(5, map[string][]float64{"time": {-1}, "length": {4}, "framegap": {1}, "timegap": {0}})
	if got := positions(a); !slices.Equal(got, []float64{3, 2, 1, 0}) {
		t.Errorf("ghosts recorded at %v, want 3, 2, 1, 0", got)
	}
}

// A trail that has ended is dropped as the fighter is drawn, and AfterImageTime then does nothing (v1.0.0,
// char.go:13000-13007, bytecode.go:7428-7430).
func TestAfterImage_ATimeGivenAfterItsEndDoesNotBringItBack(t *testing.T) {
	a := trailOf(12, map[string][]float64{"time": {3}, "length": {2}, "framegap": {1}})
	if a.Active() {
		t.Fatal("the trail has not ended")
	}
	a.SetTime(aiEvent("AfterImageTime", map[string][]float64{"time": {5}}))
	a.Record(Ghost{}, false)
	if a.Active() || len(a.Ghosts(nil)) != 0 {
		t.Error("AfterImageTime brought the trail back")
	}
}

// A trail goes on recording through the hit pause of its fighter, its last tick aside: the fighter is neither acting
// nor in the pause any more as it is drawn (v1.0.0, char.go:12641-12642, 12935, 13004).
func TestMatch_TheLastTickOfAHitPauseIsNotInTheTrail(t *testing.T) {
	a, b := kfmPair(t)
	m, err := NewMatch(a, b, wideStage(), Setup{Rounds: 1})
	if err != nil {
		t.Fatal(err)
	}
	untilFight(t, m)
	m.State.Fighters[1].Position.X = m.State.Fighters[0].Position.X + 40
	m.runtimes[1].Context.Position.X = m.State.Fighters[1].Position.X
	trail := &m.AfterImages[0]
	trail.Start(aiEvent("AfterImage", map[string][]float64{"time": {-1}}), true)
	pauses, skipped := 0, 0
	for i := range 40 {
		in := [2]input.TickInput{}
		if i == 0 {
			in[0] = input.TickInput{Buttons: map[string]bool{"a": true}}
		}
		before, was := trail.count, m.FighterContext(0).HitPauseTime
		if err := m.Step(in); err != nil {
			t.Fatal(err)
		}
		left := m.FighterContext(0).HitPauseTime
		if was > 0 {
			pauses++
		}
		recorded := trail.count == before+1
		if wanted := was == 0 || left > 0; recorded != wanted {
			t.Errorf("tick %d, hit pause %d then %d: recorded %v, want %v", i, was, left, recorded, wanted)
		}
		if !recorded {
			skipped++
		}
	}
	if pauses < 2 || skipped != 1 {
		t.Errorf("%d ticks of hit pause, %d not recorded, want several and one", pauses, skipped)
	}
}

// The alpha of a trail's `trans = sub` is read for the character that owns the states running the controller, not for the
// fighter (v1.0.0, compiler.go:6495-6500): a MUGEN fighter in the states of an Ikemen GO character reads it, an Ikemen GO
// fighter in a MUGEN character's states does not.
func TestStartEvents_ASubTrailReadsItsAlphaForTheOwnerOfTheStates(t *testing.T) {
	for _, c := range []struct {
		name                       string
		fighterIkemen, ownerIkemen bool
		want                       [2]int
	}{
		{"a MUGEN fighter in the states of an Ikemen GO character", false, true, [2]int{100, 50}},
		{"an Ikemen GO fighter in the states of a MUGEN character", true, false, [2]int{255, 255}},
	} {
		a, b := kfmPair(t)
		m, err := NewMatch(a, b, wideStage(), Setup{Rounds: 1})
		if err != nil {
			t.Fatal(err)
		}
		ctx := &m.runtimes[0].Context
		ctx.IkemenChar, ctx.InOpponentStates, ctx.StateOwnerCharacter.IkemenChar = c.fighterIkemen, true, c.ownerIkemen
		e := evaluator.ControllerEvent{Type: "AfterImage", Params: []evaluator.EventParam{
			{Name: "trans", Raw: "sub"}, {Name: "alpha", Values: []float64{100, 50}}}}
		m.startEvents(0, []evaluator.ControllerEvent{e})
		if m.AfterImages[0].Trans != "sub" || m.AfterImages[0].Alpha != c.want {
			t.Errorf("%s: %q %v, want sub %v", c.name, m.AfterImages[0].Trans, m.AfterImages[0].Alpha, c.want)
		}
	}
}
