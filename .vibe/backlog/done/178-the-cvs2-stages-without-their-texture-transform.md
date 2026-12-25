---
status: done
depends_on: []
---
# The Capcom vs SNK 2 stages without their texture transform

## Description
Cvs2 Aomori and the three Cvs2 London stages are smeared in Ikemen GO, and were here: every material has a texture transform that throws the image out of its sampler. Ikemen GO reads that transform since 2025-01-12 (931a6f47) only: before, and on the build of August 2024 the Product Owner plays, the stages are clean. The Product Owner wants that look (2026-12-25), an exception to the reference version of Ikemen GO.

## Acceptance Criteria
- [x] The right reading is chosen on pictures beside those of the collection (most likely captures of that build): signs, faces, flags, road lines and number plate readable, not mirrored
- [x] One rule on the file's numbers, in Go, for the native and the web games
- [x] The 28 other 3D stage models of the collection have the same vertices, to the bit
- [x] The exception is recorded (decision 204, which amends 051)

## Notes
- The stage viewer and the stage editor have their own copy of the arithmetic (`ikemenTextureMatrix`, `src/viewer/model-material.ts` in both) and still draw these stages smeared.

## Result (2026-12-25)
Left out, the transform gives those pictures; neither reading of the glTF text does.

## Result (2026-12-25)
v0.74.0.
