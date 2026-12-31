# Blended layers and sprites

A stage layer with a `trans` (add, add1, addalpha, sub, subadd), or whose animation frame carries a transparency of its own (`A`, `AS128D64`, `S`, `SA`...), is drawn as Ikemen GO draws it, in both builds. So is a fighter, a helper, an explod, a projectile, a hit spark or an afterimage ghost, with its `Trans` controller, its explod's or afterimage's `trans` and `alpha`, or else its frame's own blend, and a lifebar sprite with its frame's. One rule, `game.BlendPasses`, decides it once, in Go; each build only applies it.

```mermaid
flowchart LR
    stagelib["stage library<br/>ResolveBGBlend: mode, src, dst, masked"]
    sprite["game.SpritePasses<br/>trans type and alphas of a Trans, explod or afterimage,<br/>else the frame's blend (FrameTrans)"]
    lifebarlib["lifebar library<br/>Blend: type, src, dst"]
    rule["game.BlendPasses<br/>mode, src, dst: up to two passes<br/>(shade, blend, weight)"]
    native["native: one drawing per pass (matchview, gfx)"]
    snap["frame's scene<br/>one sprite op per pass, one tile-run op per pass of a layer (decision 059)"]
    web["web: match-gl.ts, WebGL2, the native shader"]
    stagelib --> rule
    sprite --> rule
    lifebarlib --> rule
    rule --> native
    rule --> snap --> web
```

## What is decided in Go (`native/internal/game/layerblend.go`, `spriteplace.go`)

With A the sprite pixel's alpha, C its colour, B what is behind it, `s = src/255` and `d = dst/255` (Ikemen GO `src/render.go` `renderWithBlending` and `src/shaders/sprite_lib.frag.glsl` @ 54d4148a; the stage library's `ResolveBGBlend` gives mode, src, dst and the mask):

| Mode | Result | Passes, in order |
|---|---|---|
| none, add | `B*(1-A*(1-d)) + C*A*s` | the sprite black at weight `1-d` (when `d < 1`), then the sprite added at `s` |
| none or add, `s = 1`, `d = 0` | `B*(1-A) + C*A` | one plain pass: the sprite over what is behind it |
| sub | `B*(1-A*(1-d)) - C*A*s` | black at `1-d` (when `d < 1`), then the sprite subtracted at `s` |
| subadd | `B - mean(C)*A*d`, then `+ C*A*s` | the sprite in grey subtracted at `d`, then the sprite added at `s` |

A pass whose weight is 0 is not drawn. Two more steps are Ikemen GO's `alphaToBlend` (`src/anim.go:834-870` @ v1.0.0): a pair that sums to 256 has `dst = 255 - src`, and both alphas are cut to 0..255; `none` has `d = 0` (`render.go:796`). A sprite whose type is empty or `default` takes its frame's blend (`FrameTrans`: `A` is an add of 255 and 255, `A1` of 255 and 128, `AS<s>D<d>` of s and d, a source with no digits being 0 and a destination with none 0 (`SS` and `SAS`: 255), `S` and `SS` a subtraction, `SA` and `SAS` a subtraction then an add); `none` and the other types ignore it. `SpritePasses` draws an add whose pair sums to 255 (so `1-d = s`: `addalpha = 64, 192`) as one plain pass at `s`, the same result as the two, so a sprite with such a pair costs what a plain one does. Each pass is clamped to 0..1 by the framebuffer. The frame's scene carries each pass of each tile as one op (see `appendScene`: the sprite's sheet, group and image, a shade, a blend and a colour whose alpha is the weight), at most two passes a layer.

`masked` false is Ikemen GO's `mask -1`, the default of a normal or parallax layer that has no `mask` key and no `trans`: palette index 0 is drawn opaque in its own colour. The pixels of such a layer come from `spritepx.Unmasked` (the scene's sheet `-4`, which `matchSprites` hands over): every alpha 255, and, for an SFF v1 sheet, the palette's colour 0, which the plain decoding gives as (0, 0, 0, 0).

## Native (`native/internal/gfx`)

`drawLayers` draws each pass of a layer over all its tiles before the next pass, so a layer's tiles stay in one batch of one texture and blend. A fighter's sprite (`matchview.looked`) draws one op per pass in the same way, the black pass a vertex colour of 0 and the sprite's pass tinted by its PalFX; an afterimage ghost multiplies its sprite's pass by its colour and adds its add colour through the shape at the pass's weight. The renderer uses the blend state (`batch.go`: add and subtract are `FUNC_ADD` and `FUNC_REVERSE_SUBTRACT` with `SRC_ALPHA, ONE`); the weight is the vertex colour's alpha, the black pass a vertex colour of 0, and the grey pass is a fifth fragment mode that averages the texture's channels. No GL call or constant was added: both dialect files keep the same names. A stage's PalFX tints the sprite pass (its multiplication on the sprite, its addition through the sprite's shape, blended as the pass is); the black and grey passes are not tinted.

## Web (`src/rendering/match-gl.ts`)

The web paints the same passes with the same shader and blend equations as native (decision 060): a tile-run op is the copies of the layer's trapezoid the view shows, each one quad whose place in the texture the shader works out at every pixel, as Ikemen GO's does (`match-batch.ts`, decision 206), with a shade (sprite, black, grey) and a blend (normal, add, subtract) the core spelled out. Subtraction is `FUNC_REVERSE_SUBTRACT`, the darkening is the black pass drawn normally (`SRC_ALPHA, ONE_MINUS_SRC_ALPHA`); nothing is emulated and nothing is exact only to a level. A layer's PalFX multiplication and addition are the tile's colour and its extra add pass.

## Limits

- A reflection (`Cast.Additive`, `shadow.go`) is still an add or a plain pass at the stage's intensity: Ikemen GO forces its type to add and scales its alphas by the intensity (`anim.go:1835-1845`), which a fighter under `Trans add` with alphas does not get here.
- A storyboard layer's frame blend is an add or nothing at full weight (`storyboardview`), its op having one pass.
- `invertblend` is not read.

- A layer's PalFX does not tint its black and grey passes (both builds).
- A layer drawn unmasked: a 3-plane PCX sprite's key colour comes back black.
- A blended layer's action may change its mask through an `anim` controller: both builds load the sprites its element's own action asks for.
