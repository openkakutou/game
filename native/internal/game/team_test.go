package game

import (
	"errors"
	"fmt"
	"slices"
	"testing"

	"github.com/openkakutou/game/native/internal/mode"
)

// teamFlow enters a mode over filterChars (a, boss, c, d, e: roster indexes 0
// to 4) whose select lists both sides, offering the team modes given as JSON
// arrays ("" for none) to side 1 and side 2.
func teamFlow(t *testing.T, p1Teams, p2Teams, p2Control string) *Flow {
	t.Helper()
	side := func(control, teams string) string {
		if teams != "" {
			teams = `, "teams": ` + teams
		}
		return fmt.Sprintf(`{"control": %q, "characters": 1%s}`, control, teams)
	}
	src := fmt.Sprintf(`{"formatVersion": 1, "id": "team", "name": "Team", "flow": [%s],
	"rules": {"sides": [%s, %s], "rounds": 1, "timeLimitSeconds": 0,
	"opponents": {"kind": "chosen"}, "onWin": "results", "onLose": "results"}}`,
		steps(stepSelect, stepStage, stepMatch), side("human", p1Teams), side(p2Control, p2Teams))
	m, err := mode.Parse("team.jsonc", []byte(src))
	if err != nil {
		t.Fatal(err)
	}
	failing := Loader{Fighter: func(string) (*Fighter, error) { return nil, errors.New("no loading in this test") }}
	return inMode(t, NewFlow(nil, slices.Clone(filterChars), slices.Clone(filterStages), failing, []mode.Mode{m}))
}

// press sends the inputs in order.
func press(f *Flow, navs ...Nav) {
	for _, n := range navs {
		f.Navigate(n)
	}
}

func members(f *Flow, side int) []int {
	var out []int
	for i := range f.Teams[side].Size {
		out = append(out, f.Member(side, i))
	}
	return out
}

func TestTeamSelect_SingleOnlyModeShowsNoTeamMenu(t *testing.T) {
	f := teamFlow(t, "", "", "human")
	if f.TeamMenuOpen() {
		t.Fatal("team menu open on a mode that offers Single only")
	}
	press(f, NavRight, NavConfirm, NavConfirm)
	if f.Screen != ScreenStage || f.Picks != [2]int{1, 1} {
		t.Fatalf("screen = %v, picks = %v, want the stage screen after one pick per side (the cursor stays on boss)", f.Screen, f.Picks)
	}
	if want := (Team{Mode: mode.TeamSingle, Size: 1}); f.Teams != [2]Team{want, want} {
		t.Errorf("teams = %v, want both Single of one", f.Teams)
	}
}

func TestTeamSelect_OfferedModesOpenTheTeamMenuBeforeThePicks(t *testing.T) {
	f := teamFlow(t, `["single", "simul", "tag"]`, "", "human")
	if !f.TeamMenuOpen() || f.Picking != 0 {
		t.Fatalf("menu open = %v for side %d, want the menu open for side 0", f.TeamMenuOpen(), f.Picking)
	}
	if want := []mode.TeamMode{mode.TeamSingle, mode.TeamSimul, mode.TeamTag}; !slices.Equal(f.TeamChoices(), want) {
		t.Errorf("choices = %v, want %v", f.TeamChoices(), want)
	}
	if f.SelectCursors()[0].Shown {
		t.Error("the grid cursor is shown while the team menu is open")
	}
}

func TestTeamSelect_OnlyTurnsOffered_StillShowsTheMenuForTheCount(t *testing.T) {
	f := teamFlow(t, `["turns"]`, "", "human")
	if !f.TeamMenuOpen() {
		t.Error("no team menu for a side that offers Turns only, the count is still to choose")
	}
}

func TestTeamSelect_UpAndDownMoveBetweenTheOfferedModesAndWrap(t *testing.T) {
	f := teamFlow(t, `["tag", "single", "turns"]`, "", "human") // menu order: single, turns, tag
	steps := []struct {
		nav  Nav
		want int
	}{{NavDown, 1}, {NavDown, 2}, {NavDown, 0}, {NavUp, 2}, {NavUp, 1}}
	for _, s := range steps {
		f.Navigate(s.nav)
		if f.TeamCursor != s.want {
			t.Fatalf("after %v: cursor = %d, want %d", s.nav, f.TeamCursor, s.want)
		}
	}
}

