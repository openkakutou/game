package game

import (
	"slices"
	"testing"
)

// The screenpack's title menu hides entries and puts some first (screenpack
// docs/format.md, "Menus"): the ids are the modes' and replays, options, exit.
func TestMainMenu_HidesAndOrdersTheEntriesTheScreenpackNames(t *testing.T) {
	for name, tc := range map[string]struct {
		order, hidden []string
		omitQuit      bool
		want          []string
	}{
		"nothing named":                       {want: []string{"Arcade", "Versus", "Replays", "Options", "Quit"}},
		"hidden":                              {hidden: []string{"arcade", "replays", "exit"}, want: []string{"Versus", "Options"}},
		"ordered first, the others after":     {order: []string{"options", "versus"}, want: []string{"Options", "Versus", "Arcade", "Replays", "Quit"}},
		"both":                                {order: []string{"versus", "arcade"}, hidden: []string{"arcade"}, want: []string{"Versus", "Replays", "Options", "Quit"}},
		"unknown ids and repeats":             {order: []string{"gone", "exit", "exit"}, hidden: []string{"other"}, want: []string{"Quit", "Arcade", "Versus", "Replays", "Options"}},
		"no Quit to put first on the web":     {order: []string{"exit", "versus"}, omitQuit: true, want: []string{"Versus", "Arcade", "Replays", "Options"}},
		"everything hidden is nothing hidden": {hidden: []string{"arcade", "versus", "replays", "options", "exit"}, want: []string{"Arcade", "Versus", "Replays", "Options", "Quit"}},
	} {
		t.Run(name, func(t *testing.T) {
			f := twoModeFlow(t)
			f.OmitQuit = tc.omitQuit
			f.ArrangeMainMenu(tc.order, tc.hidden)
			if got := f.MainMenuItems(); !slices.Equal(got, tc.want) {
				t.Errorf("items = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestMainMenu_ArrangedItEntersWhatItsCursorIsOn(t *testing.T) {
	f := twoModeFlow(t)
	f.ArrangeMainMenu([]string{"options", "versus"}, []string{"arcade"})
	f.Navigate(NavConfirm)
	f.Navigate(NavUp)
	if f.MenuCursor != 3 {
		t.Fatalf("cursor = %d, want wrap to Quit (3)", f.MenuCursor)
	}
	f.Navigate(NavDown)
	f.Navigate(NavConfirm) // Options
	if f.Screen != ScreenOptions {
		t.Fatalf("screen = %v, want the options", f.Screen)
	}
	f.Navigate(NavCancel)
	f.Navigate(NavDown)
	f.Navigate(NavConfirm) // Versus
	if f.Mode.ID != "versus" || f.Screen != ScreenSelect {
		t.Fatalf("mode = %q screen = %v, want Versus on its character select", f.Mode.ID, f.Screen)
	}
	f.Navigate(NavCancel)
	if f.Screen != ScreenMainMenu || f.MenuCursor != 1 {
		t.Errorf("back: screen = %v cursor = %d, want the main menu on Versus (1)", f.Screen, f.MenuCursor)
	}
}

// Another screenpack chosen in the options arranges the menu again: the cursor
// stays on the entry it was on, or on the first when that one is now hidden.
func TestMainMenu_ArrangedAgainKeepsItsCursorOnItsEntry(t *testing.T) {
	f := twoModeFlow(t)
	f.Navigate(NavConfirm)
	f.MenuCursor = 3 // Options
	f.ArrangeMainMenu([]string{"options"}, nil)
	if f.MenuCursor != 0 {
		t.Errorf("cursor = %d, want 0, where Options now is", f.MenuCursor)
	}
	f.ArrangeMainMenu(nil, []string{"arcade"})
	if f.MenuCursor != 2 {
		t.Errorf("cursor = %d, want 2, where Options now is", f.MenuCursor)
	}
	f.ArrangeMainMenu(nil, []string{"options"})
	if f.MenuCursor != 0 {
		t.Errorf("cursor = %d, want the first entry: its own is hidden", f.MenuCursor)
	}
}
