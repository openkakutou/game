package game

import (
	"slices"
	"testing"

	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/engine/v2/match"
	"github.com/openkakutou/engine/v2/round"
	sharedlifebar "github.com/openkakutou/lifebar"
	"github.com/openkakutou/lifebar/view"
)

// callsDef is a lifebar with every call, each its own sound (group 1) and a
// display time, whose win call and win type calls start with their wait.
const callsDef = `[Info]
ikemenversion = 1.0
[Files]
font1 = none.fnt
[Round]
start.waittime = 5
ctrl.time = 20
over.waittime = 30
over.wintime = 15
over.time = 100
slow.time = 20
round.time = 3
round.default.text = Round %i
round.default.font = 1
round.default.displaytime = 5
round.default.snd = 1,0
round.single.text = Get ready
round.single.font = 1
round.single.displaytime = 5
round.single.snd = 1,1
round.final.text = Final round
round.final.font = 1
round.final.displaytime = 10
round.final.snd = 1,2
callfight.time = 8
fight.text = Fight
fight.font = 1
fight.displaytime = 10
fight.snd = 1,3
ko.time = 0
ko.text = KO
ko.font = 1
ko.displaytime = 40
ko.snd = 1,4
to.text = Time over
to.font = 1
to.displaytime = 40
to.snd = 1,5
win.time = 0
win.text = %s wins
win.font = 1
win.displaytime = 60
win.snd = 1,6
draw.text = Draw
draw.font = 1
draw.displaytime = 60
draw.snd = 1,7
p1.perfect.text.text = Perfect
p1.perfect.text.font = 1
p1.perfect.displaytime = 60
p1.perfect.snd = 1,8
p1.t.text.text = By time
p1.t.text.font = 1
p1.t.displaytime = 60
p1.t.snd = 1,9
clutch.threshold = 25
`

func callsLifebar() *HUDLifebar {
	lb, _ := sharedlifebar.Parse(callsDef)
	return &HUDLifebar{Lifebar: &lb}
}

// callsFlow is a match of two reference kung fu men, with teams when one is
// given, under the lifebar above.
func callsFlow(t *testing.T, setup Setup, teams ...Team) *Flow {
	t.Helper()
	hud := callsLifebar()
	setup.useLifebar(hud)
	load := func() *Fighter {
		p, _ := kfmPairWithShippedCommon(t)
		return p
	}
	var m *Match
	var err error
	if len(teams) == 0 {
		m, err = NewMatch(load(), load(), wideStage(), setup)
	} else {
		var sides [2]TeamSide
		for side, team := range teams {
			sides[side].Team = team
			for range team.Size {
				sides[side].Fighters = append(sides[side].Fighters, load())
			}
		}
		m, err = NewTeamMatch(sides, wideStage(), setup)
	}
	if err != nil {
		t.Fatal(err)
	}
	m.ClutchThreshold = hud.Round.ClutchThreshold
	return &Flow{Match: m, Screen: ScreenMatch, Lifebar: hud}
}

// shownTick is one frame of a flow: the calls on it, the sounds of the lifebar
// that started and the tick of the match.
type shownTick struct {
	calls  [4]view.Shown
	sounds []sharedlifebar.SoundRef
	tick   int
}

// frameOf ticks f once and tells what it shows.
func frameOf(t *testing.T, f *Flow, in input.TickInput) shownTick {
	t.Helper()
	f.Tick([2]input.TickInput{in, {}})
	if f.Screen != ScreenMatch {
		t.Fatalf("screen %v: %s", f.Screen, f.Message)
	}
	out := shownTick{calls: f.announcer.Calls(), tick: f.Match.Ticks()}
	for _, cue := range f.Match.DrainCues(nil) {
		if cue.Lifebar {
			out.sounds = append(out.sounds, sharedlifebar.SoundRef{Group: cue.Group, Number: cue.Sample})
		}
	}
	return out
}

// firstShown is the first tick, from the one f is at, that shows call, and the
// sounds heard until then, that tick included.
func firstShown(t *testing.T, f *Flow, call view.Call) (tick int, sounds []sharedlifebar.SoundRef) {
	t.Helper()
	for range 1500 {
		got := frameOf(t, f, input.TickInput{})
		sounds = append(sounds, got.sounds...)
		for _, shown := range got.calls {
			if shown.Call == call {
				return got.tick, sounds
			}
		}
	}
	t.Fatalf("call %d never shows", call)
	return 0, nil
}

