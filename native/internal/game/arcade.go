package game

import (
	"fmt"
	"slices"
	"strings"

	"github.com/openkakutou/engine/v2/match"
	"github.com/openkakutou/game/native/internal/mode"
)

// continueItems are the entries of the continue screen: Yes fights the same
// opponent again, No ends the run.
var continueItems = []string{"Yes", "No"}

// ContinueItems are the entries the continue screen offers.
func (f *Flow) ContinueItems() []string { return continueItems }

// RunSide is the side of the player who runs the ladder: the first side the
// mode does not give to the CPU, player 1 in every built-in mode. It is the
// side the continue and victory screens speak of.
func (f *Flow) RunSide() int {
	for i, side := range f.Mode.Rules.Sides {
		if side.Control != mode.ControlCPU {
			return i
		}
	}
	return 0
}

// ContinueSeconds is the countdown the continue screen shows: the whole
// seconds left, rounded up.
func (f *Flow) ContinueSeconds() int {
	return (f.continueTicks + TickRateHz - 1) / TickRateHz
}

// isLadder is whether the mode being played fights CPU opponents in a row:
// a ladder, or endless opponents.
func (f *Flow) isLadder() bool {
	kind := f.Mode.Rules.Opponents.Kind
	return kind == mode.OpponentsLadder || kind == mode.OpponentsEndless
}

// isEndless is whether the mode being played fights CPU opponents until a
// loss.
func (f *Flow) isEndless() bool {
	return f.Mode.Rules.Opponents.Kind == mode.OpponentsEndless
}

// RunWins is the number of fights player 1 has won in the endless run being
// played; ok is false in a mode without endless opponents.
func (f *Flow) RunWins() (wins int, ok bool) {
	if !f.isEndless() || f.ladder == nil {
		return 0, false
	}
	return f.runWins, true
}

// isRun is whether the mode's result screen ends a run rather than a match:
// endless opponents, or a recorded time.
func (f *Flow) isRun() bool {
	return f.isEndless() || f.Mode.Rules.RecordTime
}

// RunTime is the time of a run under the recordTime rule.
type RunTime struct {
	// Ticks is the fight time of the run's rounds, lost fights included;
	// Best is the character's best time, this run's when it beat it (NewBest).
	Ticks, Best int
	NewBest     bool
}

// RunTime is the time of the run being played; ok is false in a mode
// without the recordTime rule.
func (f *Flow) RunTime() (RunTime, bool) {
	if !f.Mode.Rules.RecordTime || f.ladder == nil {
		return RunTime{}, false
	}
	best, _ := f.Records.BestTime(f.Mode.ID, f.runner())
	return RunTime{Ticks: f.run.Ticks, Best: best, NewBest: f.newBest}, true
}

// runner is the key player 1's character keeps its records under.
func (f *Flow) runner() string { return CharacterKey(f.Chars[f.Picks[0]].DefPath) }

// ensureLadder draws the ladder of a ladder mode, once the player has picked
// (it is nil again whenever the flow goes back to the select or the mode is
// entered), and sets up its first fight. It reports false after showing the
// error screen of a mode that has nobody to fight.
func (f *Flow) ensureLadder() bool {
	if !f.isLadder() || f.ladder != nil {
		return true
	}
	f.ladder = f.drawLadder()
	if len(f.ladder) == 0 {
		f.fail(fmt.Sprintf("The %q mode has no opponent to fight: roster.characters.opponents leaves none of the installed characters.", f.Mode.Name))
		return false
	}
	f.ladderPos, f.runWins, f.carriedLife, f.newBest = 0, 0, [match.MaxPlayers]int{}, false
	f.run = RunSoFar{WinCounts: f.run.WinCounts}
	if f.isEndless() {
		// A new run of survival counts from none (f_selectReset under main.elimination, v1.0.0, start.lua:1887-1890).
		f.run = RunSoFar{}
	}
	f.aiRamp = nil
	f.extendRamp(1)
	f.setUpFight()
	return true
}

// modeRamp is the table the mode's AI ramp follows, ok false for a mode
// without one.
func (f *Flow) modeRamp() (table aiRampTable, ok bool) {
	switch f.Mode.Rules.AIRamp {
	case mode.AIRampSurvival:
		return survivalRamp, true
	case mode.AIRampArcade:
		if f.Teams[1].single() {
			return arcadeRamp, true
		}
		return teamRamp, true
	}
	return aiRampTable{}, false
}

