package game

import (
	"github.com/openkakutou/engine/v2/match"
	"github.com/openkakutou/engine/v2/round"
	"github.com/openkakutou/game/native/internal/mode"
	sharedlifebar "github.com/openkakutou/lifebar"
	"github.com/openkakutou/lifebar/view"
)

// maxDrawGames is Ikemen GO's Options.Match.MaxDrawGames, the draw games a side
// can have in a match (defaultConfig.ini:47). The game has no such option.
const maxDrawGames = 1

// callRules is the lifebar's view as the pacing of its calls needs it: the
// parsed fight.def alone, which holds every time and animation the calls read.
// The hosts have views of their own to draw, with the sprites and the fonts.
func (h *HUDLifebar) callRules() *view.View {
	if h.rules == nil {
		h.rules = view.New(h.Lifebar, sharedlifebar.Resources{}, nil)
	}
	return h.rules
}

// HasCalls reports a lifebar drawing its own round, fight and KO calls.
func (h *HUDLifebar) HasCalls() bool { return h.callRules().HasCalls() }

// stepRoundCalls has the lifebar's announcer run a displayed frame, and a tick
// of the match with it when tick is true, before the match steps: Ikemen GO
// runs them before the fighters and before it counts sys.intro (stepRoundState,
// system.go:3335-3341). Their sounds join the match's.
func (f *Flow) stepRoundCalls(tick bool) {
	if f.Lifebar == nil {
		return
	}
	clock, running := f.Match.roundClock()
	if !running {
		return
	}
	f.FillCalls(&f.callState)
	rules := f.Lifebar.callRules()
	rules.StepOutro(&f.announcer, &f.callState, clock)
	if tick {
		rules.StepCalls(&f.announcer, &f.callState, clock)
	}
	f.callSounds = f.announcer.DrainSounds(f.callSounds[:0])
	for _, ref := range f.callSounds {
		f.Match.QueueLifebarSound(ref)
	}
}

// FillCalls sets in st the calls showing and what they are chosen and written
// from: the teams, the rounds, who won and how, the names, and which sides the
// computer plays.
func (f *Flow) FillCalls(st *view.State) {
	m := f.Match
	st.Calls = f.announcer.Calls()
	st.Round = m.State.Round
	st.PersistRounds = f.isEndless()
	if st.PersistRounds {
		// The rounds of a survival run go on from fight to fight
		// (persistRoundCount, system.go:2495-2497).
		st.Round += m.Setup.Run.Matches
	}
	st.Draws = m.Progress.RoundsPlayed - m.Progress.Wins[0] - m.Progress.Wins[1]
	for side := range st.Sides {
		st.Sides[side].Team = m.Team(side).lifebar()
		st.Wins[side] = append(st.Wins[side][:0], m.WinsShown(side)...)
		st.WinsNeeded[side] = m.WinsNeeded(side)
		st.MaxDraws[side] = maxDrawGames
		st.AILevels[side] = float32(f.computerLevel(side))
	}
	st.WinnerNames, st.LoserNames = st.WinnerNames[:0], st.LoserNames[:0]
	st.Winner, st.RoundWin = 0, view.Win{}
	winner, won := winnerOf(m.DecidedResult())
	if !won {
		return
	}
	st.Winner, st.RoundWin = winner, m.roundWin[winner]
	st.WinnerNames = m.appendNames(st.WinnerNames, winner)
	st.LoserNames = m.appendNames(st.LoserNames, 1-winner)
}

// ikemenModes are the names Ikemen GO gives, in a lifebar's `enabled.` keys, to the modes whose id is another one
// (setGameMode, v1.0.0, external/script/main.lua); the others have the same.
var ikemenModes = map[string]string{"teamarcade": "arcade", "teamversus": "versus", "bonusgames": "bonus"}

// FillMode sets in st what the lifebar shows in the game modes it lists only: the match number, the time and the
// points of the run, the matches won.
func (f *Flow) FillMode(st *view.State) {
	st.Mode = f.ikemenMode()
	run := &f.Match.Setup.Run
	st.MatchNo, st.ElapsedTicks = run.Matches+1, run.Ticks+f.Match.FightTicks()
	st.Scores, st.WinCounts = f.Match.Scores(), run.WinCounts
	winner, won := f.Match.WonBy()
	if won {
		st.WinCounts[winner]++
	}
}

