---
date: 2026-12-09
status: accepted
---
# 3D characters: posed once in Go, skinned by each build's own GPU code

**Context:** Backlog item 027 (roadmap decision 028): a match may show an OpenKakutou 3D character (`.def` `model` key, `Pose3D` frames, `character` v0.29.1), natively and on the web. Something must read the `.glb`, sample its clips at the frame's tick, and draw the skinned mesh next to the 2D sprites.

**Decision:**
- **One pose sampler, in Go.** `native/internal/model3d` (cgo-free, standard library only) reads the `.glb`, checks it against the asset budget (20 000 triangles, 64 joints, 4 textures of at most 1024 px, written in `character`'s 3D spec), and samples a clip into skin matrices with no allocation per call. `game.Match.BodyOf` gives each fighter's body: its frame's owner's model posed at the frame's tick, a sprite, or the placeholder (missing model, unknown clip). Both builds take their matrices from it, so the pose rules exist once, like the animation frame resolver (decision 036).
- **The web skins, it does not pose.** The core sends the mesh once per sheet and, each frame, the placement and skin matrices of a 3D fighter as one `Float32Array` (decision 032's binary path, never JSON). `src/rendering/model-painter.ts` draws it with raw WebGL2 on an off-screen canvas copied into the match canvas at the fighter's place in the draw order (since decision 202: on the match's own context).
- **Natively, a second GL program.** `native/internal/gfx/body.go` adds a skinned-mesh program next to the sprite program (in both GL dialects). The sprite batch is flushed before a body, the depth buffer is cleared and enabled only around it, and the batch state is restored after. Meshes and textures are uploaded once per model.
- **Same look in both builds:** colour = material base colour of the palette slot × vertex colour × texture, one light from the camera side and an ambient term (values in both shaders), no culling, orthographic projection in view pixels.
- **Clsn debug overlay** (native): Ctrl+C toggles the Clsn1/Clsn2 boxes as Ikemen GO's debug hotkey does; the hidden `-clsn` flag starts with them shown for captures.

**Reason:** Posing once in Go keeps the two builds equal by construction, and the per-frame cost is bounded by the budget (64 joints × 12 floats). Raw WebGL2 needs no dependency and does exactly what the native shader does. A separate program keeps the sprite path byte-identical for MUGEN/Ikemen GO characters.

**Rejected alternatives:**
- *Pose in TypeScript with three.js on the web* (as `character-editor` does): a second implementation of the pose rules with nothing to catch drift, plus a large dependency.
- *Override three.js bone matrices with the Go ones:* works against three.js's own animation system and breaks on its upgrades.
- *The web fetches the `.glb` itself:* the web would decide alone whether a model is readable, and the fetch bypasses the files the core's loader probes (decision 037).
- *One shader program for sprites and bodies:* skinning needs vertex attributes and uniforms the sprite batch does not have; branching in one program would slow every sprite.
