---
status: done
depends_on: []
---
# Reset Positions After a KO Undoes the Round

## Description
In a mode whose pause menu offers Reset Positions, a player who pauses between a KO and the end of the round, and then picks Reset Positions, restarts the round from its intro. That window covers the slow motion, the KO banner and the win poses. The KO is erased and the win is never counted.

The pause menu's guard (native/internal/game/pause.go, `PauseResetPositions`) only refuses once the round has fully ended (`RoundEnded`). The round, however, is decided at the KO: `LastRound` is set, and the banner and the announcer already show it. The guard should refuse as soon as the round is decided. It could check `DecidedResult`, or `ResetPositions` itself could refuse once the round is decided.

This behaviour predates game#103: the old round clock set the same values at the same ticks. The review of game#103 (2026-12-01) found it.

🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO compatibility, verified through Ikemen GO (roadmap decision 038).

## Acceptance Criteria
- [ ] Reset Positions picked between a KO and the end of the round changes nothing: the KO stands and the win is counted
- [ ] A test pauses during the KO slow motion and during the win poses, and picks Reset Positions

## Result (2026-12-24)
Nothing to change, decision 062: Ikemen GO does the same (its reset item has no condition on the round's phase, and restores the wins of the round's start). A test holds it.
