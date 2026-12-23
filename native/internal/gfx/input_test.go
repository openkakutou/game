package gfx

import (
	"slices"
	"testing"

	"github.com/openkakutou/game/native/internal/game"
	"github.com/veandco/go-sdl2/sdl"
)

func defaultBindings() *Bindings {
	b := NewBindings()
	b.Update(game.NewSettings())
	return b
}

// Ikemen GO checks the button pressed by its name, whoever's device it is
// (storyboard.go:857-865, system.go:1404-1515 @ 54d4148a).
func TestKeyButton_TheBoundKeysOfBothKeyboardPlayersAreTheirButtonNames(t *testing.T) {
	cases := map[sdl.Scancode]string{
		sdl.SCANCODE_F: "a", sdl.SCANCODE_G: "b", sdl.SCANCODE_H: "c",
		sdl.SCANCODE_R: "x", sdl.SCANCODE_T: "y", sdl.SCANCODE_Y: "z",
		sdl.SCANCODE_J: "a", sdl.SCANCODE_K: "b", sdl.SCANCODE_L: "c",
		sdl.SCANCODE_I: "x", sdl.SCANCODE_O: "y", sdl.SCANCODE_P: "z",
	}
	b := defaultBindings()
	for sc, want := range cases {
		if got, ok := keyButton(sc, b); !ok || got != want {
			t.Errorf("%v = %q, %v; want %q", sc, got, ok, want)
		}
	}
}

func TestKeyButton_ReturnAndKeypadEnterAreStartAndSpaceIsA(t *testing.T) {
	cases := map[sdl.Scancode]string{
		sdl.SCANCODE_RETURN: "s", sdl.SCANCODE_KP_ENTER: "s", sdl.SCANCODE_SPACE: "a",
	}
	b := defaultBindings()
	for sc, want := range cases {
		if got, ok := keyButton(sc, b); !ok || got != want {
			t.Errorf("%v = %q, %v; want %q", sc, got, ok, want)
		}
	}
}

func TestKeyButton_DirectionsEscapeBackspaceAndUnboundKeysAreNoButton(t *testing.T) {
	b := defaultBindings()
	for _, sc := range []sdl.Scancode{
		sdl.SCANCODE_W, sdl.SCANCODE_UP, sdl.SCANCODE_ESCAPE, sdl.SCANCODE_BACKSPACE, sdl.SCANCODE_AC_BACK, sdl.SCANCODE_Q,
	} {
		if got, ok := keyButton(sc, b); ok {
			t.Errorf("%v = %q, want no button", sc, got)
		}
	}
}

func TestKeyButton_ReboundKeysAreHonouredAndTheOldOnesDoNothing(t *testing.T) {
	s := game.NewSettings()
	s.Controls[0].Keyboard[game.KeyDirections+2] = "Q" // player 1's c
	b := NewBindings()
	b.Update(s)
	if got, ok := keyButton(sdl.SCANCODE_Q, b); !ok || got != "c" {
		t.Errorf("Q = %q, %v; want c", got, ok)
	}
	if got, ok := keyButton(sdl.SCANCODE_H, b); ok {
		t.Errorf("H = %q, want no button once rebound", got)
	}
}

func TestStoryboardKey_APressIsDeliveredAndARepeatIsSwallowed(t *testing.T) {
	b := defaultBindings()
	var pressed []string
	press := func(name string) { pressed = append(pressed, name) }
	if !storyboardKey(press, sdl.SCANCODE_J, b, false) {
		t.Error("J press not handled")
	}
	if !storyboardKey(press, sdl.SCANCODE_J, b, true) {
		t.Error("J repeat not handled: it would fall through to a menu input")
	}
	if !slices.Equal(pressed, []string{"a"}) {
		t.Errorf("pressed %v, want [a]: the held key counts once", pressed)
	}
	if storyboardKey(press, sdl.SCANCODE_ESCAPE, b, false) || len(pressed) != 1 {
		t.Error("Escape was taken as a button")
	}
}

// On the character select the key a player confirms with is its attack button
// and chooses the palette (start.lua:3985); Return and Space stay a plain
// confirm, so they are no attack key here.
func TestAttackKey_TheBoundAttackKeysGiveTheirButtonAndTheirPlayer(t *testing.T) {
	b := defaultBindings()
	cases := []struct {
		sc     sdl.Scancode
		name   string
		player int
	}{
		{sdl.SCANCODE_F, "a", 0}, {sdl.SCANCODE_Y, "z", 0}, {sdl.SCANCODE_J, "a", 1}, {sdl.SCANCODE_P, "z", 1},
	}
	for _, c := range cases {
		if name, player, ok := attackKey(c.sc, b); !ok || name != c.name || player != c.player {
			t.Errorf("%v = %q player %d, %v; want %q player %d", c.sc, name, player, ok, c.name, c.player)
		}
	}
	for _, sc := range []sdl.Scancode{sdl.SCANCODE_RETURN, sdl.SCANCODE_KP_ENTER, sdl.SCANCODE_SPACE, sdl.SCANCODE_W, sdl.SCANCODE_ESCAPE, sdl.SCANCODE_Q} {
		if name, _, ok := attackKey(sc, b); ok {
			t.Errorf("%v = %q, want no attack key", sc, name)
		}
	}
}

func TestNavFor_KeepsTheMenuKeys(t *testing.T) {
	cases := map[sdl.Scancode]game.Nav{
		sdl.SCANCODE_RETURN: game.NavConfirm, sdl.SCANCODE_SPACE: game.NavConfirm,
		sdl.SCANCODE_ESCAPE: game.NavCancel, sdl.SCANCODE_BACKSPACE: game.NavCancel,
		sdl.SCANCODE_LEFT: game.NavLeft,
	}
	for sc, want := range cases {
		if n, ok := navFor(sc); !ok || n != want {
			t.Errorf("%v = %v, %v; want %v", sc, n, ok, want)
		}
	}
	if n, ok := navFor(sdl.SCANCODE_F); ok {
		t.Errorf("F = %v, want no input", n)
	}
}

func TestRoutePresses_OnAStoryboardOnlyTheButtonNamesGoThroughAndNoNav(t *testing.T) {
	navs := []game.Nav{game.NavConfirm, game.NavCancel}
	names := []string{"b"}
	gotNavs, gotNames := routePresses(game.ScreenStoryboard, navs, names)
	if len(gotNavs) != 0 || !slices.Equal(gotNames, names) {
		t.Errorf("navs %v names %v, want no nav and %v", gotNavs, gotNames, names)
	}
}

func TestRoutePresses_OffAStoryboardOnlyTheNavsGoThrough(t *testing.T) {
	navs := []game.Nav{game.NavConfirm, game.NavCancel}
	for _, screen := range []game.Screen{game.ScreenMainMenu, game.ScreenMatch} {
		gotNavs, gotNames := routePresses(screen, navs, []string{"b"})
		if !slices.Equal(gotNavs, navs) || len(gotNames) != 0 {
			t.Errorf("screen %v: navs %v names %v, want %v and no name", screen, gotNavs, gotNames, navs)
		}
	}
}
