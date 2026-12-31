//go:build js && wasm

// Command core-wasm is the WebAssembly build of the game core, so the web
// game plays matches with the same code as the native one. It sets
// globalThis.OpenKakutouCore with:
//
//	mount(name, bytes)    add a file (Uint8Array) under a slash name from the game root
//	loadCharacter(def)    {name, sounds} of a mounted character .def, the samples of its sounds not in it
//	loadStageModel(name)  {error} or {}: reads the stage's 3D model from the mounted file, then forgets the file
//	beginStageModel(name) {error} or {}: readies the reading of the 3D model in steps, forgets the mounted file
//	stepStageModel(ms)    {error} or {done, progress}: runs the reading for about ms milliseconds
//	stageModel()          the loaded model's geometry once, or null
//	stageFrame()          what the model's frame changes, or null
//	pixelFont()           {font: {width, height, glyphs: {char: 7 row bitmasks}}}: the built-in bitmap font of the game's own texts
//	takeStageJobs()       {jobs: Int32Array of (sheet, group, image), sheet: Uint8Array} or null: the queued stage sprites, to decode elsewhere
//	requeueStageJobs(a)   takes back jobs (a plain array, three numbers each) that were not decoded
//	takeSoundBytes()      Uint8Array: the samples of the last loadCharacter, once (little-endian 16 bit, at the places the sounds give)
//	characterName(def)    {name} only, for the roster
//	missingFiles(def)     {files} the character loader looked for under their exact path and did not find
//	loadStage(def)        {name, musicFile, bgDef} of a mounted stage .def
//	readStageFile(name, bytes)  {file: {isStage, spriteFile, spriteFiles}} of a stage .def (Uint8Array) that is not mounted
//	startFlow(json)       {characters:[{id,files:{def}}], stages:[...], viewWidth, viewHeight}: the game's screen flow
//	frame(json)           {menu:{up,down,left,right,confirm,back,pause}, p1, p2, elapsedMs}: the held
//	                      match inputs are {up,down,left,right,buttons:{a:true,...}}; replies with
//	                      the screen's draw list and the match's state (see core.Frame)
//	liveHeap()            the bytes of the Go heap still in use once the garbage is gone, for the checks of the browser (docs/testing.md)
//	packFile(source, path)  {data: Uint8Array|null, error}: a file of the screenpack drawn
//	packSound(screen, sound)  {data: Uint8Array|null, error}: the file of a menu sound (a frame's cue) on a
//	                      screen; null data and error when no file names it
//	portrait(character, large)  {pixels: Uint8Array|null, width, height, error}: a portrait's RGBA
//	dialoguePicture(number)  {pixels: Uint8Array|null, width, height, error}: the RGBA of a portrait of a
//	                      character dialogue, by the number a frame's op gives it
//	lifebarFace(portrait)  {pixels: Uint8Array|null, width, height, error}: the RGBA of lifebar portrait
//	                      number portrait (the face op's), in the fighter's palette
//	lifebarGlyph(font, bank, codepoint)  {pixels: Uint8Array|null, width, height, error}: the RGBA of a
//	                      glyph of the lifebar font shown in the last frame
//	storyboardSprite(group, image)  {pixels: Uint8Array|null, width, height, error}: the RGBA of a sprite of the
//	                      sprite file of the storyboard the last frame showed
//	storyboardGlyph(font, variant, codepoint)  {pixels: Uint8Array|null, width, height, error}: the RGBA of a
//	                      glyph of a font of the storyboard the last frame showed (a glyph op's)
//	storyboardSound(group, sample)  {sound} of the sound file of that storyboard (a character's sound shape)
//	storyboardMusic(path)  {data: Uint8Array|null, error}: a music file a frame's storyboard music command names
//	modelMesh(sheet)      {jointCount, cartoon, outline, vertexShader, fragmentShader, primitives:[{vertices: Float32Array, indices: Uint32Array,
//	                      baseColor: Float32Array, texture: Uint8Array|null (RGBA), texWidth, texHeight}], error}:
//	                      the 3D model of a sheet of the match shown, once
//	matchLoad(budgetMs)   the number of the stage's sprites still to decode, after decoding some for budgetMs (80 when none given), at least one: the page calls it, and no frame, while the last frame said match.loading > 0
//	matchSprites()        [{sheet, group, image, remapGroup, remapItem, pixels: Uint8Array, width, height}]: the
//	                      sprites of the match the frames drew since the last call, each once, decoded in the
//	                      palette of its fighter (remapGroup is -1 for a sprite that is not remapped); the
//	                      frame's scene names them
//	sceneSkin()           Float32Array: the joint matrices of the 3D bodies of the last frame's scene
//	resolveSprites(sheet, refs)  refs is [[group, image], ...]; returns an array of
//	                      {pixels: Uint8Array|null, width, height, error: string|null}
//
// Every function returns a JSON string, {"ok":true,...} or
// {"ok":false,"error":{"reason"}}, and never throws, except resolveSprites, matchSprites, sceneSkin,
// packFile, packSound, portrait, dialoguePicture, lifebarFace, lifebarGlyph, storyboardSprite, storyboardGlyph, storyboardMusic and modelMesh: their bytes are not JSON, so they return the objects
// above (a bad call is an error string, or one entry with an error). See package core.
package main

