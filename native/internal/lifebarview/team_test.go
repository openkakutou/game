package lifebarview

import (
	"os"
	"slices"
	"testing"

	"github.com/openkakutou/character"
	"github.com/openkakutou/game/native/internal/game"
	"github.com/openkakutou/game/native/internal/mode"
	"github.com/openkakutou/lifebar"
	"github.com/openkakutou/stage"
)

// The team sections of lifebars/full (see its fight.def): [Simul Lifebar] has
// four bars per side at y 8 and 28, [Simul_3P Lifebar] three at y 8, 70 and 90,
// [Turns Lifebar] one at y 12; the single [Lifebar] is at y 8. [Tag] sections
// are absent, so Tag takes Simul's, as Ikemen GO copies them.
var (
	simul2 = game.Team{Mode: mode.TeamSimul, Size: 2}
	simul3 = game.Team{Mode: mode.TeamSimul, Size: 3}
	turns3 = game.Team{Mode: mode.TeamTurns, Size: 3}
	tag3   = game.Team{Mode: mode.TeamTag, Size: 3}
)

func meterOf(fill float32) lifebar.Meter { return lifebar.Meter{Top: fill, Mid: fill} }

var single = game.Team{Mode: mode.TeamSingle, Size: 1}

var portrait = Face{Size: [2]int{57, 103}, Axis: [2]int{25, 99}}

// teamFrame is the frame of sides of the teams given, every fighter of 1000
// life at full health, the members of a Turns side named A, B, C.
func teamFrame(v *View, teams [2]game.Team) *frame {
	fr := &frame{}
	for side, team := range teams {
		sf := &fr.sides[side]
		sf.team, sf.layout = team, v.hud.TeamLayout(team)
		sf.count = 1
		if team.Mode == mode.TeamSimul || team.Mode == mode.TeamTag {
			sf.count = team.Size
		}
		if team.Mode == mode.TeamTurns {
			sf.size = team.Size
		}
		for k := range sf.count {
			sf.bars[k] = seat{health: 1000, lifeMax: 1000, sheet: 2*k + side}
		}
		for i := range sf.size {
			sf.members[i] = member{name: string(rune('A' + i)), sheet: 2*i + side}
		}
	}
	return fr
}

func ofKind(ops []Op, k Kind) []Op {
	var out []Op
	for _, op := range ops {
		if op.Kind == k {
			out = append(out, op)
		}
	}
	return out
}

func faceOp(id int, x, y float32) Op {
	return Op{Kind: OpFace, Face: id, X: x, Y: y, W: 57, H: 103}
}

// Each slot of a Simul side draws at the layout's player position, side by
// side: p1 and p3 of team 1, then p2 and p4 of team 2. Hand-computed: a bar
// is bg0 (132x12) at its pos, the trailing fill clipped to what lies between
// the front and the trail, the front fill clipped to its fraction of the
// 128-pixel range, which p1 and p3 fill from their right, p2 and p4 from their left.
func TestAddLifeBars_SimulDrawsEachSlotAtItsPlayerPosition(t *testing.T) {
	v := fullView(t)
	fr := teamFrame(v, [2]game.Team{simul2, simul2})
	fr.meters[0], fr.meters[1] = meterOf(1), meterOf(1)
	fr.meters[2], fr.meters[3] = meterOf(0.5), meterOf(0.25)
	s := v.screen()
	for side := range fr.sides {
		v.addLifeBars(s, fr, side, 0, 0)
	}
	equalOps(t, v.out.Ops, []Op{
		sprite(1, 0, 8, 8, 132, 12), clip(10, 0), sprite(3, 0, 10, 10, 128, 8), clip(10, 128), sprite(2, 0, 10, 10, 128, 8), {Kind: OpNoClip},
		sprite(1, 0, 8, 28, 132, 12), clip(74, 0), sprite(3, 0, 10, 30, 128, 8), clip(74, 64), sprite(2, 0, 10, 30, 128, 8), {Kind: OpNoClip},
		sprite(1, 0, 180, 8, 132, 12), clip(310, 0), sprite(3, 0, 182, 10, 128, 8), clip(182, 128), sprite(2, 0, 182, 10, 128, 8), {Kind: OpNoClip},
		sprite(1, 0, 180, 28, 132, 12), clip(214, 0), sprite(3, 0, 182, 30, 128, 8), clip(182, 32), sprite(2, 0, 182, 30, 128, 8), {Kind: OpNoClip},
	})
}

