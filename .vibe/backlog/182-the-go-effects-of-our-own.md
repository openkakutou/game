---
status: todo
depends_on: []
---
# The GO effects of our own, and on the web

## Description
The common states name some effects with `GO` before their number: the one drawn over a fighter that a Tag change brings in (`common/tag.zss:55-71`; actions 5300 to 5308, 5400 to 5402, 5410 and 5600 to 5608 in Ikemen GO v1.0.0). The game draws them when the folder has `common/gofx/gofx.def`, or when the lifebar names a file of that prefix (`game.LoadGoFx`). OpenKakutou ships none, so a player who adds nothing sees no number over the fighter that comes in.

Ikemen GO's `data/gofx` is not to be copied here before its licence is known to allow it. `tools/common-assets` already makes the fightfx of our own.

The web mounts only `common/fightfx.air` and `.sff` (`src/effects/mount.ts`), so it never draws them. The sounds of the prefix (`gofx.snd`) are read by neither build.

## Acceptance Criteria
- [ ] `common/gofx/` holds effects of our own for the numbers the common states name, made by `tools/common-assets`
- [ ] A Tag change shows the number over the fighter that comes in, natively and on the web
