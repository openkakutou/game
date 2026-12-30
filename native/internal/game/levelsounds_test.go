package game

import (
	"slices"
	"testing"

	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/engine/v2/match"
	"github.com/openkakutou/engine/v2/round"
	"github.com/openkakutou/game/native/internal/mode"
	sharedlifebar "github.com/openkakutou/lifebar"
)

// levelLifebar sounds the levels of the bar of slot s with the group 20+s, and the full bar with 30+s.
func levelLifebar() *sharedlifebar.Lifebar {
	bars := make([]sharedlifebar.PowerBar, 4)
	for slot := range bars {
		for level := range bars[slot].LevelSnd {
			bars[slot].LevelSnd[level] = sharedlifebar.SoundRef{Group: 20 + slot, Number: level + 1}
		}
		bars[slot].LevelMaxSnd = sharedlifebar.SoundRef{Group: 30 + slot}
	}
	return &sharedlifebar.Lifebar{Power: [2]sharedlifebar.PowerBar{bars[0], bars[1]}, Simul: sharedlifebar.TeamLayout{Power: bars}}
}

// levelCues are the lifebar's sounds, group and sample, once each fighter of powers has that power.
func levelCues(t *testing.T, m *Match, sounds *LevelSounds, powers map[int]int) [][2]int {
	t.Helper()
	for slot, power := range powers {
		m.fighterState(slot).Power = power
	}
	m.DrainCues(nil)
	sounds.Step(m, levelLifebar())
	var got [][2]int
	for _, c := range m.DrainCues(nil) {
		if c.Lifebar {
			got = append(got, [2]int{c.Group, c.Sample})
		}
	}
	return got
}

func steppedTwice(t *testing.T, m *Match) *Match {
	t.Helper()
	for range 2 {
		if err := m.Step([2]input.TickInput{}); err != nil {
			t.Fatal(err)
		}
	}
	return m
}

func TestLevelSounds_AreThoseOfTheBarThatReachesALevel(t *testing.T) {
	a, b := kfmPair(t)
	m, err := NewMatch(a, b, wideStage(), Setup{Rounds: 1})
	if err != nil {
		t.Fatal(err)
	}
	steppedTwice(t, m)
	var sounds LevelSounds
	flags := &m.runtimes[1].Context.Asserted
	for _, step := range []struct {
		name  string
		power map[int]int
		flag  string
		want  [][2]int
	}{
		{"the first tick of the match", map[int]int{0: 900, 1: 1900}, "", nil},
		{"both", map[int]int{0: 1000, 1: 2100}, "", [][2]int{{20, 1}, {21, 2}}},
		{"no change", nil, "", nil},
		{"full", map[int]int{1: m.PowerMaxOf(1)}, "", [][2]int{{31, 0}}},
		{"all the bars hidden", map[int]int{0: 2000}, "nobardisplay", nil},
		{"shown again, the level already reached", nil, "", nil},
		{"spent", map[int]int{0: 0, 1: 0}, "", nil},
		{"the bar of the second hidden", map[int]int{0: 1000, 1: 1000}, "nopowerbardisplay", [][2]int{{20, 1}}},
	} {
		if step.flag != "" {
			flags.Set(step.flag, true)
		}
		if got := levelCues(t, m, &sounds, step.power); !slices.Equal(got, step.want) {
			t.Errorf("%s: %v, want %v", step.name, got, step.want)
		}
		if step.flag != "" {
			flags.Set(step.flag, false)
		}
	}
}

// The power a match starts with is not a level reached.
func TestLevelSounds_AreSilentOnTheFirstTickOfAMatch(t *testing.T) {
	a, b := kfmPair(t)
	m, err := NewMatch(a, b, wideStage(), Setup{Rounds: 1, Start: [2]StartValues{{Power: 1500}}})
	if err != nil {
		t.Fatal(err)
	}
	var sounds LevelSounds
	for tick := range 2 {
		if err := m.Step([2]input.TickInput{}); err != nil {
			t.Fatal(err)
		}
		if got := levelCues(t, m, &sounds, nil); got != nil {
			t.Errorf("tick %d: %v, want none", tick+1, got)
		}
	}
}

