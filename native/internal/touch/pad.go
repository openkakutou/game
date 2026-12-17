// Package touch is the on-screen touch layout: a directional pad, six fighter
// buttons and a Start button, driven by fingers in window pixels. It knows
// nothing of SDL or of drawing: the window code feeds it fingers and draws the
// shapes it reports.
package touch

import (
	"math"

	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/game/native/internal/game"
)

// Shape is a round control to draw: its centre and radius in window pixels, its
// label (empty for the directional pad) and whether a finger holds it.
type Shape struct {
	X, Y, R float32
	Label   string
	Pressed bool
}

// The controls, in the order Shapes reports them: the directional pad, the
// buttons as game.PadActions names them (a b c x y z), then Start.
const (
	controlDpad   = 0
	controlButton = 1 // the first button; the others follow in PadActions order
	controlStart  = controlButton + game.PadButtons
	controls      = controlStart + 1
)

// maxFingers is how many fingers are tracked at once; more are ignored.
const maxFingers = 10

// deadZone is the part of the directional pad's radius where no direction is
// given.
const deadZone = 0.3

// The layout, in units of the window's shorter side.
const (
	dpadRadius    = 0.17
	dpadMargin    = 0.05 // from the left and bottom edges to the circle
	buttonRadius  = 0.075
	buttonSpacing = 0.17
	buttonMargin  = 0.045 // from the right and bottom edges to the circles
	startRadius   = 0.07
	startMargin   = 0.03 // from the top and right edges, clear of the round timer
)

type finger struct {
	id      int64
	active  bool
	control int
	x, y    float32 // the last position, used by the directional pad only
	// lifted marks a finger lifted but not yet settled: it still holds its
	// control until Settle, so a tap shorter than a frame is not lost.
	lifted bool
}

// Pad is the layout and the fingers on it.
type Pad struct {
	shapes  [controls]Shape
	fingers [maxFingers]finger
	visible bool
	width   float32 // the window size of the last Resize
	height  float32
	prev    [7]bool // the last frame's up, down, left, right, confirm, cancel, start
	downs   [7]bool // the same, pressed by a finger put down since the last Navs
	// prevButtons and downButtons are the same for the fighter buttons and
	// Start, read by ButtonPresses.
	prevButtons [game.PadButtons + 1]bool
	downButtons [game.PadButtons + 1]bool
}

// NewPad returns a hidden layout; Resize gives it a size.
func NewPad() *Pad {
	p := &Pad{}
	for i, name := range game.PadActions[:game.PadButtons] {
		p.shapes[controlButton+i].Label = name
	}
	p.shapes[controlStart].Label = "Start"
	return p
}

// Resize lays the controls out for a window of width x height pixels, sized
// from the shorter side.
func (p *Pad) Resize(width, height float32) {
	p.width, p.height = width, height
	unit := min(width, height)
	p.shapes[controlDpad].R = dpadRadius * unit
	p.shapes[controlDpad].X = (dpadMargin + dpadRadius) * unit
	p.shapes[controlDpad].Y = height - (dpadMargin+dpadRadius)*unit

	for i := 0; i < game.PadButtons; i++ {
		column := float32(i % 3)
		row := float32(i / 3) // x y z are one row above a b c
		s := &p.shapes[controlButton+i]
		s.R = buttonRadius * unit
		s.X = width - (buttonMargin+buttonRadius)*unit - (2-column)*buttonSpacing*unit
		s.Y = height - (buttonMargin+buttonRadius)*unit - row*buttonSpacing*unit
	}

	start := &p.shapes[controlStart]
	start.R = startRadius * unit
	start.X = width - (startMargin+startRadius)*unit
	start.Y = (startMargin + startRadius) * unit
}

// Size is the window size the layout was last made for: SDL gives fingers
// as fractions of it.
func (p *Pad) Size() (width, height float32) { return p.width, p.height }

// Visible reports whether the layout is shown: from the first touch until
// another input device is used.
func (p *Pad) Visible() bool { return p.visible }

// Hide hides the layout and lets go of every finger, as a key or a controller
// button takes over.
func (p *Pad) Hide() {
	p.visible = false
	p.fingers = [maxFingers]finger{}
}

// Down puts a finger on the screen: it shows the layout, and the finger holds
// the control under it, if any, until it lifts.
func (p *Pad) Down(id int64, x, y float32) {
	p.visible = true
	if p.width == 0 || p.height == 0 {
		return // no layout yet: every control would sit at (0, 0)
	}
	control, ok := p.controlAt(x, y)
	if !ok {
		return
	}
	for i := range p.fingers {
		if !p.fingers[i].active {
			p.fingers[i] = finger{id: id, active: true, control: control, x: x, y: y}
			p.noteDown(control, x, y)
			return
		}
	}
}

// Move slides a finger; one that is not down is ignored.
func (p *Pad) Move(id int64, x, y float32) {
	for i := range p.fingers {
		f := &p.fingers[i]
		if f.active && !f.lifted && f.id == id {
			f.x, f.y = x, y
		}
	}
}

