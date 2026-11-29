---
status: todo
---
# Web gamepad reads the left stick

## Description
Found while closing item 060 (2026-11-29). The web gamepad reads only the d-pad (`src/input/gamepad-input.ts:55-58`); native also reads the left stick with a dead zone (`native/internal/game/pads.go`, `StickThreshold`). A player with a stick-only pad cannot move on the web.

## Acceptance Criteria
- [ ] The left stick moves the fighter and the menu cursor on the web, past the same dead zone as native
- [ ] The dead zone value is written once
