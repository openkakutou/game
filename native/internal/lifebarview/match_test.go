package lifebarview

import (
	"slices"
	"testing"

	"github.com/openkakutou/engine/v2/match"
	"github.com/openkakutou/engine/v2/round"
	"github.com/openkakutou/game/native/internal/game"
	"github.com/openkakutou/game/native/internal/mode"
	"github.com/openkakutou/lifebar"
)

// The life bar's fill is the fighter's life over its maximum, clamped to
// [0, 1]; a maximum of 0 or below draws an empty bar instead of dividing by 0.
func TestLifeFraction_ClampsAndGuardsTheMaximum(t *testing.T) {
	for _, c := range []struct {
		name          string
		life, lifeMax int
		want          float64
	}{
		{"half", 500, 1000, 0.5},
		{"below zero", -30, 1000, 0},
		{"above the maximum", 1200, 1000, 1},
		{"maximum of zero", 500, 0, 0},
		{"negative maximum", 500, -10, 0},
	} {
		if got := LifeFraction(c.life, c.lifeMax); got != c.want {
			t.Errorf("%s: LifeFraction(%d, %d) = %v, want %v", c.name, c.life, c.lifeMax, got, c.want)
		}
	}
}

// Each win type shows its own [WinIcon] element; a type the lifebar has no
// element for falls back to the normal win icon.
func TestWinIcon_PicksTheElementOfEachWinType(t *testing.T) {
	icon := func(n int) lifebar.Element { return lifebar.Element{HasAnim: true, Anim: n} }
	icons := lifebar.WinIcons{
		Normal: icon(1), Special: icon(2), Hyper: icon(3), Cheese: icon(4),
		Time: icon(5), Throw: icon(6), Suicide: icon(7),
	}
	for _, c := range []struct {
		t    game.WinType
		want lifebar.Element
	}{
		{game.WinNormal, icons.Normal},
		{game.WinSpecial, icons.Special},
		{game.WinHyper, icons.Hyper},
		{game.WinCheese, icons.Cheese},
		{game.WinTime, icons.Time},
		{game.WinThrow, icons.Throw},
		{game.WinSuicide, icons.Suicide},
		{game.WinType(99), icons.Normal},
	} {
		if got := winIcon(icons, c.t); got != c.want {
			t.Errorf("winIcon(%d) = %+v, want %+v", c.t, got, c.want)
		}
	}
}

// The win call's names are the winning team's; a round without a winner
// (draw, double KO, still running) or a side out of range gives none.
func TestWinnerNames_NamesOnlyARealWinner(t *testing.T) {
	m := turnsMatch(t, 3).Match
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
		got := winnerNames(m, c.r, nil)
		if !slices.Equal(got, c.want) {
			t.Errorf("%s: winnerNames = %q, want %q", c.name, got, c.want)
		}
	}
}

// The winning side's names are those of the fighters on the field, leader
// first: a Turns side only the member in, a Simul side the leader then the
// partner; a fighter without a character adds none.
func TestWinnerNames_ListsTheWinningSidesFightersOnTheField(t *testing.T) {
	won := round.RoundResult{Outcome: round.OutcomeKO, Winner: match.SideP1}
	turns := turnsMatch(t, 3).Match
	if got := winnerNames(turns, won, nil); !slices.Equal(got, []string{"Ken"}) {
		t.Errorf("Turns winner = %q, want only the member in, Ken", got)
	}
	simul := teamOfTwoMatch(t, game.Team{Mode: mode.TeamSimul, Size: 2}, game.LoadFighter, 3).Match
	if got := winnerNames(simul, won, nil); !slices.Equal(got, []string{"Ken", "Kai"}) {
		t.Errorf("Simul winner = %q, want the leader then the partner", got)
	}
	simul.Fighter(game.SlotOf(0, 1)).Char = nil
	if got := winnerNames(simul, won, nil); !slices.Equal(got, []string{"Ken"}) {
		t.Errorf("Simul winner whose partner has no character = %q, want Ken alone", got)
	}
}

