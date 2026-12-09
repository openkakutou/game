package gfx

import (
	"testing"

	"github.com/openkakutou/game/native/internal/game"
	"github.com/veandco/go-sdl2/sdl"
)

func TestBodyDrawn_FollowsTheFramesBody(t *testing.T) {
	for _, c := range []struct {
		name     string
		kind     game.BodyKind
		uploaded bool
		want     fighterDrawing
	}{
		{"a sprite frame draws its sprite", game.BodySprite, false, drawSprite},
		{"a 3D frame draws its uploaded model", game.BodyModel, true, drawModel},
		{"a 3D frame whose model is not on the GPU draws the placeholder", game.BodyModel, false, drawPlaceholder},
		{"a 3D frame the model cannot show draws the placeholder", game.BodyPlaceholder, false, drawPlaceholder},
	} {
		if got := bodyDrawn(c.kind, c.uploaded); got != c.want {
			t.Errorf("%s: bodyDrawn = %d, want %d", c.name, got, c.want)
		}
	}
}

func TestIsClsnHotkey_IsCtrlCPressedOnce(t *testing.T) {
	key := func(sc sdl.Scancode, mod sdl.Keymod, repeat uint8) *sdl.KeyboardEvent {
		return &sdl.KeyboardEvent{Keysym: sdl.Keysym{Scancode: sc, Mod: uint16(mod)}, Repeat: repeat}
	}
	for _, c := range []struct {
		name string
		e    *sdl.KeyboardEvent
		want bool
	}{
		{"Ctrl+C", key(sdl.SCANCODE_C, sdl.KMOD_LCTRL, 0), true},
		{"right Ctrl+C", key(sdl.SCANCODE_C, sdl.KMOD_RCTRL, 0), true},
		{"C alone", key(sdl.SCANCODE_C, 0, 0), false},
		{"Ctrl+D", key(sdl.SCANCODE_D, sdl.KMOD_LCTRL, 0), false},
		{"Ctrl+C held down", key(sdl.SCANCODE_C, sdl.KMOD_LCTRL, 1), false},
	} {
		if got := isClsnHotkey(c.e); got != c.want {
			t.Errorf("%s: isClsnHotkey = %v, want %v", c.name, got, c.want)
		}
	}
}
