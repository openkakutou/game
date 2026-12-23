---
date: 2026-12-23
status: accepted
---
# The lifebar of a match is composed by the lifebar library; the game fills its state and paints its list

**Context:** Item 153. The game kept a copy of the lifebar's composer (`native/internal/lifebarview`) next to the library's `view` package (lifebar 0.12.0, decision 006), which the lifebar viewer and editor use. Two copies had to be kept alike by hand, and the copy knew nothing of the tints, slants, blends and shifted bars of the library 0.13.0 and 0.14.0.

**Decision:**
- `lifebarview` is gone. `native/internal/lifebarhud` keeps what depends on the match: `Fill` sets a `view.State` from the flow (the bars of each side and their team, the clock, the round, the wins, the combo counters, the calls with the announcer's pacing, the winners' names), `LoadFace` the portraits, `WinnerNames`. `game.HUDLifebar` holds the files the library loaded (`Resources`, from `lifebar.LoadFiles`) instead of its own fonts. `bmfont` keeps what the storyboards read; the single-scale `Layout` of the lifebar left it.
- The core calls `view.View.Draw` and sends the web `view.List.AppendJSON` (the codes 6 to 10 are new: tint, blend, shift, and a slant ends a sprite or glyph).
- Native: `gfx/lifebar.go` paints the list through the match painter's batches: `shadePalFX` for a tint, the blend modes for a blend, a slanted quad for a shear. A blend is the passes `game.LifebarBlendPasses` gives, the formula of a stage layer's blend (`LayerBlendOf`), so a lifebar sprite and a stage sprite are drawn alike.
- Web: the list does not go through `match-gl.ts`. Its textures are the match's, keyed by sheet, group, image and remap, and uploaded by `matchSprites()`; the lifebar's sheet, glyphs and faces live in their own caches, the lifebar draws without a match (setup screens, the appearance sample) and over the screens' canvas. Carrying them into the match's scene would add a second kind of texture and a scene without a match. So `lifebar-painter.ts` stays a canvas 2D painter and gains the effects with the arithmetic of the lifebar viewer's painter (a slant is one transform, a tint a recoloured copy, an add the `lighter` operation, a subtract an inversion around it).
- The combo's slide takes the `fnt_scale` factor, as the library does (its decision 007).

**Not done:** the guard, stun and red life bars show only when the state says `Gauge.On` or `RedLifeOn`; engine 2.100.0 gives no guard points, dizzy points or red life, so the state never says it. Messages (`view.State.Messages`) come with the engine's `LifebarAction` events: `game.LifebarMessage` converts one.
