---
date: 2026-12-23
status: accepted
---
# The web paints the match's list with WebGL2, the native renderer's shader and blends

**Context:** Backlog item 098, step 2. Decision 059 makes the core compose the match into one list of ops (absolute quads, clips, 3D body ops). The web paints it. Its 3D bodies already use a WebGL2 canvas (`model-painter.ts`); its screens, lifebar and storyboards are canvas 2D painters of their own draw lists and stay so.

**Decision:** `src/rendering/match-gl.ts` paints the list with WebGL2 on an off-screen canvas the size of the match canvas, which `match-renderer.ts` copies onto it (`drawImage`, unscaled) before the lifebar and the screens are painted over. The shader is the native renderer's (`native/internal/gfx/batch.go`) line by line: texture times colour, a flat colour through the sprite's shape, grey, and Ikemen GO's PalFX order (hue, invert, grey, then add, then multiply); the blends are its `applyBlend` (add, subtract as `FUNC_REVERSE_SUBTRACT`, darken as `ZERO, ONE_MINUS_SRC_ALPHA`); a layer's trapezoid is cut into rows of two view pixels in single precision (`match-batch.ts`, tested). Nothing in TypeScript places or orders anything: it uploads each sprite the core hands over (`matchSprites`, once, in the palette of its fighter or its remap; freed when the match ends), builds vertices, batches the quads that share a texture, shade, blend and tint, and draws.

```mermaid
flowchart LR
    core["core.wasm: matchview composes the list;\nmatchSprites() hands over new sprites once;\nsceneSkin() the joints of the 3D bodies"]
    bridge["core-bridge.ts + scene-parse.ts:\nvalidates the scene whole"]
    renderer["match-renderer.ts"]
    batch["match-batch.ts (pure): quads, rows, batches"]
    gl["match-gl.ts: WebGL2, one off-screen canvas"]
    model["model-painter.ts: WebGL2, its own canvas\n(3D bodies)"]
    main["main canvas (2D)"]
    other["draw-list.ts, lifebar-painter.ts,\nstoryboard-painter.ts: canvas 2D"]
    core --> bridge --> renderer
    renderer --> batch --> gl
    renderer -- "an OpBody asks" --> model
    model -- "its canvas, uploaded as a texture, drawn in order" --> gl
    gl -- "drawImage" --> main
    other --> main
```

