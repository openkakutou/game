//go:build js && wasm

// Command core-wasm is the WebAssembly build of the game core, so the web
// game plays matches with the same code as the native one. It sets
// globalThis.OpenKakutouCore with:
//
//	mount(name, bytes)    add a file (Uint8Array) under a slash name from the game root
//	startMatch(json)      {p1, p2, stage, setup:{rounds, timeLimitSeconds}, p2cpu, viewWidth}
//	tick(id, json)        {p1: input, p2: input}, one tick; replies with the state to draw
//	nextRound(id)         start the round after one that ended
//	closeMatch(id)        forget the match
//	loadCharacter(def)    {name, animations, sprites, sounds} of a mounted character .def
//	characterName(def)    {name} only, for the roster
//	loadStage(def)        {name, musicFile, bgDef, elements, animations} of a mounted stage .def
//	resolveSprites(sheet, refs)  refs is [[group, image], ...]; returns an array of
//	                      {pixels: Uint8Array|null, width, height, error: string|null}
//
// Every function returns a JSON string, {"ok":true,...} or
// {"ok":false,"error":{"reason"}}, and never throws, except resolveSprites:
// sprite pixels are bytes, not JSON, and it returns the array above (a bad
// call is one entry with an error). See package core.
package main

import (
	"syscall/js"

	"github.com/openkakutou/game/native/internal/core"
)

var c = core.New()

func mount(_ js.Value, args []js.Value) any {
	if len(args) != 2 || args[0].Type() != js.TypeString || !args[1].InstanceOf(js.Global().Get("Uint8Array")) {
		return core.Failure("mount(name, bytes) takes a string and a Uint8Array")
	}
	data := make([]byte, args[1].Get("length").Int())
	js.CopyBytesToGo(data, args[1])
	return c.Mount(args[0].String(), data)
}

func startMatch(_ js.Value, args []js.Value) any {
	if len(args) != 1 || args[0].Type() != js.TypeString {
		return core.Failure("startMatch(json) takes a string")
	}
	return c.StartMatch(args[0].String())
}

func tick(_ js.Value, args []js.Value) any {
	if len(args) != 2 || args[0].Type() != js.TypeNumber || args[1].Type() != js.TypeString {
		return core.Failure("tick(id, json) takes a number and a string")
	}
	return c.Tick(args[0].Int(), args[1].String())
}

func nextRound(_ js.Value, args []js.Value) any {
	if len(args) != 1 || args[0].Type() != js.TypeNumber {
		return core.Failure("nextRound(id) takes a number")
	}
	return c.NextRound(args[0].Int())
}

func closeMatch(_ js.Value, args []js.Value) any {
	if len(args) != 1 || args[0].Type() != js.TypeNumber {
		return core.Failure("closeMatch(id) takes a number")
	}
	return c.CloseMatch(args[0].Int())
}

func stringCall(name string, call func(string) string) func(js.Value, []js.Value) any {
	return func(_ js.Value, args []js.Value) any {
		if len(args) != 1 || args[0].Type() != js.TypeString {
			return core.Failure(name + "(def) takes a string")
		}
		return call(args[0].String())
	}
}

func spriteFailure(reason string) any {
	return []any{map[string]any{"pixels": nil, "width": 0, "height": 0, "error": reason}}
}

// refsFromJS reads a JS array of [group, image] pairs.
func refsFromJS(v js.Value) ([][2]int, bool) {
	if !v.InstanceOf(js.Global().Get("Array")) {
		return nil, false
	}
	refs := make([][2]int, v.Length())
	for i := range refs {
		pair := v.Index(i)
		if !pair.InstanceOf(js.Global().Get("Array")) || pair.Length() != 2 ||
			pair.Index(0).Type() != js.TypeNumber || pair.Index(1).Type() != js.TypeNumber {
			return nil, false
		}
		refs[i] = [2]int{pair.Index(0).Int(), pair.Index(1).Int()}
	}
	return refs, true
}

func resolveSprites(_ js.Value, args []js.Value) any {
	if len(args) != 2 || args[0].Type() != js.TypeString {
		return spriteFailure("resolveSprites(sheet, refs) takes a string and an array of [group, image] pairs")
	}
	refs, ok := refsFromJS(args[1])
	if !ok {
		return spriteFailure("resolveSprites(sheet, refs): refs must be an array of [group, image] number pairs")
	}
	sprites := c.ResolveSprites(args[0].String(), refs)
	out := make([]any, len(sprites))
	for i, sp := range sprites {
		if sp.Err != "" {
			out[i] = map[string]any{"pixels": nil, "width": 0, "height": 0, "error": sp.Err}
			continue
		}
		// One Uint8Array per sprite: the web keeps each one.
		pixels := js.Global().Get("Uint8Array").New(len(sp.Pixels))
		js.CopyBytesToJS(pixels, sp.Pixels)
		out[i] = map[string]any{"pixels": pixels, "width": sp.Width, "height": sp.Height, "error": nil}
	}
	return out
}

func main() {
	js.Global().Set("OpenKakutouCore", js.ValueOf(map[string]any{
		"mount":          js.FuncOf(mount),
		"startMatch":     js.FuncOf(startMatch),
		"tick":           js.FuncOf(tick),
		"nextRound":      js.FuncOf(nextRound),
		"closeMatch":     js.FuncOf(closeMatch),
		"loadCharacter":  js.FuncOf(stringCall("loadCharacter", c.LoadCharacter)),
		"characterName":  js.FuncOf(stringCall("characterName", c.CharacterName)),
		"loadStage":      js.FuncOf(stringCall("loadStage", c.LoadStage)),
		"resolveSprites": js.FuncOf(resolveSprites),
	}))
	select {}
}
