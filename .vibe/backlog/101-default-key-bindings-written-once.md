---
status: todo
---
# Default key bindings written once

## Description
Found while closing item 060 (2026-11-29). The default keyboard bindings are written in `src/input/key-bindings.ts:42-74,85-92` and in `native/internal/game/controls.go:45-54` (whose comment says they are "the web build's"), with nothing failing when one changes without the other.

## Acceptance Criteria
- [ ] The web reads its default bindings from the core, or a test fails when the two lists differ
