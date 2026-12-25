---
status: done
depends_on: []
---
# The lighter engine

## Description
Engine v2.110.0 plays the same matches for less processor time: the triggers of a character are compiled once instead of searched by name at each tick. In WebAssembly a tick of Mai (XIII) against herself took 17.5 ms, more than the 16 ms a frame has.

## Acceptance Criteria
- [x] The game takes v2.110.0; its tests pass unchanged and replays keep their format
- [x] The 628 control matches are those of v2.109.0, every one

## Result (2026-12-25)
v0.73.0. The 628 control matches are those of v2.109.0, every one.
