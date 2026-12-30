---
status: todo
depends_on: []
---
# What is left of the palette effects next to Ikemen GO

## Description
Left by item 149 (decision 058, "Known limits"):
- the web draws no PalFX at all, on fighters either (its explods are item 098);
- `invertblend` and the interpolation are not read; a subtractive sprite stacks with AllPalFX as the others do; a ghost takes only its add and mul;
- the `color`, `hue` and `invertall` of the stage (BGPalFX, AllPalFX) are not drawn on a 3D stage's model, and a BGPalFX with an `id` or an `index` is on the whole stage;
- a projectile takes its player's PalFX, never its helper's; a hit spark takes none;
- the ghosts of an afterimage and the reflections still multiply, then add, where Ikemen GO adds first;
- 10% of a fighter's pixels differ under `color = 64`, cause unknown; RemapPal and the place of the afterimages were not compared with the real program.
🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO, verified against Ikemen GO (roadmap decision 038).

## Acceptance Criteria
- [ ] The web tints its fighters, helpers and projectiles as the native build does
- [ ] Each other point matches a capture of the real program, or is recorded as a divergence
