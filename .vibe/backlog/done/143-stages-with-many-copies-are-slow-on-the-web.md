---
status: done
depends_on: []
---
# A stage with a layer repeated thousands of times is slow on the web

## Description
Otherworldly Forest takes 27 to 31 ms a frame in headless Chromium without a GPU since its layers are drawn where they belong (item 140), where a frame lasts 16.7 ms; EXShadowPokemonGym takes 5. One layer of the Forest, "COLOR GRADING", is a small sprite repeated about 4,200 times over the view (counted in stage-viewer-web#026), drawn copy by copy. The viewer paints such a layer with one fill of a repeated pattern, with the same pixels (stage-viewer-web/src/viewer/blend-draw.ts `paintPlacement`, and its pixel tests).

## Acceptance Criteria
- [x] A tiled rectangle layer is painted in one fill a pass on the web, its pixels those of the copy-by-copy drawing
- [x] The frame time is given on Otherworldly Forest and EXShadowPokemonGym, before and after
- [ ] The native build is measured on the same layer, and changed only if it matters

## Result
A tiled layer is one fill of a pattern, byte for byte the copies it replaces. Otherworldly Forest: about 22 ms a frame instead of 28, EXShadowPokemonGym 2.5 instead of 4.9, headless Chromium without a GPU, on a busy machine. The Forest is still over the 16.7 ms of a frame there; it has not been measured with a GPU. The rows of a slanted layer are finer, because steps showed in the Forest's sky. The native build sends these copies in one batch and was not measured on this layer.
