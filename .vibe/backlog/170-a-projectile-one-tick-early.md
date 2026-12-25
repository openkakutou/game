---
status: todo
---
# A projectile one tick early, and the home side

## Description
Sailor Jupiter's projectile shows at tick 351 where a picture of the real program has it at 352; two runs of the real program number their ticks one apart, so nothing was changed. A run that writes the number of projectiles and takes the picture in the same tick settles it.
Engine 2.108 reads the home side (`HomeSide`): Ikemen GO has player 2 at home in arcade, free battle, survival, team co-op and time attack, player 1 in versus, training, versus co-op and watch (main.lua:2145, 2403, 2668, 2703, 2728, 2753). Some characters turn their own AI on by it.

## Acceptance Criteria
- [ ] The tick a projectile is first seen is the real program's, on two characters
- [ ] Each mode gives the engine its home side
