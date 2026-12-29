---
status: done
depends_on: []
---
# Drawing gaps the film of Kakou v0.6.0 shows

## Description
Kakou's new moves filmed in Ikemen GO v1.0.0 and here on 2026-12-29. The rules play the same, the pictures differ:
- **The stage's colours:** `BGPalFX` and `AllPalFX` running together combine there (`getSynFx`, image.go:95; `withStacked`, stage.go:744). Here the last one replaces the other: when Kakou's shield bursts, the stage gets lighter instead of darker. A fighter's own `PalFX` combines with `AllPalFX` too.
- **The trail of a leaning fighter:** an image of `AfterImage` keeps the angle of the sprite it copies (`recAfterImg`, char.go:1488). Here it is drawn upright: the trail of the diving kick is on the wrong side.
- **Who is in front:** as the shield takes a blow (tick 499 of the match), the enemy is drawn over Kakou there, under here. Cause: the order the fighters run in is decided at the start of the tick (`CharList.action`, char.go:13376); it was worked out here from the end of it.

🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO compatibility, verified against Ikemen GO v1.0.0.

## Acceptance Criteria
- [x] The film of the match shows the same pictures on both sides for the first three points

## Result
- Film of 2026-12-29 against v1.0.0, frame by frame: the three points show the same pictures, the drone's shot leans as there. What still differs is the dust on the ground, our own common effects (item 193).
- Left as it is: Ikemen GO also tints the black strips beside a 4:3 fight in a wide window. They are outside the picture of the match, and the web has none.
- The 3D version and `RemapPal`: item 195.
