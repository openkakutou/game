---
status: done
depends_on: [134]
---
# Stage layers are where Ikemen GO draws them

## Description
Now that the blended layers no longer hide the match (item 134), stills next to Ikemen GO of 2026-12-22 show layers in the wrong place, in the native build:
- JB Jungle: the background is drawn much lower, and the herbs in front of the fighters are missing, below the screen.
- XX'GARAGE'XX: the same, the cars and the floor are out of the screen.
- Otherworldly Forest: the trees repeat up the sky like a mosaic and two pale rectangles stand near the fighters.
Church Beach is right. The causes are not known: the first two have layers with a `delta` above 1, the third parallax layers and tiles (item 131).
On the web, real stages are drawn in the lower right quarter of the view only: the sprite's axis is not applied (src/rendering/scene-composition.ts, item 095, taken over by item 098).
The placement is to be written once, in the stage library (stage#040), from Ikemen GO's lines (src/stage.go:570-760, src/anim.go @ 54d4148a), and used by both builds and the viewer.
🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO, verified against Ikemen GO (roadmap decision 038).

## Acceptance Criteria
- [x] Each cause is known, with its line in Ikemen GO
- [x] The 26 stages without a 3D model look like Ikemen GO's on stills, still, moved and zoomed, or each difference is explained
- [x] The web shows a real stage over its whole view

## Result
The stage library places the layers in both builds (decision 052). Causes: `hires`, a single `tile` value, `xscale`/`yscale`, parallax layers (stage#040), and in the native build a pixel falling exactly between two texels (a tie bias, as Ikemen GO's). Native, 26 stages: 90.6 to 100 % of the pixels within 8/255 on stills; the web compared by eye and by strips with the native build. Speed on the web: item 143.
