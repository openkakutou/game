package game

import (
	"os"
	"testing"

	"github.com/openkakutou/engine/v2/match"
	"github.com/openkakutou/game/native/internal/mode"
)

func freeBattleFlow(t *testing.T) *Flow {
	t.Helper()
	fsys := os.DirFS(content)
	chars, _ := DiscoverCharacters(fsys, "chars")
	stages, _ := DiscoverStages(fsys, "stages")
	return inMode(t, NewFlow(fsys, chars, stages, DefaultLoader(fsys), []mode.Mode{builtInMode(t, "freebattle")}))
}

// toFreeMatch picks both fighters (player 2 one cell right), the stage, and skips the VS screen.
func toFreeMatch(t *testing.T, f *Flow) {
	t.Helper()
	f.Navigate(NavConfirm) // P1's team: Single
	f.Navigate(NavConfirm) // P1's pick
	f.Navigate(NavConfirm) // the opponent's team: Single
	f.Navigate(NavRight)
	f.Navigate(NavConfirm) // the opponent, picked by player 1
	if f.Screen != ScreenStage || f.Picks != [2]int{0, 1} {
		t.Fatalf("screen=%v picks=%v, want the stage screen with picks 0,1", f.Screen, f.Picks)
	}
	f.Navigate(NavConfirm) // stage: no match setup follows
	if f.Screen != ScreenVersus {
		t.Fatalf("screen=%v, want the VS screen straight after the stage", f.Screen)
	}
	f.Navigate(NavConfirm)
	if f.Screen != ScreenMatch {
		t.Fatalf("screen=%v msg=%q, want the match", f.Screen, f.Message)
	}
}

func TestFreeBattle_PlayerOnePicksBothFightersThenFightsACPUOpponentWithTheDefaultRules(t *testing.T) {
	f := freeBattleFlow(t)
	toFreeMatch(t, f)
	if f.cpus[0] != nil || f.cpus[1] == nil {
		t.Errorf("cpus = %v, want player 1 human and player 2 CPU-driven", f.cpus)
	}
	if s := f.Setup(); s.Rounds != 3 || s.TimeLimitSeconds != 99 {
		t.Errorf("setup = %+v, want 3 rounds and 99 seconds", s)
	}
}

func TestFreeBattle_TheOpponentsPickCarriesTheEnemyTitle(t *testing.T) {
	f := freeBattleFlow(t)
	press(f, NavConfirm, NavConfirm) // P1's team, P1's pick
	if f.Screen != ScreenSelect || f.Picking != 1 || !f.TeamMenuOpen() || !f.TeamMenuEnemy() {
		t.Errorf("screen=%v picking=%d enemy=%v, want side 2 picking with the enemy title", f.Screen, f.Picking, f.TeamMenuEnemy())
	}
}

func TestFreeBattle_AfterAWinOrALossTheSelectComesBackOnThePreviousPicks(t *testing.T) {
	for _, winner := range []match.Side{match.SideP1, match.SideP2} {
		f := freeBattleFlow(t)
		toFreeMatch(t, f)
		f.StageNo = 0
		finishMatch(t, f, winner)
		if f.Screen != ScreenSelect || f.Picking != 0 || f.Picks != [2]int{0, 1} {
			t.Fatalf("winner %v: screen=%v picking=%d picks=%v, want the select on player 1 with picks 0,1", winner, f.Screen, f.Picking, f.Picks)
		}
		if f.Cursor != viewPos(f.charView, 0) {
			t.Errorf("winner %v: cursor=%d, want it on player 1's previous pick", winner, f.Cursor)
		}
		press(f, NavConfirm, NavConfirm, NavConfirm) // P1's team, P1's pick, P2's team
		if f.Picking != 1 || f.Cursor != viewPos(f.charView, 1) {
			t.Errorf("winner %v: picking=%d cursor=%d, want player 2's cursor on its previous pick", winner, f.Picking, f.Cursor)
		}
	}
}

func TestFreeBattle_TeamsWork_SimulAgainstSingle(t *testing.T) {
	f := freeBattleFlow(t)
	press(f, NavDown, NavConfirm) // Simul of 2
	pick(f, 0)
	pick(f, 1) // members 0, 1
	if !f.TeamMenuOpen() || f.Picking != 1 || !f.TeamMenuEnemy() {
		t.Fatalf("open=%v picking=%d enemy=%v, want the enemy team menu", f.TeamMenuOpen(), f.Picking, f.TeamMenuEnemy())
	}
	press(f, NavUp, NavConfirm) // Single: the menu opens on Simul, player 1's mode
	pick(f, 2)
	if f.Teams[0] != (Team{Mode: mode.TeamSimul, Size: 2}) || !f.Teams[1].single() || f.Screen != ScreenStage {
		t.Errorf("teams = %+v, screen = %v, want Simul of 2 against Single, on the stage screen", f.Teams, f.Screen)
	}
}

func TestFreeBattle_TheOpponentsTeamMenuOpensOnPlayerOnesModeAndSize(t *testing.T) {
	f := freeBattleFlow(t)
	press(f, NavDown, NavRight, NavConfirm) // Simul of 3
	pick(f, 0)
	pick(f, 1)
	pick(f, 1)
	if !f.TeamMenuOpen() || f.Picking != 1 || f.TeamChoices()[f.TeamCursor] != mode.TeamSimul || f.TeamCount != 3 {
		t.Errorf("open=%v picking=%d cursor=%d count=%d, want side 2's menu on Simul of 3", f.TeamMenuOpen(), f.Picking, f.TeamCursor, f.TeamCount)
	}
}
