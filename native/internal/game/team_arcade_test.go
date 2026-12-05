package game

import (
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/openkakutou/engine/v2/match"
	"github.com/openkakutou/game/native/internal/mode"
	"github.com/openkakutou/stage"
)

const allTeams = `["single", "simul", "turns", "tag"]`

// poolABCDE is the opponent pool a b c d e (the boss is left out).
const poolABCDE = `{"characters": {"opponents": {"include": ["a", "b", "c", "d", "e"]}}}`

// teamLadderSrc is a Team Arcade-like mode: a ladder of count fights whose
// opponent pool is the roster rule, each side offering the team modes given
// as a JSON array ("" for none), the picks on side 1 only.
func teamLadderSrc(count int, roster, p1Teams, p2Teams string) string {
	teams := func(list string) string {
		if list == "" {
			return ""
		}
		return `, "teams": ` + list
	}
	return fmt.Sprintf(`{"formatVersion": 1, "id": "teamarcade", "name": "Team Arcade", "flow": [%s],
	"rules": {"sides": [{"control": "human", "characters": 1%s}, {"control": "cpu", "characters": 1%s}],
	"roster": %s, "rounds": 1, "timeLimitSeconds": 0, "opponents": {"kind": "ladder", "count": %d},
	"onWin": "nextOpponent", "onLose": "continue"}}`,
		strings.Join(arcadeFlowSteps, ","), teams(p1Teams), teams(p2Teams), roster, count)
}

func TestTeamArcade_EnemyMenuOpensAfterThePlayersLastMemberOnThePlayersChoice(t *testing.T) {
	f, _ := arcadeFlow(t, teamLadderSrc(1, poolABCDE, allTeams, `["simul", "turns"]`), scripted(t))
	press(f, NavDown, NavDown, NavRight, NavRight, NavConfirm) // Turns of 4
	pick(f, 0)
	pick(f, 1)
	pick(f, 1)
	if f.Screen != ScreenSelect || f.TeamMenuOpen() {
		t.Fatalf("screen = %v, menu open = %v, want the select still picking (3 of 4 members picked)", f.Screen, f.TeamMenuOpen())
	}
	pick(f, 1)
	if f.Screen != ScreenSelect || !f.TeamMenuOpen() || f.Picking != 1 || !f.TeamMenuEnemy() {
		t.Fatalf("screen = %v, open = %v, picking = %d, enemy = %v, want side 2's menu with the enemy title", f.Screen, f.TeamMenuOpen(), f.Picking, f.TeamMenuEnemy())
	}
	if want := []mode.TeamMode{mode.TeamSimul, mode.TeamTurns}; !slices.Equal(f.TeamChoices(), want) {
		t.Errorf("choices = %v, want the modes the file lists for side 2 %v", f.TeamChoices(), want)
	}
	// Ikemen GO presets the CPU team's mode and size to player 1's (start.lua:4134-4135).
	if f.TeamCursor != 1 || f.TeamCount != 4 {
		t.Errorf("cursor = %d, count = %d, want Turns (entry 1) of 4", f.TeamCursor, f.TeamCount)
	}
	if !f.SelectCursors()[0].Shown {
		t.Error("player 1's picks are not shown while the enemy menu is open")
	}
}

func TestTeamArcade_ConfirmingTheEnemyMenuDrawsTheLadder(t *testing.T) {
	f, _ := arcadeFlow(t, teamLadderSrc(1, poolABCDE, allTeams, allTeams), scripted(t, 0, 0, 0, 0, 0, 0))
	press(f, NavConfirm) // Single
	pick(f, 0)
	if !f.TeamMenuOpen() {
		t.Fatal("the enemy menu did not open")
	}
	press(f, NavDown, NavRight, NavConfirm) // Simul of 3
	if f.Screen != ScreenVersus || f.Teams[1] != (Team{Mode: mode.TeamSimul, Size: 3}) {
		t.Errorf("screen = %v (%q), enemy team = %+v, want the VS screen and Simul of 3", f.Screen, f.Message, f.Teams[1])
	}
}