import (
	"runtime"
	"syscall/js"
	"time"
	"unsafe"

	"github.com/openkakutou/game/native/internal/core"
	"github.com/openkakutou/game/native/internal/matchview"
	"github.com/openkakutou/game/native/internal/model3d"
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

func readStageFile(_ js.Value, args []js.Value) any {
	if len(args) != 2 || args[0].Type() != js.TypeString || !args[1].InstanceOf(js.Global().Get("Uint8Array")) {
		return core.Failure("readStageFile(name, bytes) takes a string and a Uint8Array")
	}
	def := make([]byte, args[1].Get("length").Int())
	js.CopyBytesToGo(def, args[1])
	return c.ReadStageFile(args[0].String(), def)
}

func startFlow(_ js.Value, args []js.Value) any {
	if len(args) != 1 || args[0].Type() != js.TypeString {
		return core.Failure("startFlow(json) takes a string")
	}
	return c.StartFlow(args[0].String())
}

func frame(_ js.Value, args []js.Value) any {
	if len(args) != 1 || args[0].Type() != js.TypeString {
		return core.Failure("frame(json) takes a string")
	}
	return c.Frame(args[0].String())
}

// bytesToJS copies data into a new Uint8Array.
func bytesToJS(data []byte) js.Value {
	out := js.Global().Get("Uint8Array").New(len(data))
	js.CopyBytesToJS(out, data)
	return out
}

// int32sToJS copies data into a new Int32Array: a stage sprite's sheet is
// negative (-1 the stage's, -4 its opaque copy), which a Uint32Array reads as
// 4294967295 and 4294967292.
func int32sToJS(data []int32) js.Value {
	out := js.Global().Get("Int32Array").New(len(data))
	if len(data) == 0 {
		return out
	}
	view := js.Global().Get("Uint8Array").New(out.Get("buffer"))
	js.CopyBytesToJS(view, unsafe.Slice((*byte)(unsafe.Pointer(&data[0])), len(data)*4))
	return out
}

// floatsToJS copies data into a new Float32Array.
func floatsToJS(data []float32) js.Value {
	out := js.Global().Get("Float32Array").New(len(data))
	if len(data) == 0 {
		return out
	}
	view := js.Global().Get("Uint8Array").New(out.Get("buffer"))
	js.CopyBytesToJS(view, unsafe.Slice((*byte)(unsafe.Pointer(&data[0])), len(data)*4))
	return out
}

// indicesToJS copies data into a new Uint32Array.
func indicesToJS(data []uint32) js.Value {
	out := js.Global().Get("Uint32Array").New(len(data))
	if len(data) == 0 {
		return out
	}
	view := js.Global().Get("Uint8Array").New(out.Get("buffer"))
	js.CopyBytesToJS(view, unsafe.Slice((*byte)(unsafe.Pointer(&data[0])), len(data)*4))
	return out
}

func modelMesh(_ js.Value, args []js.Value) any {
	if len(args) != 1 || args[0].Type() != js.TypeNumber {
		return map[string]any{"jointCount": 0, "primitives": nil, "error": "modelMesh(sheet) takes a number"}
	}
	mesh := c.ModelMesh(args[0].Int())
	if mesh.Err != "" {
		return map[string]any{"jointCount": 0, "primitives": nil, "error": mesh.Err}
	}
	primitives := make([]any, len(mesh.Primitives))
	for i, p := range mesh.Primitives {
		primitive := map[string]any{
			"vertices":  floatsToJS(p.Vertices),
			"indices":   indicesToJS(p.Indices),
			"baseColor": floatsToJS(p.BaseColor[:]),
			"texture":   nil,
		}
		if p.Texture != nil {
			primitive["texture"] = bytesToJS(p.Texture)
			primitive["texWidth"] = p.TexWidth
			primitive["texHeight"] = p.TexHeight
		}
		primitives[i] = primitive
	}
	return map[string]any{
		"jointCount": mesh.JointCount, "primitives": primitives, "cartoon": mesh.Cartoon, "outline": mesh.Outline,
		"vertexShader": model3d.BodyVertexShader, "fragmentShader": model3d.BodyFragmentShader, "error": nil,
	}
}

func matchSprites(_ js.Value, _ []js.Value) any {
	taken := c.TakeMatchSprites()
	out := make([]any, len(taken))
	for i, sp := range taken {
		remapGroup, remapItem := -1, -1
		if sp.Remap.On {
			remapGroup, remapItem = sp.Remap.Group, sp.Remap.Item
		}
		out[i] = map[string]any{
			"sheet": sp.Key.Sheet, "group": sp.Key.Group, "image": sp.Key.Image,
			"remapGroup": remapGroup, "remapItem": remapItem,
			"pixels": bytesToJS(sp.Pixels), "width": sp.Width, "height": sp.Height,
		}
	}
	return out
}

// soundData(def, group, sample) is {sampleRate, channels, bitsPerSample, pcm:
// Uint8Array of little-endian 16 bit numbers} or {error}: one sound of a
// character loaded by loadCharacter, decoded now.
func soundData(_ js.Value, args []js.Value) any {
	if len(args) != 3 || args[0].Type() != js.TypeString {
		return map[string]any{"error": "soundData(def, group, sample) takes a string and two numbers"}
	}
	return soundReply(c.SoundData(args[0].String(), args[1].Int(), args[2].Int()))
}

// sharedSound(file, group, sample) is what soundData is, for a sound of the file
// "lifebar", "common" or "goFx" (core.SharedSound).
func sharedSound(_ js.Value, args []js.Value) any {
	if len(args) != 3 || args[0].Type() != js.TypeString {
		return map[string]any{"error": "sharedSound(file, group, sample) takes a string and two numbers"}
	}
	return soundReply(c.SharedSound(args[0].String(), args[1].Int(), args[2].Int()))
}

// soundReply is a decoded sound, or {error}, as the page reads it.
func soundReply(d core.SoundData) any {
	if d.Err != "" {
		return map[string]any{"error": d.Err}
	}
	return map[string]any{"sampleRate": d.SampleRate, "channels": d.Channels, "bitsPerSample": d.BitsPerSample, "pcm": bytesToJS(d.PCM)}
}

// takeStageJobs is {jobs: Int32Array (sheet, group, image of each), sheet:
// Uint8Array}, or null when no stage sprite waits.
// loadStageModel(name) reads the stage's model from the mounted file: {error}
// or {}.
func loadStageModel(_ js.Value, args []js.Value) any {
	if len(args) != 1 || args[0].Type() != js.TypeString {
		return map[string]any{"error": "loadStageModel(name) takes a string"}
	}
	if err := c.LoadStageModel(args[0].String()); err != nil {
		return map[string]any{"error": err.Error()}
	}
	return map[string]any{}
}

// beginStageModel(name) readies the reading of the stage's model from the
// mounted file in steps: {error} or {}.
func beginStageModel(_ js.Value, args []js.Value) any {
	if len(args) != 1 || args[0].Type() != js.TypeString {
		return map[string]any{"error": "beginStageModel(name) takes a string"}
	}
	if err := c.BeginStageModel(args[0].String()); err != nil {
		return map[string]any{"error": err.Error()}
	}
	return map[string]any{}
}

// stepStageModel(ms) runs the reading for about ms milliseconds: {error} or
// {done, progress} (0 to 1).
func stepStageModel(_ js.Value, args []js.Value) any {
	if len(args) != 1 || args[0].Type() != js.TypeNumber {
		return map[string]any{"error": "stepStageModel(ms) takes a number"}
	}
	budget := time.Duration(args[0].Float() * float64(time.Millisecond))
	done, progress, err := c.StepStageModel(budget)
	if err != nil {
		return map[string]any{"error": err.Error()}
	}
	return map[string]any{"done": done, "progress": progress}
}

// stageModel() is the loaded model's geometry once: {vertices Float32Array,
// indices Uint32Array, groups Float32Array of 11 numbers a group (first,
// count, texture, factor x4, mode, cutoff, doubleSided, add), backCount,
// textures [{offset, length, mag, min, wrapS, wrapT}], matrixRows,
// vertexShader, fragmentShader}, or null without a model.
func stageModel(_ js.Value, _ []js.Value) any {
	d := c.StageModelData()
	if d == nil {
		return nil
	}
	groups := make([]float32, 0, 11*len(d.Groups))
	for _, g := range d.Groups {
		groups = append(groups, float32(g.First), float32(g.Count), float32(g.Texture),
			g.Factor[0], g.Factor[1], g.Factor[2], g.Factor[3],
			float32(g.Mode), g.Cutoff, float32(boolNumber(g.DoubleSided)), float32(boolNumber(g.Add)))
	}
	textures := make([]any, len(d.Textures))
	for i, t := range d.Textures {
		textures[i] = map[string]any{
			"offset": t.Source.Offset, "length": t.Source.Length,
			"mag": t.MagFilter, "min": t.MinFilter, "wrapS": t.WrapS, "wrapT": t.WrapT,
		}
	}
	return map[string]any{
		"vertices": floatsToJS(d.Vertices), "indices": indicesToJS(d.Indices),
		"groups": floatsToJS(groups), "backCount": d.BackCount, "textures": textures,
		"matrixRows":     d.MatrixRows,
		"vertexShader":   model3d.StageVertexShader,
		"fragmentShader": model3d.StageFragmentShader,
	}
}

func boolNumber(b bool) int {
	if b {
		return 1
	}
	return 0
}

// stageFrameReply is what stageFrame gives the page, the same object and the
// same arrays from frame to frame: a frame only copies numbers into them.
type stageFrameReply struct {
	object                     js.Value
	viewProj, worlds, mul, add floatArray
	noMorphs                   js.Value
	morphed                    bool // the object's morphs are not noMorphs
	rows                       js.Value
	rowCount                   int
}

// floatArray is a Float32Array kept by the page and the bytes under it.
type floatArray struct{ array, bytes js.Value }

func newFloatArray(count int) floatArray {
	array := js.Global().Get("Float32Array").New(count)
	return floatArray{array: array, bytes: js.Global().Get("Uint8Array").New(array.Get("buffer"))}
}

// set copies data over the start of the array.
func (a floatArray) set(data []float32) {
	js.CopyBytesToJS(a.bytes, unsafe.Slice((*byte)(unsafe.Pointer(&data[0])), len(data)*4))
}

var stageReply stageFrameReply

func newStageFrameReply() stageFrameReply {
	r := stageFrameReply{
		object: js.Global().Get("Object").New(), viewProj: newFloatArray(16), mul: newFloatArray(3), add: newFloatArray(3),
		noMorphs: js.Global().Get("Array").New(), rows: js.Global().Get("Array").New(),
	}
	r.object.Set("viewProj", r.viewProj.array)
	r.object.Set("mul", r.mul.array)
	r.object.Set("add", r.add.array)
	r.object.Set("rows", r.rows)
	r.object.Set("morphs", r.noMorphs)
	r.object.Set("worlds", js.Null())
	return r
}

// stageFrame() is what the model's frame changes: {viewProj Float32Array(16),
// worlds Float32Array or null (all the matrices, when some moved), rows (the
// first row and the number of rows of each run of the matrix texture that
// changed, in one array), morphs [{first, count, data Float32Array}], mul [3],
// add [3]}, or null without a model. Once a frame. The next call writes over it.
func stageFrame(_ js.Value, _ []js.Value) any {
	d := c.StageFrame()
	if d == nil {
		stageReply = stageFrameReply{}
		return nil
	}
	r := &stageReply
	if r.object.IsUndefined() {
		*r = newStageFrameReply()
	}
	r.viewProj.set(d.ViewProj[:])
	r.mul.set(d.Mul[:])
	r.add.set(d.Add[:])
	r.setRows(d.Rows)
	if d.Worlds == nil {
		r.object.Set("worlds", js.Null())
	} else {
		if r.worlds.array.IsUndefined() || r.worlds.array.Length() != len(d.Worlds) {
			r.worlds = newFloatArray(len(d.Worlds))
		}
		r.worlds.set(d.Worlds)
		r.object.Set("worlds", r.worlds.array)
	}
	if len(d.Morphs) == 0 {
		if r.morphed {
			r.object.Set("morphs", r.noMorphs)
			r.morphed = false
		}
		return r.object
	}
	morphs := js.Global().Get("Array").New(len(d.Morphs))
	for i, m := range d.Morphs {
		morphs.SetIndex(i, map[string]any{"first": m.First, "count": m.Count, "data": floatsToJS(m.Data)})
	}
	r.object.Set("morphs", morphs)
	r.morphed = true
	return r.object
}

// setRows writes the runs in the reply's array of numbers.
func (r *stageFrameReply) setRows(runs []model3d.RowRun) {
	if r.rowCount != 2*len(runs) {
		r.rowCount = 2 * len(runs)
		r.rows.Set("length", r.rowCount)
	}
	for i, run := range runs {
		r.rows.SetIndex(2*i, run.First)
		r.rows.SetIndex(2*i+1, run.Count)
	}
}

func takeStageJobs(_ js.Value, _ []js.Value) any {
	jobs, sheet := c.TakeStageJobs()
	if len(jobs) == 0 {
		return nil
	}
	numbers := make([]int32, 0, 3*len(jobs))
	for _, k := range jobs {
		numbers = append(numbers, int32(k.Sheet), int32(k.Group), int32(k.Image))
	}
	return map[string]any{"jobs": int32sToJS(numbers), "sheet": bytesToJS(sheet)}
}

// requeueStageJobs(numbers) takes back the jobs (sheet, group, image each, in
// a plain array) the worker did not do.
func requeueStageJobs(_ js.Value, args []js.Value) any {
	if len(args) != 1 {
		return nil
	}
	n := args[0].Length()
	jobs := make([]matchview.Key, 0, n/3)
	for i := 0; i+2 < n; i += 3 {
		jobs = append(jobs, matchview.Key{Sheet: args[0].Index(i).Int(), Group: args[0].Index(i + 1).Int(), Image: args[0].Index(i + 2).Int()})
	}
	c.RequeueStageJobs(jobs)
	return nil
}

func matchLoad(_ js.Value, args []js.Value) any {
	budget := 80 * time.Millisecond
	if len(args) == 1 && args[0].Type() == js.TypeNumber {
		budget = time.Duration(args[0].Float() * float64(time.Millisecond))
	}
	return c.MatchLoad(budget)
}

func sceneSkin(_ js.Value, _ []js.Value) any {
	return floatsToJS(c.SceneSkin())
}

func packFile(_ js.Value, args []js.Value) any {
	if len(args) != 2 || args[0].Type() != js.TypeNumber || args[1].Type() != js.TypeString {
		return map[string]any{"data": nil, "error": "packFile(source, path) takes a number and a string"}
	}
	data, err := c.PackFile(args[0].Int(), args[1].String())
	if err != nil {
		return map[string]any{"data": nil, "error": err.Error()}
	}
	return map[string]any{"data": bytesToJS(data), "error": nil}
}

func packSound(_ js.Value, args []js.Value) any {
	if len(args) != 2 || args[0].Type() != js.TypeString || args[1].Type() != js.TypeString {
		return map[string]any{"data": nil, "error": "packSound(screen, sound) takes two strings"}
	}
	data, found, err := c.PackSound(args[0].String(), args[1].String())
	if err != nil {
		return map[string]any{"data": nil, "error": err.Error()}
	}
	if !found {
		return map[string]any{"data": nil, "error": nil}
	}
	return map[string]any{"data": bytesToJS(data), "error": nil}
}

func portrait(_ js.Value, args []js.Value) any {
	if len(args) != 2 || args[0].Type() != js.TypeNumber || args[1].Type() != js.TypeBoolean {
		return map[string]any{"pixels": nil, "width": 0, "height": 0, "error": "portrait(character, large) takes a number and a boolean"}
	}
	return spriteToJS(c.Portrait(args[0].Int(), args[1].Bool()))
}

func dialoguePicture(_ js.Value, args []js.Value) any {
	if len(args) != 1 || args[0].Type() != js.TypeNumber {
		return spriteToJS(core.SpritePixels{Err: "dialoguePicture(number) takes a number"})
	}
	return spriteToJS(c.DialoguePicture(args[0].Int()))
}

func lifebarFace(_ js.Value, args []js.Value) any {
	if len(args) != 1 || args[0].Type() != js.TypeNumber {
		return spriteToJS(core.SpritePixels{Err: "lifebarFace(portrait) takes a number"})
	}
	return spriteToJS(c.LifebarFace(args[0].Int()))
}

func storyboardSprite(_ js.Value, args []js.Value) any {
	if len(args) != 2 || args[0].Type() != js.TypeNumber || args[1].Type() != js.TypeNumber {
		return spriteToJS(core.SpritePixels{Err: "storyboardSprite(group, image) takes two numbers"})
	}
	return spriteToJS(c.StoryboardSprite(args[0].Int(), args[1].Int()))
}

func storyboardGlyph(_ js.Value, args []js.Value) any {
	if len(args) != 3 || args[0].Type() != js.TypeNumber || args[1].Type() != js.TypeNumber || args[2].Type() != js.TypeNumber {
		return spriteToJS(core.SpritePixels{Err: "storyboardGlyph(font, variant, codepoint) takes three numbers"})
	}
	return spriteToJS(c.StoryboardGlyph(args[0].Int(), args[1].Int(), rune(args[2].Int())))
}

func storyboardSound(_ js.Value, args []js.Value) any {
	if len(args) != 2 || args[0].Type() != js.TypeNumber || args[1].Type() != js.TypeNumber {
		return core.Failure("storyboardSound(group, sample) takes two numbers")
	}
	return c.StoryboardSound(args[0].Int(), args[1].Int())
}

func storyboardMusic(_ js.Value, args []js.Value) any {
	if len(args) != 1 || args[0].Type() != js.TypeString {
		return map[string]any{"data": nil, "error": "storyboardMusic(path) takes a string"}
	}
	data, err := c.StoryboardMusic(args[0].String())
	if err != nil {
		return map[string]any{"data": nil, "error": err.Error()}
	}
	return map[string]any{"data": bytesToJS(data), "error": nil}
}

func lifebarGlyph(_ js.Value, args []js.Value) any {
	if len(args) != 3 || args[0].Type() != js.TypeNumber || args[1].Type() != js.TypeNumber || args[2].Type() != js.TypeNumber {
		return spriteToJS(core.SpritePixels{Err: "lifebarGlyph(font, bank, codepoint) takes three numbers"})
	}
	return spriteToJS(c.LifebarGlyph(args[0].Int(), args[1].Int(), rune(args[2].Int())))
}

// spriteToJS is the object the web reads a decoded sprite or portrait from.
func spriteToJS(sp core.SpritePixels) map[string]any {
	if sp.Err != "" {
		return map[string]any{"pixels": nil, "width": 0, "height": 0, "error": sp.Err}
	}
	// One Uint8Array per image: the web keeps each one.
	return map[string]any{"pixels": bytesToJS(sp.Pixels), "width": sp.Width, "height": sp.Height, "error": nil}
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
	return resolveSpritesWith("resolveSprites", c.ResolveSprites, args)
}

func resolveSpritesWith(name string, resolve func(string, [][2]int) []core.SpritePixels, args []js.Value) any {
	if len(args) != 2 || args[0].Type() != js.TypeString {
		return spriteFailure(name + "(sheet, refs) takes a string and an array of [group, image] pairs")
	}
	refs, ok := refsFromJS(args[1])
	if !ok {
		return spriteFailure(name + "(sheet, refs): refs must be an array of [group, image] number pairs")
	}
	sprites := resolve(args[0].String(), refs)
	out := make([]any, len(sprites))
	for i, sp := range sprites {
		out[i] = spriteToJS(sp)
	}
	return out
}

// liveHeap is the heap held once what is garbage is gone.
func liveHeap(js.Value, []js.Value) any {
	runtime.GC()
	runtime.GC()
	var stats runtime.MemStats
	runtime.ReadMemStats(&stats)
	return float64(stats.HeapAlloc)
}

func main() {
	js.Global().Set("OpenKakutouCore", js.ValueOf(map[string]any{
		"mount":            js.FuncOf(mount),
		"loadCharacter":    js.FuncOf(stringCall("loadCharacter", c.LoadCharacter)),
		"soundData":        js.FuncOf(soundData),
		"sharedSound":      js.FuncOf(sharedSound),
		"takeStageJobs":    js.FuncOf(takeStageJobs),
		"pixelFont":        js.FuncOf(func(js.Value, []js.Value) any { return c.PixelFont() }),
		"loadStageModel":   js.FuncOf(loadStageModel),
		"beginStageModel":  js.FuncOf(beginStageModel),
		"stepStageModel":   js.FuncOf(stepStageModel),
		"stageModel":       js.FuncOf(stageModel),
		"stageFrame":       js.FuncOf(stageFrame),
		"requeueStageJobs": js.FuncOf(requeueStageJobs),
		"characterName":    js.FuncOf(stringCall("characterName", c.CharacterName)),
		"readStageFile":    js.FuncOf(readStageFile),
		"missingFiles":     js.FuncOf(stringCall("missingFiles", c.MissingFiles)),
		"loadStage":        js.FuncOf(stringCall("loadStage", c.LoadStage)),
		"resolveSprites":   js.FuncOf(resolveSprites),
		"matchSprites":     js.FuncOf(matchSprites),
		"matchLoad":        js.FuncOf(matchLoad),
		"sceneSkin":        js.FuncOf(sceneSkin),
		"modelMesh":        js.FuncOf(modelMesh),
		"startFlow":        js.FuncOf(startFlow),
		"frame":            js.FuncOf(frame),
		"liveHeap":         js.FuncOf(liveHeap),
		"packFile":         js.FuncOf(packFile),
		"packSound":        js.FuncOf(packSound),
		"portrait":         js.FuncOf(portrait),
		"dialoguePicture":  js.FuncOf(dialoguePicture),
		"lifebarFace":      js.FuncOf(lifebarFace),
		"lifebarGlyph":     js.FuncOf(lifebarGlyph),
		"storyboardSprite": js.FuncOf(storyboardSprite),
		"storyboardGlyph":  js.FuncOf(storyboardGlyph),
		"storyboardSound":  js.FuncOf(storyboardSound),
		"storyboardMusic":  js.FuncOf(storyboardMusic),
	}))
	select {}
}
