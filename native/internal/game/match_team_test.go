package game

import (
	"errors"
	"math/rand/v2"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/engine/v2/match"
	"github.com/openkakutou/engine/v2/round"
	"github.com/openkakutou/game/native/internal/mode"
	sharedlifebar "github.com/openkakutou/lifebar"
	"github.com/openkakutou/lifebar/view"
	"github.com/openkakutou/stage"
)

var (
	simul2 = Team{Mode: mode.TeamSimul, Size: 2}
	turns2 = Team{Mode: mode.TeamTurns, Size: 2}
	tag2   = Team{Mode: mode.TeamTag, Size: 2}
)

// teamFlow starts a match of kung fu men with the given teams (every member
// the roster's first character), player 2 on the CPU when cpu2. Its loader
// reads the shipped common/ folder, with the Tag and Turns common data.
func teamMatchFlow(t *testing.T, teams [2]Team, cpu2 bool) *Flow {
	t.Helper()
	fsys := os.DirFS(contentWithShippedCommon(t, "kfm"))
	f := newTestFlow(t)
	l := DefaultLoader(fsys, CommonFolder(fsys))
	l.Stage = func(string) (*stage.Stage, error) { return wideStage(), nil }
	f.Loader, f.FS = l, fsys
	f.Settings.Gameplay.Difficulty = 5
	f.Player2CPU = cpu2
	f.Rand = rand.New(rand.NewPCG(1, 2)).IntN
	f.Chars = []Entry{{Name: "kfm", DefPath: "chars/kfm/kfm.def"}}
	f.Teams, f.Picks = teams, [2]int{}
	f.startMatch()
	if f.Match == nil {
		t.Fatalf("no match: screen %v, %q", f.Screen, f.Message)
	}
	return f
}

// tickUntil ticks f with no human input until done, failing after limit ticks.
func tickUntil(t *testing.T, f *Flow, limit int, done func() bool) {
	t.Helper()
	for n := 0; n < limit && !done(); n++ {
		f.Tick([2]input.TickInput{})
		if f.Screen == ScreenError {
			t.Fatalf("error screen: %s", f.Message)
		}
	}
	if !done() {
		t.Fatalf("not done after %d ticks", limit)
	}
}

func inFight(f *Flow) func() bool { return func() bool { return f.Match.RoundState() == 2 } }

// knockOut takes slot's life to nothing, in the state and its state machine.
func knockOut(f *Flow, slot int) {
	f.Match.fighterState(slot).Health = 0
	f.Match.runtime(slot).Context.Health = 0
}

func TestTeamMatch_SimulPutsFourFightersOnTheFieldAtIkemenStarts(t *testing.T) {
	f := teamMatchFlow(t, [2]Team{simul2, simul2}, false)
	m := f.Match
	// Ikemen GO stage.go:1173-1174, 1352: P1 -70, P2 70, P3 and P4 25 further out.
	want := map[int]float64{0: -70, 1: 70, 2: -95, 3: 95}
	for slot := range match.MaxPlayers {
		x, wanted := want[slot]
		if m.Present(slot) != wanted {
			t.Fatalf("slot %d present = %v, want %v", slot, m.Present(slot), wanted)
		}
		if wanted && m.FighterState(slot).Position.X != x {
			t.Errorf("slot %d starts at x %v, want %v", slot, m.FighterState(slot).Position.X, x)
		}
	}
}

func TestTeamMatch_TeammatesPlayAtTheDifficultyAndLeadersAtNone(t *testing.T) {
	f := teamMatchFlow(t, [2]Team{simul2, simul2}, false)
	for slot, want := range map[int]float64{0: 0, 1: 0, 2: 5, 3: 5} {
		if got := f.Match.FighterContext(slot).AILevel; got != want {
			t.Errorf("slot %d AILevel = %v, want %v", slot, got, want)
		}
		if driven := f.cpus[slot] != nil; driven != (want > 0) {
			t.Errorf("slot %d driven by the CPU = %v, want %v", slot, driven, want > 0)
		}
	}
}

