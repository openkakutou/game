package lifebarview

import (
	"github.com/openkakutou/engine/v2/match"
	"github.com/openkakutou/game/native/internal/game"
	"github.com/openkakutou/game/native/internal/mode"
	"github.com/openkakutou/lifebar"
)

// seat is what a layout slot draws: one fighter's bars.
type seat struct {
	name            string
	health, lifeMax int
	power           PowerLevel
	sheet           int
}

// member is a character of a Turns side, waiting or fought.
type member struct {
	name  string
	sheet int
}

// sideFrame is what a side's slots draw. Slot k of side s is the layout's
// player 2k+s+1.
type sideFrame struct {
	team   game.Team
	layout lifebar.TeamLayout
	// bars are the slots drawn, count of them: a Simul or Tag side's members
	// in order, a Single or Turns side's fighter on the field.
	bars  [match.MaxTeamSize]seat
	count int
	// sharedPower says the side's members draw on one power, shown by the first.
	sharedPower bool
	// members are a Turns side's characters in order (size of them), the first
	// out of them out of the fight; the next is on the field.
	members   [match.MaxTeamSize]member
	size, out int
}

// frame is everything the bars draw: the sides' slots, and the life meters
// by slot, which keep their state from frame to frame.
type frame struct {
	sides  [2]sideFrame
	meters [match.MaxPlayers]lifebar.Meter
}

// healthOf is the life of the fighter in slot.
func (fr *frame) healthOf(slot int) int {
	sf := &fr.sides[game.SideOfSlot(slot)]
	member := game.MemberOfSlot(slot)
	if member >= sf.count {
		return 0
	}
	return sf.bars[member].health
}

// teammate is a Turns teammate's place: its member and where it is drawn.
type teammate struct {
	pos    [2]int
	member int
	ko     bool
}

// teammates are the Turns teammates a side shows, the furthest first, as Ikemen
// GO draws them (FightScreenFace.drawTeammates, fightscreen.go:2024): from
// pos, spacing further for each, the members after the one on the field and
// then the ones that left, which koHide hides.
func (sf *sideFrame) teammates(koHide bool, pos, spacing [2]int) (out [match.MaxTeamSize]teammate, count int) {
	visible := sf.size - 1
	if koHide {
		visible -= sf.out
	}
	if visible <= 0 {
		return out, 0
	}
	x := pos[0] + spacing[0]*(visible-1)
	y := pos[1] + spacing[1]*(visible-1)
	for j := visible - 1; j >= 0; j-- {
		i := (j + sf.out + 1) % sf.size
		if i == sf.out {
			i = (i + 1) % sf.size
		}
		out[count] = teammate{pos: [2]int{x, y}, member: i, ko: i < sf.out}
		count++
		x -= spacing[0]
		y -= spacing[1]
	}
	return out, count
}

// collect reads the match into v's frame: for each side, its layout and the
// fighters its slots show (the member on the field for a Turns side).
func (v *View) collect(m *game.Match) {
	for side := range v.fr.sides {
		sf := &v.fr.sides[side]
		team := m.Team(side)
		if team != sf.team {
			sf.team, sf.layout = team, v.hud.TeamLayout(team)
		}
		sf.count = 1
		sf.size, sf.out = 0, 0
		sf.sharedPower = false
		switch team.Mode {
		case mode.TeamSimul, mode.TeamTag:
			sf.count = min(team.Size, match.MaxTeamSize, (len(sf.layout.Life)-side+1)/2)
			sf.sharedPower = m.PowerShared()
		case mode.TeamTurns:
			sf.size = min(team.Size, match.MaxTeamSize)
			sf.out = game.MemberOfSlot(m.SheetOf(side))
			for i := range sf.size {
				sheet := game.SlotOf(side, i)
				sf.members[i] = member{name: nameOf(m.Member(sheet)), sheet: sheet}
			}
		}
		for k := range sf.count {
			sf.bars[k] = seatOf(m, game.SlotOf(side, k))
		}
	}
}

// seatOf is what the fighter in slot shows.
func seatOf(m *game.Match, slot int) seat {
	st := m.FighterState(slot)
	return seat{
		name:    nameOf(m.Fighter(slot)),
		health:  st.Health,
		lifeMax: m.LifeMaxOf(slot),
		power:   PowerLevel{Value: float64(st.Power), Max: float64(m.PowerMaxOf(slot))},
		sheet:   m.SheetOf(slot),
	}
}

func nameOf(f *game.Fighter) string {
	if f == nil || f.Char == nil {
		return ""
	}
	if f.LifebarName == "" {
		return f.Char.Name
	}
	return f.LifebarName
}
