---
status: todo
depends_on: []
---
# The "NICE COMBO" message after a KO never comes

## Description
Ikemen GO shows the lifebar's `[Action]` message "NICE COMBO" (and "PERFECT") a few ticks after the KO that ended a combo; the game never does. The message comes from `data/action.zss` (state -4, the `lifebarAction` controller) and reads the combo counter after the round is over. In the game the counter of the combo is never ended once the KO is decided, so the condition of the message is not met. This is the engine's: `ComboCount` and the `IkSys_Combo` value the common script reads (`../engine`), not the lifebar's or the game's.

Case, with the reference kung fu man (`native/testdata/reference/chars/kfm/kfm.def`, stage `stages/stage0.def`) against himself, `Rounds: 1`, timings start.waittime 30, ctrl.time 50, over.waittime and over.wintime 0, over.time 300, seed 1234:
- player 2 starts with 60 life, player 1 with 3000 power;
- inputs: 300 ticks of nothing, 70 ticks forward, then nine punches (`x` held 3 ticks, released 12), then 100 ticks of nothing; player 1 lands 3 hits and the third decides the round: KO at tick 406 in both programs;
- Ikemen GO shows "NICE COMBO" between ticks 460 and 470; the game shows nothing, and `Match.Messages(0)` stays empty.

🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO, verified against Ikemen GO (roadmap decision 038): record the case in the real program (`ikemen-record`), then compare the `LifebarAction` events.

## Acceptance Criteria
- [ ] The engine ends the combo after the KO as Ikemen GO does, with a test from the case above (engine side)
- [ ] The game shows "NICE COMBO" at the tick the real program does, native and web, on the case above
- [ ] "PERFECT" after a round won without a hit is checked with the same recording
