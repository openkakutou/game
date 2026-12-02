---
status: todo
depends_on: [023, 024, 051]
---
# Survival mode

## Description
Roadmap decision `050`: Ikemen GO's survival (`external/script/main.lua:2475` at the reference commit), as a mode definition: one-round matches against an endless CPU queue, life carried and partly restored between matches as Ikemen GO does, the count of wins shown at the end.

## Acceptance Criteria
- [ ] Survival: matches follow one another until the player loses, with life recovery as Ikemen GO computes it
- [ ] The result screen shows the number of wins

## Notes
Survival Co-op moved to item 085 (2026-12-02): it needs two players on one side (item 083), which waits on `engine` item 089; survival alone does not.