func sounds(samples ...int) []sharedlifebar.SoundRef {
	var out []sharedlifebar.SoundRef
	for _, n := range samples {
		out = append(out, sharedlifebar.SoundRef{Group: 1, Number: n})
	}
	return out
}

// toFight runs f to the first tick of the fight.
func toFight(t *testing.T, f *Flow) {
	t.Helper()
	tickUntil(t, f, 2000, inFight(f))
	f.Match.DrainCues(nil)
}

// decide runs f until its round is decided and gives the tick it is found on.
func decide(t *testing.T, f *Flow) int {
	t.Helper()
	tickUntil(t, f, 4000, func() bool { return f.Match.DecidedResult().Outcome != round.OutcomeNone })
	return f.Match.Ticks()
}

// Ikemen GO steps the calls before it counts the intro down (stepRoundState,
// system.go:3335-3341): the round call waits round.time from the tick that starts
// with sys.intro at ctrl.time, and the fight call follows it by callfight.time.
func TestRoundCalls_TheRoundCallStepsBeforeTheIntroCountsDown(t *testing.T) {
	f := callsFlow(t, Setup{Rounds: 3})
	tickUntil(t, f, 100, func() bool { n, _ := f.Match.Intro(); return n == 20 })
	atCtrlTime := f.Match.Ticks() + 1
	roundTick, heard := firstShown(t, f, view.CallRound)
	if roundTick != atCtrlTime+3 || !slices.Equal(heard, sounds(0)) {
		t.Errorf("round call at tick %d with %v, want tick %d (round.time 3) and %v", roundTick, heard, atCtrlTime+3, sounds(0))
	}
	fightTick, heard := firstShown(t, f, view.CallFight)
	if fightTick != roundTick+8 {
		t.Errorf("fight call %d ticks after the round call, want callfight.time 8", fightTick-roundTick)
	}
	if len(heard) != 0 {
		t.Errorf("sounds %v on the way to the fight call, whose own comes the tick after", heard)
	}
	if got := frameOf(t, f, input.TickInput{}).sounds; !slices.Equal(got, sounds(3)) {
		t.Errorf("fight call sounds %v, want %v", got, sounds(3))
	}
}

// A blow on tick D has sys.intro at -1 after tick D+1: the KO call shows at D+2,
// the first act that sees it, and the win call at the first one that sees less
// than -over.waittime (fightscreen.go:3624-3632, 3888), D + 1 + 30 + 1, with the
// names, the perfect and their sounds.
func TestRoundCalls_AKOsCallsFollowTheClockOfTheTickBefore(t *testing.T) {
	f := callsFlow(t, Setup{Rounds: 1})
	toFight(t, f)
	knockOut(f, 1)
	decided := decide(t, f)
	koTick, heard := firstShown(t, f, view.CallKO)
	if koTick != decided+2 || !slices.Equal(heard, sounds(4)) {
		t.Errorf("KO call at tick %d with %v, want tick %d and %v", koTick, heard, decided+2, sounds(4))
	}
	winTick, heard := firstShown(t, f, view.CallWin)
	if winTick != decided+32 || !slices.Equal(heard, sounds(6, 8)) {
		t.Errorf("win call at tick %d with %v, want tick %d and %v", winTick, heard, decided+32, sounds(6, 8))
	}
	if !slices.Equal(f.callState.WinnerNames, []string{"Kung Fu Man"}) || !slices.Equal(f.callState.LoserNames, []string{"Kung Fu Man"}) {
		t.Errorf("names %q and %q, want Kung Fu Man for both", f.callState.WinnerNames, f.callState.LoserNames)
	}
}

// Ikemen GO finds a time over in the step that takes the timer to 0
// (system.go:3377-3391): its calls come a tick sooner than those of a KO found on
// the same tick.
func TestRoundCalls_ATimeOversCallsCountFromTheTickTheTimerRunsOut(t *testing.T) {
	for _, c := range []struct {
		name string
		hurt int
		call view.Call
		want []sharedlifebar.SoundRef
	}{
		{"a draw", 0, view.CallDraw, sounds(7)},
		{"won by player 1", 100, view.CallWin, sounds(6, 8, 9)},
	} {
		t.Run(c.name, func(t *testing.T) {
			f := callsFlow(t, Setup{Rounds: 1, TimeLimitSeconds: 1})
			f.Match.State.Fighters[1].Health -= c.hurt
			f.Match.runtimes[1].Context.Health -= c.hurt
			toFight(t, f)
			decided := decide(t, f)
			toTick, heard := firstShown(t, f, view.CallTO)
			if toTick != decided+1 || !slices.Equal(heard, sounds(5)) {
				t.Errorf("time over call at tick %d with %v, want tick %d and %v", toTick, heard, decided+1, sounds(5))
			}
			tick, heard := firstShown(t, f, c.call)
			if tick != decided+31 || !slices.Equal(heard, c.want) {
				t.Errorf("call at tick %d with %v, want tick %d and %v", tick, heard, decided+31, c.want)
			}
		})
	}
}