func TestTeamSelect_HiddenModesAreSkipped(t *testing.T) {
	f := teamFlow(t, `["single", "simul", "turns"]`, "", "human")
	f.TeamHidden[0] = []mode.TeamMode{mode.TeamSimul}
	f.setPicker(0)
	if want := []mode.TeamMode{mode.TeamSingle, mode.TeamTurns}; !slices.Equal(f.TeamChoices(), want) {
		t.Errorf("choices = %v, want %v", f.TeamChoices(), want)
	}
	f.TeamHidden[0] = []mode.TeamMode{mode.TeamSingle, mode.TeamSimul, mode.TeamTurns}
	f.setPicker(0)
	if want := []mode.TeamMode{mode.TeamSingle, mode.TeamSimul, mode.TeamTurns}; !slices.Equal(f.TeamChoices(), want) {
		t.Errorf("choices with everything hidden = %v, want the offered ones", f.TeamChoices())
	}
}

func TestTeamSelect_LeftAndRightChangeTheCountBetweenTwoAndFour(t *testing.T) {
	f := teamFlow(t, `["single", "simul"]`, "", "human")
	press(f, NavDown)
	if f.TeamCount != 2 {
		t.Fatalf("count = %d, want 2 to start", f.TeamCount)
	}
	f.DrainMenuCues(nil)
	steps := []struct {
		nav  Nav
		want int
		cues int
	}{{NavLeft, 2, 0}, {NavRight, 3, 1}, {NavRight, 4, 1}, {NavRight, 4, 0}, {NavLeft, 3, 1}}
	for _, s := range steps {
		f.Navigate(s.nav)
		cues := f.DrainMenuCues(nil)
		if f.TeamCount != s.want || len(cues) != s.cues || (s.cues == 1 && cues[0].Sound != SoundValue) {
			t.Fatalf("after %v: count = %d, cues = %+v, want count %d and %d value cue(s)", s.nav, f.TeamCount, cues, s.want, s.cues)
		}
	}
}

func TestTeamSelect_LeftAndRightDoNothingOnSingle(t *testing.T) {
	f := teamFlow(t, `["single", "simul"]`, "", "human")
	f.DrainMenuCues(nil)
	press(f, NavRight)
	if f.TeamCount != 2 || len(f.DrainMenuCues(nil)) != 0 {
		t.Errorf("count = %d, want 2 and no sound on Single", f.TeamCount)
	}
}

func TestTeamSelect_ConfirmPicksAsManyCharactersAsTheCountThenPassesToTheNextSide(t *testing.T) {
	f := teamFlow(t, `["single", "simul"]`, "", "human")
	press(f, NavDown, NavRight) // Simul of 3
	press(f, NavConfirm)
	if f.TeamMenuOpen() || f.Picking != 0 {
		t.Fatalf("after confirming the menu: open = %v, picking = %d, want the picks of side 0", f.TeamMenuOpen(), f.Picking)
	}
	press(f, NavConfirm) // leader: a
	press(f, NavRight, NavRight, NavConfirm)
	if f.Picking != 0 {
		t.Fatalf("side %d picks after 2 of 3 members, want side 0", f.Picking)
	}
	press(f, NavRight, NavConfirm)
	if f.Picking != 1 || f.TeamMenuOpen() {
		t.Fatalf("after 3 members: picking = %d, menu open = %v, want side 1 picking", f.Picking, f.TeamMenuOpen())
	}
	if want := []int{0, 2, 3}; !slices.Equal(members(f, 0), want) {
		t.Errorf("members = %v, want %v, leader first", members(f, 0), want)
	}
	if f.Teams[0] != (Team{Mode: mode.TeamSimul, Size: 3}) || f.Picks[0] != 0 {
		t.Errorf("team = %+v, leader = %d, want Simul of 3 led by 0", f.Teams[0], f.Picks[0])
	}
}

func TestTeamSelect_SingleChosenInTheMenuPicksOneCharacter(t *testing.T) {
	f := teamFlow(t, `["single", "simul"]`, "", "human")
	press(f, NavConfirm, NavRight, NavConfirm)
	if f.Picking != 1 || f.Teams[0] != (Team{Mode: mode.TeamSingle, Size: 1}) || f.Picks[0] != 1 {
		t.Errorf("picking = %d, team = %+v, leader = %d, want side 1 next after Single led by 1", f.Picking, f.Teams[0], f.Picks[0])
	}
}

func TestTeamSelect_CancelOnASecondMemberGoesBackToTheLeaderPick(t *testing.T) {
	f := teamFlow(t, `["single", "simul"]`, "", "human")
	press(f, NavDown, NavConfirm)  // Simul of 2
	press(f, NavRight, NavConfirm) // leader: boss (1)
	press(f, NavRight, NavRight)   // cursor on d (3)
	press(f, NavCancel)
	if f.member != 0 || f.Cursor != 1 || f.TeamMenuOpen() {
		t.Fatalf("member = %d, cursor = %d, open = %v, want the leader's pick with the cursor back on boss", f.member, f.Cursor, f.TeamMenuOpen())
	}
	press(f, NavCancel)
	if !f.TeamMenuOpen() || f.Picking != 0 {
		t.Errorf("open = %v, picking = %d, want side 0's menu", f.TeamMenuOpen(), f.Picking)
	}
}

