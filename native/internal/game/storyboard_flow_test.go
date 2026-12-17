package game

import (
	"errors"
	"os"
	"slices"
	"testing"

	"github.com/openkakutou/character"
	"github.com/openkakutou/character/storyboard"
	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/engine/v2/match"
	"github.com/openkakutou/game/native/internal/mode"
	"github.com/openkakutou/stage"
)

const (
	stepIntro  = `{"screen": "intro"}`
	stepEnding = `{"screen": "ending"}`
)

// introGroup and endingGroup are the sprite group of the first layer of the
// intro and ending of the character with the roster index.
func introGroup(index int) int  { return 100 + index }
func endingGroup(index int) int { return 200 + index }

// sceneFile is a one-scene storyboard that plays 3 ticks (a step at counter 2
// ends it, tick 3) and shows the sprite (group, 0).
func sceneFile(group int) *character.StoryboardFile {
	return sbFile(storyboard.SceneDef{}, nil, sbScene(3, sbSprite(group)))
}

// storyboardFlow is arcadeFlow whose fighters carry the intro and ending that
// storyboards gives, by the .def name; a character absent from it has none.
func storyboardFlow(t *testing.T, src string, storyboards map[string][2]*character.StoryboardFile, rand func(int) int) *Flow {
	t.Helper()
	m, err := mode.Parse("arcade.jsonc", []byte(src))
	if err != nil {
		t.Fatal(err)
	}
	l := Loader{
		Fighter: func(def string) (*Fighter, error) {
			fighter, err := LoadFighter(os.DirFS(content), "chars/fighter/fighter.def")
			if err != nil {
				return nil, err
			}
			fighter.Char.Intro, fighter.Char.Ending = storyboards[def][0], storyboards[def][1]
			return fighter, nil
		},
		Stage: func(def string) (*stage.Stage, error) { return closeStage(), nil },
	}
	f := NewFlow(nil, slices.Clone(arcadeChars), slices.Clone(arcadeStages), l, []mode.Mode{m})
	f.Rand = rand
	return inMode(t, f)
}

// everyoneHasStoryboards gives each arcadeChars character its own intro and
// ending, told apart by sprite group.
func everyoneHasStoryboards() map[string][2]*character.StoryboardFile {
	all := map[string][2]*character.StoryboardFile{}
	for i, e := range arcadeChars {
		all[e.DefPath] = [2]*character.StoryboardFile{sceneFile(introGroup(i)), sceneFile(endingGroup(i))}
	}
	return all
}

var introEndingSteps = []string{stepSelectP1, stepIntro, stepVS, stepMatch, stepContinue, stepVictory, stepEnding}

func arcadeWithStoryboards(t *testing.T, storyboards map[string][2]*character.StoryboardFile) *Flow {
	t.Helper()
	src := ladderSrc(`"count": 1`, pool2, "nextOpponent", "continue", introEndingSteps...)
	f := storyboardFlow(t, src, storyboards, scripted(t, 0, 0, 0, 0))
	f.VictoryTicks = 5
	return f
}

// tickFlowUntil ticks the flow until pred holds, failing after limit ticks.
func tickFlowUntil(t *testing.T, f *Flow, pred func() bool) {
	t.Helper()
	for range 1000 {
		if pred() {
			return
		}
		f.Tick([2]input.TickInput{})
	}
	t.Fatalf("never happened; screen = %v (%q)", f.Screen, f.Message)
}

func TestIntro_PlaysAfterTheSelectAndBeforeTheVersusScreen(t *testing.T) {
	f := arcadeWithStoryboards(t, everyoneHasStoryboards())
	pick(f, 1) // b
	if f.Screen != ScreenStoryboard || f.Storyboard == nil {
		t.Fatalf("screen = %v (%q), want the intro", f.Screen, f.Message)
	}
	f.Tick([2]input.TickInput{})
	if g := f.Storyboard.View().Layers[0].Group; g != introGroup(1) {
		t.Errorf("intro sprite group %d, want the intro of b: %d", g, introGroup(1))
	}
	f.Tick([2]input.TickInput{})
	if f.Screen != ScreenStoryboard {
		t.Fatalf("screen = %v after 2 ticks, want the intro still playing", f.Screen)
	}
	f.Tick([2]input.TickInput{})
	if f.Screen != ScreenVersus {
		t.Errorf("screen = %v after the intro, want the VS screen", f.Screen)
	}
}

