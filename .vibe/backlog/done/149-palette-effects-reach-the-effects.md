---
status: done
depends_on: []
---
# Palette effects reach the effects, colour and inversion included

## Description
A PalFX with `color` or `invertall` is not drawn (native/internal/game/palfx.go), and no explod is tinted: Ash's gauge shows an orange "0" where Ikemen GO shows a grey one (game#147). Afterimages are still drawn just under their fighter instead of in the common order (priority of the fighter less 2). Needs engine#121.
🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO, verified against Ikemen GO (roadmap decision 038).

## Acceptance Criteria
- [x] Ash's gauge is Ikemen GO's in both OpenGL dialects (the web draws no explod: item 098)
- [x] A PalFX with `color`, one with `invertall`, and an explod with `ownpal = 1` match the real program on captures

## Result (2026-12-23)
Decision 058, engine v2.95.0. Pixels equal to the real program: Ash's "0" 28% before, 82% after (93% within 16/255); his whole gauge 60% then 96%; a fighter under `invertall` 80% then 100%, under `color = 64` 73% then 90% (the rest is not explained). Saiki's gauge is empty at no power since engine v2.95.0. What is left is item 152.
