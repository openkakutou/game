---
status: in_progress
depends_on: [023, 024, 051]
---
# Record and replay matches

## Description
Roadmap decision `050`: Ikemen GO records matches and plays them back (`external/script/main.lua:2420` at the reference commit). Record both players' inputs frame by frame with the random seed (the same replay format the differential tests use, `engine` 036 and this repo's 051), and add a replay entry that plays a saved match again.

## Acceptance Criteria
- [ ] Every match can be saved as a replay file
- [ ] Playing a replay gives the same match, frame for frame
- [ ] Replays are listed and played from a menu, on native and web