// The game makes up for the engine's time over, a tick late (Match.roundIntro).
// When this fails the engine has caught up: roundIntro is then the clock's own.
func TestRoundIntro_TheEngineStillStartsATimeOverATickLate(t *testing.T) {
	f := callsFlow(t, Setup{Rounds: 1, TimeLimitSeconds: 1})
	toFight(t, f)
	decide(t, f)
	if engines, _ := f.Match.Intro(); engines != 0 || f.Match.roundIntro() != -1 {
		t.Errorf("after the tick the timer runs out: engine %d, game %d; want 0 and -1", engines, f.Match.roundIntro())
	}
}

// RoundState 4 waits for fighters at rest (system.go:3441-3466): a time over's
// win call waits with it, on the tick it is held at.
func TestRoundCalls_ATimeOverWaitsForTheFightersAtRest(t *testing.T) {
	f := callsFlow(t, Setup{Rounds: 1, TimeLimitSeconds: 1})
	toFight(t, f)
	decided := decide(t, f)
	const busy = 50
	for f.Match.Ticks() < decided+busy {
		f.Match.runtime(0).Context.MoveType = 'A'
		got := frameOf(t, f, input.TickInput{})
		f.Match.runtime(0).Context.MoveType = 'A'
		if got.calls[3].Call != view.CallNone {
			t.Fatalf("call %v at tick %d while a fighter attacks", got.calls[3], got.tick)
		}
	}
}

// The KO and win calls run on every displayed frame, those the KO slow motion
// holds included; the match does not (fightscreen.go:3589-3606).
func TestRoundCalls_TheKOCallRunsOnTheFramesTheSlowMotionHolds(t *testing.T) {
	f := callsFlow(t, Setup{Rounds: 1})
	toFight(t, f)
	knockOut(f, 1)
	decide(t, f)
	firstShown(t, f, view.CallKO)
	before := f.Match.Ticks()
	last := 0
	for n := 1; n <= 12; n++ {
		got := frameOf(t, f, input.TickInput{})
		if got.calls[2].Elapsed != last+1 {
			t.Fatalf("frame %d: KO call at %d, want %d", n, got.calls[2].Elapsed, last+1)
		}
		last++
	}
	if ticks := f.Match.Ticks() - before; ticks > 6 {
		t.Errorf("%d ticks in 12 frames: no slow motion to test with", ticks)
	}
}

// The single round of a match, the round after a draw that was both sides' last
// chance, and the fights of a survival run have their own calls
// (roundIsSingle and roundIsFinal, system.go:1986-2011; persistRoundCount, 2495).
func TestRoundCalls_SingleFinalAndSurvivalRoundsAreCalledAsSuch(t *testing.T) {
	f := callsFlow(t, Setup{Rounds: 1, TimeLimitSeconds: 1})
	if _, heard := firstShown(t, f, view.CallRound); !slices.Equal(heard, sounds(1)) {
		t.Errorf("a single round sounds %v, want %v", heard, sounds(1))
	}
	tickUntil(t, f, 2000, func() bool { return f.Match.State.Round == 2 })
	f.Match.DrainCues(nil)
	if _, heard := firstShown(t, f, view.CallRound); !slices.Equal(heard, sounds(2)) || f.callState.Draws != 1 {
		t.Errorf("round 2 after a draw sounds %v with %d draws, want %v and 1", heard, f.callState.Draws, sounds(2))
	}

	survival := callsFlow(t, Setup{Rounds: 1})
	survival.Mode = builtInMode(t, "survival")
	survival.ladderPos = 2
	if _, heard := firstShown(t, survival, view.CallRound); !slices.Equal(heard, sounds(0)) || survival.callState.Round != 3 {
		t.Errorf("survival's third fight sounds %v as round %d, want %v as round 3", heard, survival.callState.Round, sounds(0))
	}
}