func TestTeamMatch_TeammatesMoveUnderCPUControlWhileTheLeaderStaysIdle(t *testing.T) {
	f := teamMatchFlow(t, [2]Team{simul2, simul2}, false)
	tickUntil(t, f, 2000, inFight(f))
	seen := map[int]map[int]bool{0: {}, 2: {}}
	for range 600 {
		f.Tick([2]input.TickInput{})
		for slot := range seen {
			seen[slot][f.Match.FighterContext(slot).StateNo] = true
		}
	}
	for state := range seen[0] {
		// The enemy's teammate may hit it: 5000 and up are the get-hit states.
		if state != 0 && state < 5000 {
			t.Errorf("the leader with no input went to state %d by itself (visited %v)", state, seen[0])
		}
	}
	if len(seen[2]) < 3 {
		t.Errorf("the CPU teammate visited states %v, want it to act", seen[2])
	}
}

func TestTeamMatch_RoundEndsWhenTheWholeCPUSideIsKnockedOut(t *testing.T) {
	f := teamMatchFlow(t, [2]Team{simul2, simul2}, true)
	tickUntil(t, f, 2000, inFight(f))
	knockOut(f, 1)
	for range 30 {
		f.Tick([2]input.TickInput{})
	}
	if got := f.Match.DecidedResult().Outcome; got != round.OutcomeNone {
		t.Fatalf("outcome = %v with a CPU teammate standing, want none", got)
	}
	knockOut(f, 3)
	tickUntil(t, f, 3000, func() bool { return f.Match.RoundEnded() })
	if got := f.Match.LastRound; got.Outcome != round.OutcomeKO || got.Winner != match.SideP1 {
		t.Errorf("round = %+v, want a KO won by side 1", got)
	}
}

func TestTeamMatch_KnockingOutAHumanSimulLeaderLosesTheRoundAlone(t *testing.T) {
	f := teamMatchFlow(t, [2]Team{simul2, simul2}, true)
	tickUntil(t, f, 2000, inFight(f))
	knockOut(f, 0) // Ikemen GO defaultConfig.ini:76, Simul.LoseOnKO = 1 for a human
	tickUntil(t, f, 3000, func() bool { return f.Match.RoundEnded() })
	if got := f.Match.LastRound; got.Outcome != round.OutcomeKO || got.Winner != match.SideP2 {
		t.Errorf("round = %+v, want a KO won by side 2", got)
	}
}

func TestTeamMatch_TurnsNextMemberEntersWithTheOutgoingPowerAndTheMatchEndsOnTheMembers(t *testing.T) {
	f := teamMatchFlow(t, [2]Team{turns2, singleTeam}, true)
	m := f.Match
	if m.winsNeeded[match.SideP2] != 2 {
		t.Fatalf("side 2 needs %d wins against 2 Turns members, want 2 (main.lua:1131-1145)", m.winsNeeded[match.SideP2])
	}
	if m.Present(2) || m.Present(3) {
		t.Fatal("a Turns side has one member on the field")
	}
	tickUntil(t, f, 2000, inFight(f))
	// The side shares one power (Options.Team.PowerShare, on by default).
	m.team.Match.State.TeamPower[match.SideP1] = 700
	m.fighterState(0).Power = 700
	m.runtime(0).Context.Power = 700
	m.fighterState(1).Health = 600
	m.runtime(1).Context.Health = 600
	knockOut(f, 0)
	tickUntil(t, f, 3000, func() bool { return m.RoundEnded() })
	if m.Over {
		t.Fatal("the match is over after one of two members fell")
	}
	if err := m.NextRound(); err != nil {
		t.Fatal(err)
	}
	if got := m.team.MemberOnField(match.SideP1); got != 1 {
		t.Errorf("member on the field = %d, want the second", got)
	}
	if got := m.Fighter(0); got != m.members[0][1] {
		t.Error("the fighter in slot 0 is not the second member")
	}
	st := m.FighterState(0)
	if st.Health != DefaultHealth || st.Power != 700 {
		t.Errorf("entering member has life %d power %d, want a full life and the outgoing 700", st.Health, st.Power)
	}
	// It keeps its life, plus what the winning Turns opponent recovers:
	// 27.5% of its 1000 on an untimed round (defaultConfig.ini:93-95).
	if got := m.FighterState(1).Health; got != 875 {
		t.Errorf("the winner's life = %d, want its 600 plus the 275 it recovers", got)
	}
	tickUntil(t, f, 2000, inFight(f))
	knockOut(f, 0)
	tickUntil(t, f, 3000, func() bool { return m.RoundEnded() })
	if !m.Over || m.Winner != match.SideP2 {
		t.Errorf("over = %v winner = %v, want side 2 winning with its second round", m.Over, m.Winner)
	}
}

