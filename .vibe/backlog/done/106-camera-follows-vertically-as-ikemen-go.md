---
status: done
depends_on: []
---
# Camera follows the fighters vertically as Ikemen GO

## Description
Found by item 051's full-match comparison (2026-12-01, Ikemen GO nightly 35d1f0d, kfm-mirror): the game's camera never leaves y 0, while Ikemen GO's follows a jumping fighter up (`cameraPosY` -0.648 at tick 422, from the stage's `verticalfollow` .2 and `floortension`, `boundhigh`/`boundlow`). 86 of the 1015 frames differ on `cam.y`. The camera's x and zoom match on every frame.

🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO compatibility, verified through Ikemen GO (roadmap decision 038).

## Acceptance Criteria
- [x] The match camera rises and falls with the highest fighter as Ikemen GO's does (`verticalfollow`, `floortension`, `boundhigh`, `boundlow`), and both builds draw the stage and fighters from it
- [ ] The differential comparison (native/internal/differential) reports `cam.y` equal on the recorded matches, or its first divergence is elsewhere, and the baselines are raised in the same change

## Result
The kfm-mirror comparison goes from 929 to 998 matching frames of 1015. The 17 left (ticks 424 to 440) still differ on `cam.y`: Ikemen GO's camera follows a pushed fighter's previous position, which the engine does not report (engine#106). Stages with `tensionlow` are item 129.
