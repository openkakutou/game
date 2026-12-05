package game

import (
	"maps"
	"testing"

	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/engine/v2/match"
	"github.com/openkakutou/engine/v2/round"
	"github.com/openkakutou/game/native/internal/mode"
)

// coopSelect is a flow in the shipped mode id, on its first team menu (the
// fighter loads are the arcade fixtures').
func coopSelect(t *testing.T, id string, rand func(int) int) *Flow {
	t.Helper()
	f, _ := arcadeFlow(t, shippedMode(t, id), rand)
	return f
}

func zero(int) int { return 0 }

// chooseSimul confirms the team menu on Simul of count (Simul is its first entry).
func chooseSimul(f *Flow, count int) {
	for f.TeamCount < count {
		f.NavigateBy(NavRight, 0)
	}
	f.NavigateBy(NavConfirm, 0)
}

func TestCoopSelect_AMemberIsMovedAndConfirmedByItsPlayerOnly(t *testing.T) {
	f := coopSelect(t, "teamcoop", zero)
	chooseSimul(f, 2)
	// Member 1 is player 1's: the pads of players 3 and 4 do nothing.
	for _, other := range []int{2, 3} {
		f.NavigateBy(NavRight, other)
		f.NavigateBy(NavConfirm, other)
	}
	if f.Cursor != 0 || f.Picks[0] != 0 || f.member != 0 {
		t.Fatalf("a pad of another player moved or picked member 1: cursor %d, leader %d, member %d", f.Cursor, f.Picks[0], f.member)
	}
	f.NavigateBy(NavRight, 0)
	f.NavigateBy(NavConfirm, 0)
	if f.Picks[0] != 1 || f.member != 1 {
		t.Fatalf("leader = %d, member = %d, want player 1's pick b (1) and member 2 next", f.Picks[0], f.member)
	}
	// Member 2 is player 2's: the pads of players 3 and 4 do nothing.
	for _, other := range []int{2, 3} {
		f.NavigateBy(NavRight, other)
		f.NavigateBy(NavConfirm, other)
	}
	if f.Cursor != 1 || f.member != 1 {
		t.Fatalf("a pad of another player moved member 2's cursor to %d or picked (member %d)", f.Cursor, f.member)
	}
	f.NavigateBy(NavRight, 1)
	f.NavigateBy(NavConfirm, 1)
	if f.Member(0, 1) != 2 {
		t.Errorf("member 2 = %d, want c (2), moved by player 2", f.Member(0, 1))
	}
}

func TestCoopSelect_AMemberWhoseControllerIsMissingIsPickedByPlayer1(t *testing.T) {
	cases := []struct {
		name       string
		pad3       bool
		actor      int // the player whose input works for member 3
		deafPlayer int
	}{
		{"player 3 has a pad", true, 2, 0},
		{"player 3 has none", false, 0, 2},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			f := coopSelect(t, "teamcoop", zero)
			f.Pads[2] = c.pad3
			chooseSimul(f, 3)
			f.NavigateBy(NavConfirm, 0)
			f.NavigateBy(NavConfirm, 1) // members 1 and 2
			f.NavigateBy(NavRight, c.deafPlayer)
			f.NavigateBy(NavConfirm, c.deafPlayer)
			if f.member != 2 || f.Cursor != 0 {
				t.Fatalf("player %d moved or picked member 3: cursor %d, member %d", c.deafPlayer+1, f.Cursor, f.member)
			}
			f.NavigateBy(NavRight, c.actor)
			f.NavigateBy(NavConfirm, c.actor)
			if f.Member(0, 2) != 1 {
				t.Errorf("member 3 = %d, want b (1) picked by player %d", f.Member(0, 2), c.actor+1)
			}
		})
	}
}