func TestTeamMatch_TagLoadsItsScriptAndRuns(t *testing.T) {
	f := teamMatchFlow(t, [2]Team{tag2, singleTeam}, true)
	for slot := range 4 {
		if missing := f.Match.missing[slot]; len(missing) != 0 {
			t.Errorf("slot %d lacks %v", slot, missing)
		}
	}
	tickUntil(t, f, 2000, inFight(f))
	for range 300 {
		f.Tick([2]input.TickInput{})
		if f.Screen == ScreenError {
			t.Fatal(f.Message)
		}
	}
	if !f.Match.Present(2) || f.Match.Present(3) {
		t.Error("a Tag side of two against one has slots 0 and 2")
	}
	if f.Match.Standby(0) == f.Match.Standby(2) {
		t.Errorf("standby = %v and %v, want exactly one of the two members waiting", f.Match.Standby(0), f.Match.Standby(2))
	}
}

func TestTeamMatch_AMemberWhoseProgramFailsToLoadIsReportedOnTheErrorScreen(t *testing.T) {
	fsys := os.DirFS(contentWithShippedCommon(t, "kfm"))
	f := newTestFlow(t)
	l := DefaultLoader(fsys, CommonFolder(fsys))
	loads := 0
	fighter := l.Fighter
	l.Fighter = func(def string) (*Fighter, error) {
		loads++
		if loads == 2 {
			return nil, errors.New("broken states")
		}
		return fighter(def)
	}
	l.Stage = func(string) (*stage.Stage, error) { return wideStage(), nil }
	f.Loader, f.FS = l, fsys
	f.Chars = []Entry{{Name: "kfm", DefPath: "chars/kfm/kfm.def"}}
	f.Teams = [2]Team{simul2, singleTeam}
	f.startMatch()
	if f.Screen != ScreenError || !strings.Contains(f.Message, "broken states") || f.Match != nil && f.Match.team != nil {
		t.Errorf("screen %v, message %q, want the error screen naming the failure", f.Screen, f.Message)
	}
}

func TestTeamMatch_ATrainingSessionHasNoTeam(t *testing.T) {
	f := teamMatchFlow(t, [2]Team{simul2, singleTeam}, true)
	setup := f.Match.Setup
	setup.Training = true
	if _, err := NewTeamMatch([2]TeamSide{{Team: simul2, Fighters: f.Match.members[0]}, {Team: singleTeam, Fighters: f.Match.members[1]}}, wideStage(), setup); err == nil {
		t.Error("a training session with a team was accepted")
	}
}

func TestTeamMatch_ASideWithTheWrongNumberOfFightersIsRefused(t *testing.T) {
	f := teamMatchFlow(t, [2]Team{simul2, singleTeam}, true)
	sides := [2]TeamSide{{Team: simul2, Fighters: f.Match.members[0][:1]}, {Team: singleTeam, Fighters: f.Match.members[1]}}
	if _, err := NewTeamMatch(sides, wideStage(), f.Match.Setup); err == nil {
		t.Error("a team of two with one fighter was accepted")
	}
}

