---
status: done
depends_on: []
---
# The camera zooms as Ikemen GO's does

## Description
The game never zooms: its camera is always at scale 1. Ikemen GO zooms out when the fighters part, and in when they are close, within the stage's `zoomout` and `zoomin` (src/camera.go:340-625 @ 54d4148a), and its `ZoomActive` setting is on by default (src/resources/defaultConfig.ini:127). In the 58 stage files of the `ikemen-quick-versus` collection, `zoomout` is not 1 in 41 and `zoomin` in 18 (counted on 2026-12-22).
14 of them also write `tensionlow`, which makes Ikemen GO keep the fighters between `tensionhigh` and `tensionlow` of the screen's top and bottom by zooming, instead of following by `verticalfollow` (src/stage.go:1442-1445, src/camera.go:413, 508-543); all 14 have a `zoomout`. The stage library reads every key since v0.23.0.
The zoom changes the fight, not only the picture: a wider view lets the fighters stand further apart.
🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO, verified against Ikemen GO (roadmap decision 038).

## Acceptance Criteria
- [x] On recordings of Ikemen GO on real stages (one that only zooms out, one with `zoomin`, one with `tensionlow`), the camera's x, y and zoom are Ikemen GO's on every frame, or each difference left is explained
- [x] Both builds draw the stage, the fighters, and everything that stands on the stage at that zoom, checked on captures next to Ikemen GO's; the lifebar and the screens do not zoom
- [x] The screen edges the fighters meet are Ikemen GO's at that zoom
- [x] A stage without zoom plays and looks as before

## Result
Three matches recorded in Ikemen GO on stages written for the tests (zoom out only, `zoomin`, `tensionlow`) are in native/testdata/differential; four real stages were recorded without being committed. The zoom is Ikemen GO's on every frame of the committed ones. What is left:
- 87 to 126 frames of 1424 where the camera is up to 1.2 units off in x and 4.7 in y, while the fighters push each other: the engine does not report it (engine#106).
- An explod placed from a screen edge lands off its place while zoomed: the engine has no camera scale (engine#107).
- Crimson Chapel zooms in up to 0.004 slower on about fifteen frames; no cause found.
- `startzoom` and a written `tension = 0`: item 130.
- The quarter rounding of the camera's x without zoom rests on Ikemen GO's source alone (src/system.go:2957): no recording moves the camera there.
