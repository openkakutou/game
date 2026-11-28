---
date: 2026-11-28
status: accepted
---
# The web reads its drawing data from the core; animated layers come in the tick

**Context:** Item 067 removes the `character` and `stage` WASM builds from the web, which still used them for roster/stage names, fighter animations, sprite metadata and sounds, stage layers, and sprite pixels.

**Decision:** The core (`core.wasm`) loads characters and stages from the mounted content with the same libraries and loader as the match (`character.LoadFS`, `game.LoadStage`), and resolves sprite pixels by mounted sheet name, returned to JavaScript as a `Uint8Array` (the one exception to "every reply is a JSON string"). The sprite an animated stage element shows is not asked separately: each tick's state carries it, computed by `game.LayerSprite` at `Match.Ticks()`, the same as native. The web keeps its own scene composition rules (native framing is item 075). Content is mounted at discovery time, so discovery and the match read the same files.

**Reason:** One Go build pinned by `native/go.mod` for every web dependency (item 060). Putting layer sprites in the tick removes a per-frame JSON round trip that only recomputed what `game.LayerSprite` already does.

**Checked against the old builds:** before removing them, the old `character` v0.10.0 and `stage` v0.13.0 WASM were compared with the core on the test fixtures. Sprite pixels (599 sprites), character animations, sprite metadata and sounds were identical. Two stage differences remain, both `stage` 0.18 fixes toward Ikemen GO that native already plays: an element without `delta` now scrolls with the camera (delta 1,1) instead of staying fixed, and an animation whose last frame has time -1 holds that frame instead of its first. A stage without `localcoord` now reports 320x240 instead of 0x0.

**Rejected alternatives:** Porting `resolveAnimationFrames` as a separate call (a second API that duplicates `LayerSprite`, and a JSON encode of every animation block each frame). Memoizing loaded fighters and stages by `.def` name (a cache and its invalidation, whose only gain — one palette rule — shows only once `.act` files reach the web, which no item plans).
