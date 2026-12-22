---
status: todo
depends_on: []
---
# Flaky undecodable menu sound test on macOS

## Description
`TestUpdate_ASoundFileThatCannotBeDecodedIsWarnedOnceAndSkipped` (`native/internal/audio/menu_test.go:209`) failed once on the macOS job of CI's Native workflow (run 50964491734, 2026-12-22, game v0.55.0): "warnings = [], want exactly one naming sounds/confirm.ogg". The same commit passed when the job was run again, and the diff did not touch the audio. The cause is not identified. A check that fails at random gets run again by habit and stops protecting.

## Acceptance Criteria
- [ ] The cause is found and stated with its evidence (the player or the test)
- [ ] The test passes 20 runs in a row on the macOS runner
