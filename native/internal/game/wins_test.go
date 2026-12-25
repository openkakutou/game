package game

import (
	"testing"

	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/lifebar/view"
)

func attrOf(t *testing.T, text string) int32 {
	t.Helper()
	a, err := evaluator.ParseAttr(text, true)
	if err != nil {
		t.Fatal(err)
	}
	return a
}

// lifeSet, char.go:8968-8992.
func TestKOWinType_FollowsWhatTookTheLastLife(t *testing.T) {
	hit := func(attr string, by int) evaluator.Context {
		return evaluator.Context{MoveType: 'H', GetHit: evaluator.GetHit{Active: true, Attr: attrOf(t, attr), StrikerSlot: by}}
	}
	guarded := hit("S, HA", 0)
	guarded.GetHit.Guarded = true
	inStatesOf := func(owner int) evaluator.Context {
		return evaluator.Context{MoveType: 'I', InOpponentStates: true, StateOwner: owner}
	}
	for _, c := range []struct {
		name string
		slot int
		ctx  evaluator.Context
		want view.WinType
	}{
		{"a normal move", 1, hit("S, NA", 0), view.WinNormal},
		{"a special move", 1, hit("S, SP", 0), view.WinSpecial},
		{"a hyper move", 1, hit("S, HA", 0), view.WinHyper},
		{"a normal throw", 1, hit("S, NT", 0), view.WinThrow},
		{"a special throw is a special", 1, hit("S, ST", 0), view.WinSpecial},
		{"a guarded hyper", 1, guarded, view.WinCheese},
		{"its own states, not hit", 1, evaluator.Context{MoveType: 'I'}, view.WinSuicide},
		{"its own hit", 1, hit("S, HA", 1), view.WinSuicide},
		{"player 1's own hit", 0, hit("S, NA", 0), view.WinSuicide},
		{"player 1, no hit known", 0, evaluator.Context{MoveType: 'H'}, view.WinNormal},
		{"its partner's hit", 1, hit("S, HA", 3), view.WinTeammate},
		{"its partner's states", 1, inStatesOf(3), view.WinTeammate},
		{"the winner's states, not hit: unchanged", 1, inStatesOf(0), view.WinHyper},
	} {
		if got := koWinType(c.slot, &c.ctx, view.WinHyper); got != c.want {
			t.Errorf("%s: %v, want %v", c.name, got, c.want)
		}
	}
}

// setLife gives slot life, in the state and its state machine.
func setLife(f *Flow, slot, life int) {
	f.Match.fighterState(slot).Health = life
	f.Match.runtime(slot).Context.Health = life
}

// checkPerfect and checkClutch (system.go:3555-3580): no member of the winning
// side has lost life; else none has more than clutch.threshold (25 here) percent.
func TestRoundWin_PerfectAndClutchLookAtEveryWinner(t *testing.T) {
	for _, c := range []struct {
		name            string
		teams           []Team
		lives           map[int]int
		perfect, clutch bool
	}{
		{"full life", nil, nil, true, false},
		{"a point lost", nil, map[int]int{0: 999}, false, false},
		{"just over the threshold", nil, map[int]int{0: 251}, false, false},
		{"at the threshold", nil, map[int]int{0: 250}, false, true},
		{"team at full life", []Team{simul2, singleTeam}, nil, true, false},
		{"a hurt partner", []Team{simul2, singleTeam}, map[int]int{2: 999}, false, false},
		{"one low, the partner not", []Team{simul2, singleTeam}, map[int]int{0: 100}, false, false},
		{"both low", []Team{simul2, singleTeam}, map[int]int{0: 100, 2: 200}, false, true},
	} {
		t.Run(c.name, func(t *testing.T) {
			f := callsFlow(t, Setup{Rounds: 1}, c.teams...)
			toFight(t, f)
			for slot, life := range c.lives {
				setLife(f, slot, life)
			}
			knockOut(f, 1)
			decide(t, f)
			var st view.State
			f.FillCalls(&st)
			if st.RoundWin.Perfect != c.perfect || st.RoundWin.Clutch != c.clutch {
				t.Errorf("round win %+v, want perfect %v clutch %v", st.RoundWin, c.perfect, c.clutch)
			}
			tickUntil(t, f, 1000, f.Match.posing)
			if got := f.Match.WinsShown(0); len(got) != 1 || got[0] != st.RoundWin {
				t.Errorf("win icons %+v, want the round's win %+v", got, st.RoundWin)
			}
		})
	}
}

// Ikemen GO keeps the first answer of a KO (SetPerfect and SetClutch change a
// plain type alone, fightscreen.go:54-64): a winner hit in the ticks after it
// has still won a perfect.
func TestRoundWin_APerfectStaysOneWhenTheWinnerIsHitAfterTheKO(t *testing.T) {
	f := callsFlow(t, Setup{Rounds: 1})
	toFight(t, f)
	knockOut(f, 1)
	decide(t, f)
	setLife(f, 0, 500)
	tickUntil(t, f, 1000, f.Match.posing)
	if got := f.Match.WinsShown(0); len(got) != 1 || !got[0].Perfect {
		t.Errorf("win icons %+v, want a perfect", got)
	}
}

// The real moves of Kung Fu Man on a rival with one point of life left.
func TestRoundWin_KungFuMansMovesGiveTheirType(t *testing.T) {
	dir := func(right, down bool, buttons ...string) input.TickInput {
		in := input.TickInput{Right: right, Down: down, Buttons: map[string]bool{}}
		for _, b := range buttons {
			in.Buttons[b] = true
		}
		return in
	}
	palm := []input.TickInput{dir(false, true), dir(false, true), dir(true, true), dir(true, true), dir(true, false), dir(true, false, "x")}
	for _, c := range []struct {
		name  string
		moves []input.TickInput
		want  view.WinType
	}{
		{"punch", []input.TickInput{dir(false, false, "x")}, view.WinNormal},
		{"kung fu palm", palm, view.WinSpecial},
		{"throw", []input.TickInput{dir(true, false, "y")}, view.WinThrow},
	} {
		for _, teams := range [][]Team{nil, {simul2, singleTeam}} {
			t.Run(c.name, func(t *testing.T) {
				f := callsFlow(t, Setup{Rounds: 1, MateAILevel: 0}, teams...)
				toFight(t, f)
				for range 200 {
					if f.Match.FighterState(1).Position.X-f.Match.FighterState(0).Position.X < 34 {
						break
					}
					f.Tick([2]input.TickInput{dir(true, false), {}})
				}
				for range 10 {
					f.Tick([2]input.TickInput{})
				}
				setLife(f, 1, 1)
				for _, in := range c.moves {
					f.Tick([2]input.TickInput{in, {}})
				}
				decide(t, f)
				var st view.State
				f.FillCalls(&st)
				if st.RoundWin != (view.Win{Type: c.want, Perfect: true}) {
					t.Errorf("won with %+v, want type %v, perfect (life %d, state %d)", st.RoundWin, c.want, f.Match.FighterState(1).Health, f.Match.FighterState(1).StateNo)
				}
			})
		}
	}
}
