package gfx

import (
	"github.com/openkakutou/game/native/internal/game"
	"github.com/veandco/go-sdl2/sdl"
)

// Gamepads opens SDL game controllers as they are plugged in and reads their
// state; who drives which player is decided by game.Pads.
type Gamepads struct {
	pads  game.Pads
	open  [game.Players]*sdl.GameController
	navs  []game.Nav
	names []string
	ready bool
}

// NewGamepads starts SDL's controller subsystem. If that fails the result still
// works and simply never has a controller, so the keyboard stays in charge.
func NewGamepads() *Gamepads {
	g := &Gamepads{navs: make([]game.Nav, 0, 8), names: make([]string, 0, game.PadButtons+1)}
	g.ready = sdl.InitSubSystem(sdl.INIT_GAMECONTROLLER) == nil
	return g
}

// NoGamepads never opens a controller: the keyboard is the only input.
func NoGamepads() *Gamepads {
	return &Gamepads{navs: make([]game.Nav, 0, 8), names: make([]string, 0, game.PadButtons+1)}
}

// Has reports whether the player has a controller open.
func (g *Gamepads) Has(player int) bool {
	return g != nil && g.pads.Has(player) && g.open[player] != nil
}

// Close releases the open controllers.
func (g *Gamepads) Close() {
	if g == nil {
		return
	}
	for i, c := range g.open {
		if c != nil {
			c.Close()
			g.open[i] = nil
		}
	}
}

func (g *Gamepads) add(deviceIndex int) {
	if g == nil || !g.ready {
		return
	}
	c := sdl.GameControllerOpen(deviceIndex)
	if c == nil {
		return
	}
	id := int32(c.Joystick().InstanceID())
	player, ok := g.pads.Connect(id)
	if !ok || g.open[player] != nil {
		c.Close() // fifth pad, or this one is already open
		return
	}
	g.open[player] = c
}

func (g *Gamepads) remove(instance sdl.JoystickID) {
	if g == nil {
		return
	}
	for i, c := range g.open {
		if c != nil && int32(c.Joystick().InstanceID()) == int32(instance) {
			g.pads.Disconnect(int32(instance))
			c.Close()
			g.open[i] = nil
		}
	}
}

// menuPad is the buttons the menus read, whatever the player bound: A, B and
// Start.
var menuPad = [len(game.PadActions)]sdl.GameControllerButton{
	sdl.CONTROLLER_BUTTON_A, sdl.CONTROLLER_BUTTON_B, sdl.CONTROLLER_BUTTON_X, sdl.CONTROLLER_BUTTON_Y,
	sdl.CONTROLLER_BUTTON_LEFTSHOULDER, sdl.CONTROLLER_BUTTON_RIGHTSHOULDER, sdl.CONTROLLER_BUTTON_START,
}

// state reads the player's controller, its buttons as bound to
// game.PadActions; false means use the keyboard.
func (g *Gamepads) state(player int, buttons *[len(game.PadActions)]sdl.GameControllerButton) (game.PadState, bool) {
	var s game.PadState
	if g == nil || !g.pads.Has(player) || g.open[player] == nil {
		return s, false
	}
	c := g.open[player]
	pressed := func(b sdl.GameControllerButton) bool { return c.Button(b) != 0 }
	s.Up, s.Down = pressed(sdl.CONTROLLER_BUTTON_DPAD_UP), pressed(sdl.CONTROLLER_BUTTON_DPAD_DOWN)
	s.Left, s.Right = pressed(sdl.CONTROLLER_BUTTON_DPAD_LEFT), pressed(sdl.CONTROLLER_BUTTON_DPAD_RIGHT)
	s.StickX, s.StickY = c.Axis(sdl.CONTROLLER_AXIS_LEFTX), c.Axis(sdl.CONTROLLER_AXIS_LEFTY)
	for i := range s.Buttons {
		s.Buttons[i] = pressed(buttons[i])
	}
	s.Start = pressed(buttons[game.PadButtons])
	return s, true
}

// navigate feeds newly pressed controller buttons to the menus; in a match
// the player's bound start button pauses. On a storyboard every pad's bound
// buttons go to it by name instead (game.Pads.ButtonPresses), and no menu input
// does: B is the button "b", not a cancel. With skip the presses are only
// noted: they were this frame's bindings, not menu inputs.
func (g *Gamepads) navigate(f *game.Flow, b *Bindings, skip bool) {
	inMatch := f.Screen == game.ScreenMatch
	onStoryboard := f.Screen == game.ScreenStoryboard
	for p := 0; p < game.Players; p++ {
		menu, ok := g.state(p, &menuPad)
		if !ok {
			continue
		}
		bound, _ := g.state(p, &b.pads[p])
		g.navs = g.pads.Navs(p, menu, bound, inMatch, g.navs[:0])
		g.names = g.pads.ButtonPresses(p, bound, g.names[:0])
		if skip {
			continue
		}
		if onStoryboard {
			for _, name := range g.names {
				f.PressStoryboardButton(name)
			}
			continue
		}
		for _, n := range g.navs {
			f.NavigateBy(n, p)
		}
	}
}
