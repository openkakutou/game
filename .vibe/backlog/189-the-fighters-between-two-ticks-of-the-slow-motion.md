---
status: todo
depends_on: []
---
# The fighters drawn between two ticks of the slow motion

## Description
In the slow motion of a KO a tick takes up to four frames. Ikemen GO v1.0.0 draws the fighters, projectiles and explods at a part of their movement on each (`interPos`, `char.go:12431-12446`), so they glide; the game draws them at the end of the tick on every frame, so they move by jumps, while the camera already moves on every frame (engine v2.116.0, `TickConfig.Shown`).
🔒 MUST: Ikemen GO v1.0.0 is the reference (roadmap decision 056).

## Acceptance Criteria
- [ ] On each frame of a slowed tick, what moves is drawn where Ikemen GO v1.0.0 draws it, compared with its pictures
- [ ] The web and native builds do the same