// Each side takes the layout of its own mode and size: three Simul fighters
// use the _3P layout (y 8, 70 and 90), the single side the single one.
func TestAddLifeBars_EachSideUsesItsOwnLayout(t *testing.T) {
	v := fullView(t)
	fr := teamFrame(v, [2]game.Team{simul3, {}})
	s := v.screen()
	for side := range fr.sides {
		v.addLifeBars(s, fr, side, 0, 0)
	}
	var backgrounds []Op
	for _, op := range ofKind(v.out.Ops, OpSprite) {
		if op.Group == 1 {
			backgrounds = append(backgrounds, op)
		}
	}
	equalOps(t, backgrounds, []Op{
		sprite(1, 0, 8, 8, 132, 12), sprite(1, 0, 8, 70, 132, 12), sprite(1, 0, 8, 90, 132, 12),
		sprite(1, 0, 180, 8, 132, 12),
	})
}

// A Tag side of three has no [Tag_3P] section in the fixture: it draws with
// the layout Ikemen GO copies into it, [Tag] then [Simul] (y 8 and 28 for
// p1 and p3), and a Turns side with its own (y 12).
func TestTeamLayout_AMissingSectionTakesTheCopiedOneAndTurnsItsOwn(t *testing.T) {
	hud := fullView(t).hud
	for _, c := range []struct {
		name  string
		team  game.Team
		slot  int
		wantY int
	}{
		{"tag 3 p3", tag3, 2, 28},
		{"simul 3 p3", simul3, 2, 70},
		{"turns p1", turns3, 0, 12},
		{"single p1", game.Team{}, 0, 8},
	} {
		if got := hud.TeamLayout(c.team).Life[c.slot].Pos[1]; got != c.wantY {
			t.Errorf("%s: bar at y %d, want %d", c.name, got, c.wantY)
		}
	}
}

// A side that shares its power draws only its first power bar; one that does
// not draws each member's, p3 of team 1 at y 42 (bg0 104x8).
func TestAddPowerBars_ASharedPowerHasOnlyTheFirstBar(t *testing.T) {
	for _, c := range []struct {
		name   string
		shared bool
		want   []Op
	}{
		{"shared", true, []Op{sprite(5, 0, 8, 22, 104, 8)}},
		{"own", false, []Op{sprite(5, 0, 8, 22, 104, 8), sprite(5, 0, 8, 42, 104, 8)}},
	} {
		t.Run(c.name, func(t *testing.T) {
			v := fullView(t)
			fr := teamFrame(v, [2]game.Team{simul2, {}})
			fr.sides[0].sharedPower = c.shared
			v.addPowerBars(v.screen(), fr, 0, 0, 0)
			var got []Op
			for _, op := range ofKind(v.out.Ops, OpSprite) {
				if op.Group == 5 {
					got = append(got, op)
				}
			}
			equalOps(t, got, c.want)
		})
	}
}

// A Turns side of three with its first member out shows its second as the
// fighter and, from teammate.pos 10,150 with spacing 20,0, the others: the
// member that left furthest out, with the KO layer, the waiting one at the
// pos (Ikemen GO fightscreen.go:2024-2100). A face is placed at its pos less the
// portrait's axis 25,99; the teammate background (7,0) comes first, then the
// face, the top (8,0), the KO layer (6,0). The fighter's own face is portrait 2
// (sheet 2); the teammates' are portraits 8 and 12 (sheets 0 and 4, as mates).
func TestAddFaces_TurnsShowsTheFighterAndItsTeammates(t *testing.T) {
	v := fullView(t)
	fr := teamFrame(v, [2]game.Team{turns3, {}})
	fr.sides[0].out = 1
	fr.sides[0].bars[0].sheet = 2
	v.fr = *fr
	v.addFaces(0, &Faces{2: portrait, 1: portrait, 8: portrait, 12: portrait})
	equalOps(t, v.out.Ops, []Op{
		sprite(7, 0, 30, 150, 12, 12), faceOp(8, 5, 51), sprite(8, 0, 30, 150, 10, 10), sprite(6, 0, 30, 150, 16, 16),
		sprite(7, 0, 10, 150, 12, 12), faceOp(12, -15, 51), sprite(8, 0, 10, 150, 10, 10),
		faceOp(2, 5, 11),
		faceOp(1, 265, 11),
	})
}