func TestTeamArcade_CancellingTheEnemyMenuReturnsToThePlayersLastPick(t *testing.T) {
	f, _ := arcadeFlow(t, teamLadderSrc(1, poolABCDE, allTeams, allTeams), scripted(t))
	press(f, NavDown, NavConfirm) // Simul of 2
	pick(f, 0)
	pick(f, 2) // members a, c
	if !f.TeamMenuOpen() || f.Picking != 1 {
		t.Fatal("the enemy menu did not open")
	}
	press(f, NavCancel)
	if f.TeamMenuOpen() || f.Picking != 0 || f.member != 1 || f.Cursor != 2 {
		t.Errorf("open = %v, picking = %d, member = %d, cursor = %d, want side 0 on its second member's pick (cell 2)", f.TeamMenuOpen(), f.Picking, f.member, f.Cursor)
	}
	press(f, NavLeft, NavConfirm) // picks b instead
	if !f.TeamMenuOpen() || f.Member(0, 1) != 1 {
		t.Errorf("open = %v, second member = %d, want the enemy menu again after picking b", f.TeamMenuOpen(), f.Member(0, 1))
	}
}

func TestTeamArcade_EachFightsTeamHasTheOpponentAsLeaderAndDrawsTheRestFromThePool(t *testing.T) {
	// Player 1: Simul of a, b. Opponent pool a-e; the ladder candidates are the pool
	// less both of player 1's members: [2 3 4], whose Fisher-Yates with draws 0, 0
	// gives [3 4 2], so the one fight is d. Its mates come from the pool less
	// player 1's a and b and the leader d: [2 4]; draws 1 then 0 give [4 2].
	// The stage is the last draw.
	f, _ := arcadeFlow(t, teamLadderSrc(1, poolABCDE, allTeams, allTeams), scripted(t, 0, 0, 1, 0, 2))
	press(f, NavDown, NavConfirm)
	pick(f, 0)
	pick(f, 1)
	press(f, NavRight, NavConfirm) // enemy: Simul of 3
	if f.Screen != ScreenVersus {
		t.Fatalf("screen = %v (%q), want the VS screen", f.Screen, f.Message)
	}
	if got, want := members(f, 1), []int{3, 4, 2}; !slices.Equal(got, want) {
		t.Errorf("CPU team = %v, want %v", got, want)
	}
	if f.StageNo != 2 {
		t.Errorf("stage = %d, want 2", f.StageNo)
	}
}

func TestTeamArcade_APoolTooShortRepeatsCharactersToFillTheTeam(t *testing.T) {
	// Pool b, c; player 1 is Single a; the fight is c. Mates from [b] (leader c
	// left out): b; then nobody is left, so b is drawn again: the repeats come from the same set, without the
	// leader or player 1's team (start.lua:2300, 2317-2319 @ 54d4148a).
	// The ladder draw 0 makes c the leader; every later draw takes the last
	// candidate, so a refill that offered c again would pick it.
	draws := 0
	rand := func(n int) int {
		draws++
		if draws == 1 {
			return 0
		}
		return n - 1
	}
	f, _ := arcadeFlow(t, teamLadderSrc(1, pool2, `["single"]`, `["tag"]`), rand)
	pick(f, 0)
	press(f, NavRight, NavConfirm) // enemy: Tag of 3
	if got, want := members(f, 1), []int{2, 1, 1}; !slices.Equal(got, want) {
		t.Errorf("CPU team = %v, want %v: c leads, b twice", got, want)
	}
}

func TestTeamArcade_TheNextFightDrawsANewTeamLedByTheNextOpponent(t *testing.T) {
	// Pool b, c, d; player 1 Single a. Ladder of 2: candidates [1 2 3], draws 0, 0
	// give [2 3 1], the ladder [c d]. Fight 1 (c), Simul of 2: mates from [b d],
	// draw 1 gives d; stage 0. Fight 2 (d): mates from [b c], draw 0 gives b; stage 1.
	pool := `{"characters": {"opponents": {"include": ["b", "c", "d"]}}}`
	f, _ := arcadeFlow(t, teamLadderSrc(2, pool, `["single"]`, `["simul"]`), scripted(t, 0, 0, 1, 0, 0, 1))
	pick(f, 0)
	press(f, NavConfirm) // enemy: Simul of 2
	if got, want := members(f, 1), []int{2, 3}; !slices.Equal(got, want) {
		t.Fatalf("fight 1 team = %v, want %v", got, want)
	}
	f.Navigate(NavConfirm)
	finishMatch(t, f, match.SideP1)
	if got, want := members(f, 1), []int{3, 1}; !slices.Equal(got, want) {
		t.Errorf("fight 2 team = %v, want %v", got, want)
	}
}

