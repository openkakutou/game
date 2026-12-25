---
date: 2026-12-25
status: accepted
---
# The Capcom vs SNK 2 stages are drawn without their texture transform, as Ikemen GO did until January 2025

**Context:** Every material of `cvs2aomori.glb`, `cvs2london.glb` and `cvs2london2.glb` (Violin Ken; 1601, 1029 and 1272 materials, four stage files) carries one and the same `KHR_texture_transform`: a rotation of 90 degrees, a scale of (1, -1), an offset of 0 (within 1e-7). Ikemen GO applies it (src/model.go:1518-1530 @ 54d4148a, and since the commit that brought the extension, 931a6f47, 2025-01-12): (u, v) becomes (-v, -u), the whole image falls out of 0..1, and the clamped samplers smear its border over the stage. Decision 051 copied that.

**These stages were played without it.** Ikemen GO before 931a6f47 does not read the extension, so it draws them clean; since then it smears them. The Product Owner plays them on a build of 2024-08-19 (57735f54, `.engine/Ikemen_GO` of the reference collection) and never saw them smeared. That very build, run on 2026-12-25 on a copy of the stages, draws London, London 2 and Aomori with readable signs and faces. The pictures beside the stages (`cvs2aomori.png`, `cvs2london.png`, 1280x720) are most likely captures of that same build: 37 folders of the collection have one of that kind, and the collection has the script that takes them. They were first taken for the author's own pictures, which nothing says.

The Product Owner decided on 2026-12-25 that these stages keep the look they were meant to have. It is an exception to the reference (Ikemen GO @ 54d4148a), and what Ikemen GO itself showed until 931a6f47.

**Evidence:** the native game drew the stages with four readings of the transform, the camera held near that of the picture beside the stage, and each was scaled and moved onto that picture (at 320x180, one alignment for the four, found on the last row; correlation of the colours, 1 is equal):

| Reading | (u, v) becomes | cvs2london2 | cvs2aomori |
|---|---|---|---|
| Ikemen GO's | (-v, -u) | 0.18 | 0.02 |
| the GLSL listing of the glTF text (the sine's sign flipped) | (v, u) | 0.14 | 0.45 |
| without the rotation | (u, -v) | 0.17 | 0.11 |
| **the transform left out** | (u, v) | **0.90** | **0.82** |

Only the last one has the sign "SINCE 1914", the plate "JK 716", the flags, the road lines and the lanterns' faces, readable and not mirrored; what is left is at least the moving parts (the bus, the lanterns) and a camera that is only near the picture's. `cvs2london.png` shows the model of `cvs2london2.glb`; `cvs2london.glb` has no picture of its own, but the same transform and the same signs, readable by the same reading.

**Decision:**
- A `KHR_texture_transform` that is a quarter turn with the T axis mirrored and no offset (each number within 1e-4) is left out: the texture coordinates stay as the file has them (`onlySwapsAxes`, `native/internal/model3d/stage.go`). The rule reads the file's numbers, never its name, and is the same for every model.
- Any other transform is applied as before (`textureTransform`), which is Ikemen GO's arithmetic. It is also the glTF one: it gives the coordinates of the extension text's own example (the lower left quadrant turned clockwise), and is what the Khronos sample renderer does. The GLSL listing in the same text turns the other way, a known mistake (KhronosGroup/glTF issue 1563).
- It is done once, in `ParseStage`, so the native and the web games draw the same.

**This amends decision 051**, whose note said that the look meant is Ikemen GO's matrix with the sine's sign flipped, and that Ikemen GO turns the other way than the glTF text: both were wrong.

**Consequences:** of the 31 `.glb` stage models of the collection, the 28 others have no texture transform and their vertices are equal to the bit before and after. A stage whose images really are stored with their axes swapped, and that writes this very transform to undo it, would be right in Ikemen GO and wrong here; none is known.

**When to reopen:** such a stage turns up, or Ikemen GO changes its reading.

**Rejected alternatives:** the glTF text's rule for these files (neither of its two readings gives the picture); leaving out every texture transform (a tiling or an atlas offset, which Ikemen GO draws, would be lost); leaving out every transform with a rotation (breaks more than the evidence asks for); a list of the four names (a renamed copy would be smeared again).
