---
status: done
depends_on: []
---
# The side-by-side video shows the common effects and the second palette

## Description
`native/differential/video/video.sh` films the game with `testdata/reference/common`, which holds only `common1.cns` and `common1.cns.zss`. The game then has no `fightfx.air` and no `action.zss`: its half shows no hit spark and no "First attack". The replay it plays names no palette, so both fighters wear the first one, where Ikemen GO gives the second colour to player 2 of a mirror match.
Seen on Kakou against Kakou (2026-12-28, 836 ticks, states identical on every tick). With the files of `common/` added under those of the reference and `"palettes":[1]` and `[2]` in the replay, the game's half showed the sparks, "First attack" and the blue fighter: the game itself is right, only the video is wrong.

## Acceptance Criteria
- [x] The game's half shows the hit sparks and the announcements of a hit
- [x] Each fighter wears the palette Ikemen GO gives it in the same match
- [x] The match filmed is still the one compared tick by tick

## Result (2026-12-28)
`video.sh` puts the files of `common/` under those of the reference, and the replay names palettes 1 and 2. Seen on the films of Kakou: the sparks, the announcements and the blue fighter are there, the states identical on every tick.
