---
status: todo
depends_on: []
---
# A normal or parallax stage element plays its action as Ikemen GO

## Description
Ikemen GO plays the `actionno` animation of a parallax element, and of a normal element with no `spriteno` (src/stage.go:312-323 @ 54d4148a). The native game's stage layer drawing shows the still `spriteno` of every normal or parallax element and ignores its action, so such an element is drawn as a still sprite (often 0,0) instead of animating. Found by the review of `stage` item 027 (2026-12-14); how often real stages use it is not checked yet.

🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO compatibility; Ikemen GO is the reference.

## Acceptance Criteria
- [ ] A parallax element with an action, and a normal element with an action and no sprite, animate in a match as in Ikemen GO (cited)
- [ ] A normal element with a sprite stays still