// baseAILevel is the level a CPU side plays at outside a ramp, and the one a
// ramp starts from: -ailevel, else the Difficulty.
func (f *Flow) baseAILevel() float64 {
	if f.RunAILevel > 0 {
		return float64(f.RunAILevel)
	}
	return float64(f.Settings.Gameplay.Difficulty)
}

// extendRamp brings the level table up to the ladder, which must already be
// drawn or extended. Ikemen GO builds it for the ladder's fights, and for
// endless opponents one more, its infinite-matches entry.
func (f *Flow) extendRamp(currentMatch int) {
	table, ok := f.modeRamp()
	if !ok {
		return
	}
	rosterLen := len(f.ladder)
	if f.isEndless() {
		rosterLen++
	}
	f.aiRamp = extendAIRamp(f.aiRamp, f.baseAILevel(), currentMatch, rosterLen, table)
}

// ladderPool is the opponent pool of a ladder less the final, and the final's
// roster index (-1 when the mode names none or it is not installed).
func (f *Flow) ladderPool() (pool []int, final int) {
	final = -1
	if name := f.Mode.Rules.Opponents.Final; name != "" {
		final = slices.IndexFunc(f.Chars, func(e Entry) bool { return strings.EqualFold(e.Name, name) })
	}
	pool = slices.DeleteFunc(f.OpponentPool(), func(i int) bool { return i == final })
	return pool, final
}

// drawLadder picks the fights of a ladder: Count characters of the opponent
// pool at random without repeats, then the final, when it is installed.
// Endless opponents take the whole pool. Every character the player picked,
// mates included, is left out unless nothing else is left (Ikemen GO takes
// each picked character out of the available ones, start.lua:2256 and 2280
// @ 54d4148a); the final is left out of the draw as it is fought last anyway.
func (f *Flow) drawLadder() []int {
	opp := f.Mode.Rules.Opponents
	pool, final := f.ladderPool()
	candidates := slices.DeleteFunc(slices.Clone(pool), f.isPlayerMember)
	if len(candidates) == 0 {
		candidates = pool
	}
	// Fisher-Yates, from the last cell down.
	for i := len(candidates) - 1; i > 0; i-- {
		j := f.Rand(i + 1)
		candidates[i], candidates[j] = candidates[j], candidates[i]
	}
	if f.isEndless() {
		return candidates
	}
	ladder := candidates[:min(opp.Count, len(candidates))]
	if final >= 0 {
		ladder = append(ladder, final)
	}
	return ladder
}

// setUpFight makes the ladder's current opponent player 2's character and,
// unless the player picks the stage on a stageSelect step, draws a visible
// stage for the fight.
func (f *Flow) setUpFight() {
	f.Picks[1] = f.ladder[f.ladderPos]
	f.drawEnemyTeam()
	f.drawStage()
}

// drawStage draws a visible stage for the fight, unless the player picks the
// stage on a stageSelect step.
func (f *Flow) drawStage() {
	if !slices.ContainsFunc(f.Mode.Flow, func(s mode.Step) bool { return s.Screen == mode.ScreenStageSelect }) {
		f.StageNo = f.stageView[f.Rand(len(f.stageView))]
	}
}

// isPlayerMember is whether roster index i is one of player 1's team.
func (f *Flow) isPlayerMember(i int) bool {
	return i == f.Picks[0] || slices.Contains(f.mates[0][:max(0, f.Teams[0].Size-1)], i)
}

// drawEnemyTeam fills the members after the leader of the CPU team of the
// fight: drawn at random from the ladder's opponent pool, leaving out player
// 1's members and the leader and, as they are drawn, the ones already in the
// team. Only when nobody is left are those same characters drawn again, so a
// team repeats characters only when the pool is too short, and never the
// leader or player 1's (Ikemen GO, start.lua:2300, 2317-2320 @ 54d4148a); the
// whole pool is used only when it holds nobody else. A pool left empty by the final (the ladder
// is the final alone) is drawn with the final in; with no pool at all the
// leader fights alone.
func (f *Flow) drawEnemyTeam() {
	team := f.Teams[1]
	if team.single() {
		return
	}
	pool, _ := f.ladderPool()
	if len(pool) == 0 {
		pool = f.OpponentPool()
	}
	if len(pool) == 0 {
		f.Teams[1] = singleTeam
		return
	}
	others := slices.DeleteFunc(slices.Clone(pool), func(i int) bool {
		return i == f.Picks[1] || f.isPlayerMember(i)
	})
	if len(others) == 0 {
		others = pool
	}
	candidates := slices.Clone(others)
	for i := 1; i < team.Size; i++ {
		if len(candidates) == 0 {
			candidates = slices.Clone(others)
		}
		j := f.Rand(len(candidates))
		f.mates[1][i-1] = candidates[j]
		candidates = slices.Delete(candidates, j, j+1)
	}
}