// Up lifts a finger; one that is not down is ignored. Its control stays held
// until the next Settle.
func (p *Pad) Up(id int64) {
	for i := range p.fingers {
		f := &p.fingers[i]
		if f.active && !f.lifted && f.id == id {
			f.lifted = true
		}
	}
}

// Settle lets go of the lifted fingers: the main loop calls it once a
// simulation tick has read them, so a tap reaches the match even on a frame
// that runs no tick.
func (p *Pad) Settle() {
	for i := range p.fingers {
		if p.fingers[i].lifted {
			p.fingers[i] = finger{}
		}
	}
}

func (p *Pad) controlAt(x, y float32) (int, bool) {
	for i, s := range p.shapes {
		dx, dy := x-s.X, y-s.Y
		if dx*dx+dy*dy <= s.R*s.R {
			return i, true
		}
	}
	return 0, false
}

// state is what the fingers hold, as directions and per-control flags.
type state struct {
	up, down, left, right bool
	controls              [controls]bool
}

func (p *Pad) read() state {
	var h state
	if !p.visible {
		return h
	}
	for _, f := range p.fingers {
		if !f.active {
			continue
		}
		h.controls[f.control] = true
		if f.control == controlDpad {
			p.steer(&h, f.x, f.y)
		}
	}
	return h
}

// steer adds the direction a finger at (x, y) gives: one of 8 by its angle from
// the circle's centre, none in the dead zone.
func (p *Pad) steer(h *state, x, y float32) {
	d := p.shapes[controlDpad]
	dx, dy := x-d.X, y-d.Y
	if dx*dx+dy*dy < (deadZone*d.R)*(deadZone*d.R) {
		return
	}
	angle := math.Atan2(float64(-dy), float64(dx)) // counter-clockwise from the right, y up
	sector := int(math.Round(angle/(math.Pi/4))+8) % 8
	// sectors: 0 right, 1 up-right, 2 up, 3 up-left, 4 left, 5 down-left, 6 down, 7 down-right
	h.right = h.right || sector == 7 || sector == 0 || sector == 1
	h.up = h.up || sector >= 1 && sector <= 3
	h.left = h.left || sector >= 3 && sector <= 5
	h.down = h.down || sector >= 5 && sector <= 7
}

// Held writes the held directions and buttons into in, reusing in.Buttons.
func (p *Pad) Held(in *input.TickInput) {
	h := p.read()
	in.Up, in.Down, in.Left, in.Right = h.up, h.down, h.left, h.right
	if in.Buttons == nil {
		in.Buttons = make(map[string]bool, game.PadButtons)
	}
	for i, name := range game.PadActions[:game.PadButtons] {
		in.Buttons[name] = h.controls[controlButton+i]
	}
}

// Navs appends the menu inputs of the controls pressed since the previous
// call: a direction gives its nav, a confirm, b cancel and Start pause, as a
// controller's d-pad, A, B and Start do. A held control gives one nav; a
// finger put down again gives another, even when its previous tap was still
// held this frame.
func (p *Pad) Navs(dst []game.Nav) []game.Nav {
	cur := navControls(p.read())
	for i, n := range navOrder {
		if p.downs[i] || cur[i] && !p.prev[i] {
			dst = append(dst, n)
		}
	}
	p.prev, p.downs = cur, [7]bool{}
	return dst
}

// ButtonPresses appends the names (a, b, c, x, y, z, s for Start) of the
// buttons pressed since the previous call, as a storyboard's key.skip and
// key.cancel call them. Like Navs, a held button gives one name and a finger
// put down again gives another.
func (p *Pad) ButtonPresses(dst []string) []string {
	h := p.read()
	for i := range p.prevButtons {
		cur := h.controls[controlButton+i]
		if p.downButtons[i] || cur && !p.prevButtons[i] {
			dst = append(dst, game.StoryboardButtons[i])
		}
		p.prevButtons[i], p.downButtons[i] = cur, false
	}
	return dst
}

// navOrder is the nav of each entry of navControls.
var navOrder = [7]game.Nav{game.NavUp, game.NavDown, game.NavLeft, game.NavRight,
	game.NavConfirm, game.NavCancel, game.NavPause}

// navControls is which of up, down, left, right, a, b and Start h holds.
func navControls(h state) [7]bool {
	return [7]bool{h.up, h.down, h.left, h.right,
		h.controls[controlButton], h.controls[controlButton+1], h.controls[controlStart]}
}

// noteDown records the navs of a finger put down on control at (x, y).
func (p *Pad) noteDown(control int, x, y float32) {
	var h state
	h.controls[control] = true
	if control == controlDpad {
		p.steer(&h, x, y)
	}
	for i, pressed := range navControls(h) {
		p.downs[i] = p.downs[i] || pressed
	}
	for i := range p.downButtons {
		p.downButtons[i] = p.downButtons[i] || h.controls[controlButton+i]
	}
}

// Shapes appends the controls to draw to dst[:0], pressed ones flagged.
func (p *Pad) Shapes(dst []Shape) []Shape {
	h := p.read()
	dst = dst[:0]
	for i, s := range p.shapes {
		s.Pressed = h.controls[i]
		dst = append(dst, s)
	}
	return dst
}