// The power bar fills against the fighter's own PowerMax: a 5000-power
// character at 3000 is 60% full, not full (engine v2.77.3).
func TestPowerLevel_FillsAgainstTheFightersPowerMax(t *testing.T) {
	for _, c := range []struct {
		p    PowerLevel
		want float64
	}{
		{PowerLevel{Value: 3000, Max: 5000}, 0.6},
		{PowerLevel{Value: 3000, Max: 3000}, 1},
		{PowerLevel{Value: 1500, Max: 1000}, 1},
		{PowerLevel{Value: 0, Max: 0}, 0},
	} {
		if got := c.p.Fraction(); got != c.want {
			t.Errorf("%+v.Fraction() = %v, want %v", c.p, got, c.want)
		}
	}
}

// With levelbars the bar shows the power within its level, and the top level
// is full at the max: 1000 of 3000 has just filled level 1, so it reads empty.
func TestPowerLevel_LevelFractionFillsWithinTheLevelReached(t *testing.T) {
	for _, c := range []struct {
		p    PowerLevel
		want float32
	}{
		{PowerLevel{Value: 0, Max: 3000}, 0},
		{PowerLevel{Value: 500, Max: 3000}, 0.5},
		{PowerLevel{Value: 1000, Max: 3000}, 0},
		{PowerLevel{Value: 2250, Max: 3000}, 0.25},
		{PowerLevel{Value: 3000, Max: 3000}, 1},
		{PowerLevel{Value: 9000, Max: 3000}, 1},
		{PowerLevel{Value: 0, Max: 0}, 0},
	} {
		if got := c.p.LevelFraction(); got != c.want {
			t.Errorf("%+v.LevelFraction() = %v, want %v", c.p, got, c.want)
		}
	}
}

func TestCallText_PutsTheRoundNumber(t *testing.T) {
	if got := callText("Round %i", 3, nil); got != "Round 3" {
		t.Errorf("got %q", got)
	}
	if got := callText("%s Wins", 3, []string{"Kung Fu Man"}); got != "Kung Fu Man Wins" {
		t.Errorf("got %q", got)
	}
	// Each %s takes the next name; with none left it is empty.
	if got := callText("%s & %s & %s", 3, []string{"Ken", "Kai"}); got != "Ken & Kai & " {
		t.Errorf("got %q", got)
	}
	if got := callText("%s & %s", 3, []string{"Ken", "Kai"}); got != "Ken & Kai" {
		t.Errorf("two names: got %q", got)
	}
}

func TestAtRatio_PicksTheBarsVariants(t *testing.T) {
	b := lifebar.Bar{Front: lifebar.Element{Anim: 1}, FrontVariants: []lifebar.Variant{{From: 29, Element: lifebar.Element{Anim: 2}}}}
	if got := atRatio(b, lifeRatio(seat{health: 290, lifeMax: 1000})).Front.Anim; got != 2 {
		t.Errorf("at 290/1000: front anim %d, want 2", got)
	}
	if got := atRatio(b, lifeRatio(seat{health: 289, lifeMax: 1000})).Front.Anim; got != 1 {
		t.Errorf("at 289/1000: front anim %d, want 1", got)
	}
	if got := atRatio(b, lifeRatio(seat{health: 290})).Front.Anim; got != 1 {
		t.Errorf("without a max life: front anim %d, want 1", got)
	}
}

func TestAtPower_PicksTheBarsVariants(t *testing.T) {
	b := lifebar.Bar{Front: lifebar.Element{Anim: 1}, FrontVariants: []lifebar.Variant{{From: 1000, Element: lifebar.Element{Anim: 2}}, {Max: true, Element: lifebar.Element{Anim: 3}}}}
	if got := atPower(b, 1500, 3000).Front.Anim; got != 2 {
		t.Errorf("at 1500: front anim %d, want 2", got)
	}
	if got := atPower(b, 999, 3000).Front.Anim; got != 1 {
		t.Errorf("at 999: front anim %d, want 1", got)
	}
	if got := atPower(b, 3000, 3000).Front.Anim; got != 3 {
		t.Errorf("at max: front anim %d, want 3", got)
	}
}
