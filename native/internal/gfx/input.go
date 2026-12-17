package gfx

import (
	"slices"

	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/game/native/internal/game"
	"github.com/openkakutou/game/native/internal/touch"
	"github.com/veandco/go-sdl2/sdl"
)

// Held reads the players' held inputs into dst, reusing the button maps
// already in dst so a tick allocates nothing. A player with a controller uses
// it instead of the keyboard; the touch layout, while shown, replaces the
// keyboard's player; players 3 and 4 have no keyboard keys, so
// without a controller they hold nothing.
func Held(dst *[game.Players]input.TickInput, pads *Gamepads, b *Bindings, fingers *touch.Pad) {
	keys := sdl.GetKeyboardState()
	for i := range dst {
		if fingers.Visible() && i == pads.pads.KeyboardPlayer() {
			fingers.Held(&dst[i])
			continue
		}
		if s, ok := pads.state(i, &b.pads[i]); ok {
			s.Apply(&dst[i])
			continue
		}
		if i >= len(b.keys) {
			dst[i].Up, dst[i].Down, dst[i].Left, dst[i].Right = false, false, false, false
			clear(dst[i].Buttons)
			continue
		}
		k, in := &b.keys[i], &dst[i]
		in.Up, in.Down = keys[k[0]] != 0, keys[k[1]] != 0
		in.Left, in.Right = keys[k[2]] != 0, keys[k[3]] != 0
		if in.Buttons == nil {
			in.Buttons = make(map[string]bool, len(k)-game.KeyDirections)
		}
		for a := game.KeyDirections; a < len(k); a++ {
			in.Buttons[game.KeyboardActions[a]] = keys[k[a]] != 0
		}
	}
}

// PollEvents drains SDL events, turning key presses and controller changes
// into menu inputs for f. It reports false when the window was closed.
//
// While the controls screen waits for a key or button, the next one goes to
// f.Bind instead of the menus; Escape cancels the wait.
func PollEvents(f *game.Flow, pads *Gamepads, b *Bindings, fingers *touch.Pad) bool {
	device, waiting := f.WaitingForBinding()
	padWait := waiting && device == game.DevicePad
	for ev := sdl.PollEvent(); ev != nil; ev = sdl.PollEvent() {
		switch e := ev.(type) {
		case *sdl.QuitEvent:
			return false
		case *sdl.KeyboardEvent:
			if e.Type != sdl.KEYDOWN {
				continue
			}
			fingers.Hide()
			if device, waiting := f.WaitingForBinding(); waiting {
				bindKey(f, device, e)
				continue
			}
			if isClsnHotkey(e) {
				f.ClsnDisplay = !f.ClsnDisplay
				continue
			}
			if n, ok := keyNav(e.Keysym.Scancode, f.Screen, b.attackKeys(pads.pads.KeyboardPlayer()), e.Repeat != 0); ok {
				if n == game.NavCancel && isEscape(e.Keysym.Scancode) && f.Screen == game.ScreenMatch {
					n = game.NavPause // Escape and the Android back key pause; a match's other cancel inputs are fighter buttons
				}
				f.NavigateBy(n, pads.pads.KeyboardPlayer())
			}
		case *sdl.TouchFingerEvent:
			touchFinger(fingers, e)
		case *sdl.ControllerButtonEvent:
			if e.Type == sdl.CONTROLLERBUTTONDOWN {
				fingers.Hide()
			}
			if device, waiting := f.WaitingForBinding(); waiting && device == game.DevicePad && e.Type == sdl.CONTROLLERBUTTONDOWN {
				f.Bind(game.DevicePad, sdl.GameControllerGetStringForButton(sdl.GameControllerButton(e.Button)))
			}
		case *sdl.ControllerDeviceEvent:
			switch e.Type {
			case sdl.CONTROLLERDEVICEADDED:
				pads.add(int(e.Which))
			case sdl.CONTROLLERDEVICEREMOVED:
				pads.remove(e.Which)
			}
		}
	}
	// A button bound this frame is not also a menu press; during a keyboard
	// wait a pad's B still cancels it.
	pads.navigate(f, b, padWait)
	navigateTouch(f, fingers, pads, waiting)
	return true
}

