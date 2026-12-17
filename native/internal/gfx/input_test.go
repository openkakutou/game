package gfx

import (
	"testing"

	"github.com/openkakutou/game/native/internal/game"
	"github.com/veandco/go-sdl2/sdl"
)

var player1Attacks = []sdl.Scancode{sdl.SCANCODE_F, sdl.SCANCODE_G, sdl.SCANCODE_H, sdl.SCANCODE_R, sdl.SCANCODE_T, sdl.SCANCODE_Y}

func TestKeyNav_OnAStoryboardReturnAndKeypadEnterAreStart(t *testing.T) {
	for _, sc := range []sdl.Scancode{sdl.SCANCODE_RETURN, sdl.SCANCODE_KP_ENTER} {
		if n, ok := keyNav(sc, game.ScreenStoryboard, player1Attacks, false); !ok || n != game.NavPause {
			t.Errorf("%v = %v, %v; want NavPause", sc, n, ok)
		}
	}
}

func TestKeyNav_OnAStoryboardTheKeyboardPlayersAttackKeysConfirm(t *testing.T) {
	for _, sc := range player1Attacks {
		if n, ok := keyNav(sc, game.ScreenStoryboard, player1Attacks, false); !ok || n != game.NavConfirm {
			t.Errorf("%v = %v, %v; want NavConfirm", sc, n, ok)
		}
	}
}

func TestKeyNav_OnAStoryboardSpaceConfirmsAndEscapeAndBackspaceCancel(t *testing.T) {
	cases := map[sdl.Scancode]game.Nav{
		sdl.SCANCODE_SPACE:     game.NavConfirm,
		sdl.SCANCODE_ESCAPE:    game.NavCancel,
		sdl.SCANCODE_BACKSPACE: game.NavCancel,
	}
	for sc, want := range cases {
		if n, ok := keyNav(sc, game.ScreenStoryboard, player1Attacks, false); !ok || n != want {
			t.Errorf("%v = %v, %v; want %v", sc, n, ok, want)
		}
	}
}

func TestKeyNav_ReboundAttackKeysAreHonouredAndTheOldOnesDoNothing(t *testing.T) {
	rebound := []sdl.Scancode{sdl.SCANCODE_J, sdl.SCANCODE_K}
	if n, ok := keyNav(sdl.SCANCODE_J, game.ScreenStoryboard, rebound, false); !ok || n != game.NavConfirm {
		t.Errorf("J = %v, %v; want NavConfirm", n, ok)
	}
	if n, ok := keyNav(sdl.SCANCODE_F, game.ScreenStoryboard, rebound, false); ok {
		t.Errorf("F = %v, true; want no input", n)
	}
}

func TestKeyNav_ThePlayersWithoutKeysHaveNoAttackKey(t *testing.T) {
	if n, ok := keyNav(sdl.SCANCODE_F, game.ScreenStoryboard, nil, false); ok {
		t.Errorf("F = %v, true; want no input", n)
	}
}

func TestKeyNav_OffTheStoryboardKeysKeepTheirMeaning(t *testing.T) {
	for _, screen := range []game.Screen{game.ScreenMatch, game.ScreenMainMenu} {
		if n, ok := keyNav(sdl.SCANCODE_RETURN, screen, player1Attacks, false); !ok || n != game.NavConfirm {
			t.Errorf("screen %v: Return = %v, %v; want NavConfirm", screen, n, ok)
		}
		if _, ok := keyNav(sdl.SCANCODE_F, screen, player1Attacks, false); ok {
			t.Errorf("screen %v: F gave an input", screen)
		}
	}
}

func TestBindings_AttackKeysAreThePlayersBoundButtons(t *testing.T) {
	b := NewBindings()
	s := game.NewSettings()
	b.Update(s)
	got := b.attackKeys(0)
	if len(got) != 6 || got[0] != sdl.SCANCODE_F || got[5] != sdl.SCANCODE_Y {
		t.Errorf("attackKeys(0) = %v, want F G H R T Y", got)
	}
	if b.attackKeys(2) != nil {
		t.Errorf("player 3 has keyboard keys")
	}
}

func TestKeyNav_OnAStoryboardARepeatedStartOrAttackKeyGivesNoInput(t *testing.T) {
	keys := append([]sdl.Scancode{sdl.SCANCODE_RETURN, sdl.SCANCODE_KP_ENTER}, player1Attacks...)
	for _, sc := range keys {
		if n, ok := keyNav(sc, game.ScreenStoryboard, player1Attacks, true); ok {
			t.Errorf("%v repeated = %v, true; want no input", sc, n)
		}
	}
}

func TestKeyNav_OnAStoryboardDirectionsAndCancelStillRepeat(t *testing.T) {
	if n, ok := keyNav(sdl.SCANCODE_LEFT, game.ScreenStoryboard, player1Attacks, true); !ok || n != game.NavLeft {
		t.Errorf("Left repeated = %v, %v; want NavLeft", n, ok)
	}
}

func TestKeyNav_OffTheStoryboardAHeldReturnStillRepeats(t *testing.T) {
	if n, ok := keyNav(sdl.SCANCODE_RETURN, game.ScreenMainMenu, player1Attacks, true); !ok || n != game.NavConfirm {
		t.Errorf("Return repeated = %v, %v; want NavConfirm", n, ok)
	}
}
