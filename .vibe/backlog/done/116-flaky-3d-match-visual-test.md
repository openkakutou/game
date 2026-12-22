---
status: done
depends_on: []
---
# Flaky 3D match visual test

## Description
The visual regression test "two 3D characters stand on the floor facing each other" (`tests/visual/model.visual.spec.ts:75`, snapshot `match-3d-chromium-linux.png`) failed on two different commits with unchanged code on 2026-12-11 (about 4136 pixels, ratio 0.01, different), and passed when the job was re-run each time (runs 48677923180 and 48726481928). A CI gate that fails at random gets re-run by habit and stops protecting the 3D rendering.

## Acceptance Criteria
- [x] The cause of the variation is found (software WebGL timing, animation frame, readback) and stated with its evidence
- [x] The test passes 20 runs in a row in CI conditions without loosening it beyond what the cause justifies

## Notes
Found while publishing game v0.49.4 and the character v0.29.3 bump.
- 2026-12-22: cause. The game draws a frame asynchronously, asks for the next one when done, and catches up at most 5 ticks per frame. The test advanced Playwright's clock by 100 ms at once, so a slow frame lost ticks and the match was captured at another tick. Proof: with every animation frame asked for 20 ms late, the old test differs by 39 % of the pixels, and the new one passes all 6 screens (20 ms and 60 ms late). Pausing the clock alone still failed 3 of 120 runs. The new test plays one frame at a time (`tests/visual/frames.ts`); 20 runs of the whole suite in CI's image: 120 passed, no baseline changed, no tolerance loosened.
