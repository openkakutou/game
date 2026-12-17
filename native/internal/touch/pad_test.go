package touch

import (
	"testing"

	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/game/native/internal/game"
)

// A 1000x600 window: the unit is 600, the shorter side.
func newPad() *Pad {
	p := NewPad()
	p.Resize(1000, 600)
	return p
}

func held(p *Pad) input.TickInput {
	var in input.TickInput
	p.Held(&in)
	return in
}

func centre(p *Pad, label string) (float32, float32) {
	for _, s := range p.Shapes(nil) {
		if s.Label == label {
			return s.X, s.Y
		}
	}
	panic("no control " + label)
}

func dpad(p *Pad) Shape { return p.Shapes(nil)[0] }

func pressedButtons(in input.TickInput) []string {
	var names []string
	for _, n := range game.PadActions[:game.PadButtons] {
		if in.Buttons[n] {
			names = append(names, n)
		}
	}
	return names
}

func TestEveryButtonIsHitAtItsCentre(t *testing.T) {
	p := newPad()
	for i, name := range game.PadActions[:game.PadButtons] {
		x, y := centre(p, name)
		p.Down(int64(i), x, y)
		got := pressedButtons(held(p))
		if len(got) != 1 || got[0] != name {
			t.Errorf("finger on %q holds %v", name, got)
		}
		p.Up(int64(i))
		p.Settle()
	}
}

func TestButtonsAreInArcadeOrder(t *testing.T) {
	p := newPad()
	xx, xy := centre(p, "x")
	yx, yy := centre(p, "y")
	zx, zy := centre(p, "z")
	ax, ay := centre(p, "a")
	bx, _ := centre(p, "b")
	cx, _ := centre(p, "c")
	if !(xx < yx && yx < zx && xy == yy && yy == zy) {
		t.Errorf("x y z are not in one row from the left: %v,%v %v,%v %v,%v", xx, xy, yx, yy, zx, zy)
	}
	if !(ax < bx && bx < cx && ay > xy) {
		t.Errorf("a b c are not a row below x y z")
	}
	if ax != xx || cx != zx {
		t.Errorf("columns do not line up: a=%v x=%v c=%v z=%v", ax, xx, cx, zx)
	}
}

func TestStartIsTopRight(t *testing.T) {
	p := newPad()
	x, y := centre(p, "Start")
	if x < 900 || y >= 100 {
		t.Errorf("Start at %v,%v, want the top right corner, clear of the round timer", x, y)
	}
}

func TestDirectionsFromTheAngle(t *testing.T) {
	p := newPad()
	d := dpad(p)
	r := d.R * 0.8
	diag := r * 0.7
	cases := []struct {
		name         string
		dx, dy       float32
		u, dn, l, rt bool
	}{
		{"right", r, 0, false, false, false, true},
		{"up-right", diag, -diag, true, false, false, true},
		{"up", 0, -r, true, false, false, false},
		{"up-left", -diag, -diag, true, false, true, false},
		{"left", -r, 0, false, false, true, false},
		{"down-left", -diag, diag, false, true, true, false},
		{"down", 0, r, false, true, false, false},
		{"down-right", diag, diag, false, true, false, true},
	}
	for _, c := range cases {
		p.Down(1, d.X+c.dx, d.Y+c.dy)
		in := held(p)
		if in.Up != c.u || in.Down != c.dn || in.Left != c.l || in.Right != c.rt {
			t.Errorf("%s: up=%v down=%v left=%v right=%v", c.name, in.Up, in.Down, in.Left, in.Right)
		}
		p.Up(1)
		p.Settle()
	}
}

func TestDeadZoneGivesNoDirection(t *testing.T) {
	p := newPad()
	d := dpad(p)
	p.Down(1, d.X+d.R*0.1, d.Y)
	in := held(p)
	if in.Up || in.Down || in.Left || in.Right {
		t.Errorf("the middle holds a direction: %+v", in)
	}
}

func TestSlidingFingerKeepsSteeringOutsideTheCircle(t *testing.T) {
	p := newPad()
	d := dpad(p)
	p.Down(1, d.X+d.R*0.8, d.Y)
	if !held(p).Right {
		t.Fatal("right not held")
	}
	p.Move(1, d.X, d.Y-d.R*3) // far above the circle
	in := held(p)
	if !in.Up || in.Right {
		t.Errorf("after sliding up: up=%v right=%v", in.Up, in.Right)
	}
}

func TestTwoFingersHoldDirectionAndButtonThenOneLifts(t *testing.T) {
	p := newPad()
	d := dpad(p)
	bx, by := centre(p, "b")
	p.Down(1, d.X-d.R*0.8, d.Y)
	p.Down(2, bx, by)
	in := held(p)
	if !in.Left || !in.Buttons["b"] {
		t.Fatalf("left=%v b=%v", in.Left, in.Buttons["b"])
	}
	p.Up(2)
	p.Settle()
	in = held(p)
	if !in.Left || in.Buttons["b"] {
		t.Errorf("after lifting the button finger: left=%v b=%v", in.Left, in.Buttons["b"])
	}
}