// v1.0.0, sys.matchTime goes on from round to round, but where a member of a Turns side gives way to the next.
func TestLevelSounds_OnTheFirstTickOfARoundAreSilentOnlyForANewMember(t *testing.T) {
	for name, c := range map[string]struct {
		second mode.TeamMode
		want   [][2]int
	}{
		"the same fighters": {simul2.Mode, [][2]int{{20, 1}, {22, 1}}},
		"a new member":      {turns2.Mode, nil},
	} {
		a, b := kfmPair(t)
		d, e := kfmPair(t)
		m, err := NewTeamMatch([2]TeamSide{{Team: simul2, Fighters: []*Fighter{a, b}}, {Team: Team{Mode: c.second, Size: 2}, Fighters: []*Fighter{d, e}}}, wideStage(), Setup{Rounds: 3})
		if err != nil {
			t.Fatal(err)
		}
		steppedTwice(t, m)
		var sounds LevelSounds
		levelCues(t, m, &sounds, map[int]int{0: 900})
		m.team.Decided = round.RoundResult{Outcome: round.OutcomeKO, Winner: match.SideP1}
		if err := m.NextRound(); err != nil {
			t.Fatal(err)
		}
		if err := m.Step([2]input.TickInput{}); err != nil {
			t.Fatal(err)
		}
		if got := levelCues(t, m, &sounds, map[int]int{0: 1000}); !slices.Equal(got, c.want) {
			t.Errorf("%s: %v, want %v", name, got, c.want)
		}
	}
}

func TestLevelSounds_AllocateNothing(t *testing.T) {
	a, b := kfmPair(t)
	m, err := NewMatch(a, b, wideStage(), Setup{Rounds: 1})
	if err != nil {
		t.Fatal(err)
	}
	steppedTwice(t, m)
	var sounds LevelSounds
	lb := levelLifebar()
	if got := testing.AllocsPerRun(100, func() { sounds.Step(m, lb) }); got != 0 {
		t.Errorf("%v allocations a tick, want none", got)
	}
}

// Each member of a team that shares its power sounds it, on its own bar.
func TestLevelSounds_OfATeamThatSharesItsPower(t *testing.T) {
	a, b := kfmPair(t)
	c, d := kfmPair(t)
	m, err := NewTeamMatch([2]TeamSide{{Team: simul2, Fighters: []*Fighter{a, b}}, {Team: simul2, Fighters: []*Fighter{c, d}}}, wideStage(), Setup{Rounds: 1})
	if err != nil {
		t.Fatal(err)
	}
	steppedTwice(t, m)
	if !m.PowerShared() {
		t.Fatal("the team does not share its power")
	}
	var sounds LevelSounds
	levelCues(t, m, &sounds, nil)
	if got, want := levelCues(t, m, &sounds, map[int]int{0: 1000}), [][2]int{{20, 1}, {22, 1}}; !slices.Equal(got, want) {
		t.Errorf("%v, want %v", got, want)
	}
}

func TestFlow_PlaysTheSoundsOfTheLevels(t *testing.T) {
	f := callsFlow(t, Setup{Rounds: 1})
	for slot := range 2 {
		f.Lifebar.Power[slot] = levelLifebar().Power[slot]
	}
	tickUntil(t, f, 1000, inFight(f))
	f.Match.DrainCues(nil)
	f.Match.runtime(1).Context.Power = 1000
	f.Match.fighterState(1).Power = 1000
	f.Tick([2]input.TickInput{})
	for _, c := range f.Match.DrainCues(nil) {
		if c.Lifebar && c.Group == 21 && c.Sample == 1 {
			return
		}
	}
	t.Error("no sound for the first level")
}