// nextOpponent follows a won ladder fight: the VS screen of the next opponent,
// or, after the last one, the clear of the run. Endless opponents draw the pool
// again when it runs out, as Ikemen GO's survival roster does
// (start.lua:1840-1845 @ 54d4148a).
func (f *Flow) nextOpponent() {
	for side, points := range f.Match.Scores() {
		f.run.Score[side] = float32(int(points)) // whole points go on (v1.0.0, stats.go:165-172)
	}
	if f.isEndless() {
		f.runWins++
		if f.ladderPos+1 >= len(f.ladder) {
			f.ladder = append(f.ladder, f.drawLadder()...)
			f.extendRamp(f.ladderPos + 2)
		}
	}
	if f.ladderPos+1 >= len(f.ladder) {
		f.clearRun()
		return
	}
	f.ladderPos++
	f.run.Matches = f.ladderPos
	f.setUpFight()
	i := slices.IndexFunc(f.Mode.Flow, func(s mode.Step) bool { return s.Screen == mode.ScreenVersus })
	if i < 0 {
		i = slices.IndexFunc(f.Mode.Flow, func(s mode.Step) bool { return s.Screen == mode.ScreenMatch })
	}
	f.enter(i, false)
}

// clearRun ends a cleared ladder: the time recorded, when the mode records
// it, as Ikemen GO ranks a time attack run only once cleared
// (hiscore_rank.go:179-182 @ 54d4148a), then the victory screen, or the
// results screen of a flow without one.
func (f *Flow) clearRun() {
	if f.Mode.Rules.RecordTime {
		f.newBest = f.Records.OfferTime(f.Mode.ID, f.runner(), f.run.Ticks)
	}
	if !slices.ContainsFunc(f.Mode.Flow, func(s mode.Step) bool { return s.Screen == mode.ScreenVictory }) {
		f.enterScreen(mode.ScreenResults, "The game mode ends on victory but has no victory or results screen.")
		return
	}
	f.enterScreen(mode.ScreenVictory, "")
}

func (f *Flow) navContinue(n Nav) {
	switch n {
	case NavLeft, NavRight:
		f.ContinueCursor = wrap(f.ContinueCursor, 1, len(continueItems))
	case NavConfirm:
		if f.ContinueCursor == 0 {
			f.startMatch()
			return
		}
		f.gameOver()
	}
}

// retryRun starts a new run with the same character (and stage, when the
// player picked it): a fresh draw of the opponents, full life, no win or
// time counted.
func (f *Flow) retryRun() {
	f.ladder = nil
	i := slices.IndexFunc(f.Mode.Flow, func(s mode.Step) bool { return s.Screen == mode.ScreenVersus || s.Screen == mode.ScreenMatch })
	f.enter(i, false)
}

// gameOver plays the game over sound and shows the main menu.
func (f *Flow) gameOver() {
	f.cueOn(SoundGameOver, "continue")
	f.toMenu()
}

// tickContinue counts the continue screen down one tick: a tick sound each
// second, the game over at 0.
func (f *Flow) tickContinue() {
	f.continueTicks--
	if f.continueTicks <= 0 {
		f.gameOver()
		return
	}
	if f.continueTicks%TickRateHz == 0 {
		f.cue(SoundTick)
	}
}

// tickVictory counts the victory screen down one tick, then leaves it.
func (f *Flow) tickVictory() {
	f.victoryTicks--
	if f.victoryTicks <= 0 {
		f.leaveVictory()
	}
}

// leaveVictory shows the step after the victory screen when it is the ending,
// else the main menu.
func (f *Flow) leaveVictory() {
	next := f.Step + 1
	if next < len(f.Mode.Flow) && f.Mode.Flow[next].Screen == mode.ScreenEnding {
		f.enter(next, false)
		return
	}
	f.toMenu()
}
