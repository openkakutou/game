---
status: done
depends_on: []
---
# The Capcom vs SNK 2 stages as their author drew them

## Description
Cvs2 Aomori and the three Cvs2 London stages are smeared in Ikemen GO, and were here: every material has a texture transform that throws the image out of its sampler. The Product Owner wants the look of the author's own pictures (2026-12-25), a deliberate exception to the compatibility with Ikemen GO.

## Acceptance Criteria
- [x] The right reading is chosen on pictures beside the author's: signs, faces, flags, road lines and number plate readable, not mirrored
- [x] One rule on the file's numbers, in Go, for the native and the web games
- [x] The 28 other 3D stage models of the collection have the same vertices, to the bit
- [x] The exception is recorded (decision 204, which amends 051)

## Notes
- The stage viewer and the stage editor have their own copy of the arithmetic (`ikemenTextureMatrix`, `src/viewer/model-material.ts` in both) and still draw these stages smeared.

## Result (2026-12-25)
Left out, the transform gives the author's picture; neither reading of the glTF text does.
