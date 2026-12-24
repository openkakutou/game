package game

import (
	"errors"
	"fmt"

	"github.com/openkakutou/engine/v2"
	"github.com/openkakutou/engine/v2/evaluator"
	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/engine/v2/match"
	"github.com/openkakutou/engine/v2/round"
	"github.com/openkakutou/game/native/internal/mode"
	"github.com/openkakutou/stage"
)

// SlotOf is the slot of member (from 0) of side: slots 0 and 1 are the two
// leaders, 2 and 3 the second members. A sheet, the index of a member among
// the match's characters, has the same numbering.
func SlotOf(side, member int) int { return member*2 + side }

// SideOfSlot is the side of a slot or sheet.
func SideOfSlot(slot int) int { return int(match.SideOfSlot(slot)) }

// MemberOfSlot is the member of its side that a slot or sheet is.
func MemberOfSlot(slot int) int { return slot >> 1 }

// TeamSide is one side of a team match: its team and its fighters, leader
// first. A Turns side lists every member, the first fights first.
type TeamSide struct {
	Team     Team
	Fighters []*Fighter
}

// NewTeamMatch assembles round 1 of a match where a side has a team, played
// by the engine's team runner; a one-on-one match is NewMatch's. A training
// session has no team.
func NewTeamMatch(sides [2]TeamSide, st *stage.Stage, setup Setup) (*Match, error) {
	if setup.Training {
		return nil, errors.New("a training session has no team")
	}
	m, err := newMatch(st, setup)
	if err != nil {
		return nil, err
	}
	var setups [2]engine.TeamSetup
	for side, ts := range sides {
		if len(ts.Fighters) != ts.Team.Size {
			return nil, fmt.Errorf("side %d: a team of %d with %d fighters", side+1, ts.Team.Size, len(ts.Fighters))
		}
		m.teams[side], m.members[side] = ts.Team, ts.Fighters
		if setups[side], err = m.teamSetup(side, ts); err != nil {
			return nil, err
		}
	}
	runner, err := engine.NewTeamRunner(setups, match.DefaultTeamOptions(), setup.RoundTimerTicks(), setup.roundTimings(), setup.Seed)
	if err != nil {
		return nil, err
	}
	runner.EndsMatch = m.matchEndsWith
	m.team = runner
	for side := range sides {
		m.winsNeeded[side] = m.winsFor(match.Side(side))
	}
	m.startPalRemaps()
	m.syncTeam()
	m.applyStart()
	m.syncState()
	m.startRound()
	return m, nil
}

// winsFor is the round wins side needs to win the match: the number of its
// opponent's members against a Turns side (Ikemen GO main.lua:1131-1145),
// else the setup's.
func (m *Match) winsFor(side match.Side) int {
	if wins, ok := m.team.TurnsMatchWins(side); ok {
		return wins
	}
	return m.Progress.RoundsToWin()
}

// WinsNeeded is the round wins side needs to win the match: the number of its
// opponent's members against a Turns side, else the setup's, the same for both
// sides.
func (m *Match) WinsNeeded(side int) int {
	if m.team != nil {
		return m.winsNeeded[side]
	}
	return m.Progress.RoundsToWin()
}

// RoundIsSingle reports the first round of a match each side wins with one
// round: both sides are on their decisive round (Ikemen GO's roundIsSingle,
// system.go:1986, 2536), which the lifebar's round.single call announces.
func (m *Match) RoundIsSingle() bool {
	if m.State.Round != 1 {
		return false
	}
	for side := range m.Wins {
		needed := m.WinsNeeded(side)
		if needed < 1 || len(m.Wins[side]) < needed-1 {
			return false
		}
	}
	return true
}

// teamSetup is side's team for the engine: its members at their starts and,
// for a Turns side, the members after the first in its queue. A Simul
// member a person plays loses the round alone when knocked out (Ikemen GO's
// Simul.LoseOnKO with aiLevel 0, system.go:3590, defaultConfig.ini:76 @
// 54d4148a).
func (m *Match) teamSetup(side int, ts TeamSide) (engine.TeamSetup, error) {
	setup := engine.TeamSetup{Team: ts.Team.engine()}
	for member, f := range ts.Fighters {
		if f == nil {
			return setup, fmt.Errorf("side %d: member %d has no fighter", side+1, member+1)
		}
		m.missing[SlotOf(side, member)] = f.Missing
		tm := engine.TeamMember{Program: f.Program, Start: m.memberStart(side, member, f)}
		tm.LoseOnKO = ts.Team.Mode == mode.TeamSimul && m.playedByPerson(side, member)
		if ts.Team.Mode == mode.TeamTurns && member > 0 {
			setup.Queue = append(setup.Queue, tm)
			continue
		}
		setup.Members = append(setup.Members, tm)
	}
	return setup, nil
}

