package game

import (
	"os"
	"testing"

	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/engine/v2/match"
	"github.com/openkakutou/engine/v2/round"
	"github.com/openkakutou/game/native/internal/testchar"
)

func v1KfmPair(t *testing.T, palettes [2]int) (*Fighter, *Fighter) {
	t.Helper()
	fsys := testchar.V1Kfm(t, reference)
	var pair [2]*Fighter
	for i := range pair {
		fighter, err := LoadFighter(fsys, testchar.Def, "common")
		if err != nil {
			t.Fatal(err)
		}
		fighter.PaletteNo = palettes[i]
		pair[i] = fighter
	}
	return pair[0], pair[1]
}

func remapsOf(m *Match, slot int) evaluator.PalRemaps { return m.FighterRemaps(slot) }

// The fixture is an SFF v1 character; the reference kfm is an SFF v2 one.
func TestLoadFighter_KnowsAnSFFV1SheetFromAV2One(t *testing.T) {
	v1, _ := v1KfmPair(t, [2]int{1, 1})
	v2, err := LoadFighter(os.DirFS(reference), "chars/kfm/kfm.def", "common")
	if err != nil {
		t.Fatal(err)
	}
	if !v1.SheetV1 || v2.SheetV1 {
		t.Errorf("SheetV1 = %v for the SFF v1 character and %v for the SFF v2 one, want true and false", v1.SheetV1, v2.SheetV1)
	}
}

// system.go:2572-2575: the first round of an SFF v1 character starts with its
// first palette remapped to the selected one.
func TestMatch_AnSFFV1FighterStartsWithItsFirstPaletteRemappedToTheSelectedOne(t *testing.T) {
	p1, p2 := v1KfmPair(t, [2]int{2, 1})
	m, err := NewMatch(p1, p2, wideStage(), Setup{Rounds: 3})
	if err != nil {
		t.Fatal(err)
	}
	want := [2]evaluator.PalRemaps{
		{{Source: [2]int{1, 1}, Dest: [2]int{1, 2}}},
		{{Source: [2]int{1, 1}, Dest: [2]int{1, 1}}},
	}
	for slot := range 2 {
		if got := remapsOf(m, slot); !equalRemaps(got, want[slot]) {
			t.Errorf("slot %d remaps = %v, want %v", slot, got, want[slot])
		}
	}
}

func TestMatch_AnSFFV2FighterStartsWithNoRemap(t *testing.T) {
	p1, p2 := kfmPair(t)
	m, err := NewMatch(p1, p2, wideStage(), Setup{Rounds: 3})
	if err != nil {
		t.Fatal(err)
	}
	if got := remapsOf(m, 0); len(got) != 0 {
		t.Errorf("remaps = %v, want none", got)
	}
}

// char.go:4056-4062: a new round keeps the remaps a character made.
func TestMatch_ARoundKeepsTheRemapsOfTheRoundBefore(t *testing.T) {
	p1, p2 := v1KfmPair(t, [2]int{1, 1})
	m, err := NewMatch(p1, p2, wideStage(), Setup{Rounds: 3})
	if err != nil {
		t.Fatal(err)
	}
	kept := remapList(nil, [4]int{1, 1, 1, 2}, [4]int{1, 1, 1, 1}, [4]int{-1, 0, 1, 2})
	m.runtimes[0].Context.PalRemaps = kept
	if err := m.NextRound(); err != nil {
		t.Fatal(err)
	}
	if got := remapsOf(m, 0); !equalRemaps(got, kept) {
		t.Errorf("remaps in round 2 = %v, want %v", got, kept)
	}
	if got, want := remapsOf(m, 1), remapList(nil, [4]int{1, 1, 1, 1}); !equalRemaps(got, want) {
		t.Errorf("the other fighter's remaps in round 2 = %v, want %v", got, want)
	}
}

// The common state 5900 remaps 1,1 to 1,palno at the start of a round, and
// the game tells the fighter its palette number.
func TestMatch_TheFighterReadsThePaletteItWearsAsPalNo(t *testing.T) {
	p1, p2 := v1KfmPair(t, [2]int{2, 1})
	m, err := NewMatch(p1, p2, wideStage(), Setup{Rounds: 3})
	if err != nil {
		t.Fatal(err)
	}
	for slot, want := range []int{2, 1} {
		if got := m.FighterContext(slot).PalNo; got != want {
			t.Errorf("slot %d PalNo = %d, want %d", slot, got, want)
		}
	}
	for range 5 {
		if err := m.Step([2]input.TickInput{}); err != nil {
			t.Fatal(err)
		}
	}
	if got, want := remapsOf(m, 0), remapList(nil, [4]int{1, 1, 1, 2}); !equalRemaps(got, want) {
		t.Errorf("remaps after the round's first ticks = %v, want %v (state 5900 asks for 1,palno)", got, want)
	}
}

