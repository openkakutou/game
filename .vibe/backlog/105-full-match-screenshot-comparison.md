---
status: todo
depends_on: [102]
---
# Full-match screenshot comparison against Ikemen GO

## Description
Split out of item 051 (2026-12-01), which compares the match's state every frame. On the same recorded match (native/testdata/differential), take screenshots at regular intervals and on key events (hit, round end) in Ikemen GO and in the game, at the same internal resolution and scaling with filtering off, and compare them with a per-pixel tolerance; a failing comparison saves both images and their difference.

Two facts found while framing 051 (Ikemen GO source) must be settled first:
- `screenshot()` captures the window on a later rendered frame, and Ikemen GO skips rendering when a frame is late (software OpenGL in Docker is slow): a screenshot is not tied to its tick unless frame skipping is avoided.
- The game's own screenshots are wall-clock driven (`-frames N -capture`): they must be taken at a given simulation tick.

Item 102 (native frame flips and blank frames) would show up in every comparison: it goes first.

🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO compatibility, verified through Ikemen GO (roadmap decision 038).

## Acceptance Criteria
- [ ] Screenshot comparison reports differing frames with the two images and their difference
- [ ] Each screenshot is tied to its simulation tick on both sides
- [ ] Runs in CI on recorded reference screenshots
