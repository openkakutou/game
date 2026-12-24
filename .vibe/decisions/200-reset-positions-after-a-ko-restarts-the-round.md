---
date: 2026-12-24
status: accepted
---
# Reset Positions between a KO and the end of the round restarts the round, as Ikemen GO does

**Context:** Item 104 asked the pause menu's Reset Positions to refuse as soon as the round is decided (the KO), on the ground that it erases the KO and loses the win. The rule was checked in Ikemen GO at commit 54d4148a (`~/.cache/ikemen-go-ref/src`).

**Findings in Ikemen GO:**
- The 'reset' item of the pause menu (`external/script/menu.lua:212`) calls `resetRound()` (`script.go:6038`), which sets `roundResetFlg`. It has no condition on the round's phase.
- The loop then runs `roundBackup.Restore()` and `resetRound()` (`system.go:4272-4279`). `RoundStartBackup.Restore` puts back the characters and `sys.wins`, `sys.draws` saved at the round's start (`system.go:4630`, `4726`).
- A win is counted only once the round's over-hit time has passed (`system.go:3391-3400`).

So in Ikemen GO a reset between the KO and the end of the round restarts the round from its intro, the KO erased and the score as it was before the round. This game does the same: the round's result is recorded (`Match.settleRound`) only when the round is over, and `Match.ResetPositions` restarts the round with the score kept.

**Decision:** no change of behaviour. The guard stays `RoundEnded`, which only protects a round whose win is already counted (Ikemen GO has no such guard; its backup would roll the win back). `TestPause_ResetPositionsAfterAKOBeforeTheRoundEndsRestartsTheRound` pins the behaviour in the KO slow motion and in the win poses. Refusing the reset at the KO, as the item asked, would depart from Ikemen GO.
