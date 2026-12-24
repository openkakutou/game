---
date: 2026-12-24
status: accepted
---
# The web draws a 3D stage with its own painter from the model the core poses

**Context:** Item 136, the web's half of the native 3D stages (item 135). The `.glb` files of the 32 stages weigh 602 MB together (the largest, 64 MB); the native renderer draws them with `gfx/stage3d.go` from `model3d.Stage`, which Go poses each tick (node matrices, morph targets) and whose camera Go computes.

**Decision:**
- The model is read by the same Go code in both builds. The web's core reads only the geometry (`model3d.ParseStageGeometry`: the images are not decoded, each texture says where its encoded bytes are in the file), and the browser decodes the images with `createImageBitmap` (premultiplied, off the main thread, halved until they fit `MAX_TEXTURE_SIZE` as the native painter halves them). The file is fetched when the match is prepared, from the candidates the core names (`modelFiles` of `loadStage`, as for the sheet and the music), never with the list of stages; the page mounts it for the core, which parses it and forgets the file; the page keeps the bytes only while the images are decoded.
- Each frame the core gives what changed (`stageFrame`): the camera's matrix (`StageView.Matrix`), the node and joint matrices when they moved, the vertex runs the morph targets rewrote, the stage's PalFX. The page never poses a model.
- The painter (`rendering/stage-painter.ts`) is the native one on the match's own WebGL2 context (the context now has a depth buffer): the shaders are the core's strings (`model3d.StageVertexShader`, `StageFragmentShader`), the groups, blends, depth clear and matrix texture are `stage3d.go`'s. The scene's `STAGE_MODEL` op places it among the 2D layers (`match-batch.ts` keeps its place; `match-gl.ts` draws it there, then restores the sprite batch's state).
- The match is not shown until the model is there (`MatchRenderer.isPreparing`): the loading bar stays full while the file is fetched.
- Freed with the match: the painter's buffers, textures and matrix texture (`clearSprites`), the images (closed once uploaded), the core's model and its buffers (`releaseMatch`).
