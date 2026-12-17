package game

import (
	"slices"
	"strings"
	"testing"

	"github.com/openkakutou/engine/v2/match"
)

// The wanted levels below come from executing Ikemen GO's start.f_aiRamp
// (external/script/start.lua:203-234 @ 54d4148a) through a Lua interpreter.

func TestExtendAIRamp_FollowsIkemenGOsTableOfEachRamp(t *testing.T) {
	cases := []struct {
		name       string
		difficulty float64
		rosterLen  int
		table      aiRampTable
		want       []float64
	}{
		{"arcade", 4, 6, arcadeRamp, []float64{4, 4, 4, 4, 5, 6, 6}},
		{"team", 4, 4, teamRamp, []float64{4, 4, 4, 5, 6}},
		{"survival", 4, 16, survivalRamp, []float64{1, 1, 1.4375, 1.875, 2.3125, 2.75, 3.1875, 3.625, 4.0625, 4.5, 4.9375, 5.375, 5.8125, 6.25, 6.6875, 7.125, 7.5625}},
		{"start and end on the same match", 4, 6, aiRampTable{startMatch: 3, endMatch: 3, endDiff: 2}, []float64{4, 4, 4, 4, 4, 6, 6}},
		{"levels clamped to 1-8", 1, 4, aiRampTable{startMatch: 1, startDiff: -3, endMatch: 2, endDiff: 9}, []float64{1, 1, 1, 8, 8}},
		{"a roster of one", 1, 1, arcadeRamp, []float64{1, 1}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := extendAIRamp(nil, c.difficulty, 1, c.rosterLen, c.table); !slices.Equal(got, c.want) {
				t.Errorf("levels = %v, want %v", got, c.want)
			}
		})
	}
}

// refilled plays survival's table over refills: the flag entry of a roster of
// p opponents comes at match p+1, where the roster is drawn again.
func refilled(p, refills int) []float64 {
	levels := extendAIRamp(nil, 4, 1, p+1, survivalRamp)
	for k := 1; k <= refills; k++ {
		levels = extendAIRamp(levels, 4, k*p+1, (k+1)*p+1, survivalRamp)
	}
	return levels
}

func TestExtendAIRamp_ARefillRepeatsOneLevelPerRefill(t *testing.T) {
	if got, want := refilled(3, 3)[:12], []float64{1, 1, 1.4375, 1.875, 2.3125, 2.3125, 2.75, 3.1875, 3.625, 3.625, 4.0625, 4.5}; !slices.Equal(got, want) {
		t.Errorf("3 opponents: %v, want %v", got, want)
	}
	if got, want := refilled(5, 2)[:14], []float64{1, 1, 1.4375, 1.875, 2.3125, 2.75, 3.1875, 3.1875, 3.625, 4.0625, 4.5, 4.9375, 5.375, 5.375}; !slices.Equal(got, want) {
		t.Errorf("5 opponents: %v, want %v", got, want)
	}
}

func TestExtendAIRamp_TheFirstMatchStartsFromAnEmptyTable(t *testing.T) {
	stale := []float64{7, 7, 7, 7, 7, 7, 7, 7}
	if got, want := extendAIRamp(stale, 4, 1, 4, teamRamp), []float64{4, 4, 4, 5, 6}; !slices.Equal(got, want) {
		t.Errorf("levels = %v, want %v", got, want)
	}
}

func rampedSrc(src, ramp string) string {
	return strings.Replace(src, `"onLose": "continue"`, `"onLose": "continue", "aiRamp": "`+ramp+`"`, 1)
}

// levelsOfRun wins every fight of the run on the VS screen shown, and returns
// the level player 2's side has at each one.
func levelsOfRun(t *testing.T, f *Flow) []float64 {
	t.Helper()
	var levels []float64
	for f.Screen == ScreenVersus {
		levels = append(levels, f.Setup().AILevel[1])
		f.Navigate(NavConfirm)
		finishMatch(t, f, match.SideP1)
	}
	return levels
}

// poolAll leaves five opponents to a player who picked a.
const poolAll = `{"characters": {"opponents": {"include": ["a", "b", "c", "d", "e", "boss"]}}}`

func zeroRand(int) int { return 0 }

func TestArcade_CPULevelRisesFromTheDifficultyWithEachWin(t *testing.T) {
	src := rampedSrc(ladderSrc(`"count": 5`, poolAll, "nextOpponent", "continue", arcadeFlowSteps...), "arcade")
	f, _ := arcadeFlow(t, src, zeroRand)
	f.Settings.Gameplay.Difficulty = 4
	pick(f, 0)
	if got, want := levelsOfRun(t, f), []float64{4, 4, 4, 4, 5}; !slices.Equal(got, want) {
		t.Errorf("levels = %v, want %v", got, want)
	}
}

