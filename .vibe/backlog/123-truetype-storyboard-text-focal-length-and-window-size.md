---
status: todo
depends_on: []
---
# TrueType storyboard text focal length and the window size

## Description
Ikemen GO passes a TrueType text's `focallength` raw to `transformTextQuad` (src/render.go:539, src/font.go:811/819 @ 54d4148a), whose corners are in window pixels (render.go:495-509), so the perspective strength of a TrueType storyboard text depends on Ikemen GO's window size; sprite layers and bitmap text scale it by `heightScale` (anim.go:1192, font.go:756). The game passes the TrueType value raw in the storyboard's view pixels (native/internal/game/storyboard_text.go `addText`), which matches Ikemen GO only when the window height equals the storyboard's localcoord height. Which window size is the reference is not settled. Found by the review of item 119 (2026-12-18). Only visible on a turned TrueType text with a projection; no corpus storyboard uses one.
🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO compatibility, verified through Ikemen GO (roadmap decision 038).

## Acceptance Criteria
- [ ] The reference window size is decided and recorded, and a TrueType text's perspective matches Ikemen GO at that size, in both builds
