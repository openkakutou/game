---
date: 2026-12-23
status: accepted
---
# Palette effects reach every sprite, and the layers, priorities and afterimages are in the one drawing order

**Context:** Backlog item 149, with engine v2.95.0 (engine decision 053). Decision 055 left four things undrawn: the colours of explods (Ash XIII's grey "0"), the layers (`layerno`, an explod's `under`), a projectile's own priority, and the afterimages (still drawn just under their fighter). The engine now gives `Context.PalFX`, `Explod.PalFX`/`OwnPal`/`RemapPal`/`PalFXOwner`/`LayerNo`/`Under`, `Helper.OwnPal`/`RemapPal`/`PalFXOwner`, `Projectile.SprPriority`/`LayerNo`, `Context.LayerNo`.

**Decision (colours).**
- `game.TintOf` turns an `evaluator.PalFX` into a `Tint` (hue, invert, desaturation `Gray = 1 - color`, add, mul) with Ikemen GO's numbers (`image.go` `refresh` and `toShader`: sines cut to whole numbers, a cycle time of 2 starting a quarter on). `Match.FighterTint`, `HelperTint`, `ExplodTint` and `ProjectileTint` choose which effect a sprite takes: its own with `ownpal`, else the one of the fighter `PalFXOwner` names (0 is the player's, else the helper with that serial; a helper that is gone gives none), else the stage's AllPalFX. A projectile takes its player's (`char.go:3323`). `ExplodRemap` and `HelperRemap` give `RemapPal` when `ownpal` is set and both numbers are not negative; a common fightfx explod never remaps (`char.go:7441`).
- The native renderer draws a tinted sprite in one pass with a new shader mode that applies the effect in the order of Ikemen GO's sprite shader (`sprite_lib.frag.glsl:139-150`): hue, invert, grey, then **add, then multiply**. The previous code multiplied, then added with a second additive pass; the two differ when a PalFX has both. The same GLSL runs in the OpenGL 3.3 and ES 3 dialects (`Uniform1f` and `Uniform3f` were added to both).
- A remapped sprite is decoded on first use (`Fighter.ResolveSpriteRemapped`: the sheet's palette `(group, item)`, an `.act` for `(1, n)`, left alone when the sheet has no such palette or one of another colour count) and kept for the match.
- `addalpha` keeps the backdrop at the destination weight when the pair is not complementary (`AddAlphaBackdrop`): Ash's gauge frame uses `alpha = 256, 30`, which leaves the stage dark blue through it where one normal pass left it black. A complementary pair stays one pass, so no existing picture moves.

**Decision (order).** `DrawOrder` now reads the layer of each thing (`passOf`): -1 before the stage's elements of layer 0 (`Below` is the part of the stage drawn before it), 0 under the shadows when `under` or `drawunder`, 0, then 1 over the stage's front layer (the fighters, helpers, projectiles and explods of layer 1, `ontop` being one, and the hit sparks). A projectile takes its own priority and layer. Each ghost of an afterimage is a `DrawGhost` of its fighter's pass, at the priority recorded with it, or its fighter's less 2 when that is not lower, less its step (`recAndCue`, `char.go:1747-1773`), added just before its fighter.

**Reason:** the data is the engine's and the rule is Ikemen GO's, read from its source and checked on captures of the real program (Ash XIII's gauge: the "0" zone went from 28.2% to 81.8% equal pixels, the whole gauge from 60.1% to 95.9%).

**Rejected alternatives:** keeping two passes (multiply, then add) for the tint: it cannot do hue, inversion or desaturation, which act before the add; tinting in Go on the pixels (a decoded copy per effect and tick); drawing an afterimage's ghosts from the fighter's draw call (they would stay out of the order).

**Known limits (`shortcut:` in the code):**
- The web draws none of this: its canvas has no palette effect and no explod (item 098). It follows the order for the fighters, helpers and projectiles (the layers are drawn in one list after the stage, as the shadows are).
- A helper's own PalFX stacks with the stage's AllPalFX in Ikemen GO (`stacked`); here the stage's applies only when the sprite has none of its own. `invertblend` is not read, nor the interpolation. A projectile takes its player's PalFX (the engine says neither which helper threw it nor an `ownpal`). A hit spark takes no PalFX. The stage's own `color`, hue and invertall (BGPalFX) are still not drawn.
- A ghost takes its fighter's layer as it is now. The z axis is not in the order.
- The PalFX of a fighter with a `RemapPal` controller of its own is not carried to the explods it makes (Ikemen GO starts an `ownpal` explod from its parent's remap).
