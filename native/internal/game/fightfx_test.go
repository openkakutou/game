package game

import (
	"maps"
	"slices"
	"sort"
	"testing"
	"testing/fstest"

	"github.com/openkakutou/engine/v2/match"
	"github.com/openkakutou/engine/v2/round"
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
	m, err := NewMatch(p1, p2, wideStage(), Setup{Rounds: 3, Effects: &CommonEffects{Numbers: map[int]bool{1: true}}})
	if err != nil {
		t.Fatal(err)
	}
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
	if !(&Match{}).CommonAnimExists(77) {
		t.Error("without the effects of a content every common animation exists")
	}
	p1, p2 := kfmPair(t)
	m, err := NewMatch(p1, p2, wideStage(), Setup{Rounds: 3, Effects: LoadCommonEffects(fstest.MapFS{}, nil)})
	if err != nil {
		t.Fatal(err)
	}
	if !m.CommonAnimExists(2) || m.CommonAnimExists(77) {
		t.Errorf("after: 2 exists = %v, 77 exists = %v, want true and false", m.CommonAnimExists(2), m.CommonAnimExists(77))
	}
}

// The engine removes a common explod of remove time -2 at the end of its
// animation (char.go:2151), of which only the game has the file.
func TestMatch_TheEngineIsGivenHowLongEachCommonAnimationLasts(t *testing.T) {
	p1, p2 := kfmPair(t)
	m, err := NewMatch(p1, p2, wideStage(), Setup{Rounds: 3, Effects: LoadCommonEffects(effectsContent(), nil)})
	if err != nil {
		t.Fatal(err)
	}
	for slot := range 2 {
		program := m.runner.Programs[slot]
		if !program.CommonAnims[60] || program.CommonAnimLengths[60] != 7 {
			t.Errorf("slot %d: animations %v, lengths %v, want 60 lasting 7", slot, program.CommonAnims, program.CommonAnimLengths)
		}
		if program.CommonAnimLengths[61] != 0 {
			t.Errorf("slot %d: 61 lasts %d, want 0: it holds its last frame", slot, program.CommonAnimLengths[61])
		}
	}
}

// effectsContent holds the common effects and, under common/gofx, those of the
// prefix GO.
func effectsContent() fstest.MapFS {
	return fstest.MapFS{
		"common/fightfx.air":   {Data: []byte("[Begin Action 60]\n7,0, 0,0, 3\n7,1, 0,0, 4\n[Begin Action 61]\n8,0, 0,0, 3\n8,1, 0,0, -1\n")},
		"common/gofx/gofx.def": {Data: []byte("\ufeff; effects\r\n[Info]\r\nprefix = GO ; comment\r\nfx.scale = 2\r\nlocalcoord = 640, 480\r\n[Files]\r\nsff = gofx.sff\r\nair = gofx.air\r\n")},
		"common/gofx/gofx.air": {Data: []byte("[Begin Action 5400]\n1,0, 0,0, 5\n1,1, 0,0, 6\n[Begin Action 5300]\n1,2, 0,0, -1\n")},
		"common/gofx/gofx.sff": {Data: []byte("sprites")},
	}
}

// v1.0.0, fightscreen.go:104-227: the effects of a prefix, with their scale at
// the ratio of their localcoord.
func TestLoadGoFx_ReadsTheFilesOfCommonGofx(t *testing.T) {
	fx := LoadGoFx(effectsContent(), nil)
	if fx == nil {
		t.Fatal("no effects read")
	}
	if fx.Sprites != "common/gofx/gofx.sff" || len(fx.Anims) != 2 || fx.Scale != 1 {
		t.Errorf("sprites %q, %d animations, scale %v, want common/gofx/gofx.sff, 2 and 1 (2 at half)", fx.Sprites, len(fx.Anims), fx.Scale)
	}
}