// With teammate.ko.hide the member that left is not drawn, and the waiting
// one stays at the pos.
func TestAddFaces_TurnsHidesTheMembersThatLeftWithKoHide(t *testing.T) {
	v := fullView(t)
	fr := teamFrame(v, [2]game.Team{turns3, {}})
	fr.sides[0].out = 1
	fr.sides[0].layout.Face[0].Teammate.KoHide = true
	v.fr = *fr
	v.addFaces(0, &Faces{12: portrait})
	equalOps(t, v.out.Ops, []Op{
		sprite(7, 0, 10, 150, 12, 12), faceOp(12, -15, 51), sprite(8, 0, 10, 150, 10, 10),
	})
}

// When the next member enters the faces rotate: with two members out, the
// third on the field, both waiting ones are marked KO, the second furthest.
func TestAddFaces_TurnsRotatesWhenTheNextMemberEnters(t *testing.T) {
	v := fullView(t)
	fr := teamFrame(v, [2]game.Team{turns3, {}})
	fr.sides[0].out = 2
	v.fr = *fr
	v.addFaces(0, &Faces{10: portrait, 8: portrait})
	equalOps(t, v.out.Ops, []Op{
		sprite(7, 0, 30, 150, 12, 12), faceOp(10, 5, 51), sprite(8, 0, 30, 150, 10, 10), sprite(6, 0, 30, 150, 16, 16),
		sprite(7, 0, 10, 150, 12, 12), faceOp(8, -15, 51), sprite(8, 0, 10, 150, 10, 10), sprite(6, 0, 10, 150, 16, 16),
	})
}

// The teammates' names follow the same rotation along teammate.pos 8,60 with
// spacing 0,12: the member that left at 8,72, the waiting one at 8,60, both
// left aligned in the built-in font, 7 above their pos, before the fighter's
// own name at 8,42.
func TestAddTexts_TurnsNamesTheTeammatesBeforeTheFighter(t *testing.T) {
	v := fullView(t)
	fr := teamFrame(v, [2]game.Team{turns3, {}})
	fr.sides[0].out = 1
	fr.sides[0].bars[0].name = "B"
	fr.sides[1].bars[0].name = "R"
	v.addTexts(v.screen(), fr, 99)
	equalOps(t, ofKind(v.out.Ops, OpText), []Op{builtIn(0, 8, 65), builtIn(1, 8, 53), builtIn(2, 8, 35), builtIn(3, 306, 35)})
	want := []string{"A", "C", "B", "R"}
	for i, s := range want {
		if v.out.Texts[i] != s {
			t.Errorf("text %d = %q, want %q", i, v.out.Texts[i], s)
		}
	}
}

// A slot's KO layer follows its own fighter: in a Simul side of two, the
// second member out of life gets it at its p3 pos 90,110, not the leader.
func TestAddFaces_SimulMarksTheMemberOutOfLife(t *testing.T) {
	v := fullView(t)
	fr := teamFrame(v, [2]game.Team{simul2, {}})
	fr.sides[0].bars[1].health = 0
	v.fr = *fr
	v.addFaces(0, &Faces{})
	equalOps(t, v.out.Ops, []Op{sprite(6, 0, 90, 110, 16, 16)})
}

// A face is drawn from the slot's sheet: in Simul, the second member of team 2
// is sheet 3.
func TestAddFaces_ASlotDrawsItsSheetsPortrait(t *testing.T) {
	v := fullView(t)
	fr := teamFrame(v, [2]game.Team{simul2, simul2})
	v.fr = *fr
	v.addFaces(0, &Faces{0: portrait, 1: portrait, 2: portrait, 3: portrait})
	equalOps(t, v.out.Ops, []Op{
		faceOp(0, 5, 11), faceOp(2, 65, 11),
		faceOp(1, 265, 11), faceOp(3, 205, 11),
	})
}

