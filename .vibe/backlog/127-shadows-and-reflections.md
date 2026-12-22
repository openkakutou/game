---
status: todo
depends_on: [098]
---
# Shadows and reflections of the fighters

## Description
Neither build draws the fighters' shadows or reflections (found by item 106; no code draws them in native/internal/gfx or src/rendering). Ikemen GO draws both from the stage's `[Shadow]` and `[Reflection]` sections.
🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO, verified against Ikemen GO (roadmap decision 038).

## Acceptance Criteria
- [ ] Fighters, helpers and explods cast the shadow and reflection the stage asks for, as in Ikemen GO, in both builds
- [ ] Checked on captures of a real stage next to Ikemen GO's
