---
status: todo
depends_on: [141]
---
# The Blends Still Drawn Another Way

## Description
Two drawings of a match do not use the rule of decision 213 yet:
1. The reflection of a sprite that is mixed is drawn added or plain, at the stage's intensity, where v1.0.0 scales the alphas of the sprite (anim.go:1835-1845).
2. The layers of a storyboard are added or plain: the alphas of a frame (`AS128D128`) and its subtractions are not read (`native/internal/storyboardview/view.go`).

## Acceptance Criteria
- [ ] The reflection of a sprite drawn with `sub`, and with `addalpha` 128,128, has the pixels worked out from v1.0.0's formulas
- [ ] A storyboard layer whose frame says `AS128D128` or `S` is mixed with `BlendPasses`
- [ ] The kept pictures do not change, or each change is explained

## Notes
Left out of item 141 on 2026-12-31. The slope of our reflections stays ours (decision 206).
