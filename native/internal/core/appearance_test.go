package core

import (
	"io/fs"
	"testing"

	"github.com/openkakutou/screenpack"
)

// altPack is a minimal valid screenpack, whose files differ from the built-in one's.
const altPack = `{
  "formatVersion": 1, "name": "Test", "author": "Test", "version": "1.0.0",
  "fonts": { "body": "fonts/NotoSans-Regular.ttf" },
  "sounds": { "move": "s.ogg", "confirm": "s.ogg", "cancel": "s.ogg", "error": "s.ogg" },
  "textStyles": {
    "default": { "font": "body", "size": 5, "color": "#ffffff" },
    "left":    { "font": "body", "size": 5, "color": "#ffffff", "align": "left" },
    "center":  { "font": "body", "size": 5, "color": "#ffffff", "align": "center" },
    "right":   { "font": "body", "size": 5, "color": "#ffffff", "align": "right" },
    "upper":   { "font": "body", "size": 5, "color": "#ffffff", "uppercase": true },
    "value":   { "font": "body", "size": 5, "color": "#ffaa00", "align": "right" },
    "slot":    { "font": "body", "size": 5, "color": "#00aaff", "align": "right" },
    "hot":     { "font": "body", "size": 5, "color": "#ffff00", "align": "right" },
    "wait":    { "font": "body", "size": 5, "color": "#ff00ff", "align": "right" },
    "flag":    { "font": "body", "size": 5, "color": "#12ab34", "align": "left" },
    "fancy":   { "font": "body", "size": 5, "color": "#00ff00",
                 "outline": { "color": "#0000ff", "width": 0.5 },
                 "shadow": { "color": "#00000080", "offset": [1, 1] } }
  }
}`

// mountAltPack mounts screenpacks/alt, a second screenpack the appearance page can pick.
func mountAltPack(t *testing.T, c *Core) {
	t.Helper()
	font, err := fs.ReadFile(screenpack.DefaultFS(), "fonts/NotoSans-Regular.ttf")
	if err != nil {
		t.Fatal(err)
	}
	for name, data := range map[string][]byte{
		"screenpacks/alt/screenpack.json":            []byte(altPack),
		"screenpacks/alt/fonts/NotoSans-Regular.ttf": font,
		"screenpacks/alt/s.ogg":                      []byte("alt sound"),
	} {
		if got := decode(t, c.Mount(name, data)); got["ok"] != true {
			t.Fatalf("mount %s: %v", name, got)
		}
	}
}

func TestAppearance_ChangingTheScreenpackSwitchesThePackTheFramesAreDrawnWith(t *testing.T) {
	c := loaded(t)
	mountAltPack(t, c)
	if got := decode(t, c.StartFlow(flowReq)); got["ok"] != true {
		t.Fatalf("startFlow: %v", got)
	}
	f := press(t, c, "confirm", "down", "down", "down", "down", "down", "down", "down", "down", "confirm") // Options
	if f.Pack != "default" || f.AppearanceGen != 0 {
		t.Fatalf("pack %q, gen %d, want the built-in pack at generation 0", f.Pack, f.AppearanceGen)
	}
	press(t, c, "down", "down", "confirm") // Appearance, the third page without Controls and Video
	press(t, c, "left")                    // the screenpack row: alt sorts before default
	f = press(t, c, "back")
	if f.Pack != "alt" || f.AppearanceGen != 1 {
		t.Fatalf("pack %q, gen %d, want the alt pack at generation 1", f.Pack, f.AppearanceGen)
	}
	data, err := c.PackFile(0, "s.ogg")
	if err != nil || string(data) != "alt sound" {
		t.Errorf("PackFile(0, s.ogg) = %q, err %v; want the alt pack's own file", data, err)
	}
	// The built-in pack's files stay reachable through source 1.
	if png, err := c.PackFile(1, "images/logo.png"); err != nil || len(png) == 0 {
		t.Errorf("built-in logo: %d bytes, err %v", len(png), err)
	}
}
