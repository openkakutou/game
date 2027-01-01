---
status: todo
---
# The Boxes Shown Are the Boxes Tested

## Description
The display of the boxes (`native/internal/matchview/effects.go`) draws those of the animation. Since engine 2.150.0 a character can scale, turn, move or take away its boxes (`TransformClsn`, `OverrideClsn`): the fight follows, the display does not, so it shows a box where nothing hits.

## Acceptance Criteria
- [ ] With the boxes shown, `probe-boxes` draws each changed box where Ikemen GO v1.0.0 draws it, turned ones included
- [ ] A character that changes no box is drawn as before

## Notes
- The engine gives them: `Context.ClsnEdges`, `SizeBox`, `ClsnSpace` with its `Angle`.
