---
status: todo
depends_on: []
---
# The bars of the lifebar cut at the pixel of the window

## Description
Ikemen GO v1.0.0 cuts a life, power, guard or stun bar at a pixel of its window (`calcBarFillRect`, `fightscreen.go:419`). The game asks the `lifebar` library for the same cut on a screen of 320x240, whatever the window: at 1280x720 a bar moves by steps of 3 pixels, where Ikemen GO's moves by 1.

Seen on 2026-12-29 in the film of `kakou-text` drawn by both with the same lifebar: in a 1280x720 window the end of a life bar is up to 2 pixels away. In the 960x720 window of the kept pictures it is 1 pixel away, which `game-trace compare-pictures` lets pass.

`Bar.Clips` of the library already takes the size of the view in pixels. The game's draw list is made once for the native build and the web, which do not know the size of the window there.

## Acceptance Criteria
- [ ] At 1280x720, the end of the bars is at the same pixel as Ikemen GO v1.0.0's in the film of `kakou-text`
- [ ] The web page cuts them at its own pixels too, whatever the size of the window
