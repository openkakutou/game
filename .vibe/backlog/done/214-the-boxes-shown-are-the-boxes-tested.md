---
status: done
---
# The Boxes Shown Are the Boxes Tested

## Description
The display of the boxes (`native/internal/matchview/effects.go`) draws those of the animation. Since engine 2.150.0 a character can scale, turn, move or take away its boxes (`TransformClsn`, `OverrideClsn`): the fight follows, the display does not, so it shows a box where nothing hits.

## Acceptance Criteria
- [x] With the boxes shown, `probe-boxes` draws each changed box where Ikemen GO v1.0.0 draws it, turned ones included
- [x] A character that changes no box is drawn as before

## Notes
- The engine gives them: `Context.ClsnEdges`, `SizeBox`, `ClsnSpace` with its `Angle`.
- Checked on 2027-01-01 with `video.sh -boxes` on `probe-boxes`: turned by 35, -35, 80, 90 and 180 degrees, moved and made larger than the screen, each box falls where Ikemen GO v1.0.0 draws it. The size box, which Ikemen GO shows too, is not drawn.