func TestTwoFingersOnTheSameButtonKeepItUntilBothLift(t *testing.T) {
	p := newPad()
	x, y := centre(p, "a")
	p.Down(1, x, y)
	p.Down(2, x, y)
	p.Up(1)
	p.Settle()
	if !held(p).Buttons["a"] {
		t.Error("a released while a finger is still on it")
	}
	p.Up(2)
	p.Settle()
	if held(p).Buttons["a"] {
		t.Error("a still held with no finger")
	}
}

func TestUnknownFingerLiftedIsIgnored(t *testing.T) {
	p := newPad()
	x, y := centre(p, "a")
	p.Down(1, x, y)
	p.Up(99)
	p.Move(98, 0, 0)
	if !held(p).Buttons["a"] {
		t.Error("an unknown finger released a")
	}
}

func TestTouchOutsideEveryControlDoesNothing(t *testing.T) {
	p := newPad()
	p.Down(1, 500, 300)
	in := held(p)
	if in.Up || in.Down || in.Left || in.Right || len(pressedButtons(in)) != 0 {
		t.Errorf("held %+v", in)
	}
	if got := p.Navs(nil); len(got) != 0 {
		t.Errorf("navs %v", got)
	}
}

func TestHeldReusesTheButtonMap(t *testing.T) {
	p := newPad()
	var in input.TickInput
	p.Held(&in)
	allocs := testing.AllocsPerRun(10, func() { p.Held(&in) })
	if allocs != 0 {
		t.Errorf("Held allocates %v times", allocs)
	}
}

func TestMenuNavsComeOncePerPress(t *testing.T) {
	p := newPad()
	d := dpad(p)
	buf := make([]game.Nav, 0, 8)
	p.Down(1, d.X, d.Y-d.R*0.8)
	got := p.Navs(buf[:0])
	if len(got) != 1 || got[0] != game.NavUp {
		t.Fatalf("first frame: %v", got)
	}
	if got := p.Navs(buf[:0]); len(got) != 0 {
		t.Errorf("held finger repeats: %v", got)
	}
	p.Up(1)
	p.Navs(buf[:0])
	p.Settle() // next frame
	p.Down(1, d.X, d.Y-d.R*0.8)
	if got := p.Navs(buf[:0]); len(got) != 1 || got[0] != game.NavUp {
		t.Errorf("second press: %v", got)
	}
}

func TestMenuNavsForEachControl(t *testing.T) {
	cases := []struct {
		label string
		want  game.Nav
	}{
		{"a", game.NavConfirm},
		{"b", game.NavCancel},
		{"Start", game.NavPause},
	}
	for _, c := range cases {
		p := newPad()
		x, y := centre(p, c.label)
		p.Down(1, x, y)
		got := p.Navs(nil)
		if len(got) != 1 || got[0] != c.want {
			t.Errorf("%s: %v, want %v", c.label, got, c.want)
		}
	}
	for _, c := range []struct {
		dx, dy float32
		want   game.Nav
	}{{0, 1, game.NavDown}, {-1, 0, game.NavLeft}, {1, 0, game.NavRight}} {
		p := newPad()
		d := dpad(p)
		p.Down(1, d.X+c.dx*d.R*0.8, d.Y+c.dy*d.R*0.8)
		got := p.Navs(nil)
		if len(got) != 1 || got[0] != c.want {
			t.Errorf("direction %v,%v: %v, want %v", c.dx, c.dy, got, c.want)
		}
	}
}

func TestNonMenuButtonsGiveNoNav(t *testing.T) {
	p := newPad()
	x, y := centre(p, "x")
	p.Down(1, x, y)
	if got := p.Navs(nil); len(got) != 0 {
		t.Errorf("x gave %v", got)
	}
}

func TestLayoutScalesWithTheShorterSide(t *testing.T) {
	small, big := NewPad(), NewPad()
	small.Resize(800, 400)
	big.Resize(1600, 800)
	a, b := dpad(small), dpad(big)
	if b.R != 2*a.R {
		t.Errorf("radius %v then %v for a doubled window", a.R, b.R)
	}
	if b.X != 2*a.X || b.Y != 2*a.Y {
		t.Errorf("dpad moved from %v,%v to %v,%v", a.X, a.Y, b.X, b.Y)
	}
	// A portrait window is sized from its width.
	tall := NewPad()
	tall.Resize(400, 800)
	if got := dpad(tall).R; got != a.R {
		t.Errorf("portrait radius %v, want %v", got, a.R)
	}
}

func TestLayoutIsInsideTheWindow(t *testing.T) {
	for _, size := range [][2]float32{{1000, 600}, {400, 800}, {1920, 1080}} {
		p := NewPad()
		p.Resize(size[0], size[1])
		for _, s := range p.Shapes(nil) {
			if s.X-s.R < 0 || s.Y-s.R < 0 || s.X+s.R > size[0] || s.Y+s.R > size[1] {
				t.Errorf("%v: %q out of the window", size, s.Label)
			}
		}
	}
}

