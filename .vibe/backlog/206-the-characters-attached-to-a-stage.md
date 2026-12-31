---
status: todo
depends_on: []
---
# The characters attached to a stage

## Description
In Ikemen GO v1.0.0 a stage names up to four characters of its own, `attachedchar`, `attachedchar2`… (`src/stage.go:1073-1093`), loaded with the match beside the fighters (`src/system.go:6133`, `MaxAttachedChar`, `system.go:30`). They are how a stage answers the fight, a pillar that breaks when a fighter is thrown at it.

What they change the stage with is done (decision 210, engine item 135). Nothing reads `attachedchar`: not the stage library, the engine, nor the game.

One such character was found on 2026-12-31 in the user's collections (`interactivestageChar.zss`, SEGA vs CAPCOM); no `.def` that could be read there names one, a few folders being closed to reading. Besides what is done it uses the `TransformClsn` controller, a shader and `RemapPal`.

## Acceptance Criteria
- [ ] A stage of this repository has one of our characters attached; it breaks a part of the background when a fighter is thrown at it, and widens the arena
- [ ] The match is recorded on Ikemen GO v1.0.0, and its values and pictures are the same
