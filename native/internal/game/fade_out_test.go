package game

import (
	"testing"

	"github.com/openkakutou/character/air"
	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/engine/v2/round"
	sharedlifebar "github.com/openkakutou/lifebar"
)

func TestLifebarTimings_CarryTheLengthOfTheFadeOut(t *testing.T) {
	anim := air.Animation{Number: 7, Frames: []air.Frame{{Time: 12}, {Time: 8}, {Time: -1}}}
	cases := map[string]struct {
		fade sharedlifebar.Fade
		want int
	}{
		"its time":                             {sharedlifebar.Fade{Time: 45}, 45},
		"none written 0":                       {sharedlifebar.Fade{Time: 0}, 0},
		"a negative time is none":              {sharedlifebar.Fade{Time: -5}, 0},
		"its animation's length, held frame 1": {sharedlifebar.Fade{Time: 45, HasAnim: true, Anim: 7}, 21},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			lb := &sharedlifebar.Lifebar{Animations: map[int]air.Animation{7: anim}}
			lb.Round.FadeOut = c.fade
			if got := lifebarTimings(lb).FadeOut; got != c.want {
				t.Errorf("fade out %d ticks, want %d", got, c.want)
			}
		})
	}
}

// A game without a lifebar keeps Ikemen GO's fade out length (newFade, 30): the
// round's end is the same, only nothing draws it.
func TestSetup_WithoutALifebarTheFadeOutIsIkemenGOsThirtyTicks(t *testing.T) {
	if got := (Setup{}).roundTimings().FadeOut; got != 30 {
		t.Errorf("fade out %d ticks, want 30", got)
	}
}

// fadeFlow is a versus match of rounds rounds whose round 1 was just decided by
// a KO.
func fadeFlow(t *testing.T, rounds int) *Flow {
	t.Helper()
	f := versusReplayFlowOf(t, false, rounds)
	tickUntil(t, f, 2000, inFight(f))
	knockOut(f, 1)
	tickUntil(t, f, 2000, func() bool { return f.Match.DecidedResult().Outcome != round.OutcomeNone })
	return f
}

// system.go:3385-3438: the fade out starts fadeout.time ticks before the round
// ends, counts on, and the next round starts on the frame after its last one
// (runNextRound at the top of the loop, 4169): no frame shows the round held.
func TestFlow_TheRoundFadesOutThenTheNextOneStartsAtOnce(t *testing.T) {
	f := fadeFlow(t, 3)
	m := f.Match
	if got := m.FadeOutFrames(); got != -1 {
		t.Fatalf("fade out frame %d right after the KO, want -1", got)
	}
	tickUntil(t, f, 2000, func() bool { return m.FadeOutFrames() == 0 })
	for want := 1; want <= 29; want++ {
		f.Tick([2]input.TickInput{})
		if got := m.FadeOutFrames(); got != want {
			t.Fatalf("fade out frame %d, want %d", got, want)
		}
	}
	if !m.RoundEnded() || m.State.Round != 1 {
		t.Fatalf("round ended %v, round %d after the fade; want round 1 over", m.RoundEnded(), m.State.Round)
	}
	f.Tick([2]input.TickInput{})
	if m.State.Round != 2 || m.Ticks() != 1 || m.FadeOutFrames() != -1 {
		t.Errorf("round %d tick %d fade out %d on the next tick; want round 2's first tick and no fade", m.State.Round, m.Ticks(), m.FadeOutFrames())
	}
}

func TestFlow_ADecidedMatchLeavesForItsResultsRightAfterTheFadeOut(t *testing.T) {
	f := fadeFlow(t, 1)
	m := f.Match
	tickUntil(t, f, 2000, func() bool { return m.Over })
	if f.Screen != ScreenMatch {
		t.Fatalf("screen %v on the tick that ends the match, want the match", f.Screen)
	}
	f.Tick([2]input.TickInput{})
	if f.Screen != ScreenResult {
		t.Errorf("screen %v on the tick after, want the results", f.Screen)
	}
}

// system.go:3411-3425: a button pressed in the win poses brings the clock to the
// fade out.
func TestFlow_AButtonInTheWinPosesSkipsToTheFadeOut(t *testing.T) {
	f := fadeFlow(t, 3)
	m := f.Match
	tickUntil(t, f, 2000, func() bool { return m.RoundState() == 4 })
	press := [2]input.TickInput{{Buttons: map[string]bool{"a": true}}}
	ticks := 0
	for ; ticks < 60 && m.FadeOutFrames() < 0; ticks++ {
		f.Tick(press)
	}
	if m.FadeOutFrames() != 0 {
		t.Fatalf("fade out frame %d after 60 ticks of a button held in the poses, want it started", m.FadeOutFrames())
	}
	tickUntil(t, f, 40, func() bool { return m.State.Round == 2 })
}

// system.go:3393 and 3485-3494: a round's win counts over.hittime (10) ticks after
// the decision, and its icon comes with the win poses.
func TestMatch_TheRoundsWinCountsAtTheHitTimeAndItsIconComesWithThePoses(t *testing.T) {
	f := fadeFlow(t, 3)
	m := f.Match
	intro := func() int { n, _ := m.Intro(); return n }
	counted, shown := 0, 0
	for n := 0; n < 2000 && !m.RoundEnded(); n++ {
		f.Tick([2]input.TickInput{})
		if counted == 0 && len(m.Wins[0]) == 1 {
			counted = intro()
		}
		if shown == 0 && len(m.WinsShown(0)) == 1 {
			shown = intro()
		}
	}
	if counted != -10 {
		t.Errorf("the win counts at intro %d, want -10", counted)
	}
	if shown != -90 {
		t.Errorf("the icon shows at intro %d, want -90 (over.waittime 45, over.wintime 45)", shown)
	}
	f.Tick([2]input.TickInput{})
	if len(m.WinsShown(0)) != 1 {
		t.Errorf("%d wins shown in the next round, want 1", len(m.WinsShown(0)))
	}
}

// A round played again from the pause menu gives back the win it had counted.
func TestMatch_ResetPositionsTakesBackTheWinOfTheRoundNotOver(t *testing.T) {
	f := fadeFlow(t, 3)
	m := f.Match
	tickUntil(t, f, 200, func() bool { return len(m.Wins[0]) == 1 })
	if err := m.ResetPositions(); err != nil {
		t.Fatal(err)
	}
	if len(m.Wins[0]) != 0 || len(m.WinsShown(0)) != 0 {
		t.Errorf("wins %v after the round starts over, want none", m.Wins[0])
	}
}
