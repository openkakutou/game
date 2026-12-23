# Blended stage layers

A stage layer with a `trans` (add, add1, addalpha, sub, subadd), or whose animation frame carries a transparency of its own (`A`, `AS128D64`, `S`, `SA`...), is drawn as Ikemen GO draws it, in both builds. The decision is taken once, in Go; each build only applies it.

```mermaid
flowchart LR
    stagelib["stage library<br/>ResolveBGBlend: mode, src, dst, masked"]
    decide["game.StageLayers.Blend<br/>up to two passes: shade, blend, weight,<br/>of the action the element plays"]
    native["native: drawLayers, one batch per texture and blend"]
    snap["frame's scene<br/>one tile-run op per pass (decision 059)"]
    web["web: match-gl.ts, WebGL2, the native shader"]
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

A pass whose weight is 0 is not drawn. Each pass is clamped to 0..1 by the framebuffer. The frame's scene carries each pass of each tile as one op (see `appendScene`: the sprite's sheet, group and image, a shade, a blend and a colour whose alpha is the weight), at most two passes a layer.

`masked` false is Ikemen GO's `mask -1`, the default of a normal or parallax layer that has no `mask` key and no `trans`: palette index 0 is drawn opaque in its own colour. The pixels of such a layer come from `game.UnmaskedSpritePixels` (the scene's sheet `-4`, which `matchSprites` hands over): every alpha 255, and, for an SFF v1 sheet, the palette's colour 0, which the plain decoding gives as (0, 0, 0, 0).

## Native (`native/internal/gfx`)

`drawLayers` draws each pass of a layer over all its tiles before the next pass, so a layer's tiles stay in one batch of one texture and blend. It reuses the blend state the fighters' sprites use (`batch.go`: add and subtract are `FUNC_ADD` and `FUNC_REVERSE_SUBTRACT` with `SRC_ALPHA, ONE`); the weight is the vertex colour's alpha, the black pass a vertex colour of 0, and the grey pass is a fifth fragment mode that averages the texture's channels. No GL call or constant was added: both dialect files keep the same names. A stage's PalFX tints the sprite pass (its multiplication on the sprite, its addition through the sprite's shape, blended as the pass is); the black and grey passes are not tinted.

## Web (`src/rendering/match-gl.ts`)

The web paints the same passes with the same shader and blend equations as native (decision 060): a tile-run op is the copies of the layer's trapezoid the view shows, each cut into rows of two view pixels (`match-batch.ts`), with a shade (sprite, black, grey) and a blend (normal, add, subtract, darken) the core spelled out. Subtraction is `FUNC_REVERSE_SUBTRACT`, the darkening of an `addalpha` is `ZERO, ONE_MINUS_SRC_ALPHA`; nothing is emulated and nothing is exact only to a level. A layer's PalFX multiplication and addition are the tile's colour and its extra add pass.

## Limits

- A layer's PalFX does not tint its black and grey passes (both builds).
- An action's `Interpolate Blend` is not read by the stage library: a fading frame is drawn at its written factors.
- A layer drawn unmasked: a 3-plane PCX sprite's key colour comes back black.
- A blended layer's action may change its mask through an `anim` controller: both builds load the sprites its element's own action asks for.