// A lifebar without team sections draws a team as Ikemen GO does and nothing
// fails: [Simul] is not copied from the single sections, so its life bars are
// empty; its power bars take the single layout's for players 1 and 2 only
// (the first member of team 1, 8,22, and of team 2, 208,22).
func TestAddBars_ALifebarWithoutTeamSectionsDrawsOnlyTheCopiedPowerBars(t *testing.T) {
	v := newFixtureView(t) // lifebars/default has no team section
	v.out = &List{}
	fr := teamFrame(v, [2]game.Team{simul2, simul2})
	s := v.screen()
	for side := range fr.sides {
		v.addLifeBars(s, fr, side, 0, 0)
		v.addPowerBars(s, fr, side, 0, 0)
	}
	var got []Op
	for _, op := range ofKind(v.out.Ops, OpSprite) {
		if op.Group == 5 || op.Group == 1 {
			got = append(got, op)
		}
	}
	equalOps(t, got, []Op{sprite(5, 0, 8, 22, 104, 8), sprite(5, 0, 208, 22, 104, 8)})
}

// A real two-on-two Simul match through View.Match: four bars at the Simul
// layout's positions, a name for each fighter and each slot's own portrait.
func TestMatch_SimulOfTwoDrawsFourFightersFromTheTeamLayout(t *testing.T) {
	f, v := teamMatchOf(t, [2]game.Team{simul2, simul2})
	var l List
	v.Match(&l, f, loadFaces(f))
	var backgrounds []Op
	for _, op := range ofKind(l.Ops, OpSprite) {
		if op.Group == 1 {
			backgrounds = append(backgrounds, op)
		}
	}
	equalOps(t, backgrounds, []Op{
		sprite(1, 0, 8, 8, 132, 12), sprite(1, 0, 8, 28, 132, 12),
		sprite(1, 0, 180, 8, 132, 12), sprite(1, 0, 180, 28, 132, 12),
	})
	var ids []int
	for _, op := range ofKind(l.Ops, OpFace) {
		ids = append(ids, op.Face)
	}
	if len(ids) != 4 || ids[0] != 0 || ids[1] != 2 || ids[2] != 1 || ids[3] != 3 {
		t.Errorf("portraits = %v, want [0 2 1 3]", ids)
	}
	names := l.Texts[:4]
	if names[0] != "P1" || names[1] != "P1 mate" || names[2] != "P2" || names[3] != "P2 mate" {
		t.Errorf("names = %q, want P1, P1 mate, P2, P2 mate", names)
	}
}

// A real Turns match of three against one: the bar and name are the first
// member's, the other two are teammate faces at the layout's pos and spacing,
// and the portraits they use are the teammate ones of sheets 4 and 2.
func TestMatch_TurnsOfThreeDrawsTheFirstMemberAndTwoTeammates(t *testing.T) {
	f, v := teamMatchOf(t, [2]game.Team{turns3, single})
	var l List
	v.Match(&l, f, loadFaces(f))
	var ids []int
	for _, op := range ofKind(l.Ops, OpFace) {
		ids = append(ids, op.Face)
	}
	want := []int{Portrait(4, true), Portrait(2, true), Portrait(0, false), Portrait(1, false)}
	if len(ids) != len(want) {
		t.Fatalf("portraits = %v, want %v", ids, want)
	}
	for i := range want {
		if ids[i] != want[i] {
			t.Errorf("portraits = %v, want %v", ids, want)
			break
		}
	}
	if l.Texts[0] != "P1 mate 2" || l.Texts[1] != "P1 mate" || l.Texts[2] != "P1" {
		t.Errorf("names = %q, want the waiting members (furthest first) then the fighter: P1 mate 2, P1 mate, P1", l.Texts[:3])
	}
}