func TestCoopSelect_VersusCoopGivesSide1PlayersOneAndThreeAndSide2PlayersTwoAndFour(t *testing.T) {
	f := coopSelect(t, "versuscoop", zero)
	f.Pads[2], f.Pads[3] = true, true
	chooseSimul(f, 2)
	// Players 1 and 2 share the menu device: either one's input (the
	// keyboard's is actor 0) picks for a member of player 1 or 2.
	for _, step := range []struct {
		side, actor int
		sharedMenu  bool
	}{{0, 0, true}, {0, 2, false}, {1, 1, true}, {1, 3, false}} {
		if f.Picking != step.side {
			t.Fatalf("picking side %d, want %d", f.Picking, step.side)
		}
		for other := range Players {
			if other != step.actor && !(step.sharedMenu && other < 2) {
				before := f.Cursor
				f.NavigateBy(NavRight, other)
				if f.Cursor != before {
					t.Fatalf("player %d moved the cursor of player %d's pick", other+1, step.actor+1)
				}
			}
		}
		f.NavigateBy(NavRight, step.actor)
		f.NavigateBy(NavConfirm, step.actor)
		if step.side == 0 && step.actor == 2 {
			chooseSimul(f, 2) // side 2's team menu
		}
	}
	if f.Screen != ScreenStage {
		t.Fatalf("screen = %v after four picks, want the stage select", f.Screen)
	}
}

func TestCoopSelect_TeamSizeIsBoundedByThePlayersSharingTheSide(t *testing.T) {
	for _, c := range []struct {
		id        string
		wantCount int
	}{{"teamcoop", 4}, {"survivalcoop", 4}, {"versuscoop", 2}} {
		f := coopSelect(t, c.id, zero)
		for range 5 {
			f.NavigateBy(NavRight, 0)
		}
		if f.TeamCount != c.wantCount {
			t.Errorf("%s: team size after five rights = %d, want %d", c.id, f.TeamCount, c.wantCount)
		}
	}
}

func TestTeamCoop_TheLadderCPUTeamIsChosenOnTheEnemyMenuAndDrawnAroundTheOpponent(t *testing.T) {
	f := coopSelect(t, "teamcoop", zero)
	chooseSimul(f, 2)
	f.NavigateBy(NavConfirm, 0)
	f.NavigateBy(NavRight, 1)
	f.NavigateBy(NavConfirm, 1)
	if !f.TeamMenuOpen() || !f.TeamMenuEnemy() {
		t.Fatalf("screen %v, menu open %v, enemy %v, want the enemy team menu after both members", f.Screen, f.TeamMenuOpen(), f.TeamMenuEnemy())
	}
	f.NavigateBy(NavConfirm, 0) // preset to the players' Simul of 2
	if f.Screen != ScreenVersus {
		t.Fatalf("screen = %v (%q), want the VS screen of the first fight", f.Screen, f.Message)
	}
	if want := (Team{Mode: mode.TeamSimul, Size: 2}); f.Teams != [2]Team{want, want} {
		t.Fatalf("teams = %+v, want a Simul of 2 on both sides", f.Teams)
	}
	mate := f.Member(1, 1)
	if mate == f.Picks[1] || mate == 0 || mate == 1 {
		t.Errorf("CPU mate = %d, want a character other than its leader %d and the players' a and b", mate, f.Picks[1])
	}
}

// coopMatch starts a match of kung fu men in the shipped mode id with teams,
// with the pads of players 3 and 4 as given.
func coopMatch(t *testing.T, id string, teams [2]Team, pads [2]bool) *Flow {
	t.Helper()
	f := teamMatchFlow(t, teams, false)
	f.Mode = builtInMode(t, id)
	f.Pads[2], f.Pads[3] = pads[0], pads[1]
	f.startMatch()
	if f.Match == nil {
		t.Fatalf("no match: screen %v, %q", f.Screen, f.Message)
	}
	return f
}

func held(buttons ...string) input.TickInput {
	in := input.TickInput{Buttons: map[string]bool{}}
	for _, b := range buttons {
		in.Buttons[b] = true
	}
	return in
}

func sameButtons(a, b input.TickInput) bool { return maps.Equal(a.Buttons, b.Buttons) }