// playedByPerson is whether a person plays the member: the first of a side
// that has no CPU level, or a co-op member whose player has a controller.
func (m *Match) playedByPerson(side, member int) bool {
	if m.Setup.Persons[SlotOf(side, member)] {
		return true
	}
	return member == 0 && m.Setup.AILevel[side] == 0
}

// memberStart is where a member starts a round: on the stage's start of its
// own slot (a partner PartnerSpacing behind the one before it, unless the stage
// says otherwise); a Turns member always at its side's first, it enters in its
// place.
func (m *Match) memberStart(side, member int, f *Fighter) match.FighterState {
	slot := SlotOf(side, member)
	if m.teams[side].Mode == mode.TeamTurns {
		slot = SlotOf(side, 0)
	}
	start := startedBy(StartingFighter(m.stage, slot), f.Program)
	start.Health = lifeOf(f)
	return start
}

// aiLevel is the level the CPU plays slot at, 0 for the fighter a person
// plays.
func (m *Match) aiLevel(slot int) float64 {
	if m.Setup.Persons[slot] {
		return 0
	}
	if MemberOfSlot(slot) > 0 {
		return m.Setup.MateAILevel
	}
	return m.Setup.AILevel[SideOfSlot(slot)]
}

// syncTeam takes what a new round of the team runner gives: the levels the
// fighters play at, their life and power caps, their animations and State.
func (m *Match) syncTeam() {
	ts := &m.team.Match.State
	for slot := range match.MaxPlayers {
		if !ts.IsPresent(slot) {
			continue
		}
		rt := &m.team.Match.Runtimes[slot]
		rt.Context.AILevel = m.aiLevel(slot)
		if fighter := m.Fighter(slot); fighter != nil {
			rt.Context.PalNo = fighter.PalNo()
		}
		if slot < 2 {
			m.LifeMax[slot] = ts.LifeMax[slot]
			m.PowerMax[slot] = rt.Context.PowerMax()
		}
		m.fighterAnims[slot] = animationsOf(m.Fighter(slot))
	}
	m.syncState()
}

// syncState has State follow the team runner: the first member of each side
// is the fighter the one-on-one reads (the bars, the combo counters).
func (m *Match) syncState() {
	if m.team == nil {
		return
	}
	ts := &m.team.Match.State
	m.State.Round, m.State.RoundTimer, m.State.RandSeed = ts.Round, ts.RoundTimer, ts.RandSeed
	m.State.PauseTime, m.State.SuperTime, m.State.SuperDarken = ts.PauseTime, ts.SuperTime, ts.SuperDarken
	m.State.Fighters = [2]match.FighterState{ts.Fighters[match.SideP1], ts.Fighters[match.SideP2]}
}

// resetTeam starts the next round of the team: the next member of a Turns
// side that lost the round comes in with the power of the one that left.
func (m *Match) resetTeam() error {
	if err := m.team.NextRound(); err != nil {
		return err
	}
	m.syncTeam()
	return nil
}

// advanceTeam runs one tick of the team runner and the round bookkeeping
// after it, as advance does for two fighters.
func (m *Match) advanceTeam(in *[match.MaxPlayers]input.TickInput, cfg engine.TickConfig) ([match.MaxPlayers][]evaluator.SoundEvent, error) {
	decidedBefore := m.team.Decided.Outcome != round.OutcomeNone
	if err := m.team.Step(*in, cfg); err != nil {
		return [match.MaxPlayers][]evaluator.SoundEvent{}, err
	}
	m.countFightTick(m.team.Last.FightTime)
	m.heldFrames = max(m.team.Frames-1, 0)
	m.syncState()
	m.noteKnockOuts()
	m.settleRound(m.team.Decided, decidedBefore, m.team.Over)
	return m.team.Last.Sounds, nil
}

// noteKnockOuts remembers, for each side, the member that fell last: Ikemen GO
// sets the win type at each member's KO, so the last one's stays (lifeSet,
// char.go:8968-8992).
func (m *Match) noteKnockOuts() {
	for slot := range match.MaxPlayers {
		if !m.Present(slot) || m.knockedOut[slot] || m.FighterState(slot).Health > 0 {
			continue
		}
		m.knockedOut[slot] = true
		m.lastKO[SideOfSlot(slot)] = MemberOfSlot(slot)
	}
}

// Present reports that slot holds a fighter on the field: slot 2k+side is
// member k of side (0 and 1 in a one-on-one match, where a slot is a side).
func (m *Match) Present(slot int) bool {
	if m.team != nil {
		return m.team.Match.State.IsPresent(slot)
	}
	return slot >= 0 && slot < 2
}

