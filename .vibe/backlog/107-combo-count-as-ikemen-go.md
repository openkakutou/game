---
status: todo
depends_on: []
---
# Combo count as Ikemen GO

## Description
Found by item 051's full-match comparison (2026-12-01, Ikemen GO nightly 35d1f0d, kfm-mirror): after a single hit, Ikemen GO's `comboCount` for the attacking side reads 0 while the game's combo hits read 1 (first at tick 237 for P1, 276 for P2); 79 and 85 frames differ. Ikemen GO keeps a team combo (`sys.comboCount`, added by `addComboHits` and reset by `FightScreenCombo.step` when no one is getting hit, fightscreen.go:2615-2632, 6185-6190); the game reads the opponent's hit count (`Match.ComboHits`). Which ticks each one counts and resets on has to be read in Ikemen GO's source before changing anything.

🔒 MUST: MUGEN 1.0/1.1 and Ikemen GO compatibility, verified through Ikemen GO (roadmap decision 038).

## Acceptance Criteria
- [ ] The game's combo count follows Ikemen GO's `comboCount` tick by tick, grounded in its source
- [ ] The lifebar's combo counter still shows from 2 hits
- [ ] The differential comparison reports `cb` equal on the recorded matches, or its first divergence is elsewhere, and the baselines are raised in the same change
