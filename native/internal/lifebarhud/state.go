package lifebarhud

import (
	"fmt"

	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/match"
	"github.com/openkakutou/engine/v2/round"
	"github.com/openkakutou/game/native/internal/game"
	"github.com/openkakutou/game/native/internal/mode"
	"github.com/openkakutou/lifebar"
	"github.com/openkakutou/lifebar/view"
)

// noClock is the library's NoClock: a round clock that does not run, so no fade.
const noClock = -1

// Fill sets st to what the lifebar shows of f's match: the bars of each side,
// the portraits (faces gives their sizes), the clock, the round wins, the combo
// counters and the calls with the announcer's pacing. The messages are the
// match's: the lifebar's action messages of the round (game.Match.Messages).
func Fill(st *view.State, f *game.Flow, faces *view.Faces) {
	m := f.Match
	for side := range st.Sides {
		fillSide(&st.Sides[side], m, side)
	}
	st.Faces = *faces
	st.Seconds = SecondsLeft(m.Setup.TimeLimitSeconds, m.State.RoundTimer, m.Setup.TicksPerCount())
	st.Round = m.State.Round
	for side := range st.Wins {
		st.Wins[side] = st.Wins[side][:0]
		for _, w := range m.Wins[side] {
			st.Wins[side] = append(st.Wins[side], view.Win{Type: view.WinType(w.Type), Perfect: w.Perfect})
		}
		st.WinsNeeded[side] = m.WinsNeeded(side)
	}
	for side := range st.Combos {
		c := f.Combos[side]
		st.Combos[side] = view.Combo{Shown: c.Visible(f.Lifebar.Combo[side]), Hits: c.Hits, Damage: c.Damage, X: c.X, Percent: c.Percent, Changed: c.Changed}
	}
	// The ticks of the round drive the lifebar's fade in (the first drawn tick, 1,
	// is the darkest). shortcut: the fade out starts with the round's end, which
	// the engine does not tell yet; none is drawn.
	st.RoundTicks, st.FadeOutTicks = m.Ticks(), noClock
	fillCalls(st, f)
	for side := range st.Messages {
		st.Messages[side] = m.Messages(side)
	}
}

// fillCalls sets the calls showing and the winner they name.
func fillCalls(st *view.State, f *game.Flow) {
	result := f.Announcer.Result()
	for i, shown := range f.Announcer.Showing(f.Lifebar.Lifebar) {
		st.Calls[i] = view.Shown{Call: view.Call(shown.Call), Elapsed: shown.Elapsed}
	}
	st.Winner = int(result.Winner)
	st.WinnerNames = WinnerNames(f.Match, result, st.WinnerNames[:0])
}

// fillSide sets one side's team and the fighters its slots show: for a Turns
// side the member on the field in the first slot, and each member by name.
func fillSide(s *view.Side, m *game.Match, side int) {
	team := m.Team(side)
	s.Team = view.Team{Mode: lifebarMode(team.Mode), Size: team.Size}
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

// lifebarMode is the library's team mode of the game's.
func lifebarMode(m mode.TeamMode) lifebar.TeamMode {
	switch m {
	case mode.TeamSimul:
		return lifebar.Simul
	case mode.TeamTurns:
		return lifebar.Turns
	case mode.TeamTag:
		return lifebar.Tag
	}
	return lifebar.Single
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

// WinnerNames are the names of the round's winning team, in slot order from
// its first slot as Ikemen GO builds them (fightscreen.go:4242-4250: the slots
// of the team, sys.cgi[i].displayname): the first is the character in the
// team's first slot, so a Tag side keeps its first member after a switch and a
// Turns side shows the member on the field. Empty when the round has no winner:
// Winner is only set on a KO or a time over (round.RoundResult).
func WinnerNames(m *game.Match, r round.RoundResult, dst []string) []string {
	dst = dst[:0]
	if r.Outcome != round.OutcomeKO && r.Outcome != round.OutcomeTimeout {
		return dst
	}
	side := int(r.Winner)
	if side < 0 || side > 1 {
		return dst
	}
	var last *game.Fighter
	for member := range match.MaxTeamSize {
		slot := game.SlotOf(side, member)
		fighter := m.Fighter(slot)
		if !m.Present(slot) || fighter == nil || fighter.Char == nil || fighter == last {
			continue
		}
		dst = append(dst, fighter.Char.Name)
		last = fighter
	}
	return dst
}

// hitOf is Ikemen GO's getHit of a fighter (fightscreen.go:558): it has received
// hits or is in a hit reaction (movetype H), and is not KO'd over. The lifebar's
// trailing life waits while it holds.
func hitOf(ctx *evaluator.Context) view.HitState {
	if (ctx.ReceivedHits != 0 || ctx.MoveType == 'H') && !ctx.OverKO {
		return view.HitYes
	}
	return view.HitNot
}
