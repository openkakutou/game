package lifebarhud

import (
	"fmt"

	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/match"
	"github.com/openkakutou/game/native/internal/game"
	"github.com/openkakutou/game/native/internal/mode"
	"github.com/openkakutou/lifebar/view"
)

// Fill sets st to what the lifebar shows of f's match: the bars of each side,
// the portraits (faces gives their sizes), the clock, the combo counters, and
// the calls with the round wins and all they read (game.Flow.FillCalls), and what shows in some modes only (game.Flow.FillMode). The messages are the
// match's: the lifebar's action messages of the round (game.Match.Messages).
func Fill(st *view.State, f *game.Flow, faces *view.Faces) {
	m := f.Match
	for side := range st.Sides {
		fillSide(&st.Sides[side], m, side)
	}
	st.Faces = *faces
	st.Seconds = SecondsLeft(m.Setup.TimeLimitSeconds, m.State.RoundTimer, m.Setup.TicksPerCount())
	for side := range st.Combos {
		c := f.Combos[side]
		st.Combos[side] = view.Combo{Shown: c.Visible(f.Lifebar.Combo[side]), Hits: c.Hits, Damage: c.Damage, X: c.X, Percent: c.Percent, Changed: c.Changed}
	}
	// The ticks of the round drive the lifebar's fade in (the first drawn tick, 1,
	// is the darkest), the engine's count its fade out.
	st.RoundTicks, st.FadeOutTicks = m.Ticks(), m.FadeOutFrames()
	st.BarsHidden = m.BarsHidden()
	st.Hidden = hiddenOfMatch(m)
	f.FillCalls(st)
	f.FillMode(st)
	fillTexts(st, m)
	for side := range st.Messages {
		st.Messages[side] = m.Messages(side)
	}
}

// fillSide sets the fighters one side's slots show: for a Turns
// side the member on the field in the first slot, and each member by name.
func fillSide(s *view.Side, m *game.Match, side int) {
	team := m.Team(side)
	s.SharedPower = false
	s.Out = 0
	count := 1
	switch team.Mode {
	case mode.TeamSimul, mode.TeamTag:
		count = min(team.Size, match.MaxTeamSize)
		s.SharedPower = m.PowerShared()
	case mode.TeamTurns:
		s.Out = game.MemberOfSlot(m.SheetOf(side))
		for i := range min(team.Size, match.MaxTeamSize) {
			sheet := game.SlotOf(side, i)
			s.Members[i] = view.Member{Name: nameOf(m.Member(sheet)), Sheet: sheet}
		}
	}
	for k := range count {
		s.Fighters[k] = barFighter(m, game.SlotOf(side, k))
	}
}

// barFighter is what the fighter in slot shows.
func barFighter(m *game.Match, slot int) view.Fighter {
	st := m.FighterState(slot)
	ctx := m.FighterContext(slot)
	return view.Fighter{
		Hit:     hitOf(ctx),
		RedLife: ctx.RedLife, RedLifeOn: true,
		Name:    nameOf(m.Fighter(slot)),
		Life:    st.Health,
		LifeMax: m.LifeMaxOf(slot),
		Power:   view.PowerLevel{Value: float64(st.Power), Max: float64(m.PowerMaxOf(slot))},
		Sheet:   m.SheetOf(slot),
		Hidden:  hiddenBy(ctx),
	}
}

// partFlags are the AssertSpecial flags a fighter hides a part of its own lifebar with (FightScreen.draw, v1.0.0,
// fightscreen.go:5632-5828).
var partFlags = [...]struct {
	flag string
	part view.Parts
}{
	{"nolifebardisplay", view.PartLife},
	{"nopowerbardisplay", view.PartPower},
	{"noguardbardisplay", view.PartGuard},
	{"nostunbardisplay", view.PartStun},
	{"nofacedisplay", view.PartFace},
	{"nonamedisplay", view.PartName},
	{"nowinicondisplay", view.PartWinIcons},
	{"nocombodisplay", view.PartCombo},
	{"nolifebaraction", view.PartMessages},
}

// hiddenBy are the parts of its lifebar the fighter hides.
func hiddenBy(ctx *evaluator.Context) (hidden view.Parts) {
	for _, p := range partFlags {
		if ctx.Asserted.Has(p.flag) {
			hidden |= p.part
		}
	}
	return hidden
}

// hiddenOfMatch are the parts any fighter hides for all: the bars (fightscreen.go:5633) and the clock (5774).
func hiddenOfMatch(m *game.Match) (hidden view.Parts) {
	if m.FighterHidesBars() {
		hidden |= view.PartBars
	}
	if m.FighterHidesTime() {
		hidden |= view.PartTime
	}
	return hidden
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

// SecondsLeft is the counts left of a round timer of ticks, each ticksPerCount
// ticks long (60 by default), rounded up;
// view.NoTimeLimit without a time limit.
func SecondsLeft(limitSeconds, ticks, ticksPerCount int) int {
	if limitSeconds <= 0 {
		return view.NoTimeLimit
	}
	if ticksPerCount <= 0 {
		ticksPerCount = game.TickRateHz
	}
	return (ticks + ticksPerCount - 1) / ticksPerCount
}

// TimerText is the built-in timer's text: the seconds left over two digits,
// "--" without a time limit.
func TimerText(limitSeconds, ticks int) string {
	seconds := SecondsLeft(limitSeconds, ticks, game.TickRateHz)
	if seconds == view.NoTimeLimit {
		return "--"
	}
	return fmt.Sprintf("%02d", seconds)
}

// hitOf is Ikemen GO's getHit of a fighter (fightscreen.go:558): it has received
// hits or is in a hit reaction (movetype H), and is not KO'd over. The lifebar's
// trailing life waits while it holds. The hits of the last tick come a tick later (system.go:2879-2889).
func hitOf(ctx *evaluator.Context) view.HitState {
	if (ctx.BeforeHits.ReceivedHits != 0 || ctx.BeforeHits.InHitState) && !ctx.OverKO {
		return view.HitYes
	}
	return view.HitNot
}