func TestTeamSelect_CancelOnAThirdMemberGoesBackToTheSecondMembersPick(t *testing.T) {
	f := teamFlow(t, `["single", "simul"]`, "", "human")
	press(f, NavDown, NavRight, NavConfirm)  // Simul of 3
	press(f, NavConfirm)                     // leader a
	press(f, NavRight, NavRight, NavConfirm) // second: c (2)
	press(f, NavRight)                       // third hovers d
	press(f, NavCancel)
	if f.member != 1 || f.Cursor != 2 {
		t.Errorf("member = %d, cursor = %d, want the second member's pick (cursor on c)", f.member, f.Cursor)
	}
}

func TestTeamSelect_CancelInTheFirstSidesMenuLeavesTheSelect(t *testing.T) {
	f := teamFlow(t, `["single", "simul"]`, "", "human")
	press(f, NavCancel)
	if f.Screen != ScreenMainMenu {
		t.Errorf("screen = %v, want the main menu as for a select without team menu", f.Screen)
	}
}

func TestTeamSelect_CancelInTheSecondSidesMenuReturnsToTheFirstSide(t *testing.T) {
	f := teamFlow(t, "", `["single", "tag"]`, "human")
	press(f, NavConfirm) // side 0 picks
	if !f.TeamMenuOpen() || f.Picking != 1 {
		t.Fatalf("open = %v, picking = %d, want side 1's menu after side 0's pick", f.TeamMenuOpen(), f.Picking)
	}
	press(f, NavCancel)
	if f.TeamMenuOpen() || f.Picking != 0 || f.Cursor != 0 {
		t.Errorf("open = %v, picking = %d, cursor = %d, want side 0 on its pick", f.TeamMenuOpen(), f.Picking, f.Cursor)
	}
}

func TestTeamSelect_CPUSideMenuIsDrivenByPlayerOneWithTheEnemyTitle(t *testing.T) {
	f := teamFlow(t, `["single", "tag"]`, `["single", "turns"]`, "cpu")
	if f.TeamMenuEnemy() {
		t.Error("player 1's own menu has the enemy title")
	}
	press(f, NavConfirm) // side 0: Single
	press(f, NavConfirm) // its character
	if !f.TeamMenuOpen() || f.Picking != 1 || !f.TeamMenuEnemy() {
		t.Fatalf("open = %v, picking = %d, enemy = %v, want side 1's menu with the enemy title", f.TeamMenuOpen(), f.Picking, f.TeamMenuEnemy())
	}
	press(f, NavDown, NavRight, NavConfirm, NavConfirm, NavRight, NavConfirm) // Turns of 3? Right stays within 2..4: 3
	if f.Teams[1] != (Team{Mode: mode.TeamTurns, Size: 3}) {
		t.Errorf("enemy team = %+v, want Turns of 3 chosen by the pad driving", f.Teams[1])
	}
}

func TestTeamSelect_PlayerTwoSetAsCPUOnTheSetupGetsTheEnemyTitle(t *testing.T) {
	f := teamFlow(t, "", `["single", "simul"]`, "humanOrCpu")
	f.Player2CPU = true
	press(f, NavConfirm)
	if !f.TeamMenuEnemy() {
		t.Error("a side set to CPU by the setup has the own title")
	}
}

func TestTeamSelect_CursorsShowTheMembersPickedAndTheHoveredOne(t *testing.T) {
	f := teamFlow(t, `["single", "simul"]`, "", "human")
	press(f, NavDown, NavRight, NavConfirm) // Simul of 3
	press(f, NavRight, NavConfirm)          // leader boss (1)
	press(f, NavRight)                      // hovering c (2) for member 2
	got := f.SelectCursors()[0]
	if got.Team != 2 || got.Members[0] != 1 || got.Members[1] != 2 {
		t.Errorf("cursor = %+v, want 2 members shown: boss picked, c hovered", got)
	}
	press(f, NavConfirm, NavRight, NavConfirm)
	got = f.SelectCursors()[0]
	if got.Team != 3 || got.Members != [4]int{1, 2, 3, 0} {
		t.Errorf("cursor = %+v, want the three picked members", got)
	}
	if single := f.SelectCursors()[1]; single.Team != 0 {
		t.Errorf("a single side shows %d team members, want 0", single.Team)
	}
}

