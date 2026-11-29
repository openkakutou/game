---
status: todo
---
# Web match: AIR frame offsets and stage tiling and scale

## Description
Found by the internal review of item 065 (2026-11-29), pre-existing in the web match drawing (`src/rendering/scene-composition.ts`):
- `buildFighterDrawCommand` ignores the AIR frame's own `x`/`y` offset. Native adds `fr.X` (mirrored when facing left) and `fr.Y` (`native/internal/gfx/screens.go:697-698`), so any animation frame with an offset is drawn displaced on the web.
- `buildStageElementDrawCommand` draws one unscaled copy of each stage element. Native tiles it (`game.TileRun`) and scales it (`game.ElementScale`) in `drawLayers` (`gfx/screens.go:590-604`), so a stage using `tile` or a `scalestart` other than 1 looks wrong on the web.

🔒 MUST: the web draws the match as native does (roadmap decision `045`, game ADR 034).

## Acceptance Criteria
- [ ] A fighter frame with an AIR offset lands where native draws it, facing right and left (test)
- [ ] A tiled stage element fills the view as native's `TileRun` gives, and `scalestart` scales it (test)
- [ ] Prefer the core sending the placement native computes over re-implementing the rules in TypeScript
