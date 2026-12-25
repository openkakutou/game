---
date: 2026-12-25
status: accepted
---
# A 3D stage computes and uploads only what moves, and the web draws 3D bodies on the match's context

**Context:** Item 139. In Chromium on a real GPU (AMD Vega 10) the heavy 3D stages (cvs2aomori, Permafrost, Face the Surging Waves) played at 17 to 19 frames a second. Two readings of that figure were wrong:

- `core.frame` was not heavy because of the stage. For one tick it costs the same thread time on cvs2aomori as on a 2D stage with the same fighter (C18: 6.0 and 5.9 ms on the loaded machine; Kung Fu Man: 2.6 ms). It read 23 to 30 ms because a late frame plays several ticks at once (up to 5, `game.Ticks`): the time the picture took came back as ticks to catch up.
- What the stage did cost was `stageFrame`, 7.8 ms a tick on cvs2aomori: 1347 animation channels, each looking its key up from the first one among up to 3750, and 4090 node matrices multiplied and copied whole, moved or not.

**Decision:**

```mermaid
flowchart LR
    ticks["steps of the stage's clock"] --> clocks["clocks\n(one per duration and loop count)"]
    clocks --> lines["timelines\n(one key search per clock and list of keys)"]
    lines --> channels["channels\n(skipped while they hold one value)"]
    channels --> dirty["nodes whose transform changed"]
    dirty --> movers["matrices of those nodes,\ntheir descendants and joints"]
    movers --> rows["rows of the matrix texture\nthat changed"]
    rows --> native["native: gfx/stage3d.go"]
    rows --> web["web: stage-painter.ts"]
```

- **The playing is prepared at load** (`model3d/stageplay.go`). Animations of the same duration and loop count share a clock (cvs2aomori: 1159 animations, 11 clocks); channels on the same clock and keys share one binary search (11 for 988 channels). A channel that holds one value is written at the first step only. Of two channels on one property only the last is kept: it is the one Ikemen GO's order leaves. A node nothing is drawn with, nor with a descendant of, is not played.
- **Only what moved is computed**: a matrix is written again when the node's own transform changed or its parent's matrix did. A channel between two equal keys gives the key's value, not the interpolation's rounding of it, which counted as a move.
- **Only the rows that changed are uploaded** (`Stage.Rows`), by both renderers. The web's `stageFrame` gives the same object and arrays at every frame; a frame copies numbers into them.
- **The web's 3D bodies are drawn on the match's own context** (`model-painter.ts`), before the match's picture starts, each on a multisampled buffer then a texture, and only in the rectangle the posed joints can reach (`body-rect.ts`). They were drawn on a canvas of their own, copied to the match's context at every body: with a software renderer those copies took most of a frame.

**Verified:** on the 31 `.glb` files of the collection, 556 ticks each (the first 400, then one in 37 up to 6000, then going back), every matrix something is drawn with and every vertex is bit for bit what the former computation gives.

**Rejected:**

- *A profile-guided build of `core.wasm`* (`-pgo`): the core's frame 3 to 13 % slower in Node on C18 (three alternated runs), and the file 3 % larger.
- *The matrices of the moving nodes put first in the texture*, to upload fewer rows: only cvs2aomori has more than 4 rows (14 of 16 change), and the upload is under 1 ms of its frame.
- *A lower resolution where there is no GPU*: it changes the picture; left to a decision of its own.