func TestCoopMatch_EachMemberGetsItsPlayersHeldInputAndTheOtherSideStaysCPU(t *testing.T) {
	f := coopMatch(t, "teamcoop", [2]Team{{mode.TeamSimul, 3}, simul2}, [2]bool{true, false})
	f.Held[1], f.Held[2] = held("b"), held("c")
	slots := f.slotInputs([2]input.TickInput{held("a"), {}})
	for slot, want := range map[int]input.TickInput{SlotOf(0, 0): held("a"), SlotOf(0, 1): held("b"), SlotOf(0, 2): held("c")} {
		if !sameButtons(slots[slot], want) {
			t.Errorf("slot %d (side 1 member %d) input = %v, want %v", slot, MemberOfSlot(slot)+1, slots[slot].Buttons, want.Buttons)
		}
	}
	for _, slot := range []int{SlotOf(0, 0), SlotOf(0, 1), SlotOf(0, 2)} {
		if f.cpus[slot] != nil {
			t.Errorf("slot %d has a CPU, want a person", slot)
		}
	}
	for _, slot := range []int{SlotOf(1, 0), SlotOf(1, 1)} {
		if f.cpus[slot] == nil {
			t.Errorf("slot %d has no CPU, want the CPU side", slot)
		}
	}
}

func TestCoopMatch_AMemberWhoseControllerIsMissingIsPlayedByTheCPU(t *testing.T) {
	f := coopMatch(t, "teamcoop", [2]Team{{mode.TeamSimul, 3}, simul2}, [2]bool{false, false})
	f.Held[1], f.Held[2] = held("b"), held("c")
	slots := f.slotInputs([2]input.TickInput{held("a"), {}})
	if f.cpus[SlotOf(0, 1)] != nil || !sameButtons(slots[SlotOf(0, 1)], held("b")) {
		t.Errorf("member 2 (player 2 has a device): CPU %v, input %v, want a person on %v", f.cpus[SlotOf(0, 1)], slots[SlotOf(0, 1)].Buttons, held("b").Buttons)
	}
	cpu := SlotOf(0, 2)
	if f.cpus[cpu] == nil || !sameButtons(slots[cpu], f.cpuIn[cpu]) {
		t.Errorf("member 3 (player 3 has no device): CPU %v, input %v, want the CPU's %v", f.cpus[cpu], slots[cpu].Buttons, f.cpuIn[cpu].Buttons)
	}
	if got := f.Match.aiLevel(cpu); got != float64(f.Settings.Gameplay.Difficulty) {
		t.Errorf("member 3 plays at level %v, want the match difficulty %d", got, f.Settings.Gameplay.Difficulty)
	}
	if got := f.Match.aiLevel(SlotOf(0, 1)); got != 0 {
		t.Errorf("a person's member has AI level %v, want 0", got)
	}
}

func TestVersusCoop_Players1And3PlaySide1AndPlayers2And4PlaySide2(t *testing.T) {
	f := coopMatch(t, "versuscoop", [2]Team{simul2, simul2}, [2]bool{true, true})
	f.Held[2], f.Held[3] = held("c"), held("d")
	slots := f.slotInputs([2]input.TickInput{held("a"), held("b")})
	want := [match.MaxPlayers]input.TickInput{held("a"), held("b"), held("c"), held("d")} // slots 0 and 1 the leaders, 2 and 3 the second members
	for _, slot := range []int{0, 1, 2, 3} {
		if !sameButtons(slots[slot], want[slot]) || f.cpus[slot] != nil {
			t.Errorf("slot %d input = %v, CPU %v, want a person on %v", slot, slots[slot].Buttons, f.cpus[slot], want[slot].Buttons)
		}
	}
}

func TestVersusCoop_APlayerWithoutPadLeavesItsMemberToTheCPU(t *testing.T) {
	f := coopMatch(t, "versuscoop", [2]Team{simul2, simul2}, [2]bool{true, false})
	if f.cpus[SlotOf(0, 1)] != nil || f.cpus[SlotOf(1, 1)] == nil {
		t.Errorf("CPU on side 1 member 2 = %v, on side 2 member 2 = %v, want a person and the CPU", f.cpus[SlotOf(0, 1)], f.cpus[SlotOf(1, 1)])
	}
}

