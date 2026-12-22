---
status: todo
depends_on: []
---
# Palette effects reach the effects, colour and inversion included

## Description
A PalFX with `color` or `invertall` is not drawn (native/internal/game/palfx.go), and no explod is tinted: Ash's gauge shows an orange "0" where Ikemen GO shows a grey one (game#147). Afterimages are still drawn just under their fighter instead of in the common order (priority of the fighter less 2). Needs engine#121.
🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO, verified against Ikemen GO (roadmap decision 038).

## Acceptance Criteria
- [ ] Ash's gauge is Ikemen GO's in both builds and both OpenGL dialects
- [ ] A PalFX with `color`, one with `invertall`, and an explod with `ownpal = 1` match the real program on captures
