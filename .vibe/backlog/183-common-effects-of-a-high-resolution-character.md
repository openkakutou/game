---
status: todo
depends_on: []
---
# The size of the common effects of a high resolution character

## Description
Found by reading, not seen on a picture yet. The game draws a hit spark and an explod of the common fightfx at the ratio of their character's localcoord: half size for a character 640 wide (`matchview.drawExplod`, `matchview.drawSpark`, decision 055, written from an earlier version of Ikemen GO). In v1.0.0 the ratio is taken out: `animSpriteSetup` multiplies the animation of a common effect by `localcoord / 320` (`char.go:7397-7414`) and `Explod.cueDraw` draws it at `320 / localcoord` (`char.go:2200-2212`), so its size does not depend on the character. The effects of the prefix GO are drawn so already.

The size also depends there on `fx.scale` and the localcoord of the fightfx (`fightscreen.go:75-82`), that of the lifebar.

## Acceptance Criteria
- [ ] The same blow by a character 320 wide and one 640 wide is filmed in Ikemen GO v1.0.0, and the size of both sparks measured
- [ ] The game draws them at that size, with a test
