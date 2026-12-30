package game

import (
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/engine/v2/match"
	"github.com/openkakutou/engine/v2/round"
	"github.com/openkakutou/lifebar/view"
)

// The shipped score.zss (v1.0.0, data/score.zss) gives the points of the hits; the next round keeps them.
func TestMatch_TheShippedScoreZssGivesThePointsOfAHit(t *testing.T) {
	p1, p2 := kfmPairWithShippedCommon(t)
	m, err := NewMatch(p1, p2, closeStage(), Setup{Rounds: 3, TimeLimitSeconds: 99, Run: RunSoFar{Score: [2]float32{5000, 0}}})
	if err != nil {
		t.Fatal(err)
	}
	if got := m.Scores(); got != [2]float32{5000, 0} {
		t.Fatalf("points at the start = %v, want the 5000 the match was given", got)
	}
	for i := 0; i < 20000 && !m.RoundEnded(); i++ {
		if err := m.Step([2]input.TickInput{tapA(i)}); err != nil {
			t.Fatal(err)
		}
	}
	won := m.Scores()
	if won[0] <= 5000 || won[1] != 0 {
		t.Fatalf("points after a round P1 won = %v, want more than 5000 and none", won)
	}
	if err := m.NextRound(); err != nil {
		t.Fatal(err)
	}
	if got := m.Scores(); got != won {
		t.Errorf("points as round 2 starts = %v, want the %v of round 1", got, won)
	}
}

// The points of a won fight start the next one (f_prefightHUD, v1.0.0, external/script/start.lua), whose number,
// time and wins the lifebar shows.
func TestFillMode_ARunAddsItsFights(t *testing.T) {
	f := survivalAt(t, survivalSrc(pool2, false), 0, 0)
	var st view.State
	f.Navigate(NavConfirm)
	f.FillMode(&st)
	if st.Mode != "survival" || st.MatchNo != 1 || st.ElapsedTicks != 0 || st.Scores != [2]float32{} || st.WinCounts != [2]int{} {
		t.Fatalf("first fight: mode %q, match %d, %d ticks, points %v, wins %v", st.Mode, st.MatchNo, st.ElapsedTicks, st.Scores, st.WinCounts)
	}
	for i := 0; i < 20000 && f.Screen == ScreenMatch; i++ {
		f.Match.State.Score = [2]float32{300.75, 20}
		f.cpus = [match.MaxPlayers]*CPU{}
		f.Tick([2]input.TickInput{tapA(i)})
	}
	if f.Screen != ScreenVersus {
		t.Fatalf("screen %v, want the next fight's", f.Screen)
	}
	f.Navigate(NavConfirm)
	f.FillMode(&st)
	if st.MatchNo != 2 || st.Scores != [2]float32{300, 20} || st.WinCounts != [2]int{1, 0} {
		t.Errorf("second fight: match %d, points %v, wins %v, want 2, 300 and 20, 1 and 0", st.MatchNo, st.Scores, st.WinCounts)
	}
}

// The modes Ikemen GO names otherwise (setGameMode, v1.0.0, external/script/main.lua).
func TestFillMode_NamesTheModesAsIkemenGoDoes(t *testing.T) {
	f := survivalAt(t, survivalSrc(pool2, false), 0, 0)
	f.Navigate(NavConfirm)
	for id, want := range map[string]string{"arcade": "arcade", "teamarcade": "arcade", "teamversus": "versus", "bonusgames": "bonus", "watch": "watch"} {
		f.Mode.ID = id
		var st view.State
		f.FillMode(&st)
		if st.Mode != want {
			t.Errorf("mode %q is %q, want %q", id, st.Mode, want)
		}
	}
	f.Mode.ID = ""
	if got := f.ikemenMode(); got != "quickvs" {
		t.Errorf("the replay of a quick versus is %q, want quickvs", got)
	}
	f.Mode.ID, f.quick = "versus", &Setup{}
	if got := f.ikemenMode(); got != "quickvs" {
		t.Errorf("a quick versus is %q, want quickvs", got)
	}
	f.inDemo = true
	if got := f.ikemenMode(); got != "" {
		t.Errorf("the demo is %q, want no mode", got)
	}
}

