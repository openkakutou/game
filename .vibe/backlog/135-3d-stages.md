---
status: todo
depends_on: [134]
---
# 3D stages are drawn

## Description
A stage made of a 3D model (`[BGdef] model`, `[Model]`) shows a plain backdrop: the game never draws the model. 32 of the 58 stage files of the `ikemen-quick-versus` collection are such stages and have no 2D layer at all (counted on 2026-12-22), Crimson Chapel, Permafrost, Rainy Moon and the Marvel vs Capcom 2 ones among them. Roadmap decision 014 committed to these stages for the library, the viewer and the editor; the game was never given an item.
The stage library reads their settings, `stage-viewer-web` draws them with three.js, and the game already draws skinned 3D characters in both builds (decision 044, native/internal/model3d, gfx/body.go, src/rendering/model-painter.ts).
A scoping note comes first: what these 32 models use (animations, transparency, lights, environment maps, texture sizes), what Ikemen GO's renderer does with it (src/render*.go, src/stage.go, src/glTF*), and the steps: a first one that shows the 32 stages with their textures and the camera's movement and zoom, then the light and the rest.
🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO, verified against Ikemen GO (roadmap decision 038).

## Acceptance Criteria
- [ ] The 32 stages show their model, placed and moving with the camera as in Ikemen GO, in both builds, on captures next to Ikemen GO's
- [ ] A frame stays within 16 ms on the reference machine for the heaviest of them, and the loading time is measured
- [ ] What is not drawn as in Ikemen GO is listed