func TestTeamMatch_SheetsAreTheMembersAndFollowTheTurnsSideInTheFight(t *testing.T) {
	f := teamMatchFlow(t, [2]Team{simul2, turns2}, false)
	m := f.Match
	// Simul: a slot is its own member. Turns: one slot on the field, member 0.
	for slot, want := range map[int]int{0: 0, 1: 1, 2: 2} {
		if got := m.SheetOf(slot); got != want {
			t.Errorf("sheet of slot %d = %d, want %d", slot, got, want)
		}
	}
	if m.Member(1) == nil || m.Member(3) == nil || m.Member(5) != nil || m.Member(8) != nil {
		t.Error("members of the sheets: side 2 has its two Turns members, no third")
	}
	tickUntil(t, f, 2000, inFight(f))
	knockOut(f, 1)
	tickUntil(t, f, 3000, func() bool { return m.RoundEnded() })
	if err := m.NextRound(); err != nil {
		t.Fatal(err)
	}
	if got := m.SheetOf(1); got != 3 {
		t.Errorf("sheet of slot 1 after the next Turns member entered = %d, want 3 (member 2, side 2)", got)
	}
	if m.Fighter(1) != m.Member(3) {
		t.Error("the fighter in slot 1 is not the second member's")
	}
}

func TestTeamMatch_OnlyThePresentFightersNotOnStandbyAreOnTheField(t *testing.T) {
	f := teamMatchFlow(t, [2]Team{tag2, simul2}, true)
	tickUntil(t, f, 2000, inFight(f))
	for range 300 {
		f.Tick([2]input.TickInput{})
	}
	m := f.Match
	// Tag against Simul: slots 0, 2 (Tag) and 1, 3 (Simul) are present; one Tag member waits.
	if m.Standby(0) == m.Standby(2) {
		t.Fatalf("standby = %v and %v, want exactly one Tag member waiting", m.Standby(0), m.Standby(2))
	}
	want := map[int]bool{0: !m.Standby(0), 1: true, 2: !m.Standby(2), 3: true}
	for slot := range match.MaxPlayers {
		if got := m.OnField(slot); got != want[slot] {
			t.Errorf("slot %d on the field = %v, want %v", slot, got, want[slot])
		}
	}
}

func TestMatch_OneOnOneHasTwoFightersOnTheField(t *testing.T) {
	a, b := loadPair(t)
	m, err := NewMatch(a, b, closeStage(), Setup{Rounds: 1})
	if err != nil {
		t.Fatal(err)
	}
	for slot := range match.MaxPlayers {
		if got, want := m.OnField(slot), slot < 2; got != want {
			t.Errorf("slot %d on the field = %v, want %v", slot, got, want)
		}
	}
}

func TestTeamMatch_MatesAreNamedBySheetForTheWebToLoadThem(t *testing.T) {
	f := teamMatchFlow(t, [2]Team{simul2, simul2}, false)
	// Sheets 2 and 3 are the second members of sides 1 and 2, the rest are none.
	want := [match.MaxPlayers - 2]string{"chars/kfm/kfm.def", "chars/kfm/kfm.def"}
	if got := f.MatchMates(); got != want {
		t.Errorf("mates = %q, want %q", got, want)
	}
}

func TestMatchTeam_ReportsEachSidesTeamAndWhetherPowerIsShared(t *testing.T) {
	f := teamMatchFlow(t, [2]Team{simul2, singleTeam}, false)
	if got := f.Match.Team(0); got != simul2 {
		t.Errorf("side 1 team = %+v, want %+v", got, simul2)
	}
	if got := f.Match.Team(1); got != singleTeam {
		t.Errorf("side 2 team = %+v, want %+v", got, singleTeam)
	}
	if !f.Match.PowerShared() {
		t.Error("PowerShared = false, want true (Options.Team.PowerShare is on by default)")
	}
	one := toMatch(t)
	if got := one.Match.Team(0); got != singleTeam || one.Match.PowerShared() {
		t.Errorf("one-on-one: team %+v, shared %v; want single, not shared", got, one.Match.PowerShared())
	}
}

