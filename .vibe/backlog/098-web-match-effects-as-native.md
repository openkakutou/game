---
status: todo
---
# Web draws the match effects native draws

## Description
Found while closing item 060 (2026-11-29). Native draws projectiles, helpers, explods, hit sparks, afterimages, PalFX, transparency and blend modes, angle and scale, screen shake, EnvColor and super darkness (`drawMatch`, `drawGhosts`, `drawSparks`, `drawProjectiles` and `drawExplods` in `native/internal/gfx/screens.go`). The web draws none of them and the core snapshot does not send them. Item 024 tracks projectiles, sparks and shake ("Left: the web build"); the rest is tracked nowhere.

Prefer the core sending the match as a draw list built by the same Go code native draws from (like the screens, game ADR 034), over re-implementing each effect in TypeScript; that would also settle items 075 and 095.

🔒 MUST: the web draws the match as native does (roadmap decision `045`).

## Acceptance Criteria
- [ ] Each effect above shows on the web as on native for the same match (tests on the data the core sends)
- [ ] No placement or effect rule is written in TypeScript

## Notes
- 2026-11-29: the stage reply (`loadStage`, `native/internal/core/drawing.go`) still carries every stage action (`animations`), which the web no longer reads since each animated layer's sprite comes in the snapshot's `layers`; drop it with this item or on its own.
