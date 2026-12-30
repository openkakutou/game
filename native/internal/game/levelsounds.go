package game

import (
	"github.com/openkakutou/engine/v2/match"
	"github.com/openkakutou/game/native/internal/mode"
	sharedlifebar "github.com/openkakutou/lifebar"
)

// LevelSounds plays the sounds the lifebar gives the levels of its power bars. Its zero value is ready.
type LevelSounds struct {
	// power is what each fighter had after the last tick.
	power [match.MaxPlayers]int
	// sheets are the members on the field then, those of a Turns side change between two rounds.
	sheets [2]int
	// follows is false until a tick has been seen.
	follows bool
}

// Step queues the sounds of the levels reached in the tick m has just played. The first tick of a
// match has none, nor that of a round a new member of a Turns side enters: Ikemen GO runs a match again there
// (sys.matchTime, system.go:3989). A bar that is hidden stays silent (PowerBar.step, v1.0.0, fightscreen.go:996-1055).
// The members of a side that shares its power each sound it, as there.
// shortcut: Ikemen GO steps its bars before it looks for hits, so the power a blow gives sounds a tick later there;
// upgrade when the engine tells the power before the blows.
func (l *LevelSounds) Step(m *Match, lb *sharedlifebar.Lifebar) {
	sheets := [2]int{m.SheetOf(0), m.SheetOf(1)}
	silent := !l.follows || sheets != l.sheets || m.FighterHidesBars()
	l.follows, l.sheets = true, sheets
	for side := range 2 {
		team := m.Team(side)
		bars := lb.Layout(lifebarModes[team.Mode], team.Size).Power
		for member := range fightingMembers(team) {
			slot := SlotOf(side, member)
			owner := m.powerOwner(slot)
			before, now := l.power[slot], m.FighterState(owner).Power
			l.power[slot] = now
			if silent || slot >= len(bars) || m.FighterContext(owner).Asserted.Has("nopowerbardisplay") {
				continue
			}
			sound, plays := bars[slot].LevelSound(before, now, m.PowerMaxOf(slot))
			if plays {
				m.QueueLifebarSound(sound)
			}
		}
	}
}

// fightingMembers is how many members of t fight at once, each with a power bar.
func fightingMembers(t Team) int {
	if t.Mode == mode.TeamSimul || t.Mode == mode.TeamTag {
		return min(t.Size, match.MaxTeamSize)
	}
	return 1
}

// powerOwner is the slot whose power the fighter of slot spends: the first of a side that shares it.
func (m *Match) powerOwner(slot int) int {
	if m.PowerShared() {
		return slot % 2
	}
	return slot
}