func TestMatch_WithoutCoopTheMatesStayCPUWhateverThePlayersHold(t *testing.T) {
	f := coopMatch(t, "teamversus", [2]Team{simul2, simul2}, [2]bool{true, true})
	f.Held[1], f.Held[2], f.Held[3] = held("b"), held("c"), held("d")
	slots := f.slotInputs([2]input.TickInput{held("a"), held("b")})
	for _, slot := range []int{SlotOf(0, 1), SlotOf(1, 1)} {
		if f.cpus[slot] == nil || !sameButtons(slots[slot], f.cpuIn[slot]) {
			t.Errorf("slot %d: CPU %v, input %v, want the CPU's %v", slot, f.cpus[slot], slots[slot].Buttons, f.cpuIn[slot].Buttons)
		}
	}
}

func TestSurvivalCoop_TheFirstPlayersLifeCarriesToTheNextFight(t *testing.T) {
	f := coopMatch(t, "survivalcoop", [2]Team{simul2, simul2}, [2]bool{})
	f.Match.fighterState(0).Health = 400
	f.carryLife()
	if got := f.Setup().Start[0].Life; got != 400 {
		t.Errorf("next fight starts player 1 at %d life, want the 400 the last one left", got)
	}
}

func TestCoopSelect_TheSharedMenuPicksAndCancelsTheMembersOfPlayers1And2(t *testing.T) {
	f := coopSelect(t, "teamcoop", zero)
	chooseSimul(f, 2)
	// The keyboard and the web send both players' menu input as actor 0.
	f.NavigateBy(NavConfirm, 0)
	f.NavigateBy(NavRight, 0)
	f.NavigateBy(NavConfirm, 0)
	if f.Member(0, 1) != 1 || !f.TeamMenuEnemy() {
		t.Fatalf("member 2 = %d, enemy menu %v, want player 2's pick b (1) made from the shared menu", f.Member(0, 1), f.TeamMenuEnemy())
	}
	f.NavigateBy(NavCancel, 0)
	f.NavigateBy(NavCancel, 0)
	if f.member != 0 || f.TeamMenuEnemy() {
		t.Errorf("member = %d, enemy menu %v after two cancels, want back on member 1", f.member, f.TeamMenuEnemy())
	}
}

func TestCoopSelect_TheSharedMenuCancelsAMemberOfAPlayerWithAPad(t *testing.T) {
	f := coopSelect(t, "teamcoop", zero)
	f.Pads[2] = true
	chooseSimul(f, 3)
	f.NavigateBy(NavConfirm, 0)
	f.NavigateBy(NavConfirm, 1) // members 1 and 2
	f.NavigateBy(NavCancel, 0)  // member 3 is player 3's, the shared menu still backs out
	if f.member != 1 {
		t.Errorf("member = %d, want 1: the shared menu cancels whoever is picking", f.member)
	}
}

func TestVersusCoop_AKeyboardAloneReachesTheStageSelect(t *testing.T) {
	f := coopSelect(t, "versuscoop", zero)
	chooseSimul(f, 2)
	for range 2 { // side 1: players 1 and 3 (no pad: the shared menu)
		f.NavigateBy(NavConfirm, 0)
	}
	chooseSimul(f, 2)
	for range 2 {
		f.NavigateBy(NavConfirm, 0)
	}
	if f.Screen != ScreenStage {
		t.Fatalf("screen = %v after the four picks from the shared menu, want the stage select", f.Screen)
	}
}