func TestHUDLifebarTeamLayout_PicksTheLayoutOfTheMode(t *testing.T) {
	hud := &HUDLifebar{Lifebar: &sharedlifebar.Lifebar{}}
	marked := func(n int) sharedlifebar.TeamLayout {
		return sharedlifebar.TeamLayout{Life: make([]sharedlifebar.PlayerLife, n)}
	}
	hud.Simul, hud.Simul3P, hud.Simul4P = marked(8), marked(6), marked(7)
	hud.Tag, hud.Turns = marked(5), marked(2)
	for _, c := range []struct {
		team Team
		want int
	}{
		{Team{mode.TeamSimul, 2}, 8}, {Team{mode.TeamSimul, 3}, 6}, {Team{mode.TeamSimul, 4}, 7},
		{Team{mode.TeamTag, 2}, 5}, {Team{mode.TeamTurns, 3}, 2}, {singleTeam, len(hud.Life)},
	} {
		if got := len(hud.TeamLayout(c.team).Life); got != c.want {
			t.Errorf("%+v: %d life slots, want %d", c.team, got, c.want)
		}
	}
}

// A Turns side needs one round win per member of its opponent (main.lua:
// 1131-1145), so the two sides can need different numbers; else the setup's.
func TestMatch_WinsNeededIsPerSideAndFollowsTheOpponentsTurnsMembers(t *testing.T) {
	turns3 := Team{Mode: mode.TeamTurns, Size: 3}
	for _, c := range []struct {
		name  string
		teams [2]Team
		want  [2]int
	}{
		{"turns of 2 against turns of 3", [2]Team{turns2, turns3}, [2]int{3, 2}},
		{"simul against turns of 3", [2]Team{simul2, turns3}, [2]int{3, 2}},
		{"turns of 3 against simul", [2]Team{turns3, simul2}, [2]int{2, 3}},
		{"simul against simul", [2]Team{simul2, simul2}, [2]int{2, 2}},
	} {
		t.Run(c.name, func(t *testing.T) {
			m := teamMatchFlow(t, c.teams, true).Match
			got := [2]int{m.WinsNeeded(0), m.WinsNeeded(1)}
			if got != c.want {
				t.Errorf("WinsNeeded = %v, want %v", got, c.want)
			}
		})
	}
}

// The HUD shows one fighter per side: the first on the field, as the web's
// bars do over the snapshot (the "Tag member on the field when the first
// member waits" case of hud-renderer.test.ts).
func TestMatch_ShownIsTheSidesFirstFighterOnTheField(t *testing.T) {
	f := teamMatchFlow(t, [2]Team{tag2, simul2}, true)
	m := f.Match
	if m.Shown(0) != 0 || m.Shown(1) != 1 {
		t.Fatalf("at the start shown = %d, %d, want the leaders 0, 1", m.Shown(0), m.Shown(1))
	}
	m.team.Match.State.SetStandby(0, true)
	m.team.Match.State.SetStandby(2, false)
	if m.Shown(0) != 2 {
		t.Errorf("Tag side with its first member waiting shows slot %d, want 2", m.Shown(0))
	}
	if m.Shown(1) != 1 {
		t.Errorf("Simul side shows slot %d, want its leader 1", m.Shown(1))
	}
	if got := m.Fighter(m.Shown(0)); got != m.members[0][1] {
		t.Error("the shown Tag fighter is not the second member's character")
	}
}

func TestMatch_ShownFollowsTheTurnsMemberAndOneOnOneSlots(t *testing.T) {
	m := teamMatchFlow(t, [2]Team{turns2, singleTeam}, true).Match
	if m.Shown(0) != 0 || m.Shown(1) != 1 {
		t.Errorf("Turns against single shows slots %d, %d, want 0, 1", m.Shown(0), m.Shown(1))
	}
	one := toMatch(t).Match
	if one.Shown(0) != 0 || one.Shown(1) != 1 {
		t.Errorf("one-on-one shows slots %d, %d, want 0, 1", one.Shown(0), one.Shown(1))
	}
}