// playMatchWonBy plays the match shown to its end, side hitting alone.
func playMatchWonBy(t *testing.T, f *Flow, side match.Side) {
	t.Helper()
	for i := 0; i < 20000 && f.Screen == ScreenMatch; i++ {
		f.cpus = [match.MaxPlayers]*CPU{}
		var in [2]input.TickInput
		in[side] = tapA(i)
		f.Tick(in)
	}
	if f.Screen == ScreenMatch || f.ResultWinner != side {
		t.Fatalf("screen %v, won by %v, want the match over, won by %v", f.Screen, f.ResultWinner, side)
	}
}

// A match won without losing a round (consecutiveWins, v1.0.0, system.go:3341-3345) against a computer, away from
// home, gives 30000 points, and 10000 more for each such match before it: the bonus of score.zss, which v1.0.0 never
// gives (roadmap decision 061). In one round, it takes a run whose first match is over.
func TestMatch_TheWinStreakBonus(t *testing.T) {
	for _, c := range []struct {
		name          string
		rounds        int
		matches, wins int
		bonus         float32
	}{
		{"first match, two rounds", 3, 0, 0, 30000},
		{"third in a row, two rounds", 3, 2, 2, 50000},
		{"first match, one round", 1, 0, 0, 0},
		{"second in a row, one round", 1, 1, 1, 40000},
	} {
		t.Run(c.name, func(t *testing.T) {
			setup := Setup{Rounds: c.rounds, TimeLimitSeconds: 99, HomeSide: 1, AILevel: [2]float64{0, 4}}
			setup.Run.Matches, setup.Run.ConsecutiveWins[0] = c.matches, c.wins
			points := pointsOfAWin(t, setup)
			setup.HomeSide = 0 // at home, the same match without the bonus
			if got := points - pointsOfAWin(t, setup); got != c.bonus {
				t.Errorf("bonus = %v, want %v", got, c.bonus)
			}
		})
	}
}

// pointsOfAWin plays a match that player 1 wins with the same blows in every round, and returns its points.
func pointsOfAWin(t *testing.T, setup Setup) float32 {
	t.Helper()
	p1, p2 := kfmPairWithShippedCommon(t)
	m, err := NewMatch(p1, p2, closeStage(), setup)
	if err != nil {
		t.Fatal(err)
	}
	for !m.Over {
		for i := 0; i < 20000 && !m.RoundEnded(); i++ {
			if err := m.Step([2]input.TickInput{tapA(i)}); err != nil {
				t.Fatal(err)
			}
		}
		if m.Over {
			break
		}
		if err := m.NextRound(); err != nil {
			t.Fatal(err)
		}
	}
	if want := [2]int{setup.Run.ConsecutiveWins[0] + 1, 0}; m.ConsecutiveWins() != want {
		t.Errorf("%v matches won in a row, want %v", m.ConsecutiveWins(), want)
	}
	return m.Scores()[0]
}

// The lifebar counts a match from the first frame of its win poses (v1.0.0, system.go:3426-3445).
func TestFillMode_TheWinCountsFromTheWinPoses(t *testing.T) {
	f := survivalAt(t, survivalSrc(pool2, false), 0, 0, 0, 0)
	f.Navigate(NavConfirm)
	posed := 0
	for i := 0; i < 20000 && f.Screen == ScreenMatch; i++ {
		f.cpus = [match.MaxPlayers]*CPU{}
		f.Tick([2]input.TickInput{tapA(i)})
		if f.Screen != ScreenMatch {
			break
		}
		want := [2]int{}
		if f.Match.winNoted && f.Match.posing() {
			want[0] = 1
			posed++
		}
		var st view.State
		f.FillMode(&st)
		if st.WinCounts != want {
			t.Fatalf("frame %d, intro %d: wins %v, want %v", i, f.Match.clock().Intro(), st.WinCounts, want)
		}
	}
	if posed < 10 {
		t.Errorf("%d frames of win poses, too few to prove anything", posed)
	}
}

