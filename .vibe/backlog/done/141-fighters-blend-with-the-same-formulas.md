---
status: done
depends_on: [134]
---
# The fighters' sprites blend with the same formulas as the layers

## Description
`game.SpriteBlend` draws `addalpha` as an ordinary transparency of `alpha[0]/255` and ignores the second factor. Ikemen GO darkens what is behind by the second and adds the sprite by the first (docs/blended-layers.md). Ranma's effects (CFJ_Ranma.cns:619-622, `alpha = 256,256`) are a full addition and look like a plain sprite here. Item 134 decides the layers' blend with the right formulas (`LayerBlendOf`).
🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO, verified against Ikemen GO (roadmap decision 038).

## Acceptance Criteria
- [x] Fighters, helpers, explods and projectiles blend with Ikemen GO's formulas, tested on pixels worked out by hand

## Notes
Done on 2026-12-31 with decision 213. At tick 780 of `probe-named-seen` the picture became v1.0.0's (8 of the 8 kept). What is left is item 210.