// finishedBy is a KO'd slot's last hit: not in a hit state, else by the
// HitDef's attr (lifeSet, char.go:8968-8992).
func finishedBy(t *testing.T, f *Flow, slot int, attr string) {
	t.Helper()
	a, err := evaluator.ParseAttr(attr, true)
	if err != nil {
		t.Fatal(err)
	}
	ctx := &f.Match.runtime(slot).Context
	ctx.MoveType, ctx.GetHit.Attr = 'H', a
}

// Ikemen GO overwrites the side's win type at each member's KO, so the round
// takes the type of the member knocked out last, not the first one's.
func TestTeamMatch_WinTypeIsTheLastKnockedOutMembers(t *testing.T) {
	f := teamMatchFlow(t, [2]Team{simul2, simul2}, true)
	tickUntil(t, f, 2000, inFight(f))
	finishedBy(t, f, 1, "S, NA")
	knockOut(f, 1)
	for range 30 {
		f.Tick([2]input.TickInput{})
	}
	finishedBy(t, f, 3, "S, HA")
	knockOut(f, 3)
	tickUntil(t, f, 3000, f.Match.RoundEnded)
	if got := f.Match.Wins[0]; len(got) != 1 || got[0].Type != view.WinHyper {
		t.Errorf("wins = %+v, want one hyper win, the last KO's", got)
	}
}

// checkPerfect needs every fighter of the winning side at full life
// (system.go:3546-3556), its partner too.
func TestTeamMatch_AWinIsPerfectOnlyWhenEveryWinnerIsAtFullLife(t *testing.T) {
	for _, c := range []struct {
		name        string
		partnerHurt bool
	}{
		{"all at full life", false},
		{"a hurt partner", true},
	} {
		t.Run(c.name, func(t *testing.T) {
			f := teamMatchFlow(t, [2]Team{simul2, simul2}, true)
			tickUntil(t, f, 2000, inFight(f))
			if c.partnerHurt {
				f.Match.fighterState(2).Health = f.Match.LifeMaxOf(2) - 1
				f.Match.runtime(2).Context.Health = f.Match.LifeMaxOf(2) - 1
			}
			knockOut(f, 1)
			knockOut(f, 3)
			tickUntil(t, f, 3000, f.Match.RoundEnded)
			got := f.Match.Wins[0]
			if len(got) != 1 || got[0].Perfect == c.partnerHurt {
				t.Errorf("wins = %+v, want one win, perfect = %v", got, !c.partnerHurt)
			}
		})
	}
}

func humanInput(button string) input.TickInput {
	return input.TickInput{Buttons: map[string]bool{button: true}}
}

func TestSlotInputs_ASimulHumanLeaderGetsTheHumansInputAndItsCPUTeammateItsOwn(t *testing.T) {
	f := teamMatchFlow(t, [2]Team{simul2, singleTeam}, true)
	tickUntil(t, f, 2000, inFight(f))
	slots := f.slotInputs([2]input.TickInput{humanInput("zz"), {}})
	if !slots[0].Buttons["zz"] {
		t.Error("the human leader (slot 0) did not get the human's input")
	}
	if slots[2].Buttons["zz"] {
		t.Error("the CPU teammate (slot 2) got the human's input")
	}
}

func TestSlotInputs_ATagHumanSideDrivesTheLeaderOnTheFieldAfterASwitch(t *testing.T) {
	f := teamMatchFlow(t, [2]Team{tag2, singleTeam}, true)
	tickUntil(t, f, 2000, inFight(f))
	knockOut(f, 0)
	tickUntil(t, f, 600, func() bool { return f.Match.Controlled(0) == 2 })
	if !f.Match.Standby(0) {
		t.Fatal("slot 0 is not on standby after the switch")
	}
	slots := f.slotInputs([2]input.TickInput{humanInput("zz"), {}})
	if !slots[2].Buttons["zz"] {
		t.Error("the new leader (slot 2) did not get the human's input")
	}
	if slots[0].Buttons["zz"] {
		t.Error("the standby member (slot 0) got the human's input")
	}
}

