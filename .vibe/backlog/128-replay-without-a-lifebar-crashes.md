---
status: todo
depends_on: []
---
# Playing a replay without a lifebar crashes

## Description
`openkakutou -replay FILE -shots DIR` without `-fight` stops with "index out of range [0]" at `Flow.Setup` (native/internal/game/flow.go:541), called by `drawBuiltInBars` (reported by item 106's captures, in v0.55.1 as well). These are the hidden options of the comparison videos.

## Acceptance Criteria
- [ ] The same command draws the match with the built-in bars, with a test
