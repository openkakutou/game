---
date: 2026-12-21
status: accepted
---
# A TrueType storyboard text's perspective is that of Ikemen GO at 1280x720

**Context:** Backlog item 123. Ikemen GO draws a TrueType text with a focal length that is not scaled (DrawTtf passes it as is to `transformTextQuad`, font.go:811/819, render.go:495-539 @ 54d4148a), so it is in pixels of the screen (`sys.scrrect`), while a bitmap text's and a sprite's focal length is times the height scale (font.go:756, anim.go:1192). The perspective of a turned TrueType text therefore depends on the window's height. Ikemen GO's default game resolution is 1280x720 (src/resources/defaultConfig.ini:214-220), and the comparison tools run both games at it (`native/differential/record/ikemen.sh`, `docs/fidelity-videos.md`).

**Decision:** A TrueType storyboard text's focal length is in pixels of a 720 high screen, whatever the window. At that height Ikemen GO's game space is 240 high and a game pixel is 3 screen pixels; a game pixel is `localScale` view pixels, `localScale` being the storyboard's v/320 (`Anim.localScale`, anim.go:2447-2457; `localScale` in storyboard.go), v the localcoord width clamped to 4:3 (the inverse of `TextSprite.localScale`, 320/v, font.go:934-938). The draw list therefore carries `focallength * localScale * 240 / 720` view pixels, i.e. `focallength * v / 960` (320x240: times 1/3; 640x480: times 2/3; 320x480: times 1/3, v being 320). It is computed once in Go (`addText`, `referenceScreenHeight`, `gameHeight`), for both builds. A bitmap text's stays times the local scale.

**Reason:** The result is Ikemen GO's at its default resolution, which is what the project compares against (MUGEN/Ikemen GO compatibility is a must). The draw list is built once for both builds (ADRs 042, 046) and the simulation does not depend on the window (ADR 031).

**Rejected alternatives:** following the player's actual window size (the draw list would differ per window, and the core does not know it); keeping the focal length in view pixels (right only when the window is as high as the localcoord, 3 times too weak for a 320x240 storyboard at 720).
