---
status: todo
depends_on: []
---
# Flaky 3D match visual test

## Description
The visual regression test "two 3D characters stand on the floor facing each other" (`tests/visual/model.visual.spec.ts:75`, snapshot `match-3d-chromium-linux.png`) failed on two different commits with unchanged code on 2026-12-11 (about 4136 pixels, ratio 0.01, different), and passed when the job was re-run each time (runs 48677923180 and 48726481928). A CI gate that fails at random gets re-run by habit and stops protecting the 3D rendering.

## Acceptance Criteria
- [ ] The cause of the variation is found (software WebGL timing, animation frame, readback) and stated with its evidence
- [ ] The test passes 20 runs in a row in CI conditions without loosening it beyond what the cause justifies

## Notes
Found while publishing game v0.49.4 and the character v0.29.3 bump.
