---
status: done
depends_on: []
---
# Match Uses the Engine Round Runner

## Description
The engine's differential comparison against Ikemen GO (engine#036) replays a round through an engine-owned round runner, with the engine's default combo window. The runner covers:
- the round start;
- inputs ignored while the round waits;
- the round progress handed to each tick;
- the first decided result;
- the clock events (fight start, poses, round over).

game's `Match` (native/internal/game/match.go `reset`, `Step`, `stepClock`, `DefaultComboWindow`) still restates the same sequence by hand. When one of the two changes, the frames the differential run checks against Ikemen GO stop being the frames the game plays.

Make `Match` drive its rounds through the engine's runner and use the engine's combo window. Camera, training, KO slow motion and the effects stay on the game side.

🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO compatibility, verified through Ikemen GO (roadmap decision 038).

## Acceptance Criteria
- [x] `Match` uses the engine's round runner and combo window, and no longer restates their sequence
- [x] The native and web matches play as before (existing tests green, intro, fight and round end checked in game)

## Notes
Needs the engine release that ships engine#036, the first one exporting the runner. Found by the review of engine#036 (2026-12-01).

## Done
2026-12-01: Match drives non-training rounds through engine.RoundRunner (engine v2.80.0, which added the last tick result and a typed side error for it) and engine.DefaultComboWindow; training keeps its clock-less path; Setup.Seed starts round 1 and carries on. Round N is set on the runner after creation (the runner has no round parameter), guarded by a test. Found during review: 104 (pre-existing).
