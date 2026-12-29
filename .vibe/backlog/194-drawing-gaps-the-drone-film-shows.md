---
status: todo
depends_on: []
---
# Drawing gaps the film of Kakou v0.6.0 shows

## Description
Kakou's new moves filmed in Ikemen GO v1.0.0 and here on 2026-12-29. The rules play the same, the pictures differ:
- **The stage's colours:** `BGPalFX` and `AllPalFX` running together combine there (`getSynFx`, image.go:95; `withStacked`, stage.go:744). Here the last one replaces the other: when Kakou's shield bursts, the stage gets lighter instead of darker. A fighter's own `PalFX` combines with `AllPalFX` too.
- **The trail of a leaning fighter:** an image of `AfterImage` keeps the angle of the sprite it copies (`recAfterImg`, char.go:1488). Here it is drawn upright: the trail of the diving kick is on the wrong side.
- **Who is in front:** as the shield takes a blow (tick 499 of the match), the enemy is drawn over Kakou there, under here. Cause not found yet.
- **The model of a 3D character ignores `RemapPal`:** no reference in Ikemen GO; the 2D version is the model to follow.

🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO compatibility, verified against Ikemen GO v1.0.0.

## Acceptance Criteria
- [ ] The film of the match shows the same pictures on both sides for the first three points
- [ ] The 3D version takes the colours of the palette RemapPal names