func TestCueSheet_FollowsTheTurnsMemberThatEnteredAndASimulSlotIsItsOwn(t *testing.T) {
	f := teamMatchFlow(t, [2]Team{turns2, simul2}, false)
	m := f.Match
	if got := f.CueSheet(Cue{Slot: 0}); got != 0 || f.cueFighter(Cue{Slot: 0}) != m.Member(0) {
		t.Fatalf("before the entry the cue of slot 0 is of sheet %d, want the first member's 0", got)
	}
	tickUntil(t, f, 2000, inFight(f))
	knockOut(f, 0)
	tickUntil(t, f, 3000, func() bool { return m.RoundEnded() })
	if err := m.NextRound(); err != nil {
		t.Fatal(err)
	}
	if got := f.CueSheet(Cue{Slot: 0}); got != 2 || f.cueFighter(Cue{Slot: 0}) != m.Member(2) || m.Member(2) == m.Member(0) {
		t.Errorf("after the entry the cue of slot 0 is of sheet %d, want the second member's 2", got)
	}
	if got := f.CueSheet(Cue{Slot: 3}); got != 3 || f.cueFighter(Cue{Slot: 3}) != m.Member(3) {
		t.Errorf("the cue of the Simul slot 3 is of sheet %d, want its own member 3", got)
	}
}

func TestOnField_SimulHasItsFourFightersAndTurnsOnePerSide(t *testing.T) {
	simul := teamMatchFlow(t, [2]Team{simul2, simul2}, false).Match
	turns := teamMatchFlow(t, [2]Team{turns2, turns2}, false).Match
	for slot := range match.MaxPlayers {
		if want := slot < 4; simul.OnField(slot) != want {
			t.Errorf("Simul: slot %d on the field = %v, want %v", slot, simul.OnField(slot), want)
		}
		if want := slot < 2; turns.OnField(slot) != want {
			t.Errorf("Turns: slot %d on the field = %v, want %v", slot, turns.OnField(slot), want)
		}
	}
}

func TestNewTeamMatch_ANilMemberIsRefusedByName(t *testing.T) {
	f := teamMatchFlow(t, [2]Team{simul2, singleTeam}, true)
	sides := [2]TeamSide{{Team: simul2, Fighters: []*Fighter{f.Match.members[0][0], nil}}, {Team: singleTeam, Fighters: f.Match.members[1]}}
	_, err := NewTeamMatch(sides, wideStage(), f.Match.Setup)
	if err == nil || err.Error() != "side 1: member 2 has no fighter" {
		t.Errorf("error = %v, want %q", err, "side 1: member 2 has no fighter")
	}
}

// char.go:7743-7758 puts no bound on a start: a partner 25 behind the leader
// starts at +-95 on a stage bounded at +-80, where the first tick's bounds move
// it in.
func TestNewTeamMatch_APartnerStartsWhereTheStageSaysEvenPastTheBounds(t *testing.T) {
	f := teamMatchFlow(t, [2]Team{simul2, simul2}, false)
	narrow := &stage.Stage{StageBoundaries: stage.StageBoundaries{Left: -80, Right: 80}, PlayerStarts: defaultStarts()}
	sides := [2]TeamSide{{Team: simul2, Fighters: f.Match.members[0]}, {Team: simul2, Fighters: f.Match.members[1]}}
	m, err := NewTeamMatch(sides, narrow, f.Match.Setup)
	if err != nil {
		t.Fatal(err)
	}
	for slot, want := range map[int]float64{0: -70, 1: 70, 2: -95, 3: 95} {
		if got := m.FighterState(slot).Position.X; got != want {
			t.Errorf("slot %d starts at x %v, want %v", slot, got, want)
		}
	}
}