func TestIntro_CancelEndsItAndGoesOnToTheVersusScreen(t *testing.T) {
	f := arcadeWithStoryboards(t, everyoneHasStoryboards())
	pick(f, 0)
	f.Navigate(NavCancel)
	f.Tick([2]input.TickInput{})
	if f.Screen != ScreenVersus {
		t.Errorf("screen = %v, want the VS screen after cancelling the intro", f.Screen)
	}
}

func TestIntro_ACharacterWithoutOneGoesStraightToTheVersusScreen(t *testing.T) {
	f := arcadeWithStoryboards(t, map[string][2]*character.StoryboardFile{})
	pick(f, 0)
	if f.Screen != ScreenVersus {
		t.Errorf("screen = %v (%q), want the VS screen", f.Screen, f.Message)
	}
}

func TestIntro_AStoryboardThatCouldNotBeReadIsSkipped(t *testing.T) {
	broken := sceneFile(1)
	broken.Error = "character: parsing storyboard file \"intro.def\": nope"
	noScenes := sbFile(storyboard.SceneDef{StartScene: 1}, nil, sbScene(3, sbSprite(1)))
	for name, file := range map[string]*character.StoryboardFile{"read error": broken, "start scene out of range": noScenes} {
		f := arcadeWithStoryboards(t, map[string][2]*character.StoryboardFile{"a": {file, nil}})
		pick(f, 0)
		if f.Screen != ScreenVersus {
			t.Errorf("%s: screen = %v (%q), want the VS screen", name, f.Screen, f.Message)
		}
	}
}

func TestIntro_ACharacterThatFailsToLoadGoesOnToTheVersusScreen(t *testing.T) {
	f := arcadeWithStoryboards(t, everyoneHasStoryboards())
	f.Loader.Fighter = func(string) (*Fighter, error) { return nil, errors.New("no such character") }
	pick(f, 0)
	if f.Screen != ScreenVersus {
		t.Errorf("screen = %v (%q), want the VS screen: the match reports the load failure", f.Screen, f.Message)
	}
}

func TestEnding_PlaysAfterTheVictoryScreenThenTheMainMenu(t *testing.T) {
	f := arcadeWithStoryboards(t, everyoneHasStoryboards())
	pick(f, 0) // a, who fights b or c
	tickFlowUntil(t, f, func() bool { return f.Screen == ScreenVersus })
	f.Navigate(NavConfirm)
	finishMatch(t, f, match.SideP1)
	if f.Screen != ScreenVictory {
		t.Fatalf("screen = %v (%q), want the victory screen first", f.Screen, f.Message)
	}
	tickFlowUntil(t, f, func() bool { return f.Screen != ScreenVictory })
	if f.Screen != ScreenStoryboard {
		t.Fatalf("screen = %v after the victory screen, want the ending", f.Screen)
	}
	f.Tick([2]input.TickInput{})
	if g := f.Storyboard.View().Layers[0].Group; g != endingGroup(0) {
		t.Errorf("ending sprite group %d, want the ending of a (the player's), not the opponent's: %d", g, endingGroup(0))
	}
	tickFlowUntil(t, f, func() bool { return f.Screen != ScreenStoryboard })
	if f.Screen != ScreenMainMenu {
		t.Errorf("screen = %v after the ending, want the main menu", f.Screen)
	}
}

func TestEnding_ConfirmOnTheVictoryScreenGoesOnToTheEnding(t *testing.T) {
	f := arcadeWithStoryboards(t, everyoneHasStoryboards())
	pick(f, 0)
	tickFlowUntil(t, f, func() bool { return f.Screen == ScreenVersus })
	f.Navigate(NavConfirm)
	finishMatch(t, f, match.SideP1)
	f.Navigate(NavConfirm)
	if f.Screen != ScreenStoryboard {
		t.Errorf("screen = %v, want the ending", f.Screen)
	}
}

