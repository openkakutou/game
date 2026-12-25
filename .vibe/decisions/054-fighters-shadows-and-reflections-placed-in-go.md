---
date: 2026-12-22
status: accepted
---
# Shadows and reflections of fighters are placed in Go from the stage's sections and drawn under the fighters

**Context:** Backlog item 127. Neither build drew a fighter's shadow or reflection. Ikemen GO builds two lists each frame from `Char.cueDraw` (char.go:13592-13755), `Explod.cueDraw` (char.go:2490-2535) and `Projectile.cueDraw` (char.go:3335-3383), sorts them and draws them with `ShadowList.draw` and `ReflectionList.draw` (anim.go:1632-2202) @ 54d4148a. The stage library v0.32.0 reads `[Shadow]` and `[Reflection]` (`Stage.Shadow`, `Stage.Reflection`, Ikemen GO's defaults included).

**Decision:** `game.Match.Casts` (cgo-free, `shadow.go`) is the one place that decides, for both builds, what is drawn: for each fighter and helper on the field, a reflection and a shadow, each a `Cast` with the sprite (sheet, group, image), where its four texture corners land, a weight, a colour and the blend flags. The native renderer draws the list with two sprite passes (`Window.SpriteShadow`, `Window.SpriteReflection`, existing shaders and blends, no new GL call, so both dialects are the same); the core's snapshot sends it as `casts` and the web lays each sprite on the canvas by an affine transform of those corners (`src/rendering/cast-draw.ts`): nothing is computed in TypeScript. The web draws no helper, so it gets no helper's cast.

**Geometry.** The picture of a cast is the sprite as the fighter is drawn (anchor at the fighter's place plus its draw offset, size, facing, flips, AngleDraw turn), then scaled about that anchor by the stage's `xscale` along x and turned upside down and scaled by `yscale` along y, and moved to the shadow's anchor: x is the fighter's plus the stage's `offset` x; y is the height above the ground (moved by `ydelta`) times `yscale`, downwards (so a jumping fighter's shadow goes down, not up, as in Ikemen GO), plus `size.shadowoffset` and the stage's `offset` y. A negative `yscale` makes the shadow stand up (Training: -0.2).

**Blend.** A shadow is two passes of the sprite's shape, each sprite on its own, so two overlapping shadows darken twice (anim.go:1289-1299): what is behind goes `intensity` of the way to the colour (`B*(1-A*i/255) + C*A*i/255`), then, if the colour is not black, the colour is subtracted (`B - C*A`). Each channel of the colour is first `c * alpha >> 8` (255 gives 254). The intensity is `intensity * alpha >> 8` when alpha is below 255; alpha is 255 less the fighter's Trans destination alpha, then times the fade. A reflection is the sprite drawn through the add class with `src = ref*src/255`, `dst = 255-(255-dst)*ref/255`, which for an ordinary sprite is a plain blend at `intensity/255`; its colours are multiplied by the stage's colour (white leaves them, black blackens) and take the fighter's PalFX. A stage whose `[Reflection]` intensity is 0 (the default) has no reflection at all. A MUGEN 1.1 stage (no `ikemenversion` and `mugenversion = 1.1` or a v2.01 sprite sheet, and no 3D model) draws its shadow black whatever colour it writes (stage.go:1578-1581, `game.Mugen11Stage`); Church Beach writes 256,256,256 and is one.

**Order.** In Ikemen GO the reflections (layerno 0, the default) then the shadows are drawn after the stage's layer 0 and the fighters drawn `under`, before the other fighters and the explods of layer 0, and a reflection with layerno -1 is drawn after the stage's layer -1. Both builds draw them after the stage's back layers and before any fighter, explod or helper.

