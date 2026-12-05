package game

import (
	"slices"
	"testing"
)

func TestMainMenu_OmittingQuitListsModesThenOptionsOnly(t *testing.T) {
	f := twoModeFlow(t)
	f.OmitQuit = true
	if want := []string{"Arcade", "Versus", "Replays", "Options"}; !slices.Equal(f.MainMenuItems(), want) {
		t.Fatalf("items = %q, want %q", f.MainMenuItems(), want)
	}
}

func TestMainMenu_WithQuitStillListsIt(t *testing.T) {
	f := twoModeFlow(t)
	if want := []string{"Arcade", "Versus", "Replays", "Options", "Quit"}; !slices.Equal(f.MainMenuItems(), want) {
		t.Fatalf("items = %q, want %q", f.MainMenuItems(), want)
	}
}

func TestMainMenu_WithoutQuitDownFromOptionsWrapsToTheFirstModeAndUpReachesOptions(t *testing.T) {
	f := twoModeFlow(t)
	f.OmitQuit = true
	navAll(f, NavConfirm) // title -> main menu
	navAll(f, NavDown, NavDown, NavDown)
	if f.MenuCursor != 3 {
		t.Fatalf("cursor = %d, want 3 (Options)", f.MenuCursor)
	}
	f.Navigate(NavDown)
	if f.MenuCursor != 0 {
		t.Errorf("down from Options: cursor = %d, want 0 (wrapped to the first mode)", f.MenuCursor)
	}
	f.Navigate(NavUp)
	if f.MenuCursor != 3 {
		t.Errorf("up from the first mode: cursor = %d, want 3 (Options)", f.MenuCursor)
	}
}

func TestMainMenu_WithoutQuitConfirmOnOptionsOpensThemAndQuitIsNeverSet(t *testing.T) {
	f := twoModeFlow(t)
	f.OmitQuit = true
	navAll(f, NavConfirm, NavUp, NavConfirm) // main menu, wrap up to Options, open
	if f.Screen != ScreenOptions || f.Quit {
		t.Fatalf("screen = %v, quit = %v, want the options and no quit", f.Screen, f.Quit)
	}
}

func TestOptions_OmittingControlsListsTheOtherConcernsThenBack(t *testing.T) {
	f := twoModeFlow(t)
	f.OmitControls = true
	navAll(f, NavConfirm, NavDown, NavDown, NavDown, NavConfirm) // main menu, Options
	want := []string{"Gameplay", "Audio", "Video", "Appearance", "Back"}
	if f.Screen != ScreenOptions || !slices.Equal(f.OptionsItems(), want) {
		t.Fatalf("screen = %v, items = %q, want the options listing %q", f.Screen, f.OptionsItems(), want)
	}
	rows := f.OptionsRows()
	for i, label := range want {
		if rows[i].Label != label {
			t.Errorf("row %d = %q, want %q", i, rows[i].Label, label)
		}
	}
}

func TestOptions_WithoutControlsTheCursorMapsToTheRightConcern(t *testing.T) {
	f := twoModeFlow(t)
	f.OmitControls = true
	navAll(f, NavConfirm, NavDown, NavDown, NavDown, NavConfirm)
	navAll(f, NavDown, NavDown, NavDown, NavConfirm) // 4th row: Appearance
	if f.Screen != ScreenOptionsAppearance {
		t.Fatalf("screen = %v, want the appearance options", f.Screen)
	}
	f.Navigate(NavCancel) // back to the list, the cursor on Appearance
	if f.Screen != ScreenOptions || f.OptionsCursor() != 3 {
		t.Errorf("screen = %v, cursor = %d, want the options list at row 3", f.Screen, f.OptionsCursor())
	}
}

func TestOptions_WithoutControlsDownFromBackWrapsAndBackLeavesOptions(t *testing.T) {
	f := twoModeFlow(t)
	f.OmitControls = true
	navAll(f, NavConfirm, NavDown, NavDown, NavDown, NavConfirm)
	f.Navigate(NavUp) // wraps to Back
	if f.OptionsCursor() != 4 {
		t.Fatalf("cursor = %d, want 4 (Back)", f.OptionsCursor())
	}
	f.Navigate(NavConfirm)
	if f.Screen != ScreenMainMenu {
		t.Errorf("screen = %v, want the main menu", f.Screen)
	}
}

func TestOptions_WithControlsStillListsControlsFourth(t *testing.T) {
	f := twoModeFlow(t)
	navAll(f, NavConfirm, NavDown, NavDown, NavDown, NavConfirm)
	want := []string{"Gameplay", "Audio", "Video", "Controls", "Appearance", "Back"}
	if !slices.Equal(f.OptionsItems(), want) {
		t.Fatalf("items = %q, want %q", f.OptionsItems(), want)
	}
}

func TestOptions_OmittingVideoListsTheOtherConcernsThenBack(t *testing.T) {
	f := twoModeFlow(t)
	f.OmitVideo = true
	navAll(f, NavConfirm, NavDown, NavDown, NavDown, NavConfirm) // main menu, Options
	want := []string{"Gameplay", "Audio", "Controls", "Appearance", "Back"}
	if f.Screen != ScreenOptions || !slices.Equal(f.OptionsItems(), want) {
		t.Fatalf("screen = %v, items = %q, want the options listing %q", f.Screen, f.OptionsItems(), want)
	}
}

func TestOptions_OmittingVideoAndControlsLeavesGameplayAudioAppearance(t *testing.T) {
	f := twoModeFlow(t)
	f.OmitVideo, f.OmitControls = true, true
	navAll(f, NavConfirm, NavDown, NavDown, NavDown, NavConfirm)
	want := []string{"Gameplay", "Audio", "Appearance", "Back"}
	if !slices.Equal(f.OptionsItems(), want) {
		t.Fatalf("items = %q, want %q", f.OptionsItems(), want)
	}
	navAll(f, NavDown, NavDown, NavConfirm) // third row: Appearance
	if f.Screen != ScreenOptionsAppearance {
		t.Fatalf("screen = %v, want the appearance options", f.Screen)
	}
	f.Navigate(NavCancel)
	if f.Screen != ScreenOptions || f.OptionsCursor() != 2 {
		t.Errorf("screen = %v, cursor = %d, want the options list at row 2", f.Screen, f.OptionsCursor())
	}
}
