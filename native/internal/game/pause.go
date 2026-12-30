package game

import (
	"fmt"
	"maps"

	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/engine/v2/match"
	"github.com/openkakutou/game/native/internal/mode"
	"github.com/openkakutou/lifebar/view"
)

// PauseItem is one entry of the in-match pause menu.
type PauseItem int

// Pause menu entries, named as Ikemen GO's default [Pause Menu]
// (resources/defaultMotif.ini: menu.itemname.back = Continue,
// characterchange = Character Change, exit = Exit). Restart and Options are
// OpenKakutou's; Move List is Ikemen GO's menu.itemname.commandlist.
const (
	PauseContinue PauseItem = iota
	PauseRestart
	PauseCharacterChange
	PauseMoveList
	PauseOptions
	PauseExit
	PauseResetPositions // offered by a mode (mode.PauseResetPositions)
	PauseDummy          // offered by a mode (mode.PauseDummy): cycles the dummy's setting
)

// Label is the entry's text.
func (p PauseItem) Label() string {
	switch p {
	case PauseContinue:
		return "Continue"
	case PauseRestart:
		return "Restart"
	case PauseCharacterChange:
		return "Character Change"
	case PauseMoveList:
		return "Move List"
	case PauseOptions:
		return "Options"
	case PauseResetPositions:
		return "Reset Positions"
	case PauseDummy:
		return "Dummy"
	}
	return "Exit"
}

var quickPauseItems = []PauseItem{PauseContinue, PauseRestart, PauseMoveList, PauseOptions, PauseExit}

// modePauseItems maps the pause entries a mode can list to the game's items.
var modePauseItems = map[mode.PauseEntry]PauseItem{
	mode.PauseResetPositions: PauseResetPositions,
	mode.PauseDummy:          PauseDummy,
}

// pauseItemsOf are the pause entries of a mode: the game's own, with the
// entries the mode lists after Restart.
func pauseItemsOf(m mode.Mode) []PauseItem {
	items := []PauseItem{PauseContinue, PauseRestart}
	for _, entry := range m.Pause {
		items = append(items, modePauseItems[entry])
	}
	return append(items, PauseCharacterChange, PauseMoveList, PauseOptions, PauseExit)
}

// PauseItems are the entries the pause menu offers: a quick versus match has
// no character select to go back to.
func (f *Flow) PauseItems() []PauseItem {
	if f.quick != nil {
		return quickPauseItems
	}
	return f.pauseItems
}

// PauseLabel is the text of item, which shows the dummy's current setting.
func (f *Flow) PauseLabel(item PauseItem) string {
	if item == PauseDummy {
		return dummyLabels[f.Dummy]
	}
	return item.Label()
}

// navPause handles a menu input while the match is paused: Start or cancel
// closes the menu, as Ikemen GO's menu.cancel.key.
func (f *Flow) navPause(n Nav) {
	if f.moveList.open {
		f.navMoveList(n)
		return
	}
	items := f.PauseItems()
	switch n {
	case NavUp:
		f.PauseCursor = wrap(f.PauseCursor, -1, len(items))
	case NavDown:
		f.PauseCursor = wrap(f.PauseCursor, 1, len(items))
	case NavCancel, NavPause:
		f.Paused = false
	case NavConfirm:
		f.choosePause(items[f.PauseCursor])
	}
}

func (f *Flow) choosePause(item PauseItem) {
	if item == PauseOptions {
		f.openOptions(true) // the match stays paused underneath
		return
	}
	if item == PauseMoveList {
		f.openMoveList()
		return
	}
	if item == PauseDummy {
		f.Dummy = f.Dummy.next()
		return
	}
	f.Paused = false
	switch item {
	case PauseRestart:
		f.start(f.lastChars, f.lastStage)
	case PauseResetPositions:
		// A finished round's banner is left alone: resetting it would undo
		// the round's end while its win is already counted.
		if f.Match.RoundEnded() {
			return
		}
		f.announcer, f.levelSounds = view.Announcer{}, LevelSounds{}
		err := f.Match.ResetPositions()
		if err != nil {
			f.fail(fmt.Sprintf("Could not reset the positions: %v", err))
		}
	case PauseCharacterChange:
		f.toSelect()
	case PauseExit:
		if f.quick != nil {
			f.Quit = true
			return
		}
		f.toMenu()
	}
}

// withoutMenuButtons takes out of the fighters' inputs the buttons held since the pause menu, while a character dialogue
// plays: the one that closed the menu does not skip a line (Ikemen GO reads the keys under its menu, v1.0.0,
// motif.go:2984-2987, and a key counts on its first frame).
func (f *Flow) withoutMenuButtons(slots *[match.MaxPlayers]input.TickInput) {
	resumed := f.resumed
	f.resumed = false
	talking := f.Match.Dialogue() != nil
	for slot := range slots {
		if resumed && talking {
			f.menuButtons[slot] = maps.Clone(slots[slot].Buttons)
		}
		if len(f.menuButtons[slot]) == 0 {
			continue
		}
		if !talking {
			f.menuButtons[slot] = nil
			continue
		}
		slots[slot].Buttons = f.stillFree(slot, slots[slot].Buttons)
	}
}

// stillFree is buttons without those the slot has held since the menu; one it let go of counts again.
func (f *Flow) stillFree(slot int, buttons map[string]bool) map[string]bool {
	free := map[string]bool{}
	for name, down := range buttons {
		if !down {
			delete(f.menuButtons[slot], name)
			continue
		}
		free[name] = !f.menuButtons[slot][name]
	}
	for name := range f.menuButtons[slot] {
		if !buttons[name] {
			delete(f.menuButtons[slot], name)
		}
	}
	return free
}
