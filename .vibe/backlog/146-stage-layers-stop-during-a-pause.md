---
status: todo
depends_on: []
---
# The stage's 2D layers stop during a pause

## Description
Ikemen GO freezes the whole stage while a Pause or a SuperPause runs, unless its `pausebg` is 0 (src/stage.go:2034-2066 @ 54d4148a). The 3D models follow `Match.StageTicks`, which does; the 2D layers and their controllers follow `Match.Ticks`, which goes on. `pausebg` is not modelled by the engine.
🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO, verified against Ikemen GO (roadmap decision 038).

## Acceptance Criteria
- [ ] The layers, their animations and controllers stop and go on with the model, in both builds, a capture during a super pause matching Ikemen GO's
- [ ] `pausebg = 0` keeps the stage moving