func TestTeamMatch_EveryMemberOfAnSFFV1TeamStartsRemappedAndKeepsItAcrossARound(t *testing.T) {
	a, b := v1KfmPair(t, [2]int{2, 1})
	c, _ := v1KfmPair(t, [2]int{1, 1})
	sides := [2]TeamSide{{Team: simul2, Fighters: []*Fighter{a, b}}, {Team: singleTeam, Fighters: []*Fighter{c}}}
	m, err := NewTeamMatch(sides, wideStage(), Setup{Rounds: 3})
	if err != nil {
		t.Fatal(err)
	}
	if got, want := remapsOf(m, 0), remapList(nil, [4]int{1, 1, 1, 2}); !equalRemaps(got, want) {
		t.Errorf("first member remaps = %v, want %v", got, want)
	}
	kept := remapList(nil, [4]int{1, 1, 1, 1}, [4]int{1, 1, 1, 2}, [4]int{1, 1, 1, 1})
	m.team.Match.Runtimes[0].Context.PalRemaps = kept
	if err := m.NextRound(); err != nil {
		t.Fatal(err)
	}
	if got, want := remapsOf(m, 0), kept; !equalRemaps(got, want) {
		t.Errorf("first member remaps in round 2 = %v, want %v", got, want)
	}
}

// The member of a Turns side that comes in starts with its own first palette
// remapped, as the first one did (v1.0.0, system.go:2527-2535).
func TestTeamMatch_ATurnsMemberOfAnSFFV1CharacterComesInRemapped(t *testing.T) {
	a, b := v1KfmPair(t, [2]int{1, 2})
	c, _ := v1KfmPair(t, [2]int{1, 1})
	sides := [2]TeamSide{{Team: singleTeam, Fighters: []*Fighter{c}}, {Team: turns2, Fighters: []*Fighter{a, b}}}
	m, err := NewTeamMatch(sides, wideStage(), Setup{Rounds: 3})
	if err != nil {
		t.Fatal(err)
	}
	m.team.Decided = round.RoundResult{Outcome: round.OutcomeKO, Winner: match.SideP1}
	if err := m.NextRound(); err != nil {
		t.Fatal(err)
	}
	if got, want := remapsOf(m, 1), remapList(nil, [4]int{1, 1, 1, 2}); !equalRemaps(got, want) {
		t.Errorf("remaps of the second member = %v, want %v", got, want)
	}
}

// A training session put back at its start positions keeps the remaps: they are
// the match's.
func TestMatch_ResetPositionsKeepsTheRemaps(t *testing.T) {
	for name, training := range map[string]bool{"training": true, "versus": false} {
		p1, p2 := v1KfmPair(t, [2]int{1, 1})
		m, err := NewMatch(p1, p2, wideStage(), Setup{Rounds: 3, Training: training})
		if err != nil {
			t.Fatal(err)
		}
		kept := remapList(nil, [4]int{1, 1, 1, 2})
		m.runtimes[0].Context.PalRemaps = kept
		if err := m.ResetPositions(); err != nil {
			t.Fatal(err)
		}
		if got := remapsOf(m, 0); !equalRemaps(got, kept) {
			t.Errorf("%s: remaps = %v, want %v", name, got, kept)
		}
	}
}

// A ghost keeps the palette its fighter had when it was recorded
// (char.go:1770): a remap made after does not recolour it.
func TestAfterImage_AGhostKeepsTheRemapsOfTheTickItWasRecorded(t *testing.T) {
	p1, p2 := v1KfmPair(t, [2]int{1, 1})
	m, err := NewMatch(p1, p2, wideStage(), Setup{Rounds: 1})
	if err != nil {
		t.Fatal(err)
	}
	m.AfterImages[0].Start(aiEvent("AfterImage", map[string][]float64{"time": {-1}, "length": {8}, "framegap": {1}}), true)
	for range 3 {
		if err := m.Step([2]input.TickInput{}); err != nil {
			t.Fatal(err)
		}
	}
	recorded := m.FighterRemaps(0)
	m.runtimes[0].Context.PalRemaps = remapList(nil, [4]int{1, 1, 1, 2})
	ghosts := m.Ghosts(0, nil)
	if len(ghosts) == 0 {
		t.Fatal("no ghost")
	}
	if !equalRemaps(ghosts[0].Remaps, recorded) || len(recorded) == 0 {
		t.Errorf("ghost remaps = %v, want those of the tick it was recorded, %v", ghosts[0].Remaps, recorded)
	}
}
