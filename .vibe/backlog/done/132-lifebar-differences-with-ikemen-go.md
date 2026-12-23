---
status: done
depends_on: []
---
# The default lifebar next to Ikemen GO's

## Description
Seen on 2026-12-22 on side-by-side captures with Ikemen GO's own `data/fight.def` (item 129): the left portrait is empty and the right one shows a tiny face in a corner, where Ikemen GO fills both boxes; the power level counters are missing; the timer's digits are larger; and the game logs that `font8 "ikemen1/fonts/Pixel.def"` is not loaded. The causes are not known.
🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO, verified against Ikemen GO (roadmap decision 038).

## Acceptance Criteria
- [x] Each difference reported is explained, and gone on the same capture; what is left (tints, slanted bars, blends) is item 150

## Result (2026-12-23)
Causes: the portrait was multiplied by the lifebar's scale; the power counter and value texts were not drawn; the font file's name differs by its case; the timer's `counterN.` texts were not read (lifebar v0.11.0); `levelbars` and `scalefill` were ignored. Lifebar rows of the same Kung Fu Man fight in both programs, pixels within 8/255: 85% before, 96% after (ticks 430 and 540). On two lifebars of the collection: MFJ2 75% to 80%, SFZ3 98% unchanged. The captures are of the native build; the web build draws from the same code and was checked by its own tests only.
