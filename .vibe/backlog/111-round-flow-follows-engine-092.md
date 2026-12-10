---
status: todo
depends_on: []
---
# Round flow follows the engine's Ikemen GO order

## Description
engine#092 (released with the next engine tag after v2.82.0) steps the round clock before the fighters, adds the fight-call hold `round.Timings.CallTime` (Ikemen GO `callfight.time`, default 60, `src/fightscreen.go:3312, 3554`) and changes `round.DefaultTimings` to the nightly fight.def's values (ctrl.time 50, over.time 300, callfight.time 60). The game builds its timings from the lifebar's fight.def without `CallTime` (`native/internal/game/flow.go` matchSetup, `match.go` `Setup.roundTimings`), so after the bump every game match would run with no hold and start the fight 60 ticks before Ikemen GO. Training and any path stepping `engine.Tick` itself must follow the same order.

Found by engine#092's review (2026-12-06).

🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO, verified against Ikemen GO (roadmap decision 038).

## Acceptance Criteria
- [ ] The game bumps the engine past engine#092 and its match flow steps the clock before the fighters (or uses the engine's runners for every path)
- [ ] The lifebar's `[Round]` timings, `callfight.time` included, reach the clock; a lifebar without them takes Ikemen GO's values
- [ ] The game's differential run (item 051's recordings) is re-run and its baselines are raised, not lowered

## Notes
- 2026-12-10: engine v2.84.0 also matches the command modifiers `~` (release, charge) and `>` as Ikemen GO (engine#025); bumping straight to it was tried and only the round-flow tests failed: `Setup.roundTimings` and the flow `[Round]` mapping lack `CallTime`, `countFightTick` reads the round state before the step, and `scriptedInput`-style tests need retiming for the 60-tick call hold. The differential baselines improve (kfm mirror: 147 identical frames, baseline 95) and need recording.