func TestArcade_RunLevelReplacesTheDifficultyAsTheRampsBase(t *testing.T) {
	src := rampedSrc(ladderSrc(`"count": 5`, poolAll, "nextOpponent", "continue", arcadeFlowSteps...), "arcade")
	f, _ := arcadeFlow(t, src, zeroRand)
	f.Settings.Gameplay.Difficulty = 4
	f.RunAILevel = 2
	pick(f, 0)
	if got, want := levelsOfRun(t, f), []float64{2, 2, 2, 2, 3}; !slices.Equal(got, want) {
		t.Errorf("levels = %v, want %v", got, want)
	}
}

func TestArcade_AReplayedMatchAfterAContinueKeepsItsLevel(t *testing.T) {
	src := rampedSrc(ladderSrc(`"count": 5`, poolAll, "nextOpponent", "continue", arcadeFlowSteps...), "arcade")
	f, _ := arcadeFlow(t, src, zeroRand)
	f.Settings.Gameplay.Difficulty = 4
	pick(f, 0)
	for range 3 {
		f.Navigate(NavConfirm)
		finishMatch(t, f, match.SideP1)
	}
	f.Navigate(NavConfirm)
	finishMatch(t, f, match.SideP2)
	if f.Screen != ScreenContinue {
		t.Fatalf("screen = %v, want the continue screen", f.Screen)
	}
	f.Navigate(NavConfirm)
	if got := f.Setup().AILevel[1]; got != 4 {
		t.Errorf("the 4th match replayed at level %v, want 4", got)
	}
	finishMatch(t, f, match.SideP1)
	if got := f.Setup().AILevel[1]; got != 5 {
		t.Errorf("the 5th match is at level %v, want 5", got)
	}
}

func TestTeamArcade_ACPUTeamFollowsTheTeamTableOnItsEveryFighter(t *testing.T) {
	src := rampedSrc(teamLadderSrc(4, poolABCDE, allTeams, allTeams), "arcade")
	f, _ := arcadeFlow(t, src, zeroRand)
	f.Settings.Gameplay.Difficulty = 4
	press(f, NavConfirm) // Single
	pick(f, 0)
	press(f, NavDown, NavConfirm) // enemy: Simul of 2
	for i, want := range []float64{4, 4, 4, 5} {
		if f.Screen != ScreenVersus {
			t.Fatalf("fight %d: screen = %v (%q), want the VS screen", i+1, f.Screen, f.Message)
		}
		f.Navigate(NavConfirm)
		if got := f.Match.Setup.AILevel[1]; got != want {
			t.Errorf("fight %d: CPU level %v, want %v", i+1, got, want)
		}
		if got := f.Match.Setup.MateAILevel; got != want {
			t.Errorf("fight %d: mate level %v, want %v", i+1, got, want)
		}
		finishMatch(t, f, match.SideP1)
	}
}

func TestSurvival_CPULevelFollowsTheSurvivalTableAcrossARefill(t *testing.T) {
	src := strings.Replace(survivalSrc(pool2, false), `"onLose": "results"`, `"onLose": "results", "aiRamp": "survival"`, 1)
	f, _ := arcadeFlow(t, src, zeroRand)
	f.Settings.Gameplay.Difficulty = 4
	pick(f, 0)
	f.Navigate(NavRight)
	f.Navigate(NavConfirm)
	// the pool of 2 opponents is drawn again after the 2nd fight
	var got []float64
	for range 5 {
		got = append(got, f.Setup().AILevel[1])
		f.Navigate(NavConfirm)
		finishMatch(t, f, match.SideP1)
	}
	if want := []float64{1, 1, 1.4375, 1.875, 1.875}; !slices.Equal(got, want) {
		t.Errorf("levels = %v, want %v", got, want)
	}
}

func TestVersus_CPULevelStaysAtTheDifficulty(t *testing.T) {
	f := cpuMatchFlow(t, 6)
	if got := f.Setup().AILevel[1]; got != 6 {
		t.Errorf("level = %v, want 6", got)
	}
}

func TestArcade_ALadderWithoutARampPlaysEveryFightAtTheDifficulty(t *testing.T) {
	src := ladderSrc(`"count": 5`, poolAll, "nextOpponent", "continue", arcadeFlowSteps...)
	f, _ := arcadeFlow(t, src, zeroRand)
	f.Settings.Gameplay.Difficulty = 4
	pick(f, 0)
	if got, want := levelsOfRun(t, f), []float64{4, 4, 4, 4, 4}; !slices.Equal(got, want) {
		t.Errorf("levels = %v, want %v", got, want)
	}
}
