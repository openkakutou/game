---
status: done
---
# Native draws AIR frame flips and blank frames as the web and Ikemen GO do

## Description
Found by the review of item 060 (2026-11-29), pre-existing. The core now picks one frame for both builds (game ADR 036), but the two builds still draw it differently:
- Native mirrors a fighter only by its facing (`drawMatch`, `drawGhosts` and `blit` in `native/internal/gfx/screens.go`) and ignores the frame's own `H`/`V`/`HV` flip; the web XORs the frame flip with the facing (`resolveSpriteFlip` in `src/rendering/scene-composition.ts`, decision 004 point 4).
- The web's `resolveSpriteFlip` only knows the exact tokens `H`, `V` and `HV`; the `.air` parser keeps the token as written, so the `VH` spelling is drawn unflipped.
- A blank frame (negative group or image: "show nothing") falls into native's placeholder body in `drawMatch`, while the web draws nothing (glossary: a blank `.air` frame gets no placeholder).

🔒 MUST: as Ikemen GO draws them (roadmap decision `038`); both builds the same (roadmap decision `045`).

## Acceptance Criteria
- [x] Native applies the frame's horizontal flip XOR facing, and its vertical flip, for fighters, afterimages and explods, from one helper in the cgo-free core (test)
- [x] `VH` flips both ways on both builds (test)
- [x] A blank frame draws nothing on native, no placeholder (test)