func TestPressedControlsAreFlagged(t *testing.T) {
	p := newPad()
	x, y := centre(p, "c")
	p.Down(1, x, y)
	for _, s := range p.Shapes(nil) {
		if s.Pressed != (s.Label == "c") {
			t.Errorf("%q pressed=%v", s.Label, s.Pressed)
		}
	}
	p.Up(1)
	d := dpad(p)
	p.Down(2, d.X+d.R*0.8, d.Y)
	if !dpad(p).Pressed {
		t.Error("the directional pad is not flagged while steered")
	}
}

func TestShowsOnTouchAndHidesOnAnotherInput(t *testing.T) {
	p := newPad()
	if p.Visible() {
		t.Fatal("visible before any touch")
	}
	p.Down(1, 500, 300) // outside every control still shows it
	if !p.Visible() {
		t.Fatal("hidden after a touch")
	}
	x, y := centre(p, "a")
	p.Down(2, x, y)
	p.Hide()
	if p.Visible() {
		t.Error("visible after Hide")
	}
	if got := pressedButtons(held(p)); len(got) != 0 {
		t.Errorf("hidden layout still holds %v", got)
	}
	p.Up(2) // a finger lifted after the hide is ignored
	p.Down(3, 500, 300)
	if !p.Visible() {
		t.Error("a new touch does not show it again")
	}
}

func TestMoveAndUpDoNotShow(t *testing.T) {
	p := newPad()
	p.Move(1, 10, 10)
	p.Up(1)
	if p.Visible() {
		t.Error("a move or lift of an unknown finger showed the layout")
	}
}

func TestATapWithinOneFrameIsStillPressedThatFrame(t *testing.T) {
	p := newPad()
	sx, sy := centre(p, "Start")
	ax, ay := centre(p, "a")
	p.Down(1, sx, sy)
	p.Up(1)
	p.Down(2, ax, ay)
	p.Up(2)
	navs := p.Navs(nil)
	if len(navs) != 2 || navs[0] != game.NavConfirm || navs[1] != game.NavPause {
		t.Errorf("navs = %v, want the a and Start taps (confirm, pause)", navs)
	}
	if h := held(p); !h.Buttons["a"] {
		t.Errorf("a tapped this frame is held this frame: %+v", h)
	}
	p.Settle()
	if h := held(p); h.Buttons["a"] {
		t.Errorf("a tapped the previous frame is released: %+v", h)
	}
	if navs := p.Navs(nil); len(navs) != 0 {
		t.Errorf("navs = %v after the taps were settled, want none", navs)
	}
}

func TestSettleKeepsTheFingersStillDown(t *testing.T) {
	p := newPad()
	ax, ay := centre(p, "a")
	p.Down(1, ax, ay)
	p.Settle()
	if h := held(p); !h.Buttons["a"] {
		t.Errorf("a finger still down stays held: %+v", h)
	}
}

func TestAFingerBeforeTheFirstResizeIsIgnored(t *testing.T) {
	p := NewPad()
	p.Down(1, 0, 0)
	if navs := p.Navs(nil); len(navs) != 0 {
		t.Errorf("navs = %v from a touch before the layout has a size, want none", navs)
	}
	p.Resize(1000, 600)
	if h := held(p); h.Right || h.Left || h.Up || h.Down {
		t.Errorf("a touch before the layout has a size holds a direction: %+v", h)
	}
}

func TestButtonPressesNameEachNewlyPressedButtonOnce(t *testing.T) {
	cases := []struct{ label, want string }{
		{"a", "a"}, {"b", "b"}, {"c", "c"}, {"x", "x"}, {"y", "y"}, {"z", "z"}, {"Start", "s"},
	}
	for _, c := range cases {
		p := newPad()
		x, y := centre(p, c.label)
		p.Down(1, x, y)
		if got := p.ButtonPresses(nil); len(got) != 1 || got[0] != c.want {
			t.Errorf("%s: %v, want [%s]", c.label, got, c.want)
		}
		if got := p.ButtonPresses(nil); len(got) != 0 {
			t.Errorf("%s: a held finger repeats: %v", c.label, got)
		}
	}
}

func TestButtonPressesIgnoreTheDirectionalPadAndCatchAShortTap(t *testing.T) {
	p := newPad()
	d := dpad(p)
	p.Down(1, d.X, d.Y-d.R*0.8)
	if got := p.ButtonPresses(nil); len(got) != 0 {
		t.Errorf("the directional pad gave %v", got)
	}
	x, y := centre(p, "c")
	p.Down(2, x, y)
	p.Up(2) // lifted before the frame reads it
	if got := p.ButtonPresses(nil); len(got) != 1 || got[0] != "c" {
		t.Errorf("a tap shorter than a frame gave %v, want [c]", got)
	}
}
