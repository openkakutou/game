---
status: done
depends_on: []
---
# The bars of the lifebar cut at the pixel of the window

## Description
Ikemen GO v1.0.0 cuts a life, power, guard or stun bar at a pixel of its window (`calcBarFillRect`, `fightscreen.go:419`). The game asks the `lifebar` library for the same cut on a screen of 320x240, whatever the window: at 1280x720 a bar moves by steps of 3 pixels, where Ikemen GO's moves by 1.

Seen on 2026-12-29 in the film of `kakou-text` drawn by both with the same lifebar: in a 1280x720 window the end of a life bar is up to 2 pixels away. In the 960x720 window of the kept pictures it is 1 pixel away, which `game-trace compare-pictures` lets pass.

`Bar.Clips` of the library already takes the size of the view in pixels. The game's draw list is made once for the native build and the web, which do not know the size of the window there.

## Acceptance Criteria
- [x] The end of the bars is at the same pixel as Ikemen GO v1.0.0's: in the films of `kakou-text`, `kakou-bars`, `kakou-normals` and `kakou-kfm`, whose view is 960x720 pixels (that of a 1280x720 window)
- [x] The web page cuts them at the pixels of its own canvas, 960x720

## Outcome
- `lifebar` v0.31.0 has `View.SetPixels`; the native build gives it the size of the view in its window at each frame, the web that of its canvas (`viewWidth`, `viewHeight` of `startFlow`). The page stretches its canvas with CSS: the cut falls on a pixel of the canvas, not of the screen.
- Measured on every fifth tick of the four films, on a line of the life bars and one of the power bars. Before, the ends were a pixel away in up to one measure out of four. After, what still differs comes, in the cases looked at, from a spark over the bar, the fade in, or the JPEG of the kept films (the same colors once our picture is compressed the same way).
- `Window.Clip` keeps cutting every other window as before: only a number within 1/512 of a whole one becomes that one.
