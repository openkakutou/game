package lifebarview

import (
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/openkakutou/character"
	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/engine/v2/match"
	"github.com/openkakutou/engine/v2/round"
	"github.com/openkakutou/game/native/internal/game"
	"github.com/openkakutou/game/native/internal/mode"
	"github.com/openkakutou/stage"
)

var (
	turns2 = game.Team{Mode: mode.TeamTurns, Size: 2}
	tag2   = game.Team{Mode: mode.TeamTag, Size: 2}
)

// turnsMatch is a best of rounds Turns match of two (Ken, then Kai) against Foe, all the
// reference kung fu man, under the full lifebar: a flow showing it.
func turnsMatch(t *testing.T, rounds int) *game.Flow {
	t.Helper()
	return teamOfTwoMatch(t, turns2, game.LoadTurnsFighter, rounds)
}

// teamOfTwoMatch is turnsMatch for any team of two (Ken, Kai) loaded by load.
func teamOfTwoMatch(t *testing.T, team game.Team, load func(fs.FS, string, ...string) (*game.Fighter, error), rounds int) *game.Flow {
	t.Helper()
	root := t.TempDir()
	for link, target := range map[string]string{"chars": "../../testdata/reference/chars", "common": "../../../common"} {
		abs, err := filepath.Abs(target)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(abs, filepath.Join(root, link)); err != nil {
			t.Fatal(err)
		}
	}
	fsys := os.DirFS(root)
	named := func(name string) *game.Fighter {
		kfm, err := load(fsys, "chars/kfm/kfm.def", "common")
		if err != nil {
			t.Fatal(err)
		}
		c := *kfm.Char
		c.Name = name
		kfm.LifebarName = name
		kfm.Char = &character.Character{}
		*kfm.Char = c
		return kfm
	}
	sides := [2]game.TeamSide{
		{Team: team, Fighters: []*game.Fighter{named("Ken"), named("Kai")}},
		{Team: single, Fighters: []*game.Fighter{named("Foe")}},
	}
	st := &stage.Stage{StageBoundaries: stage.StageBoundaries{Left: -300, Right: 300}}
	m, err := game.NewTeamMatch(sides, st, game.Setup{Rounds: rounds})
	if err != nil {
		t.Fatal(err)
	}
	v := fullView(t)
	return &game.Flow{Match: m, FS: fsys, Lifebar: v.hud, Fighters: [2]*game.Fighter{sides[0].Fighters[0], sides[1].Fighters[0]}}
}

// stepUntil steps the match, Foe walking forward and cycling through the
// buttons, until done.
func stepUntil(t *testing.T, f *game.Flow, done func() bool) {
	t.Helper()
	buttons := []string{"x", "y", "z", "a", "b", "c"}
	for tick := range 20000 {
		if done() {
			return
		}
		foe := input.TickInput{Left: true, Buttons: map[string]bool{buttons[tick/6%len(buttons)]: true}}
		if err := f.Match.Step([2]input.TickInput{{}, foe}); err != nil {
			t.Fatal(err)
		}
	}
	t.Fatal("not reached after 20000 ticks")
}

// matchOps is the ops of the HUD frame of a Turns match that show the members:
// the faces, the teammate and KO layers (sheet groups 6, 7 and 8) and the
// names.
func matchOps(t *testing.T, f *game.Flow) (ops []Op, names []string) {
	t.Helper()
	var l List
	v := fullView(t)
	v.Match(&l, f, loadFaces(f))
	for _, op := range l.Ops {
		isLayer := op.Kind == OpSprite && op.Group >= 6 && op.Group <= 8 && op.Y >= 100 // not the win icons
		if isLayer || op.Kind == OpFace {
			ops = append(ops, op)
		}
	}
	return ops, l.Texts[:3]
}

// kfmFace is the face op of a portrait of the reference kung fu man, whose
// sprite 9000,0 is 47x106 with its axis at 18,105 (read from kfm.sff): drawn
// at the layout's pos less the axis.
func kfmFace(id int, posX, posY float32) Op {
	return Op{Kind: OpFace, Face: id, X: posX - 18, Y: posY - 105, W: 47, H: 106}
}

