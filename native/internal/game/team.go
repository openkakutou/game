package game

import (
	"slices"

	"github.com/openkakutou/engine/v2/match"
	"github.com/openkakutou/game/native/internal/mode"
	sharedlifebar "github.com/openkakutou/lifebar"
)

// minTeamSize is the fewest fighters of a Simul, Turns or Tag team (the
// most is match.MaxTeamSize).
const minTeamSize = 2

// Team is how a side fights: its mode and its number of members.
type Team struct {
	Mode mode.TeamMode
	Size int
}

var singleTeam = Team{Mode: mode.TeamSingle, Size: 1}

// Member is the roster index of the i-th member of a side's team, leader
// first (the leader is Picks[side]); i is below Teams[side].Size.
func (f *Flow) Member(side, i int) int {
	if i == 0 {
		return f.Picks[side]
	}
	return f.mates[side][i-1]
}

func (f *Flow) setMember(side, i, roster int) {
	if i == 0 {
		f.Picks[side] = roster
		return
	}
	f.mates[side][i-1] = roster
}

// TeamMenuOpen is whether the character select shows the picking side's team
// menu, before its picks.
func (f *Flow) TeamMenuOpen() bool { return f.teamMenu }

// TeamChoices are the modes the picking side's team menu lists: the ones
// its mode offers that the screenpack does not hide, in TeamModes order. The
// slice is valid until the picker changes.
func (f *Flow) TeamChoices() []mode.TeamMode { return f.teamChoices }

// TeamMenuEnemy is whether the team menu is the opponent's, driven by player
// 1: the picking side is CPU-controlled.
func (f *Flow) TeamMenuEnemy() bool { return f.cpuSide(f.Picking) }

// cpuSide is whether side is driven by the CPU: its rule says so, or the
// match setup gave side 2 to it.
func (f *Flow) cpuSide(side int) bool {
	return f.Mode.Rules.Sides[side].Control == mode.ControlCPU || (side == 1 && f.Player2CPU)
}

// beginSide starts the picks of the picking side: its team menu when it
// offers a choice of team, else a single character.
func (f *Flow) beginSide() {
	offered := f.Mode.Rules.Sides[f.Picking].Teams
	f.teamChoices = f.appendChoices(f.teamChoices[:0], offered, f.TeamHidden[f.Picking], f.TeamOrder[f.Picking])
	if len(f.teamChoices) == 0 {
		// the screenpack hides everything the mode offers
		f.teamChoices = f.appendChoices(f.teamChoices, offered, nil, f.TeamOrder[f.Picking])
	}
	f.member = 0
	if len(f.teamChoices) == 0 || slices.Equal(f.teamChoices, []mode.TeamMode{mode.TeamSingle}) {
		f.Teams[f.Picking], f.teamMenu = singleTeam, false
		return
	}
	f.openTeamMenu()
}

// enemyMenu is whether the select shows the team menu of a CPU side the
// step has no picks for, after player 1's picks.
func (f *Flow) enemyMenu() bool {
	return f.Screen == ScreenSelect && f.pickPos >= len(f.Mode.Flow[f.Step].Sides)
}

// beginEnemyTeam opens, after the last pick of the step, the team menu of a
// ladder's CPU side that the step does not list, preset to player 1's team
// (Ikemen GO, start.lua:4134-4135 @ 54d4148a); false when that side offers no
// team to choose.
func (f *Flow) beginEnemyTeam() bool {
	sides := f.Mode.Flow[f.Step].Sides
	listed := slices.ContainsFunc(sides, func(name string) bool { return sideIndex(name) == 1 })
	if !f.isLadder() || listed {
		return false
	}
	last := f.Picking
	f.Teams[1] = f.Teams[0]
	f.Picking, f.pickPos = 1, len(sides)
	f.beginSide()
	if f.teamMenu {
		return true
	}
	f.Picking, f.pickPos = last, len(sides)-1
	return false
}

// presetCPUTeam presets the team of side 2 to player 1's when player 1 has
// just finished its picks and side 2, a CPU by the mode's rules, is picked next
// (Ikemen GO, start.lua:4125-4141 @ 54d4148a); the match setup's Player 2 CPU
// choice comes after the picks, so it presets nothing.
func (f *Flow) presetCPUTeam() {
	if f.Picking == 0 && f.Mode.Rules.Sides[1].Control == mode.ControlCPU {
		f.Teams[1] = f.Teams[0]
	}
}

// leaveEnemyMenu takes player 1 back to its last member's pick.
func (f *Flow) leaveEnemyMenu() {
	f.setPicker(len(f.Mode.Flow[f.Step].Sides) - 1)
	f.teamMenu = false
	f.member = f.Teams[f.Picking].Size - 1
	f.Cursor = viewPos(f.charView, f.Member(f.Picking, f.member))
}

// appendChoices appends the offered modes that are not hidden: the ordered
// ones first, then the others in TeamModes order.
func (f *Flow) appendChoices(dst, offered, hidden, order []mode.TeamMode) []mode.TeamMode {
	for _, list := range [2][]mode.TeamMode{order, mode.TeamModes} {
		for _, m := range list {
			if slices.Contains(offered, m) && !slices.Contains(hidden, m) && !slices.Contains(dst, m) {
				dst = append(dst, m)
			}
		}
	}
	return dst
}

// openTeamMenu shows the picking side's team menu on its chosen mode and
// count, Single and the smallest team the first time.
func (f *Flow) openTeamMenu() {
	team := f.Teams[f.Picking]
	f.teamMenu = true
	f.TeamCursor = max(0, slices.Index(f.teamChoices, team.Mode))
	f.TeamCount = max(minTeamSize, team.Size)
}