func TestPause_APlayerWithAPadOpensTheMoveListOfTheirSide(t *testing.T) {
	for _, c := range []struct {
		id       string
		player   int
		wantSide int
	}{{"teamarcade", 2, 0}, {"teamcoop", 2, 0}, {"versuscoop", 3, 1}, {"versuscoop", 2, 0}} {
		f := moveListFlow(t)
		f.Mode = builtInMode(t, c.id)
		f.Pads[2], f.Pads[3] = true, true
		openMoveListBy(f, c.player)
		if !f.MoveListOpen() {
			t.Fatalf("%s player %d: the move list did not open", c.id, c.player+1)
		}
		wantTitle := map[int]string{0: "Alice", 1: "bob"}[c.wantSide]
		if got := f.MoveListTitle(); got != wantTitle {
			t.Errorf("%s player %d: move list of %q, want %q", c.id, c.player+1, got, wantTitle)
		}
	}
}

func TestCoopMatch_APersonsMemberKnockedOutLosesTheRoundOfASimulSide(t *testing.T) {
	f := coopMatch(t, "teamcoop", [2]Team{simul2, simul2}, [2]bool{})
	tickUntil(t, f, 2000, inFight(f))
	knockOut(f, SlotOf(0, 1)) // player 2's member (Ikemen GO system.go:3590: LoseOnKO with aiLevel 0)
	tickUntil(t, f, 3000, func() bool { return f.Match.RoundEnded() })
	if got := f.Match.LastRound; got.Outcome != round.OutcomeKO || got.Winner != match.SideP2 {
		t.Errorf("round = %+v, want a KO won by side 2", got)
	}
}

func TestSurvivalCoop_EveryMemberOfThePlayersSideKeepsItsOwnLife(t *testing.T) {
	f := coopMatch(t, "survivalcoop", [2]Team{simul2, simul2}, [2]bool{})
	f.Match.fighterState(SlotOf(0, 0)).Health = 400
	f.Match.fighterState(SlotOf(0, 1)).Health = 0 // KOed with the whole round time left: revived at 27.5% of its life max (start.lua:1735-1745)
	f.carryLife()
	f.startMatch()
	if f.Match == nil {
		t.Fatalf("no match: %q", f.Message)
	}
	for slot, want := range map[int]int{SlotOf(0, 0): 400, SlotOf(0, 1): 275} {
		if got := f.Match.FighterState(slot).Health; got != want {
			t.Errorf("slot %d starts the next fight at %d life, want %d", slot, got, want)
		}
	}
	if got, full := f.Match.FighterState(SlotOf(1, 1)).Health, f.Match.LifeMaxOf(SlotOf(1, 1)); got != full {
		t.Errorf("the CPU side's member starts at %d, want its full %d", got, full)
	}
}

// A KOed member of the players' side comes back with Ikemen GO's turns
// recovery (start.lua:1655-1661, 1735-1745): 27.5% of its life max scaled by
// the share of the round's time left, at least 1.
func TestSurvivalCoop_AKnockedOutMemberComesBackWithTheTimeLeftRecovery(t *testing.T) {
	f := coopMatch(t, "survivalcoop", [2]Team{simul2, simul2}, [2]bool{})
	mate := SlotOf(0, 1)
	if got := f.Match.LifeMaxOf(mate); got != 1000 {
		t.Fatalf("life max = %d, this test's numbers assume 1000", got)
	}
	f.Match.Setup.TimeLimitSeconds = 90
	f.Match.State.RoundTimer = 45 * TickRateHz // half of the 90 s left: round(0.5 * 275) = 138
	f.Match.fighterState(mate).Health = 0
	f.carryLife()
	if got := f.carriedLife[mate]; got != 138 {
		t.Errorf("KOed with half the time left, the member carries %d life, want 138", got)
	}
}

func TestSurvivalCoop_AMemberKnockedOutWithNoTimeLeftComesBackWith1Life(t *testing.T) {
	f := coopMatch(t, "survivalcoop", [2]Team{simul2, simul2}, [2]bool{})
	mate := SlotOf(0, 1)
	f.Match.Setup.TimeLimitSeconds = 90
	f.Match.State.RoundTimer = 0
	f.Match.fighterState(mate).Health = 0
	f.carryLife()
	if got := f.carriedLife[mate]; got != 1 {
		t.Errorf("KOed with no time left, the member carries %d life, want 1", got)
	}
}
