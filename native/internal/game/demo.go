package game

import (
	"slices"

	"github.com/openkakutou/game/native/internal/mode"
)

// The title's demo (attract mode) follows Ikemen GO's, main.lua:3595-3760 and
// [Demo Mode] of defaultMotif.ini @ 54d4148a: the title idle counter starts a
// fight between two random characters on a random stage, both CPU at level 8
// (setCom(side, 8)), with no select and no VS screen (select.enabled = 0,
// vsscreen.enabled = 0); any cancel key ends it, and so does fight.endtime.

// demoModeID is the mode whose rules the demo match plays: two CPU sides.
const demoModeID = "watch"

// demoAILevel is the level of both CPUs of a demo.
const demoAILevel = 8

// demoHomeSide is the side at home in a demo, player 2's: Ikemen GO's demo
// leaves main.f_default's, where its watch mode gives player 1's (main.lua:2145, 2753).
const demoHomeSide = 1

// Demo is the title's attract mode, in ticks: the screenpack's demo part.
type Demo struct {
	Enabled bool
	// IdleTicks is how long the title is left alone before the demo starts
	// (title.waittime) and FightTicks how long the demo lasts (fight.endtime).
	IdleTicks, FightTicks int
	// Lifebar shows the lifebar during the demo (fight.bars.display).
	Lifebar bool
}

// tickTitle counts the title's idle time and starts the demo when it is over.
func (f *Flow) tickTitle() {
	if f.anyHeld() {
		f.idleTicks = 0
		return
	}
	f.idleTicks++
	if f.Demo.Enabled && f.idleTicks >= f.Demo.IdleTicks {
		f.startDemo()
	}
}

// anyHeld is whether any player holds a direction or a button.
func (f *Flow) anyHeld() bool {
	for _, in := range f.Held {
		if in.Up || in.Down || in.Left || in.Right {
			return true
		}
		for _, held := range in.Buttons {
			if held {
				return true
			}
		}
	}
	return false
}

// startDemo starts a match of the Watch mode between two random characters of
// its roster, on a random stage; no replay is recorded for it. Without a
// Watch mode, or when the match cannot start (a character or stage that does
// not load, an empty roster), the title stays as it was: a demo has no error
// screen, sound or menu cursor change to leave behind.
func (f *Flow) startDemo() {
	f.idleTicks = 0
	i := slices.IndexFunc(f.Modes, func(m mode.Mode) bool { return m.ID == demoModeID })
	if i < 0 {
		return
	}
	f.inDemo = true
	cursor, message, cues := f.MenuCursor, f.Message, len(f.menuCues)
	if f.setMode(i) {
		f.Picks[0] = f.charView[f.Rand(len(f.charView))]
		f.Picks[1] = f.charView[f.Rand(len(f.charView))]
		f.StageNo = f.stageView[f.Rand(len(f.stageView))]
		f.demoLeft = f.Demo.FightTicks
		f.startMatch()
	}
	f.MenuCursor = cursor // the main menu is left as the player left it
	if f.Screen != ScreenMatch {
		f.inDemo, f.Screen, f.Message, f.menuCues = false, ScreenTitle, message, f.menuCues[:cues]
	}
}

// endDemo shows the title again, its idle time started over.
func (f *Flow) endDemo() {
	f.inDemo, f.Match, f.idleTicks = false, nil, 0
	f.Screen = ScreenTitle
}

// BarsHidden is whether the match shows no life or power bars: -togglelifebars,
// or a demo whose screenpack hides them.
func (f *Flow) BarsHidden() bool {
	return f.HideLifebars || (f.inDemo && !f.Demo.Lifebar)
}

// DemoMatch is the match of the demo being played, nil when there is none.
func (f *Flow) DemoMatch() *Match {
	if f.inDemo {
		return f.Match
	}
	return nil
}
