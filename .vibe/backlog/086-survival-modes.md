---
status: todo
depends_on: [023, 024, 051]
---
# Survival and Survival Co-op modes

## Description
Roadmap decision `050`: Ikemen GO's survival (`external/script/main.lua:2475` at the reference commit) and survival co-op (`:2520`), as mode definitions: one-round matches against an endless CPU queue, life carried and partly restored between matches as Ikemen GO does, the count of wins shown at the end.

## Acceptance Criteria
- [ ] Survival: matches follow one another until the player loses, with life recovery as Ikemen GO computes it
- [ ] The result screen shows the number of wins
- [ ] Survival Co-op: same with two players on one side (needs item 083)
