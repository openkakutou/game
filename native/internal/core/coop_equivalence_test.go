package core

import (
	"fmt"
	"testing"
)

// coopRequest is the menu input of a frame of the co-op session: the shared
// menu (players 1 and 2, the keyboard's actor 0) and player 3's pad, which is
// connected (its "p3" is carried) for the whole session; player 4 has none.
func coopRequest(menu, menu3 string) string {
	request := `{"p3":{}`
	if menu != "" {
		request += `,"menu":{"` + menu + `":true}`
	}
	if menu3 != "" {
		request += `,"menu3":{"` + menu3 + `":true}`
	}
	return request + `}`
}

// coopOpening is the title, Versus Co-op (menuDowns), side 1's team menu
// (Simul of 2) and its picks by players 1 (shared menu) and 3 (its pad), side
// 2's team menu and its picks by players 2 and 4 (no pad: the shared menu),
// then the stage, the setup and the VS screen.
func coopOpening(t *testing.T) []string {
	t.Helper()
	opening := []string{`{}`, menuRequest("confirm")}
	for _, nav := range menuDowns(t, "versuscoop") {
		opening = append(opening, menuRequest(nav))
	}
	return append(opening,
		menuRequest("confirm"),     // the mode: side 1's team menu
		coopRequest("confirm", ""), // Simul of 2
		coopRequest("confirm", ""), // player 1's pick
		coopRequest("", "confirm"), // player 3's pick, from its pad
		coopRequest("confirm", ""), // side 2's team menu: Simul of 2
		coopRequest("confirm", ""), // player 2's pick
		coopRequest("confirm", ""), // player 4 has no pad: the shared menu
		coopRequest("confirm", ""), coopRequest("confirm", ""),
	)
}

// coopMatchRequest is matchRequest with player 3 holding right while player
// 1's walking pattern goes on, and striking now and then.
func coopMatchRequest(i int) string {
	request := matchRequest(i)
	p3 := fmt.Sprintf(`"p3":{"right":%t,"left":%t,"buttons":{"a":%t}}`, (i/50)%2 == 0, (i/50)%2 == 1, i%19 == 0)
	return request[:len(request)-1] + "," + p3 + "}"
}

const coopFightFrom = 20

// TestEquivalence_CoopSessionWasmRepliesAsNative replays a Versus Co-op match
// where player 3 plays side 1's second member from its pad and player 4,
// without a pad, leaves side 2's to the CPU, natively and through core.wasm,
// with identical replies.
func TestEquivalence_CoopSessionWasmRepliesAsNative(t *testing.T) {
	node := requireNodeOnAmd64(t)
	mounts := teamSessionMounts(t)
	requests, native := playCoopNatively(t, mounts)
	replayThroughWasm(t, node, mounts, teamFlowReq, requests, native)
}

// playCoopNatively plays the co-op session and fails unless it reached the
// match with four fighters, player 3's member (slot 2) a person that moved
// and player 4's (slot 3) a CPU's.
func playCoopNatively(t *testing.T, mounts [][2]string) (requests, replies []string) {
	t.Helper()
	c := mountedCore(t, mounts, teamFlowReq)
	lowX, highX := 1e9, -1e9
	sawFour := false
	requests, replies = playUntilResults(t, c, coopOpening(t), coopFightFrom, coopMatchRequest, func(_ int, f sessionFrame) {
		if f.Match == nil || len(f.Match.Fighters) != 4 {
			return
		}
		sawFour = true
		x := c.flow.flow.Match.FighterState(2).Position.X
		lowX, highX = min(lowX, x), max(highX, x)
	})
	if !sawFour {
		t.Fatal("the match never had four fighters on the field")
	}
	persons := c.flow.flow.Match.Setup.Persons
	if !persons[2] || persons[3] {
		t.Errorf("persons = %v, want slot 2 (player 3's member) a person and slot 3 (player 4 has no pad) the CPU's", persons)
	}
	if highX-lowX < 20 {
		t.Errorf("player 3's member moved from x %v to %v, want it walked about by its pad", lowX, highX)
	}
	return requests, replies
}
