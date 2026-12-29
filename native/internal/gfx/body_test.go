package gfx

import (
	"testing"

	"github.com/veandco/go-sdl2/sdl"
)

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

// The same sizes as the web's (src/rendering/model-painter.test.ts).
func TestBodyPixels(t *testing.T) {
	for _, c := range []struct {
		name          string
		slot          int
		width, height float32
		wantW, wantH  int
	}{
		{"two pixels for one of the window", 0, 80, 100, 320, 400},
		{"the last with that detail", 15, 80, 100, 320, 400},
		{"half the detail after it", 16, 80, 100, 160, 200},
		{"no longer than 2048", 0, 1000, 4000, 512, 2048},
		{"never empty", 0, 0, 0, 1, 1},
	} {
		w, h := bodyPixels(c.slot, c.width, c.height, 2)
		if w != c.wantW || h != c.wantH {
			t.Errorf("%s: %d x %d, want %d x %d", c.name, w, h, c.wantW, c.wantH)
		}
	}
}