func TestEnding_ACharacterWithoutOneShowsTheMainMenuAfterTheVictoryScreen(t *testing.T) {
	f := arcadeWithStoryboards(t, map[string][2]*character.StoryboardFile{"a": {sceneFile(1), nil}})
	pick(f, 0)
	tickFlowUntil(t, f, func() bool { return f.Screen == ScreenVersus })
	f.Navigate(NavConfirm)
	finishMatch(t, f, match.SideP1)
	tickFlowUntil(t, f, func() bool { return f.Screen != ScreenVictory })
	if f.Screen != ScreenMainMenu {
		t.Errorf("screen = %v, want the main menu", f.Screen)
	}
}

func TestEnding_AfterALostFightNothingPlays(t *testing.T) {
	f := arcadeWithStoryboards(t, everyoneHasStoryboards())
	pick(f, 0)
	tickFlowUntil(t, f, func() bool { return f.Screen == ScreenVersus })
	f.Navigate(NavConfirm)
	finishMatch(t, f, match.SideP2)
	f.Navigate(NavRight) // No
	f.Navigate(NavConfirm)
	if f.Screen != ScreenMainMenu {
		t.Errorf("screen = %v, want the main menu: a game over has no ending", f.Screen)
	}
}

func TestIntro_ContinueAfterALossDoesNotPlayItAgain(t *testing.T) {
	f := arcadeWithStoryboards(t, everyoneHasStoryboards())
	pick(f, 0)
	tickFlowUntil(t, f, func() bool { return f.Screen == ScreenVersus })
	f.Navigate(NavConfirm)
	finishMatch(t, f, match.SideP2)
	if f.Screen != ScreenContinue {
		t.Fatalf("screen = %v, want the continue screen", f.Screen)
	}
	f.Navigate(NavConfirm) // Yes
	if f.Screen != ScreenMatch {
		t.Errorf("screen = %v after Yes, want the same fight again, without the intro", f.Screen)
	}
}

func TestIntro_ARetryOfARunDoesNotPlayItAgain(t *testing.T) {
	f := arcadeWithStoryboards(t, everyoneHasStoryboards())
	pick(f, 0)
	tickFlowUntil(t, f, func() bool { return f.Screen == ScreenVersus })
	f.retryRun()
	if f.Screen != ScreenVersus {
		t.Errorf("screen = %v (%q) after a retry, want the VS screen: the intro is not replayed", f.Screen, f.Message)
	}
}

func TestIntro_ComingBackToTheSelectAndPickingAgainPlaysItAgain(t *testing.T) {
	f := arcadeWithStoryboards(t, everyoneHasStoryboards())
	pick(f, 0)
	tickFlowUntil(t, f, func() bool { return f.Screen == ScreenVersus })
	f.Navigate(NavCancel) // back to the select
	pick(f, 1)
	if f.Screen != ScreenStoryboard {
		t.Errorf("screen = %v, want the intro of the new pick", f.Screen)
	}
}

func TestStoryboards_AModeWithoutTheStepsPlaysNone(t *testing.T) {
	src := ladderSrc(`"count": 1`, pool2, "nextOpponent", "continue", arcadeFlowSteps...)
	f := storyboardFlow(t, src, everyoneHasStoryboards(), scripted(t, 0, 0, 0, 0))
	f.VictoryTicks = 5
	seen := false
	check := func() {
		if f.Screen == ScreenStoryboard {
			seen = true
		}
	}
	pick(f, 0)
	check()
	f.Navigate(NavConfirm)
	finishMatch(t, f, match.SideP1)
	check()
	tickFlowUntil(t, f, func() bool { check(); return f.Screen == ScreenMainMenu })
	if seen {
		t.Error("a storyboard played in a mode that lists no intro or ending")
	}
}

