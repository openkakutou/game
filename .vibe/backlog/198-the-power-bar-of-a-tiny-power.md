---
status: todo
depends_on: []
---
# The power bar is a pixel too long

## Description
Seen in the film of `kakou-score` (2026-12-29, Ikemen GO v1.0.0 beside the game, its own lifebar, 1280x720). When player 2 has very little power (image 347 to 371), the game draws a line about two pixels wide at the start of the power bar, where v1.0.0 draws nothing. At image 860 the bar ends one pixel further in the game. The power itself is the same at every tick (`kakou-score`, 1219 of 1219). The cause is not looked for yet: probably how the width is rounded.

## Acceptance Criteria
- [ ] The rounding of v1.0.0 is found in its source, and the power bar has its width at a small, a middle and a full power
- [ ] The life bar, drawn the same way, is checked too