func TestTeamSelect_ModeWithoutTeamMenuKeepsItsSingleTeams(t *testing.T) {
	f := rosterFlow(t, ``)
	press(f, NavConfirm, NavConfirm)
	single := Team{Mode: mode.TeamSingle, Size: 1}
	if f.Teams != [2]Team{single, single} || f.TeamMenuOpen() {
		t.Errorf("teams = %v, open = %v, want Single of one on both sides and no menu", f.Teams, f.TeamMenuOpen())
	}
	if f.Member(0, 0) != f.Picks[0] || f.Member(1, 0) != f.Picks[1] {
		t.Error("Member(side, 0) is not the side's pick")
	}
}

func TestTeamSelect_ArcadeLadderOpponentStaysSingle(t *testing.T) {
	f, _ := arcadeFlow(t, ladderSrc(`"count": 1`, pool2, "nextOpponent", "continue", arcadeFlowSteps...), scripted(t, 0, 0))
	pick(f, 0)
	if f.Screen != ScreenVersus || f.TeamMenuOpen() || f.Teams != [2]Team{singleTeam, singleTeam} {
		t.Errorf("screen = %v, menu open = %v, teams = %v, want the VS screen with Single of one on both sides", f.Screen, f.TeamMenuOpen(), f.Teams)
	}
}

func TestTeamSelect_ScreenpackOrderListsModesFirstAndTheCursorWalksIt(t *testing.T) {
	f := teamFlow(t, `["single", "simul", "turns", "tag"]`, "", "human")
	f.TeamOrder[0] = []mode.TeamMode{mode.TeamTag, "unknown", mode.TeamTurns}
	f.TeamHidden[0] = []mode.TeamMode{mode.TeamSimul}
	f.setPicker(0)
	if want := []mode.TeamMode{mode.TeamTag, mode.TeamTurns, mode.TeamSingle}; !slices.Equal(f.TeamChoices(), want) {
		t.Fatalf("choices = %v, want %v: ordered first, hidden left out, the rest after", f.TeamChoices(), want)
	}
	press(f, NavUp, NavUp, NavConfirm) // the cursor starts on single, the last
	if f.Teams[0].Mode != mode.TeamTag {
		t.Errorf("two steps up chose %v, want tag (the first in the order)", f.Teams[0].Mode)
	}
}

func TestTeamSelect_SoundsAreCuedOnTheTeamMenuScreen(t *testing.T) {
	f := teamFlow(t, `["single", "simul"]`, "", "human")
	f.DrainMenuCues(nil)
	press(f, NavDown, NavRight, NavConfirm)
	cues := f.DrainMenuCues(nil)
	want := []MenuCue{{SoundMove, TeamMenuScreens[0]}, {SoundValue, TeamMenuScreens[0]}, {SoundConfirm, TeamMenuScreens[0]}}
	if !slices.Equal(cues, want) {
		t.Errorf("cues = %+v, want %+v", cues, want)
	}
	press(f, NavRight)
	if cues = f.DrainMenuCues(nil); len(cues) != 1 || cues[0].Screen != "characterSelect" {
		t.Errorf("cue after the menu closed = %+v, want one on characterSelect", cues)
	}
}

func TestTeamSelect_CuesCarryTheSideWhoseMenuIsOpenIncludingTheEnemyMenu(t *testing.T) {
	f := teamFlow(t, `["single", "tag"]`, `["single", "turns"]`, "cpu")
	press(f, NavConfirm, NavConfirm) // side 0 picks single and its character: side 1's menu opens
	f.DrainMenuCues(nil)
	press(f, NavDown)
	cues := f.DrainMenuCues(nil)
	if want := []MenuCue{{SoundMove, "teamMenu2"}}; !slices.Equal(cues, want) {
		t.Errorf("cues on the enemy menu = %+v, want %+v: side 2's menu though player 1 drives it", cues, want)
	}
}

func TestSortRosters_MatesKeepTheirCharacters(t *testing.T) {
	f := teamFlow(t, `["simul"]`, "", "human") // roster a, boss, c, d, e
	f.Picks[0], f.mates[0] = 0, [3]int{2, 4, 0}
	f.Teams[0] = Team{Mode: mode.TeamSimul, Size: 3}
	f.SortRosters("folder", true, "folder", false) // descending: e, d, c, boss, a
	var names []string
	for i := range 3 {
		names = append(names, f.Chars[f.Member(0, i)].Name)
	}
	if !slices.Equal(names, []string{"a", "c", "e"}) {
		t.Errorf("members after the re-sort = %v, want a, c, e as before", names)
	}
}
