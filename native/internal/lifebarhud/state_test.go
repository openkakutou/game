package lifebarhud

import (
	"slices"
	"testing"

	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/engine/v2/match"
	"github.com/openkakutou/engine/v2/round"
	"github.com/openkakutou/game/native/internal/game"
	"github.com/openkakutou/lifebar"
	"github.com/openkakutou/lifebar/view"
)

func TestTimerText_CountsSecondsLeftRoundedUp(t *testing.T) {
	for _, c := range []struct {
		limit, ticks int
		want         string
	}{
		{99, 99 * 60, "99"},
		{99, 59*60 + 1, "60"},
		{99, 1, "01"},
		{99, 0, "00"},
		{0, 500, "--"},
	} {
		if got := TimerText(c.limit, c.ticks); got != c.want {
			t.Errorf("TimerText(%d, %d) = %q, want %q", c.limit, c.ticks, got, c.want)
		}
	}
}

// The win call's names are the winning team's; a round without a winner
// (draw, double KO, still running) or a side out of range gives none.
func TestWinnerNames_NamesOnlyARealWinner(t *testing.T) {
	m := teamOfTwoMatch(t, turns2, game.LoadTurnsFighter, 3).Match
	for _, c := range []struct {
		name string
		r    round.RoundResult
		want []string
	}{
		{"KO by P2", round.RoundResult{Outcome: round.OutcomeKO, Winner: match.SideP2}, []string{"Foe"}},
		{"time over won by P1", round.RoundResult{Outcome: round.OutcomeTimeout, Winner: match.SideP1}, []string{"Ken"}},
		{"time over draw", round.RoundResult{Outcome: round.OutcomeTimeoutDraw}, nil},
		{"double KO", round.RoundResult{Outcome: round.OutcomeDoubleKO}, nil},
		{"round still running", round.RoundResult{}, nil},
		{"side out of range", round.RoundResult{Outcome: round.OutcomeKO, Winner: match.Side(2)}, nil},
		{"negative side", round.RoundResult{Outcome: round.OutcomeKO, Winner: match.Side(-1)}, nil},
	} {
		got := WinnerNames(m, c.r, nil)
		if !slices.Equal(got, c.want) {
			t.Errorf("%s: WinnerNames = %q, want %q", c.name, got, c.want)
		}
	}
}

// The winning side's names are those of the fighters on the field, leader
// first: a Turns side only the member in, a Simul side the leader then the
// partner; a fighter without a character adds none.
func TestWinnerNames_ListsTheWinningSidesFightersOnTheField(t *testing.T) {
	won := round.RoundResult{Outcome: round.OutcomeKO, Winner: match.SideP1}
	turns := teamOfTwoMatch(t, turns2, game.LoadTurnsFighter, 3).Match
	if got := WinnerNames(turns, won, nil); !slices.Equal(got, []string{"Ken"}) {
		t.Errorf("Turns winner = %q, want only the member in, Ken", got)
	}
	simul := teamOfTwoMatch(t, simul2, game.LoadFighter, 3).Match
	if got := WinnerNames(simul, won, nil); !slices.Equal(got, []string{"Ken", "Kai"}) {
		t.Errorf("Simul winner = %q, want the leader then the partner", got)
	}
	simul.Fighter(game.SlotOf(0, 1)).Char = nil
	if got := WinnerNames(simul, won, nil); !slices.Equal(got, []string{"Ken"}) {
		t.Errorf("Simul winner whose partner has no character = %q, want Ken alone", got)
	}
}

// The library's enumerations are numbered as the game's, so a conversion by
// number stays right: each is pinned by name.
func TestFill_CallsAndWinTypesKeepTheirMeaningInTheLibrary(t *testing.T) {
	calls := map[game.Call]view.Call{
		game.CallNone: view.CallNone, game.CallRound: view.CallRound, game.CallFight: view.CallFight,
		game.CallKO: view.CallKO, game.CallDKO: view.CallDKO, game.CallTO: view.CallTO,
		game.CallWin: view.CallWin, game.CallDraw: view.CallDraw,
	}
	for ours, theirs := range calls {
		if view.Call(ours) != theirs {
			t.Errorf("game call %d converts to %d, want the library's %d", ours, view.Call(ours), theirs)
		}
	}
	wins := map[game.WinType]view.WinType{
		game.WinNormal: view.WinNormal, game.WinSpecial: view.WinSpecial, game.WinHyper: view.WinHyper,
		game.WinCheese: view.WinCheese, game.WinTime: view.WinTime, game.WinThrow: view.WinThrow,
		game.WinSuicide: view.WinSuicide,
	}
	for ours, theirs := range wins {
		if view.WinType(ours) != theirs {
			t.Errorf("game win type %d converts to %d, want the library's %d", ours, view.WinType(ours), theirs)
		}
	}
}

