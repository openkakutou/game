---
status: done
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
- [x] The sine is fixed in `stage`, released and taken; South Station is equal at tick 265
- [x] The gondola's fighters stand on its floor as in Ikemen GO at the three ticks
- [x] The interpolations and the coloured shadow are settled, each with a picture of the real program

## Settled (2026-12-27, against Ikemen GO v1.0.0)
All four points, on pictures of 46 stages at the same three ticks (decision 206):
- the tick: the library's state at a tick is now what Ikemen GO draws at it (stage decision 023), for the animations and the controllers as well as the sine;
- the ground of `zoffsetlink`: `Stage.GroundOffset`, in the view's ground line;
- the interpolations: `ResolveBGFrame` and `ResolveBGBlend`, a turned layer drawn as one sprite a copy;
- the coloured shadow: its colour counts at its weight twice, as in Ikemen GO.
Also settled there: the floors in perspective and the slant (`xshear`) of a shadow or a reflection.

## Result (2026-12-27)
Released in game v0.76.0 with stage v0.42.0.
