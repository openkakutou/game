package core

import (
	"fmt"
	"slices"
	"strconv"

	"github.com/openkakutou/engine/v2/input"
	"github.com/openkakutou/game/native/internal/game"
)

// menuInputs are the abstract menu inputs of a frame, in the order they are
// applied: the names a frame request gives them, and the navigation each is.
var menuInputs = [...]struct {
	name string
	nav  game.Nav
}{
	{"up", game.NavUp}, {"down", game.NavDown}, {"left", game.NavLeft}, {"right", game.NavRight},
	{"confirm", game.NavConfirm}, {"back", game.NavCancel}, {"pause", game.NavPause},
}

// frameInput is what one Frame call reads from its request.
type frameInput struct {
	// pressed says which menuInputs each player pressed since the last frame.
	pressed [game.Players][len(menuInputs)]bool
	// held are the players' held match inputs; the button maps are reused.
	held [game.Players]input.TickInput
	// present says which players' inputs the request carried: players 3 and 4
	// have a device only then (players 1 and 2 always do).
	present [game.Players]bool
	// buttons are the storyboard buttons pressed since the last frame, in
	// order, each one of game.StoryboardButtons; the slice is reused.
	buttons   []string
	elapsedMs float64
}

// parseFrame reads {"menu":{"up":true,...},"p1":<input>,"p2":<input>,
// "menu3":{...},"menu4":{...},"p3":<input>,"p4":<input>,
// "storyboardButtons":["a","s"],"elapsedMs":16.6}
// into dst, every key optional, without allocating. The players' inputs have
// the shape of Tick's; menu3, menu4, p3 and p4 are players 3 and 4's;
// storyboardButtons names the buttons (game.StoryboardButtons) pressed on any
// player's device, for a storyboard.
func parseFrame(s string, dst *frameInput) error {
	dst.pressed = [game.Players][len(menuInputs)]bool{}
	dst.present = [game.Players]bool{}
	dst.elapsedMs = 0
	dst.buttons = dst.buttons[:0]
	for i := range dst.held {
		dst.held[i].Up, dst.held[i].Down, dst.held[i].Left, dst.held[i].Right = false, false, false, false
		clear(dst.held[i].Buttons)
	}
	sc := scanner{s: s}
	if err := sc.expect('{'); err != nil {
		return err
	}
	first := true
	for {
		key, more, err := sc.nextKey(&first)
		if err != nil {
			return err
		}
		if !more {
			break
		}
		if err := sc.frameMember(key, dst); err != nil {
			return err
		}
	}
	sc.skip()
	if sc.i != len(sc.s) {
		return fmt.Errorf("unexpected data at offset %d", sc.i)
	}
	return nil
}

func (sc *scanner) frameMember(key string, dst *frameInput) error {
	switch key {
	case "menu":
		return sc.menu(&dst.pressed[0])
	case "menu3":
		return sc.menu(&dst.pressed[2])
	case "menu4":
		return sc.menu(&dst.pressed[3])
	case "p1":
		return sc.player(&dst.held[0])
	case "p2":
		return sc.player(&dst.held[1])
	case "p3":
		dst.present[2] = true
		return sc.player(&dst.held[2])
	case "p4":
		dst.present[3] = true
		return sc.player(&dst.held[3])
	case "storyboardButtons":
		return sc.storyboardButtons(dst)
	case "elapsedMs":
		v, err := sc.number()
		dst.elapsedMs = v
		return err
	}
	return fmt.Errorf("unknown member %q", key)
}

func (sc *scanner) menu(pressed *[len(menuInputs)]bool) error {
	if err := sc.expect('{'); err != nil {
		return err
	}
	first := true
	for {
		key, more, err := sc.nextKey(&first)
		if err != nil {
			return err
		}
		if !more {
			return nil
		}
		i := menuInputIndex(key)
		if i < 0 {
			return fmt.Errorf("unknown menu input %q", key)
		}
		v, err := sc.boolean()
		if err != nil {
			return err
		}
		pressed[i] = v
	}
}

// storyboardButtons reads a JSON array of button names into dst.buttons, each
// stored as the constant of game.StoryboardButtons so no name keeps the
// request string.
func (sc *scanner) storyboardButtons(dst *frameInput) error {
	if err := sc.expect('['); err != nil {
		return err
	}
	sc.skip()
	if sc.i < len(sc.s) && sc.s[sc.i] == ']' {
		sc.i++
		return nil
	}
	for {
		if err := sc.expect('"'); err != nil {
			return err
		}
		start := sc.i
		for sc.i < len(sc.s) && sc.s[sc.i] != '"' {
			sc.i++
		}
		name := sc.s[start:min(sc.i, len(sc.s))]
		if err := sc.expect('"'); err != nil {
			return err
		}
		i := slices.Index(game.StoryboardButtons, name)
		if i < 0 {
			return fmt.Errorf("unknown storyboard button %q", name)
		}
		dst.buttons = append(dst.buttons, game.StoryboardButtons[i])
		sc.skip()
		if sc.i < len(sc.s) && sc.s[sc.i] == ']' {
			sc.i++
			return nil
		}
		if err := sc.expect(','); err != nil {
			return err
		}
	}
}

func menuInputIndex(name string) int {
	for i, m := range menuInputs {
		if m.name == name {
			return i
		}
	}
	return -1
}

// number reads a finite, non-negative JSON number.
func (sc *scanner) number() (float64, error) {
	sc.skip()
	start := sc.i
	for sc.i < len(sc.s) && (sc.s[sc.i] >= '0' && sc.s[sc.i] <= '9' || sc.s[sc.i] == '.' || sc.s[sc.i] == '-' || sc.s[sc.i] == '+' || sc.s[sc.i] == 'e' || sc.s[sc.i] == 'E') {
		sc.i++
	}
	v, err := strconv.ParseFloat(sc.s[start:sc.i], 64)
	if err != nil || v < 0 {
		return 0, fmt.Errorf("expected a non-negative number at offset %d", start)
	}
	return v, nil
}
