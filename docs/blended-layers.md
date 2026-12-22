# Blended stage layers

A stage layer with a `trans` (add, add1, addalpha, sub, subadd), or whose animation frame carries a transparency of its own (`A`, `AS128D64`, `S`, `SA`...), is drawn as Ikemen GO draws it, in both builds. The decision is taken once, in Go; each build only applies it.

```mermaid
flowchart LR
    stagelib["stage library<br/>ResolveBGBlend: mode, src, dst, masked"]
    decide["game.StageLayers.Blend<br/>up to two passes: shade, blend, weight,<br/>of the action the element plays"]
    native["native: drawLayers, one batch per texture and blend"]
    snap["snapshot.layers<br/>[group, image, masked, placement, passes...]"]
    web["web: layer-blend-draw.ts, Canvas 2D"]
    stagelib --> decide
    decide --> native
    decide --> snap --> web
```

## What is decided in Go (`native/internal/game/layerblend.go`)

With A the sprite pixel's alpha, C its colour, B what is behind it, `s = src/255` and `d = dst/255` (Ikemen GO `src/render.go` `renderWithBlending` and `src/shaders/sprite_lib.frag.glsl` @ 54d4148a; the stage library's `ResolveBGBlend` gives mode, src, dst and the mask):

| Mode | Result | Passes, in order |
|---|---|---|
| none, add | `B*(1-A*(1-d)) + C*A*s` | the sprite black at weight `1-d` (when `d < 1`), then the sprite added at `s` |
| none or add, `s = 1`, `d = 0` | `B*(1-A) + C*A` | one plain pass: the sprite over what is behind it |
| sub | `B*(1-A*(1-d)) - C*A*s` | black at `1-d` (when `d < 1`), then the sprite subtracted at `s` |
| subadd | `B - mean(C)*A*d`, then `+ C*A*s` | the sprite in grey subtracted at `d`, then the sprite added at `s` |

A pass whose weight is 0 is not drawn. Each pass is clamped to 0..1 by the framebuffer. The snapshot carries each layer as `[group, image, masked, placement, shade, blend, weight, ...]` (the placement is the stage library's, see `appendLayers`; shade 0 sprite, 1 black, 2 grey; blend 0 normal, 1 add, 2 subtract), at most two passes.

`masked` false is Ikemen GO's `mask -1`, the default of a normal or parallax layer that has no `mask` key and no `trans`: palette index 0 is drawn opaque in its own colour. The pixels of such a layer come from `game.UnmaskedSpritePixels` (the core's `resolveUnmaskedSprites`): every alpha 255, and, for an SFF v1 sheet, the palette's colour 0, which the plain decoding gives as (0, 0, 0, 0).

## Native (`native/internal/gfx`)

`drawLayers` draws each pass of a layer over all its tiles before the next pass, so a layer's tiles stay in one batch of one texture and blend. It reuses the blend state the fighters' sprites use (`batch.go`: add and subtract are `FUNC_ADD` and `FUNC_REVERSE_SUBTRACT` with `SRC_ALPHA, ONE`); the weight is the vertex colour's alpha, the black pass a vertex colour of 0, and the grey pass is a fifth fragment mode that averages the texture's channels. No GL call or constant was added: both dialect files keep the same names. A stage's PalFX tints the sprite pass (its multiplication on the sprite, its addition through the sprite's shape, blended as the pass is); the black and grey passes are not tinted.

## Web (`src/rendering/layer-blend-draw.ts`)

Canvas 2D has source-over, `lighter` (add) and `globalAlpha`, but no subtraction. Each pass is made of those, exact up to 8-bit rounding (one level per pass):

- normal: the sprite, or its black shape, source-over at the weight;
- add: the sprite, `lighter`, at the weight;
- subtract: invert the layer's window (`difference` with white), draw the sprite's copies `lighter`, invert again. A pixel nothing was drawn on is inverted twice and comes back as it was.

The black and grey variants of a sprite are built once per decoded pixel buffer and cached on it, so a frame only issues `drawImage` calls. The subtraction reads what is behind the layer, so the match renderer fills the view with opaque black first when any layer of the snapshot subtracts. `stage-layer-draw.ts` draws the copies, `layer-blend-draw.ts` the passes. `tests/visual/layer-blend-pixels.spec.ts` checks 16 pixels, each worked out by hand from the formulas above, in a real browser canvas.

## Limits

- A layer's PalFX does not tint its black and grey passes (native), and the web draws no PalFX on layers at all.
- An action's `Interpolate Blend` is not read by the stage library: a fading frame is drawn at its written factors.
- A layer drawn unmasked: a 3-plane PCX sprite's key colour comes back black.
- On the web, the edge pixels of a subtracted layer's window that does not fall on whole canvas pixels come back off by a few levels.
- A blended layer's action may change its mask through an `anim` controller: the web decodes the sprite as the layer asks each frame, native loads the sprites its element's own action asks for.