// touchFinger moves a finger on the touch layout; SDL gives its position as a
// fraction of the window.
func touchFinger(fingers *touch.Pad, e *sdl.TouchFingerEvent) {
	width, height := fingers.Size()
	id, x, y := int64(e.FingerID), e.X*width, e.Y*height
	switch e.Type {
	case sdl.FINGERDOWN:
		fingers.Down(id, x, y)
	case sdl.FINGERMOTION:
		fingers.Move(id, x, y)
	case sdl.FINGERUP:
		fingers.Up(id)
	}
}

// navigateTouch feeds the layout's new presses to the menus as the keyboard
// player's. While a binding is awaited they are only noted, not menu inputs.
func navigateTouch(f *game.Flow, fingers *touch.Pad, pads *Gamepads, waiting bool) {
	navs := fingers.Navs(pads.navs[:0])
	if waiting {
		return
	}
	for _, n := range navs {
		f.NavigateBy(n, pads.pads.KeyboardPlayer())
	}
}

// bindKey handles a key press while the controls screen waits for a binding:
// Escape cancels (it is never bindable, menus need it), a key binds when a key
// is awaited and is otherwise ignored; held keys repeating do not rebind.
func bindKey(f *game.Flow, device game.Device, e *sdl.KeyboardEvent) {
	switch {
	case isEscape(e.Keysym.Scancode):
		f.Navigate(game.NavCancel)
	case device == game.DeviceKeyboard && e.Repeat == 0:
		f.Bind(game.DeviceKeyboard, sdl.GetScancodeName(e.Keysym.Scancode))
	}
}

// isClsnHotkey is Ctrl+C pressed, not repeated: Ikemen GO's key for the Clsn
// display (external/script/debug.lua:5).
func isClsnHotkey(e *sdl.KeyboardEvent) bool {
	return e.Keysym.Scancode == sdl.SCANCODE_C && e.Keysym.Mod&sdl.KMOD_CTRL != 0 && e.Repeat == 0
}

// isEscape is Escape and Android's back key, which both cancel.
func isEscape(sc sdl.Scancode) bool {
	return sc == sdl.SCANCODE_ESCAPE || sc == sdl.SCANCODE_AC_BACK
}

// keyNav is the menu input of a key press on a screen. On a storyboard the
// keyboard has the start button and the attack buttons Ikemen GO's
// key.skip and key.cancel name (defaultStoryboard.ini:2-3 @ 54d4148a): Return
// and keypad Enter are start (player 1's start key, defaultConfig.ini:453),
// the keyboard player's attack keys are an attack press, confirm. Space stays
// confirm and Escape and Backspace cancel. A held start or attack key (repeat)
// gives no input: Ikemen GO repeats only the directions (system.go:1419-1426)
// and fires `s` on the press frame (system.go:1473-1474). Everywhere else it
// is navFor.
func keyNav(sc sdl.Scancode, screen game.Screen, attackKeys []sdl.Scancode, repeat bool) (game.Nav, bool) {
	if screen != game.ScreenStoryboard {
		return navFor(sc)
	}
	if sc == sdl.SCANCODE_RETURN || sc == sdl.SCANCODE_KP_ENTER {
		return game.NavPause, !repeat
	}
	if slices.Contains(attackKeys, sc) {
		return game.NavConfirm, !repeat
	}
	return navFor(sc)
}

func navFor(sc sdl.Scancode) (game.Nav, bool) {
	switch sc {
	case sdl.SCANCODE_UP, sdl.SCANCODE_W:
		return game.NavUp, true
	case sdl.SCANCODE_DOWN, sdl.SCANCODE_S:
		return game.NavDown, true
	case sdl.SCANCODE_LEFT, sdl.SCANCODE_A:
		return game.NavLeft, true
	case sdl.SCANCODE_RIGHT, sdl.SCANCODE_D:
		return game.NavRight, true
	case sdl.SCANCODE_RETURN, sdl.SCANCODE_SPACE, sdl.SCANCODE_KP_ENTER:
		return game.NavConfirm, true
	case sdl.SCANCODE_ESCAPE, sdl.SCANCODE_BACKSPACE, sdl.SCANCODE_AC_BACK:
		return game.NavCancel, true
	}
	return 0, false
}
