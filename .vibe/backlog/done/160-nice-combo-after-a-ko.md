---
status: done
depends_on: []
---
# The "NICE COMBO" message after a KO never comes

## Description
Ikemen GO shows the lifebar's `[Action]` message "NICE COMBO" (and "PERFECT") a few ticks after the KO that ended a combo; the game never does. The message comes from `data/action.zss` (state -4, the `lifebarAction` controller) and reads the combo counter after the round is over. In the game the counter of the combo is never ended once the KO is decided, so the condition of the message is not met. Cause found (2026-12-24): the engine ends `ComboCount` only when no opponent is in a hit state, and a fighter knocked out stays in the hit state while it lies in state 5150; Ikemen GO's lifebar ends the combo when no opponent is in the combo (not lying at 0 life in 5150), at tick 475 in this case. The game already tracked that (`trackDamage`, `inCombo`) and now zeroes the engine's `ComboCount` with it. The game's own count stays for the lifebar's counter, damage and percent; the engine reporting the hits landed (engine item 096) would remove the duplicate.

Case, with the reference kung fu man (`native/testdata/reference/chars/kfm/kfm.def`, stage `stages/stage0.def`) against himself, `Rounds: 1`, timings start.waittime 30, ctrl.time 50, over.waittime and over.wintime 0, over.time 300, seed 1234:
- player 2 starts with 60 life, player 1 with 3000 power;
- inputs: 300 ticks of nothing, 70 ticks forward, then nine punches (`x` held 3 ticks, released 12), then 100 ticks of nothing; player 1 lands 3 hits and the third decides the round: KO at tick 406 in both programs;
- Ikemen GO shows "NICE COMBO" between ticks 460 and 470; the game shows nothing, and `Match.Messages(0)` stays empty.

🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO, verified against Ikemen GO (roadmap decision 038): record the case in the real program (`ikemen-record`), then compare the `LifebarAction` events.

## Acceptance Criteria
- [x] The combo ends after the KO as Ikemen GO does (done in the game, `TestMatch_ComboCountTriggerEndsWhenTheKnockedOutFighterLies`; the engine's own rule is left to engine item 096)
- [x] The game shows "NICE COMBO" at the tick the real program does on the case above (sliding in at tick 478 in both, none at 474/476), native; the web runs the same code, not filmed
- [x] "PERFECT" shows in both programs on the same recording (default lifebar, tick 474)