**Canvas 2D or WebGL2, measured.** The two were written for the same lists and timed in the pinned Playwright image (headless Chromium, no GPU: WebGL2 is SwiftShader, canvas 2D is Skia's CPU raster; the machine was shared, load 7 to 20). Per frame, milliseconds, mean of 30 frames, a one-pixel read-back forcing the work; the canvas 2D painter does what the canvas can: normal and add (`lighter`), subtract as an inversion, the add and an inversion (three passes over the canvas), darken as a black silhouette, the silhouettes and greys baked once, a PalFX sprite worked pixel by pixel again each frame (its tint changes every tick), a trapezoid as one `drawImage` slice per row.

| List | Ops | 960x720 canvas 2D | 960x720 WebGL2 | 1920x1440 canvas 2D | 1920x1440 WebGL2 |
|---|---|---|---|---|---|
| 96 ops of the heaviest native capture of step 1 (92 layer tiles, 4 sprites) | 96 | 15.6 | 85.6 | 16.0 | 245.3 |
| a fight with effects (two PalFX fighters, four shadow passes, six afterimages, explods, a darkness, 3 darken) | 27 | 15.9 | 46.3 | 43.1 | 125.6 |
| an ordinary fight (12 layers, two fighters, two shadows) | 16 | 1.2 | 22.3 | 3.1 | 65.1 |
| a real list of the Otherworldly Forest (tiled parallax) | 1785 | 0.6 | 13.6 | 1.5 | 47.8 |

What each costs and cannot do:
- *WebGL2.* Without a GPU it costs more CPU than canvas 2D in every row, at both sizes (a software rasteriser fills the whole canvas through the shader); the numbers say nothing of a real GPU, which this laboratory does not have, and the native renderer draws the same ops through the same shader on one. It does everything the list asks, with the same arithmetic as native: the pixel checks of `tests/visual/match-gl-pixels.spec.ts` (14 hand-derived cases) pass on the first run, and 22 captures of the same match in both builds are 99.6 % identical below the lifebar to within 8 of 255 (see the report of the step).
- *Canvas 2D.* Much cheaper here for lists of plain sprites, but it has no subtraction (three full-canvas passes), no darken (a baked black copy of each sprite), no hue, inversion or grey with an add and a multiply in one pass (the pixels are worked on the CPU each tick: the effects row), and a trapezoid is one `drawImage` per row; each approximation is one more rule to keep equal to the shader's, which is the very thing this item removes. It cannot draw the 3D bodies' texture in the order either without a copy per body; WebGL2 takes it as a texture.
- *The risk taken.* On a browser with no hardware acceleration the match is slow (the step of a fight on the Forest, a list of 1,700 tiles, takes 143 ms in this laboratory against 25 ms for the old painter, see the measures of the step). A tile run (one op for the copies of a tiled layer) and not drawing the tiles the view does not show would cut the list, its encoding and the vertices by an order of magnitude: not done here, listed as the next item.

**When WebGL2 is missing or lost.** There is no canvas 2D fallback: a second painter of the same list is the second copy of the rules this item removes. Without WebGL2 `createMatchGl` reports once ("This browser has no WebGL2, which the match is drawn with.") and the game stops with that message, as a match whose 3D body cannot be uploaded already reports; the 3D bodies' painter needed WebGL2 already. When the browser takes the context away (`webglcontextlost`, prevented so that it can come back) the painter draws nothing, the HUD, the sounds and the screens go on, and on `webglcontextrestored` it builds its program again and uploads every sprite from the pixels it keeps (a copy kept in memory per sprite, freed with the match).

**Sharing the page.** The lifebar, the screens and the storyboards keep their canvas 2D painters on the main canvas, drawn after the match's picture (`ctx.drawImage(glCanvas, 0, 0)`, one copy a frame). The 3D bodies' painter keeps its own canvas and context; the match painter asks it for a body's picture when an `OpBody` comes (`createModelPainter().draw(sheet, placement, skin)`, the core's matrices) and draws it as a texture over the view in the order of the scene, so a sprite after the body is over it. The 3D stage (item 136) has its place in the list (`OpStageModel`) and is ignored by the painter: a 3D stage shows the flat backdrop on the web, as before. A 3D body whose model could not be uploaded is left out and reported once (the placeholder was a drawing rule of the old TypeScript).

**The reply.** The core's frame carries the scene as arrays of numbers by kind (`native/internal/core/scene.go`: only the fields a kind uses, numbers in the shortest form that reads back the same single precision), the sprites it names come separately and once: `matchSprites()` returns each decoded sprite (sheet, group, image, remap, pixels) since the last call, the core decoding a fighter's sprite the first time the list names it (`View.LoadLazy`), so a match starts without decoding a character's thousands of sprites; the stage's headers give the layers' sizes at once and the stage's pixels are decoded afterwards in slices (`View.DecodeStage`, `matchLoad`): the frame says `match.loading` and the page holds the match (no frame, so no tick, input or random number) and keeps the previous screen until it is 0.

**The op list** (codes in `src/wasm/core-types.ts` `SCENE_OP`, written by `core/scene.go`): `[0,x0,y0,x1,y1,x2,y2,x3,y3,r,g,b,a]` rect; `[1,sheet,group,image,flags,mode,quad(8),r,g,b,a(,remap)(,tint)]` sprite; `[2,sheet,group,image,mode,x,y,stepX,stepY,bottomX,bottomStepX,firstX,countX,firstY,countY,width,bottomWidth,height,shift,r,g,b,a]` a run of tiles; `[3,x,y,w,h]` clip; `[4]` no clip; `[5,front]` 3D stage; `[6,body]` 3D body. A remapped palette is decoded the first time an op asks for it, once. The size and the time of the reply, the old and the new, are in the report of the step.

