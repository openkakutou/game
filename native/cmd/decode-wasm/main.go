//go:build js && wasm

// Command decode-wasm is the web's sprite decoding worker: a module with the
// sff library and nothing of the game, so decoding a stage's big sprites runs
// off the page's main thread. The worker opens the stage's sheet once and
// decodes a sprite a call.
//
//	OpenKakutouDecode.open(sheet Uint8Array)
//	OpenKakutouDecode.decode(opaque bool, group, image) {width, height, pixels: Uint8Array} | {error}
package main

import (
	"bytes"
	"syscall/js"

	"github.com/openkakutou/game/native/internal/spritepx"
)

var sheet *bytes.Reader

func open(_ js.Value, args []js.Value) any {
	data := make([]byte, args[0].Get("length").Int())
	js.CopyBytesToGo(data, args[0])
	sheet = bytes.NewReader(data)
	return nil
}

func decode(_ js.Value, args []js.Value) any {
	if sheet == nil {
		return map[string]any{"error": "no sheet opened"}
	}
	group, image := args[1].Int(), args[2].Int()
	decoder := spritepx.Plain
	if args[0].Bool() {
		decoder = spritepx.Unmasked
	}
	px, w, h, err := decoder(sheet, group, image)
	if err != nil {
		return map[string]any{"error": err.Error()}
	}
	out := js.Global().Get("Uint8Array").New(len(px) * 4)
	rgba := make([]byte, len(px)*4)
	for i, p := range px {
		at := rgba[i*4 : i*4+4 : i*4+4]
		at[0], at[1], at[2], at[3] = p.R, p.G, p.B, p.A
	}
	js.CopyBytesToJS(out, rgba)
	return map[string]any{"width": w, "height": h, "pixels": out}
}

func main() {
	js.Global().Set("OpenKakutouDecode", map[string]any{
		"open":   js.FuncOf(open),
		"decode": js.FuncOf(decode),
	})
	select {}
}