// teamMatchOf is a started match of the reference kung fu man, named per slot
// (P1, P1 mate, P1 mate 2; P2, P2 mate), under the full lifebar.
func teamMatchOf(t *testing.T, teams [2]game.Team) (*game.Flow, *View) {
	t.Helper()
	root := os.DirFS("../../testdata/reference")
	kfm, err := game.LoadFighter(root, "chars/kfm/kfm.def", "common")
	if err != nil {
		t.Fatal(err)
	}
	named := func(name string) *game.Fighter {
		c, f := *kfm.Char, *kfm
		c.Name = name
		f.LifebarName = name
		f.Char = &character.Character{}
		*f.Char = c
		return &f
	}
	labels := [2][]string{{"P1", "P1 mate", "P1 mate 2"}, {"P2", "P2 mate", "P2 mate 2"}}
	var sides [2]game.TeamSide
	for side, team := range teams {
		sides[side].Team = team
		for i := range max(team.Size, 1) {
			sides[side].Fighters = append(sides[side].Fighters, named(labels[side][i]))
		}
	}
	st := &stage.Stage{StageBoundaries: stage.StageBoundaries{Left: -300, Right: 300}}
	m, err := game.NewTeamMatch(sides, st, game.Setup{Rounds: 1})
	if err != nil {
		t.Fatal(err)
	}
	v := fullView(t)
	f := &game.Flow{Match: m, FS: root, Lifebar: v.hud, Fighters: [2]*game.Fighter{sides[0].Fighters[0], sides[1].Fighters[0]}}
	return f, v
}

func loadFaces(f *game.Flow) *Faces {
	var faces Faces
	for i := range faces {
		if px, err := LoadFace(f, i); err == nil {
			faces[i] = px.Face
		}
	}
	return &faces
}

// Once the list has its capacity, a team frame allocates nothing.
func TestMatch_AllocatesNothingOnceWarm(t *testing.T) {
	f, v := teamMatchOf(t, [2]game.Team{turns3, simul2})
	faces := loadFaces(f)
	var l List
	v.Match(&l, f, faces)
	if got := testing.AllocsPerRun(20, func() { v.Match(&l, f, faces) }); got != 0 {
		t.Errorf("%v allocations per frame, want 0", got)
	}
}

// Sides of different modes each draw with their own layout: a Simul side of
// two beside a Turns side, whose one bar is at the Turns layout's 180,12.
func TestMatch_EachSideDrawsWithTheLayoutOfItsOwnMode(t *testing.T) {
	f, v := teamMatchOf(t, [2]game.Team{simul2, turns3})
	var l List
	v.Match(&l, f, loadFaces(f))
	var backgrounds []Op
	for _, op := range ofKind(l.Ops, OpSprite) {
		if op.Group == 1 {
			backgrounds = append(backgrounds, op)
		}
	}
	equalOps(t, backgrounds, []Op{
		sprite(1, 0, 8, 8, 132, 12), sprite(1, 0, 8, 28, 132, 12),
		sprite(1, 0, 180, 12, 132, 12),
	})
}

// leaderOnTop draws a side's last member first so its leader comes out last,
// on top; without it the members are drawn in order.
func TestAddLifeBars_LeaderOnTopDrawsTheLastMemberFirst(t *testing.T) {
	for _, onTop := range []bool{false, true} {
		v := fullView(t)
		fr := teamFrame(v, [2]game.Team{simul2, {}})
		fr.sides[0].layout.Life = slices.Clone(fr.sides[0].layout.Life)
		fr.sides[0].layout.Life[0].LeaderOnTop = onTop
		v.addLifeBars(v.screen(), fr, 0, 0, 0)
		var ys []float32
		for _, op := range ofKind(v.out.Ops, OpSprite) {
			if op.Group == 1 {
				ys = append(ys, op.Y)
			}
		}
		want := []float32{8, 28} // [Simul Lifebar] p1 then p3
		if onTop {
			want = []float32{28, 8}
		}
		if !slices.Equal(ys, want) {
			t.Errorf("leaderOnTop %v: backgrounds at y %v, want %v", onTop, ys, want)
		}
	}
}

func TestAddTexts_LeaderOnTopNamesTheLastMemberFirst(t *testing.T) {
	for _, onTop := range []bool{false, true} {
		v := fullView(t)
		fr := teamFrame(v, [2]game.Team{simul2, {}})
		fr.sides[0].layout.Name = slices.Clone(fr.sides[0].layout.Name)
		fr.sides[0].layout.Name[0].LeaderOnTop = onTop
		fr.sides[0].bars[0].name, fr.sides[0].bars[1].name = "leader", "mate"
		v.addTexts(v.screen(), fr, 99)
		want := []string{"leader", "mate"}
		if onTop {
			want = []string{"mate", "leader"}
		}
		if len(v.out.Texts) < 2 || !slices.Equal(v.out.Texts[:2], want) {
			t.Errorf("leaderOnTop %v: texts %q, want %q first", onTop, v.out.Texts, want)
		}
	}
}
