# Data models

## RosterManifestEntry
| Field | Type | Notes |
|---|---|---|
| id | string | Stable identifier for the character |
| files.def / files.air / files.sff / files.cns / files.cmd | string | Fetchable paths to the character's files, including its `.cmd` input command file |
| files.snd | string (optional) | Fetchable path to the character's `.snd` sound file (backlog item 013) — legitimately absent for a character with no sound effects |
| portrait | string | Fetchable path to a static preview image |
Defined in: `src/roster/manifest.ts`

## DiscoveredCharacter
| Field | Type | Notes |
|---|---|---|
| id | string | Same as the source `RosterManifestEntry.id` |
| portrait | string | Same as the source `RosterManifestEntry.portrait` |
| status | `"ok" \| "error"` | Discriminant |
| name | string | Present only when `status: "ok"` — the character's name, read by the game core from its mounted `.def` (`characterName`) |
| message | string | Present only when `status: "error"` — why the character failed to load |
Defined in: `src/roster/discovery.ts`

## CharacterSummary / CharacterResult
| Field | Type | Notes |
|---|---|---|
| name | string | The loaded character's name |
| sprites | `SpriteGroup[]` | Sprite metadata (dimensions, axis/pivot) per `(group, image)` — no pixel data; see `resolveSprites` |
| sounds | `SoundGroup[]` | The character's decoded sound effects (backlog item 013) — empty for a character with no sound file, never an error |
| ok / character / error | `true` + `CharacterSummary`, or `false` + string | `CharacterResult` discriminated union — what `core-bridge.ts`'s `loadCharacter` returns, never throws |
Defined in: `src/wasm/types.ts`; mirrors the core's `loadCharacter` reply (`native/internal/core/drawing.go`).