// A new run of survival counts everything from none (f_selectReset, v1.0.0, start.lua:1887-1892).
func TestFillMode_ANewRunStartsFromNothing(t *testing.T) {
	f := survivalAt(t, survivalSrc(pool2, false), 0, 0, 0, 0, 0, 0, 0, 0)
	f.Navigate(NavConfirm)
	playMatchWonBy(t, f, match.SideP1)
	f.Navigate(NavConfirm)
	if got := f.Match.Setup.Run.ConsecutiveWins; got != [2]int{1, 0} {
		t.Errorf("second fight: %v wins in a row, want 1 and 0", got)
	}
	playMatchWonBy(t, f, match.SideP2)
	f.Navigate(NavConfirm) // try again
	f.Navigate(NavConfirm)
	if f.Screen != ScreenMatch || f.Match.Setup.Run != (RunSoFar{}) {
		t.Errorf("screen %v, the new run starts from %+v, want nothing", f.Screen, f.Match.Setup.Run)
	}
}

// A replay shows the run its match was played in, whatever was played before it.
func TestFillMode_AReplayShowsItsOwnRun(t *testing.T) {
	f := survivalAt(t, survivalSrc(pool2, false), 0, 0, 0, 0, 0, 0)
	f.FS = os.DirFS(content)
	f.Navigate(NavConfirm)
	playMatchWonBy(t, f, match.SideP1)
	f.Navigate(NavConfirm)
	var played, shown view.State
	f.FillMode(&played)
	if played.MatchNo != 2 || played.ElapsedTicks == 0 || played.WinCounts != [2]int{1, 0} {
		t.Fatalf("second fight: match %d, %d ticks, wins %v", played.MatchNo, played.ElapsedTicks, played.WinCounts)
	}
	rep := f.rec.replay()
	data, err := EncodeReplay(rep)
	if err != nil {
		t.Fatal(err)
	}
	read, err := ParseReplay(data)
	if err != nil {
		t.Fatal(err)
	}
	fresh := survivalAt(t, survivalSrc(pool2, false), 0, 0)
	fresh.FS = f.FS
	fresh.PlayReplay(read)
	fresh.FillMode(&shown)
	if shown.Mode != "survival" || shown.MatchNo != 2 || shown.ElapsedTicks != played.ElapsedTicks || shown.Scores != played.Scores || shown.WinCounts != played.WinCounts {
		t.Errorf("replayed in a new program: %+v, want match 2, %d ticks, points %v, wins %v", shown, played.ElapsedTicks, played.Scores, played.WinCounts)
	}
	quick := *read
	quick.Mode, quick.Setup.Run = "", RunSoFar{}
	f.toMainMenu()
	f.PlayReplay(&quick)
	f.FillMode(&shown)
	if shown.Mode != "quickvs" || shown.MatchNo != 1 || shown.ElapsedTicks != 0 || shown.WinCounts != [2]int{} {
		t.Errorf("a quick versus replayed after a run: mode %q, match %d, %d ticks, wins %v", shown.Mode, shown.MatchNo, shown.ElapsedTicks, shown.WinCounts)
	}
}

