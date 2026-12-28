---
status: done
depends_on: []
---
# The darkness of a super, the size of the shared effects and the length of a trail

## Description
Seen on the films of Kakou beside Ikemen GO v1.0.0 (2026-12-28), the states being identical on every tick: only the stage went dark during a SuperPause; the effects of `fightfx` were drawn four times too small for a character of 1280 wide; the afterimages of a hit ended early.

## Acceptance Criteria
- [x] During a SuperPause all is darkened but the one that asked for it and what belongs to it, on the same frames as Ikemen GO v1.0.0, natively and on the web
- [x] The common effects keep their own size in any space
- [x] The last tick of a hit pause is not in the trail
