package game

import (
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/game/native/internal/mode"
	"github.com/openkakutou/stage"
)

// The demo (attract mode) follows Ikemen GO's, main.lua:3595-3760 and
// [Demo Mode] of defaultMotif.ini @ 54d4148a: 600 idle frames on the title,
// random characters and stage, CPU level 8 on both sides, no select and no VS
// screen, a fight cut after fight.endtime (1500 frames), any cancel key back
// to the title.

const (
	demoIdle  = 600  // title.waittime
	demoFight = 1500 // fight.endtime
)

var (
	noInput  = [Players]input.TickInput{}
	heldKeys = func(player int, in input.TickInput) *[Players]input.TickInput {
		var all [Players]input.TickInput
		all[player] = in
		return &all
	}
)

// demoFlow is a flow on its title, with the Watch mode, a bonus mode listing
// "boss", and a random source whose first three draws (player 1's character,
// player 2's, the stage) are 1, 3 and 2, then 0.
func demoFlow(t *testing.T) (*Flow, *[]string) {
	t.Helper()
	bonus, err := mode.Parse("bonusgames.jsonc", []byte(replaceOnce(t, shippedMode(t, "bonusgames"), `"include": []`, `"include": ["boss"]`)))
	if err != nil {
		t.Fatal(err)
	}
	var loaded []string
	l := Loader{
		Fighter: func(def string) (*Fighter, error) {
			loaded = append(loaded, def)
			return LoadFighter(os.DirFS(content), "chars/fighter/fighter.def")
		},
		Stage: func(def string) (*stage.Stage, error) { return closeStage(), nil },
	}
	f := NewFlow(nil, slices.Clone(arcadeChars), slices.Clone(arcadeStages), l, []mode.Mode{builtInMode(t, "watch"), bonus})
	draws := []int{1, 3, 2}
	f.Rand = func(int) int {
		if len(draws) == 0 {
			return 0
		}
		v := draws[0]
		draws = draws[1:]
		return v
	}
	f.Demo = Demo{Enabled: true, IdleTicks: demoIdle, FightTicks: demoFight}
	return f, &loaded
}

func replaceOnce(t *testing.T, s, old, repl string) string {
	t.Helper()
	if !strings.Contains(s, old) {
		t.Fatalf("%q not found", old)
	}
	return strings.Replace(s, old, repl, 1)
}

// idle ticks f n times with nothing held.
func idle(f *Flow, n int) {
	for range n {
		f.TickAll(&noInput)
	}
}

func TestDemo_StartsAfterIdleTimeAsACPUMatchBetweenRandomRosterCharactersOnARandomStage(t *testing.T) {
	f, loaded := demoFlow(t)
	idle(f, demoIdle-1)
	if f.Screen != ScreenTitle {
		t.Fatalf("screen = %v before the idle time, want the title", f.Screen)
	}
	idle(f, 1)
	if f.Screen != ScreenMatch {
		t.Fatalf("screen = %v (%q) after the idle time, want the match (no select, no VS screen)", f.Screen, f.Message)
	}
	// Roster a..e (the bonus character boss left out): draws 1 and 3 are b and
	// d, draw 2 is stage s2.
	if !slices.Equal(*loaded, []string{"b", "d"}) || f.lastStage.DefPath != "s2" {
		t.Errorf("loaded %v on stage %q, want b and d on s2", *loaded, f.lastStage.DefPath)
	}
	if f.cpus[0] == nil || f.cpus[1] == nil {
		t.Errorf("cpus = %v, want both sides CPU-driven", f.cpus)
	}
	if got := f.Match.Setup.AILevel; got != [2]float64{8, 8} {
		t.Errorf("AI levels = %v, want 8 on both sides (setCom(side, 8))", got)
	}
}

func TestDemo_AnyInputOnTheTitleRestartsTheIdleTime(t *testing.T) {
	cases := []struct {
		name  string
		input func(f *Flow)
	}{
		{"a menu input", func(f *Flow) { f.NavigateBy(NavUp, 0) }},
		{"a held button of player 4", func(f *Flow) { f.TickAll(heldKeys(3, input.TickInput{Buttons: map[string]bool{"a": true}})) }},
		{"a held direction", func(f *Flow) { f.TickAll(heldKeys(1, input.TickInput{Left: true})) }},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			f, _ := demoFlow(t)
			idle(f, demoIdle-1)
			c.input(f)
			idle(f, demoIdle-1)
			if f.Screen != ScreenTitle {
				t.Fatalf("screen = %v, want the title: the input restarted the idle time", f.Screen)
			}
			idle(f, 1)
			if f.Screen != ScreenMatch {
				t.Errorf("screen = %v, want the demo a whole idle time after the input", f.Screen)
			}
		})
	}
}

func TestDemo_NeverStartsWhenDisabledOrOutsideTheTitle(t *testing.T) {
	f, _ := demoFlow(t)
	f.Demo.Enabled = false
	idle(f, 3*demoIdle)
	if f.Screen != ScreenTitle {
		t.Errorf("disabled: screen = %v, want the title", f.Screen)
	}
	f, _ = demoFlow(t)
	f.Navigate(NavConfirm) // main menu
	idle(f, 3*demoIdle)
	if f.Screen != ScreenMainMenu {
		t.Errorf("main menu: screen = %v, want it left alone", f.Screen)
	}
}