// AssertSpecial's skiprounddisplay, skipfightdisplay, skipkodisplay and
// skipwindisplay end a call the tick they are on; roundfreeze holds them all
// (fightscreen.go:3567, 3661, 3757, 3843, 3884).
func TestRoundCalls_AssertSpecialSkipsAndFreezesThem(t *testing.T) {
	flags := []string{"skiprounddisplay", "skipfightdisplay", "skipkodisplay", "skipwindisplay"}
	for slot, flag := range flags {
		f := callsFlow(t, Setup{Rounds: 1})
		seen := [4]bool{}
		for f.Match.DecidedResult().Outcome == round.OutcomeNone || !f.Match.posing() {
			if f.Match.RoundState() == 2 {
				knockOut(f, 1)
			}
			assertFlag(t, f, flag)
			for i, shown := range frameOf(t, f, input.TickInput{}).calls {
				seen[i] = seen[i] || shown.Call != view.CallNone
			}
		}
		want := [4]bool{true, true, true, true}
		want[slot] = false
		if seen != want {
			t.Errorf("%s: calls seen %v, want %v", flag, seen, want)
		}
	}

	f := callsFlow(t, Setup{Rounds: 1})
	for range 400 {
		assertFlag(t, f, "roundfreeze")
		if got := frameOf(t, f, input.TickInput{}).calls; got != [4]view.Shown{} {
			t.Fatalf("calls %v at tick %d of a frozen round", got, f.Match.Ticks())
		}
	}
}

func assertFlag(t *testing.T, f *Flow, flag string) {
	t.Helper()
	if err := f.Match.runtime(1).Context.Asserted.Set(flag, true); err != nil {
		t.Fatal(err)
	}
}

// The shutter of a skipped intro closes before the round call
// (fightscreen.go:3615): the call then waits round.time, and the fight still
// starts callfight.time and ctrl.time after it, as without a skip.
func TestRoundCalls_TheRoundCallWaitsForTheShutterOfASkippedIntro(t *testing.T) {
	distance := func(skip bool) (roundTick, fightTicks int) {
		f := callsFlow(t, Setup{Rounds: 3})
		if skip {
			for range 4 {
				if err := f.Match.runtime(0).Context.Asserted.Set("intro", true); err != nil {
					t.Fatal(err)
				}
				frameOf(t, f, input.TickInput{})
			}
			frameOf(t, f, humanInput("a"))
		}
		tick, _ := firstShown(t, f, view.CallRound)
		tickUntil(t, f, 500, inFight(f))
		return tick, f.Match.Ticks() - tick
	}
	_, plain := distance(false)
	tick, skipped := distance(true)
	if skipped != plain {
		t.Errorf("the fight starts %d ticks after the round call (at tick %d) of a skipped intro, want %d as without a skip", skipped, tick, plain)
	}
}

// A button in the win poses brings the round to its fade out; the calls leave
// with the round, and the next one has its own.
func TestRoundCalls_AButtonInTheWinPosesEndsTheRoundUnderTheWinCall(t *testing.T) {
	f := callsFlow(t, Setup{Rounds: 3})
	toFight(t, f)
	knockOut(f, 1)
	firstShown(t, f, view.CallWin)
	tickUntil(t, f, 400, f.Match.posing)
	frames := 0
	for ; f.Match.State.Round == 1 && frames < 80; frames++ {
		got := frameOf(t, f, humanInput("a"))
		if f.Match.State.Round == 1 && frames < 20 && got.calls[3].Call != view.CallWin {
			t.Fatalf("frame %d after the button: win slot %v, want the win call under the fade", frames, got.calls[3])
		}
	}
	if frames >= 80 {
		t.Fatal("the round did not end 80 frames after the button")
	}
	if got := f.announcer.Calls(); got != [4]view.Shown{} {
		t.Errorf("calls %v on the first tick of round 2, want none", got)
	}
	if _, heard := firstShown(t, f, view.CallRound); !slices.Equal(heard, sounds(0)) {
		t.Errorf("round 2 sounds %v, want %v", heard, sounds(0))
	}
}

// Positions reset from the pause menu after a KO play the round again from its
// first call: nothing of the round undone is left.
func TestRoundCalls_ResetPositionsForgetsTheCallsOfTheRoundUndone(t *testing.T) {
	f := callsFlow(t, Setup{Rounds: 3})
	toFight(t, f)
	knockOut(f, 1)
	firstShown(t, f, view.CallKO)
	f.choosePause(PauseResetPositions)
	_, heard := firstShown(t, f, view.CallRound)
	if !slices.Equal(heard, sounds(0)) {
		t.Errorf("sounds %v up to the round call, want its own alone, %v", heard, sounds(0))
	}
}

