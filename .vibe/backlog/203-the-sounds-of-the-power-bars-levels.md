---
status: todo
depends_on: []
---
# The sounds of the power bar's levels

## Description
Found while doing item 199 (2026-12-30). In Ikemen GO v1.0.0 the power bar plays a sound of the lifebar when the fighter reaches a level (fightscreen.go:1015-1034), silent while `nobardisplay` or `nopowerbardisplay` is asserted. The lifebar library reads these sounds (`LevelSnd`); the game plays none. Found by reading, not played in Ikemen GO.

## Acceptance Criteria
- [ ] Reaching a level of power plays the lifebar's sound, in both builds, as v1.0.0 does
- [ ] It is silent under `nobardisplay` and `nopowerbardisplay`