// hasTeamMenu is whether the picking side has a team to choose.
func (f *Flow) hasTeamMenu() bool {
	return len(f.teamChoices) > 1 || (len(f.teamChoices) == 1 && f.teamChoices[0] != mode.TeamSingle)
}

// TeamCounted is whether the team menu's highlighted mode has a number of
// fighters to choose (every mode but Single).
func (f *Flow) TeamCounted() bool { return f.teamChoices[f.TeamCursor] != mode.TeamSingle }

func (f *Flow) navTeamMenu(n Nav) {
	switch n {
	case NavUp:
		f.TeamCursor = wrap(f.TeamCursor, -1, len(f.teamChoices))
	case NavDown:
		f.TeamCursor = wrap(f.TeamCursor, 1, len(f.teamChoices))
	case NavLeft:
		f.setTeamCount(f.TeamCount - 1)
	case NavRight:
		f.setTeamCount(f.TeamCount + 1)
	case NavConfirm:
		f.confirmTeam()
	case NavCancel:
		f.cancelSide()
	}
}

// setTeamCount changes the number of fighters within its bounds, with the
// value sound.
func (f *Flow) setTeamCount(count int) {
	count = max(minTeamSize, min(f.teamMax(f.Picking), count))
	if !f.TeamCounted() || count == f.TeamCount {
		return
	}
	f.TeamCount = count
	f.cue(SoundValue)
}

// teamMax is the most fighters side's team has: match.MaxTeamSize, or for a
// co-op side one per player, shared between the two sides when both are co-op
// (Ikemen GO's numSimul and numTag cap, main.lua:2561-2600, 2710-2730 @
// 54d4148a).
func (f *Flow) teamMax(side int) int {
	rules := f.Mode.Rules
	switch {
	case !rules.Sides[side].Coop:
		return match.MaxTeamSize
	case rules.Sides[1-side].Coop:
		return Players / 2
	}
	return Players
}

// sharedMenu is whether the player's menu input comes from the menu device
// players 1 and 2 share: the keyboard and the web send both as player 1
// (actor 0), a second pad as player 2.
func sharedMenu(player int) bool { return player < 2 }

// pickerAccepts is whether the input of actor moves and confirms the picking
// member's cursor. A co-op member of player 1 or 2 takes the shared menu; one
// of player 3 or 4 takes its own pad, or the shared menu when that player has
// no device (Ikemen GO's coopqueue picks each member with its own player,
// start.lua:4155-4170 @ 54d4148a).
func (f *Flow) pickerAccepts(actor int) bool {
	player := f.Mode.Rules.CoopPlayer(f.Picking, f.member)
	if player < 0 {
		return true
	}
	if sharedMenu(player) || !f.HasDevice(player) {
		return sharedMenu(actor)
	}
	return actor == player
}

// cancelAccepts is whether the input of actor backs out of a pick: any pick
// is cancelled from the shared menu, a co-op member's own pad cancels it too.
func (f *Flow) cancelAccepts(actor int) bool {
	return sharedMenu(actor) || f.pickerAccepts(actor)
}

// confirmTeam chooses the highlighted mode and count and starts the picks.
func (f *Flow) confirmTeam() {
	team := singleTeam
	if f.TeamCounted() {
		team = Team{Mode: f.teamChoices[f.TeamCursor], Size: f.TeamCount}
	}
	f.Teams[f.Picking], f.teamMenu, f.member = team, false, 0
	if f.enemyMenu() {
		f.next()
		return
	}
	f.Cursor = viewPos(f.charView, f.Picks[f.Picking])
}

// engine is the team as the engine's team runner takes it: the one place the
// mode's team names map to its team modes.
func (t Team) engine() match.Team {
	switch t.Mode {
	case mode.TeamSimul:
		return match.Team{Mode: match.TeamSimul, Size: t.Size}
	case mode.TeamTurns:
		return match.Team{Mode: match.TeamTurns, Size: t.Size}
	case mode.TeamTag:
		return match.Team{Mode: match.TeamTag, Size: t.Size}
	}
	return match.Team{Mode: match.TeamSingle, Size: 1}
}

// TeamLayout is the layout the lifebar draws a side of team t with: the one place the
// mode's team names map to the lifebar's team modes.
func (h *HUDLifebar) TeamLayout(t Team) sharedlifebar.TeamLayout {
	switch t.Mode {
	case mode.TeamSimul:
		return h.Lifebar.Layout(sharedlifebar.Simul, t.Size)
	case mode.TeamTurns:
		return h.Lifebar.Layout(sharedlifebar.Turns, t.Size)
	case mode.TeamTag:
		return h.Lifebar.Layout(sharedlifebar.Tag, t.Size)
	}
	return h.Lifebar.Layout(sharedlifebar.Single, 1)
}

// single is whether the side has no team: Single, or too few members for one.
func (t Team) single() bool { return t.Mode == mode.TeamSingle || t.Size < minTeamSize }

// sideOfPlayer is the side the player's fighter is on: a co-op member's own
// side, else side 1 for player 2 and side 0 for the others (players 3 and 4
// play only in co-op modes, where they have a member).
func (f *Flow) sideOfPlayer(player int) int {
	for side := range f.Mode.Rules.Sides {
		for member := range match.MaxTeamSize {
			if f.Mode.Rules.CoopPlayer(side, member) == player {
				return side
			}
		}
	}
	if player == 1 {
		return 1
	}
	return 0
}