func TestRoundCalls_NothingIsCalledWithoutALifebarOrARoundClock(t *testing.T) {
	bare := callsFlow(t, Setup{Rounds: 1})
	bare.Lifebar = nil
	training := callsFlow(t, Setup{Rounds: 1, Training: true})
	for name, f := range map[string]*Flow{"no lifebar": bare, "training": training} {
		for range 200 {
			if got := frameOf(t, f, input.TickInput{}); got.calls != [4]view.Shown{} || len(got.sounds) != 0 {
				t.Fatalf("%s: calls %v, sounds %v", name, got.calls, got.sounds)
			}
		}
	}
}

func TestFillCalls_TellsWhichSidesTheComputerPlays(t *testing.T) {
	setup := Setup{Rounds: 1, AILevel: [2]float64{0, 4.5}, MateAILevel: 3}
	f := callsFlow(t, setup, simul2, simul2)
	var st view.State
	f.FillCalls(&st)
	if st.AILevels != [2]float32{0, 4.5} {
		t.Errorf("levels %v, want 0 for the side with a player and 4.5 for the other", st.AILevels)
	}
	if st.Sides[0].Team != (view.Team{Mode: sharedlifebar.Simul, Size: 2}) || st.WinsNeeded != [2]int{1, 1} || st.MaxDraws != [2]int{1, 1} {
		t.Errorf("team %+v, wins needed %v, draws %v", st.Sides[0].Team, st.WinsNeeded, st.MaxDraws)
	}
}

// The names are those of every fighter there is on each side, by slot: the
// displayname of its .def, whatever its lifebarname (fightscreen.go:4240-4254).
func TestFillCalls_NamesTheWinnersThenTheLosers(t *testing.T) {
	name := func(m *Match, slot int, display, own string) {
		c := *m.Fighter(slot).Char
		c.DisplayName, c.Name = display, own
		m.Fighter(slot).Char = &c
		m.Fighter(slot).LifebarName = "bar name"
	}
	for _, c := range []struct {
		name            string
		team            Team
		winners, losers []string
	}{
		{"simul", simul2, []string{"Ken", "Kai"}, []string{"Foe"}},
		{"tag, the partner on standby", tag2, []string{"Ken", "Kai"}, []string{"Foe"}},
		{"turns, the member in", turns2, []string{"Ken"}, []string{"Foe"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			f := callsFlow(t, Setup{Rounds: 1}, c.team, singleTeam)
			name(f.Match, 0, "Ken", "ken_v2")
			name(f.Match, 1, "", "Foe")
			if c.team != turns2 {
				name(f.Match, 2, "Kai", "kai")
			}
			var st view.State
			f.FillCalls(&st)
			if len(st.WinnerNames)+len(st.LoserNames) != 0 {
				t.Errorf("names %q, %q before the round is decided", st.WinnerNames, st.LoserNames)
			}
			toFight(t, f)
			knockOut(f, 1)
			decide(t, f)
			f.FillCalls(&st)
			if !slices.Equal(st.WinnerNames, c.winners) || !slices.Equal(st.LoserNames, c.losers) || st.Winner != 0 {
				t.Errorf("winner %d, names %q and %q, want 0, %q and %q", st.Winner, st.WinnerNames, st.LoserNames, c.winners, c.losers)
			}
		})
	}
}

func TestWinnerOf_OnlyAKOOrATimeOverHasOne(t *testing.T) {
	for _, c := range []struct {
		r    round.RoundResult
		side int
		won  bool
	}{
		{round.RoundResult{Outcome: round.OutcomeKO, Winner: match.SideP2}, 1, true},
		{round.RoundResult{Outcome: round.OutcomeTimeout, Winner: match.SideP1}, 0, true},
		{round.RoundResult{Outcome: round.OutcomeTimeoutDraw}, 0, false},
		{round.RoundResult{Outcome: round.OutcomeDoubleKO}, 0, false},
		{round.RoundResult{}, 0, false},
		{round.RoundResult{Outcome: round.OutcomeKO, Winner: match.Side(2)}, 2, false},
	} {
		side, won := winnerOf(c.r)
		if won != c.won || (won && side != c.side) {
			t.Errorf("%+v: %d, %v, want %d, %v", c.r, side, won, c.side, c.won)
		}
	}
}