func TestTeamArcade_ContinueFightsTheSameTeamAgain(t *testing.T) {
	pool := `{"characters": {"opponents": {"include": ["b", "c", "d"]}}}`
	f, _ := arcadeFlow(t, teamLadderSrc(2, pool, `["single"]`, `["simul"]`), scripted(t, 0, 0, 1, 0))
	pick(f, 0)
	press(f, NavConfirm)
	before := slices.Clone(members(f, 1))
	f.Navigate(NavConfirm) // VS screen to the match
	finishMatch(t, f, match.SideP2)
	if f.Screen != ScreenContinue {
		t.Fatalf("screen = %v (%q), want the continue screen", f.Screen, f.Message)
	}
	f.Navigate(NavConfirm) // Yes
	if after := members(f, 1); !slices.Equal(after, before) || f.Screen != ScreenMatch {
		t.Errorf("screen = %v, team after the continue = %v, want %v again in a match", f.Screen, after, before)
	}
}

func TestTeamArcade_ALadderWhoseCPUSideOffersNoTeamHasNoEnemyMenu(t *testing.T) {
	f, _ := arcadeFlow(t, teamLadderSrc(1, pool2, allTeams, ""), scripted(t, 0, 0))
	press(f, NavConfirm) // Single
	pick(f, 0)
	if f.Screen != ScreenVersus || f.TeamMenuOpen() || f.Teams[1] != singleTeam {
		t.Errorf("screen = %v, menu open = %v, enemy team = %+v, want the VS screen and a single opponent", f.Screen, f.TeamMenuOpen(), f.Teams[1])
	}
}

func TestTeamArcade_NoCharacterOfThePlayersTeamIsFought(t *testing.T) {
	// Player 1: Simul of a, b; pool a-e, a ladder of 3. Ikemen GO takes every
	// picked character out of the available ones (start.lua:2256, 2280), so
	// the ladder is drawn from c, d, e only, whatever the draws.
	f, _ := arcadeFlow(t, teamLadderSrc(3, poolABCDE, allTeams, `["single"]`), func(n int) int { return n - 1 }) // no swap: candidates stay in roster order
	press(f, NavDown, NavConfirm)
	pick(f, 0)
	pick(f, 1)
	press(f, NavConfirm) // enemy menu: Single (the preset is Simul)
	if len(f.ladder) != 3 {
		t.Fatalf("ladder = %v, want 3 fights", f.ladder)
	}
	if want := []int{2, 3, 4}; !slices.Equal(f.ladder, want) {
		t.Errorf("ladder = %v, want %v, none of player 1's team", f.ladder, want)
	}
}

// bossSrc is teamLadderSrc with the final boss.
func bossSrc(roster string) string {
	return strings.Replace(teamLadderSrc(1, roster, `["single"]`, `["simul"]`), `"count": 1`, `"count": 1, "final": "boss"`, 1)
}

func TestTeamArcade_TheFinalLeadsItsTeamAndNeverJoinsAnEarlierOne(t *testing.T) {
	// Pool b, c, boss (the boss is the final, fought last); player 1 Single a;
	// every draw takes the last cell, so the ladder is b then boss. The enemy
	// team is Simul of 2.
	pool := `{"characters": {"opponents": {"include": ["b", "c", "boss"]}}}`
	f, _ := arcadeFlow(t, bossSrc(pool), func(n int) int { return n - 1 })
	pick(f, 0)
	press(f, NavConfirm)
	if got, want := members(f, 1), []int{1, 2}; !slices.Equal(got, want) {
		t.Fatalf("fight 1 team = %v, want %v: b leading, c the only mate (no boss)", got, want)
	}
	f.Navigate(NavConfirm)
	finishMatch(t, f, match.SideP1)
	if got, want := members(f, 1), []int{5, 2}; !slices.Equal(got, want) {
		t.Errorf("last fight team = %v, want the boss leading and c", got)
	}
}

func TestTeamArcade_AFinalThatIsTheWholePoolStillGetsATeam(t *testing.T) {
	// The only opponent is the final: no pool is left less the final, so the
	// team is drawn with the final in and repeats it.
	pool := `{"characters": {"opponents": {"include": ["boss"]}}}`
	f, _ := arcadeFlow(t, bossSrc(pool), scripted(t, 0, 0, 0))
	pick(f, 0)
	press(f, NavConfirm)
	if f.Screen != ScreenVersus {
		t.Fatalf("screen = %v (%q), want the VS screen", f.Screen, f.Message)
	}
	if got, want := members(f, 1), []int{5, 5}; !slices.Equal(got, want) {
		t.Errorf("CPU team = %v, want %v", got, want)
	}
}