func TestKindFor_ChoosesTheCommonDataOfTheSideAndTheOpponent(t *testing.T) {
	cases := []struct {
		name  string
		teams [2]Team
		want  [2]programKind
	}{
		{"plain", [2]Team{singleTeam, simul2}, [2]programKind{plainProgram, plainProgram}},
		{"tag", [2]Team{tag2, singleTeam}, [2]programKind{tagProgram, plainProgram}},
		{"turns", [2]Team{singleTeam, turns2}, [2]programKind{turnsProgram, turnsProgram}},
		{"tag against turns", [2]Team{tag2, turns2}, [2]programKind{tagProgram, turnsProgram}},
	}
	for _, c := range cases {
		for side := range 2 {
			if got := kindFor(c.teams, side); got != c.want[side] {
				t.Errorf("%s: side %d kind = %v, want %v", c.name, side, got, c.want[side])
			}
		}
	}
}

// char.go:10310-10312, 12863-12866: a Tag partner waiting out of the fight is
// not followed, a teammate on the field is, whatever its slot.
func TestTeamMatch_TheCameraFollowsTheHighestFighterOnTheField(t *testing.T) {
	f := teamMatchFlow(t, [2]Team{tag2, simul2}, true)
	tickUntil(t, f, 2000, inFight(f))
	m := f.Match
	waiting := 0
	if !m.Standby(0) {
		waiting = 2
	}
	m.cam = NewStageCamera(verticalStage(nil, 0, -150, 0), 50, 1, 320)
	m.camState = m.cam.Start(CameraState{})
	for slot := range match.MaxPlayers {
		setY(m, slot, 0)
	}
	setY(m, waiting, 200)
	m.runtime(waiting).Context.MoveCamera = [2]bool{true, true}
	setY(m, 3, 50)

	m.followCamera()

	// highest -50: target -10, free -1.5, -2.775, -3.85875.
	if got := m.CameraY(); !near(got, -3.85875) {
		t.Fatalf("camera y = %v, want -3.85875 (the partner of slot 3 at 50, not the waiting one at 200)", got)
	}
}

// flow.go: the KO slow motion holds frames where nothing steps, but Ikemen
// GO's camera acts on every displayed frame (system.go:2950, 4174): the held
// frame moves the camera, in a team match too, and the tick count stays.
func TestFlow_AHeldSlowMotionFrameMovesTheCameraButNothingElse(t *testing.T) {
	f := teamMatchFlow(t, [2]Team{simul2, simul2}, true)
	tickUntil(t, f, 2000, inFight(f))
	m := f.Match
	m.cam = NewStageCamera(verticalStage(nil, 0, -150, 0), 50, 1, 320)
	m.camState = m.cam.Start(CameraState{})
	setY(m, 0, 100)
	m.heldFrames = 3 // the last tick took four frames
	ticks, before := m.Ticks(), m.CameraY()

	f.Tick([2]input.TickInput{})

	if m.Ticks() != ticks {
		t.Fatalf("the held frame stepped the match: tick %d, was %d", m.Ticks(), ticks)
	}
	if got := m.CameraY(); got == before {
		t.Fatalf("camera y after a held frame = %v, want it to move from %v", got, before)
	}
}

// The picture of a tick is that of its last frame, when Ikemen GO's match time moves on (v1.0.0, system.go:3190).
func TestFlow_ATickEndsOnTheLastOfItsFrames(t *testing.T) {
	f := teamMatchFlow(t, [2]Team{simul2, simul2}, true)
	tickUntil(t, f, 2000, inFight(f))
	f.Match.heldFrames = 2 // the last tick took three frames
	var ends []bool
	for range 3 {
		ends = append(ends, f.ReplayTickEnds())
		f.Tick([2]input.TickInput{})
	}
	if want := []bool{false, false, true}; !slices.Equal(ends, want) {
		t.Errorf("the tick ends %v, want %v", ends, want)
	}
}
