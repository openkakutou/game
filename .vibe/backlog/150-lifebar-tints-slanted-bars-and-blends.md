---
status: todo
depends_on: []
---
# The lifebar's tints, slanted bars and blends

## Description
Left by item 132 (measured 2026-12-23, same fights in both programs):
- **Tints:** the lifebar library reads an element's palette effect (`Element.PalFX`), but the draw list has no field for it: the default lifebar's grey power fill and dark counter box are white in the game.
- **Blends:** an animation drawn with `S` or `A1` is drawn plain: MFJ2's empty bars are grey where Ikemen GO draws them black.
- **Slanted bars:** `xshear` is neither read by the library nor drawn (SFZ3).
All three change the draw list both builds share (`core/lifebar.go appendLifebarOp`, the web painter).
🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO, verified against Ikemen GO (roadmap decision 038).

## Acceptance Criteria
- [ ] The default lifebar, MFJ2 and SFZ3 match Ikemen GO's captures on these three points, in both builds