func TestStoryboards_TheyOwnTheMusicWhilePlaying(t *testing.T) {
	f := arcadeWithStoryboards(t, everyoneHasStoryboards())
	pick(f, 0)
	if f.Screen != ScreenStoryboard {
		t.Fatalf("screen = %v, want the intro", f.Screen)
	}
	path, owner, menu := f.Music()
	if path != "" || owner != nil || menu != "" {
		t.Errorf("Music() = %q, %v, %q; want silence: the storyboard plays its own music", path, owner, menu)
	}
}

// On a two-scene intro, the start button (Return on a keyboard) skips to the
// second scene and an attack button (a keyboard's attack keys) ends the whole
// intro; key.skip naming no start leaves start with nothing to do.
func TestIntro_StartSkipsTheSceneAndAnAttackButtonEndsTheIntro(t *testing.T) {
	twoScenes := func(def storyboard.SceneDef) map[string][2]*character.StoryboardFile {
		file := sbFile(def, nil, sbScene(100, sbSprite(1)), sbScene(100, sbSprite(2)))
		all := map[string][2]*character.StoryboardFile{}
		for _, e := range arcadeChars {
			all[e.DefPath] = [2]*character.StoryboardFile{file, nil}
		}
		return all
	}
	cases := []struct {
		name   string
		def    storyboard.SceneDef
		nav    Nav
		screen Screen
		group  int
	}{
		{"start skips the scene", storyboard.SceneDef{}, NavPause, ScreenStoryboard, 2},
		{"an attack button ends the intro", storyboard.SceneDef{}, NavConfirm, ScreenVersus, 0},
		{"start with no skip key does nothing", storyboard.SceneDef{SkipKeys: []string{"a"}}, NavPause, ScreenStoryboard, 1},
	}
	for _, c := range cases {
		f := arcadeWithStoryboards(t, twoScenes(c.def))
		pick(f, 0)
		f.Tick([2]input.TickInput{})
		f.Navigate(c.nav)
		f.Tick([2]input.TickInput{})
		if f.Screen != c.screen {
			t.Errorf("%s: screen = %v, want %v", c.name, f.Screen, c.screen)
			continue
		}
		if c.group != 0 && f.Storyboard.View().Layers[0].Group != c.group {
			t.Errorf("%s: group %d, want %d", c.name, f.Storyboard.View().Layers[0].Group, c.group)
		}
	}
}

// With key.skip = x and key.cancel = a, the intro skips on the press of x and
// ends on the press of a, whoever's device it comes from; a press off the
// storyboard goes nowhere.
func TestIntro_ANamedButtonSkipsOrCancelsByItsName(t *testing.T) {
	def := storyboard.SceneDef{SkipKeys: []string{"x"}, CancelKeys: []string{"a"}}
	file := sbFile(def, nil, sbScene(100, sbSprite(1)), sbScene(100, sbSprite(2)))
	all := map[string][2]*character.StoryboardFile{}
	for _, e := range arcadeChars {
		all[e.DefPath] = [2]*character.StoryboardFile{file, nil}
	}
	cases := []struct {
		button string
		screen Screen
		group  int
	}{
		{"x", ScreenStoryboard, 2},
		{"a", ScreenVersus, 0},
		{"s", ScreenStoryboard, 1},
	}
	for _, c := range cases {
		f := arcadeWithStoryboards(t, all)
		pick(f, 0)
		f.Tick([2]input.TickInput{})
		f.PressStoryboardButton(c.button)
		f.Tick([2]input.TickInput{})
		if f.Screen != c.screen {
			t.Errorf("%s: screen = %v, want %v", c.button, f.Screen, c.screen)
			continue
		}
		if c.group != 0 && f.Storyboard.View().Layers[0].Group != c.group {
			t.Errorf("%s: group %d, want %d", c.button, f.Storyboard.View().Layers[0].Group, c.group)
		}
	}
}

func TestFlow_PressStoryboardButtonOffAStoryboardDoesNothing(t *testing.T) {
	f := arcadeWithStoryboards(t, everyoneHasStoryboards())
	f.Screen = ScreenMainMenu
	f.Storyboard = nil
	f.PressStoryboardButton("a")
	if f.Screen != ScreenMainMenu {
		t.Errorf("screen = %v", f.Screen)
	}
}