| Key of `[Shadow]` / `[Reflection]` | Default (shadow / reflection) | What it does | Here |
|---|---|---|---|
| `intensity` | 128 / 0, clamped 0-255 | shadow: darkening weight; reflection: opacity; 0 turns the reflections off | done |
| `color` | 0,0,0 / 255,255,255 | shadow tint (also subtracted when not black); reflection colour multiplier | done (shadow black on a MUGEN 1.1 stage) |
| `xscale`, `yscale` | 1, 0.4 / 1, 1 | scale about the fighter's anchor; the sign of `yscale` turns the picture | done |
| `fade.range` `end,begin` | 0,0 | in stage units times the stage's local scale: full strength from `begin` to the ground, linear to nothing at `end`, not drawn beyond; no fade unless `begin` > `end` | done |
| `offset` `x,y` | 0,0 | moves the image (not multiplied by the stage's local scale by Ikemen GO) | done as Ikemen GO |
| `ydelta` | 1 | how much of the height above the ground moves the image: 0 pins it to the ground | done |
| `layerno` (reflection) | 0, clamped -1 to 0 | -1: drawn after the stage's layer -1, 0: with the shadows | shortcut: drawn as 0 (no stage of the corpus writes -1) |
| `xshear` | 0 | shear of the image | shortcut: not applied |
| `angle`, `xangle`, `yangle`, `projection`, `focallength` | 0, orthographic | added to the fighter's own rotation and projection | shortcut: not applied; the fighter's own AngleDraw turn is |
| `window` `x1,y1,x2,y2` | 0,0,0,0 | clips the image | shortcut: not applied |
| `shader.*` | none | custom shader of the image | shortcut: not applied |
| `reflect` | n/a | documented by MUGEN, read by nothing in Ikemen GO (stage.go:1614) | ignored |

| What casts | Ikemen GO | Here |
|---|---|---|
| Fighter and helper | both, with the character's size (`size.xscale/yscale`, localcoord ratio, AngleDraw scale and angle), `size.shadowoffset` (a helper's own: the Helper controller's, else its player's), the draw offset, `sprpriority`; not when `invisible` or `noshadow` is asserted; none at all when anyone asserts `globalnoshadow`; a shadow's opacity is 255 less the destination alpha of the frame's blend, or of the Trans controller | done |
| Explod | a shadow only when `shadow = r,g,b` is not 0,0,0 (in that colour, a negative one is the stage's; the stage's intensity; alpha 255 less its Trans alpha, or the frame's blend); a reflection with `reflection` > 0, or < 0 with a shadow | done for an explod of the character's own sheet placed in the stage; shortcut: none for a common fightfx explod, a screen one or a `vfacing` one |
| Projectile | `projshadow` (colour, as the explod's), `projreflection` as the explod's; the opacity from the frame's blend | done |
| `ModifyShadow`, `ModifyReflection` | colour, intensity, offset, scales, shear, angles, window, shader, animation, keeptransform per fighter | colour, intensity, offset and scales done (`Context.Shadow`, `Context.Reflection`); shortcut: shear, angles, projection, window, animation, keeptransform and the shader are not applied |
| 3D body of the mannequin | Ikemen GO has none | no shadow (no reference) |
| 3D stage | the model has its own shadow maps (`model.go` shadowMap*, `shaders/shadow.*`), another subject, left out; the fighters' flat shadows are drawn from the stage's `[Shadow]` like any stage |
| Pauses and hit pauses | the lists are rebuilt from the positions each drawn frame, so nothing holds them; a stage's shader clock stops while the stage is paused | same, no shader |
| Hit shake | the fighter and its shadow move together: one unit against its facing on every other tick of its state while its hit shake lasts (char.go:13619-13621) | done, for the sprite, the 3D body, the shadow and the reflection of a fighter; a helper being hit is not shaken |

**What the libraries must give.** `engine`: the Explod controller's `shadow` and `reflection` and the Projectile's `projshadow` and `projreflection` on `Explod` and `Projectile`; `ModifyShadow`, `ModifyReflection` as events with their parameters (or the resulting per-fighter settings); a helper's own `size.shadowoffset`; the frame's `A` blend destination alpha (a shadow's alpha is 255 for a frame with an AIR blend, where Ikemen GO uses 255 less the frame's destination alpha); the fighter's hit shake. `stage`: `[Info]` `mugenversion`, `ikemenversion` and the sprite sheet's version, to tell a MUGEN 1.1 stage (read here by `game.Mugen11Stage`, marked `shortcut:`).

**Reason:** One Go implementation keeps the two builds the same (decision 034) and the web's TypeScript to a transform and a blend. Doing the two passes with the existing shape pass and subtract blend of the stage layers keeps the GL dialects the same (decision 043).

**Known limits:** the shortcuts of the tables; a reflection of a blended frame or a Trans controller (Ikemen GO scales its source and destination alphas by the intensity, anim.go:2000-2020); a reflection of an additive fighter is drawn additively at the reflection's weight, not with the Trans controller's own weights; the web's reflection takes no PalFX (the web draws none).
