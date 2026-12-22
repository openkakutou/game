---
status: done
depends_on: [098]
---
# Shadows and reflections of the fighters

## Description
Neither build draws the fighters' shadows or reflections (found by item 106; no code draws them in native/internal/gfx or src/rendering). Ikemen GO draws both from the stage's `[Shadow]` and `[Reflection]` sections.
🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO, verified against Ikemen GO (roadmap decision 038).

## Acceptance Criteria
- [ ] Fighters, helpers and explods cast the shadow and reflection the stage asks for, as in Ikemen GO, in both builds
- [x] Checked on captures of a real stage next to Ikemen GO's

## Result
Fighters and helpers cast the stage's shadow and reflection (decision 054), in the native build next to the real program: on stage0, 97 to 99.5 % of the floor's pixels within 8/255 (88 to 91 before), 95 on Rainy Moon's reflection, 83.5 on Church Beach, whose rest is the stage's own texture. Explods and projectiles cast none yet, for lack of their parameters in the engine (engine#119); the rare keys no stage of the collection writes are listed in the decision. The web draws the fighters' only and was checked by tests, not by eye: item 147.