func TestLoadGoFx_ALifebarsOwnComeFirst(t *testing.T) {
	fsys := effectsContent()
	fsys["lifebars/x/fight.def"] = &fstest.MapFile{Data: []byte("[Files]\nfx1 = other.def\nfx2 = own.def\n")}
	fsys["lifebars/x/other.def"] = &fstest.MapFile{Data: []byte("[Info]\nprefix = ZZ\n[Files]\nsff = own.sff\nair = own.air\n")}
	fsys["lifebars/x/own.def"] = &fstest.MapFile{Data: []byte("[Info]\nprefix = go\n[Files]\nsff = own.sff\nair = own.air\n")}
	fsys["lifebars/x/own.sff"] = &fstest.MapFile{Data: []byte("sprites")}
	fsys["lifebars/x/own.air"] = &fstest.MapFile{Data: []byte("[Begin Action 1]\n1,0, 0,0, 5\n")}
	hud, _ := LoadLifebarDef(fsys, "lifebars/x/fight.def")
	if hud == nil {
		t.Fatal("lifebar not loaded")
	}
	fx := LoadGoFx(fsys, hud)
	if fx == nil || fx.Sprites != "lifebars/x/own.sff" || fx.Scale != 1 {
		t.Errorf("effects = %+v, want the lifebar's own at 1", fx)
	}
}

func TestLoadGoFx_NoneWithoutAUsableFile(t *testing.T) {
	for name, change := range map[string]func(fstest.MapFS){
		"no file":      func(f fstest.MapFS) { delete(f, "common/gofx/gofx.def") },
		"no sprites":   func(f fstest.MapFS) { delete(f, "common/gofx/gofx.sff") },
		"no animation": func(f fstest.MapFS) { delete(f, "common/gofx/gofx.air") },
		"other prefix": func(f fstest.MapFS) { f["common/gofx/gofx.def"].Data = []byte("[Info]\nprefix = ZZ\n") },
		"empty":        func(f fstest.MapFS) { f["common/gofx/gofx.def"].Data = nil },
	} {
		fsys := effectsContent()
		change(fsys)
		if fx := LoadGoFx(fsys, nil); fx != nil {
			t.Errorf("%s: effects = %+v, want none", name, fx)
		}
	}
}

// Without the effects the engine is told nothing (nil), and makes no such explod.
func TestMatch_TheEngineIsGivenTheGoEffectsTheContentHas(t *testing.T) {
	without := effectsContent()
	delete(without, "common/gofx/gofx.def")
	for name, c := range map[string]struct {
		effects *CommonEffects
		want    map[int]int
	}{
		"with":    {LoadCommonEffects(effectsContent(), nil), map[int]int{5400: 11, 5300: 0}},
		"without": {LoadCommonEffects(without, nil), nil},
	} {
		p1, p2 := kfmPair(t)
		m, err := NewMatch(p1, p2, wideStage(), Setup{Rounds: 3, Effects: c.effects})
		if err != nil {
			t.Fatal(err)
		}
		if got := m.FighterContext(0).GoFxAnims; !maps.Equal(got, c.want) || (got == nil) != (c.want == nil) {
			t.Errorf("%s: animations = %v, want %v", name, got, c.want)
		}
	}
}

// The engine starts each round of a team, and each member of a Turns side, from
// the programs it was given at the start.
func TestTeamMatch_EveryRoundAndMemberHasTheCommonEffects(t *testing.T) {
	load := func() *Fighter {
		f, _ := kfmPair(t)
		return f
	}
	for name, team := range map[string]Team{"simul": simul2, "turns": turns2} {
		sides := [2]TeamSide{{Team: singleTeam, Fighters: []*Fighter{load()}}, {Team: team, Fighters: []*Fighter{load(), load()}}}
		m, err := NewTeamMatch(sides, wideStage(), Setup{Rounds: 3, Effects: LoadCommonEffects(effectsContent(), nil)})
		if err != nil {
			t.Fatal(err)
		}
		m.team.Decided = round.RoundResult{Outcome: round.OutcomeKO, Winner: match.SideP1}
		if err := m.NextRound(); err != nil {
			t.Fatal(err)
		}
		if name == "turns" && m.team.MemberOnField(match.SideP2) != 1 {
			t.Fatal("the second member of the Turns side is not on the field")
		}
		for slot := range match.MaxPlayers {
			if !m.Present(slot) {
				continue
			}
			program, ctx := m.program(slot), m.FighterContext(slot)
			if program.CommonAnimLengths[60] != 7 || program.GoFxAnimLengths[5400] != 11 || !ctx.CommonAnims[60] || ctx.GoFxAnims[5400] != 11 {
				t.Errorf("%s, round 2, slot %d: lengths %v and %v, context %v and %v", name, slot, program.CommonAnimLengths, program.GoFxAnimLengths, ctx.CommonAnims, ctx.GoFxAnims)
			}
		}
	}
}
