package game

import "github.com/openkakutou/engine/v2/input"

// PadButtons is how many face/shoulder buttons are read, in the web build's
// standard order: A, B, X, Y, left shoulder, right shoulder.
const PadButtons = 6

// StickThreshold is the left-stick deflection (of 32767) from which an axis
// counts as a direction; below it is the dead zone.
const StickThreshold = 16384

var padButtonNames = PadActions[:PadButtons]

// PadState is one controller's raw state for a frame, decoded from SDL by the
// gfx package. StickY follows SDL: negative is up.
type PadState struct {
	Up, Down, Left, Right bool
	StickX, StickY        int16
	Buttons               [PadButtons]bool
	// Start is the pad's start action: the pause button of a match.
	Start bool
}

func (s PadState) dirs() (up, down, left, right bool) {
	return s.Up || s.StickY <= -StickThreshold,
		s.Down || s.StickY >= StickThreshold,
		s.Left || s.StickX <= -StickThreshold,
		s.Right || s.StickX >= StickThreshold
}

// Apply writes the state into in, reusing in.Buttons.
func (s PadState) Apply(in *input.TickInput) {
	in.Up, in.Down, in.Left, in.Right = s.dirs()
	if in.Buttons == nil {
		in.Buttons = make(map[string]bool, PadButtons)
	}
	for i, name := range padButtonNames {
		in.Buttons[name] = s.Buttons[i]
	}
}

// Players is how many players the game has: players 1 and 2 play the
// keyboard or a pad, players 3 and 4 only a pad (Ikemen GO's Players = 4,
// with no keyboard keys for P3 and P4).
const Players = 4

// Pads assigns connected controllers to players by connection order (first
// free player) and detects menu presses. A player with a pad uses it instead
// of the keyboard.
type Pads struct {
	ids  [Players]int32
	used [Players]bool
	prev [Players]padEdges
	// prevButtons are the fighter buttons and Start held on the previous call
	// of ButtonPresses.
	prevButtons [Players][PadButtons + 1]bool
}

// padButtonPresses are the names of the buttons of PadState.Buttons then its
// Start, as a storyboard's key.skip and key.cancel call them.
var padButtonPresses = [PadButtons + 1]string{"a", "b", "c", "x", "y", "z", "s"}

// padEdges is what was pressed on the previous frame: up, down, left, right, confirm, cancel, start.
type padEdges [7]bool

// Connect assigns a newly seen controller to the first player without one and
// returns that player. A controller that is already assigned keeps its player;
// a fifth one is ignored (shortcut: it is not queued for when a pad leaves,
// replug it then).
func (p *Pads) Connect(id int32) (player int, ok bool) {
	for i := range p.ids {
		if p.used[i] && p.ids[i] == id {
			return i, true
		}
	}
	for i := range p.ids {
		if !p.used[i] {
			p.ids[i], p.used[i], p.prev[i], p.prevButtons[i] = id, true, padEdges{}, [PadButtons + 1]bool{}
			return i, true
		}
	}
	return 0, false
}

// Disconnect frees the player holding the controller; unknown ids are ignored.
func (p *Pads) Disconnect(id int32) {
	for i := range p.ids {
		if p.used[i] && p.ids[i] == id {
			p.used[i], p.prev[i], p.prevButtons[i] = false, padEdges{}, [PadButtons + 1]bool{}
		}
	}
}

// Has reports whether the player has a controller (and so no keyboard).
func (p *Pads) Has(player int) bool {
	return player >= 0 && player < len(p.used) && p.used[player]
}

// Navs appends to dst the menu inputs newly pressed on the player's pad since
// the previous call: directions from d-pad or stick, A confirm, B cancel, all
// read from menu (the fixed menu buttons). Pause is menu's Start, except in a
// match, where it is bound's Start: the player's bound start button.
func (p *Pads) Navs(player int, menu, bound PadState, inMatch bool, dst []Nav) []Nav {
	if !p.Has(player) {
		return dst
	}
	var cur padEdges
	cur[0], cur[1], cur[2], cur[3] = menu.dirs()
	cur[4], cur[5], cur[6] = menu.Buttons[0], menu.Buttons[1], menu.Start
	if inMatch {
		cur[6] = bound.Start
	}
	navs := [7]Nav{NavUp, NavDown, NavLeft, NavRight, NavConfirm, NavCancel, NavPause}
	for i, n := range navs {
		if cur[i] && !p.prev[player][i] {
			dst = append(dst, n)
		}
	}
	p.prev[player] = cur
	return dst
}

// ButtonPresses appends to dst the names (a, b, c, x, y, z, s) of the buttons
// newly pressed on the player's pad since the previous call, read from bound
// (the player's bound buttons), for a storyboard's key.skip and key.cancel.
// The previous state is kept on every call, whatever the screen.
func (p *Pads) ButtonPresses(player int, bound PadState, dst []string) []string {
	if !p.Has(player) {
		return dst
	}
	var cur [PadButtons + 1]bool
	copy(cur[:], bound.Buttons[:])
	cur[PadButtons] = bound.Start
	for i, name := range padButtonPresses {
		if cur[i] && !p.prevButtons[player][i] {
			dst = append(dst, name)
		}
	}
	p.prevButtons[player] = cur
	return dst
}

// KeyboardPlayer is the player the keyboard plays: the first one without a
// controller, as gfx.Held assigns it. With a controller each, nobody plays
// the keyboard, and its menu inputs (Escape) count as player 1.
func (p *Pads) KeyboardPlayer() int {
	if !p.Has(0) {
		return 0
	}
	if p.Has(1) {
		return 0
	}
	return 1
}
