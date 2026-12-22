---
status: blocked
---
# Web match: AIR frame offsets and stage tiling and scale

## Description
Found by the internal review of item 065 (2026-11-29), pre-existing in the web match drawing (`src/rendering/scene-composition.ts`):
- `buildFighterDrawCommand` ignores the AIR frame's own `x`/`y` offset. Native adds `fr.X` (mirrored when facing left) and `fr.Y` (`drawMatch` in `native/internal/gfx/screens.go`), so any animation frame with an offset is drawn displaced on the web.
- `buildStageElementDrawCommand` draws one unscaled copy of each stage element. Native tiles it (`game.TileRun`) and scales it (`game.ElementScale`) in `drawLayers` (`gfx/screens.go`), so a stage using `tile` or a `scalestart` other than 1 looks wrong on the web.

🔒 MUST: the web draws the match as native does (roadmap decision `045`, game ADR 034).

## Acceptance Criteria
- [ ] A fighter frame with an AIR offset lands where native draws it, facing right and left (test)
- [ ] A tiled stage element fills the view as native's `TileRun` gives, and `scalestart` scales it (test)
- [ ] Prefer the core sending the placement native computes over re-implementing the rules in TypeScript

## Notes
- 2026-11-29 (closing item 060): the stage element's axis is not applied on the web either (`buildStageElementDrawCommand` in `src/rendering/scene-composition.ts` draws it with a zero axis); native applies it. Item 098 proposes the core sending the match as a draw list, which would settle this item too.

## Blocked
Taken over by item 098, which composes the match once for both builds (roadmap decision 053); closed with it.