// Survival allows no draw (v1.0.0, main.lua:2307): both sides win the first one. Nobody wins the match, which ends the
// run as a match lost does (start.lua:2403), and the lifebar counts from 0 again.
func TestFlow_ASurvivalFightThatEndsInADraw(t *testing.T) {
	src := strings.Replace(survivalSrc(pool2, false), `"timeLimitSeconds": 0`, `"noDraws": true, "timeLimitSeconds": 20`, 1)
	f := survivalAt(t, src, 0, 0, 0, 0, 0, 0)
	f.Navigate(NavConfirm)
	playMatchWonBy(t, f, match.SideP1)
	f.Navigate(NavConfirm)
	posed := false
	for i := 0; i < 40000 && f.Screen == ScreenMatch; i++ {
		f.cpus = [match.MaxPlayers]*CPU{}
		f.Tick([2]input.TickInput{})
		if f.Screen != ScreenMatch {
			break
		}
		var st view.State
		f.FillMode(&st)
		f.FillCalls(&st)
		last := f.Match.State.Round == 1 && f.Match.winNoted && f.Match.posing()
		if !last {
			if st.WinCounts != [2]int{1, 0} {
				t.Fatalf("frame %d, round %d: matches won %v, want 1 and 0", i, f.Match.State.Round, st.WinCounts)
			}
			continue
		}
		posed = true
		want := view.Win{Type: view.WinTime}
		if st.WinCounts != [2]int{} || !slices.Equal(st.Wins[0], []view.Win{want}) || !slices.Equal(st.Wins[1], []view.Win{want}) {
			t.Fatalf("frame %d: matches won %v, rounds won %v, want none, and one each on time", i, st.WinCounts, st.Wins)
		}
	}
	if !posed || f.Screen != ScreenResult || f.ResultWinner != round.NoWinner || f.run.WinCounts != [2]int{} {
		t.Errorf("poses seen %v, screen %v, won by %v, matches won %v, want the results of a draw", posed, f.Screen, f.ResultWinner, f.run.WinCounts)
	}
}

// A round started again keeps the rounds before it counted, and the fighters read the count the game shows, won rounds and
// drawn ones: the second round is a draw here, won by both sides after another draw.
func TestMatch_ResetPositionsKeepsTheRoundsPlayed(t *testing.T) {
	for _, tt := range []struct {
		name          string
		loserLife     int
		second, ended [2]int // the rounds won in the second round started again, and at its end
	}{
		{"after a drawn round", 0, [2]int{}, [2]int{1, 1}},
		{"after a won round", 500, [2]int{1, 0}, [2]int{1, 0}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			p1, p2 := kfmPairWithShippedCommon(t)
			m, err := NewMatch(p1, p2, closeStage(), Setup{Rounds: 3, TimeLimitSeconds: 5})
			if err != nil {
				t.Fatal(err)
			}
			if tt.loserLife > 0 {
				setHealth(m, 1, tt.loserLife)
			}
			playRoundOut(t, m)
			if err := m.NextRound(); err != nil {
				t.Fatal(err)
			}
			if err := m.ResetPositions(); err != nil {
				t.Fatal(err)
			}
			stepN(t, m, 1)
			if got, want := m.runtimes[0].Context.MatchInfo.TimeTotal, m.FightTicks(); got != want || got == 0 {
				t.Errorf("the fighters read %d ticks of fight, want the %d of the first round", got, want)
			}
			stepN(t, m, 1)
			requireRoundsWon(t, m, tt.second)
			playRoundOut(t, m)
			requireRoundsWon(t, m, tt.ended)
		})
	}
}

// playRoundOut steps m, nobody pressing anything, until its round ends.
func playRoundOut(t *testing.T, m *Match) {
	t.Helper()
	for i := 0; i < 20000 && !m.RoundEnded(); i++ {
		if err := m.Step([2]input.TickInput{}); err != nil {
			t.Fatal(err)
		}
	}
}

// requireRoundsWon checks the rounds won as the game counts them and as a fighter reads them.
func requireRoundsWon(t *testing.T, m *Match, want [2]int) {
	t.Helper()
	if read := m.FighterContext(0).RoundEnd.Wins; m.Progress().Wins != want || read != want {
		t.Errorf("rounds won: %v counted, %v read by the fighters, want %v", m.Progress().Wins, read, want)
	}
}