// Standby reports that the fighter of slot waits out of the fight, a Tag
// partner: it is not drawn on the field's rules.
func (m *Match) Standby(slot int) bool {
	return m.team != nil && m.team.Match.State.IsStandby(slot)
}

// OnField reports that the fighter of slot is drawn and heard: it is present,
// not waiting out of the fight, and its character is loaded.
func (m *Match) OnField(slot int) bool {
	return m.Present(slot) && !m.Standby(slot) && m.Fighter(slot) != nil
}

// Fighter is the character on the field in slot: the member a Turns side has
// in the fight, else the member the slot is.
func (m *Match) Fighter(slot int) *Fighter {
	return m.Member(m.SheetOf(slot))
}

// SheetOf is the member of the match that fights in slot, as its index in the
// sheets the match's characters make: 2*member+side. It is slot in a
// one-on-one match and in Simul or Tag, and moves as the members of a Turns
// side enter.
func (m *Match) SheetOf(slot int) int {
	side, member := SideOfSlot(slot), MemberOfSlot(slot)
	if m.team != nil && m.teams[side].Mode == mode.TeamTurns {
		member = m.team.MemberOnField(match.Side(side))
	}
	return SlotOf(side, member)
}

// Member is the character of the sheet, nil when the match has none.
func (m *Match) Member(sheet int) *Fighter {
	side, member := SideOfSlot(sheet), MemberOfSlot(sheet)
	if member >= len(m.members[side]) {
		return nil
	}
	return m.members[side][member]
}

// FighterState is the state of the fighter in slot, as of the last tick.
func (m *Match) FighterState(slot int) match.FighterState {
	if m.team != nil {
		return m.team.Match.State.Fighters[slot]
	}
	return m.State.Fighters[slot]
}

// runtime is the state machine of the fighter in slot.
func (m *Match) runtime(slot int) *engine.FighterRuntime {
	if m.team != nil {
		return &m.team.Match.Runtimes[slot]
	}
	return &m.runtimes[slot]
}

// program is the state table of the fighter in slot.
func (m *Match) program(slot int) *engine.FighterProgram {
	if m.team != nil {
		return &m.team.Match.Programs[slot]
	}
	return &m.programs[slot]
}

// Controlled is the slot of side the person playing it controls: its leader,
// the first member until a Tag switch gives the lead to another.
func (m *Match) Controlled(side int) int {
	if m.team == nil {
		return side
	}
	return SlotOf(side, m.team.Match.State.Leader[side])
}

// Shown is the slot of side whose bars and name the HUD shows: its first
// fighter that is on the field, so its leader in Simul, the member in the
// fight in Turns and Tag. The web's bars follow the same rule over the
// snapshot's fighters.
func (m *Match) Shown(side int) int {
	for member := range match.MaxTeamSize {
		slot := SlotOf(side, member)
		if m.Present(slot) && !m.Standby(slot) {
			return slot
		}
	}
	return side
}

// opponentSlot is the fighter that shows its animations when slot's own is
// its opponent's (ChangeAnim2): the first of the other side in the fight.
// shortcut: the engine's own P2 is not exposed, the thrower of a team match
// may be another member than this one.
func (m *Match) opponentSlot(slot int) int {
	side := 1 - SideOfSlot(slot)
	for s := side; s < match.MaxPlayers; s += 2 {
		if m.Present(s) && !m.Standby(s) {
			return s
		}
	}
	return side
}

// fighterState is the state of the fighter in slot, to change.
func (m *Match) fighterState(slot int) *match.FighterState {
	if m.team != nil {
		return &m.team.Match.State.Fighters[slot]
	}
	return &m.State.Fighters[slot]
}

// LifeMaxOf is the life the fighter in slot starts a round with, its bar's
// full length; LifeMax holds the first member of each side's.
func (m *Match) LifeMaxOf(slot int) int {
	if m.team != nil && slot >= len(m.LifeMax) {
		return m.team.Match.State.LifeMax[slot]
	}
	return m.LifeMax[slot]
}

// PowerMaxOf is the power cap of the fighter in slot; PowerMax holds the first
// member of each side's.
func (m *Match) PowerMaxOf(slot int) int {
	if slot < len(m.PowerMax) {
		return m.PowerMax[slot]
	}
	return m.runtime(slot).Context.PowerMax()
}

// Team is how side fights: a one-on-one match has only single sides.
func (m *Match) Team(side int) Team {
	if m.teams[side].Size == 0 {
		return singleTeam
	}
	return m.teams[side]
}

// PowerShared reports that the members of a Simul or Tag side draw on one
// power (Options.Team.PowerShare): its bar is the first member's.
func (m *Match) PowerShared() bool {
	return m.team != nil && m.team.Match.State.Options.PowerShare
}
