package game

import (
	"slices"
	"sort"
	"testing"
	"testing/fstest"
)

func sortedNumbers(set map[int]bool) []int {
	out := []int{}
	for n := range set {
		out = append(out, n)
	}
	sort.Ints(out)
	return out
}

// The stock file has 19 actions, written out here from the engine's list.
var nineteen = []int{0, 1, 2, 3, 10, 11, 12, 40, 60, 61, 62, 70, 71, 72, 100, 101, 102, 120, 130}

func TestFightFxNumbers_WithoutALifebarFileAreTheStockNineteen(t *testing.T) {
	got := sortedNumbers(FightFxNumbers(fstest.MapFS{}, nil))
	if !slices.Equal(got, nineteen) {
		t.Errorf("numbers = %v, want %v", got, nineteen)
	}
}

// A lifebar whose [Files] names a fightfx.air that exists beside it is the file
// Ikemen GO loads (LoadFile looks beside the def first, fightscreen.go:4967).
func TestFightFxNumbers_ALifebarsOwnFileGivesItsActions(t *testing.T) {
	fsys := fstest.MapFS{
		"lifebars/x/fight.def": {Data: []byte("[Files]\nfightfx.air = own.air\n")},
		"lifebars/x/own.air":   {Data: []byte("[Begin Action 5]\n0,0, 0,0, 1\n[Begin Action 77]\n0,0, 0,0, 1\n")},
		"common/fightfx.air":   {Data: []byte("[Begin Action 9]\n0,0, 0,0, 1\n")},
	}
	hud, _ := LoadLifebarDef(fsys, "lifebars/x/fight.def")
	if hud == nil {
		t.Fatal("lifebar not loaded")
	}
	got := sortedNumbers(FightFxNumbers(fsys, hud))
	if want := []int{5, 77}; !slices.Equal(got, want) {
		t.Errorf("numbers = %v, want %v", got, want)
	}
}

// A name that only the game's own common/ holds is Ikemen GO's data/ file,
// the stock one.
func TestFightFxNumbers_ANameFoundOnlyInCommonIsTheStockFile(t *testing.T) {
	fsys := fstest.MapFS{
		"lifebars/x/fight.def": {Data: []byte("[Files]\nfightfx.air = fightfx.air\n")},
		"common/fightfx.air":   {Data: []byte("[Begin Action 9]\n0,0, 0,0, 1\n")},
	}
	hud, _ := LoadLifebarDef(fsys, "lifebars/x/fight.def")
	got := sortedNumbers(FightFxNumbers(fsys, hud))
	if !slices.Equal(got, nineteen) {
		t.Errorf("numbers = %v, want the stock %v", got, nineteen)
	}
}

func TestMatch_TheFightFxNumbersReachEveryFighterAndItsHelpers(t *testing.T) {
	p1, p2 := kfmPair(t)
	m, err := NewMatch(p1, p2, wideStage(), Setup{Rounds: 3})
	if err != nil {
		t.Fatal(err)
	}
	m.LimitCommonAnims(map[int]bool{1: true})
	for slot := range 2 {
		if got := sortedNumbers(m.FighterContext(slot).CommonAnims); !slices.Equal(got, []int{1}) {
			t.Errorf("slot %d context numbers = %v, want [1]", slot, got)
		}
	}
	// A new round keeps them: the programs hold them too.
	if err := m.NextRound(); err != nil {
		t.Fatal(err)
	}
	if got := sortedNumbers(m.FighterContext(0).CommonAnims); !slices.Equal(got, []int{1}) {
		t.Errorf("round 2 numbers = %v, want [1]", got)
	}
}

// A hit spark of the common fightfx is shown only when the fightfx Ikemen GO
// loads has its number (an explod without its animation is not made).
func TestMatch_ACommonSparkOfANumberTheStockFileLacksIsNotShown(t *testing.T) {
	p1, p2 := kfmPair(t)
	m, err := NewMatch(p1, p2, wideStage(), Setup{Rounds: 3})
	if err != nil {
		t.Fatal(err)
	}
	if !m.CommonAnimExists(77) {
		t.Error("before the numbers are limited every common animation exists")
	}
	m.LimitCommonAnims(FightFxNumbers(fstest.MapFS{}, nil))
	if !m.CommonAnimExists(2) || m.CommonAnimExists(77) {
		t.Errorf("after: 2 exists = %v, 77 exists = %v, want true and false", m.CommonAnimExists(2), m.CommonAnimExists(77))
	}
}

// The engine removes a common explod of remove time -2 at the end of its
// animation (char.go:2151), of which only the game has the file.
func TestMatch_TheEngineIsGivenHowLongEachCommonAnimationLasts(t *testing.T) {
	p1, p2 := kfmPair(t)
	m, err := NewMatch(p1, p2, wideStage(), Setup{Rounds: 3})
	if err != nil {
		t.Fatal(err)
	}
	err = m.SetCommonAnimations([]byte("[Begin Action 60]\n7,0, 0,0, 3\n7,1, 0,0, 4\n[Begin Action 61]\n8,0, 0,0, 3\n8,1, 0,0, -1\n"))
	if err != nil {
		t.Fatal(err)
	}
	m.LimitCommonAnims(FightFxNumbers(fstest.MapFS{}, nil))
	for slot := range 2 {
		lengths := m.programs[slot].CommonAnimLengths
		running := m.runner.Programs[slot]
		if running.CommonAnimLengths[60] != 7 || !running.CommonAnims[60] {
			t.Errorf("slot %d: the round runner plays with lengths %v, animations %v: it must have the match's", slot, running.CommonAnimLengths, running.CommonAnims)
		}
		if lengths[60] != 7 || lengths[61] > 0 {
			t.Errorf("slot %d: lengths = %v, want 7 for 60 and none for 61, which holds its last frame", slot, lengths)
		}
	}
}
