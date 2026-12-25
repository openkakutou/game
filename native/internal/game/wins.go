package game

import (
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/match"
	"github.com/openkakutou/engine/v2/round"
)

// WinType is how a round was won (Ikemen GO's WT_*).
type WinType int

const (
	WinNormal WinType = iota
	WinSpecial
	WinHyper
	WinCheese
	WinTime
	WinThrow
	WinSuicide
)

// Win is a round won, as the lifebar's win icons show it: its type, perfect
// when the winner lost no life.
// shortcut: the teammate and clutch types are not told apart.
type Win struct {
	Type    WinType
	Perfect bool
}

// koWinType is the type of a KO win over loser, by the hit that knocked it
// out (lifeSet, char.go:8968-8992): not in a hit state, a suicide; guarded,
// a cheese KO; else by the HitDef's attr: hyper, special, throw or normal.
func koWinType(loser *evaluator.Context) WinType {
	switch {
	case loser.MoveType != 'H':
		return WinSuicide
	case loser.GetHit.Guarded:
		return WinCheese
	case evaluator.IsHyper(loser.GetHit.Attr):
		return WinHyper
	case evaluator.IsSpecial(loser.GetHit.Attr):
		return WinSpecial
	case evaluator.IsThrow(loser.GetHit.Attr):
		return WinThrow
	}
	return WinNormal
}

// fullLife reports that every fighter of side on the field has its full life.
func (m *Match) fullLife(side int) bool {
	for slot := side; slot < match.MaxPlayers; slot += 2 {
		if m.Present(slot) && m.FighterState(slot).Health < m.LifeMaxOf(slot) {
			return false
		}
	}
	return true
}

// noteRoundWin adds the round's win to its winner's once over.hittime ticks have
// passed since the decision (system.go:3393), and at the round's end at the
// latest. The lifebar shows it from the win poses on (WinsShown).
func (m *Match) noteRoundWin(decided round.RoundResult, over bool) {
	if m.winNoted || decided.Outcome == round.OutcomeNone {
		return
	}
	hitTime := m.timings.OverHitTime
	if hitTime <= 0 {
		hitTime = defaultOverHitTime
	}
	if !over && m.clock().Intro() > -hitTime {
		return
	}
	m.winNoted = true
	m.winsBefore = [2]int{len(m.Wins[0]), len(m.Wins[1])}
	m.recordWin(decided)
}

// defaultOverHitTime is over.hittime when the lifebar gives none
// (fightscreen.go:3307).
const defaultOverHitTime = 10

// WinsShown are side's wins as the lifebar's icons show them: the running
// round's comes with the win poses (system.go:3485-3494).
func (m *Match) WinsShown(side int) []Win {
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

// recordWin adds the round won by r to its winner's wins.
func (m *Match) recordWin(r round.RoundResult) {
	if r.Outcome != round.OutcomeKO && r.Outcome != round.OutcomeTimeout {
		return
	}
	w := int(r.Winner)
	if w < 0 || w > 1 {
		return
	}
	t := WinTime
	if r.Outcome == round.OutcomeKO {
		loser := 1 - w
		t = koWinType(&m.runtime(SlotOf(loser, m.lastKO[loser])).Context)
	}
	m.Wins[w] = append(m.Wins[w], Win{Type: t, Perfect: m.fullLife(w)})
}
