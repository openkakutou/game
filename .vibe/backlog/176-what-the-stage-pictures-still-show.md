---
status: todo
depends_on: []
---
# What the stage pictures of item 175 still show next to Ikemen GO

## Description
Eleven real stages were compared with the real program at ticks 265, 445 and 785 (item 175). Where the camera has not moved the backgrounds are often equal pixel for pixel; these differences are left:
- **A layer's sine is one tick early** (`stage`, `bgctrl_resolve.go` `sine`): Ikemen GO works the offset out before it counts the tick (src/stage.go:56-72 @ 54d4148a), the library after. RBFF South Station, whose layers shake every four ticks, differs by 305,940 pixels at tick 265; with the sine read a tick later in a copy of the library, by 0.
- **The fighters do not follow the element of `zoffsetlink`**: Ikemen GO adds that element's offset to the camera's (src/stage.go:2097-2100, src/camera.go:218-226). In the KOF96 gondola ride the fighters stand a few pixels off while the floor sways.
- **`Interpolate Blend` and `Interpolate Angle` of a stage's action** are not applied: the sky of DBCV Fantasy Ruins does not darken.
- **A shadow with a colour** (92,92,92 on SMStage) is a little lighter than there.

🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO, verified against Ikemen GO (roadmap decision 038).

## Acceptance Criteria
- [ ] The sine is fixed in `stage`, released and taken; South Station is equal at tick 265
- [ ] The gondola's fighters stand on its floor as in Ikemen GO at the three ticks
- [ ] The interpolations and the coloured shadow are settled, each with a picture of the real program
