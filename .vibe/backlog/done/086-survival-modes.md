---
status: done
depends_on: [023, 024, 051]
---
# Survival mode

## Description
Roadmap decision `050`: Ikemen GO's survival (`external/script/main.lua:2475` at the reference commit), as a mode definition: one-round matches against an endless CPU queue, life carried and partly restored between matches as Ikemen GO does, the count of wins shown at the end.

## Acceptance Criteria
- [x] Survival: matches follow one another until the player loses, with life recovery as Ikemen GO computes it
- [x] The result screen shows the number of wins

## Notes
Survival Co-op moved to item 085 (2026-12-02): it needs two players on one side (item 083), which waits on `engine` item 089; survival alone does not.

## Done (2026-12-02)
Built-in `modes/survival.jsonc` on two new mode rules, `opponents.kind: "endless"` and `rules.persistLife` (decision 038): character and stage picked once, one-round fights of 99 seconds against the opponent pool in random order, drawn again when it runs out; player 1 starts each fight with the life the last one left. A single fighter gets no recovery between fights, as in Ikemen GO (its recovery applies to a KOed team member). The results screen ends the run with "Survival over", the fights won, Try again and Back to selection. Played on native and web through the core flow; the native smoke run goes from the menu into a survival match. Not done here: Ikemen GO's AI ramp (item 110) and hiscores.
