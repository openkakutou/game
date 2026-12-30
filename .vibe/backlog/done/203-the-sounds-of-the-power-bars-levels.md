---
status: done
depends_on: []
---
# The sounds of the power bar's levels

## Description
Found while doing item 199 (2026-12-30). In Ikemen GO v1.0.0 the power bar plays a sound of the lifebar when the fighter reaches a level (fightscreen.go:1015-1034), silent while `nobardisplay` or `nopowerbardisplay` is asserted. The lifebar library reads these sounds (`LevelSnd`); the game plays none. Found by reading, not played in Ikemen GO.

## Acceptance Criteria
- [x] Reaching a level of power plays the lifebar's sound, in both builds, as v1.0.0 does
- [x] It is silent under `nobardisplay` and `nopowerbardisplay`

## Outcome
- `PowerBar.LevelSound` of `lifebar` chooses the sound, `LevelSounds` of `internal/game` follows the power of each fighter.
- Two matches recorded on Ikemen GO v1.0.0, `kakou-levels` and `kakou-levels-hidden`: with its own sound files, 20 and 15 windows compared, none apart.
- These sounds are of 24 bits, which `snd` refused: v0.9.0 reads them.
- The power a blow gives sounds a tick earlier than in Ikemen GO, whose bars step before it looks for hits.
