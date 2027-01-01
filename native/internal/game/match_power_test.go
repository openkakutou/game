package game

import (
	"strconv"
	"strings"
	"testing"

	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/engine/v2/match"
	"github.com/openkakutou/engine/v2/round"
)

func withPower(t *testing.T, f *Fighter, power int) *Fighter {
	t.Helper()
	c, err := evaluator.ParseConstants(strings.NewReader("[Data]\npower = " + strconv.Itoa(power) + "\n"))
	if err != nil {
		t.Fatal(err)
	}
	g := *f
	g.Program.Constants = c
	return &g
}

// char.go:4148 powerMax is the character's [Data] power (3000 unset); the
// power bars fill against it.
func TestMatch_EachFighterHasItsOwnPowerMax(t *testing.T) {
	a, b := loadPair(t)
	m, err := NewMatch(withPower(t, a, 5000), b, closeStage(), Setup{Rounds: 1})
	if err != nil {
		t.Fatal(err)
	}
	if got := [2]int{m.PowerMaxOf(0), m.PowerMaxOf(1)}; got != [2]int{5000, 3000} {
		t.Errorf("PowerMaxOf = %v, want [5000 3000]", got)
	}
}

// system.go:4426-4432: -maxpowermode starts each fighter at its powerMax,
// and -p<n>.power is clamped to it.
func TestMatch_StartPowerIsCappedAtTheFightersPowerMax(t *testing.T) {
	a, b := loadPair(t)
	m, err := NewMatch(withPower(t, a, 5000), withPower(t, b, 1000), closeStage(), Setup{Rounds: 1, MaxPowerMode: true})
	if err != nil {
		t.Fatal(err)
	}
	if m.State.Fighters[0].Power != 5000 || m.State.Fighters[1].Power != 1000 {
		t.Errorf("max power mode: power = %d, %d; want 5000, 1000", m.State.Fighters[0].Power, m.State.Fighters[1].Power)
	}
	m, err = NewMatch(withPower(t, a, 5000), withPower(t, b, 1000), closeStage(), Setup{Rounds: 1, Start: [2]StartValues{{Power: 4000}, {Power: 4000}}})
	if err != nil {
		t.Fatal(err)
	}
	if m.State.Fighters[0].Power != 4000 || m.State.Fighters[1].Power != 1000 {
		t.Errorf("-p<n>.power 4000: power = %d, %d; want 4000, 1000 (clamped)", m.State.Fighters[0].Power, m.State.Fighters[1].Power)
	}
}

// -p<n>.power takes any power: the character's powerMax caps it later.
func TestQuickVersusFrom_StartPowerAboveTheDefaultCapIsAccepted(t *testing.T) {
	q, _, _, err := QuickVersusFrom(ParseArgs([]string{"kfm", "kfm", "-p1.power", "4000"}))
	if err != nil || q.Start[0].Power != 4000 {
		t.Errorf("-p1.power 4000: power %d, err %v; want 4000, none", q.Start[0].Power, err)
	}
}

// v1.0.0, char.go:8796-8807 (setPower): in the max power mode a power that is
// spent is full again at once, in every round, after a training reset, and for
// every member of a team.
func TestMatch_MaxPowerModeKeepsThePowerFull(t *testing.T) {
	const spends = `
[Statedef -2]
[State -2, spend]
type = PowerAdd
trigger1 = 1
value = -500
`
	load := func() *Fighter { return kfmWith(t, "", spends) }
	stepped := func(m *Match, when string) {
		t.Helper()
		for range 5 {
			if err := m.Step([2]input.TickInput{}); err != nil {
				t.Fatal(err)
			}
		}
		for slot := range match.MaxPlayers {
			if m.Present(slot) && m.FighterState(slot).Power != m.PowerMaxOf(slot) {
				t.Errorf("%s: slot %d has %d, want its cap %d", when, slot, m.FighterState(slot).Power, m.PowerMaxOf(slot))
			}
		}
	}
	for name, training := range map[string]bool{"versus": false, "training": true} {
		m, err := NewMatch(load(), load(), wideStage(), Setup{Rounds: 3, MaxPowerMode: true, Training: training})
		if err != nil {
			t.Fatal(err)
		}
		stepped(m, name)
		if err := m.ResetPositions(); err != nil {
			t.Fatal(err)
		}
		stepped(m, name+" after a reset")
		if training {
			continue
		}
		if err := m.NextRound(); err != nil {
			t.Fatal(err)
		}
		stepped(m, name+", round 2")
	}
	sides := [2]TeamSide{{Team: simul2, Fighters: []*Fighter{load(), load()}}, {Team: turns2, Fighters: []*Fighter{load(), load()}}}
	m, err := NewTeamMatch(sides, wideStage(), Setup{Rounds: 3, MaxPowerMode: true})
	if err != nil {
		t.Fatal(err)
	}
	stepped(m, "team")
	m.team.Decided = round.RoundResult{Outcome: round.OutcomeKO, Winner: match.SideP1}
	if err := m.NextRound(); err != nil {
		t.Fatal(err)
	}
	stepped(m, "team, the next member")
}

// The members of a team share the power their first one starts with.
func TestTeamMatch_StartPowerIsTheTeams(t *testing.T) {
	a, b := kfmPair(t)
	c, d := kfmPair(t)
	sides := [2]TeamSide{{Team: simul2, Fighters: []*Fighter{a, b}}, {Team: simul2, Fighters: []*Fighter{c, d}}}
	m, err := NewTeamMatch(sides, wideStage(), Setup{Rounds: 1, Start: [2]StartValues{{Power: 1500}}})
	if err != nil {
		t.Fatal(err)
	}
	if err := m.Step([2]input.TickInput{}); err != nil {
		t.Fatal(err)
	}
	if got := [2]int{m.FighterState(0).Power, m.FighterState(2).Power}; got != [2]int{1500, 1500} {
		t.Errorf("power = %v, want 1500 for both members", got)
	}
}

// fightscreen.go:1000: the power bar fills against the powerMax the character has now. The character runs
// ModifyPlayer powermax in its own states (bytecode.go:14603-14640).
func TestMatch_PowerMaxOfIsTheMaxNow(t *testing.T) {
	const raises = `
[Statedef -2]
[State -2, raise]
type = ModifyPlayer
trigger1 = 1
powermax = 5000
`
	m, err := NewMatch(kfmWith(t, "", raises), kfmWith(t, "", ""), wideStage(), Setup{Rounds: 1})
	if err != nil {
		t.Fatal(err)
	}
	stepN(t, m, 2)
	if got := m.PowerMaxOf(0); got != 5000 {
		t.Errorf("PowerMaxOf(0) = %d, want the 5000 ModifyPlayer gave it", got)
	}
	if got := m.PowerMaxOf(1); got != 3000 {
		t.Errorf("PowerMaxOf(1) of a fighter that changed nothing = %d, want 3000", got)
	}
}