func TestDemo_AnyMenuInputReturnsToTheTitleAndRestartsTheIdleTime(t *testing.T) {
	for _, n := range []Nav{NavUp, NavDown, NavLeft, NavRight, NavConfirm, NavCancel, NavPause} {
		for _, player := range []int{0, 1, 2, 3} {
			f, _ := demoFlow(t)
			idle(f, demoIdle)
			f.NavigateBy(n, player)
			if f.Screen != ScreenTitle || f.Match != nil || f.Quit {
				t.Fatalf("nav %v by player %d: screen %v match %v quit %v, want the title with no match and no quit", n, player, f.Screen, f.Match, f.Quit)
			}
			idle(f, demoIdle-1)
			if f.Screen != ScreenTitle {
				t.Errorf("nav %v: the idle time did not restart", n)
			}
		}
	}
}

func TestDemo_AnyHeldInputOfAnyPlayerReturnsToTheTitle(t *testing.T) {
	inputs := []input.TickInput{{Up: true}, {Down: true}, {Left: true}, {Right: true}, {Buttons: map[string]bool{"z": true}}}
	for player := range Players {
		for _, in := range inputs {
			f, _ := demoFlow(t)
			idle(f, demoIdle)
			f.TickAll(heldKeys(player, in))
			if f.Screen != ScreenTitle || f.Match != nil {
				t.Fatalf("player %d held %+v: screen %v, want the title", player, in, f.Screen)
			}
		}
	}
}

func TestDemo_EndsByItselfAfterTheFightTime(t *testing.T) {
	f, _ := demoFlow(t)
	f.Demo.FightTicks = 100
	idle(f, demoIdle)
	idle(f, 99)
	if f.Screen != ScreenMatch {
		t.Fatalf("screen = %v after 99 fight ticks, want the match", f.Screen)
	}
	idle(f, 1)
	if f.Screen != ScreenTitle || f.Match != nil {
		t.Fatalf("screen = %v after the fight time, want the title", f.Screen)
	}
	idle(f, demoIdle-1)
	if f.Screen != ScreenTitle {
		t.Error("the idle time did not restart after the demo")
	}
}

func TestDemo_MatchEndingEarlierReturnsToTheTitleWithoutResultsOrReplay(t *testing.T) {
	f, _ := demoFlow(t)
	f.Demo.FightTicks = 1 << 30
	f.Now = func() time.Time { return replayAt }
	idle(f, demoIdle)
	if f.rec != nil {
		t.Fatal("the demo match is recorded")
	}
	// The fixture's fighters never hit each other under the CPU: script them
	// instead, player 1 tapping "a" until the match is won.
	f.cpus = [len(f.cpus)]*CPU{}
	playMatch(t, f, 40000)
	if f.Screen != ScreenTitle {
		t.Fatalf("screen = %v, want the title once the match is over", f.Screen)
	}
	if got := replayNames(f); len(got) != 0 {
		t.Errorf("replays = %v, want none for a demo", got)
	}
}

func TestDemo_LifebarShownOnlyWhenTheScreenpackSaysSoAndSilencesTheStageMusic(t *testing.T) {
	f, _ := demoFlow(t)
	if f.BarsHidden() {
		t.Error("bars hidden outside a demo")
	}
	idle(f, demoIdle)
	if !f.BarsHidden() {
		t.Error("bars shown in a demo whose lifebar is off")
	}
	if path, owner, menu := f.Music(); path != "" || owner != nil || menu != "title" {
		t.Errorf("music = %q, %v, %q, want the title's music (playbgm = 0, stopbgm = 0)", path, owner, menu)
	}
	f.NavigateBy(NavConfirm, 0)
	if f.BarsHidden() {
		t.Error("bars hidden after the demo ended")
	}

	f, _ = demoFlow(t)
	f.Demo.Lifebar = true
	idle(f, demoIdle)
	if f.BarsHidden() {
		t.Error("bars hidden in a demo whose lifebar is on")
	}
	f.HideLifebars = true
	if !f.BarsHidden() {
		t.Error("-togglelifebars did not hide the bars of a demo with a lifebar")
	}
}

func TestDemo_AFailedStartReturnsSilentlyToTheTitleWithItsIdleTimeRestarted(t *testing.T) {
	cases := []struct {
		name   string
		break_ func(f *Flow)
	}{
		{"a character that cannot be loaded", func(f *Flow) {
			f.Loader.Fighter = func(string) (*Fighter, error) { return nil, os.ErrNotExist }
		}},
		{"a stage that cannot be loaded", func(f *Flow) {
			f.Loader.Stage = func(string) (*stage.Stage, error) { return nil, os.ErrNotExist }
		}},
		{"an empty roster", func(f *Flow) { f.Chars = nil }},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			f, _ := demoFlow(t)
			f.MenuCursor = 1
			c.break_(f)
			idle(f, demoIdle)
			if f.Screen != ScreenTitle || f.Message != "" || f.MenuCursor != 1 || f.inDemo {
				t.Fatalf("screen %v message %q cursor %d inDemo %v, want the quiet title with the cursor where it was", f.Screen, f.Message, f.MenuCursor, f.inDemo)
			}
			if cues := f.DrainMenuCues(nil); len(cues) != 0 {
				t.Errorf("cues = %v, want no error sound", cues)
			}
			idle(f, demoIdle-1)
			if f.Screen != ScreenTitle {
				t.Error("the idle time did not restart")
			}
		})
	}
}