// Ken falls, Kai enters. From [Turns Face] of lifebars/full (p1 pos 30,110,
// teammate pos 10,150, no ko.hide) and drawTeammates (fightscreen.go:2024-2100):
// with a team of two the one teammate stands at the teammate pos; it is the
// waiting member (no KO layer) while Ken fights, then Ken, marked KO (layer 6,0
// beside the teammate bg 7,0 and top 8,0), once Kai fights. Sheets are
// 2*member+side: Ken 0, Kai 2, Foe 1; teammate portraits follow Portrait.
func TestMatch_TurnsShowsTheEnteringMemberAndMarksTheOneThatFell(t *testing.T) {
	f := turnsMatch(t, 3)
	m := f.Match
	stepUntil(t, f, func() bool { return m.RoundState() == 2 })
	ops, names := matchOps(t, f)
	equalOps(t, ops, []Op{
		sprite(7, 0, 10, 150, 12, 12), kfmFace(Portrait(2, true), 10, 150), sprite(8, 0, 10, 150, 10, 10),
		kfmFace(Portrait(0, false), 30, 110),
		kfmFace(Portrait(1, false), 290, 110),
	})
	if names[0] != "Kai" || names[1] != "Ken" || names[2] != "Foe" {
		t.Errorf("names = %q, want the waiting Kai, the fighter Ken, then Foe", names)
	}

	stepUntil(t, f, m.RoundEnded)
	if err := m.NextRound(); err != nil {
		t.Fatal(err)
	}
	ops, names = matchOps(t, f)
	equalOps(t, ops, []Op{
		sprite(7, 0, 10, 150, 12, 12), kfmFace(Portrait(0, true), 10, 150), sprite(8, 0, 10, 150, 10, 10), sprite(6, 0, 10, 150, 16, 16),
		kfmFace(Portrait(2, false), 30, 110),
		kfmFace(Portrait(1, false), 290, 110),
	})
	// Kai's own bar is full: [Turns Lifebar] p1 front fill at 10,14 over 128 pixels.
	var l List
	fullView(t).Match(&l, f, loadFaces(f))
	if !slices.Contains(l.Ops, clip(10, 128)) {
		t.Errorf("no clip of a full front fill at x 10, 128 wide: Kai enters with its full life")
	}
	if names[0] != "Ken" || names[1] != "Kai" || names[2] != "Foe" {
		t.Errorf("names = %q, want the fallen Ken, the fighter Kai, then Foe", names)
	}
}

// Each side shows the rounds it takes to win its match (fightscreen.go:2314
// draws sys.matchWins[side]): Foe, against the two Turns members, needs 2, Ken's
// side the 1 of a best of 1.
func TestAddWinIcons_ShowsTheRoundsEachSideNeedsInATurnsMatch(t *testing.T) {
	f := turnsMatch(t, 1)
	v := fullView(t)
	v.addWinIcons(f.Match)
	equalOps(t, v.out.Ops, []Op{
		sprite(7, 0, 20, 30, 12, 12),
		sprite(7, 0, 300, 30, 12, 12), sprite(7, 0, 286, 30, 12, 12),
	})
}

// winCallTexts runs the announcer through a KO won by side 1 and returns the
// texts drawn by addCalls while the win call shows, the lifebar's win text
// being text.
func winCallTexts(t *testing.T, f *game.Flow, text string) []string {
	t.Helper()
	v := fullView(t)
	win := &v.hud.Lifebar.Round.Win[0]
	win.Text.Text, win.DisplayTime = text, 100
	f.Lifebar = v.hud
	ko := round.RoundResult{Outcome: round.OutcomeKO, Winner: match.SideP1}
	for range 600 { // the intro, up to the fight
		f.Announcer.Tick(v.hud.Lifebar, 1, 0, round.RoundResult{})
	}
	for tick := range 2000 {
		f.Announcer.Tick(v.hud.Lifebar, 1, -1-tick, ko)
		f.Announcer.Frame(v.hud.Lifebar)
		if f.Announcer.Showing(v.hud.Lifebar)[3].Call != game.CallWin {
			continue
		}
		v.addCalls(f)
		return slices.Clone(v.out.Texts)
	}
	t.Fatal("the win call never showed")
	return nil
}

// The round-win call names the character in the winning side's first slot, as
// Ikemen GO draws the names of that team's slots in slot order
// (fightscreen.go:4242-4250, the first %s taking the first): in Turns the
// member on the field, so Kai once Ken fell.
func TestAddCalls_WinTextNamesTheTurnsMemberOnTheField(t *testing.T) {
	f := turnsMatch(t, 3)
	m := f.Match
	stepUntil(t, f, func() bool { return m.RoundState() == 2 })
	stepUntil(t, f, m.RoundEnded)
	if err := m.NextRound(); err != nil {
		t.Fatal(err)
	}
	if got := winCallTexts(t, f, "%s Wins"); !slices.Equal(got, []string{"Kai Wins"}) {
		t.Errorf("texts = %q, want [Kai Wins]", got)
	}
}

// In Tag, slot 0 keeps its member after a switch: the call names Ken, not
// the partner who now fights (Shown), as sys.cgi[0] is still Ken's.
func TestAddCalls_WinTextNamesTheTagSlotZeroMemberAfterASwitch(t *testing.T) {
	f := teamOfTwoMatch(t, tag2, game.LoadTagFighter, 3)
	m := f.Match
	stepUntil(t, f, func() bool { return m.Controlled(0) == 2 })
	if got := winCallTexts(t, f, "%s Wins"); !slices.Equal(got, []string{"Ken Wins"}) {
		t.Errorf("texts = %q, want [Ken Wins]", got)
	}
}