// ikemenMode is Ikemen GO's name of the mode being played, "" in the demo: it reads the `enabled.` keys before it
// names that mode, so that none shows there (f_demoStart, v1.0.0, external/script/main.lua:3485-3486).
func (f *Flow) ikemenMode() string {
	if f.inDemo {
		return ""
	}
	if f.quick != nil || f.Mode.ID == "" {
		return "quickvs" // or its replay, which names no mode
	}
	name, other := ikemenModes[f.Mode.ID]
	if other {
		return name
	}
	return f.Mode.ID
}

// winnerOf is the side that won the round r ends, false without one.
func winnerOf(r round.RoundResult) (side int, won bool) {
	if r.Outcome != round.OutcomeKO && r.Outcome != round.OutcomeTimeout {
		return 0, false
	}
	side = int(r.Winner)
	return side, side == 0 || side == 1
}

// appendNames appends to dst the names of side's fighters on the field or on
// standby, in slot order, as the win call writes them: sys.cgi[i].displayname
// of each player there is (fightscreen.go:4240-4254).
func (m *Match) appendNames(dst []string, side int) []string {
	for member := range match.MaxTeamSize {
		slot := SlotOf(side, member)
		fighter := m.Fighter(slot)
		if !m.Present(slot) || fighter == nil || fighter.Char == nil {
			continue
		}
		dst = append(dst, displayName(fighter.Char))
	}
	return dst
}

// lifebar is the team as the lifebar library says it.
func (t Team) lifebar() view.Team {
	return view.Team{Mode: lifebarModes[t.Mode], Size: t.Size}
}

// lifebarModes are the library's names of the team modes.
var lifebarModes = map[mode.TeamMode]sharedlifebar.TeamMode{
	mode.TeamSingle: sharedlifebar.Single,
	mode.TeamSimul:  sharedlifebar.Simul,
	mode.TeamTurns:  sharedlifebar.Turns,
	mode.TeamTag:    sharedlifebar.Tag,
}

// finishes are the library's names of how a round was decided.
var finishes = map[round.Outcome]view.Finish{
	round.OutcomeKO:          view.FinishKO,
	round.OutcomeDoubleKO:    view.FinishDKO,
	round.OutcomeTimeout:     view.FinishTO,
	round.OutcomeTimeoutDraw: view.FinishTODraw,
}

// roundClock is what the calls read of the match before a tick, and whether
// they run: not without a round clock (training), nor while a fighter asserts
// roundfreeze, a dialogue plays or the shutter of a skipped intro closes
// (FightScreenRound.act, fightscreen.go:3563-3632).
func (m *Match) roundClock() (clock view.RoundClock, running bool) {
	if m.clock() == nil || m.globalAsserted("roundfreeze") || m.dialogueActive() || m.shutterCloses() {
		return view.RoundClock{}, false
	}
	return view.RoundClock{
		Intro:      m.clock().Intro(),
		Finish:     finishes[m.DecidedResult().Outcome],
		SkipRound:  m.globalAsserted("skiprounddisplay"),
		SkipFight:  m.globalAsserted("skipfightdisplay"),
		SkipFinish: m.globalAsserted("skipkodisplay"),
		SkipWin:    m.globalAsserted("skipwindisplay"),
	}, true
}

// dialogueActive reports a character dialogue playing.
func (m *Match) dialogueActive() bool {
	if m.team != nil {
		return m.team.Dialogue().Active()
	}
	return m.runner != nil && m.runner.Dialogue().Active()
}

// shutterCloses reports the round held by the shutter of a skipped intro
// (fightscreen.go:3615). The engine does not tell it: it is the one hold of the
// intro that a step of its clock leaves unchanged, where the hold of the round
// call (Timings.CallTime) counts down.
func (m *Match) shutterCloses() bool {
	clock := m.clock()
	if clock.Intro() <= 0 || clock.Intro() > m.timings.CtrlTime {
		return false
	}
	next := *clock
	next.Step(false, false, false)
	return next == *clock
}

// globalAsserted reports a global AssertSpecial flag, which any fighter or
// helper raises for all.
func (m *Match) globalAsserted(flag string) bool {
	for slot := range match.MaxPlayers {
		if !m.Present(slot) {
			continue
		}
		rt := m.runtime(slot)
		if rt.Context.Asserted.Has(flag) {
			return true
		}
		for i := range rt.Helpers {
			if rt.Helpers[i].Context.Asserted.Has(flag) {
				return true
			}
		}
	}
	return false
}
