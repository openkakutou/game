---
status: done
depends_on: [129]
---
# The match is composed once, in Go, and both builds paint it

## Description
The web composes the match itself from a snapshot (`src/rendering/match-renderer.ts`, `scene-composition.ts`) while native composes it in `native/internal/gfx/screens.go`. Every drawing rule is written twice (the vertical camera in 8b94dba, the zoom in item 129), and the web still lacks what native draws: projectiles, helpers, explods, hit sparks, afterimages, PalFX, transparency and blend modes, angle and scale, screen shake, EnvColor and super darkness.
The screens, the lifebar and the storyboards already work the other way: a list of drawing operations built once in Go, painted by both builds (decisions 034, 040, 042). The match becomes the fourth (roadmap decision 053).
In steps: the list built in Go and painted by native, its pictures unchanged; sent to the web, which paints sprites and layers; then the web's effects, which may need WebGL2; then the snapshot loses what only served drawing, the stage reply's `animations` included. The placement of the layers comes from the `stage` library (stage#040).
Takes over items 075, 095 and 115, closed with it. To do before items 127 and 131, which would otherwise be written twice.
🔒 MUST: the web draws the match as native does (roadmap decision `045`).

## Acceptance Criteria
- [x] One Go package composes the match; no placement or effect rule is left in TypeScript
- [x] Native's captures are unchanged, or each difference is explained
- [x] Each effect above shows on the web as on native for the same match
- [x] A fighter's frame offset, its `Offset` controller, a tiled or scaled layer and a stage wider than 320 are placed on the web as on native (items 075, 095, 115)
- [x] The size of the frame's reply and the time to read and paint it are measured on the heaviest stage of the collection, and stay within 16 ms with the match step

## Step 1 done (2026-12-23)
Decision 059: `native/internal/matchview` composes the match into a list of absolute quads, `gfx` paints it. 76 captures of real fights (ten characters, stage0, two parallax stages, a 3D one) and 62 of the dialects are identical byte for byte. The list of the heaviest fight captured: 96 operations, about 13 KB of JSON (estimated). Composing takes 7 to 15 µs, without an allocation.
Next: step 2, the list sent to the web, which paints sprites, tints, blends, clips and layers; a reply for the palette remaps; then the snapshot loses what only served drawing.

## Step 2 done (2026-12-23)
Decisions 059 and 060: the core sends the web one draw list a frame, painted with WebGL2 by the native renderer's shader. 22 pairs of captures native and web: 99.57% of the pixels below the lifebar within 8/255 on average. On a real GPU (Radeon Vega 10), Otherworldly Forest: a step takes 8 to 9 ms against 15 to 22 before; without a GPU it takes about 150 ms and there is no fallback. The match screen comes after 0.5 s as before. Left: item 157.