## Sound / SoundGroup (character sound effects)
| Field | Type | Notes |
|---|---|---|
| group, sample | number | Keys a `.cns` `PlaySnd` controller (and the game core's sound cues) references this sound by |
| sampleRate, channels, bitsPerSample | number | The decoded sample's own audio format |
| pcm | `number[]` | Interleaved by `channels`, normalized to signed 16-bit — a plain JSON number array, not a `Uint8Array` (unlike every other binary payload this app's bridges expose) |
| index | number | `SoundGroup` only — the group index shared by every `Sound` in `sounds` |
Defined in: `src/wasm/types.ts`; converted to Web Audio `Float32Array` channels by `src/audio/pcm-conversion.ts`, resolved from a frame's `SoundCue` by `src/audio/sound-lookup.ts`.

## SpritePixelResult
| Field | Type | Notes |
|---|---|---|
| ok / pixels / width / height / error | `true` + decoded RGBA pixels + dimensions, or `false` + string | One `resolveSprites` request's result for a mounted sheet (fighter or stage alike) — flat, row-major, straight (non-premultiplied) alpha |
Defined in: `src/wasm/types.ts`

## StageManifestEntry
| Field | Type | Notes |
|---|---|---|
| id | string | Stable identifier for the stage |
| files.def | string | Fetchable path to the stage's `.def` file |
| portrait | string | Fetchable path to a static preview image |
Defined in: `src/stage/manifest.ts`

## DiscoveredStage
| Field | Type | Notes |
|---|---|---|
| id | string | Same as the source `StageManifestEntry.id` |
| portrait | string | Same as the source `StageManifestEntry.portrait` |
| status | `"ok" \| "error"` | Discriminant |
| name | string | Present only when `status: "ok"` — the stage's name, from the game core's `loadStage` of its mounted `.def` |
| message | string | Present only when `status: "error"` — why the stage failed to load |
Defined in: `src/stage/discovery.ts`

## StageSummary / StageResult
| Field | Type | Notes |
|---|---|---|
| name | string | The loaded stage's name |
| bgDef | `BGdef` | Stage-level settings: sprite sheet path, local coordinate space, ground level (`zOffset`, and `resolvedZOffset`: the ground line the game uses, `zOffset` plus its link's start y), zoom range |
| elements | `BGElement[]` | BG layers: type (normal/parallax/anim), sprite/action reference, layer number, position, parallax delta, tiling |
| animations | `Record<string, BGAnimation>` | Every `[Begin Action N]` block, keyed by action number as a string; the frame an animated element shows comes from each frame's `MatchSnapshot.layers` |
| musicFile | string | The stage's background music file path (backlog item 013) — empty when the `.def` declares no `[Music]` section |
| ok / stage / error | `true` + `StageSummary`, or `false` + string | `StageResult` discriminated union — what `core-bridge.ts`'s `loadStage` returns, never throws |
Defined in: `src/wasm/stage-types.ts`; mirrors the core's `loadStage` reply (`native/internal/core/drawing.go`); a missing `elements`/`animations`/`musicFile` becomes an empty list/table/string.

## MatchSnapshot / FlowMatch (game core frame)
| Field | Type | Notes |
|---|---|---|
| tick, round, timer | number | Ticks played this round, the round number, ticks left on the round timer |
| roundEnded, outcome | boolean / `"none" \| "ko" \| "doubleKo" \| "timeout" \| "draw"` | The round is over and how it ended |
| over, winner, roundWinner | boolean / `-1 \| 0 \| 1` | The match is decided and by whom; who won the round that ended (-1 for a draw or while fighting, both) |
| wins | `[number, number]` | Rounds won by each side |
| camX | number | Where the camera looks (middle of the view), in view pixels |
| fighters | `FighterSnapshot[]` (2 to 8) | `{slot, side, sheet, standby, x, y, scale, facing (1 / -1), animOwner, frame, stateNo, health, power, lifeMax, powerMax}`; `animOwner` is the slot whose sprites the fighter shows (its opponent's when thrown); `sheet` is the member (`2*member+side`) whose character it is, `standby` a Tag partner not drawn; `frame` is the `.air` frame it shows (`FighterFrame`: group, image, x, y, flip, blend), picked by the core's `Match.AnimFrame` (decision 036), or null when the owner has no such animation; `lifeMax`/`powerMax` are the character's full-bar caps; y is up, 0 the ground; x and y are in the common 320-wide space the camera is in (a character written in another localcoord already times its ratio) and `scale` is the size its sprite is drawn at along x and y, `[x, y]`: the localcoord ratio times the character's `size.xscale`/`size.yscale` (`[1, 1]` for a 320-wide character with none), both from the engine's numbers (decision 053) |
| cues | `SoundCue[]` | Fighter sounds of the frame: `{slot, group, sample, channel, common, stop, lowPriority, lifebar}` |
| layers | `StageLayer[]` | What each stage element shows, in `.def` order: `{group, image, masked, passes}`; group and image -1 draw nothing (`.vibe/decisions/032`). `passes` are up to two `{shade: sprite/black/grey, blend: normal/add/sub, weight}` (`docs/blended-layers.md`); an unmasked layer's pixels come from `resolveUnmaskedSprites` |
| roundTimerTicks, roundsToWin | number | `FlowMatch` only: the HUD's once-per-match values |
| stageScale, stageShift, groundY | number | `FlowMatch` only: how the match fits the native 320x240 view (view pixels per stage unit, how far down the stage is drawn, the fighters' ground row) |
| paused | boolean | `FlowMatch` only: the flow is paused, the sound holds |
| barsHidden | boolean | `FlowMatch` only: the match shows no life or power bars (a demo without its lifebar): the web hides its own too |
| demo | boolean | `FlowMatch` only: the match is the title's demo; it plays its sounds but no stage music |
| matchGen | number | `FlowMatch` only: changes when the flow starts another match (rematch, restart), even over the same files |
Defined in: `src/wasm/core-types.ts`; written by `native/internal/core/snapshot.go`, validated whole by `src/wasm/core-bridge.ts`.

## FlowFrame (one frame of the screen flow)
| Field | Type | Notes |
|---|---|---|
| screen | string | The screenpack screen shown (`"title"`, `"characterSelect"`, `"results"`, `"options"`…; `"match"` for a match with nothing over it) |
| pack | string | The screenpack the ops' files come from |
| appearanceGen | number | Counts appearance changes: the roster order, so the portraits' indexes, change with it |
| audio | `AudioVolumes` | `{master, music, effects}`, 0..100; the master multiplies the other two |
| ops | `DrawOp[]` | The draw list, in paint order |
| glyphs | `number[]` | `[code, x, code, x, …]` pairs that text ops index |
| match, defs | `FlowMatch \| null`, `MatchDefs \| null` | The match while one is shown, and its `{p1, p2, stage, mates}` `.def` names (`mates`: the members after each side's first, by sheet from 2) |
| cues | `MenuCue[]` | Menu sounds to play, `{sound, screen}` |
| storyboard | `StoryboardFrame \| null` | The character intro or ending playing (screen `"storyboard"`): its id, view size, draw ops, and the music commands and sounds of the frame; the frame where it ended still carries its last commands |
Defined in: `src/wasm/core-types.ts`; written by `native/internal/core/flowframe.go` (ops sent as arrays starting with an op code), parsed by `src/wasm/core-bridge.ts`.

## DrawOp
| Field | Type | Notes |
|---|---|---|
| kind | `"rect" \| "image" \| "text" \| "portrait"` | Discriminant |
| x, y, w, h | number | View pixels (`text` has no `w`/`h`) |
| r, g, b, a | number | Color multiplier, 0..1 |
| radius | number | `rect` only: corner radius |
| u0, v0, u1, v1 | number | `image`/`portrait`: the region of the image, 0..1 of its size; beyond 1 it repeats |
| source, path | `PackSource` (0 pack, 1 built-in default), string | `image`: the screenpack file; `text` uses `source` + `fontPath` |
| px, first, n | number | `text` only: font size and the range of the frame's `glyphs` |
| character, large | number, boolean | `portrait` only: the roster index and which portrait |
Defined in: `src/wasm/core-types.ts` (`RectOp`, `ImageOp`, `TextOp`, `PortraitOp`); produced by `native/internal/ui` (`ui.Screens.Fill`), painted by `src/rendering/draw-list.ts`.

## StoryboardFrame / StoryboardOp
| Field | Type | Notes |
|---|---|---|
| id | number | Counts the storyboards played: a new one has new sprites |
| width, height | number | The storyboard's view: its `localcoord` (320x240 by default), or for one wider than 4:3 the fractional 4:3 canvas that holds its 16:9 picture, such as 1280x960 for 1280x720 (`.vibe/decisions/049`) |
| ops | `StoryboardOp[]` | `[0,x,y,w,h,r,g,b,alpha]` a filled rect (clear color, fade); `[1,group,image,x,y,w,h,flipX,flipY,blend,alpha]` a sprite of the storyboard's sheet (`storyboardSprite`) |
| music | `StoryboardMusic[]` | Stop, or play a mounted file (`storyboardMusic(path)`) at a percent of the settings' volume, looping or not |
| sounds | `StoryboardSound[]` | A sample of the storyboard's sound file (`storyboardSound`) at a percent volume |
Defined in: `src/wasm/core-types.ts`; built by `native/internal/storyboardview` from `game.StoryboardView` (`native/internal/game/storyboard.go`), written by `native/internal/core/storyboard.go`, painted by `src/rendering/storyboard-painter.ts`, heard through `src/audio/storyboard-audio.ts` (`.vibe/decisions/042`).

## MenuInput / FrameRequest
| Field | Type | Notes |
|---|---|---|
| up, down, left, right, confirm, back, pause | boolean | `MenuInput`: pressed since the last frame, never held |
| menu | `MenuInput` | `FrameRequest`: the frame's menu inputs |
| p1, p2 | `TickInput` | `FrameRequest`: the held match inputs |
| elapsedMs | number | `FrameRequest`: time since the previous frame; the core turns it into 60Hz ticks (`game.Ticks`) |
Defined in: `src/wasm/core-types.ts`; read by `native/internal/core/frameinputs.go`.

## FlowRequest / FlowEntry
| Field | Type | Notes |
|---|---|---|
| characters, stages | `FlowEntry[]` | The discovered entries, each `{id, files: {def}}` with the `.def`'s core name |
| viewWidth, viewHeight | number | The canvas size the screens are laid out for |
Defined in: `src/wasm/core-types.ts`; sent by `startFlow`.
## RawPlayerInput / TickInput
| Field | Type | Notes |
|---|---|---|
| up, down, left, right | boolean | Raw physical directions currently held — not facing-relative |
| buttons | `Record<ButtonName, boolean>` | Currently-held button names (`a b c x y z`), matching a `.cmd` file's own lowercase tokens |
Defined in: `src/input/types.ts` (`RawPlayerInput`, every field always present); `src/wasm/core-types.ts` (`TickInput`, the same shape with every field optional — the core's per-tick input contract). `src/input/tick-input-source.ts`'s `read()` returns a `[RawPlayerInput, RawPlayerInput]` pair, sent to the core as a `FrameRequest`'s `p1`/`p2`.

## KeyboardPlayerBindings
| Field | Type | Notes |
|---|---|---|
| up, down, left, right | string | `KeyboardEvent.code` values (physical key, layout-independent) |
| buttons | `Record<ButtonName, string>` | `KeyboardEvent.code` per button name |
Defined in: `src/input/key-bindings.ts`; `DEFAULT_KEYBOARD_BINDINGS` gives Player 1 a WASD-based block and Player 2 an arrow-key-based block, spatially separate so two players can share one keyboard without a key ever bound to both.

## DrawCommand
| Field | Type | Notes |
|---|---|---|
| kind | `"sprite" \| "placeholder"` (an `ImageCommand`) or `"model"` (a `ModelCommand`, only `model: {slot, sheet}`: the 3D body the model painter draws there, placed by the core's `fighterPose`) | Discriminant |
| space | `"stage" \| "fighter"` | The units of the numbers: the stage's own (scaled into the view by the stage's fit) or the view's pixels |
| canvasX, canvasY | number | The sprite's axis (pivot) point in canvas space |
| axisX, axisY | number | That point's pixel offset within the sprite image from its own top-left |
| width, height | number | Sprite/placeholder dimensions |
| pixels | `Uint8Array` | Only present for `kind: "sprite"` |
| flipH, flipV | boolean | Resolved mirroring — facing/frame-flip for a fighter, always `false` for a stage element (no axis metadata available, see `.vibe/decisions/004`) |
Defined in: `src/rendering/scene-composition.ts`

## ModelMesh / MeshPrimitive (a 3D character's mesh, from the core)
| Field | Type | Notes |
|---|---|---|
| jointCount | number | Skin joints, at most 64 |
| primitives | `MeshPrimitive[]` | Per primitive: `vertices` (`Float32Array`, `MESH_STRIDE` = 20 floats per vertex: position, normal, joints, weights, colour, uv), `indices` (`Uint32Array`), `baseColor` (the palette slot's material), `texture` (non-premultiplied RGBA or `null`), `texWidth`, `texHeight` |
Defined in: `src/wasm/core-types.ts` (built by `native/internal/core/model.go`; each frame the scene gives the matrix and size of each body's picture, and `sceneSkin` 12 floats a joint)
