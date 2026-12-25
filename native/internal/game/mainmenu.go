package game

import (
	"slices"

	"github.com/openkakutou/game/native/internal/mode"
)

// The entries of the main menu that are no mode, by the ids a screenpack's
// title menu names them with (screenpack docs/format.md); a mode's is its own.
const (
	entryReplays = "replays"
	entryOptions = "options"
	entryExit    = "exit"
)

// menuEntry is an entry of the main menu: a mode (its index in Flow.Modes), or
// -1 and one of the entries above.
type menuEntry struct {
	id, label string
	mode      int
}

func mainMenuEntries(modes []mode.Mode) []menuEntry {
	var entries []menuEntry
	for i, m := range modes {
		entries = append(entries, menuEntry{m.ID, m.Name, i})
	}
	return append(entries,
		menuEntry{entryReplays, "Replays", -1},
		menuEntry{entryOptions, "Options", -1},
		menuEntry{entryExit, "Quit", -1})
}

// ArrangeMainMenu sets the ids of the entries the main menu lists first, in
// that order, and of those it hides, as the screenpack's title menu names them.
// Ids it does not know are ignored. The cursor stays on its entry, or goes to
// the first one when its entry is hidden.
func (f *Flow) ArrangeMainMenu(order, hidden []string) {
	on := menuEntry{}
	if entries := f.mainMenu(); f.MenuCursor < len(entries) {
		on = entries[f.MenuCursor]
	}
	f.menuOrder, f.menuHidden = order, hidden
	f.MenuCursor = 0
	f.menuCursorOn(on)
}

// menuCursorOn puts the cursor on an entry; it stays where it is when the menu
// does not show it.
func (f *Flow) menuCursorOn(e menuEntry) {
	at := slices.Index(f.mainMenu(), e)
	if at >= 0 {
		f.MenuCursor = at
	}
}

// mainMenu is the main menu's entries as shown: those the screenpack puts
// first, then the modes, Replays, Options and Quit, without the hidden ones nor,
// with OmitQuit, Quit. A screenpack that hides them all hides none: the menu is
// the only way to a match. The next call replaces the slice.
func (f *Flow) mainMenu() []menuEntry {
	f.menuShown = f.appendMenu(f.menuShown[:0], f.menuHidden)
	if len(f.menuShown) == 0 {
		f.menuShown = f.appendMenu(f.menuShown, nil)
	}
	return f.menuShown
}

func (f *Flow) appendMenu(dst []menuEntry, hidden []string) []menuEntry {
	for _, id := range f.menuOrder {
		for _, e := range f.menuEntries {
			if e.id == id && f.offers(id, hidden) && !slices.Contains(dst, e) {
				dst = append(dst, e)
			}
		}
	}
	for _, e := range f.menuEntries {
		if f.offers(e.id, hidden) && !slices.Contains(dst, e) {
			dst = append(dst, e)
		}
	}
	return dst
}

// offers is whether the main menu shows the entry id when it hides hidden.
func (f *Flow) offers(id string, hidden []string) bool {
	if f.OmitQuit && id == entryExit {
		return false
	}
	return !slices.Contains(hidden, id)
}

// MainMenuItems are the main menu's labels, as the screenpack arranges them:
// each mode's name, Replays, Options and, unless OmitQuit, Quit. The next call
// replaces the slice.
func (f *Flow) MainMenuItems() []string {
	f.menuLabels = f.menuLabels[:0]
	for _, e := range f.mainMenu() {
		f.menuLabels = append(f.menuLabels, e.label)
	}
	return f.menuLabels
}

func (f *Flow) navMainMenu(n Nav) {
	entries := f.mainMenu()
	switch n {
	case NavUp:
		f.MenuCursor = wrap(f.MenuCursor, -1, len(entries))
	case NavDown:
		f.MenuCursor = wrap(f.MenuCursor, 1, len(entries))
	case NavConfirm:
		f.enterMenuEntry(entries[f.MenuCursor])
	case NavCancel:
		f.Screen = ScreenTitle
	}
}

func (f *Flow) enterMenuEntry(e menuEntry) {
	if e.mode >= 0 {
		f.enterMode(e.mode)
		return
	}
	switch e.id {
	case entryReplays:
		f.ReplayCursor = 0
		f.openReplays()
	case entryOptions:
		f.openOptions(false)
	case entryExit:
		f.Quit = true
	}
}