// A Turns match fills the member on the field in the first slot, each member
// with its sheet (2*member+side), and who is out; a Tag or Simul side fills one
// fighter per member.
func TestFill_TurnsGivesTheMembersAndTheOneOnTheField(t *testing.T) {
	f := teamOfTwoMatch(t, turns2, game.LoadTurnsFighter, 3)
	var st view.State
	var faces view.Faces
	Fill(&st, f, &faces)
	side := st.Sides[0]
	if side.Team.Mode != lifebar.Turns || side.Team.Size != 2 {
		t.Errorf("team = %+v, want turns of 2", side.Team)
	}
	want := [2]view.Member{{Name: "Ken", Sheet: 0}, {Name: "Kai", Sheet: 2}}
	if side.Members[0] != want[0] || side.Members[1] != want[1] || side.Out != 0 {
		t.Errorf("members %+v out %d, want %+v and 0", side.Members[:2], side.Out, want)
	}
	if side.Fighters[0].Name != "Ken" || side.Fighters[0].LifeMax != f.Match.LifeMaxOf(0) || side.Fighters[0].Life != f.Match.FighterState(0).Health {
		t.Errorf("fighter on the field = %+v", side.Fighters[0])
	}
	if st.Sides[1].Team.Mode != lifebar.Single || st.Sides[1].Fighters[0].Name != "Foe" {
		t.Errorf("foe's side = %+v", st.Sides[1])
	}
}

func TestFill_SimulAndTagGiveEachMember(t *testing.T) {
	for _, c := range []struct {
		name string
		team game.Team
		mode lifebar.TeamMode
	}{
		{"simul", simul2, lifebar.Simul},
		{"tag", tag2, lifebar.Tag},
	} {
		load := game.LoadFighter
		if c.name == "tag" {
			load = game.LoadTagFighter
		}
		f := teamOfTwoMatch(t, c.team, load, 3)
		var st view.State
		var faces view.Faces
		Fill(&st, f, &faces)
		side := st.Sides[0]
		if side.Team.Mode != c.mode || side.Fighters[0].Name != "Ken" || side.Fighters[1].Name != "Kai" {
			t.Errorf("%s: side = %+v", c.name, side)
		}
		if side.Fighters[1].Sheet != 2 {
			t.Errorf("%s: partner's sheet = %d, want 2", c.name, side.Fighters[1].Sheet)
		}
	}
}

func TestFill_ClockRoundAndWinsComeFromTheMatch(t *testing.T) {
	f := teamOfTwoMatch(t, turns2, game.LoadTurnsFighter, 3)
	f.Match.Wins[0] = []game.Win{{Type: game.WinTime, Perfect: true}}
	var st view.State
	var faces view.Faces
	Fill(&st, f, &faces)
	if st.Round != f.Match.State.Round || st.WinsNeeded != [2]int{f.Match.WinsNeeded(0), f.Match.WinsNeeded(1)} {
		t.Errorf("round %d wins needed %v", st.Round, st.WinsNeeded)
	}
	if len(st.Wins[0]) != 1 || st.Wins[0][0] != (view.Win{Type: view.WinTime, Perfect: true}) || len(st.Wins[1]) != 0 {
		t.Errorf("wins = %+v", st.Wins)
	}
	if want := SecondsLeft(f.Match.Setup.TimeLimitSeconds, f.Match.State.RoundTimer, f.Match.Setup.TicksPerCount()); st.Seconds != want {
		t.Errorf("seconds = %d, want %d", st.Seconds, want)
	}
}

// The messages of the round the match kept are the state's, side by side.
func TestFill_MessagesAreTheOnesTheMatchKeptForEachSide(t *testing.T) {
	f := actionMatch(t)
	punch := func(tick int) input.TickInput {
		pos := f.Match.FighterState(0).Position.X
		switch {
		case pos <= 20:
			return input.TickInput{Right: true}
		case tick%12 < 6:
			return input.TickInput{Buttons: map[string]bool{"x": true}}
		}
		return input.TickInput{}
	}
	for tick := 0; len(f.Match.Messages(0)) == 0; tick++ {
		if tick > 1500 {
			t.Fatal("no message after 1500 ticks")
		}
		if err := f.Match.Step([2]input.TickInput{punch(tick), {}}); err != nil {
			t.Fatal(err)
		}
	}
	var st view.State
	var faces view.Faces
	Fill(&st, f, &faces)
	got := st.Messages[0]
	if len(got) != 1 || !got[0].HasSprite || got[0].Sprite != [2]int{401, 0} || got[0].Start != f.Match.Ticks() {
		t.Errorf("side 0 messages = %+v, want First attack (401,0) at tick %d", got, f.Match.Ticks())
	}
	if len(st.Messages[1]) != 0 {
		t.Errorf("side 1 messages = %+v, want none", st.Messages[1])
	}
}