**Removed:** `scene-composition.ts`, `cast-draw.ts`, `stage-layer-draw.ts`, `layer-blend-draw.ts`, `sprite-canvas.ts` (the match's placement and blend rules), the snapshot's `drawn`, `casts`, `layers`, camera, ratio and frame fields, the stage reply's `elements` and `animations`, the character reply's `sprites`, `resolveFighterSprites`, `resolveUnmaskedSprites` and `fighterPose`. What stays in TypeScript is mechanics: the mirror read in texture coordinates, a trapezoid cut into rows, batching and the shader's port.

**Rejected alternatives:** a canvas 2D painter for the match (above); both painters with a fallback (two copies of the effects); sending the quads as typed arrays now (the JSON of a frame parses in 0.6 to 1 ms; revisit if the tile run does not cut it enough).

**Known limits:** the numbers above are those of a laboratory without a GPU and of a shared machine; the HUD of the web (the DOM bars' text, the round banner, the built-in lifebar's font) is not the native one and is outside this list; starting a match is slower on a stage with a large sheet (the sprites the first frame draws are decoded inside its core call: measured in the report).

## Measures on a real GPU, and what happens without one

Otherworldly Forest, the same replay, 20 s real time, headless Chromium of
Playwright (image v1.62.1-noble) started with `--use-angle=gl-egl`, which
reports `ANGLE (AMD, AMD Radeon Vega 10 Graphics (radeonsi raven ACO DRM 3.64
...), OpenGL ES 3.2)` (the same Chromium with `--use-angle=gl` or `vulkan`
reports SwiftShader). Load average 1 to 5.

| build | core call mean (p99) | whole step mean (p99) | ops per frame | reply |
|---|---|---|---|---|
| old (canvas 2D) | 2.9 ms (6.3) | 17.0 ms (29.0) | 2.9 | 9.3 KB |
| new (WebGL2) | 4.2 ms (11.0) | 7.0 ms (15.5) | 67.8 | 8.4 KB |

The new step holds 16 ms on a GPU, and is faster than the old one. The painter
makes about 68 draw calls and one buffer upload per frame, and uploads no
texture after the sprites are handed over (counted by wrapping
`drawArrays`, `texImage2D` and `bufferData`).

Without a GPU (software WebGL2, SwiftShader) the same replay paints in 128 to
157 ms a frame (whole step 138 to 166 ms, load 6; the old build 26 to 30 ms),
about 11 900 vertices a frame, many of them in full-screen layers. A
browser with no GPU therefore plays this stage slowly; the game still draws
correctly there. Reducing the software cost (overdraw, the off-screen canvas
copy, the fragment shader's branches) is not done.

## The start of a match

The first frame composes the stage from the sprite sheet's headers; the stage's
pixels are decoded afterwards, a slice at a time (`View.DecodeStage`, at most
about 80 ms, one sprite at least), while the page holds the match: it sends no
frame (so no tick runs, no input is read, no random number is drawn) and keeps
the previous screen, and starts loading the match's files meanwhile
(`MatchRenderer.prepare`). The frame says how many sprites wait
(`match.loading`). Measured with sff v0.11.1 on the real GPU (AMD Radeon Vega
10, `--use-angle=gl-egl`), load average 5 to 9, `strange` replay, one run each,
old build first:

| stage | build | match screen | first drawing on the canvas | longest call | step mean (p99) |
|---|---|---|---|---|---|
| stage0 | old | 463 ms | 2100 ms | frame 4.8 ms | 4.2 ms (11.6) |
| stage0 | new | 580 ms | 2094 ms | matchLoad 8.6 ms, frame 70.6 ms | 4.7 ms (14.5) |
| Forest | old | 422 ms | 2155 ms | frame 7.0 ms | 14.8 to 22.5 ms |
| Forest | new | 490 ms | 3690 ms | matchLoad 278 ms (one sprite, 2985x831), frame 49.7 ms | 8.1 to 9.2 ms (p99 24 to 30) |

The first core call is 0.36 to 0.6 s (it was 2.8 to 4 s). On stage0 the first
picture comes as early as the old build's; on the Forest it comes 1.5 s
later, the 63 stage sprites (15 Mpx) costing 1.2 to 1.4 s of slices in
WebAssembly; the old build's way of reaching its first picture sooner is not
explained. A slice cannot be shorter than its largest sprite.