func TestTeamArcade_AFinalWithNoPoolAtAllFightsAlone(t *testing.T) {
	// The roster rule leaves every character but the boss out of the pool, and
	// the boss is not in it: the final leads a team with nobody to join it.
	pool := `{"characters": {"opponents": {"exclude": ["a", "b", "c", "d", "e", "boss"]}}}`
	f, _ := arcadeFlow(t, bossSrc(pool), scripted(t, 0, 0, 0))
	pick(f, 0)
	press(f, NavConfirm)
	if f.Screen != ScreenVersus {
		t.Fatalf("screen = %v (%q), want the VS screen", f.Screen, f.Message)
	}
	if got, want := members(f, 1), []int{5}; !slices.Equal(got, want) {
		t.Errorf("CPU team = %v, want the boss alone %v", got, want)
	}
}

func TestTeamArcade_RestartFromThePauseMenuKeepsTheTeamWithoutADraw(t *testing.T) {
	pool := `{"characters": {"opponents": {"include": ["b", "c", "d"]}}}`
	draws := 0
	scriptedDraws := scripted(t, 0, 0, 1, 0)
	f, _ := arcadeFlow(t, teamLadderSrc(2, pool, `["single"]`, `["simul"]`), func(n int) int {
		draws++
		return scriptedDraws(n)
	})
	pick(f, 0)
	press(f, NavConfirm)
	f.Navigate(NavConfirm)
	before, drawn := slices.Clone(members(f, 1)), draws
	f.Navigate(NavPause)
	f.Navigate(NavDown)
	f.Navigate(NavConfirm) // Restart
	if f.Screen != ScreenMatch || f.Paused {
		t.Fatalf("screen = %v, paused = %v, want the restarted match", f.Screen, f.Paused)
	}
	if after := members(f, 1); !slices.Equal(after, before) || draws != drawn {
		t.Errorf("team after the restart = %v with %d draws, want %v with %d", after, draws, before, drawn)
	}
}

// shippedMode is the source of a built-in mode file.
func shippedMode(t *testing.T, id string) string {
	t.Helper()
	src, err := os.ReadFile("../mode/" + id + ".jsonc")
	if err != nil {
		t.Fatal(err)
	}
	return string(src)
}

func TestTeamVersus_EachSideChoosesAnyOfTheFourTeamModesAndAMatchStarts(t *testing.T) {
	cases := []struct {
		name         string
		p1Downs      int // menu entries below Single
		p2Downs      int
		want1, want2 Team
	}{
		{"single against tag", 0, 3, Team{mode.TeamSingle, 1}, Team{mode.TeamTag, 2}},
		{"simul against turns", 1, 2, Team{mode.TeamSimul, 2}, Team{mode.TeamTurns, 2}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			m, err := mode.Parse("teamversus.jsonc", []byte(shippedMode(t, "teamversus")))
			if err != nil {
				t.Fatal(err)
			}
			fsys := os.DirFS(contentWithShippedCommon(t, "kfm"))
			l := DefaultLoader(fsys, CommonFolder(fsys))
			l.Stage = func(string) (*stage.Stage, error) { return wideStage(), nil }
			chars := []Entry{{Name: "kfm", DefPath: "chars/kfm/kfm.def"}}
			stages := []Entry{{Name: "s0", DefPath: "s0"}}
			f := inMode(t, NewFlow(fsys, chars, stages, l, []mode.Mode{m}))
			for range c.p1Downs {
				f.Navigate(NavDown)
			}
			f.Navigate(NavConfirm)
			for range c.want1.Size {
				pick(f, 0)
			}
			for range c.p2Downs {
				f.Navigate(NavDown)
			}
			f.Navigate(NavConfirm)
			for range c.want2.Size {
				pick(f, 0)
			}
			for i := 0; i < 10 && f.Screen != ScreenMatch; i++ {
				f.Navigate(NavConfirm) // stage, setup, VS screen
			}
			if f.Screen != ScreenMatch {
				t.Fatalf("screen = %v (%q), want a match", f.Screen, f.Message)
			}
			if f.Teams != [2]Team{c.want1, c.want2} {
				t.Errorf("teams = %+v, want %+v", f.Teams, [2]Team{c.want1, c.want2})
			}
			if got1, got2 := f.Match.Team(0), f.Match.Team(1); got1 != c.want1 || got2 != c.want2 {
				t.Errorf("the match's teams = %+v and %+v, want %+v and %+v", got1, got2, c.want1, c.want2)
			}
		})
	}
}
