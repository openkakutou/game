package game

import (
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/match"
	"github.com/openkakutou/engine/v2/round"
	"github.com/openkakutou/lifebar/view"
)

// defaultClutchThreshold is clutch.threshold when no lifebar gives one
// (fightscreen.go:3313).
const defaultClutchThreshold = 10

// noteKnockOuts sets, for each fighter that has just lost its last life, how
// the other side wins the round: Ikemen GO sets it at each member's KO, so the
// one of the member that fell last stays (lifeSet, char.go:8968-8992).
func (m *Match) noteKnockOuts() {
	for slot := range match.MaxPlayers {
		if !m.Present(slot) || m.knockedOut[slot] || m.FighterState(slot).Health > 0 {
			continue
		}
		m.knockedOut[slot] = true
		winner := 1 - SideOfSlot(slot)
		m.roundWin[winner] = view.Win{Type: koWinType(slot, m.FighterContext(slot), m.roundWin[winner].Type)}
	}
}

// koWinType is the type of the win over the fighter of slot, whose last life
// just went: by its own hand or its team's, else by the hit that took it. before
// is the type so far, which a fighter that falls out of a hit state in an
// opponent's states leaves (char.go:8972-8977).
func koWinType(slot int, loser *evaluator.Context, before view.WinType) view.WinType {
	if loser.MoveType != 'H' {
		owner := slot
		if loser.InOpponentStates {
			owner = loser.StateOwner
		}
		return ownSideWinType(slot, owner, before)
	}
	hit := &loser.GetHit
	byHit := hitWinType(hit)
	if !hit.Active {
		return byHit
	}
	return ownSideWinType(slot, hit.StrikerSlot, byHit)
}

// ownSideWinType is the type of a win over the fighter of slot by the doing of
// by: itself, a member of its team, else otherwise.
func ownSideWinType(slot, by int, otherwise view.WinType) view.WinType {
	if by == slot {
		return view.WinSuicide
	}
	if SideOfSlot(by) == SideOfSlot(slot) {
		return view.WinTeammate
	}
	return otherwise
}

// hitWinType is the type of a win by the hit h.
func hitWinType(h *evaluator.GetHit) view.WinType {
	switch {
	case h.Guarded:
		return view.WinCheese
	case evaluator.IsHyper(h.Attr):
		return view.WinHyper
	case evaluator.IsSpecial(h.Attr):
		return view.WinSpecial
	case evaluator.IsThrow(h.Attr):
		return view.WinThrow
	}
	return view.WinNormal
}

// noteWinKind says whether the win of the decided round is a perfect or a
// clutch one. Ikemen GO asks at each tick until over.hittime has passed
// (roundEndDecision, called by stepRoundState at system.go:3385, 3541-3643) and
// keeps the first yes, but for a time over, which starts over each time. A draw,
// that both sides can win, has a kind for each: on time neither.
func (m *Match) noteWinKind(decided round.RoundResult) {
	if m.clock() == nil || m.clock().Intro() < -m.hitTime() {
		return
	}
	switch decided.Outcome {
	case round.OutcomeKO, round.OutcomeTimeout:
		m.noteSideWinKind(int(decided.Winner), decided)
	case round.OutcomeDoubleKO:
		m.noteSideWinKind(0, decided)
		m.noteSideWinKind(1, decided)
	case round.OutcomeTimeoutDraw:
		m.roundWin = [2]view.Win{{Type: view.WinTime}, {Type: view.WinTime}}
	}
}

// noteSideWinKind is noteWinKind for the win of the side winner.
func (m *Match) noteSideWinKind(winner int, decided round.RoundResult) {
	win := &m.roundWin[winner]
	if decided.Outcome == round.OutcomeTimeout {
		*win = view.Win{Type: view.WinTime}
	}
	if win.Perfect || win.Clutch {
		return
	}
	win.Perfect = m.everyLife(winner, func(life, most int) bool { return life >= most })
	if win.Perfect {
		return
	}
	ratio := float32(m.ClutchThreshold) / 100
	win.Clutch = m.everyLife(winner, func(life, most int) bool { return float32(life) <= float32(most)*ratio })
}

// everyLife reports that ok holds for the life and the most life of every
// member of side there is, but those a character made neutral.
func (m *Match) everyLife(side int, ok func(life, most int) bool) bool {
	for slot := side; slot < match.MaxPlayers; slot += 2 {
		if !m.Present(slot) || m.FighterState(slot).Side < 0 {
			continue
		}
		if !ok(m.FighterState(slot).Health, m.LifeMaxOf(slot)) {
			return false
		}
	}
	return true
}

// hitTime is over.hittime, 10 when the lifebar gives none (fightscreen.go:3307).
func (m *Match) hitTime() int {
	if m.timings.OverHitTime <= 0 {
		return 10
	}
	return m.timings.OverHitTime
}

// noteRoundWin adds the round's win to its winners' once over.hittime ticks have
// passed since the decision (system.go:3393), and at the round's end at the
// latest. The lifebar shows it from the win poses on (WinsShown).
func (m *Match) noteRoundWin(decided round.RoundResult, over bool) {
	if m.winNoted || decided.Outcome == round.OutcomeNone {
		return
	}
	if !over && m.clock().Intro() > -m.hitTime() {
		return
	}
	m.winNoted = true
	m.winsBefore = [2]int{len(m.Wins[0]), len(m.Wins[1])}
	before := m.before()
	for side, won := range decided.Winners(before.Draws, before.MaxDraws) {
		if won {
			m.Wins[side] = append(m.Wins[side], m.roundWin[side])
		}
	}
}

// WinsShown are side's wins as the lifebar's icons show them: the running
// round's comes with the win poses (system.go:3485-3494).
func (m *Match) WinsShown(side int) []view.Win {
	if m.winNoted && !m.roundOver && !m.posing() {
		return m.Wins[side][:m.winsBefore[side]]
	}
	return m.Wins[side]
}

// posing reports the win poses reached: over.wintime ticks into RoundState 4,
// which begins over.waittime ticks after the decision (system.go:3478-3485).
func (m *Match) posing() bool {
	return m.clock().Intro() <= -(m.timings.OverWaitTime + m.timings.OverWinTime)
}

// forgetRoundWin takes back the win of a round that is played again.
func (m *Match) forgetRoundWin() {
	if m.winNoted && !m.roundOver {
		for side, n := range m.winsBefore {
			m.Wins[side] = m.Wins[side][:n]
		}
	}
}