// The engine's getHit goes in every tick (fightscreen.go:558): not hit before a
// hit lands, the fighter hit while its receivedHits or its hit reaction last.
func TestFill_HitFollowsTheFightersReceivedHitsAndMoveType(t *testing.T) {
	f := actionMatch(t)
	var st view.State
	var faces view.Faces
	Fill(&st, f, &faces)
	if got := [2]view.HitState{st.Sides[0].Fighters[0].Hit, st.Sides[1].Fighters[0].Hit}; got != [2]view.HitState{view.HitNot, view.HitNot} {
		t.Fatalf("hit before any hit = %v, want both HitNot (not the library's guess from the life)", got)
	}
	for tick := 0; ; tick++ {
		if tick > 1500 {
			t.Fatal("P2 was never hit in 1500 ticks")
		}
		pos := f.Match.FighterState(0).Position.X
		in := input.TickInput{Right: true}
		if pos > 20 && tick%12 < 6 {
			in = input.TickInput{Buttons: map[string]bool{"x": true}}
		} else if pos > 20 {
			in = input.TickInput{}
		}
		if err := f.Match.Step([2]input.TickInput{in, {}}); err != nil {
			t.Fatal(err)
		}
		if f.Match.FighterContext(1).ReceivedHits != 0 {
			break
		}
	}
	Fill(&st, f, &faces)
	if st.Sides[1].Fighters[0].Hit != view.HitYes || st.Sides[0].Fighters[0].Hit != view.HitNot {
		t.Errorf("hit after P1 landed one = %v for P1, %v for P2; want HitNot and HitYes", st.Sides[0].Fighters[0].Hit, st.Sides[1].Fighters[0].Hit)
	}
}

// The timer shows the counts left: a count lasts the lifebar's framespercount ticks.
func TestSecondsLeft_CountsInTheLifebarsFramesPerCount(t *testing.T) {
	for _, c := range []struct{ limit, perCount, ticks, want int }{
		{99, 60, 5940, 99}, {99, 60, 5881, 99}, {99, 60, 5880, 98},
		{99, 30, 2970, 99}, {99, 30, 2940, 98}, {99, 30, 1, 1},
		{99, 0, 120, 2},
		{0, 30, 500, view.NoTimeLimit},
	} {
		if got := SecondsLeft(c.limit, c.ticks, c.perCount); got != c.want {
			t.Errorf("SecondsLeft(%d, %d, %d) = %d, want %d", c.limit, c.ticks, c.perCount, got, c.want)
		}
	}
}

// Ikemen GO's lifebar fades the round in from black over [Round] fadein.time
// ticks: a recorded match shows the first drawn tick dark and the picture whole
// at tick 31 (fadein.time 30). The state carries the ticks of the round, and no
// fade out before the round's end.
func TestFill_GivesTheRoundTicksTheFadeInRunsOn(t *testing.T) {
	f := actionMatch(t)
	for range 7 {
		if err := f.Match.Step([2]input.TickInput{}); err != nil {
			t.Fatal(err)
		}
	}
	var st view.State
	var faces view.Faces
	Fill(&st, f, &faces)
	if st.RoundTicks != 7 || st.FadeOutTicks != -1 {
		t.Errorf("round ticks %d, fade out ticks %d, want 7 and -1 (none)", st.RoundTicks, st.FadeOutTicks)
	}
}

// The round's end darkens over [Round] fadeout.time ticks: the state carries the
// match's count of them, and the drawn list ends with the fade's fill.
func TestFill_GivesTheFramesOfTheFadeOut(t *testing.T) {
	f := actionMatch(t)
	f.Match.State.Fighters[1].Health = 0
	f.Match.FighterContext(1).Health = 0
	var in [2]input.TickInput
	for n := 0; n < 3000 && f.Match.FadeOutFrames() < 10; n++ {
		if err := f.Match.Step(in); err != nil {
			t.Fatal(err)
		}
	}
	var st view.State
	var faces view.Faces
	Fill(&st, f, &faces)
	if st.FadeOutTicks != 10 {
		t.Fatalf("fade out ticks %d, want 10", st.FadeOutTicks)
	}
	hud := view.New(f.Lifebar.Lifebar, f.Lifebar.Resources, f.FS)
	var list view.List
	hud.Draw(&list, &st, f.Match.Ticks())
	last := list.Ops[len(list.Ops)-1]
	if last.Kind != view.OpFill || last.Alpha != 85 {
		t.Errorf("last op %+v, want a fill of alpha 85 (255 * 10/30)", last)
	}
}

// The red bar is drawn from the engine's red life of each fighter (item 094).
func TestFill_GivesTheRedLifeOfEachFighter(t *testing.T) {
	f := actionMatch(t)
	f.Match.FighterContext(1).RedLife = 730
	var st view.State
	var faces view.Faces
	Fill(&st, f, &faces)
	if got := st.Sides[1].Fighters[0]; got.RedLife != 730 || !got.RedLifeOn {
		t.Errorf("red life %d on %v, want 730 on", got.RedLife, got.RedLifeOn)
	}
}
