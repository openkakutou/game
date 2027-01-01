---
status: todo
---
# The Win Icon Reads the Kind of Win the Engine Gives

## Description
Whether a win is perfect or clutch is worked out twice: by the engine for its triggers (`roundRecord`, decision 087 of the engine) and by the game for the win icon (`noteSideWinKind`, `everyLife`, `native/internal/game/wins.go`). Nothing warns when one changes without the other, and they already differed once.

## Acceptance Criteria
- [ ] The win icon shows the kind the engine gives; the game no longer compares the lives
- [ ] The recorded matches that show win icons stay the same

## Notes
Found on 2027-01-01 by the review of engine item 152. The engine does not export the kind yet.
