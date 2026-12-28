---
status: todo
depends_on: []
---
# A Tag round with kfm_zss as the second member never starts

## Description
Seen while filming the effect of a Tag change: a Tag side of `kfm` then `kfm_zss` against `kfm` on `stages/stage0.def` (the reference content) stays on "ROUND 1", `RoundState` 1, for 900 ticks and more: the fighters are in state 0 without control and the partner never leaves. With `kfm` as both members the fight starts at tick 208. The released v0.77.0 does the same.

What holds the round is not known: a flag `kfm_zss` asserts, or the engine's end of the intros.

## Acceptance Criteria
- [ ] The cause is known, and whether Ikemen GO v1.0.0 starts that match
- [ ] The fight starts, with a test, unless Ikemen GO holds it too
